Write-Host "Starting Contract Tests..." -ForegroundColor Cyan

# 1. Core HTTP Contract
Write-Host "`n[1/5] Running Core OpenAPI Contract..." -ForegroundColor Yellow
docker run --rm -v "${PWD}:/src" -v go-mod-cache:/go/pkg/mod -w /src/services/core -e CGO_ENABLED=1 golang:1.26-bookworm go test ./internal/api -run TestContractCompliance
if ($LASTEXITCODE -ne 0) { Write-Host "❌ Core HTTP failed!" -ForegroundColor Red; exit 1 }

# 2. Ticketing HTTP Contract
Write-Host "`n[2/5] Running Ticketing OpenAPI Contract..." -ForegroundColor Yellow
docker run --rm -v "${PWD}:/src" -v go-mod-cache:/go/pkg/mod -w /src/services/ticketing -e CGO_ENABLED=1 golang:1.26-bookworm go test ./internal/api -run TestContractCompliance
if ($LASTEXITCODE -ne 0) { Write-Host "❌ Ticketing HTTP failed!" -ForegroundColor Red; exit 1 }

# 3. Core Events Contract
Write-Host "`n[3/5] Running Core Events Contract..." -ForegroundColor Yellow
docker run --rm -v "${PWD}:/src" -v go-mod-cache:/go/pkg/mod -w /src/services/core -e CGO_ENABLED=1 golang:1.26-bookworm go test ./internal/events -run TestEventEnvelopeContract
if ($LASTEXITCODE -ne 0) { Write-Host "❌ Core Events failed!" -ForegroundColor Red; exit 1 }

# 4. Ticketing Events Contract
Write-Host "`n[4/5] Running Ticketing Events Contract..." -ForegroundColor Yellow
docker run --rm -v "${PWD}:/src" -v go-mod-cache:/go/pkg/mod -w /src/services/ticketing -e CGO_ENABLED=1 golang:1.26-bookworm go test ./internal/events -run TestEventEnvelopeContract
if ($LASTEXITCODE -ne 0) { Write-Host "❌ Ticketing Events failed!" -ForegroundColor Red; exit 1 }

# 5. Notification RabbitMQ DLQ Contract
Write-Host "`n[5/5] Running Notification DLQ Contract..." -ForegroundColor Yellow
docker run --rm --network metroisjustabus_default -v "${PWD}:/src" -v go-mod-cache:/go/pkg/mod -w /src/services/notification -e CGO_ENABLED=1 -e RABBITMQ_URL=amqp://metro:metro@rabbitmq:5672/ golang:1.26-bookworm go test -tags=integration ./internal/consumer -run TestRejectInvalidEventToDLQ
if ($LASTEXITCODE -ne 0) { Write-Host "❌ Notification DLQ failed!" -ForegroundColor Red; exit 1 }

Write-Host "`n✅ All Contract Tests passed successfully!" -ForegroundColor Green