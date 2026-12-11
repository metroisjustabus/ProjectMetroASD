package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
)

func buy(t *testing.T, s *Store, code string) domain.Ticket {
	t.Helper()
	tk, _, err := s.PurchaseTicket(context.Background(), "user-a", TicketTypeID(code), "buy-"+code+"-"+time.Now().String(), now)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

func validate(s *Store, ticket, trip, key string, at time.Time) (Validation, bool, error) {
	return s.ValidateTicket(context.Background(), ValidationRequest{TicketID: ticket, TripInstanceID: trip, IdempotencyKey: key}, at)
}

func remainingOf(t *testing.T, s *Store, id string) (*int, string) {
	t.Helper()
	tk, err := getTicket(context.Background(), s.db, id)
	if err != nil {
		t.Fatal(err)
	}
	return tk.RemainingJourneys, tk.Status
}

func TestValidateAcceptsAndConsumesOneJourney(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T2")
	v, replayed, err := validate(s, tk.ID, "trip-1", "k1", now)
	if err != nil || replayed || v.Status != domain.ValidationAccepted || *v.RemainingJourneys != 9 {
		t.Fatalf("v=%+v replayed=%v err=%v", v, replayed, err)
	}
	if r, _ := remainingOf(t, s, tk.ID); *r != 9 {
		t.Fatalf("remaining = %d", *r)
	}
}

// AGENTS.md section 4.6: the same request twice -> one row, one decrement.
func TestValidateSameRequestTwice(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T2")
	first, _, err := validate(s, tk.ID, "trip-1", "same", now)
	if err != nil {
		t.Fatal(err)
	}
	second, replayed, err := validate(s, tk.ID, "trip-1", "same", now.Add(time.Second))
	if err != nil || !replayed || second.ID != first.ID || second.Status != domain.ValidationAccepted {
		t.Fatalf("replay: %+v replayed=%v err=%v", second, replayed, err)
	}
	if n := countRows(t, s, "ticket_validations"); n != 1 {
		t.Fatalf("rows = %d", n)
	}
	if r, _ := remainingOf(t, s, tk.ID); *r != 9 {
		t.Fatalf("replay consumed another journey: remaining = %d", *r)
	}

	t.Run("with a stop", func(t *testing.T) {
		s := newTestStore(t)
		tk := buy(t, s, "T2")
		ctx := context.Background()
		stop := "stop-a"
		request := ValidationRequest{TicketID: tk.ID, TripInstanceID: "trip-1", StopID: &stop, IdempotencyKey: "with-stop"}
		first, replayed, err := s.ValidateTicket(ctx, request, now)
		if err != nil || replayed || first.Status != domain.ValidationAccepted {
			t.Fatalf("first validation: %+v replayed=%v err=%v", first, replayed, err)
		}

		// NFR3 / FR13: a replay preserves the stored stop and post-validation journey count.
		again, replayed, err := s.ValidateTicket(ctx, request, now.Add(time.Second))
		if err != nil || !replayed || again.ID != first.ID || again.Status != first.Status {
			t.Fatalf("replay: %+v replayed=%v err=%v", again, replayed, err)
		}
		if again.StopID == nil || *again.StopID != stop {
			t.Fatalf("replay stop = %v, want %q", again.StopID, stop)
		}
		if again.RemainingJourneys == nil || *again.RemainingJourneys != 9 {
			t.Fatalf("replay journeys = %v, want 9", again.RemainingJourneys)
		}

		otherStop := "stop-b"
		request.StopID = &otherStop
		if _, _, err := s.ValidateTicket(ctx, request, now.Add(2*time.Second)); !errors.Is(err, ErrConflict) {
			t.Fatalf("same key with a different stop: want ErrConflict, got %v", err)
		}
		if n := countRows(t, s, "ticket_validations"); n != 1 {
			t.Fatalf("rows after replay and conflict = %d, want 1", n)
		}
		if left, _ := remainingOf(t, s, tk.ID); left == nil || *left != 9 {
			t.Fatalf("wallet journeys after replay and conflict = %v, want 9", left)
		}
	})
}

func TestValidateSameKeyDifferentPayloadConflicts(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T2")
	validate(s, tk.ID, "trip-1", "k", now)
	if _, _, err := validate(s, tk.ID, "trip-2", "k", now); !errors.Is(err, ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}

// AGENTS.md section 4.6: 20 concurrent identical requests -> one row, one decrement.
func TestValidateConcurrentSameKey(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T2")
	const n = 20
	var wg sync.WaitGroup
	ids, errs := make([]string, n), make([]error, n)
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			v, _, err := validate(s, tk.ID, "trip-1", "concurrent", now)
			ids[i], errs[i] = v.ID, err
		}(i)
	}
	close(start)
	wg.Wait()
	for i := range ids {
		if errs[i] != nil || ids[i] != ids[0] {
			t.Fatalf("request %d: id=%s err=%v (request 0: %s)", i, ids[i], errs[i], ids[0])
		}
	}
	if c := countRows(t, s, "ticket_validations"); c != 1 {
		t.Fatalf("rows = %d", c)
	}
	if r, _ := remainingOf(t, s, tk.ID); *r != 9 {
		t.Fatalf("remaining = %d, want 9", *r)
	}
}

