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
try {
  await send("Page.enable");
  await send("Page.navigate", {url:"https://localhost:8443/"});
  await waitFor('[...document.querySelectorAll("nav button")].some(x => x.textContent.trim() === "Network")');
  await evaluate('[...document.querySelectorAll("nav button")].find(x => x.textContent.trim() === "Network").click()');
  await waitFor('!!document.querySelector(".network-browse-stops")');
  await evaluate('document.querySelector(".network-browse-stops").click()');
  await waitFor('[...document.querySelectorAll("button")].some(x => x.textContent.includes("Coimbra-B"))');
  await evaluate('[...document.querySelectorAll("button")].find(x => x.textContent.includes("Coimbra-B")).click()');
  await waitFor('!!document.querySelector("#network-scheduled-services tbody tr")');
  console.log("Chromium HTTPS: Network → Coimbra-B → Scheduled services; timetable rows visible");
} finally { socket.close(); }
