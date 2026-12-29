// Package types provides shared interfaces and data structures for the Slack Manager system.
//
// This package defines contracts for logging, metrics and authentication, and core domain types
// like alerts and webhooks. It serves as the foundation for the Slack Manager ecosystem, enabling
// dependency injection and allowing different implementations to be plugged in.
//
// The database interface, issues and insights are in github.com/slackmgr/core (packages manager and storage).
//
// # Core Interfaces
//
// Logger - Structured logging interface with Debug/Info/Error levels and field support.
// Supports method chaining with WithField and WithFields.
//
// Metrics - Prometheus-style metrics interface supporting counters, gauges, and histograms.
// Allows registration of metrics with labels and observation of values.
//
// # Core Domain Types
//
// Alert - The central type representing an alert with comprehensive validation and cleaning.
// Contains severity, header, text, fields, webhooks, escalations, and routing information.
// Use constructor functions: NewPanicAlert(), NewErrorAlert(), NewWarningAlert(), NewResolvedAlert(), NewInfoAlert().
//
// RouteMatch - The result of looking up the routing rule (and its optional owner) for a route key, as returned
// by the REST API of the Slack Manager.
//
// # Authentication
//
// Principal, Authenticator and Authorizer define optional, pluggable authentication and authorization for the
// REST API of the Slack Manager core library. Scopes (ScopeAlertsWrite, ScopeAlertsTest, ScopeConfigRead,
// ScopeAll) name the permissions of the API endpoints. ChannelAuthorizer optionally restricts the Slack channels a
// principal may send alerts to. ChainAuthenticators combines several authenticators.
//
// # Recipient routing
//
// RecipientResolver resolves the RecipientKey of an alert to a single Slack user (a Recipient), so that the REST
// API posts the alert as a direct message to that user. The resolver is pluggable: it decides which user a key
// means, and whether the caller may send to that user.
//
// # Webhook Support
//
// The package provides rich webhook support with interactive buttons, input forms, and access control:
//
//   - Webhook - Interactive button configuration with HTTP callbacks or custom handlers
//   - WebhookCallback - Data received when a webhook is triggered
//   - WebhookAccessLevel - Control who can click buttons (global_admins, channel_admins, channel_members)
//   - WebhookButtonStyle - Visual style (primary, danger)
//   - WebhookDisplayMode - When to show buttons (always, open_issue, resolved_issue)
//
// # Validation and Cleaning
//
// Alert provides extensive validation and cleaning methods:
//
//   - Clean() - Normalizes and truncates all fields to valid values
//   - Validate() - Returns error if any field is invalid
//   - Individual validation methods for specific fields (ValidateSlackChannelIDAndRouteKey, etc.)
//
// The package defines comprehensive constants for maximum lengths and limits (e.g., MaxHeaderLength = 130).
//
// # Testing Utilities
//
// No-op implementations (NoopLogger, NoopMetrics) are provided for testing purposes.
// InMemoryFifoQueue is provided for testing but should not be used in production.
//
// # Usage Example
//
//	// Initialize a new error-level notification
//	alert := types\.NewErrorAlert()
//	alert.Header = "Database Connection Failed"
//	alert.Text = "Unable to connect to production database"
//	alert.SlackChannelID = "C12345678"
//	alert.IssueFollowUpEnabled = true
//	alert.AutoResolveSeconds = 300
//
//	// Add fields
//	alert.Fields = []*types\.Field{
//	    {Title: "Host", Value: "db-prod-01"},
//	    {Title: "Port", Value: "5432"},
//	}
//
//	// Add escalation
//	alert.Escalation = []*types\.Escalation{
//	    {
//	        Severity:      types\.AlertPanic,
//	        DelaySeconds:  300,
//	        SlackMentions: []string{"<!here>"},
//	    },
//	}
//
//	// Add webhook button
//	alert.Webhooks = []*types\.Webhook{
//	    {
//	        ID:          "restart",
//	        URL:         "https://example.com/webhook/restart",
//	        ButtonText:  "Restart DB",
//	        ButtonStyle: types\.WebhookButtonStyleDanger,
//	        AccessLevel: types\.WebhookAccessLevelChannelAdmins,
//	    },
//	}
//
//	// Clean and validate
//	alert.Clean()
//	if err := alert.Validate(); err != nil {
//	    panic(err)
//	}
package types
