import base64, copy, datetime, importlib.util, json, secrets, ssl, subprocess, sys, time
from pathlib import Path
from urllib.request import Request, urlopen
from uuid import uuid4
from zoneinfo import ZoneInfo

envfile=sys.argv[1]
spec=importlib.util.spec_from_file_location('seed_demo','deploy/seed-demo.py')
demo=importlib.util.module_from_spec(spec);spec.loader.exec_module(demo)
env=demo.read_env_file(envfile)
origin='https://localhost:8443'
tls=ssl._create_unverified_context()
core=demo.Client(origin,tls)
compose=['docker','compose','--env-file',envfile,'-p','metro-91-t6-repeat','-f','deploy/docker-compose.local.yml']
notice='/api/notification/notifications'
subscriptions='/api/notification/subscriptions'
def emit(label,value):
    print(json.dumps({label:value},ensure_ascii=False),flush=True)

def rabbit(path,body=None):
    basic=base64.b64encode((env['RABBITMQ_USER']+':'+env['RABBITMQ_PASSWORD']).encode()).decode()
    data=None if body is None else json.dumps(body).encode()
    req=Request('http://127.0.0.1:15672/api/'+path,data,{'Authorization':'Basic '+basic,'Content-Type':'application/json'})
    with urlopen(req,timeout=5) as r:
        return json.load(r)

def depth(name):
    q=rabbit('queues/%2F/'+name)
    return {k:q[k] for k in ('messages_ready','messages_unacknowledged','consumers')}

def wait_for(check,label,seconds=35):
    limit=time.monotonic()+seconds
    while time.monotonic()<limit:
        result=check()
        if result is not None: return result
        time.sleep(0.5)
    raise RuntimeError('Timed out: '+label)

def logs():
    output=subprocess.check_output(compose+['logs','--no-log-prefix','notification'],text=True,timeout=10)
    return [json.loads(line) for line in output.splitlines() if line.startswith('{')]

def delivery_proof(event_id,message):
    rows=[row for row in logs() if row.get('event_id')==event_id and row.get('msg')==message]
    return rows[-1] if rows else None

def passenger(credentials=None):
    client=demo.Client(origin,tls)
    if credentials is None:
        email='t5-'+uuid4().hex+'@example.test'
        password='T5-'+secrets.token_hex(18)
        client.refresh_csrf()
        client.request('POST','/api/auth/signup',dict(email=email,password=password))
    else:
        email,password=credentials['email'],credentials['password']
    session=client.login(email,password)
    assert session['role']=='PASSENGER'
    return client,session['user_id']

date=datetime.datetime.now(ZoneInfo('Europe/Lisbon')).date().isoformat()
line=next(x for x in core.request('GET','/api/lines') if x['code']=='L1')
trip=[x for x in core.request('GET',f"/api/trips?date={date}&line_id={line['id']}") if x['direction']=='OUTBOUND'][1]
timeline=core.request('GET',f"/api/trips/{trip['id']}/stop-schedules")
health=core.request('GET','/health',base='http://localhost:8082')
assert health['status']=='ok' and health['broker']=='connected'
assert depth('notification.events.dlq')['messages_ready']==0
buyer,holder=json.loads(Path(sys.argv[2]).read_text())
clients={'subscriber_a':passenger(buyer),'subscriber_b':passenger(holder),'unsubscribed_control':passenger()}
fixture={}
for label,(client,user) in clients.items():
    if label!='unsubscribed_control':
        sub=client.request('POST',subscriptions,dict(target_type='TRIP_INSTANCE',target_id=trip['id']))
        assert sub['target_id']==trip['id'] and sub['target_type']=='TRIP_INSTANCE'
        fixture[label]={'user_id':user,'subscription_id':sub['id']}
    else:
        assert client.request('GET',subscriptions)==[]
        fixture[label]={'user_id':user,'subscription_id':None}

def snapshots():
    return {label:client.request('GET',notice) for label,(client,_) in clients.items()}

assert snapshots()=={label:[] for label in clients}
out0=depth('notification.events')
assert out0==dict(messages_ready=0,messages_unacknowledged=0,consumers=1)
emit('baseline',dict(health=health,fixture=fixture,trip_id=trip['id'],inboxes=snapshots(),queue=out0))

event=json.loads(Path('contracts/events/examples/TripDelayed.json').read_text())
event.update(event_id=str(uuid4()),occurred_at=datetime.datetime.now(datetime.timezone.utc).isoformat())
event['payload'].update(disruption_id=str(uuid4()),trip_instance_id=trip['id'],trip_template_id=trip['trip_template_id'],
    line_id=line['id'],service_date=date,departure_time=trip['departure_time'][:5],
    stop_ids=[timeline['stops'][0]['stop_id']],description='Issue #91 T5 replay verification',delay_minutes=10)
same_id=copy.deepcopy(event)
same_occurrence=copy.deepcopy(event);same_occurrence['event_id']=str(uuid4())
control=copy.deepcopy(event);control['event_id']=str(uuid4());control['payload']['disruption_id']=str(uuid4())
original_occurrence=event['payload']['disruption_id']
control_occurrence=control['payload']['disruption_id']
first=None
for step,body,message,expected_new in [
    ('original',event,'event processed',2),
    ('exact_redelivery',same_id,'duplicate event ignored',0),
    ('equivalent_event',same_occurrence,'event processed',0),
    ('distinct_occurrence',control,'event processed',2),
]:
    payload=json.dumps(body,separators=(',',':'))
    assert rabbit('exchanges/%2F/metro.events/publish',{
        'properties':{'delivery_mode':2,'content_type':'application/json'},
        'routing_key':'TripDelayed','payload':payload,'payload_encoding':'string',
    })['routed'] is True
    proof=wait_for(lambda:delivery_proof(body['event_id'],message),step+' consumer log')
    if message=='event processed':
        assert proof['subscribers']==2 and proof['notified']==expected_new,proof
        if step=='equivalent_event': assert proof['already_notified']==2,proof
    queue=wait_for(lambda: (q if (q:=depth('notification.events'))==out0 else None),step+' queue drain')
    state=snapshots()
    assert state['unsubscribed_control']==[],state
    occurrences=[original_occurrence] if step!='distinct_occurrence' else [original_occurrence,control_occurrence]
    for label in ('subscriber_a','subscriber_b'):
        rows=state[label]
        assert len(rows)==len(occurrences) and {x['disruption_id'] for x in rows}==set(occurrences),state
        assert all(x['type']=='DELAY' and x['status']=='SENT' for x in rows),state
        if first is not None:
            assert next(x for x in rows if x['disruption_id']==original_occurrence)==first[label][0]
    if step=='original': first=state
    emit(step,dict(event=body,log=proof,inboxes=state,queue=queue,
        business_keys={label:fixture[label]['user_id']+':'+body['payload']['disruption_id']+':DELAY' for label in ('subscriber_a','subscriber_b')}))
dlq=depth('notification.events.dlq')
assert dlq['messages_ready']==0 and dlq['messages_unacknowledged']==0
emit('passed',dict(dlq=dlq,subscribers=2,occurrences=2,unsubscribed_notifications=0))
