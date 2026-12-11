import { act, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import TicketScanner from "./TicketScanner.jsx";

const mocks = vi.hoisted(() => ({ start:vi.fn(), stop:vi.fn(), destroy:vi.fn(), callback:null, constructed:vi.fn() }));
vi.mock("qr-scanner", () => ({default:class {
  constructor(video,callback,options){ mocks.callback=callback;mocks.constructed(video,options); }
  start(){return mocks.start();}
  stop(){mocks.stop();}
  destroy(){mocks.destroy();}
}}));
beforeEach(()=>{
  vi.stubGlobal("isSecureContext",true);
  Object.defineProperty(navigator,"mediaDevices",{value:{getUserMedia:vi.fn()},configurable:true});
  mocks.start.mockReset().mockResolvedValue(undefined);
  mocks.stop.mockClear();mocks.destroy.mockClear();mocks.constructed.mockClear();
});
afterEach(()=>{vi.unstubAllGlobals();delete navigator.mediaDevices;});

it("uses the camera only when mounted, rejects a non-ticket QR and returns a valid UUID",async()=>{
  const onRead=vi.fn();
  const {unmount}=render(<TicketScanner onRead={onRead} onClose={()=>{}}/>);
  await screen.findByText("Point the camera at the ticket QR code.");
  expect(mocks.constructed.mock.calls[0][1]).toMatchObject({returnDetailedScanResult:true,preferredCamera:"environment"});
  act(()=>mocks.callback({data:"https://example.test/not-a-ticket"}));
  expect(screen.getByText(/Not a ticket QR code/)).toBeVisible();
  expect(onRead).not.toHaveBeenCalled();
  act(()=>mocks.callback({data:"A527E1A5-1672-4C1E-9222-C3F510D9024E"}));
  expect(onRead).toHaveBeenCalledWith("a527e1a5-1672-4c1e-9222-c3f510d9024e");
  unmount();
  expect(mocks.destroy).toHaveBeenCalledTimes(1);
  act(()=>mocks.callback({data:"a527e1a5-1672-4c1e-9222-c3f510d9024e"}));
  expect(onRead).toHaveBeenCalledTimes(1);
});
it("stops late camera start on unmount and ignores callbacks",async()=>{
  let finish;
  mocks.start.mockReturnValueOnce(new Promise(resolve=>{finish=resolve;}));
  const onRead=vi.fn();
  const {unmount}=render(<TicketScanner onRead={onRead} onClose={()=>{}}/>);
  await waitFor(()=>expect(mocks.start).toHaveBeenCalled());
  unmount();
  await act(async()=>finish());
  expect(mocks.destroy).toHaveBeenCalled();
  expect(mocks.stop).toHaveBeenCalled();
  act(()=>mocks.callback({data:"a527e1a5-1672-4c1e-9222-c3f510d9024e"}));
  expect(onRead).not.toHaveBeenCalled();
});
it("reports permission denial without automatic validation",async()=>{
  mocks.start.mockRejectedValueOnce(new Error("camera denied"));
  const onRead=vi.fn();
  render(<TicketScanner onRead={onRead} onClose={()=>{}}/>);
  expect(await screen.findByText("Camera unavailable. Enter the ticket ID manually.")).toBeVisible();
  expect(onRead).not.toHaveBeenCalled();
  expect(mocks.destroy).toHaveBeenCalled();
});
