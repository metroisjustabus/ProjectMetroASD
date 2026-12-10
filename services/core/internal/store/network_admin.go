package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNetworkInput    = errors.New("invalid network definition")
	ErrNetworkConflict = errors.New("network definition conflicts with published data or another definition")
	colorPattern       = regexp.MustCompile("^#[0-9a-fA-F]{6}$")
	codePattern        = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
)

func invalidNetwork(message string) error  { return fmt.Errorf("%w: %s", ErrNetworkInput, message) }
func conflictNetwork(message string) error { return fmt.Errorf("%w: %s", ErrNetworkConflict, message) }

func validDate(date string) bool {
	t, err := time.Parse(dateLayout, date)
	return err == nil && t.Year() > 0 && t.Format(dateLayout) == date
}
func nextDate(date string) string {
	t, _ := time.Parse(dateLayout, date)
	return t.AddDate(0, 0, 1).Format(dateLayout)
}

func exists(ctx context.Context, db *sql.Tx, query string, args ...any) (bool, error) {
	var ok bool
	err := db.QueryRowContext(ctx, query, args...).Scan(&ok)
	return ok, err
}
func requireExists(ctx context.Context, tx *sql.Tx, query string, args ...any) error {
	ok, err := exists(ctx, tx, query, args...)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}
func eligibleDate(ctx context.Context, db interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, today, query string, args ...any) (string, error) {
	var date sql.NullString
	if err := db.QueryRowContext(ctx, query, args...).Scan(&date); err != nil {
		return "", err
	}
	if date.Valid && date.String >= today {
		return nextDate(date.String), nil
	}
	return today, nil
}
func lineEligible(ctx context.Context, db interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id, today string) (string, error) {
	return eligibleDate(ctx, db, today, "SELECT MAX(i.date) FROM trip_instances i JOIN instance_templates t ON t.instance_id=i.id WHERE t.line_id=?", id)
}

func (s *Store) networkWrite(ctx context.Context, now time.Time, write func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = write(tx); err != nil {
		return err
	}
	// FR4: published instances and their occurrences are never overwritten.
	if err = materialize(ctx, tx, now); err != nil {
		return err
	}
	return tx.Commit()
}

type LineInput struct {
	Code     string `json:"code,omitempty"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	IsActive bool   `json:"is_active"`
}

func (s *Store) SaveLine(ctx context.Context, id string, input LineInput, now time.Time) (Line, error) {
	creating := id == ""
	input.Name = strings.TrimSpace(input.Name)
	input.Code = strings.TrimSpace(input.Code)
	if input.Name == "" || !colorPattern.MatchString(input.Color) || (creating && !codePattern.MatchString(input.Code)) {
		return Line{}, invalidNetwork("provide a code, name and #RRGGBB colour")
	}
	if creating {
		id = uuid.NewString()
	}
	line := Line{ID: id, Code: input.Code, Name: input.Name, Color: input.Color, IsActive: input.IsActive}
	err := s.networkWrite(ctx, now, func(tx *sql.Tx) error {
		if creating {
			duplicate, err := exists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM lines WHERE code=?)", line.Code)
			if err != nil {
				return err
			}
			if duplicate {
				return conflictNetwork("line code already exists")
			}
			if line.IsActive {
				return conflictNetwork("create an inactive line, define its route, then activate it")
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO lines(id,code,name,color,is_active) VALUES(?,?,?,?,?)", line.ID, line.Code, line.Name, line.Color, line.IsActive)
			return err
		}
		if err := tx.QueryRowContext(ctx, "SELECT code FROM lines WHERE id=?", id).Scan(&line.Code); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if input.Code != "" && input.Code != line.Code {
			return invalidNetwork("the line code is immutable")
		}
		if line.IsActive {
			ok, err := routeAvailable(ctx, tx, id, serviceDate(now))
			if err != nil {
				return err
			}
			if !ok {
				return conflictNetwork("define a valid route before activating a line")
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE lines SET name=?,color=?,is_active=? WHERE id=?", line.Name, line.Color, line.IsActive, id)
		return err
	})
	return line, err
}

type AdminStop struct {
	Stop
	IsActive bool `json:"is_active"`
}
type StopInput struct {
	Code      string   `json:"code,omitempty"`
	Name      string   `json:"name"`
	Zone      string   `json:"zone"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	IsActive  bool     `json:"is_active"`
}

