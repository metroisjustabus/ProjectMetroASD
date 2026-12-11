# Design - Contract Testing

## Traceability
Task 32 · M3 (Testing & Validation) · NFR8, NFR6 · Issue #32 ·
Branch `feature/M3-contract-testing` · Owner Rodrigo Rodrigues.

## Design Summary
A contract testing suite written in Go that loads the OpenAPI YAMLs and Event JSON Schemas directly from the `contracts/` directory. 
It uses `kin-openapi` to validate HTTP requests/responses in-memory (`httptest`) and `santhosh-tekuri/jsonschema/v5` to validate messages published to and consumed from RabbitMQ.

## Components And Interfaces

### 1. HTTP (OpenAPI) Validation
- **Core & Ticketing:** Add a `contract_test.go` in `internal/api/`.
- **Loading:** Use `kin-openapi` to load `../../contracts/openapi/core.yaml` (or ticketing). 
- **Validation:** Create `httptest.NewRecorder()`, call the Gin router (using the existing test fixtures), and run `openapi3filter.ValidateResponse` to assert the status code and JSON body match the schema.
- **Auth/Roles:** Assert that requests without a valid JWT/cookie return 401, and requests with a Passenger role hitting a Staff route return 403, exactly as the OpenAPI spec documents.

### 2. Event (JSON Schema) Validation
- **Loading:** Use `santhosh-tekuri/jsonschema` to compile `contracts/events/envelope.json`. The library will automatically resolve the `$ref` to `TripDelayed.json`, `TicketPurchased.json`, etc.
- **Unit Testing (Publishers):** In `services/core/internal/events` and `services/ticketing/internal/events`, test the payload-building functions. Marshal the payload to JSON and validate it against the schema before passing it to the `EventPublisher`.
- **Integration Testing (RabbitMQ):** In the existing `integration_test.go`, capture the raw `amqp.Delivery` body, parse it as JSON, and validate it against the envelope schema.

### 3. Notification Consumer Rejection (DLQ)
- **Mocking:** Use the existing `consumer` test fixtures.
- **Invalid Event Test:** Publish a deliberately invalid JSON string (e.g., missing `schema_version` or an unknown `event_type`) to the `metro.events` exchange.
- **Assertion:** Read from the DLQ and assert that the invalid message was rejected without being requeued or processed.

## Data
No schema changes. This is strictly a test implementation.

## Failure Handling
- If a schema file is missing or invalid, `go test` will fail immediately during the setup phase.
- Tests requiring RabbitMQ will be guarded by the `//go:build integration` tag, so they don't break unit test runs on machines without a broker.

## Files Expected To Change
- `go.mod` (Core, Ticketing) — add `kin-openapi` and `jsonschema`.
- `services/core/internal/api/contract_test.go` (new)
- `services/ticketing/internal/api/contract_test.go` (new)
- `services/core/internal/events/contract_test.go` (new)
- `services/ticketing/internal/events/contract_test.go` (new)
- `services/notification/internal/consumer/integration_test.go` (update)
- `docs/testing.md` (update, to document how to run the contract tests)