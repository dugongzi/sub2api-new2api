"""Run inside the disposable application's network namespace. Python stdlib only."""
import http.client
import json
import os
from pathlib import Path
import secrets
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

PLUGIN = 'local.task8.marker'
ADMIN = '/api/v1/admin/plugins'


def check(condition, message):
    if not condition:
        raise RuntimeError(message)


def sse(events):
    return b''.join(f'event: {e["type"]}\ndata: {json.dumps(e)}\n\n'.encode() for e in events)


class Marker(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass

    def do_GET(self):
        if (self.path != '/discovery' or self.headers.get('X-Task8-Plugin') != PLUGIN
                or self.headers.get('X-Task8-Account') != self.server.account_id):
            return self.send_error(404)
        self.server.discovery_calls += 1
        body = json.dumps({'accounts': [{'id': 'fixture-account', 'workspace_backend_origin': 'NO_CONSTRAINT',
                                         'account_routing_override': 'NO_CONSTRAINT'}]}).encode()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self):
        if (self.path != '/marker' or self.headers.get('X-Task8-Plugin') != PLUGIN
                or self.headers.get('X-Task8-Account') != self.server.account_id):
            self.send_error(400)
            return
        marker = 'task8_' + secrets.token_hex(12)
        self.server.markers.append(marker)
        message = {'id': 'msg_' + marker, 'type': 'message', 'role': 'assistant',
                   'status': 'completed', 'content': [{'type': 'output_text', 'text': marker, 'annotations': []}]}
        response = {'id': 'resp_' + marker, 'object': 'response', 'status': 'completed',
                    'model': self.server.model, 'output': [message],
                    'usage': {'input_tokens': 3, 'output_tokens': 1, 'total_tokens': 4}}
        body = sse([{'type': 'response.created', 'response': {**response, 'status': 'in_progress', 'output': []}},
                    {'type': 'response.output_text.delta', 'item_id': message['id'], 'output_index': 0,
                     'content_index': 0, 'delta': marker}, {'type': 'response.completed', 'response': response}])
        self.send_response(200)
        self.send_header('Content-Type', 'text/event-stream')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)


def call(method, path, token, body=None, media='application/json'):
    conn = http.client.HTTPConnection('127.0.0.1', int(os.getenv('APP_PORT', '8080')), timeout=60)
    try:
        if isinstance(body, dict):
            body = json.dumps(body).encode()
        conn.request(method, path, body, {'Authorization': 'Bearer ' + token, 'Content-Type': media})
        r = conn.getresponse()
        data = r.read(2**20 + 1)
        check(200 <= r.status < 300, f'{method} {path} HTTP {r.status}')
        check(len(data) <= 2**20, f'{path} response exceeds fixture limit')
        if path == '/v1/responses':
            check('text/event-stream' in r.getheader('Content-Type', ''), 'gateway response was not SSE')
            return data
        return json.loads(data)['data']
    finally:
        conn.close()


def run():
    token = os.environ['TASK8_ADMIN_JWT']
    key = os.environ['TASK8_GATEWAY_KEY']
    account_id = str(int(os.environ['TASK8_ACCOUNT_ID']))
    model = os.environ['TASK8_MODEL']
    package = Path('/fixture/out/marker.s2plugin').read_bytes()
    def admin(method, suffix='', body=None, media='application/json'):
        return call(method, ADMIN + suffix, token, body, media)

    with ThreadingHTTPServer(('127.0.0.1', 18793), Marker) as mock:
        mock.account_id, mock.model, mock.markers = account_id, model, []
        mock.discovery_calls = 0
        threading.Thread(target=mock.serve_forever, daemon=True).start()
        entries = admin('GET') or []
        check(not any(p['plugin_key'] == PLUGIN or p['state'] == 'enabled' for p in entries),
              'use an isolated app with a fresh fixture ID and no active transport')
        boundary = 'task8-' + secrets.token_hex(16)
        head = f'--{boundary}\r\nContent-Disposition: form-data; name="plugin"; filename="marker.s2plugin"\r\nContent-Type: application/zip\r\n\r\n'
        installed = admin('POST', '/upload', head.encode() + package + f'\r\n--{boundary}--\r\n'.encode(),
                          'multipart/form-data; boundary=' + boundary)
        slot = '/' + str(int(installed['id']))
        try:
            check(installed['plugin_key'] == PLUGIN and installed['state'] == 'disabled' and
                  installed['signature_status'] == 'trusted', 'unexpected installation or signature state')
            enabled = admin('POST', slot + '/enable', {'accept_untested': True, 'rollout_percent': 100})
            check(enabled['state'] == 'enabled' and admin('GET', slot + '/status').get('healthy'),
                  'plugin did not become healthy')
            wire = call('POST', '/v1/responses', key, {'model': model, 'stream': True, 'store': False,
                        'instructions': 'Return a test marker.', 'input': [{'role': 'user', 'content': 'marker'}]})
            check(len(mock.markers) == 1, f'expected one mock call, got {len(mock.markers)}')
            marker = mock.markers[0]
            events = [json.loads(line[5:]) for line in wire.splitlines() if line.startswith(b'data:')
                      and line[5:].strip() not in (b'', b'[DONE]')]
            check(any(e.get('type') == 'response.output_text.delta' and e.get('delta') == marker for e in events),
                  'gateway did not return the mock marker')
            check(any(e.get('type') == 'response.completed' and e.get('response', {}).get('id') == 'resp_' + marker
                      for e in events), 'matching completion missing')
        finally:
            current = admin('GET', slot)
            if current['state'] != 'disabled':
                check(admin('POST', slot + '/disable', {})['state'] == 'disabled', 'disable failed')
            admin('DELETE', slot)
            check(all(p['plugin_key'] != PLUGIN for p in (admin('GET') or [])), 'uninstall failed')
        print(json.dumps({'result': 'PASS', 'signature': 'trusted', 'healthy': True, 'account_id': account_id,
                          'discovery_calls': mock.discovery_calls, 'mock_calls': len(mock.markers), 'gateway_marker': marker, 'cleanup': 'uninstalled'}))


if __name__ == '__main__':
    run()
