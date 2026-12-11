import datetime, importlib.util, json, os, secrets, ssl, sys, urllib.parse
from pathlib import Path
from zoneinfo import ZoneInfo
m = importlib.util.spec_from_file_location('seed_demo','deploy/seed-demo.py')
demo = importlib.util.module_from_spec(m); m.loader.exec_module(demo)
env=demo.read_env_file(sys.argv[1])
origin='https://localhost:8443'
tls=ssl._create_unverified_context()
staff=demo.Client(origin,tls)
passenger=demo.Client(origin,tls)
public=demo.Client(origin,tls)
date=datetime.datetime.now(ZoneInfo('Europe/Lisbon')).date().isoformat()
lines=public.request('GET','/api/lines')
line=next(x for x in lines if x['code']=='L1')
stops=public.request('GET',f"/api/lines/{line['id']}/stops")
trips=public.request('GET','/api/trips?'+urllib.parse.urlencode(dict(date=date,line_id=line['id'])))
assert stops and trips
trip=next(x for x in trips if x['direction']=='OUTBOUND')
timeline=public.request('GET',f"/api/trips/{trip['id']}/stop-schedules")
assert timeline['stops']
stop_id=timeline['stops'][0]['stop_id']
timetable=public.request('GET',f'/api/stops/{stop_id}/schedules?date={date}')
assert timetable['schedules']
print(json.dumps(dict(date=date,line_id=line['id'],trip_id=trip['id'],stop_id=stop_id,lines=len(lines),line_stops=len(stops),dated_trips=len(trips),trip_stops=len(timeline['stops']),timetable_rows=len(timetable['schedules']))))
staff_session=staff.login(env['AUTH_STAFF_EMAIL'],env['AUTH_STAFF_PASSWORD'])
email='t1-'+secrets.token_hex(6)+'@example.test'
password='T1-'+secrets.token_hex(18)
passenger.refresh_csrf()
passenger.request('POST','/api/auth/signup',dict(email=email,password=password))
passenger_session=passenger.login(email,password)
assert staff_session['role']=='STAFF' and passenger_session['role']=='PASSENGER'
catalogue=passenger.request('GET','/api/ticketing/ticket-types')
wallet=passenger.request('GET','/api/ticketing/tickets/me')
history=staff.request('GET',f"/api/ticketing/validations?trip_instance_id={trip['id']}")
occupancy=public.request('GET',f"/ticketing/api/occupancy/{trip['id']}")
assert catalogue and isinstance(wallet,list) and isinstance(history,list) and occupancy['max_capacity']>0
print(json.dumps(dict(roles=['STAFF','PASSENGER'],ticket_types=len(catalogue),wallet=len(wallet),validation_history=len(history),occupancy=occupancy)))
import base64, hashlib, hmac, time
def encode(value):
    return base64.urlsafe_b64encode(json.dumps(value).encode()).rstrip(b'=')
identity=passenger_session.get('user_id') or passenger_session.get('id')
assert identity
claims=encode({'alg':'HS256','typ':'JWT'})+b'.'+encode({'sub':identity,'role':'PASSENGER','exp':int(time.time())+600})
token=(claims+b'.'+base64.urlsafe_b64encode(hmac.new(env['JWT_SECRET'].encode(),claims,hashlib.sha256).digest()).rstrip(b'=')).decode()
auth={'Authorization':'Bearer '+token}
base='http://localhost:8082'
sub=public.request('POST','/api/subscriptions',dict(target_type='TRIP_INSTANCE',target_id=trip['id']),auth,base)
subs=public.request('GET','/api/subscriptions',headers=auth,base=base)
notifications=public.request('GET','/api/notifications',headers=auth,base=base)
assert any(x['id']==sub['id'] for x in subs) and isinstance(notifications,list)
print(json.dumps(dict(subscription_id=sub['id'],target_id=trip['id'],notifications=len(notifications))))
Path(sys.argv[2]).write_text(json.dumps({'email':email,'password':password}))
