package domain

import (
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	until := base.Add(2 * time.Hour)
	cases := []struct {
		name      string
		remaining *int
		stored    string
		already   bool
		now       time.Time
		want      Decision
	}{
		{"journey ticket accepted", intp(3), StatusActive, false, base, Decision{Status: ValidationAccepted}},
		{"unlimited ticket accepted", nil, StatusActive, false, base, Decision{Status: ValidationAccepted}},
		{"same trip again is duplicate", intp(3), StatusActive, true, base, Decision{Status: ValidationDuplicate}},
		{"duplicate after the last journey", intp(0), StatusExpired, true, base, Decision{Status: ValidationDuplicate}},
		{"no journeys left", intp(0), StatusActive, false, base, Decision{ValidationRejected, ReasonNoJourneysLeft}},
		{"used single ticket", intp(0), StatusExpired, false, base, Decision{ValidationRejected, ReasonNoJourneysLeft}},
		{"past valid_until", intp(3), StatusActive, false, until, Decision{ValidationRejected, ReasonExpired}},
		{"stored expired", nil, StatusExpired, false, base, Decision{ValidationRejected, ReasonExpired}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tk := Ticket{ValidUntil: until, RemainingJourneys: c.remaining, Status: c.stored}
			if got := Validate(tk, c.already, c.now); got != c.want {
				t.Fatalf("got %+v want %+v", got, c.want)
			}
		})
	}
}
