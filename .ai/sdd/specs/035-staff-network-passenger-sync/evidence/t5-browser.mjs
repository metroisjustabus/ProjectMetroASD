import assert from "node:assert/strict";
import { chmod, readFile, writeFile } from "node:fs/promises";
import { setTimeout as sleep } from "node:timers/promises";

const [run] = process.argv.slice(2);
const origin = "https://localhost:8443";
const debug = "http://127.0.0.1:19532";
const tabs = await (await fetch(debug + "/json/list")).json();
const passengerTab = tabs.find(tab => tab.type === "page");
const staffTab = (await (await fetch("http://127.0.0.1:19533/json/list")).json()).find(tab => tab.type === "page");

async function attach(tab) {
  const socket = new WebSocket(tab.webSocketDebuggerUrl);
  await new Promise(resolve => socket.addEventListener("open", resolve, { once: true }));
  let id = 0;
  const pending = new Map();
  socket.addEventListener("message", event => {
    const message = JSON.parse(event.data);
    const task = pending.get(message.id);
    if (!task) return;
    pending.delete(message.id);
    if (message.error) task.reject(Error(JSON.stringify(message.error)));
    else task.resolve(message.result);
  });
  const send = (method, params = {}) => new Promise((resolve, reject) => {
    pending.set(++id, { resolve, reject });
    socket.send(JSON.stringify({ id, method, params }));
  });
  const evaluate = async expression => {
    const r = await send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
    if (r.exceptionDetails) throw Error(r.exceptionDetails.exception?.description ?? JSON.stringify(r.exceptionDetails));
    return r.result.value;
  };
  const wait = async expression => {
    for (let n = 0; n < 120; n++) {
      const result = await evaluate(expression);
      if (result) return result;
      await sleep(100);
    }
    throw Error(expression + "\n" + await evaluate("document.body.innerText"));
  };
  const navigate = async (path, ready) => {
    await send("Page.navigate", { url: origin + path });
    await wait(`location.pathname + location.search + location.hash === ${JSON.stringify(path)} && (${ready})`);
  };
  const screenshot = async name => {
    await evaluate("document.fonts.ready.then(() => true)");
    const shot = await send("Page.captureScreenshot", { format: "png" });
    await writeFile(run + "/" + name + ".png", Buffer.from(shot.data, "base64"));
  };
  await send("Page.enable");
  await send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });
  return { socket, send, evaluate, wait, navigate, screenshot };
}

const passenger = await attach(passengerTab);
const staff = await attach(staffTab);
const credentials = JSON.parse(await readFile(run + "/staff.json", "utf8"));
const report = (stage, data) => console.log(JSON.stringify({ stage, ...data }));

async function loadMap(stage) {
  await passenger.navigate("/map", '!!document.querySelector(".mapbox svg [data-stop]")');
  const data = await passenger.evaluate(`(() => {
    const svg = document.querySelector(".mapbox svg");
    const markers = Object.fromEntries([...svg.querySelectorAll("[data-stop]")].map(group => {
      const m = group.firstElementChild;
      const center = m.tagName === "circle"
        ? [Number(m.getAttribute("cx")), Number(m.getAttribute("cy"))]
        : [Number(m.getAttribute("x")) + Number(m.getAttribute("width")) / 2,
           Number(m.getAttribute("y")) + Number(m.getAttribute("height")) / 2];
      return [group.dataset.stop, { name: group.querySelector("text").textContent, center, shape: m.tagName }];
    }));
    const paths = Object.fromEntries(["L1", "L2", "L3", "L4"].map(code => [code,
      [...svg.querySelectorAll('[data-line="' + code + '"]')].map(e => e.getAttribute("points").split(" "))
    ]));
    const lists = Object.fromEntries([...document.querySelectorAll(".map-lines section")]
      .map(e => [e.getAttribute("aria-label"), [...e.querySelectorAll("li")].map(li => li.textContent)]));
    return { markers, paths, lists, viewBox: svg.getAttribute("viewBox") };
  })()`);
  report(stage, { ...data, markers: Object.fromEntries(Object.entries(data.markers).filter(([code]) =>
    ["STOP_01", "STOP_02", "STOP_03", "STOP_34", "T5NEW035"].includes(code))) });
  await passenger.screenshot(stage);
  return data;
}

