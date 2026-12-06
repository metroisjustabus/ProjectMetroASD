package expiry

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

type fakeStore struct{ calls atomic.Int32 }

func (f *fakeStore) ExpireTickets(context.Context, time.Time) (int64, error) {
	f.calls.Add(1)
	return 1, nil
}

func TestRunRunsImmediatelyAndOnTicks(t *testing.T) {
	f := &fakeStore{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		Run(ctx, f, 10*time.Millisecond, time.Now, slog.New(slog.NewJSONHandler(io.Discard, nil)))
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for f.calls.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if f.calls.Load() < 3 {
		t.Fatalf("job ran %d times", f.calls.Load())
	}
}
