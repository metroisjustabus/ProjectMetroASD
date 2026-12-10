package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"
)

// Stops and line sequences are copied from docs/seed/01-rede-paragens-linhas.md.
//
//go:embed seed_stops.csv
var stopSeed string

const (
	weekday       = "WEEKDAY"
	saturday      = "SATURDAY"
	sundayHoliday = "SUNDAY_HOLIDAY"
	serviceZone   = "Europe/Lisbon"
	dateLayout    = "2006-01-02"
)

type seedLine struct {
	code, name, color string
	active            bool
}

var seedLines = []seedLine{
	{"L1", "Linha Azul", "#1F5FAD", true},
	{"L2", "Linha Vermelha", "#D7262E", true},
	{"L3", "Linha Verde", "#6BB33F", true},
	{"L4", "Linha do Hospital", "#8C8C8C", false},
}

var seedDayTypes = []struct{ code, description string }{
	{weekday, "Segunda a sexta"},
	{saturday, "Sábado"},
	{sundayHoliday, "Domingo e feriado"},
}

var seedExceptions = []struct{ date, reason string }{
	{"2026-12-01", "Restauração da Independência"},
	{"2026-12-08", "Imaculada Conceição"},
	{"2026-12-25", "Natal"},
	{"2027-01-01", "Ano Novo"},
}

type departureRule struct {
	line, dayType, first, last string
	interval                   time.Duration
}

// Schedule rules and capacity from docs/seed/02-horarios-calendario.md.
var departureRules = []departureRule{
	{"L1", weekday, "06:30", "22:30", 30 * time.Minute},
	{"L1", saturday, "07:00", "22:00", time.Hour},
	{"L1", sundayHoliday, "08:00", "21:00", time.Hour},
	{"L2", weekday, "07:00", "21:00", 30 * time.Minute},
	{"L2", saturday, "08:00", "20:00", time.Hour},
	{"L2", sundayHoliday, "08:00", "20:00", time.Hour},
	{"L3", weekday, "07:00", "20:45", 15 * time.Minute},
	{"L3", saturday, "08:00", "20:00", 30 * time.Minute},
	{"L3", sundayHoliday, "09:00", "20:00", 30 * time.Minute},
}

func seedID(parts ...string) string {
	name := "metroisjustabus/core/" + strings.Join(parts, "/")
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(name)).String()
}

// SeedNetwork inserts the catalog and the service window D-1 through D+7 (AM-01, AM-02).
// Conflict targets preserve the current IDs and any operational state on existing rows.
func (s *Store) SeedNetwork(ctx context.Context, now time.Time) error {
	location, err := time.LoadLocation(serviceZone)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := seedNetworkRows(ctx, tx); err != nil {
		return fmt.Errorf("seed network: %w", err)
	}
	if err := seedCalendar(ctx, tx); err != nil {
		return fmt.Errorf("seed calendar: %w", err)
	}
	if err := seedTripInstances(ctx, tx, now.In(location)); err != nil {
		return fmt.Errorf("seed trip instances: %w", err)
	}
	return tx.Commit()
}

