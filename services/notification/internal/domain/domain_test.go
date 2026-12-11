package domain

import (
	"errors"
	"testing"
)

const lineID = "3c4d5e6f-7a8b-4c9d-8e1f-2a3b4c5d6e7f"

// SUB-03, SUB-05, AM-13: the four target types are accepted; ids are normalised to lower case.
func TestNormalizeTarget(t *testing.T) {
	for _, tt := range []string{TargetLine, TargetStop, TargetTripTemplate, TargetTripInstance} {
		gotType, gotID, err := NormalizeTarget(tt, "3C4D5E6F-7A8B-4C9D-8E1F-2A3B4C5D6E7F")
		if err != nil || gotType != tt || gotID != lineID {
			t.Errorf("NormalizeTarget(%s) = %q, %q, %v", tt, gotType, gotID, err)
		}
	}
	bad := map[string][2]string{
		"unknown type":     {"BUS", lineID},
		"lower-case type":  {"line", lineID},
		"empty type":       {"", lineID},
		"empty id":         {TargetLine, ""},
		"not a uuid":       {TargetLine, "L1"},
		"uuid with braces": {TargetLine, "{" + lineID + "}"},
		"urn form":         {TargetLine, "urn:uuid:" + lineID},
	}
	for name, in := range bad {
		if _, _, err := NormalizeTarget(in[0], in[1]); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: expected ErrInvalid, got %v", name, err)
		}
	}
}

// SUB-04, FR19: the defaults are all on, in-app; Wants follows each flag.
func TestPreferences(t *testing.T) {
	d := DefaultPreferences()
	if !d.IsDefault || d.Channel != ChannelInApp || !d.Wants(DisruptionDelay) || !d.Wants(DisruptionCancellation) || !d.Wants(DisruptionDiversion) {
		t.Errorf("unexpected defaults %+v", d)
	}
	p := Preferences{NotifyDelays: true, NotifyCancellations: false, NotifyDiversions: true, Channel: ChannelEmail}
	if !p.Wants(DisruptionDelay) || p.Wants(DisruptionCancellation) || !p.Wants(DisruptionDiversion) || p.Wants("RESOLVED") {
		t.Errorf("Wants does not follow the flags: %+v", p)
	}
	if err := p.Validate(); err != nil {
		t.Errorf("EMAIL should be valid: %v", err)
	}
	if err := (Preferences{Channel: "SMS"}).Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("SMS should be invalid, got %v", err)
	}
}
