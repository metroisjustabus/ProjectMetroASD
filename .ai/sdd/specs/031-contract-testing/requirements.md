# Requirements - Contract Testing

## Traceability
| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| CT-01 OpenAPI Validation | NFR8, NFR6 | D1 |
| CT-02 Event Envelope Validation | NFR8, NFR6 | D2 |
| CT-03 Invalid Event Rejection | NFR8 | D4 |
| CT-04 Test Execution & Docs | PROCESS | D3, D4 |

## Functional Requirements

### CT-01 — OpenAPI Validation (Core, Ticketing, Notification)
- Implement Go tests that load `contracts/openapi/*.yaml`.
- Assert that the actual HTTP responses from the services (via `httptest`) match the defined schemas.
- Must test documented success (200/201) and error (400/401/404/409/500) responses.
- Must verify authentication and role enforcement (e.g., Staff-only routes).

### CT-02 — Event Envelope & Payload Validation
- Implement Go tests that load `contracts/events/envelope.json` and its `$ref` payload schemas.
- Validate that the JSON published by Core and Ticketing (via their real publishers) strictly matches the `envelope.json` schema (including `event_type`, `producer`, and payload structure).
- Confirm the AMQP `message_id` equals the `event_id`.

### CT-03 — RabbitMQ Consumer & Rejection
- Test that the Notification consumer successfully validates and processes valid events.
- Test that it rejects invalid events (e.g., wrong schema, missing required fields) by sending them to the Dead Letter Queue (DLQ), as defined in the failure handling spec.

### CT-04 — Execution & Documentation
- The tests must run locally without requiring manual setup (outside of the existing `make` or `go test` commands).
- Document how to run the contract suite in the project docs (e.g., `docs/testing.md` or `README.md`).