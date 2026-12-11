import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import App from "../../App.jsx";

const data = {
  lines: [{id:"line1",code:"L1",name:"Linha Azul",color:"#1f5fad",is_active:true}],
  stops: [{id:"a",code:"A",name:"Stop A",zone:"Z1",is_active:true},{id:"b",code:"B",name:"Stop B",zone:"Z1",is_active:true}],
  calendar: { first_eligible_date:"2027-01-01",day_types:[{id:"weekday",code:"WEEKDAY"}],exceptions:[],materialized_dates:[] },
};
afterEach(()=>{vi.unstubAllGlobals();history.replaceState(null,"","/");});

async function open(role="STAFF", savedRoute) {
  let route = {first_eligible_date:"2027-01-01",entries:[]};
  const fetch=vi.fn(async (url,options)=>{
    if(url==="/api/auth/session")return Response.json({user_id:"member",role});
    if(url==="/api/auth/csrf")return Response.json({csrf_token:"csrf"});
    if(url==="/api/staff/network/lines"&&options.method==="POST")return Response.json({id:"new",...JSON.parse(options.body)},{status:201});
    if(url==="/api/staff/network/lines"&&options.method==="GET")return Response.json(data.lines);
    if(url==="/api/staff/network/stops")return Response.json(data.stops);
    if(url==="/api/staff/network/calendar")return Response.json(data.calendar);
    if(url==="/api/staff/network/lines/line1/route"&&options.method==="GET")return Response.json(route);
    if (url === "/api/staff/network/lines/line1/route" && options.method === "PUT") {
      if (!savedRoute) return Response.json({error:"network_conflict",message:"Published trips prevent this change"},{status:409});
      route = savedRoute;
      return Response.json(route);
    }
    if(url.startsWith("/api/staff/network/schedules?"))return Response.json([]);
    if(url==="/api/staff/network/schedules"&&options.method==="POST")return Response.json({id:"dep",...JSON.parse(options.body)},{status:201});
    return Response.json([]);
  });
  vi.stubGlobal("fetch",fetch);
  history.replaceState(null,"","/#/staff/network");render(<App/>);
  return fetch;
}
function field(label,value){fireEvent.change(screen.getByLabelText(label),{target:{value}});}
function save(){fireEvent.click(screen.getByRole("button",{name:"Save changes"}));fireEvent.click(screen.getByRole("button",{name:"Confirm change"}));}

it("shows the Staff-only editor and requires explicit confirmation to create a line",async()=>{
  const fetch=await open();
  await screen.findByLabelText("Code");
  field("Code","L5");field("Name","New line");
  fireEvent.click(screen.getByRole("button",{name:"Save changes"}));
  expect(fetch.mock.calls.filter(([,options])=>options.method==="POST")).toHaveLength(0);
  fireEvent.click(screen.getByRole("button",{name:"Confirm change"}));
  await screen.findByText("Network changes saved.");
  const post=fetch.mock.calls.find(([url,options])=>url==="/api/staff/network/lines"&&options.method==="POST")[1];
  expect(JSON.parse(post.body)).toEqual({code:"L5",name:"New line",color:"#1F5FAD",is_active:false});
  expect(post.headers.get("X-CSRF-Token")).toBe("csrf");
});

it("sends an ordered route with repeated stops and shows conflicts without losing changes",async()=>{
  const fetch=await open();
  await screen.findByRole("tab",{name:"Route"});
  fireEvent.click(screen.getByRole("tab",{name:"Route"}));await screen.findByRole("option",{name:/L1/});field("Select line","line1");
  await screen.findByLabelText("Stop 1");
  field("Stop 1","a");field("Stop 2","b");field("Minutes from previous stop 2","7");
  fireEvent.click(screen.getByRole("button",{name:"Add stop"}));field("Stop 3","a");
  save();
  expect(await screen.findByRole("alert")).toHaveTextContent("Published trips prevent this change");
  expect(screen.getByLabelText("Stop 3")).toHaveValue("a");
  const request=fetch.mock.calls.find(([url,opt])=>url.endsWith("/route")&&opt.method==="PUT")[1];
  expect(JSON.parse(request.body)).toEqual({valid_from:"2027-01-01",stops:[{stop_id:"a",minutes_from_previous:0,distance_km:null},{stop_id:"b",minutes_from_previous:7,distance_km:null},{stop_id:"a",minutes_from_previous:2,distance_km:null}]});
});

it("allows a capacity and direction on a dated departure",async()=>{
  const fetch=await open();
  await screen.findByRole("tab",{name:"Schedules"});
  fireEvent.click(screen.getByRole("tab",{name:"Schedules"}));await screen.findByRole("option",{name:/L1/});field("Select line","line1");
  await screen.findByLabelText("Departure time (Lisbon)");
  field("Day type","weekday");field("Capacity (places)","40");field("Direction","INBOUND");field("Effective from","2027-01-01");
  save();
  await waitFor(()=>expect(fetch.mock.calls.some(([url,opt])=>url==="/api/staff/network/schedules"&&opt.method==="POST")).toBe(true));
  const request=fetch.mock.calls.find(([url,opt])=>url==="/api/staff/network/schedules"&&opt.method==="POST")[1];
  expect(JSON.parse(request.body)).toMatchObject({line_id:"line1",day_type_id:"weekday",max_capacity:40,direction:"INBOUND",valid_from:"2027-01-01"});
});

it("denies network management to Passenger",async()=>{
  const fetch=await open("PASSENGER");
  expect(await screen.findByText(/Access denied/)).toBeVisible();
  expect(fetch.mock.calls.filter(([url])=>url.startsWith("/api/staff/network"))).toHaveLength(0);
});

it("keeps the saved route's effective date visible after reloading the editor", async () => {
  const validFrom = "2027-01-04";
  await open("STAFF", {
    first_eligible_date: "2027-01-01",
    entries: ["a", "b"].map((id, i) => ({
      id, stop_id: id, sequence_order: i + 1, minutes_from_previous: i * 2,
      route_version: "saved", valid_from: validFrom, valid_until: null,
    })),
  });
  fireEvent.click(await screen.findByRole("tab", { name: "Route" }));
  await screen.findByRole("option", { name: /L1/ });
  field("Select line", "line1");
  await screen.findByLabelText("Stop 1");
  field("Stop 1", "a");
  field("Stop 2", "b");
  field("Effective from", validFrom);
  save();
  await screen.findByText("Route versions (1)");
  const date = screen.getByText(validFrom, { selector: "time" });
  expect(date).toHaveAttribute("datetime", validFrom);
  expect(date.closest('[role="status"]')).toHaveTextContent("Route saved. Effective from 2027-01-04 (Lisbon service date).");
});
