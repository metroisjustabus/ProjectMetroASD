package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

func TestOccupancyEndpoints(t *testing.T) {
	e, _, id := newValidationEnv(t)
	w := e.do("GET", "/api/occupancy/trip-1", "", "", "")
	var o map[string]any
	json.Unmarshal(w.Body.Bytes(), &o)
	if w.Code != 200 || o["current_occupancy"] != float64(0) || o["status"] != "LOW" || o["updated_at"] != nil ||
		o["tripInstanceId"] != "trip-1" || o["currentOccupancy"] != float64(0) || o["maxCapacity"] != float64(80) ||
		o["occupancyPercentage"] != float64(0) || o["capacityStatus"] != "LOW" {
		t.Fatalf("unknown trip: %d %s", w.Code, w.Body)
	}

	if w := e.do("PUT", "/api/occupancy/trip-1/adjustment", passenger(t, "user-a"), "", `{"manual_adjustment":5}`); w.Code != 403 {
		t.Fatalf("passenger adjustment: want 403, got %d", w.Code)
	}
	if w := e.do("PUT", "/api/occupancy/trip-1/adjustment", "", "", `{"manual_adjustment":5}`); w.Code != 401 {
		t.Fatalf("anonymous adjustment: want 401, got %d", w.Code)
	}
	if w := e.do("PUT", "/api/occupancy/trip-1/adjustment", staff(t), "", `{}`); w.Code != 400 {
		t.Fatalf("missing value: want 400, got %d", w.Code)
	}
	w = e.do("PUT", "/api/occupancy/trip-1/adjustment", staff(t), "", `{"manual_adjustment":71}`)
	json.Unmarshal(w.Body.Bytes(), &o)
	if w.Code != 200 || o["current_occupancy"] != float64(71) || o["status"] != "MEDIUM" || o["remaining"] != float64(9) ||
		o["occupancyPercentage"] != float64(88) || o["capacityStatus"] != "MEDIUM" {
		t.Fatalf("adjustment: %d %s", w.Code, w.Body)
	}

	v := e.do("POST", "/api/validations", staff(t), "k1", validationBody(id, "trip-1"))
	json.Unmarshal(v.Body.Bytes(), &o)
	if o["status"] != "ACCEPTED" || o["trip_full"] != true {
		t.Fatalf("72/80 must be FULL and still accepted: %s", v.Body)
	}

	w = e.do("GET", "/api/occupancy/trip-1", "", "", "")
	json.Unmarshal(w.Body.Bytes(), &o)
	if w.Code != 200 || o["currentOccupancy"] != float64(72) || o["occupancyPercentage"] != float64(90) || o["capacityStatus"] != "FULL" {
		t.Fatalf("full trip GET: %d %s", w.Code, w.Body)
	}

	w = e.do("GET", "/api/occupancy?trip_instance_id=trip-1,trip-2", "", "", "")
	var list []map[string]any
	json.Unmarshal(w.Body.Bytes(), &list)
	if w.Code != 200 || len(list) != 2 || list[0]["status"] != "FULL" || list[1]["current_occupancy"] != float64(0) {
		t.Fatalf("batch: %d %s", w.Code, w.Body)
	}
	if w := e.do("GET", "/api/occupancy?trip_instance_id=", "", "", ""); w.Code != 400 {
		t.Fatalf("empty list: want 400, got %d", w.Code)
	}
	ids := strings.TrimSuffix(strings.Repeat("t,", 101), ",")
	if w := e.do("GET", "/api/occupancy?trip_instance_id="+ids, "", "", ""); w.Code != 400 {
		t.Fatalf("101 ids: want 400, got %d", w.Code)
	}
}

func TestGetTripOccupancyLiveTrackingContract(t *testing.T) {
	e := newEnv(t)
	e.store.SetOccupancyConfig(store.OccupancyConfig{
		DefaultMaxCapacity: 100,
		Thresholds:         domain.Thresholds{MediumPct: 30, FullPct: 75},
	})

	if w := e.do("PUT", "/api/occupancy/trip-custom/adjustment", staff(t), "", `{"manual_adjustment":35}`); w.Code != 200 {
		t.Fatalf("adjustment status = %d: %s", w.Code, w.Body)
	}

	w := e.do("GET", "/api/occupancy/trip-custom", "", "", "")
	if w.Code != 200 {
		t.Fatalf("status = %d, want 200 (%s)", w.Code, w.Body)
	}
	var raw map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, key := range []string{"tripInstanceId", "currentOccupancy", "maxCapacity", "occupancyPercentage", "capacityStatus"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("missing expected camelCase field %q in %s", key, w.Body.String())
		}
	}
	if raw["capacityStatus"] != "MEDIUM" || raw["occupancyPercentage"] != float64(35) {
		t.Fatalf("unexpected custom threshold response: %s", w.Body.String())
	}

	if w := e.do("GET", "/api/occupancy/%20", "", "", ""); w.Code != 400 {
		t.Fatalf("blank trip_instance_id: want 400, got %d", w.Code)
	}

	// Zero-capacity guard degrades to UNAVAILABLE without dividing by zero.
	e.store.SetOccupancyConfig(store.OccupancyConfig{
		DefaultMaxCapacity: 0,
		Thresholds:         domain.DefaultThresholds,
	})
	w = e.do("GET", "/api/occupancy/trip-zero-cap", "", "", "")
	if w.Code != 200 {
		t.Fatalf("zero-capacity status = %d: %s", w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal zero-cap: %v", err)
	}
	if raw["capacityStatus"] != "UNAVAILABLE" || raw["occupancyPercentage"] != float64(0) {
		t.Fatalf("zero-capacity guard failed: %s", w.Body.String())
	}
}
