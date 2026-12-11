# Plan - Contract Testing

## Objective
Implement automated tests that validate the real behaviour of Core, Ticketing, and Notification against the OpenAPI and Event contracts, ensuring they do not drift.

## Proposed Decisions
| ID | Question | Recommendation |
|---|---|---|
| D1 | Tooling for HTTP contract testing | Use `github.com/getkin/kin-openapi` to load the YAML contracts and validate HTTP requests/responses in Go's `httptest` environment. |
| D2 | Tooling for Event contract testing | Use `github.com/santhosh-tekuri/jsonschema/v5` (or similar) to load the JSON schemas and validate the payloads before/after RabbitMQ. |
| D3 | Where to put the tests? | Add a `contract_test.go` in each service's `internal/api` (for HTTP) and `internal/events` / `internal/consumer` (for events). |
| D4 | Real vs Mock broker | Use the real RabbitMQ (as in existing `integration_test.go` tags) to guarantee the exact wire format. |

## Work Sequence
1. Write HTTP contract tests for Core (Auth, Network, Disruptions).
2. Write HTTP contract tests for Ticketing (Purchase, Validation, Occupancy).
3. Write Event contract tests for Core and Ticketing (Publishers).
4. Write Event contract tests for Notification (Consumer, DLQ rejection).
5. Document how to run them in `docs/testing.md` (or similar).

## Validation Plan
- Run `go test -tags=contract ./...` locally.
- Ensure CI passes.
- Ensure any contract divergence found is fixed and documented via SDD.