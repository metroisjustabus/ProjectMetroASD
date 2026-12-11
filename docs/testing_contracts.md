# Testing Strategy

## Contract Tests (Task 32)
To run the contract tests against the OpenAPI specs and JSON event schemas:

```bash
# Core API & Events
docker run --rm -v "${PWD}:/src" -v go-mod-cache:/go/pkg/mod -w /src/services/core -e CGO_ENABLED=1 golang:1.26-bookworm go test -v ./internal/api ./internal/events -run "Contract"

# Ticketing API & Events
docker run --rm -v "${PWD}:/src" -v go-mod-cache:/go/pkg/mod -w /src/services/ticketing -e CGO_ENABLED=1 golang:1.26-bookworm go test -v ./internal/api ./internal/events -run "Contract"

# Notification DLQ (requires RabbitMQ running)
docker run --rm --network metroisjustabus_default -v "${PWD}:/src" -v go-mod-cache:/go/pkg/mod -w /src/services/notification -e CGO_ENABLED=1 -e RABBITMQ_URL=amqp://metro:metro@rabbitmq:5672/ golang:1.26-bookworm go test -tags=integration -v ./internal/consumer -run "TestRejectInvalidEventToDLQ"