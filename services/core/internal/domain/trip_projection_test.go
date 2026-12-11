package domain

import (
	"testing"
	"time"
)

func mustUTC(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}

func baseTrip() TripInstance {
	return TripInstance{
		TripInstanceID: "trip-2026-12-02-L12-0805",
		LineID:         "L12",
		Stops: []ScheduledStop{
			{
				StopID:              "S01",
				Name:                "Estação Central",
				ScheduledArrivalUTC: mustUTC("2026-12-02T08:05:00Z"),
			},
			{
				StopID:              "S02",
				Name:                "Praça da República",
				ScheduledArrivalUTC: mustUTC("2026-12-02T08:15:00Z"),
			},
			{
				StopID:              "S03",
				Name:                "Polo II",
				ScheduledArrivalUTC: mustUTC("2026-12-02T08:25:00Z"),
			},
		},
	}
}

func TestProjectTripOnTime(t *testing.T) {
	t.Run("no disruptions yields ON_TIME and preserves UTC times", func(t *testing.T) {
		lisbonPlusOne := time.FixedZone("WEST", 3600)
		trip := TripInstance{
			TripInstanceID: "trip-2026-07-15-L1-0800",
			LineID:         "L1",
			Stops: []ScheduledStop{
				{
					StopID:              "S01",
					Name:                "Estação Central",
					ScheduledArrivalUTC: time.Date(2026, 7, 15, 9, 0, 0, 0, lisbonPlusOne),
				},
			},
		}

		got := ProjectTrip(trip, nil)

		if got.Status != TripStatusOnTime {
			t.Fatalf("Status = %q, want %q", got.Status, TripStatusOnTime)
		}
		if got.Disruption != nil {
			t.Fatalf("Disruption = %+v, want nil", got.Disruption)
		}
		if len(got.Stops) != 1 {
			t.Fatalf("len(Stops) = %d, want 1", len(got.Stops))
		}
		stop := got.Stops[0]
		if stop.StopStatus != StopStatusOnTime {
			t.Errorf("StopStatus = %q, want %q", stop.StopStatus, StopStatusOnTime)
		}
		wantUTC := mustUTC("2026-07-15T08:00:00Z")
		if !stop.ScheduledArrivalUTC.Equal(wantUTC) || stop.ScheduledArrivalUTC.Location() != time.UTC {
			t.Errorf("ScheduledArrivalUTC = %v (%v), want %v (UTC)", stop.ScheduledArrivalUTC, stop.ScheduledArrivalUTC.Location(), wantUTC)
		}
		if stop.EstimatedArrivalUTC == nil || !stop.EstimatedArrivalUTC.Equal(wantUTC) || stop.EstimatedArrivalUTC.Location() != time.UTC {
			t.Errorf("EstimatedArrivalUTC = %v, want %v (UTC)", stop.EstimatedArrivalUTC, wantUTC)
		}
	})

	t.Run("resolved and unrelated disruptions are ignored", func(t *testing.T) {
		trip := baseTrip()
		disruptions := []Disruption{
			{
				ID:             "DIS-RESOLVED",
				Type:           DisruptionTypeDelay,
				Scope:          DisruptionScopeTrip,
				Status:         DisruptionStateResolved,
				TripInstanceID: trip.TripInstanceID,
				DelayMinutes:   15,
				Message:        "Cleared incident",
			},
			{
				ID:      "DIS-OTHER-LINE",
				Type:    DisruptionTypeCancellation,
				Scope:   DisruptionScopeLine,
				Status:  DisruptionStateActive,
				LineID:  "L99",
				Message: "Cancelled other line",
			},
			{
				ID:        "DIS-OTHER-PERIOD",
				Type:      DisruptionTypeDelay,
				Scope:     DisruptionScopePeriod,
				Status:    DisruptionStateActive,
				LineID:    trip.LineID,
				StartTime: mustUTC("2026-12-02T12:00:00Z"),
				EndTime:   mustUTC("2026-12-02T13:00:00Z"),
				Message:   "Afternoon delay",
			},
		}

		got := ProjectTrip(trip, disruptions)
		if got.Status != TripStatusOnTime {
			t.Fatalf("Status = %q, want %q", got.Status, TripStatusOnTime)
		}
		if got.Disruption != nil {
			t.Fatalf("Disruption = %+v, want nil", got.Disruption)
		}
		for _, stop := range got.Stops {
			if stop.StopStatus != StopStatusOnTime {
				t.Errorf("stop %s status = %q, want %q", stop.StopID, stop.StopStatus, StopStatusOnTime)
			}
		}
	})
}

