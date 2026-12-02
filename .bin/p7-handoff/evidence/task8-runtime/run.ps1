# The default action only renders and checks the Compose model.
[CmdletBinding()]
param([ValidateSet('Validate','Start','Check','Session','Down')][string]$Action = 'Validate',
      [string]$BinaryPath = 'E:/p7-fe6-verify/task8-run/sub2api')
$ErrorActionPreference = 'Stop'
$driver = @'
import base64
import hashlib
import hmac
import json
import os
from pathlib import Path
import re
import secrets
import subprocess
import sys
import time
from datetime import datetime, timedelta, timezone

HERE = Path(sys.argv[2]).resolve()
STATE = Path(os.environ['LOCALAPPDATA']) / 'p7-handoff-task8-runtime'
MANIFEST = STATE / 'run.json'
PLUGIN = HERE.parent / 'task8-plugin'
ENVELOPE = HERE.parents[3] / 'diagnostics/upstream-deferred-20261115/runtime/credential_envelope_fixture.mjs'
BINARY = Path(sys.argv[3]).resolve()
EMAIL = 'admin@task8.test'
NAMES = {k: 'p7-task8-' + v for k,v in dict(APP='api', RUNNER='runner', DB='pg', MOCK='mock').items()}
FILES = ('ca.pem', 'mock.pem', 'mock.key', 'config.yaml', 'run.tmp')


def output(args, payload=None, env=None):
    proc = subprocess.run(args, input=payload, text=True, encoding='utf-8', capture_output=True, env=env)
    if proc.returncode:
        raise RuntimeError(f'{args[0]} {args[1]} failed (exit {proc.returncode})')
    return proc.stdout.strip()


def compose(run, *args, capture=False):
    cmd = ['docker', 'compose', '-p', run['project'], '-f', str(HERE/'compose.yaml'), *args]
    env = dict(os.environ)
    env.update(run['env'], TASK8_STATE=STATE.as_posix(), TASK8_BINARY=run.get('binary', BINARY.as_posix()), COMPOSE_DISABLE_ENV_FILE='1', COMPOSE_PROFILES='')
    if capture:
        return output(cmd, env=env)
    subprocess.run(cmd, env=env, check=True)


def new_run():
    keys = ('TASK8_PG_PASSWORD','TASK8_ADMIN_PASSWORD','TASK8_JWT_SECRET','TASK8_TOTP_KEY')
    return dict(project='p7-task8-' + secrets.token_hex(8), source=str(HERE),
                env={k: secrets.token_hex(32) for k in keys})


def identify_binary(run):
    with BINARY.open('rb') as stream:
        hdr = stream.read(64)
        if (len(hdr) != 64 or hdr[:7] != b'\x7fELF\x02\x01\x01' or hdr[7] not in (0,3)
                or int.from_bytes(hdr[16:18], 'little') not in (2,3) or hdr[18:20] != b'\x3e\x00'):
            raise RuntimeError(f'expected a Linux amd64 ELF executable at {BINARY}')
        stream.seek(0)
        run['sha256'] = hashlib.file_digest(stream, 'sha256').hexdigest()
    run['binary'] = BINARY.as_posix()
    tag = re.fullmatch(r'sub2api-([a-f0-9]{7,40})', BINARY.name)
    run['revision'] = tag[1] if tag else 'unlabeled'


def validate(run):
    model = json.loads(compose(run, 'config', '--format', 'json', capture=True))
    services = model['services']
    if set(services) != {'api','runner','pg','redis','mock'} or set(model['networks']) != {'fixture'}:
        raise RuntimeError('unexpected compose topology')
    if not model['networks']['fixture']['internal'] or any(s.get('ports') for s in services.values()):
        raise RuntimeError('fixture must be private')
    if services['runner'].get('network_mode') != 'service:api' or any(
        set(services[k].get('networks', {})) != {'fixture'} for k in services if k != 'runner'):
        raise RuntimeError('unexpected fixture network attachment')


