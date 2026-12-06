package domain

import "fmt"

// Delivery channels (MI-06).
const (
	ChannelInApp = "IN_APP"
	ChannelEmail = "EMAIL"
)

// Disruption types, as in disruptions.type and the event payloads (contracts/events).
const (
	DisruptionDelay        = "DELAY"
	DisruptionCancellation = "CANCELLATION"
	DisruptionDiversion    = "DIVERSION"
)

// Preferences says which disruption types a passenger wants to hear about, and how (FR19).
type Preferences struct {
	NotifyDelays        bool
	NotifyCancellations bool
	NotifyDiversions    bool
	Channel             string
	// IsDefault is true when the passenger never saved preferences.
	IsDefault bool
}

// DefaultPreferences applies to a passenger who never saved any: everything on, in-app
// (the example row of Dados_Seed table 16; spec 012, decision 7).
func DefaultPreferences() Preferences {
	return Preferences{NotifyDelays: true, NotifyCancellations: true, NotifyDiversions: true, Channel: ChannelInApp, IsDefault: true}
}

// Validate checks the channel.
func (p Preferences) Validate() error {
	if p.Channel != ChannelInApp && p.Channel != ChannelEmail {
		return fmt.Errorf("%w: channel must be IN_APP or EMAIL", ErrInvalid)
	}
	return nil
}

// Wants reports whether the passenger wants a notification about a disruption of the given type
// (DELAY, CANCELLATION or DIVERSION). Used by the matching in #28 so preferences are respected.
// An unknown type is not wanted.
func (p Preferences) Wants(disruptionType string) bool {
	switch disruptionType {
	case DisruptionDelay:
		return p.NotifyDelays
	case DisruptionCancellation:
		return p.NotifyCancellations
	case DisruptionDiversion:
		return p.NotifyDiversions
	}
	return false
}
