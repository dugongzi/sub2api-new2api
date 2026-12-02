"""Host-side task 8 check for an already running, disposable internal Docker network.

Set TASK8_{APP,RUNNER,DB,MOCK}_CONTAINER, TASK8_ADMIN_EMAIL and TASK8_ADMIN_JWT (after step-up).
Runner shares the application's network namespace, has Python 3, and mounts task8-plugin
at /fixture. PostgreSQL local socket defaults to postgres/e2e
(TASK8_DB_USER, TASK8_DB_NAME). App defaults to APP_PORT=8080. The local mock serves
GET /fixture/state on TASK8_MOCK_PORT (default 8081), with calls, invites and resets.
Start with one available reset credit and a 5h window at >=80%; after consumption the
mock reports zero credits and usage below the pause threshold. Count every POST attempt.
"""
import hashlib
import json
import os
import re
import secrets
import subprocess
import sys
import time

EMAIL = 'friend@example.test'
PROGRAM = 'codex_referral_consumer'
SCOPE = 'openai_auto_reset_credit'

# Payloads and credentials travel over stdin. Surface status and phase only on errors.
HTTP = '''import http.client,json,sys
p=json.load(sys.stdin)
c=http.client.HTTPConnection(p['host'],p['port'],timeout=30)
h={'Content-Type':'application/json'}
if p['token']: h['Authorization']='Bearer '+p['token']
c.request(p['method'], p['path'], None if p['body'] is None else json.dumps(p['body']), h)
r=c.getresponse()
b=r.read(2097153)
if len(b)>2097152: sys.exit(1)
print(json.dumps([r.status,json.loads(b) if 200<=r.status<300 else None]))
c.close()
'''
SMOKE = '''import json,os,runpy,sys
os.environ.update(json.load(sys.stdin))
runpy.run_path('/fixture/smoke.py',run_name='__main__')
'''


def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def command(cmd, label, data=None, timeout=45):
    proc = subprocess.run(cmd, input=data, text=True, encoding='utf-8', capture_output=True, timeout=timeout)
    if proc.returncode:
        # Only expose the fixture's known route and HTTP status, never the traceback or body.
        failure = re.search(r'^RuntimeError: ((?:GET|POST|DELETE) /[a-zA-Z0-9/_-]+ HTTP [0-9]{3})$',
                            proc.stderr, re.MULTILINE)
        detail = ' ('+failure[1]+')' if failure else ''
        raise RuntimeError(f'{label} exited {proc.returncode}{detail}')
    return proc.stdout.strip()


def container(name):
    value = os.environ[f'TASK8_{name}_CONTAINER']
    require(re.fullmatch(r'[a-zA-Z0-9][a-zA-Z0-9_.-]*', value), f'invalid {name} container name')
    return value


def network(app, runner, db, mock):
    def inspect(name, field):
        return command(['docker','inspect','--type','container','--format',field,name], 'inspect container')

    attachment = '{{json .NetworkSettings.Networks}}'
    networks = json.loads(inspect(app, attachment))
    require(len(networks) == 1, 'application needs a single internal network')
    net = next(iter(networks))
    internal = command(['docker','network','inspect','--format','{{.Internal}}',net], 'inspect network')
    require(internal == 'true', 'application network must be internal')
    for name in [db, mock]:
        require(set(json.loads(inspect(name, attachment))) == {net}, 'DB and mock must share the internal network')
    mode = inspect(runner, '{{.HostConfig.NetworkMode}}')
    require(mode.startswith('container:') and inspect(mode.split(':',1)[1], '{{.Id}}') == inspect(app, '{{.Id}}'),
            'plugin smoke runner must share the app network namespace')
    return json.loads(inspect(mock, attachment))[net]['IPAddress']


def verify_mock_counts(s, expected_invites, expected_resets):
    require(s['calls']['invite'] == expected_invites and s['invites'] == expected_invites,
            'mock referral attempts or accepted invitations differ')
    require(s['calls']['consume'] == expected_resets and s['resets'] == expected_resets,
            'mock consumption attempts or accepted resets differ')
    require(s['available_count'] == 1-expected_resets and s['remaining_send_capacity'] == 1-expected_invites,
            'mock remaining credits or invitations differ')
    if expected_invites:
        require(s['calls']['eligibility'] >= 2, 'missing pre-send or post-send eligibility check')
    if expected_resets:
        require(s['calls']['usage'] >= 2 and s['calls']['cards'] >= 1,
                'missing quota or card observations around consumption')


