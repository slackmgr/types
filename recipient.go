package types

import (
	"context"
	"errors"
	"strings"
)

// RecipientResolver resolves the [Alert.RecipientKey] of an alert to a single Slack user. The REST API posts the
// alert as a direct message to that user. Which user a key means, and who may send to whom, is entirely up to the
// resolver.
//
// A resolver must return the same recipient for the same alert for as long as its issue is open. Issues are tied to
// the direct message they were created in: if the answer changes, later alerts create a new issue in the new
// recipient's direct message, and the old issue is left behind. For targets that rotate, such as on-call schedules,
// route to a shared channel instead.
//
// ResolveRecipient returns:
//   - a [Recipient], if the key resolves to a user
//   - nil and no error, if the key resolves to no one. The API then routes by [Alert.RouteKey], if set, and rejects
//     the alert otherwise (HTTP 400)
//   - an error wrapping [ErrForbidden], if the principal may not send to the recipient (HTTP 403)
//   - any other error, if the lookup failed (HTTP 500, so that the client retries)
//
// The principal is nil when the request is not authenticated, and for alerts that do not come from an HTTP request
// (e.g. from the raw alert queue). The alert must not be modified. ResolveRecipient is called once per alert, with
// a timeout, so it should cache its own lookups. It is called concurrently and must be safe for concurrent use.
type RecipientResolver interface {
	ResolveRecipient(ctx context.Context, alert *Alert, principal *Principal) (*Recipient, error)
}

// RecipientResolverFunc is a function that implements [RecipientResolver].
type RecipientResolverFunc func(ctx context.Context, alert *Alert, principal *Principal) (*Recipient, error)

// ResolveRecipient calls f(ctx, alert, principal).
func (f RecipientResolverFunc) ResolveRecipient(ctx context.Context, alert *Alert, principal *Principal) (*Recipient, error) {
	return f(ctx, alert, principal)
}

// Recipient is a Slack user returned by a [RecipientResolver]. Exactly one of UserID and Email must be set
// (see [Recipient.Validate]).
type Recipient struct {
	// UserID is the Slack user ID, e.g. "U0123456789".
	UserID string `json:"userId,omitempty"`

	// Email is the email address of the Slack user. The REST API looks up the user with users.lookupByEmail.
	Email string `json:"email,omitempty"`
}

// Validate returns an error if not exactly one of UserID and Email is set (ignoring surrounding whitespace).
func (r *Recipient) Validate() error {
	if r == nil {
		return errors.New("recipient is nil")
	}

	userID, email := strings.TrimSpace(r.UserID), strings.TrimSpace(r.Email)

	switch {
	case userID == "" && email == "":
		return errors.New("recipient has neither user ID nor email")
	case userID != "" && email != "":
		return errors.New("recipient has both user ID and email")
	default:
		return nil
	}
}
