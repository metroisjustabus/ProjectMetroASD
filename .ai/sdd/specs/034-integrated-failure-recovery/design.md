# Scenario design

## Environment and fixtures

Use deploy/docker-compose.local.yml, the API contracts, the checked-out seed
data and docs/failure-simulation.md. Record the revision and the actual web
origin. Use an isolated Compose project and check for host-port conflicts.
Use run-specific identifiers or record baseline counts so earlier records
cannot satisfy an assertion. Keep credentials and session tokens out of evidence.

## Scenarios

| Scenario | Procedure and evidence |
|---|---|
| Notification outage | Establish the queue and a matching subscription. Stop Notification only. Capture fresh network and timetable views and the affected UI message. Publish a supported matching event. Capture queue depth before and after publication. Restart Notification and verify the passenger-visible result. |
| Ticketing outage | Begin from a healthy stack. Stop Ticketing only. Capture the affected UI message and successful network and timetable reads. Restart Ticketing and retry the affected operation through the WebApp. |
| Purchase replay | Record the passenger's ticket baseline. Send a valid purchase, retry it unchanged, then reuse the key with a different valid payload. Compare response identities and ticket counts after every request. |
| Validation replay | Use an eligible finite ticket and a dated trip. Repeat the three-request sequence with a separate key. Check the persisted validation count, remaining journeys and applicable occupancy effect. |
| Event deduplication | Deliver a matching event, redeliver the same identity, then deliver a distinct valid event with the same business deduplication fields. Verify processing and persisted results per passenger. Use a distinct occurrence as a positive control. |

## Recovery and evidence

Use bounded waits for asynchronous operations. Queue drain is supporting
evidence; also verify the notification seen by the intended passenger. Restore
stopped services after each scenario, including when a check fails. Record
broker-down limitations separately and identify anything not exercised.
