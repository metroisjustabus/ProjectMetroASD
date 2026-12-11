# Acceptance requirements

| ID | Project requirement | Observable result |
|---|---|---|
| R1 | NFR1, NFR2 | With only Notification stopped, fresh network and timetable consultations succeed in the WebApp. The affected notification feature visibly communicates unavailability. |
| R2 | NFR2 | With a matching subscription and an established queue, publish an event while Notification is stopped. After restart, show that the queued event was processed, the intended passenger received the notification and the feature is available again. |
| R3 | NFR1, NFR2 | With only Ticketing stopped, fresh network and timetable consultations succeed. The WebApp communicates the affected feature's unavailability. After restart, a fresh request through that feature succeeds. |
| R4 | NFR3 | For purchase and validation separately, retrying the same key and payload returns the original result with one persistent business effect. Reusing the key with a different valid payload returns HTTP 409 under the Ticketing contract and causes no additional change. |
| R5 | NFR3 | Redelivering the same event and delivering a distinct equivalent event with the same deduplication_key produce one notification per intended passenger and occurrence/type. |
| R6 | NFR1–NFR3 | Record reproducible steps, evidence, actual results and limitations. Distinguish events queued while a consumer is offline from events published while the broker itself is unavailable. |