async function loadLine(stage, code) {
  await passenger.navigate("/lines?line=" + code, '!!document.querySelector(".diag-stop")');
  const data = await passenger.evaluate(`(() => {
    const svg = document.querySelector(".strip svg");
    const stops = [...svg.querySelectorAll("[data-stop]")].map(g => ({
      code: g.dataset.stop, label: g.querySelector(".diag-stop").textContent,
      otherLines: [...g.querySelectorAll(".diag-line-code")].map(e => e.textContent),
      shape: g.firstElementChild.tagName,
      x: g.firstElementChild.tagName === "circle" ? Number(g.firstElementChild.getAttribute("cx"))
        : Number(g.firstElementChild.getAttribute("x")) + Number(g.firstElementChild.getAttribute("width")) / 2,
      y: g.firstElementChild.tagName === "circle" ? Number(g.firstElementChild.getAttribute("cy"))
        : Number(g.firstElementChild.getAttribute("y")) + Number(g.firstElementChild.getAttribute("height")) / 2,
    }));
    const track = svg.querySelector("line[data-line]");
    return { stops, track: ["x1", "x2", "y1", "y2"].map(n => Number(track.getAttribute(n))),
      accessible: [...document.querySelectorAll(".diag ol li")].map(e => e.textContent) };
  })()`);
  report(stage, data);
  if (code === "L2") {
    await passenger.evaluate(`document.querySelector(".strip").scrollLeft = Math.max(0, ${data.stops.find(s => s.code === "STOP_34").x} - 360)`);
  }
  await passenger.screenshot(stage);
  return data;
}

const field = async (label, value) => staff.evaluate(`(() => {
  const el = [...document.querySelectorAll("input,select")].find(e =>
    e.getAttribute("aria-label") === ${JSON.stringify(label)} || e.labels?.[0]?.firstChild.textContent.trim() === ${JSON.stringify(label)});
  if (!el) throw Error("missing field " + ${JSON.stringify(label)});
  const proto = el.tagName === "SELECT" ? HTMLSelectElement.prototype : HTMLInputElement.prototype;
  Object.getOwnPropertyDescriptor(proto, "value").set.call(el, ${JSON.stringify(value)});
  el.dispatchEvent(new Event(el.tagName === "SELECT" ? "change" : "input", { bubbles: true }));
  return true;
})()`);
const click = async name => staff.evaluate(`(() => {
  const button = [...document.querySelectorAll("button")].find(e => e.textContent.trim() === ${JSON.stringify(name)});
  if (!button) throw Error("missing button " + ${JSON.stringify(name)});
  button.click();
  return true;
})()`);
const save = async () => {
  await click("Save changes");
  await staff.wait('[...document.querySelectorAll("button")].some(b=>b.textContent === "Confirm change")');
  await click("Confirm change");
};
const selected = async (label, code) => staff.wait(`[...document.querySelectorAll(${JSON.stringify('select[aria-label="' + label + '"] option')})]
  .find(o => o.textContent.startsWith(${JSON.stringify(code + " ·")}))?.value`);

