from pathlib import Path
import base64, datetime, hashlib, hmac, importlib.util, json, secrets, ssl, sys, time
from urllib.request import Request, urlopen
from urllib.error import HTTPError
from zoneinfo import ZoneInfo
from uuid import uuid4

spec = importlib.util.spec_from_file_location('seed_demo','deploy/seed-demo.py')
demo = importlib.util.module_from_spec(spec)
spec.loader.exec_module(demo)
env = demo.read_env_file(sys.argv[1])
origin = 'https://localhost:8443'
tls = ssl._create_unverified_context()
staff = demo.Client(origin,tls)
core = demo.Client(origin,tls)

def out(label, value):
    print(json.dumps({label:value},ensure_ascii=False),flush=True)

def signed(identity):
    def b64(data): return base64.urlsafe_b64encode(data).rstrip(b'=')
    claims = dict(sub=identity['user_id'],role=identity['role'],exp=int(time.time())+600)
    prefix = b64(b'{"alg":"HS256","typ":"JWT"}')+b'.'+b64(json.dumps(claims).encode())
    return (prefix+b'.'+b64(hmac.new(env['JWT_SECRET'].encode(),prefix,hashlib.sha256).digest())).decode()

def ticketing(path, token=None, key=None, payload=None):
    data = None if payload is None else json.dumps(payload,separators=(',',':')).encode()
    headers = {'Accept':'application/json'}
    if token: headers['Authorization']='Bearer '+token
    if key: headers.update({'Content-Type':'application/json','Idempotency-Key':key})
    try:
        with urlopen(Request('http://localhost:5001'+path,data,headers),timeout=10) as r:
            return r.status,json.load(r)
    except HTTPError as r:
        return r.code,json.load(r)

def get(path, token=None):
    status, body = ticketing(path,token)
    assert status==200,(path,status,body)
    return body

passenger_fixtures=[]

def new_passenger():
    client=demo.Client(origin,tls)
    email='t4-'+uuid4().hex+'@example.test'
    password='T4-'+secrets.token_hex(18)
    client.refresh_csrf()
    client.request('POST','/api/auth/signup',dict(email=email,password=password))
    session=client.login(email,password)
    assert session['role']=='PASSENGER'
    passenger_fixtures.append({'email':email,'password':password})
    return signed(session)

def purchase_business_fields(record):
    return {k:v for k,v in record.items() if k!='remaining_seconds'}

staff_session=staff.login(env['AUTH_STAFF_EMAIL'],env['AUTH_STAFF_PASSWORD'])
assert staff_session['role']=='STAFF'
staff_token=signed(staff_session)
assert get('/health')['status']=='ok'
date=datetime.datetime.now(ZoneInfo('Europe/Lisbon')).date().isoformat()
types={item['code']:item for item in get('/api/ticket-types')}
assert types['T1']['max_journeys']==1 and types['T2']['max_journeys']==10
line=next(x for x in core.request('GET','/api/lines') if x['code']=='L1')
dated=core.request('GET',f"/api/trips?date={date}&line_id={line['id']}")
trips=[x for x in dated if x['direction']=='OUTBOUND' and x['status'] in {'NORMAL','SCHEDULED','ON_TIME'}][:2]
assert len(trips)==2, [(x['direction'],x['status']) for x in dated[:6]]
trip_a,trip_b=[x['id'] for x in trips]
for trip_id in (trip_a,trip_b):
    detail=core.request('GET',f'/api/trips/{trip_id}')
    assert detail['id']==trip_id
out('fixtures',dict(service_date=date,line=line['id'],trip_a=trip_a,trip_b=trip_b,ticket_types={k:types[k]['id'] for k in ('T1','T2')}))

buyer=new_passenger()
purchase_key='t4-purchase-'+str(uuid4())
purchase_a={'ticket_type_id':types['T1']['id']}
purchase_b={'ticket_type_id':types['T2']['id']}
assert get('/api/tickets/me',buyer)==[]
out('purchase_before',{'wallet':[]})
out('purchase_key',purchase_key)
original=None
for step,payload,expected in [('first',purchase_a,201),('replay',purchase_a,200),('changed',purchase_b,409)]:
    status, body=ticketing('/api/tickets',buyer,purchase_key,payload)
    wallet=get('/api/tickets/me',buyer)
    out('purchase_'+step,{'payload':payload,'http':status,'response':body,'wallet':wallet})
    assert status==expected
    if step=='first':
        original=body
        assert original['ticket_type_id']==purchase_a['ticket_type_id'] and original['remaining_journeys']==1
    elif step=='replay':
        assert purchase_business_fields(body)==purchase_business_fields(original)
    else:
        assert body['error']=='idempotency_conflict'
    assert len(wallet)==1 and purchase_business_fields(wallet[0])==purchase_business_fields(original)

holder=new_passenger()
fixture_status,fixture=ticketing('/api/tickets',holder,'t4-fixture-'+str(uuid4()),purchase_b)
assert fixture_status==201 and fixture['remaining_journeys']==10 and fixture['status']=='ACTIVE'
ticket=fixture['id']
validation_key='t4-validation-'+str(uuid4())
def snapshot():
    wallet=get('/api/tickets/me',holder)
    assert len(wallet)==1 and wallet[0]['id']==ticket
    return {'remaining_journeys':wallet[0]['remaining_journeys'],
            'history':get('/api/validations?ticket_id='+ticket,staff_token),
            'trip_a_occupancy':get('/api/occupancy/'+trip_a),
            'trip_b_occupancy':get('/api/occupancy/'+trip_b)}

before=snapshot()
assert before['remaining_journeys']==10 and not before['history']
assert before['trip_a_occupancy']['remaining']>=1
out('validation_before',{'fixture_ticket_id':ticket,'state':before})
out('validation_key',validation_key)
original=None
committed=None
for step,trip_id,expected in [('first',trip_a,201),('replay',trip_a,200),('changed',trip_b,409)]:
    payload={'ticket_id':ticket,'trip_instance_id':trip_id}
    status,body=ticketing('/api/validations',staff_token,validation_key,payload)
    state=snapshot()
    out('validation_'+step,{'payload':payload,'http':status,'response':body,'state':state})
    assert status==expected
    if step=='first':
        original=body
        committed=state
        assert body['status']=='ACCEPTED' and body['remaining_journeys']==9
        assert state['remaining_journeys']==9 and state['history']==[body]
        assert state['trip_a_occupancy']['current_occupancy']==before['trip_a_occupancy']['current_occupancy']+1
        assert state['trip_a_occupancy']['remaining']==before['trip_a_occupancy']['remaining']-1
        assert state['trip_b_occupancy']==before['trip_b_occupancy']
    elif step=='replay':
        assert body==original and state==committed
    else:
        assert body['error']=='idempotency_conflict' and state==committed
Path(sys.argv[2]).write_text(json.dumps(passenger_fixtures))
out('passed','Separate 201/200/409 sequences, with exactly one persisted purchase and one accepted validation.')
