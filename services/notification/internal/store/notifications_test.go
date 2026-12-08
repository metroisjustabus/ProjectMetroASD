package store

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
)

const (
	tmplID = "2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e"
	instID = "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"
	carol  = "0d1e2f3a-4b5c-4d6e-8f7a-8b9c0d1e2f3a"
	dave   = "1e2f3a4b-5c6d-4e7f-8a8b-9c0d1e2f3a4b"
	disrID = "6f1c2a8e-3b4d-4e5f-9a6b-7c8d9e0f1a2b"
)

func notif(id, user, typ string) domain.Notification {
	return domain.Notification{ID: id, UserID: user, DisruptionID: disrID, Title: "t", Message: "m",
		DeduplicationKey: domain.DeduplicationKey(user, disrID, typ), Channel: domain.ChannelInApp,
		Status: domain.StatusPending, CreatedAt: formatTime(t0)}
}

func countNotifications(t *testing.T, s *Store) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM notifications").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// MAT-01, FR20: each target type matches; removed subscriptions and other targets do not; a user
// matching several ways appears once.
func TestFindSubscribers(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	mk := func(user, typ, target string) domain.Subscription {
		sub, _, err := s.CreateSubscription(ctx, user, typ, target, t0)
		if err != nil {
			t.Fatal(err)
		}
		return sub
	}
	mk(alice, domain.TargetLine, lineA)
	mk(alice, domain.TargetStop, stopID) // alice matches twice
	mk(bob, domain.TargetStop, stopID)
	mk(carol, domain.TargetTripTemplate, tmplID)
	mk(dave, domain.TargetTripInstance, instID)
	removed := mk("2f3a4b5c-6d7e-4f8a-9b9c-0d1e2f3a4b5c", domain.TargetLine, lineA)
	_ = s.RemoveSubscription(ctx, removed.UserID, removed.ID, t0)
	mk("3a4b5c6d-7e8f-4a9b-8c0d-1e2f3a4b5c6d", domain.TargetLine, lineB)                                  // other line
	mk("4b5c6d7e-8f9a-4b0c-9d1e-2f3a4b5c6d7e", domain.TargetTripTemplate, lineA)                          // same id, other type
	mk("5c6d7e8f-9a0b-4c1d-8e2f-3a4b5c6d7e8f", domain.TargetStop, "6d7e8f9a-0b1c-4d2e-9f3a-4b5c6d7e8f90") // other stop

	users, err := s.FindSubscribers(ctx, Targets{LineID: lineA, StopIDs: []string{stopID, lineB}, TripTemplateID: tmplID, TripInstanceID: instID})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{carol, dave, alice, bob} // sorted
	if len(users) != len(want) {
		t.Fatalf("got %v, want %v", users, want)
	}
	for i := range want {
		if users[i] != want[i] {
			t.Fatalf("got %v, want %v", users, want)
		}
	}
	none, err := s.FindSubscribers(ctx, Targets{LineID: "7e8f9a0b-1c2d-4e3f-8a4b-5c6d7e8f9a0b", StopIDs: nil,
		TripTemplateID: "7e8f9a0b-1c2d-4e3f-8a4b-5c6d7e8f9a0c", TripInstanceID: "7e8f9a0b-1c2d-4e3f-8a4b-5c6d7e8f9a0d"})
	if err != nil || len(none) != 0 {
		t.Errorf("no stops, no match: %v %v", none, err)
	}
}

