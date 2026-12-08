# Requirements - M3 Notification Matching and Deduplication

## Traceability

- GitHub issue: #28; Plano_Tarefas task 28
- FR20, FR19, AM-12, AM-15, MI-04, MI-06; AGENTS.md sections 4.4, 4.5, 4.6. FR9 deferred (IN-01).

## Functional Requirements

### MAT-01 - Affected passengers (FR20)
- Every passenger with an active subscription matching the event's line, any of its stops, its
  trip template or its trip instance is selected; removed subscriptions never match.
- A passenger matching in several ways is selected once.

### MAT-02 - Preferences (FR19)
- A passenger whose preferences exclude the event's type gets no notification.
- Passengers without saved preferences are treated with the defaults.
- The notification's channel is the passenger's preferred channel.

### MAT-03 - Deduplication (AM-12, AM-15)
- The same event delivered twice (sequentially or concurrently) produces its notifications once.
- At most one notification per user + disruption + type, across all events of that disruption.
- Enforced by `UNIQUE` constraints inside one transaction, never by an in-memory check.

### MAT-04 - Storage and delivery (MI-06)
- `notifications` follows Dados_Seed table 17 (`disruption_id` is a logical id, no FK).
- In-app and simulated email deliveries end with status `SENT`; email is a structured log line.

### MAT-05 - Robustness
- An event whose payload does not fit the contract is rejected (DLQ) without storing anything.
- Ticket events are acknowledged without creating notifications (until IN-01 is decided).

### MAT-06 - Read API (if approved)
- `GET /api/notifications` returns the caller's notifications, newest first, PASSENGER only.

### MAT-07 - Tests
- Domain tests for matching and preferences; store tests for the transaction and constraints;
  handler tests with contract examples, including duplicate and concurrent delivery; an
  integration test through RabbitMQ.