func (s *Store) AdminStops(ctx context.Context) ([]AdminStop, error) {
	return queryList(ctx, s.db, "SELECT "+stopColumns+",s.is_active FROM stops s ORDER BY s.code", func(r *sql.Rows) (AdminStop, error) {
		var stop AdminStop
		err := r.Scan(&stop.ID, &stop.Code, &stop.Name, &stop.Zone, &stop.Latitude, &stop.Longitude, &stop.IsActive)
		return stop, err
	})
}
func coordValid(v *float64, limit float64) bool {
	return v == nil || (!math.IsNaN(*v) && *v >= -limit && *v <= limit)
}
func (s *Store) SaveStop(ctx context.Context, id string, input StopInput, now time.Time) (AdminStop, error) {
	creating := id == ""
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	input.Zone = strings.TrimSpace(input.Zone)
	if input.Name == "" || input.Zone == "" || (creating && !codePattern.MatchString(input.Code)) || !coordValid(input.Latitude, 90) || !coordValid(input.Longitude, 180) {
		return AdminStop{}, invalidNetwork("provide valid stop details")
	}
	if creating {
		id = uuid.NewString()
	}
	stop := AdminStop{Stop: Stop{ID: id, Code: input.Code, Name: input.Name, Zone: input.Zone, Latitude: input.Latitude, Longitude: input.Longitude}, IsActive: input.IsActive}
	err := s.networkWrite(ctx, now, func(tx *sql.Tx) error {
		if creating {
			ok, err := exists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM stops WHERE code=?)", input.Code)
			if err != nil {
				return err
			}
			if ok {
				return conflictNetwork("stop code already exists")
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO stops(id,code,name,zone,latitude,longitude,is_active) VALUES(?,?,?,?,?,?,?)", id, input.Code, input.Name, input.Zone, input.Latitude, input.Longitude, input.IsActive)
			return err
		}
		if err := tx.QueryRowContext(ctx, "SELECT code FROM stops WHERE id=?", id).Scan(&stop.Code); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if input.Code != "" && input.Code != stop.Code {
			return invalidNetwork("the stop code is immutable")
		}
		if !input.IsActive {
			ok, err := exists(ctx, tx, `SELECT EXISTS(SELECT 1 FROM line_stops WHERE stop_id=? AND
			(valid_until IS NULL OR (valid_until>valid_from AND valid_until>?)))`, id, serviceDate(now))
			if err != nil {
				return err
			}
			if ok {
				return conflictNetwork("stop still belongs to a current or future route")
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE stops SET name=?,zone=?,latitude=?,longitude=?,is_active=? WHERE id=?", input.Name, input.Zone, input.Latitude, input.Longitude, input.IsActive, id)
		return err
	})
	return stop, err
}

type RouteStopInput struct {
	StopID   string   `json:"stop_id"`
	Minutes  int      `json:"minutes_from_previous"`
	Distance *float64 `json:"distance_km"`
}
type RouteInput struct {
	ValidFrom string           `json:"valid_from"`
	Stops     []RouteStopInput `json:"stops"`
}
type RouteEntry struct {
	RouteStopInput
	ID         string  `json:"id"`
	Version    string  `json:"route_version"`
	ValidFrom  string  `json:"valid_from"`
	ValidUntil *string `json:"valid_until"`
	Sequence   int     `json:"sequence_order"`
}
type RouteDetails struct {
	FirstEligible string       `json:"first_eligible_date"`
	Entries       []RouteEntry `json:"entries"`
}

func routeAvailable(ctx context.Context, tx *sql.Tx, line, date string) (bool, error) {
	return exists(ctx, tx, `SELECT EXISTS (SELECT 1 FROM line_stops WHERE line_id=? AND valid_from<=? AND (valid_until IS NULL OR valid_until>?) GROUP BY route_version HAVING COUNT(*)>=2)`, line, date, date)
}
func (s *Store) AdminRoute(ctx context.Context, line string, now time.Time) (RouteDetails, error) {
	// A consistent read transaction covers eligibility and version list.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return RouteDetails{}, err
	}
	defer tx.Rollback()
	if err = requireExists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM lines WHERE id=?)", line); err != nil {
		return RouteDetails{}, err
	}
	first, err := lineEligible(ctx, tx, line, serviceDate(now))
	if err != nil {
		return RouteDetails{}, err
	}
	entries, err := queryList(ctx, tx, `SELECT id,route_version,valid_from,valid_until,sequence_order,stop_id,minutes_from_previous,distance_km
		FROM line_stops WHERE line_id=? ORDER BY valid_from DESC,route_version,sequence_order`,
		func(r *sql.Rows) (RouteEntry, error) {
			var e RouteEntry
			err := r.Scan(&e.ID, &e.Version, &e.ValidFrom, &e.ValidUntil, &e.Sequence, &e.StopID, &e.Minutes, &e.Distance)
			return e, err
		}, line)
	return RouteDetails{FirstEligible: first, Entries: entries}, err
}
func (s *Store) SaveRoute(ctx context.Context, line string, input RouteInput, now time.Time) (RouteDetails, error) {
	if !validDate(input.ValidFrom) || len(input.Stops) < 2 || len(input.Stops) > 100 {
		return RouteDetails{}, invalidNetwork("provide a service date and 2–100 ordered stops")
	}
	for i, stop := range input.Stops {
		if stop.StopID == "" || (i == 0 && stop.Minutes != 0) || (i > 0 && stop.Minutes <= 0) || stop.Minutes > 1440 ||
			(stop.Distance != nil && (*stop.Distance < 0 || math.IsNaN(*stop.Distance) || math.IsInf(*stop.Distance, 0))) {
			return RouteDetails{}, invalidNetwork("invalid route occurrence or minutes")
		}
	}
	err := s.networkWrite(ctx, now, func(tx *sql.Tx) error {
		if err := requireExists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM lines WHERE id=?)", line); err != nil {
			return err
		}
		first, err := lineEligible(ctx, tx, line, serviceDate(now))
		if err != nil {
			return err
		}
		if input.ValidFrom < first {
			return conflictNetwork("first eligible date is " + first)
		}
		for _, stop := range input.Stops {
			ok, err := exists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM stops WHERE id=? AND is_active=1)", stop.StopID)
			if err != nil {
				return err
			}
			if !ok {
				return invalidNetwork("choose active stops")
			}
		}
		// FR4/MI-07: superseded versions are retained, with empty intervals if not yet effective.
		if _, err = tx.ExecContext(ctx, `UPDATE line_stops SET valid_until=MAX(valid_from,?)
			WHERE line_id=? AND (valid_until IS NULL OR valid_until>?)`, input.ValidFrom, line, input.ValidFrom); err != nil {
			return err
		}
		version := uuid.NewString()
		for i, stop := range input.Stops {
			if _, err = tx.ExecContext(ctx, `INSERT INTO line_stops(id,line_id,stop_id,sequence_order,distance_km,route_version,valid_from,minutes_from_previous)
				VALUES(?,?,?,?,?,?,?,?)`, uuid.NewString(), line, stop.StopID, i+1, stop.Distance, version, input.ValidFrom, stop.Minutes); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return RouteDetails{}, err
	}
	return s.AdminRoute(ctx, line, now)
}

