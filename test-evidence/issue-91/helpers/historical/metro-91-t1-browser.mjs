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