def run():
    app, runner, db, mock = (container(name) for name in ('APP','RUNNER','DB','MOCK'))
    mock_ip = network(app, runner, db, mock)
    app_port = int(os.getenv('APP_PORT', '8080'))
    mock_port = int(os.getenv('TASK8_MOCK_PORT','8081'))
    admin = os.environ['TASK8_ADMIN_EMAIL']
    require(admin.lower().endswith(('.test','.invalid')), 'use a synthetic administrator email')

    def http(host, port, method, path, token=None, body=None, allowed=range(200, 300)):
        payload = dict(host=host,port=port,method=method,path=path,token=token,body=body)
        status, result = json.loads(command(['docker','exec','-i',runner,'python','-B','-c',HTTP],
                                            f'{method} {path}',json.dumps(payload)))
        require(status in allowed, f'{method} {path} HTTP {status}')
        return result

    def api(method, path, token=None, body=None):
        return http('127.0.0.1', app_port, method, '/api/v1'+path, token, body)['data']

    def sql(query):
        return command(['docker','exec','-i',db,'psql','-X','-qAt','-v','ON_ERROR_STOP=1',
                        '-U',os.getenv('TASK8_DB_USER','postgres'),'-d',os.getenv('TASK8_DB_NAME','e2e')],
                       'read fixture database',query+';\n')

    def stats():
        return http(mock_ip,mock_port,'GET','/fixture/state')

    def counts(expected_invites, expected_resets):
        s = stats()
        verify_mock_counts(s, expected_invites, expected_resets)

    counts(0, 0)
    idem = f"from idempotency_records where scope='{SCOPE}'"
    require(sql('select count(*) '+idem) == '0', 'use a fresh task 8 idempotency store')
    admin_probe = '/admin/groups?page=1&page_size=1'
    http('127.0.0.1', app_port, 'GET', '/api/v1'+admin_probe, allowed=(401,403))
    jwt = os.environ['TASK8_ADMIN_JWT']
    user = api('GET','/auth/me',jwt)
    require(user['role']=='admin' and user['email']==admin, 'unexpected fixture administrator')
    uid = int(user['id'])
    def post(path, body):
        return api('POST',path,jwt,body)

    api('GET',admin_probe,jwt)
    tag = 'task8-'+secrets.token_hex(5)
    post(f'/admin/users/{uid}/balance',{'balance':10,'operation':'set','notes':'disposable plugin smoke'})
    gid = int(post('/admin/groups',{'name':tag,'platform':'openai','rate_multiplier':1,'subscription_type':'standard'})['id'])
    aid = int(post('/admin/accounts',{'name':tag,'platform':'openai','type':'oauth','group_ids':[gid],'concurrency':2,
        'credentials':{'access_token':'fixture-access-token','chatgpt_account_id':'fixture-account','expires_at':str(int(time.time())+86400)},
        'extra':{'auto_reset_credit_enabled':True,'auto_reset_credit_5h_threshold':0.8,'auto_reset_credit_7d_threshold':1.0}})['id'])
    gateway = post('/keys',{'name':tag,'group_id':gid})
    kid = int(gateway['id'])
    require(sql(f'''select exists(select 1 from account_groups ag join api_keys k on k.group_id=ag.group_id
                where ag.account_id={aid} and ag.group_id={gid} and k.id={kid} and k.user_id={uid})''') == 't',
            'fixture account, group and key bindings did not persist')
    route = f'/admin/openai/accounts/{aid}'
    sent = post(route+'/referrals/invite', {'email':EMAIL,'program_id':PROGRAM,'confirmed':True})
    require(sent['sent'] and sent['email']==EMAIL and sent['cache_persisted'] and not sent['refresh_failed'],
            'referral submission or refreshed snapshot failed')
    snapshot = json.loads(sql(f"select extra->'codex_referral_snapshot' from accounts where id={aid}"))
    require(snapshot['program_id']==PROGRAM and snapshot==sent['eligibility'], 'persisted referral snapshot mismatch')

    def quota_state():
        data = sql(f"select json_build_array(extra->'codex_auto_reset_credit_state',extra->'codex_reset_credit_snapshot') from accounts where id={aid}")
        return json.loads(data)

    def wait_for_state(predicate, phase, timeout):
        until = time.monotonic()+timeout
        while time.monotonic()<until:
            state, credits = quota_state()
            if state and state.get('status') == 'failed':
                raise RuntimeError(f"{phase} worker failed ({state.get('error_code')})")
            if state and credits and predicate(state, credits):
                return state
            time.sleep(0.5)
        raise RuntimeError(f'timed out waiting for {phase}')

    # The background scanner discovers the account. No manual consumption endpoint is called.
    def consumed(state, credits):
        return (bool(state.get('last_result_at')) and state.get('status') in ('success','no_credit')
                and state.get('available_count')==0 and credits.get('available_count')==0
                and state.get('attempt_credit_hash') and state.get('attempt_cycle_hash'))

    state = wait_for_state(consumed, 'background consumption', 150)
    stable_key = f"oarc:{aid}:{state['attempt_credit_hash']}:{state['attempt_cycle_hash']}"
    digest = hashlib.sha256(stable_key.encode()).hexdigest()
    def verify_consumption():
        counts(1, 1)
        require(sql(f"select count(*)=1 and bool_and(status='succeeded' and idempotency_key_hash='{digest}') "+idem)=='t',
                'expected exactly one committed automatic reset for this account and cycle')

    verify_consumption()
    # The quota GET sends another normal worker notification. Observe its persisted low-window decision.
    api('GET',route+'/quota',jwt)
    wait_for_state(lambda s,c: consumed(s,c) and s['status']=='no_credit' and not s.get('trigger_window'),
                   'post-reset evaluation', 85)
    verify_consumption()
    inputs = dict(APP_PORT=str(app_port), TASK8_ADMIN_JWT=jwt,TASK8_GATEWAY_KEY=gateway['key'],
                  TASK8_ACCOUNT_ID=str(aid),TASK8_MODEL=os.getenv('TASK8_MODEL','gpt-5.4'))
    smoke = json.loads(command(['docker','exec','-i',runner,'python','-B','-c',SMOKE],
                               'task8-plugin/smoke.py',json.dumps(inputs),timeout=150))
    require(smoke['result']=='PASS' and smoke['mock_calls']==1 and smoke['cleanup']=='uninstalled','plugin smoke failed')
    verify_consumption()
    print(json.dumps(dict(result='PASS',revision_label=os.environ.get('TASK8_REVISION'),
                          binary_sha256=os.environ.get('TASK8_SHA256'), account_id=aid,group_id=gid,key_id=kid,referral_calls=1,
                          reset_calls=1,successful_idempotency_records=1, mock=stats(), plugin=smoke)))


if __name__ == '__main__':
    try:
        run()
    except (OSError, KeyError, ValueError, RuntimeError, subprocess.TimeoutExpired) as error:
        sys.exit(f'task8 runtime failed: {error}')
