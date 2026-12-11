import { useEffect, useRef, useState } from "react";
import { getNetworkResource, saveNetworkResource } from "../../api/staffNetwork.js";
import { lisbonServiceDate } from "../../format.js";

function useResource(path, revision, onAccessError) {
  const [state, setState] = useState({});
  const [retry, setRetry] = useState(0);
  const key = JSON.stringify([path, revision, retry]);
  useEffect(() => {
    if (!path) return;
    const controller = new AbortController();
    getNetworkResource(path, controller.signal).then(data => {
      if (!controller.signal.aborted) setState({ key, path, data });
    }).catch(error => {
      if (!controller.signal.aborted && !onAccessError(error)) setState({ key, path, error });
    });
    return () => controller.abort();
    // A different resource key explicitly replaces the pending read.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key]);
  return { ...(state.key === key || (state.path === path && state.data) ? state : {}), retry: () => setRetry(n => n + 1) };
}

function Resource({ resource, children }) {
  if (resource.error) return <p role="alert">{resource.error.message} <button type="button" onClick={resource.retry}>Retry</button></p>;
  if (!resource.data) return <p role="status">Loading network data…</p>;
  return children(resource.data);
}

function EditSelect({ label, items, selected, onSelect, text }) {
  return <label>{label}
    <select aria-label={label} value={selected} onChange={e => onSelect(e.target.value)}>
      <option value="">Create new</option>
      {items.map(item => <option key={item.id} value={item.id}>{text(item)}</option>)}
    </select>
  </label>;
}
function Field({ label, type = "text", value, onChange, ...props }) {
  return <label>{label}<input type={type} value={value ?? ""} onChange={e => onChange(e.target.value)} {...props} /></label>;
}
function Active({ value, change }) {
  return <label className="network-admin-check"><input type="checkbox" checked={value} onChange={e => change(e.target.checked)} /> Active</label>;
}
function OptionField({ label, value, change, items, text }) {
  return <label>{label}<select aria-label={label} required value={value} onChange={e => change(e.target.value)}>
    <option value="">Select…</option>
    {items.map(item => <option key={item.id} value={item.id}>{text(item)}</option>)}
  </select></label>;
}

function Editor({ initial, onSave, children, label }) {
  const [form, setForm] = useState(initial);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(null);
  const [saved, setSaved] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const change = (field, value) => { setForm(f => ({ ...f, [field]: value })); setSaved(false); setConfirm(false); };
  async function submit(event) {
    event.preventDefault();
    if (!confirm) { setConfirm(true); return; }
    setBusy(true);setError(null);setSaved(false);
    try { await onSave(form); setSaved(true); }
    catch (err) { setError(err.message); }
    finally {setBusy(false);setConfirm(false);}
  }
  return <form className="panel network-admin-form" onSubmit={submit}>
    <fieldset disabled={busy}>
      <legend>{label}</legend>
      {children(form, change)}
      {confirm && <p role="status">Confirm this change. Published trips and scheduled arrivals will be preserved.</p>}
      <button type="submit" className="btn">{busy ? "Saving…" : confirm ? "Confirm change" : "Save changes"}</button>
      {confirm && <button type="button" onClick={() => setConfirm(false)}>Cancel</button>}
    </fieldset>
    {error && <p role="alert">{error}</p>}
    {saved && <p role="status">Changes saved.</p>}
  </form>;
}

const describe = row => row.code + " · " + row.name + (row.is_active ? "" : " (inactive)");
const dayName = day => day.code;
const lineFields = ({ code = "", name = "", color = "#1F5FAD", is_active = false } = {}) => ({code,name,color,is_active});
const stopFields = ({code = "",name = "",zone = "", latitude=null,longitude=null,is_active=true}={})=>({code,name,zone,latitude,longitude,is_active});
const numeric = value => value === "" || value == null ? null : Number(value);
function Catalogue({ type, items, save }) {
  const [selected,setSelected]=useState("");
  const item=items.find(row=>row.id===selected);
  const lines=type==="lines";
  const initial=lines?lineFields(item):stopFields(item);
  return <>
    <EditSelect label={lines?"Line to edit":"Stop to edit"} items={items} selected={selected} onSelect={setSelected} text={describe} />
    <Editor key={selected+":"+item?.id} label={selected?"Edit definition":"New definition"} initial={initial} onSave={async form=>{
      const payload={...form};
      if (!lines) {payload.latitude=numeric(form.latitude);payload.longitude=numeric(form.longitude);}
      if (selected) delete payload.code;
      const result=await save("/"+type+(selected?"/"+selected:""),payload,selected?"PUT":"POST");
      if(!selected) setSelected(result.id);
    }}>
      {(form,change)=><>
        <Field label="Code" required disabled={Boolean(selected)} value={form.code} onChange={v=>change("code",v)} />
        <Field label="Name" required value={form.name} onChange={v=>change("name",v)} />
        {lines?<><Field label="Colour" type="color" value={form.color} onChange={v=>change("color",v)} />
          {!selected&&<p>Create the line inactive, then define its route and activate it.</p>}</>
          :<><Field label="Zone" required value={form.zone} onChange={v=>change("zone",v)} />
            <Field label="Latitude" type="number" step="any" min="-90" max="90" value={form.latitude} onChange={v=>change("latitude",v)} />
            <Field label="Longitude" type="number" step="any" min="-180" max="180" value={form.longitude} onChange={v=>change("longitude",v)} /></>}
        <Active value={form.is_active} change={v=>change("is_active",v)} />
      </>}
    </Editor>
  </>;
}

function RouteEditor({ line, route, stops, save }) {
  const versions=Array.from(new Set(route.entries.map(r=>r.route_version)));
  const latest=versions.find(id=>route.entries.some(e=>e.route_version===id&&e.valid_until===null));
  const entries=route.entries.filter(e=>e.route_version===latest).sort((a,b)=>a.sequence_order-b.sequence_order);
  const initial={valid_from:route.first_eligible_date,stops:entries.length?entries.map(({stop_id,minutes_from_previous,distance_km})=>({stop_id,minutes_from_previous,distance_km})): [{stop_id:"",minutes_from_previous:0,distance_km:null},{stop_id:"",minutes_from_previous:2,distance_km:null}]};
  return <>
    <p>First eligible service date: <strong>{route.first_eligible_date}</strong></p>
    <details><summary>Route versions ({versions.length})</summary>
      {versions.map(id=>{const rows=route.entries.filter(e=>e.route_version===id).sort((a,b)=>a.sequence_order-b.sequence_order);return <section key={id}>
        <strong>{rows[0].valid_from} → {rows[0].valid_until??"open-ended"}</strong>
        <ol>{rows.map(row=><li key={row.id}>{stops.find(s=>s.id===row.stop_id)?.name??row.stop_id} ({row.minutes_from_previous} min)</li>)}</ol>
      </section>;})}
    </details>
    <Editor key={line+":"+latest} initial={initial} label="Update ordered route" onSave={form=>save("/lines/"+line+"/route",{...form,stops:form.stops.map((s,i)=>({...s,minutes_from_previous:i===0?0:Number(s.minutes_from_previous),distance_km:numeric(s.distance_km)}))},"PUT")}>
      {(form,change)=>{
        function update(index,field,value){change("stops",form.stops.map((entry,i)=>i===index?{...entry,[field]:value}:entry));}
        function move(index,delta){const next=[...form.stops];[next[index],next[index+delta]]=[next[index+delta],next[index]];change("stops",next.map((s,i)=>({...s,minutes_from_previous:i===0?0:Math.max(1,s.minutes_from_previous)})));}
        return <>
          <Field label="Effective from" type="date" required min={route.first_eligible_date} value={form.valid_from} onChange={v=>change("valid_from",v)} />
          {form.stops.map((entry,i)=><div className="route-occurrence" key={i}>
            <OptionField label={"Stop "+(i+1)} value={entry.stop_id} change={v=>update(i,"stop_id",v)} items={stops.filter(s=>s.is_active||s.id===entry.stop_id)} text={describe} />
            <Field label={"Minutes from previous stop "+(i+1)} type="number" required min={i===0?0:1} disabled={i===0} value={entry.minutes_from_previous} onChange={v=>update(i,"minutes_from_previous",v)} />
            <Field label={"Distance (km) "+(i+1)} type="number" min="0" step="any" value={entry.distance_km} onChange={v=>update(i,"distance_km",v)} />
            <div className="route-actions">
              <button type="button" disabled={i===0} onClick={()=>move(i,-1)}>Move up</button>
              <button type="button" disabled={i===form.stops.length-1} onClick={()=>move(i,1)}>Move down</button>
              <button type="button" disabled={form.stops.length<=2} onClick={()=>change("stops",form.stops.filter((_,index)=>index!==i).map((s,index)=>({...s,minutes_from_previous:index===0?0:s.minutes_from_previous})))}>Remove stop</button>
            </div>
          </div>)}
          <button type="button" onClick={()=>change("stops",[...form.stops,{stop_id:"",minutes_from_previous:2,distance_km:null}])}>Add stop</button>
        </>;
      }}
    </Editor>
  </>;
}

function Schedules({ line, items, lines, calendar, save }) {
  const [selected,setSelected]=useState("");
  const item=items.find(s=>s.id===selected);
  const initial=item?{line_id:item.line_id,day_type_id:item.day_type_id,departure_time:item.departure_time,direction:item.direction,max_capacity:item.max_capacity,is_active:item.is_active,valid_from:item.first_eligible_date}
    :{line_id:line,day_type_id:"",departure_time:"08:00",direction:"OUTBOUND",max_capacity:80,is_active:true,valid_from:lisbonServiceDate()};
  const first=item?.first_eligible_date??lisbonServiceDate();
  return <>
    <EditSelect label="Departure to edit" items={items} selected={selected} onSelect={setSelected}
      text={s=>s.departure_time+" · "+s.direction+" · "+calendar.day_types.find(d=>d.id===s.day_type_id)?.code+" · "+s.max_capacity+" places"+(s.is_active?"":" (inactive)")} />
    <p>First eligible service date: <strong>{first}</strong></p>
    {item&&<details><summary>Departure versions ({item.versions.length})</summary>
      <ul>{item.versions.map(v=><li key={v.id}>{v.valid_from} → {v.valid_until??"open-ended"} · {v.departure_time} · {v.direction} · {v.max_capacity} places</li>)}</ul>
    </details>}
    <Editor key={selected+":"+line+":"+item?.id} initial={initial} label={item?"Edit departure":"New departure"} onSave={async form=>{
      const result=await save("/schedules"+(selected?"/"+selected:""),{...form,max_capacity:Number(form.max_capacity)},selected?"PUT":"POST");
      if(!selected&&result.line_id===line)setSelected(result.id);
    }}>
      {(form,change)=><>
        <OptionField label="Departure line" value={form.line_id} change={v=>change("line_id",v)} items={lines} text={describe} />
        <OptionField label="Day type" value={form.day_type_id} change={v=>change("day_type_id",v)} items={calendar.day_types} text={dayName} />
        <Field label="Departure time (Lisbon)" type="time" step="1" required value={form.departure_time} onChange={v=>change("departure_time",v)} />
        <OptionField label="Direction" value={form.direction} change={v=>change("direction",v)} items={[{id:"OUTBOUND"},{id:"INBOUND"}]} text={d=>d.id} />
        <Field label="Capacity (places)" type="number" min="1" required value={form.max_capacity} onChange={v=>change("max_capacity",v)} />
        <Field label="Effective from" type="date" required min={first} value={form.valid_from} onChange={v=>change("valid_from",v)} />
        <Active value={form.is_active} change={v=>change("is_active",v)} />
      </>}
    </Editor>
  </>;
}
function Calendar({ calendar, save }) {
  const [selected,setSelected]=useState("");
  const item=calendar.exceptions.find(e=>e.id===selected);
  const initial=item?{date:item.date,day_type_id:item.day_type_id,reason:item.reason,is_active:item.is_active}:{date:calendar.first_eligible_date,day_type_id:"",reason:"",is_active:true};
  return <>
    <p>First eligible service date: <strong>{calendar.first_eligible_date}</strong>. Dates with published trips cannot be changed.</p>
    <EditSelect label="Calendar exception" items={calendar.exceptions} selected={selected} onSelect={setSelected} text={e=>e.date+" · "+e.reason+(e.is_active?"":" (inactive)")} />
    <Editor key={selected+":"+item?.id} initial={initial} label="Calendar exception details" onSave={async form=>{
      const result=await save("/exceptions"+(selected?"/"+selected:""),form,selected?"PUT":"POST");
      if(!selected)setSelected(result.id);
    }}>
      {(form,change)=><>
        <Field label="Date" type="date" required disabled={Boolean(item)} value={form.date} onChange={v=>change("date",v)} />
        <OptionField label="Day type" value={form.day_type_id} change={v=>change("day_type_id",v)} items={calendar.day_types} text={dayName} />
        <Field label="Reason" required value={form.reason} onChange={v=>change("reason",v)} />
        <Active value={form.is_active} change={v=>change("is_active",v)} />
        {calendar.materialized_dates.includes(form.date)&&<p role="alert">This date has published trips.</p>}
      </>}
    </Editor>
  </>;
}

export default function StaffNetwork({ onAccessError }) {
  const [tab,setTab]=useState("Lines");
  const [line,setLine]=useState("");
  const [revision,setRevision]=useState(0);
  const [message,setMessage]=useState(null);
  const notice = useRef(null);
  useEffect(() => {
    if (message?.effectiveDate) notice.current?.scrollIntoView?.({ block: "center" });
  }, [message]);
  const lines=useResource("/lines",revision,onAccessError);
  const stops=useResource("/stops",revision,onAccessError);
  const calendar=useResource("/calendar",revision,onAccessError);
  const route=useResource(line&&tab==="Route"?"/lines/"+line+"/route":null,revision,onAccessError);
  const schedules=useResource(line&&tab==="Schedules"?"/schedules?line_id="+encodeURIComponent(line):null,revision,onAccessError);
  async function save(path,payload,method) {
    setMessage(null);
    try {
      const saved = await saveNetworkResource(path, payload, method);
      // R4 / FR4: use the saved version's date, even after the route form reloads.
      const effectiveDate = path.endsWith("/route")
        ? saved.entries.find(entry => entry.valid_until === null)?.valid_from
        : null;
      setMessage({ effectiveDate });
      setRevision(n => n + 1);
      return saved;
    }
    catch(err){onAccessError(err);throw err;}
  }
  return <>
    <h2>Network management</h2>
    <p>Maintain lines, stops, routes, departures and the service calendar. Already published trips are preserved.</p>
    <div className="tabs network-admin-tabs" role="tablist" aria-label="Network administration">
      {["Lines","Stops","Route","Schedules","Calendar"].map(name=><button type="button" key={name} role="tab" className="tab" aria-selected={tab===name} onClick={()=>{setTab(name);setMessage(null);}}>{name}</button>)}
    </div>
    {message && <p ref={notice} role="status">{message.effectiveDate
      ? <>Route saved. Effective from <time dateTime={message.effectiveDate}>{message.effectiveDate}</time> (Lisbon service date).</>
      : "Network changes saved."}</p>}
    <section role="tabpanel" aria-label={tab} className="network-admin">
      {tab==="Lines"&&<Resource resource={lines}>{items=><Catalogue type="lines" items={items} save={save}/>}</Resource>}
      {tab==="Stops"&&<Resource resource={stops}>{items=><Catalogue type="stops" items={items} save={save}/>}</Resource>}
      {(tab==="Route"||tab==="Schedules")&&<Resource resource={lines}>{items=><OptionField label="Select line" value={line} change={value=>{setLine(value);setMessage(null);}} items={items} text={describe}/>}</Resource>}
      {tab==="Route"&&line&&<Resource resource={route}>{current=><Resource resource={stops}>{items=><RouteEditor line={line} route={current} stops={items} save={save}/>}</Resource>}</Resource>}
      {tab==="Schedules"&&line&&<Resource resource={schedules}>{items=><Resource resource={calendar}>{dayData=><Resource resource={lines}>{all=><Schedules key={line} items={items} line={line} lines={all} calendar={dayData} save={save}/>}</Resource>}</Resource>}</Resource>}
      {tab==="Calendar"&&<Resource resource={calendar}>{data=><Calendar calendar={data} save={save}/>}</Resource>}
    </section>
  </>;
}
