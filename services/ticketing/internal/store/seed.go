package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
)

func intp(v int) *int { return &v }

func strp(v string) *string { return &v }

// seedNamespace makes seed ids stable across runs and machines (UUID v5 of the code).
var seedNamespace = uuid.MustParse("6f1c2a4e-3b7d-4d61-9a0e-5c2b8f4e7a10")

// TicketTypeID is the stable id of a seeded ticket type code (T1..T4).
func TicketTypeID(code string) string {
	return uuid.NewSHA1(seedNamespace, []byte("ticket_type:"+code)).String()
}

// SeedTypes are T1-T4 from docs/seed/03-tarifario.md (FR10, AM-03).
var SeedTypes = []domain.TicketType{
	{Code: "T1", Name: "Bilhete Simples", PriceCents: 150, ValidityHours: 2, MaxJourneys: intp(1), Conditions: strp("1 viagem, 2 h após compra")},
	{Code: "T2", Name: "Pack 10 Viagens", PriceCents: 1000, ValidityHours: 720, MaxJourneys: intp(10), Conditions: strp("10 viagens, 30 dias após compra")},
	{Code: "T3", Name: "Passe Diário", PriceCents: 500, ValidityHours: 24, Conditions: strp("24 h após compra")},
	{Code: "T4", Name: "Passe Mensal", PriceCents: 3000, ValidityHours: 720, Conditions: strp("30 dias após compra")},
}

// SeedTicketTypes inserts T1-T4. Idempotent: existing codes are left untouched.
func (s *Store) SeedTicketTypes(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, tt := range SeedTypes {
		var restriction any
		if tt.LineRestrictionID != nil {
			restriction = *tt.LineRestrictionID
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO ticket_types
			(id, code, name, price_cents, validity_hours, max_journeys, line_restriction_id, conditions)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(code) DO NOTHING`,
			TicketTypeID(tt.Code), tt.Code, tt.Name, tt.PriceCents, tt.ValidityHours,
			nullableInt(tt.MaxJourneys), restriction, *tt.Conditions); err != nil {
			return err
		}
	}
	return tx.Commit()
}
