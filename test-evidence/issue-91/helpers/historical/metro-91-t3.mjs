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
const args=["compose","--env-file",run+"/local.env","-p","metro-91-t1-updated","-f","deploy/docker-compose.local.yml"];
function compose(...cmd) {console.log("docker compose … "+cmd.join(" "));return execFileSync("docker",[...args,...cmd],{encoding:"utf8"}).trim();}
async function api(path) {
  const r=await send("Runtime.evaluate",{expression:`(async()=>{const r=await fetch(${JSON.stringify(path)},{cache:"no-store"});return {status:r.status,body:await r.json()};})()`,awaitPromise:true,returnByValue:true});
  if(r.exceptionDetails)throw Error("Browser request failed: "+path);
  return r.result.value;
}
async function clickNav(label) {
  await evaluate(`[...document.querySelectorAll("nav button, nav a")].find(x => x.textContent.trim() === ${JSON.stringify(label)}).click()`);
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
  async function healthy(port) {
    for(let i=0;i<35;i++) {
      try {
        const response=await fetch(`http://localhost:${port}/health`,{signal:AbortSignal.timeout(2000)});
        if(response.ok) {
          const body=await response.json();
          if(body.status==="ok" && (port!==8082||body.broker==="connected")) return body;
        }
      } catch { }
      await sleep(500);
    }
    throw Error(`Timed out waiting for health on port ${port}`);
  }
  async function shot(selector,name) {
    await evaluate('window.scrollTo(0,0)');
    const clip=await evaluate(`(() => {const r=document.querySelector(${JSON.stringify(selector)}).getBoundingClientRect();return {x:r.x,y:r.y,width:r.width,height:r.height,scale:1};})()`);
    const result=await send("Page.captureScreenshot",{format:"png",clip,captureBeyondViewport:true});
    await writeFile(run+"/"+name,Buffer.from(result.data,"base64"));
  }
  const endpoint="/api/ticketing/ticket-types";
  const initialNotification=await healthy(8082);
  assert.equal((await api("/api/auth/session")).body.role,"PASSENGER");
  assert.equal((await api("/api/notification/notifications")).status,200);
  await healthy(5001);
  await clickNav("Tickets");
  await waitFor('!!document.querySelector("#store-title") && document.querySelectorAll("main .cards .card").length === 4');
  console.log("Baseline: Notification",JSON.stringify(initialNotification),"passenger Notification HTTP 200; four ticket cards.");

  restore=true;
  compose("stop","ticketing");
  console.log(compose("ps","-a","--format","{{.Service}} {{.State}}"));
  assert.equal((await healthy(8082)).broker,"connected");
  assert.equal((await api("/api/notification/notifications")).status,200);
  responses.length=0;
  await send("Page.reload");
  await waitFor('document.body?.innerText.includes("Tickets are temporarily unavailable.")');
  assert.ok(responses.some(r=>new URL(r.url).pathname===endpoint && r.status===503));
  const alert='main [role="alert"]';
  console.log("Outage catalogue HTTP 503; UI:",await evaluate(`document.querySelector(${JSON.stringify(alert)}).innerText.replaceAll("\\n"," | ")`));
  await shot(alert,"t3-ticketing-unavailable.png");

  await clickNav("Network");
  await waitFor('!!document.querySelector(".network-browse-stops")');
  await evaluate('document.querySelector(".network-browse-stops").click()');
  await waitFor('[...document.querySelectorAll("button")].some(x => x.textContent.includes("Coimbra-B"))');
  await evaluate('[...document.querySelectorAll("button")].find(x => x.textContent.includes("Coimbra-B")).click()');
  await waitFor('!!document.querySelector("#network-scheduled-services tbody tr")');
  const networkStatuses=responses.filter(r=>/\/api\/(lines|stops)/.test(new URL(r.url).pathname)&&r.status===200).map(r=>[new URL(r.url).pathname,r.status]);
  assert.ok(networkStatuses.some(([path])=>path.endsWith("/schedules")) && networkStatuses.some(([path])=>path==="/api/lines"||path==="/api/stops"));
  console.log("Outage network and Coimbra-B timetable HTTP 200:",JSON.stringify(networkStatuses));
  await clickNav("Tickets");
  await waitFor('document.body?.innerText.includes("Tickets are temporarily unavailable.")');

  compose("start","ticketing");
  await healthy(5001);
  let ready=false;
  for(let i=0;i<12;i++){
    const probe=Number(execFileSync("curl",["-ksS","--max-time","8","-o","/dev/null","-w","%{http_code}","https://localhost:8443"+endpoint],{encoding:"utf8"}));
    console.log("Recovery readiness via Core proxy HTTP",probe);
    if(probe===200){ready=true;break;}
    await sleep(500);
  }
  assert.ok(ready,"Core proxy must be ready before retry");
  responses.length=0;
  await evaluate('document.querySelector("main [role=alert] button").click()');
  await waitFor('!!document.querySelector("#store-title") && document.querySelectorAll("main .cards .card").length===4');
  assert.ok(responses.some(r=>new URL(r.url).pathname===endpoint && r.status===200));
  assert.equal(await evaluate('document.querySelectorAll("main .card button:not(:disabled)").length'),4);
  console.log("Clicked Try again: fresh catalogue HTTP 200, four ticket cards and four enabled Buy ticket controls.");
  await shot("main section[aria-labelledby=store-title]","t3-ticketing-recovered.png");
  assert.equal((await healthy(8082)).broker,"connected");
  restore=false;
} finally {
  if(restore) console.log(compose("start","ticketing"));
  socket.close();
}
