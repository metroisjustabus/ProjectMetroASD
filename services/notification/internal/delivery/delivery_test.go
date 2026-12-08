package delivery

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

const (
	alice  = "8b9c0d1e-2f3a-4b4c-9d5e-6f7a8b9c0d1e"
	bob    = "9c0d1e2f-3a4b-4c5d-8e6f-7a8b9c0d1e2f"
	disrID = "6f1c2a8e-3b4d-4e5f-9a6b-7c8d9e0f1a2b"
)

var t0 = time.Date(2026, 12, 11, 8, 25, 0, 0, time.UTC)

// clock is a settable test clock.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

// switchSender fails while failing is true.
type switchSender struct {
	mu      sync.Mutex
	failing bool
	sent    []string
}

func (s *switchSender) Send(_ context.Context, n domain.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failing {
		return errors.New("smtp unreachable")
	}
	s.sent = append(s.sent, n.ID)
	return nil
}

func (s *switchSender) set(failing bool) { s.mu.Lock(); s.failing = failing; s.mu.Unlock() }

type env struct {
	store    *store.Store
	clock    *clock
	email    *switchSender
	disp     *Dispatcher
	resender *Resender
	logs     *bytes.Buffer
}

func setup(t *testing.T) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	c := &clock{t: t0}
	email := &switchSender{}
	disp := NewDispatcher(st, map[string]Sender{domain.ChannelInApp: InApp{}, domain.ChannelEmail: email}, logger, c.Now)
	return &env{store: st, clock: c, email: email, disp: disp, logs: logs,
		resender: &Resender{Store: st, Dispatcher: disp, Logger: logger, Now: c.Now}}
}

// save stores notifications as the matcher does and returns them.
func (e *env) save(t *testing.T, eventID string, list ...domain.Notification) []domain.Notification {
	t.Helper()
	stored, _, err := e.store.SaveEventNotifications(context.Background(), eventID, "TripDelayed", e.clock.Now(), list)
	if err != nil {
		t.Fatal(err)
	}
	return stored
}

func notif(id, user, channel string) domain.Notification {
	return domain.Notification{ID: id, UserID: user, DisruptionID: disrID, Title: "Trip delayed", Message: "m",
		DeduplicationKey: domain.DeduplicationKey(user, disrID, domain.NotificationDelay), Channel: channel,
		Status: domain.StatusPending, CreatedAt: t0.Format("2006-01-02T15:04:05Z")}
}

func (e *env) status(t *testing.T, user string) string {
	t.Helper()
	list, err := e.store.ListNotifications(context.Background(), user, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list %s: %v %v", user, list, err)
	}
	return list[0].Status
}

// FT-05: the in-app sender always succeeds; the simulated email logs or fails as configured.
func TestSenders(t *testing.T) {
	if err := (InApp{}).Send(context.Background(), domain.Notification{}); err != nil {
		t.Error(err)
	}
	logs := &bytes.Buffer{}
	ok := Email{FailureRate: 0, Logger: slog.New(slog.NewJSONHandler(logs, nil))}
	if err := ok.Send(context.Background(), domain.Notification{ID: "n1"}); err != nil || !strings.Contains(logs.String(), "email sent (simulated)") {
		t.Errorf("rate 0: %v, logs %s", err, logs)
	}
	always := Email{FailureRate: 1, Logger: slog.New(slog.NewJSONHandler(logs, nil))}
	if err := always.Send(context.Background(), domain.Notification{}); !errors.Is(err, ErrSimulatedFailure) {
		t.Errorf("rate 1: %v", err)
	}
	half := Email{FailureRate: 0.5, Rand: func() float64 { return 0.7 }, Logger: slog.New(slog.NewJSONHandler(logs, nil))}
	if err := half.Send(context.Background(), domain.Notification{}); err != nil {
		t.Errorf("rate 0.5 with draw 0.7 must succeed: %v", err)
	}
}