func TestProjectTripDelayed(t *testing.T) {
	t.Run("applies constant delay offset to all remaining stops", func(t *testing.T) {
		trip := baseTrip()
		trip.Stops[0].Completed = true
		perStopOverride := mustUTC("2026-12-02T08:40:00Z")
		trip.Stops[2].EstimatedArrivalUTC = &perStopOverride

		disruptions := []Disruption{
			{
				ID:             "DIS-01",
				Type:           DisruptionTypeDelay,
				Scope:          DisruptionScopeTrip,
				Status:         DisruptionStateActive,
				TripInstanceID: trip.TripInstanceID,
				DelayMinutes:   10,
				Message:        "Traffic congestion on Avenida Central",
			},
		}

		got := ProjectTrip(trip, disruptions)

		if got.Status != TripStatusDelayed {
			t.Fatalf("Status = %q, want %q", got.Status, TripStatusDelayed)
		}
		if got.Disruption == nil {
			t.Fatal("expected non-nil Disruption")
		}
		if got.Disruption.Type != DisruptionTypeDelay {
			t.Errorf("Disruption.Type = %q, want %q", got.Disruption.Type, DisruptionTypeDelay)
		}
		if got.Disruption.DelayMinutes == nil || *got.Disruption.DelayMinutes != 10 {
			t.Errorf("Disruption.DelayMinutes = %v, want 10", got.Disruption.DelayMinutes)
		}
		if got.Disruption.DivertedToLine != nil {
			t.Errorf("Disruption.DivertedToLine = %v, want nil", got.Disruption.DivertedToLine)
		}
		if got.Disruption.Message != "Traffic congestion on Avenida Central" {
			t.Errorf("Disruption.Message = %q", got.Disruption.Message)
		}

		// Completed stop remains ON_TIME.
		if got.Stops[0].StopStatus != StopStatusOnTime {
			t.Errorf("S01 StopStatus = %q, want %q", got.Stops[0].StopStatus, StopStatusOnTime)
		}
		if !got.Stops[0].EstimatedArrivalUTC.Equal(mustUTC("2026-12-02T08:05:00Z")) {
			t.Errorf("S01 EstimatedArrivalUTC = %v, want 08:05Z", got.Stops[0].EstimatedArrivalUTC)
		}

		// Remaining stop gets +10 min offset.
		if got.Stops[1].StopStatus != StopStatusDelayed {
			t.Errorf("S02 StopStatus = %q, want %q", got.Stops[1].StopStatus, StopStatusDelayed)
		}
		if !got.Stops[1].EstimatedArrivalUTC.Equal(mustUTC("2026-12-02T08:25:00Z")) {
			t.Errorf("S02 EstimatedArrivalUTC = %v, want 08:25Z", got.Stops[1].EstimatedArrivalUTC)
		}

		// AM-10: per-stop estimate override takes precedence.
		if got.Stops[2].StopStatus != StopStatusDelayed {
			t.Errorf("S03 StopStatus = %q, want %q", got.Stops[2].StopStatus, StopStatusDelayed)
		}
		if !got.Stops[2].EstimatedArrivalUTC.Equal(perStopOverride) {
			t.Errorf("S03 EstimatedArrivalUTC = %v, want %v", got.Stops[2].EstimatedArrivalUTC, perStopOverride)
		}
	})

	t.Run("line-scoped delay applies to matching trip in time window", func(t *testing.T) {
		trip := baseTrip()
		disruptions := []Disruption{
			{
				ID:           "DIS-LINE-DELAY",
				Type:         DisruptionTypeDelay,
				Scope:        DisruptionScopeLine,
				Status:       DisruptionStateActive,
				LineID:       "L12",
				StartTime:    mustUTC("2026-12-02T08:10:00Z"),
				DelayMinutes: 5,
				Message:      "Roadworks",
			},
		}

		got := ProjectTrip(trip, disruptions)
		if got.Status != TripStatusDelayed {
			t.Fatalf("Status = %q, want %q", got.Status, TripStatusDelayed)
		}
		if got.Stops[0].StopStatus != StopStatusOnTime {
			t.Errorf("S01 before StartTime status = %q, want %q", got.Stops[0].StopStatus, StopStatusOnTime)
		}
		if got.Stops[1].StopStatus != StopStatusDelayed || !got.Stops[1].EstimatedArrivalUTC.Equal(mustUTC("2026-12-02T08:20:00Z")) {
			t.Errorf("S02 = %+v, want DELAYED at 08:20Z", got.Stops[1])
		}
	})
}

