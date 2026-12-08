package events

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Contract constants (contracts/events, spec 011).
const (
	Exchange      = "metro.events"
	Producer      = "core"
	SchemaVersion = 1
)

// Event types this service may publish.
const (
	TripDelayed        = "TripDelayed"
	TripCancelled      = "TripCancelled"
	TripDiverted       = "TripDiverted"
	DisruptionResolved = "DisruptionResolved"
)

// Envelope is the common wrapper of every event (contracts/events/envelope.json).
type Envelope struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	SchemaVersion int       `json:"schema_version"`
	OccurredAt    time.Time `json:"occurred_at"`
	Producer      string    `json:"producer"`
	Payload       any       `json:"payload"`
}

// ErrUnknownEventType is returned for an event type this service does not publish.
var ErrUnknownEventType = errors.New("unknown event type")

// NewEnvelope wraps payload with a new event_id and occurred_at = now in UTC (MI-09). Nil stop
// lists in the payload are sent as [] (withEmptyLists).
func NewEnvelope(eventType string, payload any, now time.Time) (Envelope, error) {
	switch eventType {
	case TripDelayed, TripCancelled, TripDiverted, DisruptionResolved:
	default:
		return Envelope{}, fmt.Errorf("%w: %q", ErrUnknownEventType, eventType)
	}
	id, err := newUUID()
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{
		EventID:       id,
		EventType:     eventType,
		SchemaVersion: SchemaVersion,
		OccurredAt:    now.UTC(),
		Producer:      Producer,
		Payload:       withEmptyLists(payload),
	}, nil
}

// newUUID returns a random (version 4) UUID string.
func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate event_id: %w", err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// DefaultTimeout bounds a whole Publish call, including connecting (EV-03, NFR2).
const DefaultTimeout = 2 * time.Second

// Publisher sends events to the metro.events exchange. It connects lazily and reconnects on the
// next Publish after a failure. It never retries inline and never blocks longer than its timeout:
// a business request must not fail or hang because the broker is down (NFR1). An event that cannot
// be published is lost; the caller logs the error (known limitation, no outbox; spec 011 plan).
type Publisher struct {
	url     string
	timeout time.Duration
	logger  *slog.Logger
	now     func() time.Time

	mu   sync.Mutex
	conn *amqp.Connection
	ch   *amqp.Channel
}

// NewPublisher creates a publisher for the broker at url. It does not connect yet.
func NewPublisher(url string, logger *slog.Logger) *Publisher {
	return &Publisher{url: url, timeout: DefaultTimeout, logger: logger, now: time.Now}
}

// Publish wraps payload in an envelope and publishes it as a persistent message with routing key
// eventType. It waits for the broker's confirmation. It returns the envelope it sent.
func (p *Publisher) Publish(ctx context.Context, eventType string, payload any) (Envelope, error) {
	env, err := NewEnvelope(eventType, payload, p.now())
	if err != nil {
		return env, err
	}
	body, err := json.Marshal(env)
	if err != nil {
		return env, fmt.Errorf("encode event: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	p.mu.Lock()
	defer p.mu.Unlock()

	ch, err := p.channel()
	if err != nil {
		return env, err
	}
	confirm, err := ch.PublishWithDeferredConfirmWithContext(ctx, Exchange, eventType, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    env.EventID,
		Timestamp:    env.OccurredAt,
		Type:         eventType,
		AppId:        Producer,
		Body:         body,
	})
	if err != nil {
		p.reset()
		return env, fmt.Errorf("publish %s: %w", eventType, err)
	}
	acked, err := confirm.WaitContext(ctx)
	if err != nil {
		p.reset()
		return env, fmt.Errorf("publish %s: no confirmation: %w", eventType, err)
	}
	if !acked {
		return env, fmt.Errorf("publish %s: broker rejected the message", eventType)
	}
	p.logger.Info("event published", "event_id", env.EventID, "event_type", eventType)
	return env, nil
}

// channel returns an open confirm-mode channel, connecting if needed. Caller holds p.mu.
func (p *Publisher) channel() (*amqp.Channel, error) {
	if p.ch != nil && !p.ch.IsClosed() && p.conn != nil && !p.conn.IsClosed() {
		return p.ch, nil
	}
	p.reset()
	conn, err := amqp.DialConfig(p.url, amqp.Config{
		Dial:       amqp.DefaultDial(p.timeout),
		Properties: amqp.Table{"connection_name": Producer + "-publisher"},
	})
	if err != nil {
		return nil, fmt.Errorf("connect to broker: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("open channel: %w", err)
	}
	if err := ch.Confirm(false); err != nil {
		conn.Close()
		return nil, fmt.Errorf("enable confirms: %w", err)
	}
	if err := ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return nil, fmt.Errorf("declare exchange: %w", err)
	}
	p.conn, p.ch = conn, ch
	return ch, nil
}

// reset drops the current connection so the next Publish reconnects. Caller holds p.mu.
func (p *Publisher) reset() {
	if p.conn != nil {
		_ = p.conn.Close()
	}
	p.conn, p.ch = nil, nil
}

// Close closes the broker connection.
func (p *Publisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.reset()
}
