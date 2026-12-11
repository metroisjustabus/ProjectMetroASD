import {setTimeout as sleep} from "node:timers/promises";
const tabs = await (await fetch("http://127.0.0.1:19237/json/list")).json();
const socket = new WebSocket(tabs.find(t => t.type === "page").webSocketDebuggerUrl);
await new Promise(r => socket.addEventListener("open",r,{once:true}));
let id=0;
function send(method,params={}) {
  const requestId=++id;
  return new Promise((resolve,reject) => {
    function receive(event) {const msg=JSON.parse(event.data);if(msg.id!==requestId)return;
      socket.removeEventListener("message",receive);
      if(msg.error) reject(Error(JSON.stringify(msg.error))); else resolve(msg.result);
    }
    socket.addEventListener("message",receive);
    socket.send(JSON.stringify({id:requestId,method,params}));
  });
}
async function evaluate(expression) {const r=await send("Runtime.evaluate",{expression,returnByValue:true});if(r.exceptionDetails)throw Error(JSON.stringify(r.exceptionDetails));return r.result.value;}
async function waitFor(expression) {for(let n=0;n<100;n++){if(await evaluate(expression))return;await sleep(75);}throw Error(expression+"\n"+await evaluate("document.body.innerText"));}
const {readFile,writeFile}=await import("node:fs/promises");
const {execFileSync}=await import("node:child_process");
const {randomUUID}=await import("node:crypto");
const {strict:assert}=await import("node:assert");
const run=process.argv[2];
const credentials=JSON.parse(await readFile(run+"/browser-fixture.json","utf8"));
const env=Object.fromEntries((await readFile(run+"/local.env","utf8")).trim().split("\n").map(line=>line.split("=")));
const args=["compose","--env-file",run+"/local.env","-p","metro-91-t6-repeat","-f","deploy/docker-compose.local.yml"];
function compose(...cmd) {console.log("docker compose … "+cmd.join(" "));return execFileSync("docker",[...args,...cmd],{encoding:"utf8"}).trim();}
const rabbitHeaders={Authorization:"Basic "+Buffer.from(env.RABBITMQ_USER+":"+env.RABBITMQ_PASSWORD).toString("base64")};
async function rabbit(path,body) {
  const r=await fetch("http://127.0.0.1:15672/api/"+path,{
    headers:{...rabbitHeaders,"Content-Type":"application/json"},
    method:body?"POST":"GET",body:body?JSON.stringify(body):undefined,signal:AbortSignal.timeout(5000),
  });
  assert.ok(r.ok,`RabbitMQ API ${path}: ${r.status}`);
  return r.json();
}
async function queue() {
  const state=await rabbit("queues/%2F/notification.events");
  return {ready:state.messages_ready, unacked:state.messages_unacknowledged,consumers:state.consumers};
}
async function until(fn,label) {
  for(let n=0;n<40;n++) { const hit=await fn();if(hit)return hit;await sleep(1000); }
  throw Error("Timed out: "+label);
}
async function api(path) {
  const r=await send("Runtime.evaluate",{expression:`(async()=>{const r=await fetch(${JSON.stringify(path)},{cache:"no-store"});return {status:r.status,body:await r.json()};})()`,awaitPromise:true,returnByValue:true});
  if(r.exceptionDetails)throw Error("Browser request failed: "+path);
  return r.result.value;
}
async function clickNav(label) {
  await evaluate(`[...document.querySelectorAll("nav button, nav a")].find(x => x.textContent.trim() === ${JSON.stringify(label)}).click()`);
}
const notice="/api/notification/notifications";
const date=new Intl.DateTimeFormat("en-CA",{timeZone:"Europe/Lisbon",year:"numeric",month:"2-digit",day:"2-digit"}).format(new Date());
async function shot(name) {
  await evaluate('window.scrollTo(0,0)');
  const clip=await evaluate('(() => {const r=document.querySelector(".notifications").getBoundingClientRect();return {x:r.x,y:r.y,width:r.width,height:r.height,scale:1};})()');
  const result=await send("Page.captureScreenshot",{format:"png",clip,captureBeyondViewport:true});
  await writeFile(run+"/"+name,Buffer.from(result.data,"base64"));
}
let restore=false;
try {
  await send("Page.enable");
  await send("Network.enable");
  const responses=[];
  socket.addEventListener("message",({data})=>{
    const event=JSON.parse(data);
    if(event.method==="Network.responseReceived") responses.push(event.params.response);
  });
  await send("Page.navigate",{url:"https://localhost:8443/"});
  await waitFor('location.origin === "https://localhost:8443" && !!document.querySelector("nav")');
  const login=await send("Runtime.evaluate",{expression:`(async () => {
    const {csrf_token}=await (await fetch("/api/auth/csrf")).json();
    const res=await fetch("/api/auth/login",{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf_token},body:JSON.stringify(${JSON.stringify(credentials)})});
    return res.status;
  })()`,awaitPromise:true,returnByValue:true});
  assert.ok([200,204].includes(login.result.value));
  await send("Page.reload");
  await waitFor('[...document.querySelectorAll("nav a,nav button")].some(x=>x.textContent.trim()==="Notifications")');
  await clickNav("Notifications");
  await waitFor('document.body?.innerText.includes("You have no notifications yet.")');
  const session=await api("/api/auth/session");
  const subs=await api("/api/notification/subscriptions");
  const baseline=await api(notice);
  assert.equal(session.body.role,"PASSENGER");
  assert.equal(baseline.status,200);
  assert.equal(baseline.body.length,0);
  const target=subs.body.find(x=>x.target_type==="TRIP_INSTANCE");
  assert.ok(target);
  const tripId=target.target_id;
  const timeline=await api("/api/trips/"+tripId+"/stop-schedules");
  const lines=await api("/api/lines");
  const line=lines.body.find(x=>x.code==="L1");
  const trips=await api("/api/trips?date="+date+"&line_id="+line.id);
  const trip=trips.body.find(x=>x.id===tripId);
  assert.ok(trip?.trip_template_id);
  console.log("Baseline passenger (test UUID), matching subscription, count:",session.body.user_id,target.id,baseline.body.length);
  const before=await until(async()=>{const st=await queue();return st.ready===0 && st.unacked===0 && st.consumers===1 && st;},"healthy empty queue");
  console.log("Queue before outage",JSON.stringify(before));

  restore=true;
  compose("stop","notification");
  console.log(compose("ps","-a","--format","{{.Service}} {{.State}}"));
  console.log(compose("exec","-T","rabbitmq","rabbitmq-diagnostics","-q","ping"));
  responses.length=0;
  await send("Page.reload");
  await waitFor('document.body?.innerText.includes("Notifications are temporarily unavailable.")');
  const outage=responses.find(r=>new URL(r.url).pathname===notice && r.status===503);
  assert.ok(outage,"Expected fresh WebApp Notification HTTP 503");
  console.log("Outage Notifications HTTP",outage.status,"UI:",await evaluate('document.querySelector(".notifications").innerText.replaceAll("\\n"," | ")'));
  await shot("t2-notification-unavailable.png");
  await clickNav("Network");
  await waitFor('!!document.querySelector(".network-browse-stops")');
  await evaluate('document.querySelector(".network-browse-stops").click()');
  await waitFor('[...document.querySelectorAll("button")].some(x=>x.textContent.includes("Coimbra-B"))');
  await evaluate('[...document.querySelectorAll("button")].find(x=>x.textContent.includes("Coimbra-B")).click()');
  await waitFor('!!document.querySelector("#network-scheduled-services tbody tr")');
  const networkStatuses=responses.filter(r=>/\/api\/(lines|stops)/.test(new URL(r.url).pathname)&&r.status===200).map(r=>[new URL(r.url).pathname,r.status]);
  assert.ok(networkStatuses.some(([path])=>path.endsWith("/schedules")) && networkStatuses.some(([path])=>path==="/api/lines"||path==="/api/stops"));
  console.log("During outage: Chromium shows Coimbra-B timetable; fresh API requests",JSON.stringify(networkStatuses));
  const idle=await until(async()=>{const st=await queue();return st.ready===0 && st.unacked===0 && st.consumers===0 && st;},"offline queue baseline");
  console.log("Queue while stopped, before publish",JSON.stringify(idle));
  const event=JSON.parse(await readFile("contracts/events/examples/TripDelayed.json","utf8"));
  Object.assign(event,{event_id:randomUUID(),occurred_at:new Date().toISOString()});
  Object.assign(event.payload,{
    disruption_id:randomUUID(),trip_instance_id:trip.id,trip_template_id:trip.trip_template_id,line_id:line.id,
    service_date:date,departure_time:trip.departure_time.slice(0,5),
    stop_ids:[timeline.body.stops[0].stop_id],description:"Issue #91 T6 consumer-outage repeat",delay_minutes:10,
  });
  await writeFile(run+"/t2-event.json",JSON.stringify(event,null,2)+"\n");
  const published=await rabbit("exchanges/%2F/metro.events/publish",{
    properties:{delivery_mode:2,content_type:"application/json"},routing_key:"TripDelayed",payload:JSON.stringify(event),payload_encoding:"string",
  });
  assert.equal(published.routed,true);
  const queued=await until(async()=>{const st=await queue();return st.ready===1 && st.consumers===0 && st;},"queued event");
  console.log("Published persistent TripDelayed",JSON.stringify(event),"queue",JSON.stringify(queued));
  compose("start","notification");
  await until(async()=>{try {const r=await fetch("http://localhost:8082/health",{signal:AbortSignal.timeout(2000)});return r.ok && (await r.json()).broker==="connected";}catch{return false;}},"Notification broker connection");
  const delivered=await until(async()=>{const result=await api(notice);
    return result.status===200 && result.body.find(x=>x.disruption_id===event.payload.disruption_id && x.status==="SENT");
  },"SENT notification for the authenticated passenger");
  assert.equal((await api("/api/auth/session")).body.user_id,session.body.user_id);
  const list=await api(notice);
  assert.equal(list.body.length,1);
  await clickNav("Notifications");
  await waitFor('document.body?.innerText.includes("Trip delayed") && document.body?.innerText.includes("10 minutes late")');
  await shot("t2-notification-recovered.png");
  const drained=await until(async()=>{const st=await queue();return st.ready===0 && st.unacked===0 && st.consumers===1 && st;},"drained queue");
  const dlq=await rabbit("queues/%2F/notification.events.dlq");
  assert.equal(dlq.messages,0);
  console.log("Recovered passenger HTTP 200, one SENT notification",JSON.stringify(delivered),"queue",JSON.stringify(drained),"DLQ",dlq.messages);
  console.log("Chromium rendered the matching notification after recovery.");
  restore=false;
} finally {
  if(restore) console.log(compose("start","notification"));
  socket.close();
}
