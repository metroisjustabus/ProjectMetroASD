package api

import (
	"context"
	"log/slog"
	"time"

	"github.com/jlduni/projectmetroasd/services/core/internal/events"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

// EventPublisher publishes one Core event (implemented by events.Publisher).
type EventPublisher interface {
	Publish(ctx context.Context, eventType string, payload any) (events.Envelope, error)
}

// SetPublisher enables the disruption events (spec 027, DE-06). Without a publisher the Core keeps
// working and publishes nothing (NFR1).
func (h *Auth) SetPublisher(publisher EventPublisher) {
	h.publisher = publisher
}

// WaitForEvents blocks until the events started so far are finished (tests and shutdown).
func (h *Auth) WaitForEvents() {
	h.pending.Wait()
}

// coreEvent is one event to publish after a committed change.
type coreEvent struct {
	eventType  string
	disruption store.Disruption
	delay      int
	resolvedAt string
}

// publishAfterCommit sends the events in the background, after the answer was decided, so the
// broker can neither fail nor slow down the staff request (DE-07, NFR1, NFR2). Failures are logged:
// best effort, no outbox (member decision 2026-12-09).
func (h *Auth) publishAfterCommit(ctx context.Context, list ...coreEvent) {
	if h.publisher == nil || len(list) == 0 {
		return
	}
	ctx = context.WithoutCancel(ctx)
	h.pending.Add(1)
	go func() {
		defer h.pending.Done()
		for _, event := range list {
			h.publishOne(ctx, event)
		}
	}()
}

func (h *Auth) publishOne(ctx context.Context, event coreEvent) {
	d := event.disruption
	log := slog.With("event_type", event.eventType, "disruption_id", d.ID, "trip_instance_id", d.TripInstanceID)
	facts, err := h.store.EventFacts(ctx, d.TripInstanceID)
	if err != nil {
		log.WarnContext(ctx, "event not published: trip facts unavailable", "error", err)
		return
	}
	base := events.TripDisruption{
		DisruptionID: d.ID, DisruptionType: d.Type, TripInstanceID: facts.TripInstanceID,
		TripTemplateID: facts.TripTemplateID, LineID: facts.LineID, ServiceDate: facts.ServiceDate,
		DepartureTime: facts.DepartureTime, StopIDs: facts.StopIDs, Description: d.Description,
	}
	var payload any
	switch event.eventType {
	case events.TripDelayed:
		payload = events.TripDelayedPayload{TripDisruption: base, DelayMinutes: event.delay}
	case events.TripCancelled:
		// R5 / FR7, FR9, FR20: include the Core line code so Notification
		// can format the message from the event alone.
		payload = events.TripCancelledPayload{TripDisruption: base, LineCode: facts.LineCode}
	case events.TripDiverted:
		var target *string
		if d.DestinationLineID != "" {
			target = &d.DestinationLineID
		}
		payload = events.TripDivertedPayload{TripDisruption: base, DivertedToLineID: target,
			SkippedStopIDs: facts.StopIDsOf(d.OmittedStopScheduleIDs)}
	case events.DisruptionResolved:
		at, err := time.Parse(time.RFC3339Nano, event.resolvedAt)
		if err != nil {
			log.WarnContext(ctx, "event not published: invalid resolution time", "error", err)
			return
		}
		payload = events.DisruptionResolvedPayload{TripDisruption: base, ResolvedAt: at.UTC()}
	default:
		return
	}
	envelope, err := h.publisher.Publish(ctx, event.eventType, payload)
	if err != nil {
		log.WarnContext(ctx, "event not published", "event_id", envelope.EventID, "error", err)
	}
}

// disruptionEvent maps a new cancellation or diversion to its event (DE-06).
func disruptionEvent(d store.Disruption) coreEvent {
	if d.Type == "DIVERSION" {
		return coreEvent{eventType: events.TripDiverted, disruption: d}
	}
	return coreEvent{eventType: events.TripCancelled, disruption: d}
}

func resolvedEvent(d store.Disruption) coreEvent {
	return coreEvent{eventType: events.DisruptionResolved, disruption: d, resolvedAt: d.EndTime}
}

// delayEvents maps a delay update to its events: the closed record is resolved only when the delay
// ends; a new value is announced with TripDelayed (DE-06).
func delayEvents(change store.DelayChange) []coreEvent {
	if change.Replayed {
		return nil
	}
	if change.Disruption != nil {
		return []coreEvent{{eventType: events.TripDelayed, disruption: *change.Disruption, delay: change.DelayMinutes}}
	}
	if change.Closed != nil {
		return []coreEvent{resolvedEvent(*change.Closed)}
	}
	return nil
}