// TV-02: two validators race for the last journey with different keys and trips.
func TestValidateLastJourneyRace(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T1") // one journey
	var wg sync.WaitGroup
	results := make([]Validation, 2)
	errs := make([]error, 2)
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], _, errs[i] = validate(s, tk.ID, fmt.Sprintf("trip-%d", i), fmt.Sprintf("key-%d", i), now)
		}(i)
	}
	close(start)
	wg.Wait()
	accepted, rejected := 0, 0
	for i, v := range results {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		switch v.Status {
		case domain.ValidationAccepted:
			accepted++
		case domain.ValidationRejected:
			rejected++
			if v.Reason != domain.ReasonNoJourneysLeft {
				t.Fatalf("reason = %s", v.Reason)
			}
		}
	}
	if accepted != 1 || rejected != 1 {
		t.Fatalf("accepted=%d rejected=%d, want 1 and 1", accepted, rejected)
	}
	r, status := remainingOf(t, s, tk.ID)
	if *r != 0 || status != domain.StatusExpired {
		t.Fatalf("remaining=%d status=%s, want 0 EXPIRED", *r, status)
	}
}

// AM-05: a new key on the same trip is DUPLICATE and consumes nothing.
func TestValidateDuplicateOnSameTrip(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T2")
	validate(s, tk.ID, "trip-1", "k1", now)
	v, _, err := validate(s, tk.ID, "trip-1", "k2", now.Add(time.Minute))
	if err != nil || v.Status != domain.ValidationDuplicate {
		t.Fatalf("v=%+v err=%v", v, err)
	}
	if r, _ := remainingOf(t, s, tk.ID); *r != 9 {
		t.Fatalf("duplicate consumed a journey: remaining = %d", *r)
	}
	v, _, _ = validate(s, tk.ID, "trip-2", "k3", now.Add(time.Hour))
	if v.Status != domain.ValidationAccepted || *v.RemainingJourneys != 8 {
		t.Fatalf("another trip: %+v", v)
	}
}

func TestValidateSingleTicketAgainOnSameTripIsDuplicate(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T1")
	validate(s, tk.ID, "trip-1", "k1", now)
	if v, _, _ := validate(s, tk.ID, "trip-1", "k2", now); v.Status != domain.ValidationDuplicate {
		t.Fatalf("got %s", v.Status)
	}
}

func TestValidateRejectsExpiredAndUnknown(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T3") // 24 h, unlimited
	v, _, err := validate(s, tk.ID, "trip-1", "late", now.Add(25*time.Hour))
	if err != nil || v.Status != domain.ValidationRejected || v.Reason != domain.ReasonExpired {
		t.Fatalf("v=%+v err=%v", v, err)
	}
	replay, replayed, _ := validate(s, tk.ID, "trip-1", "late", now.Add(26*time.Hour))
	if !replayed || replay.Status != domain.ValidationRejected || replay.Reason != domain.ReasonExpired {
		t.Fatalf("rejected replay: %+v", replay)
	}
	if _, _, err := validate(s, "missing", "trip-1", "x", now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown ticket: want ErrNotFound, got %v", err)
	}
	if c := countRows(t, s, "ticket_validations"); c != 1 {
		t.Fatalf("rows = %d (unknown ticket must store nothing)", c)
	}
}

func TestListValidationsAndKnownTrips(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	tk := buy(t, s, "T2")
	validate(s, tk.ID, "trip-1", "k1", now)
	validate(s, tk.ID, "trip-2", "k2", now.Add(time.Hour))
	byTicket, _ := s.ListValidations(ctx, tk.ID, "")
	if len(byTicket) != 2 || byTicket[0].TripInstanceID != "trip-2" {
		t.Fatalf("by ticket: %+v", byTicket)
	}
	byTrip, _ := s.ListValidations(ctx, "", "trip-1")
	if len(byTrip) != 1 {
		t.Fatalf("by trip: %+v", byTrip)
	}
	if ok, _ := s.IsTripKnown(ctx, "trip-1"); ok {
		t.Fatal("trip known before Core confirmed it")
	}
	s.MarkTripKnown(ctx, "trip-1", now)
	s.MarkTripKnown(ctx, "trip-1", now.Add(time.Minute))
	if ok, _ := s.IsTripKnown(ctx, "trip-1"); !ok {
		t.Fatal("trip not known after MarkTripKnown")
	}
}

// TV-03 (PR #51 review): a replay returns the journeys left right after the original operation,
// also after later validations on other trips, and the history keeps each row's own value.
func TestValidateReplayReturnsOriginalRemaining(t *testing.T) {
	s := newTestStore(t)
	tk := buy(t, s, "T2")
	a, _, err := validate(s, tk.ID, "trip-a", "ka", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := validate(s, tk.ID, "trip-b", "kb", now); err != nil {
		t.Fatal(err)
	}
	again, replayed, err := validate(s, tk.ID, "trip-a", "ka", now)
	if err != nil || !replayed || *again.RemainingJourneys != 9 || *a.RemainingJourneys != 9 {
		t.Fatalf("replay: err=%v replayed=%v remaining=%v", err, replayed, *again.RemainingJourneys)
	}
	found, ok, err := s.FindValidation(context.Background(), ValidationRequest{TicketID: tk.ID, TripInstanceID: "trip-a", IdempotencyKey: "ka"})
	if err != nil || !ok || found.ID != a.ID || *found.RemainingJourneys != 9 {
		t.Fatalf("find: %+v ok=%v err=%v", found, ok, err)
	}
	if _, _, err := s.FindValidation(context.Background(), ValidationRequest{TicketID: tk.ID, TripInstanceID: "trip-x", IdempotencyKey: "ka"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("find with other payload: want ErrConflict, got %v", err)
	}
	if _, ok, err := s.FindValidation(context.Background(), ValidationRequest{TicketID: tk.ID, TripInstanceID: "trip-a", IdempotencyKey: "new"}); ok || err != nil {
		t.Fatalf("unknown key: ok=%v err=%v", ok, err)
	}
}
