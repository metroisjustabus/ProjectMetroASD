package api

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func TestStaffRoutePropagation(t *testing.T) {
	lisbon, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(lisbon)
	for _, boundary := range []struct {
		name      string
		daysUntil int
	}{
		{"day-before", 1},
		{"effective-day", 0},
	} {
		t.Run(boundary.name, func(t *testing.T) {
			ctx := context.Background()
			router, network := testNetworkRouter(t, false)
			effective := now.AddDate(0, 0, boundary.daysUntil)
			editTime := effective.AddDate(0, 0, -8)
			effectiveDate := effective.Format(time.DateOnly)
			publishedDate := effective.AddDate(0, 0, -1).Format(time.DateOnly)
			if err := network.SeedNetwork(ctx, editTime); err != nil {
				t.Fatal(err)
			}
			if err := network.SeedStopSchedules(ctx); err != nil {
				t.Fatal(err)
			}

			lines := decode[[]store.Line](t, get(t, router, "/api/lines", 200))
			byCode := make(map[string]store.Line)
			for _, line := range lines {
				byCode[line.Code] = line
			}
			l2, l3 := byCode["L2"], byCode["L3"]
			if l2.ID == "" || l3.ID == "" {
				t.Fatal("seeded network is missing L2 or L3")
			}
			linePath := "/api/lines/" + l3.ID + "/stops"
			original := decode[[]store.LineStop](t, get(t, router, linePath, 200))
			sharedIndex := slices.IndexFunc(original, func(stop store.LineStop) bool { return stop.Code == "STOP_34" })
			if sharedIndex < 0 {
				t.Fatal("seeded L3 is missing Loja do Cidadão")
			}
			shared := original[sharedIndex]

			published := datedRouteTrips(t, router, l2.ID, publishedDate)
			publishedL3 := datedRouteTrips(t, router, l3.ID, publishedDate)
			outboundPath := "/api/trips/" + published["OUTBOUND"].ID
			schedule := decode[store.TripStopSchedules](t, get(t, router, outboundPath+"/stop-schedules", 200))
			cancelled, err := network.CreateDisruption(ctx, published["OUTBOUND"].ID, store.DisruptionInput{
				Type: "CANCELLATION", Description: "T2 road closure",
				FirstStopScheduleID: schedule.Stops[1].ID,
			}, editTime)
			if err != nil {
				t.Fatal(err)
			}
			history := decode[store.DisruptionHistory](t, get(t, router, outboundPath+"/disruptions", 200))
			if cancelled.TripStatus != "CANCELLED" || history.CurrentDisruptionID != cancelled.Disruption.ID || len(history.Disruptions) != 1 || history.Disruptions[0].Status != "ACTIVE" {
				t.Fatalf("expected an active cancellation before editing: %+v", history)
			}

			// R4 / FR4: snapshot trip rows, stop occurrences (including scheduled
			// and estimated times), and disruption history before the route write.
			l2TripListPath := "/api/trips?date=" + publishedDate + "&line_id=" + l2.ID
			publishedPaths := []string{l2TripListPath, outboundPath + "/disruptions", outboundPath + "/stop-schedules",
				"/api/trips/" + published["INBOUND"].ID + "/stop-schedules",
				"/api/trips?date=" + publishedDate + "&line_id=" + l3.ID,
				"/api/trips/" + publishedL3["OUTBOUND"].ID + "/stop-schedules",
				"/api/trips/" + publishedL3["INBOUND"].ID + "/stop-schedules",
			}
			before := make(map[string]string)
			for _, path := range publishedPaths {
				before[path] = get(t, router, path, 200).Body.String()
			}

			newInput := store.StopInput{Code: "T2NEW035", Name: "T2 New Stop", Zone: "Z1", IsActive: true}
			newStop, err := network.SaveStop(ctx, "", newInput, editTime)
			if err != nil {
				t.Fatal(err)
			}
			newInput.Name = "T2 Renamed Stop"
			if _, err := network.SaveStop(ctx, newStop.ID, newInput, editTime); err != nil {
				t.Fatal(err)
			}

			l2Route := routeInputs(t, network, l2.ID, effectiveDate, editTime)
			l2Stops := decode[[]store.LineStop](t, get(t, router, "/api/lines/"+l2.ID+"/stops", 200))
			aeminium := slices.IndexFunc(l2Stops, func(stop store.LineStop) bool { return stop.Code == "STOP_05" })
			if aeminium < 1 || l2Stops[aeminium].Name != "Aeminium" || l2Route[aeminium].Minutes != 2 {
				t.Fatal("unexpected seeded Aeminium segment")
			}
			l2Route[aeminium].Minutes = 5
			saveRouteVersion(t, network, l2.ID, effectiveDate, editTime, l2Route)

			// R1–R3 / FR2–FR4: supersede a pending route by removing the
			// shared stop and one of three occurrences of the new stop.
			l3Route := routeInputs(t, network, l3.ID, effectiveDate, editTime)
			l3Route = slices.Insert(l3Route, 2, store.RouteStopInput{StopID: newStop.ID, Minutes: 4})
			l3Route = slices.Insert(l3Route, 4, store.RouteStopInput{StopID: newStop.ID, Minutes: 6})
			l3Route = append(l3Route, store.RouteStopInput{StopID: newStop.ID, Minutes: 8})
			saveRouteVersion(t, network, l3.ID, effectiveDate, editTime, l3Route)
			l3Route = slices.DeleteFunc(l3Route[:len(l3Route)-1], func(stop store.RouteStopInput) bool {
				return stop.StopID == shared.ID
			})
			saveRouteVersion(t, network, l3.ID, effectiveDate, editTime, l3Route)

			deactivate := store.StopInput{Name: shared.Name, Zone: shared.Zone, IsActive: false}
			if _, err := network.SaveStop(ctx, shared.ID, deactivate, effective); !errors.Is(err, store.ErrNetworkConflict) {
				t.Fatalf("deactivation of stop still served by L2: %v", err)
			}

			route := decode[[]store.LineStop](t, get(t, router, linePath, 200))
			sharedDetails := decode[store.StopDetails](t, get(t, router, "/api/stops/"+shared.ID, 200))
			newDetails := decode[store.StopDetails](t, get(t, router, "/api/stops/"+newStop.ID, 200))
			if newDetails.Code != newInput.Code || newDetails.Name != newInput.Name {
				t.Fatalf("fresh stop metadata: %+v", newDetails)
			}
			if boundary.daysUntil == 1 {
				if !reflect.DeepEqual(route, original) || !reflect.DeepEqual(sharedDetails.Lines, []store.Line{l2, l3}) || len(newDetails.Lines) != 0 {
					t.Fatal("a pending route edit leaked into public reads")
				}
			} else {
				if len(route) != len(l3Route) || !reflect.DeepEqual(sharedDetails.Lines, []store.Line{l2}) || !reflect.DeepEqual(newDetails.Lines, []store.Line{l3}) {
					t.Fatalf("wrong effective route length or membership: %d, shared=%+v, new=%+v", len(route), sharedDetails.Lines, newDetails.Lines)
				}
				for i, stop := range route {
					if stop.ID != l3Route[i].StopID || stop.SequenceOrder != i+1 {
						t.Fatalf("effective route occurrence %d: %+v", i+1, stop)
					}
					if stop.ID == newStop.ID && (stop.Name != newInput.Name || stop.Code != newInput.Code) {
						t.Fatalf("stale metadata for new route occurrence: %+v", stop)
					}
				}
			}

			pendingPath := "/api/trips?date=" + effectiveDate
			if pending := decode[[]store.TripInstance](t, get(t, router, pendingPath, 200)); len(pending) != 0 {
				t.Fatalf("effective date already had %d published trips before window refresh", len(pending))
			}
			if err := network.RefreshServiceWindow(ctx, effective.AddDate(0, 0, -7)); err != nil {
				t.Fatal(err)
			}
			for _, path := range publishedPaths {
				if after := get(t, router, path, 200).Body.String(); after != before[path] {
					t.Fatalf("published response changed for %s", path)
				}
			}

			freshL2 := datedRouteTrips(t, router, l2.ID, effectiveDate)
			freshL3 := datedRouteTrips(t, router, l3.ID, effectiveDate)
			for _, direction := range []string{"OUTBOUND", "INBOUND"} {
				oldTrip, freshTrip := published[direction], freshL2[direction]
				if oldTrip.ID == freshTrip.ID {
					t.Fatalf("%s reused a published trip ID", direction)
				}
				oldStops, oldOffsets := routeTripOffsets(t, router, oldTrip, lisbon)
				newStops, newOffsets := routeTripOffsets(t, router, freshTrip, lisbon)
				if !slices.Equal(oldStops, newStops) {
					t.Fatalf("timing-only edit changed L2 %s stop order", direction)
				}
				aeminiumIndex := slices.Index(oldStops, l2Stops[aeminium].ID)
				if aeminiumIndex < 0 {
					t.Fatalf("Aeminium absent from published %s trip", direction)
				}
				firstShift := aeminiumIndex
				if direction == "INBOUND" {
					firstShift++
				}
				for i, got := range newOffsets {
					want := oldOffsets[i]
					if i >= firstShift {
						want += 3 * time.Minute
					}
					if got != want {
						t.Fatalf("L2 %s occurrence %d offset: got %s, want %s", direction, i+1, got, want)
					}
				}

				wantRoute := slices.Clone(l3Route)
				if direction == "INBOUND" {
					slices.Reverse(wantRoute)
				}
				gotStops, gotOffsets := routeTripOffsets(t, router, freshL3[direction], lisbon)
				if len(gotStops) != len(wantRoute) {
					t.Fatalf("L3 %s got %d occurrences, want %d", direction, len(gotStops), len(wantRoute))
				}
				var wantOffset time.Duration
				for i, stop := range wantRoute {
					if gotStops[i] != stop.StopID || gotOffsets[i] != wantOffset {
						t.Fatalf("L3 %s occurrence %d: got %s at %s, want %s at %s", direction, i+1, gotStops[i], gotOffsets[i], stop.StopID, wantOffset)
					}
					if i+1 < len(wantRoute) {
						edge := wantRoute[i+1].Minutes
						if direction == "INBOUND" {
							edge = stop.Minutes
						}
						wantOffset += time.Duration(edge) * time.Minute
					}
				}
				t.Logf("%s: L2 published %s (%s), new %s (%s), Aeminium %s → %s, first shifted occurrence %d; L3 new %s, %d occurrences",
					direction, oldTrip.ID, oldTrip.Date, freshTrip.ID, freshTrip.Date, oldOffsets[aeminiumIndex], newOffsets[aeminiumIndex], firstShift+1, freshL3[direction].ID, len(gotStops))
			}
			t.Logf("public read %s, route effective %s, L3 public occurrences %d, preserved cancellation %s",
				now.Format(time.DateOnly), effectiveDate, len(route), history.CurrentDisruptionID)
		})
	}
}