type ScheduleInput struct {
	LineID        string `json:"line_id"`
	DayTypeID     string `json:"day_type_id"`
	DepartureTime string `json:"departure_time"`
	Direction     string `json:"direction"`
	MaxCapacity   int    `json:"max_capacity"`
	ValidFrom     string `json:"valid_from,omitempty"`
	IsActive      bool   `json:"is_active"`
}
type ScheduleVersion struct {
	ID string `json:"id"`
	ScheduleInput
	ValidUntil *string `json:"valid_until"`
}
type AdminSchedule struct {
	ID string `json:"id"`
	ScheduleInput
	FirstEligible string            `json:"first_eligible_date"`
	Versions      []ScheduleVersion `json:"versions"`
}

func (s *Store) AdminSchedules(ctx context.Context, line string, now time.Time) ([]AdminSchedule, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	schedules, err := queryList(ctx, tx, `SELECT t.id,t.line_id,t.day_type_id,t.departure_time,t.direction,t.max_capacity,t.is_active,
		COALESCE((SELECT MAX(date) FROM trip_instances WHERE trip_template_id=t.id),'')
		FROM trip_templates t WHERE (?='' OR t.line_id=?) ORDER BY t.line_id,t.departure_time,t.id`,
		func(r *sql.Rows) (AdminSchedule, error) {
			var s AdminSchedule
			var last string
			err := r.Scan(&s.ID, &s.LineID, &s.DayTypeID, &s.DepartureTime, &s.Direction, &s.MaxCapacity, &s.IsActive, &last)
			s.FirstEligible = serviceDate(now)
			if last >= s.FirstEligible {
				s.FirstEligible = nextDate(last)
			}
			return s, err
		}, line, line)
	if err != nil {
		return nil, err
	}
	versions, err := queryList(ctx, tx, `SELECT v.trip_template_id,v.id,v.line_id,v.day_type_id,v.departure_time,v.direction,v.max_capacity,v.valid_from,v.valid_until
		FROM trip_template_versions v JOIN trip_templates t ON t.id=v.trip_template_id WHERE (?='' OR t.line_id=?) ORDER BY v.valid_from DESC,v.id`,
		func(r *sql.Rows) (struct {
			parent  string
			version ScheduleVersion
		}, error) {
			var v struct {
				parent  string
				version ScheduleVersion
			}
			e := &v.version
			err := r.Scan(&v.parent, &e.ID, &e.LineID, &e.DayTypeID, &e.DepartureTime, &e.Direction, &e.MaxCapacity, &e.ValidFrom, &e.ValidUntil)
			e.IsActive = e.ValidUntil == nil
			return v, err
		}, line, line)
	if err != nil {
		return nil, err
	}
	byParent := make(map[string][]ScheduleVersion)
	for _, v := range versions {
		byParent[v.parent] = append(byParent[v.parent], v.version)
	}
	for i := range schedules {
		schedules[i].Versions = byParent[schedules[i].ID]
		for _, version := range schedules[i].Versions {
			if version.ValidUntil == nil {
				schedules[i].ValidFrom = version.ValidFrom
				break
			}
		}
		if schedules[i].Versions == nil {
			schedules[i].Versions = []ScheduleVersion{}
		}
	}
	return schedules, nil
}
func (s *Store) SaveSchedule(ctx context.Context, id string, input ScheduleInput, now time.Time) (AdminSchedule, error) {
	creating := id == ""
	if len(input.DepartureTime) == 5 {
		input.DepartureTime += ":00"
	}
	clock, err := time.Parse("15:04:05", input.DepartureTime)
	if err != nil || clock.Format("15:04:05") != input.DepartureTime || !validDate(input.ValidFrom) || input.MaxCapacity <= 0 ||
		(input.Direction != "OUTBOUND" && input.Direction != "INBOUND") {
		return AdminSchedule{}, invalidNetwork("provide a valid departure, direction, capacity and effective date")
	}
	if creating {
		id = uuid.NewString()
	}
	err = s.networkWrite(ctx, now, func(tx *sql.Tx) error {
		if err := requireExists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM lines WHERE id=?)", input.LineID); err != nil {
			return err
		}
		if err := requireExists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM day_types WHERE id=?)", input.DayTypeID); err != nil {
			return err
		}
		first := serviceDate(now)
		if !creating {
			if err := requireExists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM trip_templates WHERE id=?)", id); err != nil {
				return err
			}
			var err error
			first, err = eligibleDate(ctx, tx, first, "SELECT MAX(date) FROM trip_instances WHERE trip_template_id=?", id)
			if err != nil {
				return err
			}
		}
		if input.ValidFrom < first {
			return conflictNetwork("first eligible date is " + first)
		}
		if input.IsActive {
			ok, err := routeAvailable(ctx, tx, input.LineID, input.ValidFrom)
			if err != nil {
				return err
			}
			if !ok {
				return conflictNetwork("line has no route on the effective date")
			}
			ok, err = exists(ctx, tx, `SELECT EXISTS(SELECT 1 FROM trip_template_versions WHERE trip_template_id<>? AND line_id=? AND day_type_id=?
				AND departure_time=? AND direction=? AND (valid_until IS NULL OR (valid_until>valid_from AND valid_until>?)))`, id, input.LineID, input.DayTypeID, input.DepartureTime, input.Direction, input.ValidFrom)
			if err != nil {
				return err
			}
			if ok {
				return conflictNetwork("another departure overlaps this slot")
			}
		}
		if creating {
			_, err := tx.ExecContext(ctx, `INSERT INTO trip_templates (id,line_id,day_type_id,departure_time,direction,max_capacity,is_active) VALUES(?,?,?,?,?,?,?)`,
				id, input.LineID, input.DayTypeID, input.DepartureTime, input.Direction, input.MaxCapacity, input.IsActive)
			if err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `UPDATE trip_templates SET line_id=?,day_type_id=?,departure_time=?,direction=?,max_capacity=?,is_active=? WHERE id=?`, input.LineID, input.DayTypeID, input.DepartureTime, input.Direction, input.MaxCapacity, input.IsActive, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE trip_template_versions SET valid_until=MAX(valid_from,?) WHERE trip_template_id=? AND (valid_until IS NULL OR valid_until>?)`, input.ValidFrom, id, input.ValidFrom); err != nil {
				return err
			}
		}
		if input.IsActive {
			_, err := tx.ExecContext(ctx, `INSERT INTO trip_template_versions(id,trip_template_id,line_id,day_type_id,departure_time,direction,max_capacity,valid_from)
				VALUES(?,?,?,?,?,?,?,?)`, uuid.NewString(), id, input.LineID, input.DayTypeID, input.DepartureTime, input.Direction, input.MaxCapacity, input.ValidFrom)
			return err
		}
		return nil
	})
	if err != nil {
		return AdminSchedule{}, err
	}
	schedules, err := s.AdminSchedules(ctx, input.LineID, now)
	if err != nil {
		return AdminSchedule{}, err
	}
	for _, schedule := range schedules {
		if schedule.ID == id {
			return schedule, nil
		}
	}
	return AdminSchedule{}, ErrNotFound
}

type DayType struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Description string `json:"description"`
}
type ExceptionInput struct {
	Date      string `json:"date"`
	DayTypeID string `json:"day_type_id"`
	Reason    string `json:"reason"`
	IsActive  bool   `json:"is_active"`
}
type CalendarException struct {
	ID string `json:"id"`
	ExceptionInput
}
type CalendarDetails struct {
	DayTypes          []DayType           `json:"day_types"`
	Exceptions        []CalendarException `json:"exceptions"`
	MaterializedDates []string            `json:"materialized_dates"`
	FirstEligible     string              `json:"first_eligible_date"`
}

func (s *Store) AdminCalendar(ctx context.Context, now time.Time) (CalendarDetails, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CalendarDetails{}, err
	}
	defer tx.Rollback()
	days, err := queryList(ctx, tx, "SELECT id,code,description FROM day_types ORDER BY code", func(r *sql.Rows) (DayType, error) {
		var d DayType
		err := r.Scan(&d.ID, &d.Code, &d.Description)
		return d, err
	})
	if err != nil {
		return CalendarDetails{}, err
	}
	exceptions, err := queryList(ctx, tx, "SELECT id,date,day_type_id,reason,is_active FROM day_type_exceptions ORDER BY date", func(r *sql.Rows) (CalendarException, error) {
		var e CalendarException
		err := r.Scan(&e.ID, &e.Date, &e.DayTypeID, &e.Reason, &e.IsActive)
		return e, err
	})
	if err != nil {
		return CalendarDetails{}, err
	}
	dates, err := queryList(ctx, tx, "SELECT DISTINCT date FROM trip_instances ORDER BY date", func(r *sql.Rows) (string, error) { var date string; err := r.Scan(&date); return date, err })
	if err != nil {
		return CalendarDetails{}, err
	}
	first := serviceDate(now)
	for _, date := range dates {
		if date == first {
			first = nextDate(first)
		}
	}
	return CalendarDetails{DayTypes: days, Exceptions: exceptions, MaterializedDates: dates, FirstEligible: first}, nil
}
func (s *Store) SaveException(ctx context.Context, id string, input ExceptionInput, now time.Time) (CalendarException, error) {
	creating := id == ""
	input.Reason = strings.TrimSpace(input.Reason)
	if !validDate(input.Date) || input.Date < serviceDate(now) || input.Reason == "" {
		return CalendarException{}, invalidNetwork("provide a future service date and reason")
	}
	if creating {
		id = uuid.NewString()
	}
	err := s.networkWrite(ctx, now, func(tx *sql.Tx) error {
		if err := requireExists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM day_types WHERE id=?)", input.DayTypeID); err != nil {
			return err
		}
		published, err := exists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM trip_instances WHERE date=?)", input.Date)
		if err != nil {
			return err
		}
		if published {
			return conflictNetwork("date has published trips")
		}
		if creating {
			duplicate, err := exists(ctx, tx, "SELECT EXISTS(SELECT 1 FROM day_type_exceptions WHERE date=?)", input.Date)
			if err != nil {
				return err
			}
			if duplicate {
				return conflictNetwork("an exception exists for this date")
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO day_type_exceptions(id,date,day_type_id,reason,is_active) VALUES(?,?,?,?,?)", id, input.Date, input.DayTypeID, input.Reason, input.IsActive)
			return err
		}
		var date string
		if err := tx.QueryRowContext(ctx, "SELECT date FROM day_type_exceptions WHERE id=?", id).Scan(&date); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if input.Date != date {
			return invalidNetwork("exception date is immutable")
		}
		_, err = tx.ExecContext(ctx, "UPDATE day_type_exceptions SET day_type_id=?,reason=?,is_active=? WHERE id=?", input.DayTypeID, input.Reason, input.IsActive, id)
		return err
	})
	return CalendarException{ID: id, ExceptionInput: input}, err
}
