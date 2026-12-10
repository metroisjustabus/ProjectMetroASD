package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestNetworkMigrationPreservesPublishedReferences(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	s := &Store{db: db}
	defer s.Close()
	if _, err = db.Exec("CREATE TABLE schema_migrations(version TEXT PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"0001_network.sql", "0002_authentication.sql", "0003_stop_schedules.sql", "0004_disruptions.sql"} {
		if err = s.applyMigration(ctx, name); err != nil {
			t.Fatal(err)
		}
	}
	_, err = db.Exec(`INSERT INTO lines VALUES('line','L','Line','#123456',1);
	INSERT INTO stops VALUES('first','STOP_01','First',NULL,NULL,'Z1'),('second','STOP_19','Second',NULL,NULL,'Z1');
	INSERT INTO line_stops VALUES('ls1','line','first',1,NULL),('ls2','line','second',2,NULL);
	INSERT INTO day_types VALUES('weekday','WEEKDAY','Weekday');
	INSERT INTO trip_templates VALUES('template','line','weekday','08:00:00','OUTBOUND',40);
	INSERT INTO trip_instances(id,trip_template_id,date,status,delay_minutes) VALUES('trip','template','2026-12-09','DELAYED',5);
	INSERT INTO stop_schedules(id,trip_instance_id,stop_id,sequence_order,scheduled_arrival,scheduled_departure,estimated_arrival) VALUES('stop1','trip','first',1,'2026-12-09T08:00:00Z','2026-12-09T08:00:00Z','2026-12-09T08:05:00Z');
	INSERT INTO disruptions(id,type,scope,trip_instance_id,start_time,status,description,first_stop_schedule_id) VALUES('dis','DELAY','TRIP','trip','2026-12-09T08:00:00Z','ACTIVE','Delay','stop1');
	UPDATE trip_instances SET current_disruption_id='dis' WHERE id='trip';`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.applyMigration(ctx, "0005_network_management.sql"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.QueryRow(`SELECT COUNT(*) FROM trip_instances i JOIN trip_template_versions v ON v.id=i.trip_template_version_id
		JOIN disruptions d ON d.id=i.current_disruption_id JOIN stop_schedules ss ON ss.id=d.first_stop_schedule_id
		WHERE i.id='trip' AND v.id='template' AND v.max_capacity=40 AND ss.id='stop1' AND ss.estimated_arrival='2026-12-09T08:05:00Z'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("reference lost: %d %v", count, err)
	}
	if err = db.QueryRow("SELECT minutes_from_previous FROM line_stops WHERE id='ls2'").Scan(&count); err != nil || count != 3 {
		t.Fatalf("backfill: %d %v", count, err)
	}
	if _, err = db.Exec("INSERT INTO trip_instances(id,trip_template_id,date) VALUES('invalid','missing','2026-12-09')"); err == nil {
		t.Fatal("foreign keys not restored")
	}
}
func TestNetworkMigrationRollsBackInvalidReference(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "bad.db")+"?_pragma=foreign_keys(1)&_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &Store{db: db}
	if _, err = db.Exec("CREATE TABLE schema_migrations(version TEXT PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"0001_network.sql", "0002_authentication.sql", "0003_stop_schedules.sql", "0004_disruptions.sql"} {
		if err = s.applyMigration(ctx, name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec("PRAGMA foreign_keys=OFF; INSERT INTO trip_instances(id,trip_template_id,date) VALUES('invalid','missing','2026-12-09'); PRAGMA foreign_keys=ON;"); err != nil {
		t.Fatal(err)
	}
	if err = s.applyMigration(ctx, "0005_network_management.sql"); err == nil {
		t.Fatal("invalid FK accepted")
	}
	var count int
	if err = db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE name='trip_template_versions'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed migration committed: %v %d", err, count)
	}
	if err = db.QueryRow("PRAGMA foreign_keys").Scan(&count); err != nil || count != 1 {
		t.Fatalf("FK not restored: %v %d", err, count)
	}
}

func TestStaffNetworkVersionsAndMaterializesWithoutChangingPublishedTrips(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "network.db")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	if err = s.SeedNetwork(ctx, now); err != nil {
		t.Fatal(err)
	}
	if err = s.SeedStopSchedules(ctx); err != nil {
		t.Fatal(err)
	}
	a, err := s.SaveStop(ctx, "", StopInput{Code: "NEW_A", Name: "New A", Zone: "Z1", IsActive: true}, now)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.SaveStop(ctx, "", StopInput{Code: "NEW_B", Name: "New B", Zone: "Z1", IsActive: true}, now)
	if err != nil {
		t.Fatal(err)
	}
	line, err := s.SaveLine(ctx, "", LineInput{Code: "NEW", Name: "New Line", Color: "#123456"}, now)
	if err != nil {
		t.Fatal(err)
	}
	routeInput := RouteInput{ValidFrom: serviceDate(now), Stops: []RouteStopInput{{StopID: a.ID}, {StopID: b.ID, Minutes: 7}, {StopID: a.ID, Minutes: 3}}}
	if _, err = s.SaveRoute(ctx, line.ID, routeInput, now); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveLine(ctx, line.ID, LineInput{Name: "New Line", Color: "#123456", IsActive: true}, now); err != nil {
		t.Fatal(err)
	}
	calendar, err := s.AdminCalendar(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	var weekdayID, sundayID string
	for _, d := range calendar.DayTypes {
		if d.Code == weekday {
			weekdayID = d.ID
		}
		if d.Code == sundayHoliday {
			sundayID = d.ID
		}
	}
	input := ScheduleInput{LineID: line.ID, DayTypeID: weekdayID, DepartureTime: "08:05", Direction: "OUTBOUND", MaxCapacity: 40, ValidFrom: serviceDate(now), IsActive: true}
	schedule, err := s.SaveSchedule(ctx, "", input, now)
	if err != nil {
		t.Fatal(err)
	}
	trips, err := s.Trips(ctx, serviceDate(now), line.ID)
	if err != nil || len(trips) != 1 {
		t.Fatalf("new trip %v %v", trips, err)
	}
	trip := trips[0]
	before, err := s.StopSchedules(ctx, trip.ID)
	if err != nil || len(before.Stops) != 3 || before.MaxCapacity != 40 || before.Stops[0].ID == before.Stops[2].ID || before.Stops[1].ScheduledArrival != "2026-12-09T08:12:00Z" {
		t.Fatalf("new stops %+v %v", before, err)
	}
	// NM-06 / FR9: the real migrated instance_templates view must also preserve
	// the historical schedule sent to Notification by the integrated delay events.
	factsBefore, err := s.EventFacts(ctx, trip.ID)
	if err != nil || factsBefore.DepartureTime != "08:05:00" || factsBefore.LineID != line.ID {
		t.Fatalf("published event facts: %+v, %v", factsBefore, err)
	}
	if err = s.ApplyTripDelay(ctx, trip.ID, before.Stops[1].ID, 3); err != nil {
		t.Fatal(err)
	}
	before, _ = s.StopSchedules(ctx, trip.ID)
	bad := input
	bad.MaxCapacity = 70
	if _, err = s.SaveSchedule(ctx, schedule.ID, bad, now); !errors.Is(err, ErrNetworkConflict) {
		t.Fatalf("published edit: %v", err)
	}
	newRoute := routeInput
	newRoute.ValidFrom = schedule.FirstEligible
	newRoute.Stops = []RouteStopInput{{StopID: b.ID}, {StopID: a.ID, Minutes: 9}}
	if _, err = s.SaveRoute(ctx, line.ID, newRoute, now); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveStop(ctx, a.ID, StopInput{Name: "New A", Zone: "Z1", IsActive: false}, now); !errors.Is(err, ErrNetworkConflict) {
		t.Fatalf("stop in route: %v", err)
	}
	bad.ValidFrom = schedule.FirstEligible
	bad.DepartureTime = "09:05"
	updated, err := s.SaveSchedule(ctx, schedule.ID, bad, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Versions) != 2 || updated.ID != schedule.ID {
		t.Fatalf("versioned schedule %+v", updated)
	}
	if _, err = s.SaveSchedule(ctx, "", bad, now); !errors.Is(err, ErrNetworkConflict) {
		t.Fatalf("overlap: %v", err)
	}
	after, _ := s.StopSchedules(ctx, trip.ID)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("old published trip changed:\n%+v\n%+v", before, after)
	}
	factsAfter, err := s.EventFacts(ctx, trip.ID)
	if err != nil || !reflect.DeepEqual(factsBefore, factsAfter) {
		t.Fatalf("historical disruption event facts changed: %+v vs %+v (%v)", factsBefore, factsAfter, err)
	}
	exceptionDate := nextDate(schedule.FirstEligible)
	if _, err = s.SaveException(ctx, "", ExceptionInput{Date: serviceDate(now), DayTypeID: sundayID, Reason: "Bad date", IsActive: true}, now); !errors.Is(err, ErrNetworkConflict) {
		t.Fatalf("published calendar change %v", err)
	}
	exception, err := s.SaveException(ctx, "", ExceptionInput{Date: exceptionDate, DayTypeID: sundayID, Reason: "New holiday", IsActive: true}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	future := now.AddDate(0, 0, 8)
	if err = s.SeedNetwork(ctx, future); err != nil {
		t.Fatal(err)
	}
	if err = s.RefreshServiceWindow(ctx, future); err != nil {
		t.Fatal(err)
	}
	after, _ = s.StopSchedules(ctx, trip.ID)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("restart changed published trip")
	}
	trips, err = s.Trips(ctx, schedule.FirstEligible, line.ID)
	if err != nil || len(trips) != 1 || trips[0].DepartureTime != "09:05:00" {
		t.Fatalf("future trip %+v %v", trips, err)
	}
	newTrip, err := s.StopSchedules(ctx, trips[0].ID)
	if err != nil || newTrip.MaxCapacity != 70 || len(newTrip.Stops) != 2 || newTrip.Stops[0].StopID != b.ID {
		t.Fatalf("future snapshot %+v %v", newTrip, err)
	}
	futureFacts, err := s.EventFacts(ctx, trips[0].ID)
	if err != nil || futureFacts.DepartureTime != "09:05:00" || futureFacts.LineID != line.ID {
		t.Fatalf("future event facts: %+v, %v", futureFacts, err)
	}
	holiday, _ := s.Trips(ctx, exception.Date, line.ID)
	if len(holiday) != 0 {
		t.Fatal("holiday generated weekday departure")
	}

	// A retired future departure keeps the old instance and does not return after seed.
	admin, err := s.AdminSchedules(ctx, line.ID, future)
	if err != nil || len(admin) != 1 {
		t.Fatalf("admin schedules %v %v", admin, err)
	}
	retire := bad
	retire.IsActive = false
	retire.ValidFrom = admin[0].FirstEligible
	if _, err = s.SaveSchedule(ctx, schedule.ID, retire, future); err != nil {
		t.Fatal(err)
	}
	future2 := future.AddDate(0, 0, 10)
	if err = s.SeedNetwork(ctx, future2); err != nil {
		t.Fatal(err)
	}
	if err = s.RefreshServiceWindow(ctx, future2); err != nil {
		t.Fatal(err)
	}
	if later, err := s.Trips(ctx, serviceDate(future2), line.ID); err != nil || len(later) != 0 {
		t.Fatalf("retired departure reappeared %v %v", later, err)
	}
	if later, err := s.StopSchedules(ctx, trips[0].ID); err != nil || !reflect.DeepEqual(later, newTrip) {
		t.Fatal("retirement changed historical trip")
	}
}
func TestConcurrentCodeCollisionHasSingleEffect(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "network.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	var wg sync.WaitGroup
	outcomes := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.SaveLine(ctx, "", LineInput{Code: "ONLY", Name: "Only", Color: "#abcdef"}, now)
			outcomes <- err
		}()
	}
	wg.Wait()
	close(outcomes)
	success, conflict := 0, 0
	for err := range outcomes {
		if err == nil {
			success++
		} else if errors.Is(err, ErrNetworkConflict) {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflicts=%d", success, conflict)
	}
}