def prepare_tls():
    from cryptography import x509
    from cryptography.hazmat.primitives import hashes, serialization
    from cryptography.hazmat.primitives.asymmetric import ec
    from cryptography.x509.oid import ExtendedKeyUsageOID, NameOID
    names = ['mock.task8.test','chatgpt.com']
    ca = ec.generate_private_key(ec.SECP256R1())
    key = ec.generate_private_key(ec.SECP256R1())
    def name(value):
        return x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, value)])
    issuer = name('Disposable task8 mock CA')
    def builder(subject, public):
        now = datetime.now(timezone.utc)
        return (x509.CertificateBuilder().subject_name(subject).issuer_name(issuer).public_key(public)
                .serial_number(x509.random_serial_number()).not_valid_before(now-timedelta(minutes=2))
                .not_valid_after(now+timedelta(days=1)))
    ca_cert = (builder(issuer, ca.public_key()).add_extension(x509.BasicConstraints(True, 0), True)
               .add_extension(x509.NameConstraints([x509.DNSName(n) for n in names], None), True)
               .add_extension(x509.KeyUsage(False,False,False,False,False,True,True,False,False),True)
               .sign(ca, hashes.SHA256()))
    leaf = (builder(name(names[0]), key.public_key()).add_extension(x509.BasicConstraints(False, None), True)
            .add_extension(x509.AuthorityKeyIdentifier.from_issuer_public_key(ca.public_key()),False)
            .add_extension(x509.SubjectAlternativeName([x509.DNSName(n) for n in names]), False)
            .add_extension(x509.ExtendedKeyUsage([ExtendedKeyUsageOID.SERVER_AUTH]), False).sign(ca, hashes.SHA256()))
    pem = serialization.Encoding.PEM
    (STATE/'ca.pem').write_bytes(ca_cert.public_bytes(pem))
    (STATE/'mock.pem').write_bytes(leaf.public_bytes(pem))
    (STATE/'mock.key').write_bytes(key.private_bytes(pem, serialization.PrivateFormat.PKCS8, serialization.NoEncryption()))


HTTP = '''import http.client,json,sys
from http.cookies import SimpleCookie
method,path,body,jwt,flow=json.load(sys.stdin)
h={'Content-Type':'application/json'}
if flow and path=='/api/v1/auth/login': h['Cookie']=flow
if jwt: h['Authorization']='Bearer '+jwt
c=http.client.HTTPConnection('127.0.0.1',8080,timeout=10)
c.request(method,path,None if body is None else json.dumps(body),h)
r=c.getresponse()
cookie=SimpleCookie()
if path=='/api/v1/auth/credential-key': cookie.load(r.getheader('Set-Cookie',''))
m=cookie.get('sub2api_auth_flow')
b=json.loads(r.read())
print(json.dumps([r.status,b if r.status==200 else {'reason':b.get('reason','')},m.OutputString(attrs=[]) if m else None]))
'''

def api(path, body=None, jwt=None, method=None, flow=None):
    verb = method or ('GET' if body is None else 'POST')
    payload = json.dumps([verb, '/api/v1'+path, body, jwt, flow])
    status, response, issued = json.loads(output(['docker','exec','-i',NAMES['RUNNER'],'python','-c',HTTP],payload))
    if status != 200 or response.get('code') != 0:
        reason = response.get('reason','')
        reason = reason if re.fullmatch('[A-Z0-9_]{1,80}',reason) else 'unspecified'
        raise RuntimeError(f'{verb} {path} failed (HTTP {status} {reason})')
    if path == '/auth/credential-key':
        if not issued:
            raise RuntimeError('missing server-issued credential flow cookie')
        return response['data'], issued
    return response['data']