func TestProjectTripCancelled(t *testing.T) {
	t.Run("full trip cancellation marks all stops CANCELLED", func(t *testing.T) {
		trip := baseTrip()
		disruptions := []Disruption{
			{
				ID:             "DIS-CANCEL-ALL",
				Type:           DisruptionTypeCancellation,
				Scope:          DisruptionScopeTrip,
				Status:         DisruptionStateActive,
				TripInstanceID: trip.TripInstanceID,
				Message:        "Vehicle mechanical failure",
			},
		}

		got := ProjectTrip(trip, disruptions)

		if got.Status != TripStatusCancelled {
			t.Fatalf("Status = %q, want %q", got.Status, TripStatusCancelled)
		}
		if got.Disruption == nil || got.Disruption.Type != DisruptionTypeCancellation {
			t.Fatalf("Disruption = %+v, want CANCELLATION", got.Disruption)
		}
		if got.Disruption.DelayMinutes != nil || got.Disruption.DivertedToLine != nil {
			t.Errorf("expected nil delayMinutes and divertedToLine, got %+v", got.Disruption)
		}

		for _, stop := range got.Stops {
			if stop.StopStatus != StopStatusCancelled {
				t.Errorf("stop %s StopStatus = %q, want %q", stop.StopID, stop.StopStatus, StopStatusCancelled)
			}
			if stop.EstimatedArrivalUTC != nil {
				t.Errorf("stop %s EstimatedArrivalUTC = %v, want nil", stop.StopID, stop.EstimatedArrivalUTC)
			}
		}
	})

	t.Run("mid-trip cancellation preserves completed stops and marks subsequent CANCELLED", func(t *testing.T) {
		trip := baseTrip()
		trip.Stops[0].Completed = true
		disruptions := []Disruption{
			{
				ID:        "DIS-CANCEL-MID",
				Type:      DisruptionTypeCancellation,
				Scope:     DisruptionScopeStop,
				Status:    DisruptionStateActive,
				StopID:    "S02",
				StartTime: mustUTC("2026-12-02T08:10:00Z"),
				Message:   "Terminated early at Estação Central",
			},
		}

		got := ProjectTrip(trip, disruptions)

		if got.Status != TripStatusCancelled {
			t.Fatalf("Status = %q, want %q", got.Status, TripStatusCancelled)
		}
		if got.Stops[0].StopStatus != StopStatusOnTime {
			t.Errorf("S01 StopStatus = %q, want %q", got.Stops[0].StopStatus, StopStatusOnTime)
		}
		if got.Stops[1].StopStatus != StopStatusCancelled {
			t.Errorf("S02 StopStatus = %q, want %q", got.Stops[1].StopStatus, StopStatusCancelled)
		}
		if got.Stops[2].StopStatus != StopStatusCancelled {
			t.Errorf("S03 StopStatus = %q, want %q", got.Stops[2].StopStatus, StopStatusCancelled)
		}
	})
}

