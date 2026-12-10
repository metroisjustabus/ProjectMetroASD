# Plan — Passenger notifications in the WebApp

1. Core: `GET /api/notification/notifications` through the existing proxy (passenger session only).
2. WebApp: a "Your notices" section at the top of the Alerts page (same page as what the passenger
   follows and the preferences), listing type, message and date, newest first.
3. States: loading, empty, error with "Try again" (Notification down → the rest keeps working).
4. Tests: Core proxy; WebApp list/empty/error; end to end on the local stack: a delay recorded by
   staff appears in the passenger's list.

Out of scope: marking as read, push/email delivery, counters in the navbar.
