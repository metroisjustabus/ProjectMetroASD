package store

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
)

var now = time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)

// newTestStore opens a fresh database file with the seed applied.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "ticketing.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.SeedTicketTypes(ctx); err != nil {
		t.Fatal(err)
	}
	return s
}

func countRows(t *testing.T, s *Store, table string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrationsRunTwice(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ticketing.db")
	for i := 0; i < 2; i++ {
		s, err := Open(ctx, path)
		if err != nil {
			t.Fatalf("open #%d: %v", i+1, err)
		}
		if n := countRows(t, s, "schema_migrations"); n < 1 {
			t.Fatalf("schema_migrations has %d rows", n)
		}
		s.Close()
	}
}

func TestSeedIsIdempotentWithExactValues(t *testing.T) {
	s := newTestStore(t)
	if err := s.SeedTicketTypes(context.Background()); err != nil {
		t.Fatal(err)
	}
	types, err := s.ListTicketTypes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 4 {
		t.Fatalf("want 4 ticket types after seeding twice, got %d", len(types))
	}
	want := map[string]struct {
		price, hours int
		journeys     *int
	}{"T1": {150, 2, intp(1)}, "T2": {1000, 720, intp(10)}, "T3": {500, 24, nil}, "T4": {3000, 720, nil}}
	for _, tt := range types {
		w := want[tt.Code]
		if int(tt.PriceCents) != w.price || tt.ValidityHours != w.hours ||
			(w.journeys == nil) != (tt.MaxJourneys == nil) ||
			(w.journeys != nil && *w.journeys != *tt.MaxJourneys) || tt.ID != TicketTypeID(tt.Code) {
			t.Fatalf("seed mismatch for %s: %+v", tt.Code, tt)
		}
	}
}

func TestPurchaseCreatesTicket(t *testing.T) {
	s := newTestStore(t)
	tk, replayed, err := s.PurchaseTicket(context.Background(), "user-a", TicketTypeID("T2"), "k1", now)
	if err != nil || replayed {
		t.Fatalf("err=%v replayed=%v", err, replayed)
	}
	if tk.UserID != "user-a" || tk.PriceCents != 1000 || *tk.RemainingJourneys != 10 ||
		!tk.ValidUntil.Equal(now.Add(720*time.Hour)) || tk.Status != domain.StatusActive {
		t.Fatalf("unexpected ticket %+v", tk)
	}
}

func TestPurchaseUnknownType(t *testing.T) {
	s := newTestStore(t)
	_, _, err := s.PurchaseTicket(context.Background(), "user-a", "nope", "k1", now)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if n := countRows(t, s, "purchase_requests"); n != 0 {
		t.Fatalf("a failed purchase stored its key (%d rows)", n)
	}
	if n := countRows(t, s, "passenger_tickets"); n != 0 {
		t.Fatalf("a failed purchase created a ticket (%d rows)", n)
	}
}

// AGENTS.md section 4.6: the same request twice has a single effect.
func TestPurchaseSameRequestTwice(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	first, _, err := s.PurchaseTicket(ctx, "user-a", TicketTypeID("T1"), "same-key", now)
	if err != nil {
		t.Fatal(err)
	}
	second, replayed, err := s.PurchaseTicket(ctx, "user-a", TicketTypeID("T1"), "same-key", now.Add(time.Minute))
	if err != nil || !replayed {
		t.Fatalf("err=%v replayed=%v", err, replayed)
	}
	if second.ID != first.ID || !second.PurchaseTimestamp.Equal(first.PurchaseTimestamp) {
		t.Fatalf("replay returned a different ticket: %+v vs %+v", second, first)
	}
	if n := countRows(t, s, "passenger_tickets"); n != 1 {
		t.Fatalf("want 1 ticket, got %d", n)
	}
}

func TestPurchaseSameKeyDifferentPayloadConflicts(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	if _, _, err := s.PurchaseTicket(ctx, "user-a", TicketTypeID("T1"), "k", now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.PurchaseTicket(ctx, "user-a", TicketTypeID("T3"), "k", now); !errors.Is(err, ErrConflict) {
		t.Fatalf("different payload: want ErrConflict, got %v", err)
	}
	if _, _, err := s.PurchaseTicket(ctx, "user-b", TicketTypeID("T1"), "k", now); !errors.Is(err, ErrConflict) {
		t.Fatalf("different user: want ErrConflict, got %v", err)
	}
	if n := countRows(t, s, "passenger_tickets"); n != 1 {
		t.Fatalf("want 1 ticket, got %d", n)
	}
}

// AGENTS.md section 4.6: the same request sent concurrently has a single effect.
func TestPurchaseConcurrentSameKey(t *testing.T) {
	s := newTestStore(t)
	const n = 20
	var wg sync.WaitGroup
	ids := make([]string, n)
	errs := make([]error, n)
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			tk, _, err := s.PurchaseTicket(context.Background(), "user-a", TicketTypeID("T2"), "concurrent-key", now)
			ids[i], errs[i] = tk.ID, err
		}(i)
	}
	close(start)
	wg.Wait()
	for i := range ids {
		if errs[i] != nil {
			t.Fatalf("request %d failed: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Fatalf("request %d got ticket %s, request 0 got %s", i, ids[i], ids[0])
		}
	}
	if got := countRows(t, s, "passenger_tickets"); got != 1 {
		t.Fatalf("want exactly 1 ticket after %d concurrent requests, got %d", n, got)
	}
}

func TestListUserTicketsOwnership(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	for i, k := range []string{"a1", "a2"} {
		if _, _, err := s.PurchaseTicket(ctx, "user-a", TicketTypeID("T1"), k, now.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.PurchaseTicket(ctx, "user-b", TicketTypeID("T4"), "b1", now); err != nil {
		t.Fatal(err)
	}
	a, err := s.ListUserTickets(ctx, "user-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 2 || !a[0].PurchaseTimestamp.After(a[1].PurchaseTimestamp) {
		t.Fatalf("want user-a's 2 tickets newest first, got %+v", a)
	}
	for _, tk := range a {
		if tk.UserID != "user-a" {
			t.Fatalf("user-a sees a ticket of %s", tk.UserID)
		}
	}
}

func TestExpireTicketsIsIdempotent(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	single, _, _ := s.PurchaseTicket(ctx, "user-a", TicketTypeID("T1"), "k1", now)
	monthly, _, _ := s.PurchaseTicket(ctx, "user-a", TicketTypeID("T4"), "k2", now)

	later := now.Add(2 * time.Hour) // == valid_until of the single ticket
	expired, err := s.ExpireTickets(ctx, later)
	if err != nil || len(expired) != 1 || expired[0] != (ExpiredTicket{ID: single.ID, UserID: "user-a"}) {
		t.Fatalf("first run: expired=%v err=%v", expired, err)
	}
	// Spec 024 (TE-02): a ticket is returned by one run only, so TicketExpired is published once.
	if again, err := s.ExpireTickets(ctx, later); err != nil || len(again) != 0 {
		t.Fatalf("second run returned %v (err %v)", again, err)
	}
	got, _ := getTicket(ctx, s.db, single.ID)
	if got.Status != domain.StatusExpired {
		t.Fatalf("single ticket stored as %s", got.Status)
	}
	got, _ = getTicket(ctx, s.db, monthly.ID)
	if got.Status != domain.StatusActive {
		t.Fatalf("monthly ticket stored as %s", got.Status)
	}
	if c := countRows(t, s, "passenger_tickets"); c != 2 {
		t.Fatalf("expiry deleted rows (MI-07): %d left", c)
	}
}
