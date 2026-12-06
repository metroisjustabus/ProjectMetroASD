package consumer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Topology names (spec 011 design). Declaring them is idempotent, so every start declares them.
const (
	Exchange           = "metro.events"
	Queue              = "notification.events"
	DeadLetterExchange = "metro.events.dlx"
	DeadLetterQueue    = "notification.events.dlq"
)

// Handler processes one valid event. Returning an error sends the message to the DLQ; #32 adds
// bounded retries before that.
type Handler interface {
	Handle(ctx context.Context, env Envelope) error
}

// HandlerFunc adapts a function to Handler.
type HandlerFunc func(ctx context.Context, env Envelope) error

// Handle calls f.
func (f HandlerFunc) Handle(ctx context.Context, env Envelope) error { return f(ctx, env) }

// LogHandler only logs the event. It is the handler until #28 adds matching and notifications.
func LogHandler(logger *slog.Logger) Handler {
	return HandlerFunc(func(_ context.Context, env Envelope) error {
		logger.Info("event received", "event_id", env.EventID, "event_type", env.EventType,
			"producer", env.Producer, "occurred_at", env.OccurredAt)
		return nil
	})
}

// Config holds the consumer settings.
type Config struct {
	URL         string
	Prefetch    int
	DialTimeout time.Duration
	MaxBackoff  time.Duration
}

// DefaultConfig returns the settings from the spec 011 design for the given broker URL.
func DefaultConfig(url string) Config {
	return Config{URL: url, Prefetch: 10, DialTimeout: 5 * time.Second, MaxBackoff: 30 * time.Second}
}

// Broker states reported by /health.
const (
	StateDisconnected = "disconnected"
	StateConnected    = "connected"
)

// Consumer reads events from RabbitMQ and reconnects on its own when the broker goes away
// (EV-05, NFR1). It never stops the HTTP server: it runs in its own goroutine.
type Consumer struct {
	cfg       Config
	handler   Handler
	logger    *slog.Logger
	connected atomic.Bool
}

// New creates a consumer. Call Run to start it.
func New(cfg Config, handler Handler, logger *slog.Logger) *Consumer {
	return &Consumer{cfg: cfg, handler: handler, logger: logger}
}

// State reports whether the consumer currently has a broker connection.
func (c *Consumer) State() string {
	if c.connected.Load() {
		return StateConnected
	}
	return StateDisconnected
}

// Backoff returns the wait before reconnect attempt n (0-based): 1s, 2s, 4s, ... capped at max.
func Backoff(attempt int, max time.Duration) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	if attempt > 30 {
		return max
	}
	d := time.Second << attempt
	if d > max {
		return max
	}
	return d
}

// Run consumes until ctx is cancelled, reconnecting with exponential backoff.
func (c *Consumer) Run(ctx context.Context) {
	attempt := 0
	for {
		wasConnected, err := c.runOnce(ctx)
		c.connected.Store(false)
		if ctx.Err() != nil {
			c.logger.Info("event consumer stopped")
			return
		}
		if wasConnected {
			attempt = 0
		}
		wait := Backoff(attempt, c.cfg.MaxBackoff)
		c.logger.Warn("broker unavailable, will retry", "error", errString(err), "attempt", attempt+1, "retry_in", wait.String())
		attempt++
		select {
		case <-ctx.Done():
			c.logger.Info("event consumer stopped")
			return
		case <-time.After(wait):
		}
	}
}

// runOnce connects, declares the topology and consumes until the connection ends. It reports
// whether it got as far as consuming, so Run can reset the backoff.
func (c *Consumer) runOnce(ctx context.Context) (bool, error) {
	conn, err := amqp.DialConfig(c.cfg.URL, amqp.Config{
		Dial:       amqp.DefaultDial(c.cfg.DialTimeout),
		Heartbeat:  10 * time.Second,
		Properties: amqp.Table{"connection_name": "notification"},
	})
	if err != nil {
		return false, fmt.Errorf("connect: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return false, fmt.Errorf("open channel: %w", err)
	}
	if err := DeclareTopology(ch); err != nil {
		return false, err
	}
	if err := ch.Qos(c.cfg.Prefetch, 0, false); err != nil {
		return false, fmt.Errorf("set prefetch: %w", err)
	}
	deliveries, err := ch.Consume(Queue, "notification", false, false, false, false, nil)
	if err != nil {
		return false, fmt.Errorf("start consuming: %w", err)
	}
	closed := conn.NotifyClose(make(chan *amqp.Error, 1))

	c.connected.Store(true)
	c.logger.Info("connected to broker", "queue", Queue)

	for {
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		case amqpErr := <-closed:
			if amqpErr == nil {
				return true, errors.New("connection closed")
			}
			return true, amqpErr
		case d, ok := <-deliveries:
			if !ok {
				return true, errors.New("delivery channel closed")
			}
			c.process(ctx, d)
		}
	}
}

// delivery is the part of amqp.Delivery that process needs; it lets tests use a fake.
type delivery interface {
	Ack(multiple bool) error
	Nack(multiple, requeue bool) error
}

// process handles one message: valid → handler → ack; invalid or handler error → nack without
// requeue, so RabbitMQ moves it to the DLQ (EV-04).
func (c *Consumer) process(ctx context.Context, d amqp.Delivery) {
	c.handle(ctx, d.Body, d.MessageId, &d)
}

func (c *Consumer) handle(ctx context.Context, body []byte, messageID string, d delivery) {
	env, err := ParseEnvelope(body)
	if err != nil {
		c.logger.Error("rejecting invalid event, sent to DLQ", "message_id", messageID, "reason", err.Error())
		c.nack(d, messageID)
		return
	}
	log := c.logger.With("event_id", env.EventID, "event_type", env.EventType)
	if err := c.handler.Handle(ctx, env); err != nil {
		log.Error("event handler failed, sent to DLQ", "reason", err.Error())
		c.nack(d, messageID)
		return
	}
	if err := d.Ack(false); err != nil {
		// The broker will redeliver it; consumers are idempotent by event_id (#28).
		log.Error("ack failed, event will be redelivered", "error", err.Error())
	}
}

func (c *Consumer) nack(d delivery, messageID string) {
	if err := d.Nack(false, false); err != nil {
		c.logger.Error("nack failed, event will be redelivered", "message_id", messageID, "error", err.Error())
	}
}

// DeclareTopology declares the exchange, the Notification queue with its dead-letter route, and
// the bindings for every event type.
func DeclareTopology(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange: %w", err)
	}
	if err := ch.ExchangeDeclare(DeadLetterExchange, "fanout", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dead-letter exchange: %w", err)
	}
	if _, err := ch.QueueDeclare(DeadLetterQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dead-letter queue: %w", err)
	}
	if err := ch.QueueBind(DeadLetterQueue, "", DeadLetterExchange, false, nil); err != nil {
		return fmt.Errorf("bind dead-letter queue: %w", err)
	}
	args := amqp.Table{"x-dead-letter-exchange": DeadLetterExchange}
	if _, err := ch.QueueDeclare(Queue, true, false, false, false, args); err != nil {
		return fmt.Errorf("declare queue: %w", err)
	}
	for _, t := range EventTypes() {
		if err := ch.QueueBind(Queue, t, Exchange, false, nil); err != nil {
			return fmt.Errorf("bind %s: %w", t, err)
		}
	}
	return nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
