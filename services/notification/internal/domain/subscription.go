package domain

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// ErrInvalid marks input that breaks a rule; the API answers 400 (SUB-05).
var ErrInvalid = errors.New("invalid input")

// Target types a passenger can follow (FR18, AM-13).
const (
	TargetLine         = "LINE"
	TargetStop         = "STOP"
	TargetTripTemplate = "TRIP_TEMPLATE"
	TargetTripInstance = "TRIP_INSTANCE"
)

// Subscription is one thing a passenger follows. UserID is never sent to clients.
type Subscription struct {
	ID         string
	UserID     string
	TargetType string
	TargetID   string
	CreatedAt  string // UTC ISO-8601
}

// NormalizeTarget checks a target and returns it in canonical form (lower-case UUID), so the same
// target is always stored the same way and the "one active subscription" rule cannot be bypassed
// by changing letter case. The id is only checked to be a UUID; Core is not asked whether it
// exists (spec 012, decision 2).
func NormalizeTarget(targetType, targetID string) (string, string, error) {
	switch targetType {
	case TargetLine, TargetStop, TargetTripTemplate, TargetTripInstance:
	default:
		return "", "", fmt.Errorf("%w: target_type must be one of LINE, STOP, TRIP_TEMPLATE, TRIP_INSTANCE", ErrInvalid)
	}
	id, err := NormalizeUUID(targetID)
	if err != nil {
		return "", "", fmt.Errorf("%w: target_id must be a UUID", ErrInvalid)
	}
	return targetType, id, nil
}

// NormalizeUUID accepts only the 36-character form (8-4-4-4-12) and returns it in lower case.
func NormalizeUUID(s string) (string, error) {
	if len(s) != 36 {
		return "", ErrInvalid
	}
	if _, err := uuid.Parse(s); err != nil {
		return "", ErrInvalid
	}
	return strings.ToLower(s), nil
}