func TestProjectTripDiverted(t *testing.T) {
	t.Run("marks skipped stops NOT_SERVED and inserts replacement stops as DIVERTED_FROM_LINE", func(t *testing.T) {
		trip := baseTrip()
		disruptions := []Disruption{
			{
				ID:             "DIS-DIVERT-01",
				Type:           DisruptionTypeDiversion,
				Scope:          DisruptionScopeTrip,
				Status:         DisruptionStateActive,
				TripInstanceID: trip.TripInstanceID,
				DivertedToLine: "L1",
				SkippedStopIDs: []string{"S02"},
				ReplacementStops: []ScheduledStop{
					{
						StopID:              "S09",
						Name:                "Portagem (Desvio)",
						ScheduledArrivalUTC: mustUTC("2026-12-02T08:17:00Z"),
					},
				},
				Message: "Diverted via Avenida Emídio Navarro",
			},
		}

		got := ProjectTrip(trip, disruptions)

		if got.Status != TripStatusDiverted {
			t.Fatalf("Status = %q, want %q", got.Status, TripStatusDiverted)
		}
		if got.Disruption == nil || got.Disruption.Type != DisruptionTypeDiversion {
			t.Fatalf("Disruption = %+v, want DIVERSION", got.Disruption)
		}
		if got.Disruption.DivertedToLine == nil || *got.Disruption.DivertedToLine != "L1" {
			t.Errorf("DivertedToLine = %v, want %q", got.Disruption.DivertedToLine, "L1")
		}
		if len(got.Stops) != 4 {
			t.Fatalf("len(Stops) = %d, want 4", len(got.Stops))
		}

		if got.Stops[0].StopID != "S01" || got.Stops[0].StopStatus != StopStatusOnTime {
			t.Errorf("Stops[0] = %+v, want S01 ON_TIME", got.Stops[0])
		}
		if got.Stops[1].StopID != "S02" || got.Stops[1].StopStatus != StopStatusNotServed || got.Stops[1].EstimatedArrivalUTC != nil {
			t.Errorf("Stops[1] = %+v, want S02 NOT_SERVED with nil estimate", got.Stops[1])
		}
		if got.Stops[2].StopID != "S09" || got.Stops[2].StopStatus != StopStatusDivertedFromLine {
			t.Errorf("Stops[2] = %+v, want S09 DIVERTED_FROM_LINE", got.Stops[2])
		}
		if got.Stops[2].DivertedFromLine == nil || *got.Stops[2].DivertedFromLine != "L12" {
			t.Errorf("Stops[2].DivertedFromLine = %v, want %q", got.Stops[2].DivertedFromLine, "L12")
		}
		if got.Stops[2].EstimatedArrivalUTC == nil || !got.Stops[2].EstimatedArrivalUTC.Equal(mustUTC("2026-12-02T08:17:00Z")) {
			t.Errorf("Stops[2].EstimatedArrivalUTC = %v, want 08:17Z", got.Stops[2].EstimatedArrivalUTC)
		}
		if got.Stops[3].StopID != "S03" || got.Stops[3].StopStatus != StopStatusOnTime {
			t.Errorf("Stops[3] = %+v, want S03 ON_TIME", got.Stops[3])
		}
	})

	t.Run("stop-scoped diversion without explicit SkippedStopIDs marks target stop NOT_SERVED", func(t *testing.T) {
		trip := baseTrip()
		disruptions := []Disruption{
			{
				ID:             "DIS-DIVERT-STOP",
				Type:           DisruptionTypeDiversion,
				Scope:          DisruptionScopeStop,
				Status:         DisruptionStateActive,
				StopID:         "S02",
				DivertedToLine: "L2",
				Message:        "Stop closed for maintenance",
			},
		}

		got := ProjectTrip(trip, disruptions)

		if got.Status != TripStatusDiverted {
			t.Fatalf("Status = %q, want %q", got.Status, TripStatusDiverted)
		}
		if got.Stops[0].StopStatus != StopStatusOnTime {
			t.Errorf("S01 StopStatus = %q, want %q", got.Stops[0].StopStatus, StopStatusOnTime)
		}
		if got.Stops[1].StopStatus != StopStatusNotServed {
			t.Errorf("S02 StopStatus = %q, want %q", got.Stops[1].StopStatus, StopStatusNotServed)
		}
		if got.Stops[2].StopStatus != StopStatusOnTime {
			t.Errorf("S03 StopStatus = %q, want %q", got.Stops[2].StopStatus, StopStatusOnTime)
		}
	})
}

func TestProjectTripPrecedence(t *testing.T) {
	trip := baseTrip()
	disruptions := []Disruption{
		{
			ID:             "DIS-DELAY",
			Type:           DisruptionTypeDelay,
			Scope:          DisruptionScopeTrip,
			Status:         DisruptionStateActive,
			TripInstanceID: trip.TripInstanceID,
			DelayMinutes:   10,
			Message:        "Delay",
		},
		{
			ID:             "DIS-DIVERT",
			Type:           DisruptionTypeDiversion,
			Scope:          DisruptionScopeLine,
			Status:         DisruptionStateActive,
			LineID:         trip.LineID,
			DivertedToLine: "L1",
			SkippedStopIDs: []string{"S02"},
			Message:        "Diversion",
		},
		{
			ID:             "DIS-CANCEL",
			Type:           DisruptionTypeCancellation,
			Scope:          DisruptionScopeTrip,
			Status:         DisruptionStateActive,
			TripInstanceID: trip.TripInstanceID,
			Message:        "Cancelled",
		},
	}

	got := ProjectTrip(trip, disruptions)
	if got.Status != TripStatusCancelled {
		t.Errorf("Status = %q, want %q (CANCELLATION takes precedence)", got.Status, TripStatusCancelled)
	}
}
