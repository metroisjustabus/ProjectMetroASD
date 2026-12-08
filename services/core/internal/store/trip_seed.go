package store

import (
	"time"

	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
)

// NewSeededTripStore loads the FR5 example while Core uses memory. The dated
// departure is L3 outbound on the 2026-12-08 holiday (docs/seed/02), and the stop
// order and minute offsets are the L3 entries in docs/seed/01. The UUIDs use
// the Core network seed's UUIDv5 scheme so the example keeps the same identity.
func NewSeededTripStore() *MemoryTripStore {
	// Europe/Lisbon is UTC on this December service date (MI-09).
	departure := time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)
	rows := []struct {
		id, name string
		offset   time.Duration
	}{
		{"ca49fd23-b99b-5e27-80b3-fff6be8b0a30", "Coimbra-B", 0},
		{"54fbcc5e-50b5-5217-bc51-d667c8312724", "Casa do Sal", 2},
		{"7495a863-b153-5332-bc89-4fbc4cc66e1e", "Açude", 4},
		{"a3593e23-d267-550e-87d9-146b100504fc", "Arnado", 6},
		{"582c079b-0e38-5f31-a473-f16945d3540d", "Aeminium", 8},
		{"ac171417-387b-522e-8692-4701472501f6", "Loja do Cidadão", 10},
		{"da559025-f161-5e42-9a53-a7856965e7fa", "Câmara", 12},
		{"9e03b4b0-24fc-5dcd-9340-269d1a5116c7", "Mercado", 14},
		{"507e8670-582d-52ac-8bfa-24152a83f16b", "República", 16},
	}
	stops := make([]domain.ScheduledStop, 0, len(rows))
	for _, row := range rows {
		stops = append(stops, domain.ScheduledStop{
			StopID: row.id, Name: row.name, ScheduledArrivalUTC: departure.Add(row.offset * time.Minute),
		})
	}
	return NewMemoryTripStore([]domain.TripInstance{{
		TripInstanceID: "4ea49409-ffbb-5ba8-a1e5-8473809e35ee",
		LineID:         "L3",
		Stops:          stops,
	}}, nil)
}
