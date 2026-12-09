# Idea — Passenger notifications in the WebApp (issue #62)

The Notification service already stores the in-app notifications created from disruption events
and serves them at `GET /api/notifications` (spec 013), but the passenger cannot see them: there is
no Core route and no WebApp page. Builds on spec 021 (PR #102), which added the Core proxy to the
Notification service and the Alerts page.
