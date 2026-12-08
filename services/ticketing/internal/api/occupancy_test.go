package api

import (
	"encoding/json"
	"reflect"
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
	if w.Code != 200 {
		t.Fatalf("unknown trip: %d %s", w.Code, w.Body)
	}
	missing := assertOccupancyShape(t, o)
	if missing.TripInstanceID != "trip-1" || missing.CurrentOccupancy != 0 ||
		missing.Status != "LOW" || missing.UpdatedAt != nil || missing.MaxCapacity != 80 || missing.Remaining != 80 {
		t.Fatalf("unknown trip: %+v", missing)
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
	if w.Code != 200 || o["current_occupancy"] != float64(71) || o["status"] != "MEDIUM" || o["remaining"] != float64(9) {
		t.Fatalf("adjustment: %d %s", w.Code, w.Body)
	}

	v := e.do("POST", "/api/validations", staff(t), "k1", validationBody(id, "trip-1"))
	json.Unmarshal(v.Body.Bytes(), &o)
	if o["status"] != "ACCEPTED" || o["trip_full"] != true {
		t.Fatalf("72/80 must be FULL and still accepted: %s", v.Body)
	}

	w = e.do("GET", "/api/occupancy/trip-1", "", "", "")
	o = nil
	json.Unmarshal(w.Body.Bytes(), &o)
	full := assertOccupancyShape(t, o)
	if w.Code != 200 || full.CurrentOccupancy != 72 || full.Status != "FULL" || full.UpdatedAt == nil {
		t.Fatalf("full trip GET: %d %s", w.Code, w.Body)
	}

	w = e.do("GET", "/api/occupancy?trip_instance_id=trip-2,trip-1", "", "", "")
	var list []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || w.Code != 200 || len(list) != 2 {
		t.Fatalf("batch: %d %s (%v)", w.Code, w.Body, err)
	}
	first, second := assertOccupancyShape(t, list[0]), assertOccupancyShape(t, list[1])
	missing.TripInstanceID = "trip-2"
	if !reflect.DeepEqual(first, missing) || !reflect.DeepEqual(second, full) {
		t.Fatalf("batch differs from single-trip results: %s", w.Body)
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
	custom := assertOccupancyShape(t, raw)
	if custom.Status != "MEDIUM" || custom.CurrentOccupancy != 35 || custom.MaxCapacity != 100 {
		t.Fatalf("unexpected custom threshold response: %s", w.Body.String())
	}

	if w := e.do("GET", "/api/occupancy/%20", "", "", ""); w.Code != 400 {
		t.Fatalf("blank trip_instance_id: want 400, got %d", w.Code)
	}
}

func assertOccupancyShape(t *testing.T, raw map[string]any) occupancyJSON {
	t.Helper()
	keys := []string{"trip_instance_id", "current_occupancy", "max_capacity", "remaining", "status", "manual_adjustment", "updated_at"}
	if len(raw) != len(keys) {
		t.Fatalf("unexpected occupancy fields: %+v", raw)
	}
	for _, key := range keys {
		if _, ok := raw[key]; !ok {
			t.Fatalf("missing occupancy field %q: %+v", key, raw)
		}
	}
	body, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	var result occupancyJSON
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	return result
}
