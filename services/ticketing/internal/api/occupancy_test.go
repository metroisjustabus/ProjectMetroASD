package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOccupancyEndpoints(t *testing.T) {
	e, _, id := newValidationEnv(t)
	w := e.do("GET", "/api/occupancy/trip-1", "", "", "")
	var o map[string]any
	json.Unmarshal(w.Body.Bytes(), &o)
	if w.Code != 200 || o["current_occupancy"] != float64(0) || o["status"] != "LOW" || o["updated_at"] != nil {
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
	if w.Code != 200 || o["current_occupancy"] != float64(71) || o["status"] != "MEDIUM" || o["remaining"] != float64(9) {
		t.Fatalf("adjustment: %d %s", w.Code, w.Body)
	}

	v := e.do("POST", "/api/validations", staff(t), "k1", validationBody(id, "trip-1"))
	json.Unmarshal(v.Body.Bytes(), &o)
	if o["status"] != "ACCEPTED" || o["trip_full"] != true {
		t.Fatalf("72/80 must be FULL and still accepted: %s", v.Body)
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
