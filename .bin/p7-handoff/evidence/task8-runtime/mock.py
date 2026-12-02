"""Offline task 8 fixture. Run in an isolated test network with unpublished ports.

FIXTURE_INTERFACE is the fixture's numeric IPv4 address and subnet prefix on
that network (e.g. 172.28.0.2/24). Default: 127.0.0.1/32. Both listeners
accept only peers on this subnet. TLS uses /fixture-certs/mock.{pem,key}.
The in-memory state starts fresh each time the process starts.
"""
import ipaddress
import json
import os
import re
import ssl
import sys
import time
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler
from socketserver import ThreadingTCPServer
from threading import Lock, Thread
from urllib.parse import parse_qsl

ACCOUNT = 'fixture-account'
TOKEN = 'fixture-access-token'
CARD = 'fixture-credit'
EMAIL = 'friend@example.test'
PROGRAM = 'codex_referral_consumer'
WHAM = '/backend-api/wham/'
INVITE = '/backend-api/referrals/invite'
ROUTES = {
    ('GET', WHAM + 'usage'): 'usage',
    ('GET', WHAM + 'profiles/me'): 'profile',
    ('GET', WHAM + 'rate-limit-reset-credits'): 'cards',
    ('POST', WHAM + 'rate-limit-reset-credits/consume'): 'consume',
    ('GET', INVITE + '/eligibility'): 'eligibility',
    ('POST', INVITE): 'invite',
}


def timestamp(epoch):
    return datetime.fromtimestamp(epoch, timezone.utc).isoformat(timespec='seconds').replace('+00:00', 'Z')


class Fixture:
    def __init__(self):
        self.lock = Lock()
        self.calls = dict.fromkeys(ROUTES.values(), 0)
        self.start = int(time.time())
        self.redeemed_at = None
        self.request_id = None
        self.invited = False

    def snapshot(self):
        with self.lock:
            return {'calls': self.calls.copy(), 'resets': int(self.redeemed_at is not None),
                    'invites': int(self.invited), 'available_count': int(self.redeemed_at is None),
                    'remaining_send_capacity': int(not self.invited)}

    def card(self):
        card = {'id': CARD, 'reset_type': 'codex_rate_limits',
                'status': 'available', 'expires_at': timestamp(self.start + 86400)}
        if self.redeemed_at:
            card.update(status='redeemed', redeemed_at=self.redeemed_at)
        return card

    def window(self, seconds):
        return {'used_percent': 0 if self.redeemed_at else 99, 'limit_window_seconds': seconds,
                'reset_at': self.start + seconds, 'reset_after_seconds': max(0, self.start + seconds - int(time.time()))}

    def execute(self, route, body):
        with self.lock:
            self.calls[route] += 1
            available = int(self.redeemed_at is None)
            if route == 'usage':
                return 200, {'account_id': ACCOUNT, 'plan_type': 'plus',
                             'rate_limit': {'allowed': True, 'limit_reached': False,
                                            'primary_window': self.window(18000), 'secondary_window': self.window(604800)},
                             'credits': {'has_credits': True, 'unlimited': False, 'balance': '10'},
                             'rate_limit_reset_credits': {'available_count': available}}
            if route == 'profile':
                return 200, {'summary': {'lifetime_tokens': 1234}}
            if route == 'cards':
                return 200, {'available_count': available, 'credits': [self.card()]}
            if route == 'consume':
                request_id = body.get('redeem_request_id')
                # The application generates a UUID for a request in this fixture.
                if (set(body) - {'redeem_request_id', 'credit_id'} or body.get('credit_id', CARD) != CARD
                        or not isinstance(request_id, str) or not re.fullmatch(
                            r'fixture-[a-z0-9-]{1,64}|[0-9a-f]{8}-[0-9a-f]{4}-[45][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}', request_id)):
                    return 400, {'error': 'invalid_fixture_reset'}
                if self.redeemed_at and request_id != self.request_id:
                    return 409, {'error': 'card_already_used'}
                if not self.redeemed_at:
                    self.redeemed_at = timestamp(time.time())
                    self.request_id = request_id
                return 200, {'code': 'success', 'windows_reset': 2, 'credit': self.card()}
            if route == 'eligibility':
                remaining = int(not self.invited)
                return 200, {'program_id': PROGRAM, 'should_show': True, 'remaining_send_capacity': remaining,
                             'remaining_reward_capacity': remaining, 'requires_explicit_confirmation': True}
            if route == 'invite':
                if body != {'program_id': PROGRAM, 'entrypoint': 'persistent', 'emails': [EMAIL]}:
                    return 400, {'error': 'invalid_fixture_invite'}
                if self.invited:
                    return 409, {'error': 'already_invited'}
                self.invited = True
                return 200, {'invites': [{'id': 'fixture-invite'}]}
            raise AssertionError('unregistered fixture operation')