func seedNetworkRows(ctx context.Context, tx *sql.Tx) error {
	for _, line := range seedLines {
		_, err := tx.ExecContext(ctx, `INSERT INTO lines (id, code, name, color, is_active)
			VALUES (?, ?, ?, ?, ?) ON CONFLICT (code) DO NOTHING`,
			seedID("line", line.code), line.code, line.name, line.color, line.active)
		if err != nil {
			return err
		}
	}

	// FR2/MI-07: once a route exists, never regenerate it from seed.
	initialRoute := make(map[string]bool)
	for _, line := range seedLines {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM line_stops ls JOIN lines l ON l.id=ls.line_id WHERE l.code=?)", line.code).Scan(&exists); err != nil {
			return err
		}
		initialRoute[line.code] = !exists
	}
	reader := csv.NewReader(strings.NewReader(stopSeed))
	reader.FieldsPerRecord = 3 + len(seedLines)
	if _, err := reader.Read(); err != nil {
		return fmt.Errorf("read stop seed header: %w", err)
	}
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}
	for _, record := range records {
		code, name, zone := record[0], record[1], record[2]
		_, err := tx.ExecContext(ctx, `INSERT INTO stops (id, code, name, zone)
			VALUES (?, ?, ?, ?) ON CONFLICT (code) DO NOTHING`, seedID("stop", code), code, name, zone)
		if err != nil {
			return err
		}
		for index, rawSequence := range record[3:] {
			if rawSequence == "" {
				continue
			}
			sequence, err := strconv.Atoi(rawSequence)
			if err != nil {
				return fmt.Errorf("invalid sequence for stop %s: %w", code, err)
			}
			line := seedLines[index].code
			if !initialRoute[line] {
				continue
			}
			minutes := segmentMinutes(code)
			if sequence == 1 {
				minutes = 0
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO line_stops (id,line_id,stop_id,sequence_order,route_version,valid_from,minutes_from_previous)
				VALUES (?,(SELECT id FROM lines WHERE code=?),(SELECT id FROM stops WHERE code=?),?,(SELECT id FROM lines WHERE code=?),'0001-01-01',?)
				ON CONFLICT(id) DO NOTHING`, seedID("line-stop", line, code), line, code, sequence, line, minutes)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func seedCalendar(ctx context.Context, tx *sql.Tx) error {
	for _, day := range seedDayTypes {
		_, err := tx.ExecContext(ctx, `INSERT INTO day_types (id, code, description)
			VALUES (?, ?, ?) ON CONFLICT (code) DO NOTHING`, seedID("day-type", day.code), day.code, day.description)
		if err != nil {
			return err
		}
	}
	for _, exception := range seedExceptions {
		_, err := tx.ExecContext(ctx, `INSERT INTO day_type_exceptions (id, date, day_type_id, reason)
			VALUES (?, ?, (SELECT id FROM day_types WHERE code = ?), ?)
			ON CONFLICT (date) DO NOTHING`, seedID("day-exception", exception.date), exception.date, sundayHoliday, exception.reason)
		if err != nil {
			return err
		}
	}
	for _, rule := range departureRules {
		if err := seedTemplates(ctx, tx, rule); err != nil {
			return err
		}
	}
	return nil
}

func seedTemplates(ctx context.Context, tx *sql.Tx, rule departureRule) error {
	first, err := time.Parse("15:04", rule.first)
	if err != nil {
		return err
	}
	last, err := time.Parse("15:04", rule.last)
	if err != nil {
		return err
	}
	for departure := first; !departure.After(last); departure = departure.Add(rule.interval) {
		clock := departure.Format("15:04:05")
		for _, direction := range []string{"OUTBOUND", "INBOUND"} {
			result, err := tx.ExecContext(ctx, `INSERT INTO trip_templates
				(id, line_id, day_type_id, departure_time, direction, max_capacity)
				SELECT ?, l.id, d.id, ?, ?, 80 FROM lines l, day_types d
				WHERE l.code=? AND d.code=? AND NOT EXISTS (
					SELECT 1 FROM trip_template_versions v
					WHERE v.line_id=l.id AND v.day_type_id=d.id AND v.departure_time=? AND v.direction=?
					AND (v.valid_until IS NULL OR v.valid_until>v.valid_from))
				ON CONFLICT (id) DO NOTHING`,
				seedID("template", rule.line, rule.dayType, clock, direction), clock, direction, rule.line, rule.dayType, clock, direction)
			if err != nil {
				return err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if n == 1 {
				_, err = tx.ExecContext(ctx, `INSERT INTO trip_template_versions
					SELECT id,id,line_id,day_type_id,departure_time,direction,max_capacity,'0001-01-01',NULL FROM trip_templates WHERE id=?`, seedID("template", rule.line, rule.dayType, clock, direction))
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type templateDay struct{ id, version string }

func serviceDate(now time.Time) string {
	location, _ := time.LoadLocation(serviceZone)
	return now.In(location).Format(dateLayout)
}

func seedTripInstances(ctx context.Context, tx *sql.Tx, today time.Time) error {
	for offset := -1; offset <= 7; offset++ {
		day := today.AddDate(0, 0, offset)
		date := day.Format(dateLayout)
		var dayType string
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE((
			SELECT d.code FROM day_type_exceptions e JOIN day_types d ON d.id=e.day_type_id
			WHERE e.date=? AND e.is_active=1),?)`, date, defaultDayType(day)).Scan(&dayType); err != nil {
			return err
		}
		templates, err := queryList(ctx, tx, `SELECT v.trip_template_id,v.id
			FROM trip_template_versions v JOIN day_types d ON d.id=v.day_type_id
			JOIN lines l ON l.id=v.line_id
			WHERE l.is_active=1 AND d.code=? AND v.valid_from<=? AND (v.valid_until IS NULL OR v.valid_until>?)
			AND EXISTS (SELECT 1 FROM line_stops ls WHERE ls.line_id=v.line_id AND ls.valid_from<=? AND (ls.valid_until IS NULL OR ls.valid_until>?))`,
			func(row *sql.Rows) (templateDay, error) {
				var t templateDay
				err := row.Scan(&t.id, &t.version)
				return t, err
			}, dayType, date, date, date, date)
		if err != nil {
			return err
		}
		for _, t := range templates {
			if _, err := tx.ExecContext(ctx, `INSERT INTO trip_instances(id,trip_template_id,date,trip_template_version_id)
				VALUES(?,?,?,?) ON CONFLICT(trip_template_id,date) DO NOTHING`, seedID("trip", t.id, date), t.id, date, t.version); err != nil {
				return err
			}
		}
	}
	return nil
}

// FR4: generate the dated timetable atomically, never amend published instances.
func (s *Store) RefreshServiceWindow(ctx context.Context, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := materialize(ctx, tx, now); err != nil {
		return err
	}
	return tx.Commit()
}
func materialize(ctx context.Context, tx *sql.Tx, now time.Time) error {
	loc, err := time.LoadLocation(serviceZone)
	if err != nil {
		return err
	}
	if err := seedTripInstances(ctx, tx, now.In(loc)); err != nil {
		return err
	}
	return seedStopSchedulesTx(ctx, tx, loc)
}

func defaultDayType(day time.Time) string {
	switch day.Weekday() {
	case time.Saturday:
		return saturday
	case time.Sunday:
		return sundayHoliday
	default:
		return weekday
	}
}
