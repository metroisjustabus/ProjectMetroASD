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
const {readFile}=await import("node:fs/promises");
const credentials=JSON.parse(await readFile(process.argv[2],"utf8"));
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
  if (login.exceptionDetails || ![200,204].includes(login.result.value)) throw Error("Real browser passenger login failed: "+login.result.value);
  await send("Page.reload");
  await waitFor('[...document.querySelectorAll("nav button, nav a")].some(x => x.textContent.trim() === "Notifications")');
  await evaluate('[...document.querySelectorAll("nav button, nav a")].find(x => x.textContent.trim() === "Notifications").click()');
  await waitFor('location.pathname === "/notifications" && document.body?.innerText.includes("You have no notifications yet.")');
  if(!responses.some(r=>new URL(r.url).pathname.endsWith("/notifications") && r.mimeType.includes("json") && r.status===200)) throw Error("No successful Notification API response observed");
  console.log("Chromium HTTPS: real passenger login, Notifications navigation, live JSON HTTP 200, healthy empty state");
  await evaluate('[...document.querySelectorAll("nav button, nav a")].find(x => x.textContent.trim() === "Network").click()');
  await waitFor('!!document.querySelector(".network-browse-stops")');
  await evaluate('document.querySelector(".network-browse-stops").click()');
  await waitFor('[...document.querySelectorAll("button")].some(x => x.textContent.includes("Coimbra-B"))');
  await evaluate('[...document.querySelectorAll("button")].find(x => x.textContent.includes("Coimbra-B")).click()');
  await waitFor('!!document.querySelector("#network-scheduled-services tbody tr")');
  console.log("Chromium HTTPS: Network → Coimbra-B → Scheduled services; timetable rows visible");
} finally {socket.close();}
