# Contract Testing (OpenAPI & Events)

## Source
- Task plan ID: Task 32 — M3 (Testing & Validation)
- Issue: #32
- Requirements: NFR8 (Automated tests), NFR6 (Sync/Async communication)
- Owner: Rodrigo Rodrigues
- Priority: Alta

## Problem
The system has OpenAPI contracts (`contracts/openapi/`) and JSON schemas for events (`contracts/events/`). However, there is currently no automated verification that the actual running services (Core, Ticketing, Notification) and their RabbitMQ publishers/consumers strictly adhere to these contracts. Without this, a code change could silently break the API or event format, causing runtime failures in production.

## Intended Outcome
- A Go-based contract testing suite (likely using a tool like `kin-openapi` for HTTP, and JSON schema validation for RabbitMQ).
- Tests that spin up the real services (or their routers) and assert that:
  - HTTP requests/responses match `core.yaml`, `ticketing.yaml`, and `notification.yaml`.
  - Auth and roles are enforced as documented.
  - Events published to RabbitMQ match the schemas in `contracts/events/`.
  - Invalid events are properly rejected (DLQ).
- Documentation on how to run these tests and their results.