// FT-05: EMAIL_FAILURE_RATE parsing.
func TestParseFailureRate(t *testing.T) {
	for in, want := range map[string]float64{"": 0, "0": 0, "0.25": 0.25, "1": 1} {
		if got, err := ParseFailureRate(in); err != nil || got != want {
			t.Errorf("%q → %v, %v", in, got, err)
		}
	}
	for _, in := range []string{"-0.1", "1.5", "abc", "NaN", "50%"} {
		if _, err := ParseFailureRate(in); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

// FT-07: 30 s doubling, max 10 min.
func TestRetryBackoff(t *testing.T) {
	want := map[int]time.Duration{0: 30 * time.Second, 1: 30 * time.Second, 2: time.Minute, 3: 2 * time.Minute,
		4: 4 * time.Minute, 5: 8 * time.Minute, 6: 10 * time.Minute, 100: 10 * time.Minute}
	for failures, w := range want {
		if got := RetryBackoff(failures); got != w {
			t.Errorf("RetryBackoff(%d) = %v, want %v", failures, got, w)
		}
	}
}

// FT-06, FT-07: a failed email stays PENDING but is visible in-app; the resender retries it after
// the backoff and it becomes SENT once the email works again. In-app notifications are not
// affected by the email failure.
func TestFailedEmailIsResent(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.email.set(true)
	e.disp.Deliver(ctx, e.save(t, "ev1", notif("n1", alice, domain.ChannelEmail), notif("n2", bob, domain.ChannelInApp)))
	if e.status(t, alice) != domain.StatusPending || e.status(t, bob) != domain.StatusSent {
		t.Fatalf("alice %s, bob %s; want PENDING and SENT", e.status(t, alice), e.status(t, bob))
	}
	if !strings.Contains(e.logs.String(), `"msg":"delivery failed, will retry"`) {
		t.Errorf("failure not logged: %s", e.logs)
	}

	// Before the backoff (30 s) nothing is due.
	e.clock.Add(29 * time.Second)
	if n, err := e.resender.RunOnce(ctx); err != nil || n != 0 {
		t.Fatalf("before backoff: %d, %v", n, err)
	}
	e.email.set(false)
	e.clock.Add(2 * time.Second)
	if n, err := e.resender.RunOnce(ctx); err != nil || n != 1 {
		t.Fatalf("after backoff: %d, %v", n, err)
	}
	if e.status(t, alice) != domain.StatusSent || len(e.email.sent) != 1 {
		t.Errorf("alice %s, sent %v", e.status(t, alice), e.email.sent)
	}
	if n, _ := e.resender.RunOnce(ctx); n != 0 {
		t.Error("a SENT notification was delivered again")
	}
}

// FT-07, FT-10: after MaxDeliveryAttempts failures the notification is given up, logged at ERROR
// and counted; the resender stops trying.
func TestDeliveryGivenUp(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.email.set(true)
	e.disp.Deliver(ctx, e.save(t, "ev1", notif("n1", alice, domain.ChannelEmail)))
	for i := 2; i <= store.MaxDeliveryAttempts; i++ {
		e.clock.Add(time.Hour)
		if n, err := e.resender.RunOnce(ctx); err != nil || n != 1 {
			t.Fatalf("attempt %d: %d, %v", i, n, err)
		}
	}
	e.clock.Add(24 * time.Hour)
	if n, _ := e.resender.RunOnce(ctx); n != 0 {
		t.Errorf("given-up notification retried")
	}
	if strings.Count(e.logs.String(), `"msg":"delivery given up"`) != 1 || !strings.Contains(e.logs.String(), `"level":"ERROR"`) {
		t.Errorf("give-up not logged once at ERROR: %s", e.logs)
	}
	if p, g, err := e.store.DeliveryCounts(ctx); err != nil || p != 0 || g != 1 {
		t.Errorf("counts %d %d %v", p, g, err)
	}
	if e.status(t, alice) != domain.StatusPending {
		t.Error("given-up notification must stay PENDING and visible in-app")
	}
}

// FT-08: a notification stored but never delivered (process died) is delivered by the resender
// once the lease ends.
func TestCrashLeftoverIsDelivered(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.save(t, "ev1", notif("n1", alice, domain.ChannelEmail)) // no Deliver: simulated crash
	if n, _ := e.resender.RunOnce(ctx); n != 0 {
		t.Fatal("delivered during the matcher's lease")
	}
	e.clock.Add(store.DeliveryLease)
	if n, err := e.resender.RunOnce(ctx); err != nil || n != 1 || e.status(t, alice) != domain.StatusSent {
		t.Fatalf("leftover: %d, %v, status %s", n, err, e.status(t, alice))
	}
}

// FT-09: resenders running at the same time deliver each notification once.
func TestConcurrentResenders(t *testing.T) {
	e := setup(t)
	var list []domain.Notification
	for _, u := range []string{alice, bob, "u3", "u4", "u5", "u6", "u7", "u8"} {
		list = append(list, notif("n-"+u, u, domain.ChannelEmail))
	}
	e.save(t, "ev1", list...)
	e.clock.Add(store.DeliveryLease)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := *e.resender
			r.Batch = 2
			if _, err := r.RunOnce(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(e.email.sent) != len(list) {
		t.Errorf("sent %d times for %d notifications: %v", len(e.email.sent), len(list), e.email.sent)
	}
}

// FT-12: when the database fails, Run logs and keeps going until it is stopped.
func TestResenderSurvivesStoreErrors(t *testing.T) {
	e := setup(t)
	e.store.Close() // every query now fails
	e.resender.Interval = 10 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { e.resender.Run(ctx); close(done) }()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop")
	}
	if strings.Count(e.logs.String(), "resending notifications failed") < 2 {
		t.Errorf("expected repeated error logs: %s", e.logs)
	}
}
