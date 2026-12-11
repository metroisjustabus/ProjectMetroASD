package store

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/migrations"
)

const (
	alice  = "8b9c0d1e-2f3a-4b4c-9d5e-6f7a8b9c0d1e"
	bob    = "9c0d1e2f-3a4b-4c5d-8e6f-7a8b9c0d1e2f"
	lineA  = "3c4d5e6f-7a8b-4c9d-8e1f-2a3b4c5d6e7f"
	lineB  = "4d5e6f7a-8b9c-4d0e-9f2a-3b4c5d6e7f80"
	stopID = "5e6f7a8b-9c0d-4e1f-8a3b-4c5d6e7f8091"
)

var t0 = time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)

func openTest(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notification.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func activeCount(t *testing.T, s *Store, userID string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM subscriptions WHERE user_id = ? AND is_active = 1", userID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// SUB-01: migrations apply once; opening an existing database again changes nothing.
func TestOpenIsRepeatable(t *testing.T) {
	files, err := migrations.Files.ReadDir(".")
	if err != nil || len(files) == 0 {
		t.Fatalf("migrations: %d files, %v", len(files), err)
	}
	path := filepath.Join(t.TempDir(), "n.db")
	for i := 0; i < 2; i++ {
		s, err := Open(context.Background(), path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		var n int
		if err := s.db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&n); err != nil || n != len(files) {
			t.Errorf("schema_migrations rows = %d, %v; want %d", n, err, len(files))
		}
		s.Close()
	}
}

// SUB-01: the database itself rejects invalid enum values and inconsistent removal state.
func TestSchemaConstraints(t *testing.T) {
	s := openTest(t)
	bad := []string{
		`INSERT INTO subscriptions (id, user_id, target_type, target_id, created_at) VALUES ('x', 'u', 'BUS', 't', 'now')`,
		`INSERT INTO subscriptions (id, user_id, target_type, target_id, created_at, is_active) VALUES ('y', 'u', 'LINE', 't', 'now', 0)`,
		`INSERT INTO notification_preferences (id, user_id, notify_delays, notify_cancellations, notify_diversions, channel) VALUES ('z', 'u', 1, 1, 1, 'SMS')`,
	}
	for _, q := range bad {
		if _, err := s.db.Exec(q); err == nil {
			t.Errorf("expected a constraint error for %s", q)
		}
	}
}

// SUB-03, spec 012 decision 3: subscribing twice returns the same subscription, stored once.
func TestCreateSubscriptionIsIdempotent(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	first, created, err := s.CreateSubscription(ctx, alice, domain.TargetLine, lineA, t0)
	if err != nil || !created {
		t.Fatalf("first create: created=%v err=%v", created, err)
	}
	again, created, err := s.CreateSubscription(ctx, alice, domain.TargetLine, lineA, t0.Add(time.Hour))
	if err != nil || created || again.ID != first.ID || again.CreatedAt != first.CreatedAt {
		t.Fatalf("second create: %+v created=%v err=%v; want the first one", again, created, err)
	}
	// Same target for another user is a different subscription.
	if _, created, _ := s.CreateSubscription(ctx, bob, domain.TargetLine, lineA, t0); !created {
		t.Error("bob's subscription should be new")
	}
	if n := activeCount(t, s, alice); n != 1 {
		t.Errorf("alice has %d active subscriptions, want 1", n)
	}
}

// SUB-03, AGENTS.md section 4.6: concurrent identical creates store exactly one row.
func TestCreateSubscriptionConcurrent(t *testing.T) {
	s := openTest(t)
	const workers = 20
	ids := make([]string, workers)
	created := make([]bool, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sub, c, err := s.CreateSubscription(context.Background(), alice, domain.TargetStop, stopID, t0)
			ids[i], created[i], errs[i] = sub.ID, c, err
		}(i)
	}
	wg.Wait()
	nCreated := 0
	for i := range ids {
		if errs[i] != nil {
			t.Fatalf("worker %d: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Errorf("worker %d got id %s, want %s", i, ids[i], ids[0])
		}
		if created[i] {
			nCreated++
		}
	}
	if nCreated != 1 || activeCount(t, s, alice) != 1 {
		t.Errorf("created=%d active=%d, want 1 and 1", nCreated, activeCount(t, s, alice))
	}
}

// SUB-03: list shows only the user's active subscriptions, newest first.
func TestListSubscriptions(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	old, _, _ := s.CreateSubscription(ctx, alice, domain.TargetLine, lineA, t0)
	newer, _, _ := s.CreateSubscription(ctx, alice, domain.TargetStop, stopID, t0.Add(time.Minute))
	removed, _, _ := s.CreateSubscription(ctx, alice, domain.TargetLine, lineB, t0.Add(2*time.Minute))
	_, _, _ = s.CreateSubscription(ctx, bob, domain.TargetLine, lineA, t0)
	if err := s.RemoveSubscription(ctx, alice, removed.ID, t0.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	subs, err := s.ListSubscriptions(ctx, alice)
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 2 || subs[0].ID != newer.ID || subs[1].ID != old.ID {
		t.Fatalf("got %+v; want [%s %s]", subs, newer.ID, old.ID)
	}
	empty, _ := s.ListSubscriptions(ctx, "0d1e2f3a-4b5c-4d6e-8f7a-8b9c0d1e2f3a")
	if empty == nil || len(empty) != 0 {
		t.Errorf("unknown user: got %v, want empty non-nil slice", empty)
	}
}

// SUB-03, MI-07: removing keeps the row (inactive, with removed_at); it cannot be removed twice;
// the same target can be followed again afterwards.
func TestRemoveSubscriptionKeepsRow(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	sub, _, _ := s.CreateSubscription(ctx, alice, domain.TargetLine, lineA, t0)

	if err := s.RemoveSubscription(ctx, bob, sub.ID, t0); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob removing alice's subscription: %v, want ErrNotFound", err)
	}
	if err := s.RemoveSubscription(ctx, alice, sub.ID, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var active int
	var removedAt *string
	if err := s.db.QueryRow("SELECT is_active, removed_at FROM subscriptions WHERE id = ?", sub.ID).Scan(&active, &removedAt); err != nil {
		t.Fatalf("row must still exist: %v", err)
	}
	if active != 0 || removedAt == nil || *removedAt != "2026-12-11T09:00:00Z" {
		t.Errorf("is_active=%d removed_at=%v", active, removedAt)
	}
	if err := s.RemoveSubscription(ctx, alice, sub.ID, t0); !errors.Is(err, ErrNotFound) {
		t.Errorf("second remove: %v, want ErrNotFound", err)
	}
	again, created, err := s.CreateSubscription(ctx, alice, domain.TargetLine, lineA, t0.Add(2*time.Hour))
	if err != nil || !created || again.ID == sub.ID {
		t.Errorf("re-subscribe: %+v created=%v err=%v; want a new row", again, created, err)
	}
}

// SUB-03: change replaces the target of an own active subscription only.
func TestUpdateSubscription(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	sub, _, _ := s.CreateSubscription(ctx, alice, domain.TargetLine, lineA, t0)
	other, _, _ := s.CreateSubscription(ctx, alice, domain.TargetStop, stopID, t0)

	got, err := s.UpdateSubscription(ctx, alice, sub.ID, domain.TargetLine, lineB)
	if err != nil || got.ID != sub.ID || got.TargetID != lineB || got.CreatedAt != sub.CreatedAt {
		t.Fatalf("update: %+v %v", got, err)
	}
	if _, err := s.UpdateSubscription(ctx, alice, sub.ID, domain.TargetStop, stopID); !errors.Is(err, ErrDuplicate) {
		t.Errorf("update onto another active target: %v, want ErrDuplicate", err)
	}
	if _, err := s.UpdateSubscription(ctx, bob, sub.ID, domain.TargetLine, lineA); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob updating alice's subscription: %v, want ErrNotFound", err)
	}
	_ = s.RemoveSubscription(ctx, alice, other.ID, t0)
	if _, err := s.UpdateSubscription(ctx, alice, other.ID, domain.TargetLine, lineA); !errors.Is(err, ErrNotFound) {
		t.Errorf("updating a removed subscription: %v, want ErrNotFound", err)
	}
}

// SUB-04: defaults until saved; save is an upsert (one row per user); users are independent.
func TestPreferences(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	p, err := s.GetPreferences(ctx, alice)
	if err != nil || p != domain.DefaultPreferences() {
		t.Fatalf("defaults: %+v %v", p, err)
	}
	want := domain.Preferences{NotifyDelays: false, NotifyCancellations: true, NotifyDiversions: false, Channel: domain.ChannelEmail}
	for i := 0; i < 2; i++ { // saving twice keeps one row
		if _, err := s.SavePreferences(ctx, alice, want); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := s.GetPreferences(ctx, alice)
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	var rows int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM notification_preferences WHERE user_id = ?", alice).Scan(&rows)
	if rows != 1 {
		t.Errorf("%d preference rows, want 1", rows)
	}
	if b, _ := s.GetPreferences(ctx, bob); !b.IsDefault {
		t.Errorf("bob should still have defaults, got %+v", b)
	}
	if _, err := s.SavePreferences(ctx, alice, domain.Preferences{Channel: "SMS"}); !errors.Is(err, domain.ErrInvalid) {
		t.Errorf("invalid channel: %v, want ErrInvalid", err)
	}
}
