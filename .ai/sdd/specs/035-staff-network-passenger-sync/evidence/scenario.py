import datetime as dt, importlib.util, json, os, secrets, ssl, sys, time
from pathlib import Path
from zoneinfo import ZoneInfo
from urllib.parse import urlencode
spec=importlib.util.spec_from_file_location('seed_demo','deploy/seed-demo.py')
demo=importlib.util.module_from_spec(spec); spec.loader.exec_module(demo)
r=Path(sys.argv[1])
phase=sys.argv[2]
env=demo.read_env_file(r/'local.env')
origin='https://localhost:8443'
tls=ssl._create_unverified_context()
staff,passenger,public=(demo.Client(origin,tls) for _ in range(3))
def trace(client,method,path,body=None):
    observed=[]
    original=client.opener.open
    def capture(*args,**kwargs):
        response=original(*args,**kwargs)
        observed.append(response.status)
        return response
    client.opener.open=capture
    try:
        data=client.request(method,path,body)
        print(json.dumps(dict(phase=phase,method=method,path=path,http=observed[-1],payload=body,response=data)),flush=True)
        return data
    finally:
        client.opener.open=original
def day(offset):
    return (dt.datetime.now(ZoneInfo('Europe/Lisbon')).date()+dt.timedelta(days=offset)).isoformat()
def network(code):
    return f"/api/lines/{state['lines'][code]['id']}/stops"
def route(code):
    return f"/api/staff/network/lines/{state['lines'][code]['id']}/route"
def trips(code,date):
    return trace(public,'GET','/api/trips?'+urlencode(dict(date=date,line_id=state['lines'][code]['id'])))
def tracking(trip):
    return trace(public,'GET',f"/api/trips/{trip['id']}")
def stop_times(trip):
    return trace(public,'GET',f"/api/trips/{trip['id']}/stop-schedules")
def chosen(trips,direction):
    return next(t for t in trips if t['direction']==direction)
def login_staff():
    assert staff.login(env['AUTH_STAFF_EMAIL'],env['AUTH_STAFF_PASSWORD'])['role']=='STAFF'
def login_passenger():
    creds=json.loads((r/'passenger.json').read_text())
    assert passenger.login(**creds)['role']=='PASSENGER'
def save():
    (r/'state.json').write_text(json.dumps(state))
if phase=='before':
    login_staff()
    creds=dict(email=f't1-035-{secrets.token_hex(4)}@example.test',password=f'T1-{secrets.token_hex(18)}')
    passenger.refresh_csrf()
    passenger.request('POST','/api/auth/signup',creds)
    (r/'passenger.json').write_text(json.dumps(creds))
    login_passenger()
    lines={l['code']:l for l in trace(public,'GET','/api/lines')}
    state=dict(lines=lines,today=day(0))
    for code in ('L2','L3'):
        state[code]=dict(admin=trace(staff,'GET',route(code)),public=trace(public,'GET',network(code)))
        date=(dt.date.fromisoformat(state[code]['admin']['first_eligible_date'])-dt.timedelta(days=1)).isoformat()
        state[code]['published_date']=date
        ts=trips(code,date)
        state[code]['published']={d:chosen(ts,d) for d in ('OUTBOUND','INBOUND')}
        state[code]['before']={d:tracking(t) for d,t in state[code]['published'].items()}
    assert state['L2']['admin']['first_eligible_date']==state['L3']['admin']['first_eligible_date']
    state['effective']=state['L2']['admin']['first_eligible_date']
    ae=next(s for s in state['L2']['public'] if s['name']=='Aeminium')
    state['aeminium']=ae
    state['removed']=next(s for s in state['L3']['public'][1:-1] if s['id'] in {x['id'] for x in state['L2']['public']} and s['id']!=ae['id'])
    sub=trace(passenger,'POST','/api/notification/subscriptions',dict(target_type='TRIP_INSTANCE',target_id=state['L2']['published']['OUTBOUND']['id']))
    trace(passenger,'GET','/api/notification/notifications')
    save()
else:
    state=json.loads((r/'state.json').read_text())
    if phase=='save':
        login_staff()
        def entries(code):
            active=[e for e in state[code]['admin']['entries'] if e['valid_until'] is None]
            return [{k:e[k] for k in ('stop_id','minutes_from_previous','distance_km')} for e in active]
        topology=entries('L3')
        topology=[s for s in topology if s['stop_id']!=state['removed']['id']]
        trace(staff,'PUT',route('L3'),dict(valid_from=state['effective'],stops=topology))
        trace(public,'GET',network('L3'))
        new=trace(staff,'POST','/api/staff/network/stops',dict(code='T1NEW035',name='T1 New Stop',zone='Z1',is_active=True))
        topology.insert(2,dict(stop_id=new['id'],minutes_from_previous=1,distance_km=None))
        trace(staff,'PUT',route('L3'),dict(valid_from=state['effective'],stops=topology))
        state['added']=new
        timing=entries('L2')
        occurrence=next(s for s in timing if s['stop_id']==state['aeminium']['id'])
        assert occurrence['minutes_from_previous']==2,occurrence
        occurrence['minutes_from_previous']=5
        trace(staff,'PUT',route('L2'),dict(valid_from=state['effective'],stops=timing))
        for code in ('L2','L3'):
            assert trace(public,'GET',network(code))==state[code]['public']
            assert trips(code,state['effective'])==[]
        save()
    elif phase=='effective':
        for code in ('L2','L3'):
            rows=trace(public,'GET',network(code))
            for direction,t in state[code]['published'].items():
                assert tracking(t)==state[code]['before'][direction]
            ts=trips(code,state['effective'])
            state[code]['generated']={d:chosen(ts,d) for d in ('OUTBOUND','INBOUND')}
            state[code]['after']={d:tracking(t) for d,t in state[code]['generated'].items()}
            if code=='L3':
                assert state['removed']['id'] not in {x['id'] for x in rows}
                assert state['added']['id'] in {x['id'] for x in rows}
        trace(public,'GET','/api/stops/'+state['removed']['id'])
        trace(public,'GET','/api/stops/'+state['added']['id'])
        save()
    elif phase=='cancel':
        login_staff()
        login_passenger()
        t=state['L2']['published']['OUTBOUND']
        schedules=stop_times(t)
        reason='T1 road closure fixture.'
        trace(staff,'POST',f"/api/trips/{t['id']}/disruptions",dict(type='CANCELLATION',first_stop_schedule_id=schedules['stops'][0]['id'],description=reason))
        trace(public,'GET',f"/api/trips/{t['id']}/disruptions")
        tracking(t)
        for i in range(30):
            notices=trace(passenger,'GET','/api/notification/notifications')
            if notices:
                assert reason in notices[0]['message']
                break
            time.sleep(.5)
        else:
            raise RuntimeError('No cancellation notification')