func routeInputs(t *testing.T, network *store.Store, lineID, eligible string, now time.Time) []store.RouteStopInput {
	t.Helper()
	route, err := network.AdminRoute(context.Background(), lineID, now)
	if err != nil || route.FirstEligible != eligible {
		t.Fatalf("first eligible date = %s, want %s (%v)", route.FirstEligible, eligible, err)
	}
	var inputs []store.RouteStopInput
	for _, entry := range route.Entries {
		inputs = append(inputs, entry.RouteStopInput)
	}
	return inputs
}

func saveRouteVersion(t *testing.T, network *store.Store, lineID, date string, now time.Time, stops []store.RouteStopInput) {
	t.Helper()
	saved, err := network.SaveRoute(context.Background(), lineID, store.RouteInput{ValidFrom: date, Stops: stops}, now)
	if err != nil || len(saved.Entries) < len(stops) || saved.Entries[0].ValidFrom != date {
		t.Fatalf("failed to save version effective %s: %v", date, err)
	}
}

func datedRouteTrips(t *testing.T, router *gin.Engine, lineID, date string) map[string]store.TripInstance {
	t.Helper()
	trips := decode[[]store.TripInstance](t, get(t, router, "/api/trips?date="+date+"&line_id="+lineID, 200))
	selected := make(map[string]store.TripInstance)
	for _, trip := range trips {
		if trip.LineID != lineID || trip.Date != date {
			t.Fatalf("unexpected dated trip: %+v", trip)
		}
		if _, exists := selected[trip.Direction]; !exists {
			selected[trip.Direction] = trip
		}
	}
	if selected["OUTBOUND"].ID == "" || selected["INBOUND"].ID == "" {
		t.Fatalf("expected trips in both directions for %s", date)
	}
	return selected
}

func routeTripOffsets(t *testing.T, router *gin.Engine, trip store.TripInstance, location *time.Location) ([]string, []time.Duration) {
	t.Helper()
	schedule := decode[store.TripStopSchedules](t, get(t, router, "/api/trips/"+trip.ID+"/stop-schedules", 200))
	departure, err := time.ParseInLocation(time.DateTime, trip.Date+" "+trip.DepartureTime, location)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	var offsets []time.Duration
	seen := make(map[string]bool)
	for i, stop := range schedule.Stops {
		if stop.SequenceOrder != i+1 || stop.ID == "" || seen[stop.ID] {
			t.Fatalf("invalid stop occurrence on trip %s: %+v", trip.ID, stop)
		}
		arrival, err := time.Parse(time.RFC3339, stop.ScheduledArrival)
		if err != nil || stop.ScheduledDeparture != stop.ScheduledArrival {
			t.Fatalf("invalid scheduled time on trip %s: %+v (%v)", trip.ID, stop, err)
		}
		seen[stop.ID] = true
		ids = append(ids, stop.StopID)
		offsets = append(offsets, arrival.Sub(departure))
	}
	return ids, offsets
}
