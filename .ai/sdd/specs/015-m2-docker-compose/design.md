# Design - Local Docker Compose Setup

## Components
| Service | Build Context | Ports |
|---|---|---|
| core | `../services/core` | `5000:5000` |
| ticketing | `../services/ticketing` | `5001:5001` |
| notification | `../services/notification` | `8082:8082` |
| web | `../web` | `8080:8080` |
| rabbitmq | `rabbitmq:4.1-management` | `5672:5672`, `15672:15672` |

## Files Expected To Change
- `deploy/docker-compose.local.yml`
- `docs/architecture.md`