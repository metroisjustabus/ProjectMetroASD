# T3 passenger maps and Staff confirmation

Verified on 2026-12-11 against revision `8debe8e4da5ffc6262cb991131301b94c885e98c` with the T3 WebApp working tree. Built the WebApp with Vite and served it with a temporary Core instance, a fresh seeded SQLite database and a loopback HTTPS proxy. The browser run used separate anonymous passenger and signed-in Staff Chromium profiles at 1440 × 1000. All edits went through the Staff forms and real Core endpoints. No response was mocked and the browser cache stayed enabled.

The Staff profile created Mondego Gate (`T3NEW035`) without coordinates, renamed Casa do Sal to Casa do Sal Norte, and edited the L3 route to insert the new stop between Casa do Sal Norte and Açude and remove Loja do Cidadão. Core saved the pending version for Lisbon service date **2026-12-19**. The success notice displayed the saved version date after the form refreshed.

The passenger profile opened `/map` and `/lines?line=L3` directly before the edit. After the Staff save, it opened `/map` again. The renamed metadata was already visible, while the route still served Loja do Cidadão on L2 and L3 and omitted Mondego Gate. To cross the boundary, the isolated Core copy used the [T1 clock patch](service-clock.patch), adapted to read a private temporary path and to listen on loopback. The run advanced Core to 2026-12-19 and waited for the public trip list to show the new service date. A browser-only clock override aligned the line diagrams' departure summaries with the same Lisbon date. Core and SQLite were kept running throughout. Auth used wall time.

| Requirement | Effective-date observation |
|---|---|
| R1 | The network SVG drew a circle and label for Mondego Gate at (185, 136). The L3 SVG polyline connected it to the existing markers at (150, 90) and (220, 90). The accessible L3 list used the same sequence. In a separate direct visit to the line detail, its circle was on the L3 diagram track, with Casa do Sal Norte, Mondego Gate and Açude in order. |
| R2 | Loja do Cidadão stayed at (400, 290) with an L2 marker. The L2 path passed through it. The L3 path bent around that location at (364, 290), and the stop was absent from L3's line diagram and accessible list. A separate direct visit to L2 showed the retained marker and list item without an L3 interchange. Both maps and the accessible L3 lists used the updated Casa do Sal Norte label. Existing network marker coordinates and the original view box were preserved. |
| R4 | The Staff route success notice showed the saved Lisbon service date and was visible after save. Fresh passenger reads switched at effectiveness without restarting or reseeding Core. T2 covers preservation of published trips. |

## Screenshots and checks

- Network map [before](t3-before-map.png), [saved and pending](t3-pending-map.png), and [effective](t3-effective-map.png)
- L3 diagram [before](t3-before-l3.png) and [effective](t3-effective-l3.png), and [retained L2 stop](t3-effective-l2.png)
- [Staff confirmation](t3-staff-date.png) and [Chromium DOM and SVG assertions](t3-browser.jsonl)
- [WebApp checks](t3-web-checks.log). From `web/`, `npm test -- src/pages/passenger/LinesPage.test.jsx src/pages/staff/StaffNetwork.test.jsx` passed 13 tests, and `npm run lint` passed.

Early browser attempts exposed a session refresh and a document-loading timing issue in the driver. Fresh profiles and a full page transition after login resolved them. Visual inspection then exposed an L3 shortcut overpainting the L2-only marker because the stops were collinear. The final screenshots and regression test cover the visible bypass. The isolated Core, proxy and Chromium processes were stopped at the end of the run.