class Handler(BaseHTTPRequestHandler):
    timeout = 5

    def log_message(self, *_):
        pass  # Request lines and headers are never logged.

    def reply(self, status, value):
        data = json.dumps(value).encode()
        self.send_response(status)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(data)))
        self.send_header('Cache-Control', 'no-store')
        self.end_headers()
        self.wfile.write(data)

    def handle_route(self):
        if self.server.state_only:
            if self.command == 'GET' and self.path == '/fixture/state':
                return self.reply(200, self.server.fixture.snapshot())
            return self.reply(404, {'error': 'unknown_route'})
        path, sep, query = self.path.partition('?')
        route = ROUTES.get((self.command, path))
        if route is None:
            return self.reply(404, {'error': 'unknown_route'})
        if (self.headers.get_all('Authorization') != ['Bearer ' + TOKEN]
                or self.headers.get_all('ChatGPT-Account-ID') != [ACCOUNT]
                or self.headers.get('Cookie') is not None or self.headers.get('Proxy-Authorization') is not None):
            return self.reply(403, {'error': 'fixture_identity_required'})
        expected = [('entrypoint', 'persistent'), ('program_id', PROGRAM)]
        if route == 'eligibility':
            if sorted(parse_qsl(query, keep_blank_values=True)) != expected:
                return self.reply(400, {'error': 'invalid_fixture_query'})
        elif sep:
            return self.reply(400, {'error': 'unexpected_query'})
        body = {}
        try:
            lengths = self.headers.get_all('Content-Length', [])
            if self.headers.get('Transfer-Encoding') or len(lengths) > 1:
                raise ValueError
            if self.command == 'POST':
                if self.headers.get_content_type() != 'application/json' or not lengths or not re.fullmatch(r'[1-9][0-9]{0,3}', lengths[0]):
                    raise ValueError
                size = int(lengths[0])
                if size > 2048:
                    raise ValueError
                body = json.loads(self.rfile.read(size))
                if not isinstance(body, dict):
                    raise ValueError
            elif lengths not in ([], ['0']):
                raise ValueError
        except (ValueError, RecursionError):
            return self.reply(400, {'error': 'invalid_fixture_body'})
        self.reply(*self.server.fixture.execute(route, body))

    do_GET = do_POST = handle_route


class Listener(ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True

    def __init__(self, interface, port, fixture, state_only):
        self.network = interface.network
        self.fixture = fixture
        self.state_only = state_only
        super().__init__((str(interface.ip), port), Handler)

    def verify_request(self, request, client_address):
        return ipaddress.IPv4Address(client_address[0]) in self.network


def offline(event, args):
    if event in {'socket.connect', 'socket.sendto', 'socket.sendmsg', 'socket.getaddrinfo',
                 'socket.gethostbyname', 'socket.gethostbyaddr', 'socket.getnameinfo'}:
        raise PermissionError('fixture networking is inbound only')


def main():
    interface = ipaddress.IPv4Interface(os.environ.get('FIXTURE_INTERFACE', '127.0.0.1/32'))
    allowed = ('127.0.0.0/8', '10.0.0.0/8', '172.16.0.0/12', '192.168.0.0/16')
    if not any(interface.network.subnet_of(ipaddress.IPv4Network(block)) for block in allowed):
        raise SystemExit('FIXTURE_INTERFACE must be on loopback or the private test network')
    sys.addaudithook(offline)
    tls = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    tls.load_cert_chain('/fixture-certs/mock.pem', '/fixture-certs/mock.key')
    fixture = Fixture()
    with Listener(interface, 443, fixture, False) as api, Listener(interface, 8081, fixture, True) as state:
        api.socket = tls.wrap_socket(api.socket, server_side=True)
        Thread(target=state.serve_forever, daemon=True).start()
        try:
            api.serve_forever()
        finally:
            state.shutdown()


if __name__ == '__main__':
    main()
