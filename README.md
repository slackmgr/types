# slackmgr/types

[![Go Reference](https://pkg.go.dev/badge/github.com/slackmgr/types.svg)](https://pkg.go.dev/github.com/slackmgr/types)
[![Go Report Card](https://goreportcard.com/badge/github.com/slackmgr/types)](https://goreportcard.com/report/github.com/slackmgr/types)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![CI](https://github.com/slackmgr/types/workflows/CI/badge.svg)](https://github.com/slackmgr/types/actions)

A Go shared library package providing common interfaces and data structures for the Slack Manager system. This package defines contracts for logging, metrics and authentication, and core domain types like alerts and webhooks.

## Important: When to Use This Library

**Most users don't need to import this library directly.** When using the Slack Manager, this package is automatically pulled in as a dependency by other components in the ecosystem:

- [Slack Manager](https://github.com/slackmgr/core) (main application)
- [Go Client](https://github.com/slackmgr/go-client) (for sending alerts)
- [Infrastructure plugins](https://github.com/slackmgr/plugins)

**You only need to import this library directly if:**
- You're developing a **custom queue/messaging plugin**
- You're building custom tooling that needs access to the core types

The database interface, `Issue` and the insights types are in [core](https://github.com/slackmgr/core) (`manager.DB` and the `storage` package).

For sending alerts to Slack Manager, use the [Go Client](https://github.com/slackmgr/go-client) instead.

## Overview

The `types` package serves as the foundation for the Slack Manager ecosystem, providing:

- **Dependency Injection Interfaces**: Abstractions for logging, metrics and authentication that allow implementations to be plugged in
- **Core Domain Types**: Rich type definitions for alerts, webhooks, and escalations
- **Validation & Cleaning**: Built-in validation and normalization for all data structures
- **Type Safety**: Strongly-typed enums for severities, access levels, button styles, and display modes

This library is used by the main [Slack Manager](https://github.com/slackmgr/core) application, [infrastructure plugins](https://github.com/slackmgr/plugins), and the [Go client](https://github.com/slackmgr/go-client).

## Installation

```bash
go get github.com/slackmgr/types
```

## Core Interfaces

These interfaces define the contracts that implementations must satisfy. They enable dependency injection and allow the Slack Manager to work with different logging frameworks and metrics systems.

### Logger Interface

The `Logger` interface provides structured logging with field support and multiple log levels.

```go
type Logger interface {
    Debug(msg string)
    Debugf(format string, args ...any)
    Info(msg string)
    Infof(format string, args ...any)
    Error(msg string)
    Errorf(format string, args ...any)
    WithField(key string, value any) Logger
    WithFields(fields map[string]any) Logger
}
```

**Key Points:**
- Supports Debug, Info, and Error levels
- Allows chaining with `WithField` and `WithFields` for structured logging
- A no-op implementation (`NoopLogger`) is provided for testing

### Metrics Interface

The `Metrics` interface provides Prometheus-style metrics with support for counters, gauges, and histograms.

```go
type Metrics interface {
    RegisterCounter(name, help string, labels ...string)
    RegisterGauge(name, help string, labels ...string)
    RegisterHistogram(name, help string, buckets []float64, labels ...string)
    Add(name string, value float64, labelValues ...string)
    Inc(name string, labelValues ...string)
    Set(name string, value float64, labelValues ...string)
    Observe(name string, value float64, labelValues ...string)
}
```

**Key Points:**
- Supports standard Prometheus metric types
- Labels can be defined at registration and specified at observation time
- A no-op implementation (`NoopMetrics`) is provided for testing

## Core Domain Types

### Alert

The `Alert` struct is the central type representing an alert sent to the Slack Manager. It contains comprehensive information about the alert including severity, content, routing, escalations, and webhooks.

**Constructor Functions:**
```go
func NewPanicAlert() *Alert     // Severity: panic
func NewErrorAlert() *Alert     // Severity: error
func NewWarningAlert() *Alert   // Severity: warning
func NewResolvedAlert() *Alert  // Severity: resolved
func NewInfoAlert() *Alert      // Severity: info
```

**Key Fields:**

| Field | Type | Description |
|-------|------|-------------|
| `Timestamp` | `time.Time` | When the alert was created (auto-replaced if > 7 days old) |
| `CorrelationID` | `string` | Groups related alerts into issues (auto-generated if not set) |
| `Severity` | `AlertSeverity` | Alert severity: panic, error, warning, resolved, or info |
| `Header` | `string` | Alert title (max 130 chars, auto-truncated) |
| `Text` | `string` | Alert body (max 10,000 chars, auto-truncated) |
| `SlackChannelID` | `string` | Target Slack channel ID or name |
| `RecipientKey` | `string` | Routing to a single Slack user (direct message) via the configured `RecipientResolver` (max 1000 chars). Ignored when `SlackChannelID` is set; takes precedence over `RouteKey`, which is the fallback when the resolver finds no recipient |
| `RouteKey` | `string` | Alternative routing via configured routes |
| `Handoff` | `*Handoff` | Optional handoff settings for issues in direct messages (see [Handoff](#handoff)) |
| `IssueFollowUpEnabled` | `bool` | Whether to track this alert as an issue. If false (always for new info alerts), the alert is a fire-and-forget notification: a Slack post only, never counted as an issue |
| `AutoResolveSeconds` | `int` | Auto-resolve after N seconds (30 - 63,113,851) |
| `Webhooks` | `[]*Webhook` | Interactive buttons (max 5) |
| `Escalation` | `[]*Escalation` | Escalation points (max 3) |
| `Fields` | `[]*Field` | Additional key-value fields (max 20) |
| `Username` | `string` | Slack bot username the alert is posted as (max 100 chars, auto-truncated) |
| `Client` | `string` | Optional, free-form identifier of the client (monitoring tool or integration) that produced the alert (max 100 chars, auto-truncated). Used only for grouping, filtering and reporting (insights and dashboards), never for routing or Slack rendering |

**Methods:**
- `Clean()`: Normalizes and truncates all fields to valid values, and removes NUL characters
- `RemoveNULCharacters()`: Removes NUL characters (U+0000) from every string in the alert, including `Metadata` and webhook payloads. PostgreSQL cannot store them
- `Validate()`: Returns error if any field is invalid
- `UniqueID()`: Returns a deterministic, base64-encoded unique ID
- `EffectiveClient()`: Returns the client used for grouping and reporting: the trimmed `Client`, else the trimmed `Username`, else `UnknownClient` (`"unknown"`). Falling back to `Username` is permanent, supported behaviour, so setting `Client` is optional

**Validation:**
- The package defines extensive constants for maximum lengths (e.g., `MaxHeaderLength = 130`)
- All validation methods return descriptive errors
- Validation includes: channel IDs, URLs, emoji format, severity values, escalation timing

**Special Features:**
- **Status Emoji Replacement**: Use `:status:` in header or text, and it will be replaced with the appropriate emoji based on severity
- **Conditional Content**: `HeaderWhenResolved` and `TextWhenResolved` allow different content for resolved states
- **Auto-correlation**: If no `CorrelationID` is provided, one is generated by hashing key fields
- **Ignore Patterns**: `IgnoreIfTextContains` allows filtering out known noise

**Slack Mentions:**

Mentions notify only in `Text` and in escalation `SlackMentions` (see [Escalation](#escalation)). In all other fields (header, author, host, footer, fields, fallback text, `TextWhenResolved`) they are shown as text and notify no one.

Supported forms in `Text`:

| Form | Example | Notes |
|------|---------|-------|
| User | `<@U12345678>` | Optional label (`<@U12345678\|jane>`), shown when the mention is muted. Slack does not accept labels with spaces in user mentions |
| User group | `<!subteam^S12345678>` | |
| Channel | `<!here>`, `<!channel>` | |
| Email | `<@jane@example.com>` | Translated to a user mention by the API. Unknown addresses (or failed lookups) are posted as plain text: the label, or else the address. At most 10 distinct addresses per text |
| Handle | `@jane`, `@oncall`, `@here` | Slack resolves user handles; the API translates user group handles to user group mentions. Ignored in code blocks and inline code |

`@everyone` (in any form) never notifies. Each mention notifies at most once an hour per issue; when an alert updates the issue within that hour, the mention is muted (shown, but notifies no one). Slack only notifies when a post is created, not when it is updated.

Helpers build mentions: `UserMention(userID)`, `EmailMention(email)`, `UserGroupMention(groupID)`, `HandleMention(handle)`, and the constants `MentionHere` and `MentionChannel`.

### AlertSeverity

Alert severity levels with associated emojis in Slack:

```go
const (
    AlertPanic    AlertSeverity = "panic"    // Panic icon
    AlertError    AlertSeverity = "error"    // Red error icon
    AlertWarning  AlertSeverity = "warning"  // Yellow warning icon
    AlertResolved AlertSeverity = "resolved" // Green OK icon
    AlertInfo     AlertSeverity = "info"     // Blue info icon
)
```

**Helper Functions:**
- `SeverityIsValid(s AlertSeverity) bool`
- `SeverityPriority(s AlertSeverity) int` (3 = panic, 2 = error, 1 = warning, 0 = resolved/info)
- `ValidSeverities() []string`

### Escalation

Defines escalation points that trigger when an issue remains unresolved.

```go
type Escalation struct {
    Severity      AlertSeverity  // New severity when escalation triggers
    DelaySeconds  int            // Delay since issue creation (min 30s)
    SlackMentions []string       // Mentions to add (e.g., "<!here>", "<@U12345678>", "<@jane@example.com>", "@oncall")
    MoveToChannel string         // Move issue to different channel
}
```

**Key Points:**
- Escalations are sorted by `DelaySeconds` and triggered in order
- Minimum delay: 30 seconds, minimum diff between escalations: 30 seconds
- Severity can only be panic, error, or warning (not resolved or info)
- Maximum 3 escalation points per alert
- `SlackMentions` (max 10 per escalation) accepts `<!here>`, `<!channel>`, user mentions (`<@U12345678>`), user group mentions (`<!subteam^S12345678>`), email mentions (`<@jane@example.com>`) and handles (`@oncall`). Labels are not allowed. The API translates email mentions to user mentions (dropping unknown addresses) and user group handles to user group mentions; other handles are kept, and Slack resolves user handles

### Handoff

An alert routed to a single Slack user by `RecipientKey`, that also has a `RouteKey`, gets a button in the direct message that lets the recipient hand the issue off to the channel that the route key and alert type map to. The handoff moves the issue to that channel, and cannot be undone: the issue cannot be moved back to the direct message, or on to another channel.

```go
type Handoff struct {
    ButtonText string // Button label (max 25 chars); if empty, the manager settings default is used
    Disabled   bool   // If true, the issue gets no handoff button
}
```

`Handoff` is optional: if nil, the handoff is enabled with the default button text. `IsDisabled()` is nil-safe. Handoffs are recorded as `issue.moved` insights events with the reason `handoff`.

### Webhook

Interactive buttons that appear on Slack posts. When clicked, they trigger HTTP POST requests or custom handlers.

```go
type Webhook struct {
    ID                     string                    // Unique within alert
    URL                    string                    // HTTP URL or handler identifier
    ButtonText             string                    // Button label (max 25 chars)
    ButtonStyle            WebhookButtonStyle        // "primary" or "danger"
    AccessLevel            WebhookAccessLevel        // Who can click: global_admins, channel_admins, channel_members
    DisplayMode            WebhookDisplayMode        // When to show: always, open_issue, resolved_issue
    ConfirmationText       string                    // Optional confirmation dialog text
    SkipConfirmationDialog bool                      // If true, post the webhook without showing a confirmation dialog (must be false when ButtonStyle is "danger" or when PlainTextInput/CheckboxInput is non-empty)
    Payload                map[string]any            // Data sent in POST body
    PlainTextInput         []*WebhookPlainTextInput  // Text input fields
    CheckboxInput          []*WebhookCheckboxInput   // Checkbox groups
    AfterClick             *WebhookAfterClick        // Optional post-click state, see below
}
```

**Related Types:**
- `WebhookPlainTextInput`: Text input with min/max length, multiline support, initial value
- `WebhookCheckboxInput`: Checkbox group with label and multiple options
- `WebhookCheckboxOption`: Individual checkbox with value, text, and selected state
- `WebhookAfterClick`: Post-click state (see below)

**Enums:**
- `WebhookButtonStyle`: `primary`, `danger`
- `WebhookAccessLevel`: `global_admins`, `channel_admins`, `channel_members`
- `WebhookDisplayMode`: `always`, `open_issue`, `resolved_issue`
- `WebhookHideButtons`: `none`, `clicked`, `all`

**Post-click state (`AfterClick`):**

Webhook receivers often take a while before they update the alert. `AfterClick` changes the Slack post as soon as
the webhook is delivered, so everyone in the channel sees that the action is in progress, and duplicate clicks are
avoided:

```go
type WebhookAfterClick struct {
    HideButtons       WebhookHideButtons // "none" (default), "clicked" or "all"
    HideWebhookIDs    []string           // Additional webhooks (by ID) to hide; must exist in the alert
    StatusText        string             // Optional text shown on the post (max 200 chars)
    ResetAfterSeconds int                // 0 = default 300 (5 min), max 86400 (24h)
}
```

- Applied only when the webhook was delivered. On failure, the post is unchanged and the clicking user is informed.
- Cleared by the next alert for the issue, even if the alert is otherwise unchanged or ignored.
- If no alert arrives within `ResetAfterSeconds`, the buttons are shown again with a note that no update was received.
- Helpers: `ResetAfter()` (with the default applied) and `HidesWebhook(clickedID, webhookID)`.

### WebhookCallback

Represents data received when a webhook is triggered by a user clicking a button.

```go
type WebhookCallback struct {
    ID            string              // Webhook ID
    UserID        string              // Slack user ID who clicked
    UserRealName  string              // User's display name
    ChannelID     string              // Channel where button was clicked
    MessageID     string              // Slack message ID
    Timestamp      time.Time           // When button was clicked
    PlainTextInput map[string]string   // Text input values
    CheckboxInput  map[string][]string // Checkbox selected values
    Payload        map[string]any      // Original webhook payload + metadata

    // Deprecated: legacy copy of PlainTextInput (JSON key "input"), only populated when
    // the manager runs with legacy features enabled
    Input map[string]string
}
```

**Helper Methods:**
- `GetPayloadValue(key string) any`
- `GetPayloadString(key string) string`
- `GetPayloadInt(key string, defaultValue int) int`
- `GetPayloadBool(key string, defaultValue bool) bool`
- `GetInputValue(key string) string`
- `GetCheckboxInputSelectedValues(key string) []string`

### WebhookResult

Optional feedback from a synchronous webhook receiver (e.g. an HTTP endpoint) on a button click. The receiver
responds with a JSON body wrapped in the `slackManagerResult` key (`WebhookResultKey`), so existing response bodies
are never mistaken for results. Acceptance is signalled by the response itself (for HTTP: 2xx = accepted,
4xx = rejected), not by the body:

```json
{"slackManagerResult": {"message": "3 pods will be restarted", "afterClick": {"hideButtons": "all", "statusText": "Restart in progress"}}}
```

```go
type WebhookResponse struct {
    Result *WebhookResult // JSON key "slackManagerResult"; nil if missing
}

type WebhookResult struct {
    Message    string             // Optional message for the clicking user (plain text, max 1000 chars)
    AfterClick *WebhookAfterClick // Optional, overrides Webhook.AfterClick for this click; ignored when rejected
}
```

- `Clean()` trims whitespace and applies defaults; `Validate()` checks the message length and the after-click settings.
  `AfterClick.HideWebhookIDs` can't be checked against the alert here, so each ID only needs to be non-empty and
  at most `MaxWebhookIDLength` chars.
- Asynchronous handlers (e.g. queues) have no response; those receivers update the alert instead.

### RouteMatch

The result of looking up the routing rule for a route key, as returned by `GET /mappings/match` in the REST API of the Slack Manager (and by `MatchRoute` in the go-client). Other applications can use it to determine which rule, channel and owner (typically a team) a route key belongs to.

```go
type RouteMatch struct {
    RouteKey  string          // Normalized (trimmed, lowercased) route key
    AlertType string          // Normalized alert type, empty if none was given
    Matched   bool            // True if a routing rule matches
    MatchType RouteMatchType  // equals, prefix, regex or matchAll (empty if no match)
    Pattern   string          // The exact value, prefix or regex of the rule that matched (empty for matchAll)
    Rule      *RouteMatchRule // The matching rule (nil if no match)
}

type RouteMatchRule struct {
    Name        string // Unique rule name
    Description string // Optional description
    Owner       string // Optional owner (free text), empty if the rule has no owner
    AlertType   string // Alert type the rule is restricted to, empty for all types
    Channel     string // Slack channel ID
    ChannelName string // Slack channel name, if known
}
```

**Key Points:**
- `Owner` has no default: an empty owner means "no known owner", even when a rule matches
- `RouteMatchAll` means a catch-all rule matched, so the route key is typically not explicitly owned

### RouteResolution

The result of looking up a route key in a Slack Manager that is configured with routes, as returned by `GET /routes/match` in its REST API.

```go
type RouteResolution struct {
    RouteKey    string                // Normalized (trimmed, lowercased) route key
    AlertType   string                // Normalized alert type, empty if none was given
    Route       *RouteResolutionRoute // The route the key belongs to: name, description, owner and domain (nil if none)
    MatchType   RouteKeyMatchType     // exact, prefix or wildcard (empty if no route)
    Key         string                // The key of the route that matched (empty if no route)
    Fallback    bool                  // True if the channel is a fallback channel
    ChannelType string                // The channel entry used: the alert type, or DefaultChannelType
    Channel     string                // Slack channel ID
    ChannelName string                // Slack channel name, if known
}
```

**Key Points:**
- The route depends on the route key only, never on the alert type
- `Route` can be set while `Fallback` is true: the route has no channel for the alert type

## Authentication

The REST API of `slackmgr/core` supports optional, pluggable authentication. This package defines the contract, so that authenticators (e.g. an OIDC plugin) can be implemented without depending on `core`.

```go
type Principal struct {
    ID         string            // stable caller identity, e.g. "alertmanager-prod"
    Scopes     []string          // e.g. ScopeAlertsWrite
    Attributes map[string]string // authenticator specific, e.g. token claims
}

type Authenticator interface {
    Authenticate(r *http.Request) (*Principal, error)
}

type Authorizer interface {
    Authorize(ctx context.Context, principal *Principal, scope string) error
}
```

| Scope | Allows |
|---|---|
| `ScopeAlertsWrite` (`alerts:write`) | Sending alerts and Prometheus webhooks |
| `ScopeAlertsTest` (`alerts:test`) | Testing alerts (`POST /alerts-test`) |
| `ScopeConfigRead` (`config:read`) | Reading routing rules and managed channels |
| `ScopeAll` (`*`) | Everything |

An `Authenticator` returns `ErrNoCredentials` when the request has no credentials it handles (HTTP 401, or anonymous in permissive mode), and `ErrInvalidCredentials` when they are invalid (HTTP 401). An `Authorizer` returns `ErrForbidden` to deny (HTTP 403). Any other error is an internal error (HTTP 500, fail closed). Errors may be wrapped.

An `Authorizer` that also implements `ChannelAuthorizer` (`AuthorizeChannel(ctx, principal, channelID) error`) decides which Slack channels a principal may send alerts to, including the channels escalations may move issues to. Without it, the API uses its built-in channel access rules.

A `RecipientResolver` (`ResolveRecipient(ctx, alert, principal) (*Recipient, error)`) resolves `Alert.RecipientKey` to a single Slack user, so that the API posts the alert as a direct message to that user. It returns a `Recipient` with either a Slack user ID or an email (`Recipient.Validate` checks that exactly one is set), nil if the key resolves to no one (the API then routes by `RouteKey`, if set, and rejects the alert otherwise), an error wrapping `ErrForbidden` if the principal may not send to the recipient (HTTP 403), or any other error if the lookup failed (HTTP 500). The resolver must return the same recipient for the same alert for as long as its issue is open: issues are tied to the direct message they were created in. For targets that rotate, such as on-call schedules, route to a shared channel instead. `RecipientResolverFunc` adapts a plain function.

`ChainAuthenticators` tries several authenticators in order and returns the first principal, or the most significant error (internal, then invalid, then no credentials). `AuthenticatorFunc` and `AuthorizerFunc` adapt plain functions. `Principal.HasScope` checks a scope, honouring `ScopeAll`.

## Field Specifications

The `Field` struct is used for additional key-value pairs displayed in Slack:

```go
type Field struct {
    Title string // Max 30 chars, auto-truncated
    Value string // Max 200 chars, auto-truncated
}
```

Maximum 20 fields per alert.

## Testing Utilities

### No-op Implementations

For testing purposes, no-op implementations are provided:

- `NoopLogger`: Logger that does nothing
- `NoopMetrics`: Metrics that do nothing
- `InMemoryFifoQueue`: Simple in-memory FIFO queue (test-only, not for production)

## Usage Example

```go
package main

import (
    "github.com/slackmgr/types"
)

func main() {
    // Create an alert
    alert := types.NewErrorAlert()
    alert.Header = "Database Connection Failed"
    alert.Text = "Unable to connect to production database. Error: connection timeout"
    alert.SlackChannelID = "C12345678"
    alert.IssueFollowUpEnabled = true
    alert.AutoResolveSeconds = 300 // Auto-resolve after 5 minutes

    // Add fields
    alert.Fields = []*types.Field{
        {Title: "Host", Value: "db-prod-01"},
        {Title: "Port", Value: "5432"},
    }

    // Add escalation
    alert.Escalation = []*types.Escalation{
        {
            Severity:      types.AlertPanic,
            DelaySeconds:  300,
            SlackMentions: []string{"<!here>"},
        },
    }

    // Add webhook button
    alert.Webhooks = []*types.Webhook{
        {
            ID:               "restart",
            URL:              "https://example.com/webhook/restart",
            ButtonText:       "Restart DB",
            ButtonStyle:      types.WebhookButtonStyleDanger,
            AccessLevel:      types.WebhookAccessLevelChannelAdmins,
            ConfirmationText: "Are you sure you want to restart the database?",
            Payload: map[string]any{
                "action": "restart_database",
                "host":   "db-prod-01",
            },
        },
    }

    // Clean and validate
    alert.Clean()
    if err := alert.Validate(); err != nil {
        panic(err)
    }

    // Use with Slack Manager API or directly with the manager
}
```

## Validation Constants

The package defines extensive validation constants. Key limits include:

| Constant | Value | Description |
|----------|-------|-------------|
| `MaxHeaderLength` | 130 | Alert header length |
| `MaxTextLength` | 10,000 | Alert text length |
| `MaxFieldCount` | 20 | Fields per alert |
| `MaxWebhookCount` | 5 | Webhooks per alert |
| `MaxWebhookAfterClickStatusTextLength` | 200 | Webhook after-click status text length |
| `DefaultWebhookAfterClickResetSeconds` | 300 | Default webhook after-click reset delay |
| `MaxWebhookAfterClickResetSeconds` | 86,400 | Maximum webhook after-click reset delay (24h) |
| `MaxWebhookResultMessageLength` | 1,000 | Webhook result message length |
| `MaxHandoffButtonTextLength` | 25 | Handoff button text length |
| `MaxEscalationCount` | 3 | Escalation points per alert |
| `MaxEscalationSlackMentionCount` | 10 | Slack mentions per escalation |
| `MaxMentionLength` | 20 | Escalation user/user group mention length (excluding angle brackets) |
| `MaxMentionEmailLength` | 254 | Email address length in an email mention |
| `MaxMentionHandleLength` | 80 | Handle length in a handle mention |
| `MinAutoResolveSeconds` | 30 | Minimum auto-resolve time |
| `MaxAutoResolveSeconds` | 63,113,851 | Maximum auto-resolve time (~2 years) |
| `MinEscalationDelaySeconds` | 30 | Minimum first escalation delay |
| `MinEscalationDelayDiffSeconds` | 30 | Minimum time between escalations |

See `alert.go`, `handoff.go` and `webhook_after_click.go` for the complete list of constants.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

Copyright (c) 2026 Peter Aglen
