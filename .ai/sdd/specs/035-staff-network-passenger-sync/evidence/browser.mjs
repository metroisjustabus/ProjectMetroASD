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
const [run,phase]=process.argv.slice(2);
const state=JSON.parse(await readFile(run+"/state.json","utf8"));
const credentials=JSON.parse(await readFile(run+"/passenger.json","utf8"));
const origin="https://localhost:8443";
async function navigate(path,loaded) {
  await send("Page.navigate",{url:origin+path});
  await waitFor(`location.pathname+location.search === ${JSON.stringify(path)} && (${loaded})`);
}
async function screenshot(name) {
  const shot=await send("Page.captureScreenshot",{format:"png"});
  await writeFile(run+"/"+phase+"-"+name+".png",Buffer.from(shot.data,"base64"));
}
function report(name,value) {console.log(JSON.stringify({phase,name,value}));}
try {
  await send("Page.enable");
  await send("Network.enable");
  await send("Network.setCacheDisabled",{cacheDisabled:true});
  await send("Emulation.setDeviceMetricsOverride",{width:1440,height:1000,deviceScaleFactor:1,mobile:false});
  if (phase==="before" || process.env.T1_LOGIN==="1") {
    await navigate("/",'!!document.querySelector("nav")');
    const login=await send("Runtime.evaluate",{expression:`(async () => {
      const {csrf_token}=await (await fetch("/api/auth/csrf")).json();
      const res=await fetch("/api/auth/login",{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":csrf_token},body:JSON.stringify(${JSON.stringify(credentials)})});
      return res.status;
    })()`,awaitPromise:true,returnByValue:true});
    if(login.result.value!==200) throw Error("Passenger browser login failed: "+login.result.value);
  }
  if (phase==="cancel") {
    await navigate("/notifications",'document.body?.innerText.includes("T1 road closure fixture.")');
    report("notification",await evaluate('document.querySelector("main").innerText'));
    await screenshot("notice");
  } else {
    await navigate("/map",'!!document.querySelector(".mapbox svg [data-stop]")');
    report("network-map",await evaluate(`({
      markers:[...document.querySelectorAll(".mapbox [data-stop]")].map(x=>x.dataset.stop),
      removedMarker:!!document.querySelector(${JSON.stringify(`[data-stop="${state.removed.code}"]`)}),
      newMarker:!!document.querySelector('[data-stop="T1NEW035"]'),
      fallback:document.querySelector("main").innerText.split("\\n").filter(x=>x.includes("T1 New Stop")),
      l3Paths:[...document.querySelectorAll('.mapbox polyline[stroke="#6BB33F"]')].map(e=>e.getAttribute("points")),
      stopLists:[...document.querySelectorAll(".map-lines section")].map(e=>[e.getAttribute("aria-label"),[...e.querySelectorAll("li")].map(x=>x.textContent)])
    })`));
    await screenshot("map");
    await navigate("/lines?line=L3",'!!document.querySelector(".diag-stop")');
    report("line-diagram",await evaluate('[...document.querySelectorAll(".diag-stop")].map(x=>x.textContent)'));
    await screenshot("line");
    for(const code of ["L2","L3"]) {
      for(const [direction,t] of Object.entries(phase==="effective"?state[code].generated:state[code].published)) {
        await navigate("/trips/"+t.id,'!!document.querySelector(".stop-row")');
        report(code+"-"+direction,await evaluate(`({
          url:location.pathname,hero:document.querySelector(".tracking-hero").innerText,
          stops:[...document.querySelectorAll(".stop-row")].map(x=>{const time=x.querySelector("time");return [x.querySelector(".stop-name").textContent,time?.dateTime,time?.textContent];})
        })`));
        if(direction==="OUTBOUND") await screenshot(code+"-tracking");
      }
    }
  }
} finally {socket.close();}