def otp(seed):
    key = base64.b32decode(seed + '=' * (-len(seed) % 8))
    mac = hmac.digest(key, (int(time.time())//30).to_bytes(8,'big'), 'sha1')
    off = mac[-1] & 15
    return f'{(int.from_bytes(mac[off:off+4],"big") & 0x7fffffff)%1000000:06d}'


def login(run, enrolled):
    server, flow = api('/auth/credential-key')
    message = dict(server=server, email=EMAIL, password=run['env']['TASK8_ADMIN_PASSWORD'])
    envelope = json.loads(output(['node', str(ENVELOPE)], json.dumps(message)))
    data = api('/auth/login', {'credential_envelope':envelope}, flow=flow)
    if enrolled:
        if not data.get('requires_2fa'):
            raise RuntimeError('expected TOTP login challenge')
        data = api('/auth/login/2fa', dict(temp_token=data['temp_token'], totp_code=otp(run['seed'])))
    if data['user']['role'] != 'admin' or data['user']['email'] != EMAIL:
        raise RuntimeError('unexpected fixture administrator')
    return data['access_token']


def session(run):
    jwt = login(run, True)
    grant = api('/user/totp/step-up', {'code':otp(run['seed'])}, jwt)
    if grant['verified'] is not True or grant['expires_in'] <= 0:
        raise RuntimeError('step-up grant missing')
    return jwt


def enroll(run):
    deadline = time.monotonic()+150
    while True:
        try:
            api('/auth/credential-key')
            break
        except (RuntimeError, ValueError):
            if time.monotonic() >= deadline:
                raise
            time.sleep(2)
    uid = output(['docker','exec',NAMES['APP'],'awk','/^Uid:/{print $2}','/proc/1/status'])
    digest = output(['docker','exec','-u',uid,NAMES['APP'],'sha256sum','/proc/1/exe']).split()[0]
    if digest != run['sha256']:
        raise RuntimeError('running executable digest mismatch')
    print(f'Running PID 1 sha256={digest}', flush=True)
    jwt = login(run, False)
    status = api('/admin/compliance', jwt=jwt)
    if status['required']:
        api('/admin/compliance/accept', dict(language='en', phrase=status['ack_phrase_en']), jwt)
    settings = api('/admin/settings', jwt=jwt)
    settings['totp_enabled'] = True
    api('/admin/settings', settings, jwt, 'PUT')
    setup = api('/user/totp/setup', {'password':run['env']['TASK8_ADMIN_PASSWORD']}, jwt)
    run['seed'] = setup['secret']
    api('/user/totp/enable', dict(setup_token=setup['setup_token'], totp_code=otp(run['seed'])), jwt)
    settings['step_up_enabled'] = True
    api('/admin/settings', settings, jwt, 'PUT')
    session(run)


def clear_files():
    for file in FILES:
        (STATE/file).unlink(missing_ok=True)
    MANIFEST.unlink(missing_ok=True)
    STATE.rmdir()


def stop(run):
    compose(run, 'down', '--volumes', '--timeout', '10')
    clear_files()


def save(run):
    tmp = STATE/'run.tmp'
    tmp.write_text(json.dumps(run), encoding='utf-8')
    tmp.replace(MANIFEST)


def start(run):
    for file in (BINARY, HERE/'mock.py', HERE/'check.py', ENVELOPE, PLUGIN/'out/marker.s2plugin', PLUGIN/'smoke.py'):
        if not file.is_file():
            raise RuntimeError(f'missing fixture input {file}')
    pub = (PLUGIN/'out/publisher.pub').read_text().strip()
    if len(base64.b64decode(pub, validate=True)) != 32:
        raise RuntimeError('invalid Ed25519 publisher.pub')
    validate(run)
    run['daemon'] = output(['docker','info','--format','{{.ID}}'])
    STATE.mkdir() # Exclusive run for these stable container names.
    try:
        save(run)
        prepare_tls()
        (STATE/'config.yaml').write_text('plugins:\n  allow_unsigned: false\n  trusted_publishers:\n    task8-local: '+json.dumps(pub)+'\n',encoding='utf-8')
    except BaseException:
        clear_files()
        raise
    try:
        compose(run, 'up', '-d', '--pull', 'never', '--no-build')
        enroll(run)
        save(run)
    except BaseException:
        stop(run)
        raise
    print('Ready: p7-task8-api:8080 (runner loopback), mock.task8.test:443, mock state :8081. Login + step-up verified.')


def main(action):
    if action in ('Validate','Start'):
        run = new_run()
        identify_binary(run)
        print(f"Binary {run['binary']} revision_label={run['revision']} sha256={run['sha256']}", flush=True)
        if action == 'Validate':
            validate(run)
            print('PASS: five services, one internal network, runner shares api, zero published ports')
        else:
            start(run)
        return
    if action == 'Down' and not STATE.exists():
        print('No task8 runtime state')
        return
    run = json.loads(MANIFEST.read_text(encoding='utf-8'))
    if (run['source'] != str(HERE) or not re.fullmatch(r'p7-task8-[0-9a-f]{16}',run['project']) or
            run['daemon'] != output(['docker','info','--format','{{.ID}}'])):
        raise RuntimeError('runtime belongs to another workspace or Docker daemon')
    if action == 'Down':
        stop(run)
        return
    for name in (*NAMES.values(), 'p7-task8-redis'):
        label = output(['docker','inspect','--type','container','-f','{{index .Config.Labels "com.docker.compose.project"}}',name])
        if label != run['project']:
            raise RuntimeError(f'{name} is outside this run')
    jwt = session(run)
    if action == 'Session':
        print(jwt) # Only an explicit Session action emits a session token.
        return
    env = {**os.environ, **{'TASK8_'+k+'_CONTAINER':v for k,v in NAMES.items()}, 'APP_PORT':'8080',
           'TASK8_REVISION':run.get('revision','unlabeled'), 'TASK8_SHA256':run.get('sha256',''),
           'TASK8_ADMIN_EMAIL':EMAIL, 'TASK8_ADMIN_JWT':jwt, 'TASK8_DB_USER':'postgres',
           'TASK8_DB_NAME':'e2e', 'TASK8_MOCK_PORT':'8081'}
    subprocess.run([sys.executable,'-B',str(HERE/'check.py')], env=env, check=True)


if __name__ == '__main__':
    try:
        main(sys.argv[1])
    except (OSError, RuntimeError, ValueError, KeyError, subprocess.CalledProcessError) as exc:
        sys.exit(str(exc))
'@
$driver | & python -B - $Action $PSScriptRoot $BinaryPath
if ($LASTEXITCODE -ne 0) { throw "task8 runtime $Action failed (exit $LASTEXITCODE)" }