const config = Object.fromEntries((await readFile(run + "/local.env", "utf8")).trim().split("\n").map(line => line.split("=")));
const broker = async (method, path, body) => {
  const response = await fetch("http://127.0.0.1:19572/api/" + path, {
    method,
    headers: {
      "Authorization": "Basic " + Buffer.from(config.RABBITMQ_USER + ":" + config.RABBITMQ_PASSWORD).toString("base64"),
      "Content-Type": "application/json",
    },
    body: JSON.stringify(body),
  });
  assert.ok(response.ok, path + " " + response.status);
  if (response.status === 200) return response.json();
};
const login = async (browser, creds, role, signup = false) => {
  await browser.navigate("/map", '!!document.querySelector(".mapbox svg [data-stop]")');
  const actual = await browser.evaluate(`(async () => {
    const csrf = async () => (await (await fetch("/api/auth/csrf")).json()).csrf_token;
    const send = async endpoint => fetch("/api/auth/" + endpoint, {
      method: "POST",
      headers: {"Content-Type": "application/json", "X-CSRF-Token": await csrf()},
      body: JSON.stringify(${JSON.stringify(creds)}),
    });
    if (${signup}) { const result = await send("signup"); if (!result.ok) throw Error("Signup failed: " + result.status); }
    const result = await send("login");
    if (!result.ok) throw Error("Login failed: " + result.status);
    return (await result.json()).role;
  })()`);
  assert.equal(actual, role);
};
const api = async (browser, path, method = "GET", data, expected = 200) => {
  const result = await browser.evaluate(`(async () => {
    const method = ${JSON.stringify(method)};
    const headers = {};
    if (method !== "GET") {
      const csrf = await (await fetch("/api/auth/csrf")).json();
      headers["Content-Type"] = "application/json";
      headers["X-CSRF-Token"] = csrf.csrf_token;
    }
    const response = await fetch(${JSON.stringify(path)}, { method, headers, body: ${JSON.stringify(JSON.stringify(data))} });
    return { status: response.status, body: await response.json() };
  })()`);
  assert.equal(result.status, expected, path + " " + JSON.stringify(result.body));
  return result.body;
};
const firstTrip = async (line, date, direction) => {
  const trips = await api(passenger, "/api/trips?date=" + date + "&line_id=" + line.id);
  return trips.find(trip => trip.direction === direction);
};
const tripPath = trip => "/api/trips/" + trip.id;
const snapshots = async (lines, date) => {
  const result = {};
  for (const code of ["L2", "L3"]) {
    for (const direction of ["OUTBOUND", "INBOUND"]) {
      const trip = await firstTrip(lines[code], date, direction);
      assert.ok(trip);
      result[code + "-" + direction] = {
        trip, tracking: await api(passenger, tripPath(trip)),
        schedules: await api(passenger, tripPath(trip) + "/stop-schedules"),
      };
    }
  }
  return result;
};
const timeline = async (stage, trip, date, direction) => {
  await passenger.navigate("/trips/" + trip.id, '!!document.querySelector(".stop-row")');
  const dom = await passenger.evaluate(`({
    hero: document.querySelector(".tracking-hero").innerText,
    stops: [...document.querySelectorAll(".stop-row")].map(row => [
      row.querySelector(".stop-name").textContent, row.querySelector("time")?.textContent, row.querySelector("time")?.dateTime,
    ]),
  })`);
  report(stage, { trip: trip.id, expectedServiceDate: date, expectedDirection: direction, visibleDate: dom.hero.includes(date), ...dom });
  await passenger.screenshot(stage);
};
const minutes = tracking => {
  const base = Date.parse(tracking.stops[0].scheduled_arrival_utc);
  return tracking.stops.map(stop => (Date.parse(stop.scheduled_arrival_utc) - base) / 60000);
};
const staffRoute = line => "/api/staff/network/lines/" + line.id + "/route";

