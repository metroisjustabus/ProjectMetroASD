# Plan

Member decision (2026-12-09, João Canais): the WebApp reaches Notification **through the Core**, as it
already does for Ticketing — the Core checks the passenger session and CSRF, signs a short-lived
service JWT and forwards to Notification (timeout, one retry, 503 when unavailable).

Then a passenger page "Alerts": followed lines, stops and trips; follow/unfollow; the three notice
types. "Follow" buttons on the Lines page and on the trip tracking page.
