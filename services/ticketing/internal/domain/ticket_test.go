package domain

import (
	"testing"
	"time"
)

func intp(v int) *int { return &v }

var base = time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)

func TestNewTicket(t *testing.T) {
	single := TicketType{ID: "t1", Code: "T1", PriceCents: 150, ValidityHours: 2, MaxJourneys: intp(1)}
	monthly := TicketType{ID: "t4", Code: "T4", PriceCents: 3000, ValidityHours: 720}

	tk := NewTicket("a", "u", single, base.Add(500*time.Millisecond))
	if !tk.PurchaseTimestamp.Equal(base) {
		t.Fatalf("purchase timestamp not truncated to the second: %v", tk.PurchaseTimestamp)
	}
	if !tk.ValidUntil.Equal(base.Add(2 * time.Hour)) {
		t.Fatalf("valid_until = %v", tk.ValidUntil)
	}
	if tk.RemainingJourneys == nil || *tk.RemainingJourneys != 1 || tk.Status != StatusActive || tk.PriceCents != 150 {
		t.Fatalf("unexpected ticket %+v", tk)
	}
	*single.MaxJourneys = 9
	if *tk.RemainingJourneys != 1 {
		t.Fatal("ticket shares the journeys pointer with its type")
	}

	unlimited := NewTicket("b", "u", monthly, base)
	if unlimited.RemainingJourneys != nil {
		t.Fatal("unlimited ticket must have NULL remaining_journeys (AGENTS.md 5.5)")
	}
	if !unlimited.ValidUntil.Equal(base.Add(720 * time.Hour)) {
		t.Fatalf("valid_until = %v", unlimited.ValidUntil)
	}
}

func TestEffectiveStatus(t *testing.T) {
	until := base.Add(2 * time.Hour)
	cases := []struct {
		name      string
		stored    string
		remaining *int
		now       time.Time
		want      string
	}{
		{"active before valid_until", StatusActive, intp(1), base, StatusActive},
		{"boundary now == valid_until", StatusActive, intp(1), until, StatusExpired},
		{"after valid_until", StatusActive, intp(1), until.Add(time.Second), StatusExpired},
		{"one second before", StatusActive, intp(1), until.Add(-time.Second), StatusActive},
		{"zero journeys left", StatusActive, intp(0), base, StatusExpired},
		{"unlimited journeys", StatusActive, nil, base, StatusActive},
		{"stored expired stays expired", StatusExpired, intp(3), base, StatusExpired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tk := Ticket{ValidUntil: until, RemainingJourneys: c.remaining, Status: c.stored}
			if got := EffectiveStatus(tk, c.now); got != c.want {
				t.Fatalf("got %s want %s", got, c.want)
			}
		})
	}
}

func TestRemainingSeconds(t *testing.T) {
	tk := Ticket{ValidUntil: base.Add(90 * time.Second), Status: StatusActive}
	if got := RemainingSeconds(tk, base); got != 90 {
		t.Fatalf("got %d", got)
	}
	if got := RemainingSeconds(tk, base.Add(2*time.Minute)); got != 0 {
		t.Fatalf("expired ticket must have 0 seconds, got %d", got)
	}
}
