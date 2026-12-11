# Requirements - Local Docker Compose Setup

## Traceability
| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| DC-01 Single command startup | NFR5 | D1, D2 |
| DC-02 Explicit config | NFR5 | D3 |
| DC-03 Health checks | NFR5 | D4 |
| DC-04 Documentation | NFR5 | — |

## Functional Requirements
### DC-01 - Single command startup
- Acceptance: `docker compose up -d` starts everything.
### DC-02 - Explicit configuration
- Ports mapped explicitly. Environment variables declared.
### DC-03 - Health checks
- Acceptance: `docker compose ps` shows `healthy`.
### DC-04 - Documentation
- Start/stop procedure added to `docs/architecture.md`.