try {
  await login(passenger, { email: "passenger-t5-" + crypto.randomUUID().slice(0, 8) + "@example.test", password: crypto.randomUUID() }, "PASSENGER", true);
  await login(staff, credentials, "STAFF");
  await staff.navigate("/lines", '!!document.querySelector(".diag-stop")');
  const lines = Object.fromEntries((await api(passenger, "/api/lines")).map(line => [line.code, line]));
  const originalRoutes = Object.fromEntries(await Promise.all(["L2", "L3"].map(async code => [
    code, await api(staff, staffRoute(lines[code])),
  ])));
  const effectiveDate = originalRoutes.L3.first_eligible_date;
  assert.equal(originalRoutes.L2.first_eligible_date, effectiveDate);
  const publishedDate = new Date(Date.parse(effectiveDate) - 86400000).toISOString().slice(0, 10);
  const control = await firstTrip(lines.L2, publishedDate, "INBOUND");
  const controlPath = tripPath(control);
  const controlSchedules = await api(passenger, controlPath + "/stop-schedules");
  const controlDisruption = await api(staff, controlPath + "/disruptions", "POST", {
    type: "CANCELLATION", first_stop_schedule_id: controlSchedules.stops[0].id,
    description: "T5 published-trip preservation fixture.",
  }, 201);
  assert.equal(controlDisruption.trip_status, "CANCELLED");
  const disruptionBefore = await api(passenger, controlPath + "/disruptions");
  report("published-control disruption", { trip: control.id, disruptionBefore });
  const before = await snapshots(lines, publishedDate);
  report("published-before", { publishedDate, lines, trips: before });
  await timeline("t5-published-l2", before["L2-OUTBOUND"].trip, publishedDate, "OUTBOUND");
  await timeline("t5-published-l3", before["L3-OUTBOUND"].trip, publishedDate, "OUTBOUND");
  assert.deepEqual(await api(passenger, "/api/trips?date=" + effectiveDate), []);
  const routeReads = async () => Object.fromEntries(await Promise.all(["L2", "L3"].map(async code => [code, await api(passenger, "/api/lines/" + lines[code].id + "/stops")])));
  const publicBefore = await routeReads();
  report("public routes before", { routes: publicBefore });
  const mapBefore = await loadMap("t5-before-map");
  const lineBefore = await loadLine("t5-before-l3", "L3");
  assert.equal(mapBefore.markers.STOP_34.shape, "rect");
  assert.equal(mapBefore.markers.STOP_02.name, "Casa do Sal");
  assert.ok(lineBefore.stops.find(s => s.code === "STOP_34").otherLines.includes("L2"));
  assert.equal(mapBefore.markers.T5NEW035, undefined);

  await staff.navigate("/#/staff/network", 'document.body?.innerText.includes("Network management")');
  await click("Stops");
  await staff.wait('!!document.querySelector(\'select[aria-label="Stop to edit"]\')');
  await field("Code", "T5NEW035");
  await field("Name", "Mondego Gate");
  await field("Zone", "Z1");
  await save();
  const addedId = await selected("Stop to edit", "T5NEW035");
  const casaId = await selected("Stop to edit", "STOP_02");
  const sharedId = await selected("Stop to edit", "STOP_34");
  await field("Stop to edit", casaId);
  await staff.wait('[...document.querySelectorAll("input")].some(i=>i.value==="Casa do Sal")');
  await field("Name", "Casa do Sal Norte");
  await save();
  await staff.wait('[...document.querySelectorAll(\'select[aria-label="Stop to edit"] option\')].some(o=>o.textContent.includes("Casa do Sal Norte"))');

  await click("Route");
  const l3Id = await selected("Select line", "L3");
  await field("Select line", l3Id);
  await staff.wait('!!document.querySelector(".route-occurrence")');
  const effective = await staff.evaluate('document.querySelector(\'input[type="date"]\').value');
  await staff.evaluate(`[...document.querySelectorAll(".route-occurrence")].find(row =>
    row.querySelector("select").value === ${JSON.stringify(sharedId)}).querySelector(".route-actions button:last-child").click()`);
  await click("Add stop");
  const count = await staff.evaluate('document.querySelectorAll(".route-occurrence").length');
  await field("Stop " + count, addedId);
  await staff.evaluate(`(() => {
    const row = () => [...document.querySelectorAll(".route-occurrence")];
    const index = row().findIndex(r => r.querySelector("select").value === ${JSON.stringify(casaId)});
    window.t5TargetIndex = index + 1;
  })()`);
  for (let index = count - 1; index > await staff.evaluate("window.t5TargetIndex"); index--) {
    await staff.evaluate(`document.querySelectorAll(".route-occurrence")[${index}].querySelector(".route-actions button").click()`);
  }
  await save();
  const confirmation = await staff.wait(`[...document.querySelectorAll('[role="status"]')].find(e =>
    e.textContent.includes("Route saved. Effective from ${effective}"))?.textContent`);
  await staff.wait(`(() => {
    const date = document.querySelector('[role="status"] time');
    if (!date) return false;
    const rect = date.getBoundingClientRect();
    return rect.top > document.querySelector("nav").getBoundingClientRect().bottom && rect.bottom < innerHeight;
  })()`);
  await staff.screenshot("t5-staff-date");
  report("staff-save", { effective, confirmation });

  assert.equal(effective, effectiveDate);
  const adminStops = await api(staff, "/api/staff/network/stops");
  const shared = adminStops.find(stop => stop.id === sharedId);
  const {name, zone, latitude, longitude} = shared;
  const rejected = await api(staff, "/api/staff/network/stops/" + sharedId, "PUT",
    {name, zone, latitude, longitude, is_active: false}, 409);
  report("shared-stop deactivation refused", { code: shared.code, rejected });
  await field("Select line", lines.L2.id);
  const aeminiumId = before["L2-OUTBOUND"].tracking.stops.find(stop => stop.name === "Aeminium").stop_id;
  const segment = await staff.wait(`(() => {
    const rows = [...document.querySelectorAll(".route-occurrence")];
    const index = rows.findIndex(row => row.querySelector("select").value === ${JSON.stringify(aeminiumId)});
    return index >= 0 ? { index, value: rows[index].querySelector("input").value } : null;
  })()`);
  assert.equal(segment.value, "2");
  await field("Minutes from previous stop " + (segment.index + 1), "5");
  await save();
  const timingConfirmation = await staff.wait(`[...document.querySelectorAll('[role="status"]')].find(e =>
    e.textContent.includes("Route saved. Effective from ${effective}"))?.textContent`);
  await staff.screenshot("t5-staff-timing-date");
  const saved = Object.fromEntries(await Promise.all(["L2", "L3"].map(async code => [
    code, (await api(staff, staffRoute(lines[code]))).entries.filter(entry => entry.valid_from === effective)
      .sort((a, b) => a.sequence_order - b.sequence_order),
  ])));
  assert.equal(saved.L2[segment.index].minutes_from_previous, 5);
  report("saved-route-versions", { effective, timingConfirmation, saved });
  assert.deepEqual(await api(passenger, "/api/trips?date=" + effective), []);

  const pending = await loadMap("t5-pending-map");
  assert.equal(pending.markers.T5NEW035, undefined);
  assert.equal(pending.markers.STOP_34.shape, "rect");
  assert.equal(pending.markers.STOP_02.name, "Casa do Sal Norte");
  await writeFile(run + "/clock/service-date", effective, { mode: 0o644 });
  await chmod(run + "/clock/service-date", 0o644);
  await passenger.wait(`fetch("/api/trips?date=${effective}")
    .then(r => r.json()).then(trips => trips.length > 0)`);
  await passenger.send("Page.addScriptToEvaluateOnNewDocument", { source: `{
    const BrowserDate = Date;
    const serviceTime = BrowserDate.parse("${effective}T12:00:00Z");
    window.Date = class extends BrowserDate {
      constructor(...args) { super(...(args.length ? args : [serviceTime])); }
      static now() { return serviceTime; }
    };
  }` });
  const map = await loadMap("t5-effective-map");
  const l3 = await loadLine("t5-effective-l3", "L3");
  const l2 = await loadLine("t5-effective-l2", "L2");

  assert.equal(map.markers.T5NEW035.name, "Mondego Gate");
  assert.equal(map.markers.T5NEW035.shape, "circle");
  assert.equal(map.markers.STOP_02.name, "Casa do Sal Norte");
  assert.equal(map.markers.STOP_34.shape, "circle");
  for (const [code, original] of Object.entries(mapBefore.markers)) {
    assert.deepEqual(map.markers[code].center, original.center, code + " position");
  }
  const point = code => map.markers[code].center.join(",");
  assert.ok(map.paths.L3.some(path => path.includes(point("T5NEW035")) &&
    path.includes(point("STOP_02")) && path.includes(point("STOP_03"))));
  assert.ok(map.paths.L2.some(path => path.includes(point("STOP_34"))));
  assert.ok(!map.paths.L3.some(path => path.includes(point("STOP_34"))));
  assert.ok(map.paths.L3.some(path => path.includes("364,290")),
    "the green path must bend visibly around the red marker");

  assert.ok(map.lists["Red Line"].includes("Loja do Cidadão"));
  assert.ok(!map.lists["Green Line"].includes("Loja do Cidadão"));
  assert.deepEqual(map.lists["Green Line"].slice(1,4), ["Casa do Sal Norte", "Mondego Gate", "Açude"]);

  assert.deepEqual(l3.stops.slice(1,4).map(s => s.label), ["Casa do Sal Norte", "Mondego Gate", "Açude"]);
  const newMark = l3.stops[2];
  assert.equal(newMark.shape, "circle");
  assert.equal(newMark.y, l3.track[2]);
  assert.ok(newMark.x > l3.track[0] && newMark.x < l3.track[1]);
  assert.ok(!l3.stops.some(s => s.code === "STOP_34"));
  assert.ok(!l3.accessible.some(s => s.includes("Loja do Cidadão")));
  const retained = l2.stops.find(s => s.code === "STOP_34");
  assert.equal(retained.shape, "circle");
  assert.deepEqual(retained.otherLines, []);
  assert.ok(l2.accessible.some(s => s.startsWith("Loja do Cidadão") && !s.includes("L3")));
  assert.ok(l3.accessible.some(s => s.startsWith("Mondego Gate")));
  const publicAfter = await routeReads();
  for (const code of ["L2", "L3"]) {
    assert.deepEqual(publicAfter[code].map(stop => stop.id), saved[code].map(entry => entry.stop_id));
  }
  report("public routes effective", { routes: publicAfter });
  const disruptionAfter = await api(passenger, controlPath + "/disruptions");
  assert.deepEqual(disruptionAfter, disruptionBefore);
  report("published-control disruption reread", { trip: control.id, disruptionAfter });
  const generated = await snapshots(lines, effective);
  const afterPublished = await snapshots(lines, publishedDate);
  for (const key of Object.keys(before)) {
    const immutable = snapshot => ({
      ...snapshot,
      tracking: { ...snapshot.tracking, stops: snapshot.tracking.stops.map(({ name, ...stop }) => stop) },
      schedules: { ...snapshot.schedules, stops: snapshot.schedules.stops.map(({ stop_name, name, ...stop }) => stop) },
    });
    assert.deepEqual(immutable(afterPublished[key]), immutable(before[key]), key);
    assert.notEqual(generated[key].trip.id, before[key].trip.id);
    const [code, direction] = key.split("-");
    const route = saved[code];
    const reversed = direction === "INBOUND";
    const ordered = reversed ? [...route].reverse() : route;
    const offsets = [0];
    for (let i = 1; i < ordered.length; i++) {
      offsets.push(offsets[i - 1] + (reversed ? ordered[i - 1] : ordered[i]).minutes_from_previous);
    }
    const tracking = generated[key].tracking;
    assert.deepEqual(tracking.stops.map(stop => stop.stop_id), ordered.map(entry => entry.stop_id));
    assert.deepEqual(minutes(tracking), offsets);
    if (code === "L2") {
      const original = before[key].tracking;
      assert.deepEqual(tracking.stops.map(stop => stop.stop_id), original.stops.map(stop => stop.stop_id));
      const ae = tracking.stops.findIndex(stop => stop.stop_id === aeminiumId);
      assert.deepEqual(offsets.map((value, i) => value - minutes(original)[i]),
        offsets.map((_, i) => i >= ae + Number(reversed) ? 3 : 0));
      report("L2 timing offsets", { direction, aeminiumIndex: ae, before: minutes(original), after: offsets });
    }
  }
  report("effective-trips-and-published-reread", { effective, generated, afterPublished });
  await timeline("t5-generated-l2", generated["L2-OUTBOUND"].trip, effective, "OUTBOUND");
  await timeline("t5-generated-l3", generated["L3-OUTBOUND"].trip, effective, "OUTBOUND");
  await timeline("t5-published-l2-reread", afterPublished["L2-OUTBOUND"].trip, publishedDate, "OUTBOUND");

  const queue = "spec035.t5.capture";
  await broker("PUT", "queues/%2F/" + queue, { durable: false });
  await broker("POST", "bindings/%2F/e/metro.events/q/" + queue, { routing_key: "TripCancelled", arguments: {} });
  const expected = [];
  for (const code of ["L2", "L3"]) {
    const { trip, schedules } = generated[code + "-OUTBOUND"];
    assert.equal(trip.departure_time, generated["L2-OUTBOUND"].trip.departure_time);
    await api(passenger, "/api/notification/subscriptions", "POST", { target_type: "LINE", target_id: lines[code].id }, 201);
    const description = "T5 road closure for " + code + ".";
    const change = await api(staff, tripPath(trip) + "/disruptions", "POST", {
      type: "CANCELLATION", first_stop_schedule_id: schedules.stops[0].id, description,
    }, 201);
    assert.equal(change.trip_status, "CANCELLED");
    expected.push(`The ${trip.departure_time.slice(0, 5)} trip on line ${code} on ${effective} has been cancelled. ${description}`);
    report("Staff cancellation", { code, tripId: trip.id, change });
  }
  const notices = () => api(passenger, "/api/notification/notifications");
  async function poll(check) {
    for (let i = 0; i < 80; i++) {
      const result = await check();
      if (result) return result;
      await sleep(250);
    }
    throw Error("Expected result did not arrive");
  }
  const received = await poll(async () => {
    const items = await notices();
    return items.length === 2 && items.every(item => item.status === "SENT") && items;
  });
  assert.deepEqual(received.map(item => item.message).sort(), [...expected].sort());
  report("Passenger notifications", { notifications: received });
  const events = [];
  await poll(async () => {
    const deliveries = await broker("POST", "queues/%2F/" + queue + "/get", {
      count: 10, ackmode: "ack_requeue_false", encoding: "auto", truncate: 50000,
    });
    events.push(...deliveries.map(item => JSON.parse(item.payload)));
    return events.length === 2;
  });
  assert.deepEqual(events.map(event => event.payload.line_code).sort(), ["L2", "L3"]);
  const publish = async event => assert.equal((await broker("POST", "exchanges/%2F/metro.events/publish", {
    routing_key: "TripCancelled", payload: JSON.stringify(event), payload_encoding: "string",
    properties: { content_type: "application/json", message_id: event.event_id },
  })).routed, true);
  for (const event of events) await publish(event);
  const sameDisruption = { ...events[0], event_id: crypto.randomUUID() };
  await publish(sameDisruption);
  const legacy = { ...events[0], event_id: crypto.randomUUID(),
    payload: { ...events[0].payload, disruption_id: crypto.randomUUID() },
  };
  delete legacy.payload.line_code;
  delete legacy.payload.description;
  await publish(legacy);
  expected.push(`The ${legacy.payload.departure_time.slice(0, 5)} trip on ${effective} has been cancelled.`);
  const final = await poll(async () => {
    const items = await notices();
    return items.length === 3 && items.every(item => item.status === "SENT") && items;
  });
  assert.deepEqual(final.map(item => item.message).sort(), [...expected].sort());
  assert.equal(final.find(item => item.message === expected[2]).disruption_id, legacy.payload.disruption_id);
  report("RabbitMQ replay and passenger results", { events, sameDisruption, legacy, notifications: final });
  await passenger.navigate("/notifications", `document.querySelector("main")?.innerText.includes(${JSON.stringify(expected[2])})`);
  const rendered = await passenger.evaluate('document.querySelector("main").innerText');
  for (const message of expected) assert.ok(rendered.includes(message), message);
  assert.equal((rendered.match(/has been cancelled\./g) ?? []).length, 3);
  report("Passenger WebApp notifications", { messages: expected });
  await passenger.screenshot("t5-notifications");
  report("result", { verified: true, effective });
} finally {
  passenger.socket.close();
  staff.socket.close();
}
