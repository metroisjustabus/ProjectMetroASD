package store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
)

// saveN stores n PENDING notifications for one event at t0 (so their lease ends at t0 + lease).
func saveN(t *testing.T, s *Store, n int) []string {
	t.Helper()
	var list []domain.Notification
	var ids []string
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("n%02d", i)
		list = append(list, notif(id, fmt.Sprintf("user-%02d", i), domain.NotificationDelay))
		ids = append(ids, id)
	}
	if _, _, err := s.SaveEventNotifications(context.Background(), "ev-"+fmt.Sprint(n), "TripDelayed", t0, list); err != nil {
		t.Fatal(err)
	}
	return ids
}

func ids(list []domain.Notification) []string {
	out := make([]string, len(list))
	for i, n := range list {
		out[i] = n.ID
	}
	sort.Strings(out)
	return out
}

// FT-08: a new notification is reserved for the matcher during the lease; after it, an
// undelivered notification (e.g. the process died) becomes due for the resender.
func TestNewNotificationsAreLeasedThenDue(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	saveN(t, s, 1)
	if got, err := s.ClaimDue(ctx, t0.Add(DeliveryLease-time.Second), time.Minute, 10); err != nil || len(got) != 0 {
		t.Fatalf("during the lease: %v, %v; want nothing", got, err)
	}
	got, err := s.ClaimDue(ctx, t0.Add(DeliveryLease), time.Minute, 10)
	if err != nil || len(got) != 1 || got[0].ID != "n00" || got[0].Title != "t" || got[0].Channel != domain.ChannelInApp {
		t.Fatalf("after the lease: %+v, %v", got, err)
	}
	// Claimed: not due again until the new lease ends.
	if again, _ := s.ClaimDue(ctx, t0.Add(DeliveryLease+30*time.Second), time.Minute, 10); len(again) != 0 {
		t.Errorf("claimed twice: %v", again)
	}
}

// FT-09: 20 workers claiming at the same time get each notification once in total.
func TestClaimDueConcurrent(t *testing.T) {
	s := openTest(t)
	want := saveN(t, s, 30)
	now := t0.Add(2 * DeliveryLease)
	var mu sync.Mutex
	var all []domain.Notification
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := s.ClaimDue(context.Background(), now, time.Minute, 4)
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			all = append(all, got...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	if got := ids(all); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("claimed %v, want each of %v once", got, want)
	}
}

// FT-06, FT-07, FT-10: failures are counted and rescheduled; after MaxDeliveryAttempts the
// notification is given up: not claimed any more and counted as failed.
func TestDeliveryFailuresAndGiveUp(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	saveN(t, s, 2)
	if p, g, err := s.DeliveryCounts(ctx); err != nil || p != 2 || g != 0 {
		t.Fatalf("counts = %d, %d, %v; want 2, 0", p, g, err)
	}
	now := t0
	for i := 1; i <= MaxDeliveryAttempts; i++ {
		now = now.Add(time.Hour)
		attempts, err := s.RecordDeliveryFailure(ctx, "n00", "smtp down", now)
		if err != nil || attempts != i {
			t.Fatalf("failure %d: attempts=%d err=%v", i, attempts, err)
		}
	}
	var lastErr, next string
	if err := s.db.QueryRow(`SELECT last_delivery_error, next_attempt_at FROM notifications WHERE id = 'n00'`).Scan(&lastErr, &next); err != nil {
		t.Fatal(err)
	}
	if lastErr != "smtp down" || next != formatTime(now) {
		t.Errorf("stored %q %q", lastErr, next)
	}
	got, err := s.ClaimDue(ctx, now.Add(24*time.Hour), time.Minute, 10)
	if err != nil || fmt.Sprint(ids(got)) != "[n01]" {
		t.Errorf("claimed %v, %v; the given-up n00 must not be claimed", ids(got), err)
	}
	if p, g, _ := s.DeliveryCounts(ctx); p != 1 || g != 1 {
		t.Errorf("counts = %d, %d; want 1 pending, 1 given up", p, g)
	}
	// A notification that is no longer PENDING cannot record failures.
	if err := s.MarkSent(ctx, []string{"n01"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordDeliveryFailure(ctx, "n01", "x", now); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
	if p, g, _ := s.DeliveryCounts(ctx); p != 0 || g != 1 {
		t.Errorf("counts = %d, %d; want 0, 1", p, g)
	}
}

// FT-06: the database rejects a negative attempt count.
func TestDeliveryAttemptsCheck(t *testing.T) {
	s := openTest(t)
	saveN(t, s, 1)
	if _, err := s.db.Exec(`UPDATE notifications SET delivery_attempts = -1`); err == nil {
		t.Error("negative delivery_attempts accepted")
	}
}