// MAT-03, AGENTS.md 4.4/4.5: a repeated event stores nothing; another event of the same
// disruption does not repeat a user + disruption + type that already exists.
func TestSaveEventNotificationsDedup(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	batch := []domain.Notification{notif("n1", alice, domain.NotificationDelay), notif("n2", bob, domain.NotificationDelay)}

	stored, already, err := s.SaveEventNotifications(ctx, "e1", "TripDelayed", t0, batch)
	if err != nil || already || len(stored) != 2 {
		t.Fatalf("first: stored=%d already=%v err=%v", len(stored), already, err)
	}
	stored, already, err = s.SaveEventNotifications(ctx, "e1", "TripDelayed", t0, []domain.Notification{notif("n3", carol, domain.NotificationDelay)})
	if err != nil || !already || len(stored) != 0 {
		t.Fatalf("same event again: stored=%d already=%v err=%v", len(stored), already, err)
	}
	// Event e2 of the same disruption: alice/DELAY exists, alice/RESOLVED and carol/DELAY are new.
	stored, already, err = s.SaveEventNotifications(ctx, "e2", "TripDelayed", t0, []domain.Notification{
		notif("n4", alice, domain.NotificationDelay), notif("n5", alice, domain.NotificationResolved), notif("n6", carol, domain.NotificationDelay)})
	if err != nil || already || len(stored) != 2 || stored[0].ID != "n5" || stored[1].ID != "n6" {
		t.Fatalf("second event: %+v already=%v err=%v", stored, already, err)
	}
	if n := countNotifications(t, s); n != 4 {
		t.Errorf("%d notifications stored, want 4", n)
	}
}

// MAT-03: a failed transaction stores neither the event nor any notification, so a retry works.
func TestSaveEventNotificationsIsAtomic(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	bad := notif("n2", bob, domain.NotificationDelay)
	bad.Channel = "SMS" // violates the CHECK constraint
	if _, _, err := s.SaveEventNotifications(ctx, "e1", "TripDelayed", t0, []domain.Notification{notif("n1", alice, domain.NotificationDelay), bad}); err == nil {
		t.Fatal("expected an error")
	}
	if n := countNotifications(t, s); n != 0 {
		t.Errorf("%d notifications left after a failed transaction", n)
	}
	stored, already, err := s.SaveEventNotifications(ctx, "e1", "TripDelayed", t0, []domain.Notification{notif("n1", alice, domain.NotificationDelay)})
	if err != nil || already || len(stored) != 1 {
		t.Errorf("retry: stored=%d already=%v err=%v", len(stored), already, err)
	}
}

// MAT-03, AGENTS.md 4.6: the same event saved concurrently is stored once.
func TestSaveEventNotificationsConcurrent(t *testing.T) {
	s := openTest(t)
	const workers = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	firsts := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			batch := []domain.Notification{notif("a"+string(rune('a'+i)), alice, domain.NotificationDelay)}
			_, already, err := s.SaveEventNotifications(context.Background(), "e1", "TripDelayed", t0, batch)
			if err != nil {
				t.Errorf("worker %d: %v", i, err)
				return
			}
			if !already {
				mu.Lock()
				firsts++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if firsts != 1 || countNotifications(t, s) != 1 {
		t.Errorf("first=%d notifications=%d, want 1 and 1", firsts, countNotifications(t, s))
	}
}

// MAT-04, MAT-06: MarkSent changes only PENDING rows; the list is per user, newest first.
func TestMarkSentAndList(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	older := notif("n1", alice, domain.NotificationDelay)
	newer := notif("n2", alice, domain.NotificationResolved)
	newer.CreatedAt = formatTime(t0.Add(time.Hour))
	_, _, _ = s.SaveEventNotifications(ctx, "e1", "TripDelayed", t0, []domain.Notification{older, newer, notif("n3", bob, domain.NotificationDelay)})
	if err := s.MarkSent(ctx, []string{"n1"}); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListNotifications(ctx, alice, 10)
	if err != nil || len(list) != 2 || list[0].ID != "n2" || list[1].ID != "n1" {
		t.Fatalf("list %+v %v", list, err)
	}
	if list[1].Status != domain.StatusSent || list[0].Status != domain.StatusPending {
		t.Errorf("statuses %s/%s", list[1].Status, list[0].Status)
	}
	if one, _ := s.ListNotifications(ctx, alice, 1); len(one) != 1 {
		t.Errorf("limit ignored: %d", len(one))
	}
	if err := s.MarkSent(ctx, nil); err != nil {
		t.Errorf("empty MarkSent: %v", err)
	}
}
