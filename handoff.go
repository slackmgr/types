package types

import (
	"fmt"
	"strings"
)

// MaxHandoffButtonTextLength is the maximum length of [Handoff.ButtonText].
const MaxHandoffButtonTextLength = MaxWebhookButtonTextLength

// Handoff configures the handoff of issues in direct messages. An alert routed to a single Slack user by
// [Alert.RecipientKey], that also has an [Alert.RouteKey], gets a button that lets the recipient hand the issue off
// to the channel that the route key and alert type map to. The handoff moves the issue to that channel, and cannot be
// undone: the issue cannot be moved back to the direct message, or on to another channel.
//
// Handoff is optional. If nil, the handoff is enabled with the button text from the manager settings.
type Handoff struct {
	// ButtonText is the label of the handoff button in Slack, e.g. "Escalate to platform team".
	// If empty, the button text from the manager settings is used.
	// Maximum length: MaxHandoffButtonTextLength characters.
	ButtonText string `json:"buttonText,omitzero"`

	// Disabled, when true, disables the handoff: the issue gets no handoff button.
	// Defaults to false.
	Disabled bool `json:"disabled,omitzero"`
}

// IsDisabled returns true if the handoff is disabled. It returns false on a nil receiver, since the handoff is
// enabled by default.
func (h *Handoff) IsDisabled() bool {
	return h != nil && h.Disabled
}

// clean trims whitespace. It is a no-op on a nil receiver.
func (h *Handoff) clean() {
	if h == nil {
		return
	}

	h.ButtonText = strings.TrimSpace(h.ButtonText)
}

// validate validates the handoff settings. It is a no-op on a nil receiver.
func (h *Handoff) validate() error {
	if h == nil {
		return nil
	}

	if len(h.ButtonText) > MaxHandoffButtonTextLength {
		return fmt.Errorf("handoff.buttonText is too long, expected length <=%d", MaxHandoffButtonTextLength)
	}

	return nil
}
