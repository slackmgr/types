package types

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	// SlackChannelIDOrNameRegex matches valid Slack channel IDs and channel names.
	// Channel names are mapped to channel IDs by the API.
	SlackChannelIDOrNameRegex = regexp.MustCompile(fmt.Sprintf(`^[0-9a-zA-Z\-_]{1,%d}$`, MaxSlackChannelIDLength))

	// IconRegex matches valid Slack icon emojis, on the format ':emoji:'.
	IconRegex = regexp.MustCompile(fmt.Sprintf(`^:[^:]{1,%d}:$`, MaxIconEmojiLength))

	// SlackMentionRegex matches the explicit Slack mentions valid in escalations: <!here>, <!channel>, user mentions
	// (<@U12345678>) and user group mentions (<!subteam^S12345678>), without labels. Email mentions (see
	// [SlackEmailMentionRegex]) and handles (see [SlackHandleMentionRegex]) are also valid in escalations.
	SlackMentionRegex = regexp.MustCompile(fmt.Sprintf(`^((<!here>)|(<!channel>)|(<@[^>\s]{1,%d}>)|(<!subteam\^[A-Z0-9]{1,%d}>))$`, MaxMentionLength, MaxMentionLength))

	// SlackHandleMentionRegex matches a handle mention, such as @oncall, valid in escalations. The API translates the
	// handle of a user group to a user group mention (<!subteam^S12345678>) before queueing the alert. Other handles
	// are posted as they are, and Slack resolves the handles of users. Group 1 is the handle.
	SlackHandleMentionRegex = regexp.MustCompile(fmt.Sprintf(`^@([A-Za-z0-9](?:[A-Za-z0-9._-]{0,%d}[A-Za-z0-9_-])?)$`, MaxMentionHandleLength-2))

	// SlackEmailMentionRegex matches a mention of a Slack user by email address, such as <@jane@example.com>.
	// The API translates email mentions to user mentions (<@U12345678>) before queueing the alert, in the alert
	// text and in escalation mentions. Group 1 is the email address. An email mention may be at most
	// MaxMentionEmailLength characters (excluding angle brackets and @).
	SlackEmailMentionRegex = regexp.MustCompile(`^<@([^@<>|\s]+@[^@<>|\s]+\.[^@<>|\s]+)>$`)
)

const (
	// MaxTimestampAge is the maximum age of an alert timestamp.
	// If the timestamp is older than this, it will be replaced with the current time.
	MaxTimestampAge = 7 * 24 * time.Hour

	// Alert field length limits.
	// These constants define maximum lengths for various alert fields to ensure
	// compatibility with Slack's API limits and prevent excessive data storage.

	// MaxSlackChannelIDLength is the maximum length of a Slack channel ID or name.
	MaxSlackChannelIDLength = 80
	// MaxRouteKeyLength is the maximum length of a routing key for channel routing.
	MaxRouteKeyLength = 1000
	// MaxRecipientKeyLength is the maximum length of a recipient key for routing to a single Slack user.
	MaxRecipientKeyLength = 1000
	// MaxHeaderLength is the maximum length of the alert header (title).
	// Slack's header block limit is 150 characters; we reserve space for status emoji replacement.
	MaxHeaderLength = 130
	// MaxFallbackTextLength is the maximum length of the fallback notification text.
	MaxFallbackTextLength = 150
	// MaxTextLength is the maximum length of the alert text (body).
	MaxTextLength = 10000
	// MaxAuthorLength is the maximum length of the author field.
	MaxAuthorLength = 100
	// MaxHostLength is the maximum length of the host field.
	MaxHostLength = 100
	// MaxFooterLength is the maximum length of the footer field.
	MaxFooterLength = 300
	// MaxLinkLength is the maximum length of the link (Slack limit for a text object: 3000 characters).
	MaxLinkLength = 3000
	// MaxUsernameLength is the maximum length of the bot username.
	MaxUsernameLength = 100
	// MaxClientLength is the maximum length of the client identifier ([Alert.Client]).
	MaxClientLength = 100
	// MaxFieldTitleLength is the maximum length of a field title.
	MaxFieldTitleLength = 30
	// MaxFieldValueLength is the maximum length of a field value.
	MaxFieldValueLength = 200
	// MaxIconEmojiLength is the maximum length of the icon emoji (excluding colons).
	MaxIconEmojiLength = 50
	// MaxMentionLength is the maximum length of a Slack mention (excluding angle brackets).
	MaxMentionLength = 20
	// MaxMentionEmailLength is the maximum length of the email address in an email mention (see SlackEmailMentionRegex).
	MaxMentionEmailLength = 254
	// MaxMentionHandleLength is the maximum length of the handle in a handle mention (see SlackHandleMentionRegex).
	MaxMentionHandleLength = 80
	// MaxCorrelationIDLength is the maximum length of the correlation ID.
	MaxCorrelationIDLength = 500

	// Auto-resolve timing limits.

	// MinAutoResolveSeconds is the minimum seconds before auto-resolving an issue.
	MinAutoResolveSeconds = 30
	// MaxAutoResolveSeconds is the maximum seconds before auto-resolving an issue (approximately 2 years).
	MaxAutoResolveSeconds = 63113851

	// IgnoreIfTextContains limits.

	// MaxIgnoreIfTextContainsLength is the maximum length of each ignore pattern.
	MaxIgnoreIfTextContainsLength = 1000
	// MaxIgnoreIfTextContainsCount is the maximum number of ignore patterns per alert.
	MaxIgnoreIfTextContainsCount = 20

	// MaxFieldCount is the maximum number of fields per alert.
	MaxFieldCount = 20

	// Webhook limits.
	// These constants define limits for webhook configurations.

	// MaxWebhookCount is the maximum number of webhooks per alert.
	MaxWebhookCount = 5
	// MaxWebhookIDLength is the maximum length of a webhook ID.
	MaxWebhookIDLength = 100
	// MaxWebhookURLLength is the maximum length of a webhook URL.
	MaxWebhookURLLength = 1000
	// MaxWebhookButtonTextLength is the maximum length of button text (Slack limit: 25 characters).
	MaxWebhookButtonTextLength = 25
	// MaxWebhookConfirmationTextLength is the maximum length of confirmation dialog text.
	MaxWebhookConfirmationTextLength = 1000
	// MaxWebhookPayloadCount is the maximum number of key-value pairs in webhook payload.
	MaxWebhookPayloadCount = 50
	// MaxWebhookPlainTextInputCount is the maximum number of text inputs per webhook.
	MaxWebhookPlainTextInputCount = 10
	// MaxWebhookCheckboxInputCount is the maximum number of checkbox groups per webhook.
	MaxWebhookCheckboxInputCount = 10
	// MaxWebhookInputIDLength is the maximum length of an input field ID.
	MaxWebhookInputIDLength = 200
	// MaxWebhookInputDescriptionLength is the maximum length of an input field description (label).
	MaxWebhookInputDescriptionLength = 200
	// MaxWebhookInputLabelLength is the maximum length of a checkbox group label.
	MaxWebhookInputLabelLength = 200
	// MaxWebhookInputTextLength is the maximum length of text input content.
	MaxWebhookInputTextLength = 3000
	// MaxWebhookCheckboxOptionCount is the maximum number of options per checkbox group.
	MaxWebhookCheckboxOptionCount = 5
	// MaxWebhookCheckboxOptionTextLength is the maximum length of checkbox option text.
	MaxWebhookCheckboxOptionTextLength = 50
	// MaxCheckboxOptionValueLength is the maximum length of a checkbox option value.
	MaxCheckboxOptionValueLength = 100

	// Escalation limits.
	// These constants define limits for escalation configurations.

	// MaxEscalationCount is the maximum number of escalation points per alert.
	MaxEscalationCount = 3
	// MinEscalationDelaySeconds is the minimum delay before the first escalation triggers.
	MinEscalationDelaySeconds = 30
	// MinEscalationDelayDiffSeconds is the minimum time between consecutive escalations.
	MinEscalationDelayDiffSeconds = 30
	// MaxEscalationSlackMentionCount is the maximum number of Slack mentions per escalation.
	MaxEscalationSlackMentionCount = 10
)

// UnknownClient is the effective client of an alert with neither Client nor Username set (see [Alert.EffectiveClient]).
const UnknownClient = "unknown"

// Alert represents a single alert that can be sent to the Slack Manager.
// Alerts with the same CorrelationID are grouped together in issues by the Slack Manager.
type Alert struct {
	// Timestamp is the time when the alert was created. If the timestamp is empty (or older than 7 days), it will be replaced with the current time.
	Timestamp time.Time `json:"timestamp,omitzero"`

	// CorrelationID is an optional field used to group related alerts together in issues.
	// If unset, the correlation ID is constructed by hashing [Header, Author, Host, Text, SlackChannelID].
	// It is strongly recommended to set this to an explicit value, which makes sense in your context, rather than relying on the default hash value.
	// With a custom correlation ID, you can update both header and text without creating a new issue.
	CorrelationID string `json:"correlationId,omitzero"`

	// Type is the type of alert, such as 'compliance', 'security' or 'metrics'.
	// It is primarily used for routing, when the alert RouteKey field is used (rather than SlackChannelID).
	// This field is optional, and case-insensitive.
	Type string `json:"type,omitzero"`

	// Header is the main header (title) of the alert.
	// It is automatically truncated at MaxHeaderLength characters.
	// Include :status: in the header (or text) to have it replaced with the appropriate emoji for the issue severity.
	// Mentions in the header notify no one (see Text).
	// This field is optional, but Header and Text cannot both be empty.
	Header string `json:"header,omitzero"`

	// HeaderWhenResolved is the main header (title) of the issue when in a resolved or info state.
	// It is automatically truncated at MaxHeaderLength characters.
	// Mentions in it notify no one (see Text).
	// This field is optional. If unset, the Header field is used for all issue states.
	HeaderWhenResolved string `json:"headerWhenResolved,omitzero"`

	// Text is the main text (body) of the alert.
	// It is automatically truncated at MaxTextLength characters.
	// Include :status: in the text (or header) to have it replaced with the appropriate emoji for the issue severity.
	//
	// Text is the only alert field where Slack mentions notify (escalations add mentions, see
	// [Escalation.SlackMentions]). Mentions in all other fields are shown as text and notify no one. Supported forms
	// (see [UserMention], [EmailMention], [UserGroupMention], [HandleMention], [MentionHere] and [MentionChannel]):
	//   - <@U12345678> (user), <!subteam^S12345678> (user group), <!here> and <!channel>, in Slack's syntax. An
	//     optional label (<@U12345678|jane>) is shown when the mention is muted. Slack does not accept labels with
	//     spaces in user mentions.
	//   - <@jane@example.com> (email, optional label), which the API translates to a user mention. If no Slack user
	//     has the address (or the lookup fails), it is posted as plain text: the label, or else the address. At most
	//     10 distinct addresses per text are looked up.
	//   - Plain handles, such as @jane, @oncall, @here and @channel. Slack resolves the handles of users, and the API
	//     translates the handles of user groups to user group mentions. Handles in code blocks and inline code are
	//     ignored.
	//
	// @everyone (in any form) never notifies. Each mention notifies at most once an hour per issue: when an alert
	// updates the issue within an hour of a mention notifying, that mention is muted (still shown, but it notifies no
	// one). Muted explicit mentions are shown in bold, as their label, or else the name of the user or user group.
	// Slack only notifies when a post is created, not when it is updated.
	//
	// This field is optional, but Header and Text cannot both be empty.
	Text string `json:"text,omitzero"`

	// TextWhenResolved is the main text (body) of the alert when in a resolved or info state.
	// It is automatically truncated at MaxTextLength characters.
	// Mentions in it notify no one (see Text).
	// This field is optional. If unset, the Text field is used for all issue states.
	TextWhenResolved string `json:"textWhenResolved,omitzero"`

	// FallbackText is the text displayed in Slack notifications.
	// It should be a short, human-readable summary of the alert, without markdown or line breaks.
	// It is automatically truncated at MaxFallbackTextLength characters.
	// Mentions in it notify no one (see Text).
	// This field is optional. If unset, Slack decides what to display in notifications (which may not always be ideal).
	FallbackText string `json:"fallbackText,omitzero"`

	// Author is the 'author' of the alert (if relevant), displayed as a context block in the Slack post.
	// It is automatically truncated at MaxAuthorLength characters.
	// Mentions in it notify no one (see Text).
	// This field is optional.
	Author string `json:"author,omitzero"`

	// Host is the 'host' on which the alert originated (if any), displayed as a context block in the Slack post.
	// It is automatically truncated at MaxHostLength characters.
	// Mentions in it notify no one (see Text).
	// This field is optional.
	Host string `json:"host,omitzero"`

	// Footer is the 'footer' of the alert, displayed as a context block at the bottom of the Slack post.
	// It is automatically truncated at MaxFooterLength characters.
	// Mentions in it notify no one (see Text).
	// This field is optional.
	Footer string `json:"footer,omitzero"`

	// Link is an optional link (url) to more information about the alert, displayed as a context block in the Slack post.
	// This field is optional, but if set, it must be a valid absolute URL, starting with http:// or https://,
	// without whitespace, < and >.
	// Maximum length: MaxLinkLength characters.
	Link string `json:"link,omitzero"`

	// IssueFollowUpEnabled controls whether the issue is tracked after the initial Slack post.
	// If true, the issue will be automatically resolved after AutoResolveSeconds seconds (or immediately if severity is 'resolved').
	// Users can also manually resolve, investigate, or mute the issue via Slack reactions.
	// If false, the alert is a fire-and-forget notification: a Slack post is created, but no issue is tracked. The post
	// cannot be resolved or investigated, and repeated alerts with the same correlation ID are ignored for approximately
	// 30 seconds. Fire-and-forget notifications are never counted as open, alerting, resolved or archived issues.
	// Note: if true and severity is 'info', follow-up is silently disabled (info alerts are inherently fire-and-forget).
	IssueFollowUpEnabled bool `json:"issueFollowUpEnabled,omitzero"`

	// AutoResolveSeconds is the number of seconds after which the issue should be automatically resolved, if IssueFollowUpEnabled is true.
	// The value must be between MinAutoResolveSeconds and MaxAutoResolveSeconds.
	AutoResolveSeconds int `json:"autoResolveSeconds,omitzero"`

	// AutoResolveAsInconclusive is a flag that determines if the issue should be automatically resolved as 'inconclusive' instead of 'resolved'.
	// This affects which emoji is used in the Slack post when the issue is auto-resolved.
	// It has no effect if the issue was manually resolved via a Slack reaction, or if severity is 'resolved' or 'info'.
	// The default value is false, which means the issue is resolved with status 'resolved'.
	AutoResolveAsInconclusive bool `json:"autoResolveAsInconclusive,omitzero"`

	// Severity is the severity of the alert, such as 'panic', 'error', 'warning', 'resolved' or 'info'.
	// This value determines the emoji used in the Slack post (for the :status: placeholder in header or text).
	// The value must be one of the predefined AlertSeverity constants.
	// If unset, the severity is automatically set to 'error'.
	Severity AlertSeverity `json:"severity,omitzero"`

	// SlackChannelID is the ID of the Slack channel where the alert should be posted.
	// Slack channel names are also accepted, and are automatically converted to channel IDs by the API.
	// The value must be an existing channel ID or name, and the Slack Manager integration must have been added to the channel.
	// This field is optional.
	// If set, SlackChannelID takes precedence over RecipientKey and RouteKey.
	// If SlackChannelID, RecipientKey and RouteKey are all empty, the API will still accept the alert IF a fallback mapping exists. Otherwise, it will return an error.
	SlackChannelID string `json:"slackChannelId,omitzero"`

	// RecipientKey selects a single Slack user as the recipient of the alert, which is then posted as a direct message
	// to that user. The key is opaque to Slack Manager: the API passes it to the configured [RecipientResolver], which
	// decides which user it means (and whether the caller may send to that user).
	// This field is optional, and case-sensitive. Surrounding whitespace is trimmed.
	// It is ignored when SlackChannelID is set. It takes precedence over RouteKey: when both are set, RouteKey is used
	// only if the resolver finds no recipient.
	// The resolver must return the same recipient for the same alert for as long as its issue is open. Issues are tied
	// to the direct message they were created in. They cannot be moved to a direct message, and can be moved out of
	// one only by a handoff (see Handoff).
	RecipientKey string `json:"recipientKey,omitzero"`

	// RouteKey is the case-insensitive route key of the alert, used for routing to the correct Slack channel by the API.
	// The API will return an error if the route key does not match any configured route.
	// This field is optional.
	// SlackChannelID takes precedence over RouteKey. When RecipientKey is also set, RouteKey is used only if the
	// resolver finds no recipient.
	// If SlackChannelID, RecipientKey and RouteKey are all empty, the API will still accept the alert IF a fallback mapping exists. Otherwise, it will return an error.
	RouteKey string `json:"routeKey,omitzero"`

	// Handoff optionally configures the handoff of the issue, when the alert is routed to a single Slack user by
	// RecipientKey and also has a RouteKey: the recipient can hand the issue off to the channel that RouteKey and
	// Type map to. See [Handoff].
	// If nil, the handoff is enabled with the default button text.
	Handoff *Handoff `json:"handoff,omitzero"`

	// Username is the username that the alert should be posted as in Slack.
	// This field is optional. If omitted, the alert is posted as the default bot user.
	Username string `json:"username,omitzero"`

	// Client is an OPTIONAL identifier of the client (monitoring tool or integration) that produced the alert,
	// such as 'prometheus', 'grafana' or 'my-batch-job'. The value is free form.
	// It is used only for grouping, filtering and reporting (insights and dashboards), and never for routing
	// or Slack rendering.
	// It is automatically trimmed and truncated at MaxClientLength characters.
	// When empty, the effective client is Username, and then [UnknownClient] (see [Alert.EffectiveClient]).
	Client string `json:"client,omitzero"`

	// IconEmoji is the emoji that the alert should be posted with in Slack, on the format ':emoji:'.
	IconEmoji string `json:"iconEmoji,omitzero"`

	// Fields are rendered in a compact format that allows for 2 columns of side-by-side text.
	// Mentions in fields notify no one (see Text).
	// Maximum of MaxFieldCount fields. The items cannot be nil.
	Fields []*Field `json:"fields,omitzero"`

	// NotificationDelaySeconds is the number of seconds to wait before creating an actual Slack post.
	// If the issue is resolved before the delay is over, no Slack post is created for the issue.
	// This is useful for issues that may be resolved quickly, to avoid unnecessary notifications.
	// This field only takes effect when IssueFollowUpEnabled is true.
	NotificationDelaySeconds int `json:"notificationDelaySeconds,omitzero"`

	// ArchivingDelaySeconds is the number of seconds to wait before archiving the issue, after it is resolved.
	// A non-archived issue is re-opened if a new alert with the same CorrelationID is received, and the same Slack post is updated.
	// An archived issue can never be re-opened, and any new alerts with the same CorrelationID will generate a new issue and new Slack post.
	ArchivingDelaySeconds int `json:"archivingDelaySeconds,omitzero"`

	// Escalation defines a list of escalation points for this alert's issue.
	// Each escalation can increase severity, add Slack mentions, or move the issue to a different channel after a specified delay.
	// Escalations are sorted by DelaySeconds and triggered in order if the issue remains unresolved.
	// Maximum of MaxEscalationCount escalations allowed.
	Escalation []*Escalation `json:"escalation,omitzero"`

	// IgnoreIfTextContains is a list of substrings that, if found in the alert's Text field, will cause the alert to be dropped.
	// Matching is case-insensitive. Only the Text field is checked; Header and other fields are not.
	// This is useful for filtering out known noise or false positives.
	// Maximum of MaxIgnoreIfTextContainsCount items, each up to MaxIgnoreIfTextContainsLength characters.
	IgnoreIfTextContains []string `json:"ignoreIfTextContains,omitzero"`

	// Webhooks defines interactive buttons that appear on the Slack post.
	// Each webhook triggers an HTTP POST to the specified URL when clicked.
	// Webhooks can include confirmation dialogs, input forms, and access level restrictions.
	// Maximum of MaxWebhookCount webhooks allowed.
	Webhooks []*Webhook `json:"webhooks,omitzero"`

	// Metadata is an arbitrary key-value map for storing custom data with the alert.
	// The Slack Manager does not interpret this data.
	Metadata map[string]any `json:"metadata,omitzero"`

	// Deprecated: FailOnRateLimitError is no longer in use.
	FailOnRateLimitError bool `json:"failOnRateLimitError,omitzero"`

	// Deprecated: DeletionDelaySeconds is a legacy alias for ArchivingDelaySeconds, kept for
	// compatibility with older clients. It is ignored unless the manager runs with legacy
	// features enabled, in which case it is used when ArchivingDelaySeconds is not set.
	// Use ArchivingDelaySeconds instead.
	DeletionDelaySeconds int `json:"deletionDelaySeconds,omitzero"`
}

// Field is an alert field.
type Field struct {
	// Title is the title of the field. It is automatically truncated at MaxFieldTitleLength characters.
	Title string `json:"title,omitzero"`

	// Value is the value of the field. It is automatically truncated at MaxFieldValueLength characters.
	Value string `json:"value,omitzero"`
}

// Escalation represents an escalation point for an issue.
type Escalation struct {
	// Severity is the new severity of the issue, when the escalation is triggered.
	Severity AlertSeverity `json:"severity,omitzero"`

	// DelaySeconds is the number of seconds since the issue was created (first alert received),
	// before the escalation is triggered.
	DelaySeconds int `json:"delaySeconds,omitzero"`

	// SlackMentions is a list of Slack mentions that should be added to the Slack post when the escalation is triggered.
	// Each is <!here>, <!channel>, a user mention (<@U12345678>), a user group mention (<!subteam^S12345678>), an email
	// mention (<@jane@example.com>), which the API translates to a user mention, and drops if no Slack user has the
	// email address, or a handle (@oncall), which the API translates to a user group mention if a user group has the
	// handle.
	SlackMentions []string `json:"slackMentions,omitzero"`

	// MoveToChannel is the ID or name of the Slack channel where the alert should be moved when the escalation is triggered.
	MoveToChannel string `json:"moveToChannel,omitzero"`
}

// Webhook represents an interactive button that appears on the Slack post.
// When clicked, it triggers an HTTP POST request to the specified URL (for http/https URLs),
// or invokes a custom webhook handler registered in the Slack Manager app.
type Webhook struct {
	// ID is the unique identifier for this webhook within the alert.
	// It must be unique among all webhooks in the same alert.
	// Maximum length: MaxWebhookIDLength characters.
	ID string `json:"id,omitzero"`

	// URL specifies the target for the webhook when the button is clicked.
	// For HTTP webhooks, this must be a valid absolute URL starting with http:// or https://.
	// For custom webhook handlers registered in the Slack Manager app, this can be an arbitrary
	// ASCII string identifier that the handler recognizes.
	// The field name "URL" is retained for backwards compatibility.
	// Maximum length: MaxWebhookURLLength characters.
	URL string `json:"url,omitzero"`

	// ConfirmationText is the text displayed as the header of the confirmation dialog
	// shown before triggering the webhook.
	// If empty, a generic default header is used.
	// Ignored when SkipConfirmationDialog is true.
	// Maximum length: MaxWebhookConfirmationTextLength characters.
	ConfirmationText string `json:"confirmationText,omitzero"`

	// SkipConfirmationDialog, when true, instructs the core manager to post the webhook
	// without first showing a confirmation dialog to the user.
	// Defaults to false.
	// Must be false when ButtonStyle is WebhookButtonStyleDanger: destructive actions
	// always require a confirmation step.
	// Must be false when PlainTextInput or CheckboxInput is non-empty: input fields
	// are collected via the confirmation dialog, so skipping the dialog leaves nowhere
	// to render them.
	SkipConfirmationDialog bool `json:"skipConfirmationDialog,omitzero"`

	// ButtonText is the label displayed on the button in Slack.
	// This field is required.
	// Maximum length: MaxWebhookButtonTextLength characters.
	ButtonText string `json:"buttonText,omitzero"`

	// ButtonStyle determines the visual appearance of the button in Slack.
	// Valid values are defined by WebhookButtonStyle constants.
	// If empty, defaults to WebhookButtonStyleDefault.
	// When set to WebhookButtonStyleDanger, SkipConfirmationDialog must be false.
	ButtonStyle WebhookButtonStyle `json:"buttonStyle,omitzero"`

	// AccessLevel controls who can click this webhook button.
	// Valid values are defined by WebhookAccessLevel constants.
	// If empty, defaults to WebhookAccessLevelGlobalAdmins.
	AccessLevel WebhookAccessLevel `json:"accessLevel,omitzero"`

	// DisplayMode controls when the webhook button is visible.
	// Valid values are defined by WebhookDisplayMode constants.
	// If empty, behaves like WebhookDisplayModeOpenIssue (hidden when the issue is resolved).
	DisplayMode WebhookDisplayMode `json:"displayMode,omitzero"`

	// Payload is a map of static key-value pairs sent back in WebhookCallback.Payload when the webhook fires.
	// This data is defined at alert creation time and is not modified at runtime.
	// Maximum of MaxWebhookPayloadCount items.
	Payload map[string]any `json:"payload,omitzero"`

	// PlainTextInput defines text input fields shown in the webhook's modal dialog before the webhook fires.
	// User-entered values are sent back in WebhookCallback.PlainTextInput, keyed by each input's ID.
	// Maximum of MaxWebhookPlainTextInputCount inputs.
	// Must be empty when SkipConfirmationDialog is true.
	PlainTextInput []*WebhookPlainTextInput `json:"plainTextInput,omitzero"`

	// CheckboxInput defines checkbox groups shown in the webhook's modal dialog before the webhook fires.
	// Selected option values are sent back in WebhookCallback.CheckboxInput, keyed by each input's ID.
	// Maximum of MaxWebhookCheckboxInputCount inputs.
	// Must be empty when SkipConfirmationDialog is true.
	CheckboxInput []*WebhookCheckboxInput `json:"checkboxInput,omitzero"`

	// AfterClick optionally describes how the Slack post changes after the button was clicked and the webhook was
	// delivered, e.g. hiding buttons and showing a status text, until the next alert for the issue is received.
	// If nil, the Slack post is not changed.
	AfterClick *WebhookAfterClick `json:"afterClick,omitzero"`
}

// WebhookPlainTextInput represents a text input field in a webhook's modal dialog.
// The user's input is sent back in WebhookCallback.PlainTextInput, keyed by the field ID.
type WebhookPlainTextInput struct {
	// ID is the unique identifier for this input field.
	// It must be unique among all inputs (both text and checkbox) in the same webhook.
	// The ID is used as the key in WebhookCallback.PlainTextInput.
	// Maximum length: MaxWebhookInputIDLength characters.
	ID string `json:"id,omitzero"`

	// Description is the label shown above the input field.
	// Required, and cannot be only whitespace, since Slack requires a label.
	// Maximum length: MaxWebhookInputDescriptionLength characters.
	Description string `json:"description,omitzero"`

	// MinLength is the minimum number of characters required for the input.
	// Zero makes the input optional, i.e. the user can leave it empty. Any other value makes it required.
	// Must be >= 0 and <= MaxLength.
	MinLength int `json:"minLength,omitzero"`

	// MaxLength is the maximum number of characters allowed for the input.
	// Must be >= MinLength and <= MaxWebhookInputTextLength.
	MaxLength int `json:"maxLength,omitzero"`

	// Multiline determines whether the input field allows multiple lines of text.
	// If true, a larger textarea is shown instead of a single-line input.
	Multiline bool `json:"multiline,omitzero"`

	// InitialValue is the default text pre-filled in the input field.
	// Must satisfy the MinLength and MaxLength constraints.
	InitialValue string `json:"initialValue,omitzero"`
}

// WebhookCheckboxInput represents a group of checkboxes in a webhook's modal dialog.
// Selected option values are sent back in WebhookCallback.CheckboxInput as an array, keyed by the field ID.
type WebhookCheckboxInput struct {
	// ID is the unique identifier for this checkbox group.
	// It must be unique among all inputs (both text and checkbox) in the same webhook.
	// The ID is used as the key in WebhookCallback.CheckboxInput.
	// Maximum length: MaxWebhookInputIDLength characters.
	ID string `json:"id,omitzero"`

	// Label is the text displayed above the checkbox group.
	// Required, and cannot be only whitespace, since Slack requires a label.
	// Maximum length: MaxWebhookInputLabelLength characters.
	Label string `json:"label,omitzero"`

	// Options is the list of checkbox options available in this group.
	// At least one option is required.
	// Maximum of MaxWebhookCheckboxOptionCount options.
	Options []*WebhookCheckboxOption `json:"options,omitzero"`
}

// WebhookCheckboxOption represents a single checkbox option within a WebhookCheckboxInput.
type WebhookCheckboxOption struct {
	// Value is the value included in WebhookCallback.CheckboxInput when this option is selected.
	// Must be unique among all options in the same checkbox group.
	// Maximum length: MaxCheckboxOptionValueLength characters.
	Value string `json:"value,omitzero"`

	// Text is the label displayed next to the checkbox.
	// Required, and cannot be only whitespace, since Slack requires a text.
	// Maximum length: MaxWebhookCheckboxOptionTextLength characters.
	Text string `json:"text,omitzero"`

	// Selected determines whether this checkbox is pre-selected when the modal opens.
	Selected bool `json:"selected,omitzero"`
}

// NewPanicAlert returns an alert with the severity set to 'panic'
func NewPanicAlert() *Alert {
	return NewAlert(AlertPanic)
}

// NewErrorAlert returns an alert with the severity set to 'error'
func NewErrorAlert() *Alert {
	return NewAlert(AlertError)
}

// NewWarningAlert returns an alert with the severity set to 'warning'
func NewWarningAlert() *Alert {
	return NewAlert(AlertWarning)
}

// NewResolvedAlert returns an alert with the severity set to 'resolved'
func NewResolvedAlert() *Alert {
	return NewAlert(AlertResolved)
}

// NewInfoAlert returns an alert with the severity set to 'info'
func NewInfoAlert() *Alert {
	return NewAlert(AlertInfo)
}

// NewAlert returns an alert with the specified severity
func NewAlert(severity AlertSeverity) *Alert {
	return &Alert{
		Timestamp: time.Now().UTC(),
		Severity:  severity,
		Metadata:  make(map[string]any),
	}
}

// UniqueID returns a unique and deterministic ID for this alert, for database/storage purposes.
// The ID is based on certain fields of the alert, and is base64 encoded to ensure it is safe for use in URLs and as a database key.
func (a *Alert) UniqueID() string {
	return hash("alert", a.SlackChannelID, a.RouteKey, a.CorrelationID, a.Timestamp.UTC().Format(time.RFC3339Nano), a.Header, a.Text)
}

// EffectiveClient returns the client that produced the alert, for grouping, filtering and reporting.
// It returns the first non-empty value, in this order:
//  1. the trimmed [Alert.Client]
//  2. the trimmed [Alert.Username]
//  3. [UnknownClient]
func (a *Alert) EffectiveClient() string {
	if client := strings.TrimSpace(a.Client); client != "" {
		return client
	}

	if username := strings.TrimSpace(a.Username); username != "" {
		return username
	}

	return UnknownClient
}

// Clean normalizes and sanitizes all alert fields.
// It removes NUL characters (see [Alert.RemoveNULCharacters]), trims whitespace, normalizes case where appropriate, truncates certain fields that exceed maximum lengths,
// and applies default values for empty or invalid fields (e.g., sets Severity to 'error' if empty).
// This method should be called before validation to ensure consistent data.
func (a *Alert) Clean() {
	a.RemoveNULCharacters()

	if time.Since(a.Timestamp) > MaxTimestampAge {
		a.Timestamp = time.Now()
	}

	a.CorrelationID = strings.TrimSpace(a.CorrelationID)

	a.Type = strings.ToLower(strings.TrimSpace(a.Type))

	a.SlackChannelID = strings.ToUpper(strings.TrimSpace(a.SlackChannelID))

	a.RouteKey = strings.ToLower(strings.TrimSpace(a.RouteKey))

	a.RecipientKey = strings.TrimSpace(a.RecipientKey)

	a.Handoff.clean()

	a.Header = strings.ReplaceAll(strings.TrimSpace(a.Header), "\n", " ")
	a.Header = truncateStringIfNeeded(a.Header, MaxHeaderLength)

	a.HeaderWhenResolved = strings.ReplaceAll(strings.TrimSpace(a.HeaderWhenResolved), "\n", " ")
	a.HeaderWhenResolved = truncateStringIfNeeded(a.HeaderWhenResolved, MaxHeaderLength)

	a.Text = strings.TrimSpace(a.Text)
	a.Text = shortenAlertTextIfNeeded(a.Text)

	a.TextWhenResolved = strings.TrimSpace(a.TextWhenResolved)
	a.TextWhenResolved = shortenAlertTextIfNeeded(a.TextWhenResolved)

	a.FallbackText = strings.TrimSpace(strings.ReplaceAll(a.FallbackText, ":status:", ""))
	a.FallbackText = strings.ReplaceAll(a.FallbackText, "\n", " ")
	a.FallbackText = truncateStringIfNeeded(a.FallbackText, MaxFallbackTextLength)

	a.Username = strings.TrimSpace(a.Username)
	a.Username = truncateStringIfNeeded(a.Username, MaxUsernameLength)

	a.Client = strings.TrimSpace(a.Client)
	a.Client = truncateStringIfNeeded(a.Client, MaxClientLength)

	a.Author = strings.TrimSpace(a.Author)
	a.Author = truncateStringIfNeeded(a.Author, MaxAuthorLength)

	a.Host = strings.TrimSpace(a.Host)
	a.Host = truncateStringIfNeeded(a.Host, MaxHostLength)

	a.Link = strings.TrimSpace(a.Link)

	a.Footer = strings.TrimSpace(a.Footer)
	a.Footer = truncateStringIfNeeded(a.Footer, MaxFooterLength)

	a.IconEmoji = strings.ToLower(strings.TrimSpace(a.IconEmoji))

	a.Severity = AlertSeverity(strings.ToLower(strings.TrimSpace(string(a.Severity))))

	if a.Severity == "" || a.Severity == "critical" {
		a.Severity = AlertError
	}

	if a.Severity == "resolve" || a.Severity == "recovered" || a.Severity == "recover" {
		a.Severity = AlertResolved
	}

	if a.ArchivingDelaySeconds < 0 {
		a.ArchivingDelaySeconds = 0
	}

	if a.NotificationDelaySeconds < 0 {
		a.NotificationDelaySeconds = 0
	}

	if a.DeletionDelaySeconds < 0 {
		a.DeletionDelaySeconds = 0
	}

	for _, field := range a.Fields {
		if field == nil {
			continue
		}

		field.Title = strings.TrimSpace(field.Title)
		field.Title = truncateStringIfNeeded(field.Title, MaxFieldTitleLength)

		field.Value = strings.TrimSpace(field.Value)
		field.Value = truncateStringIfNeeded(field.Value, MaxFieldValueLength)
	}

	for _, hook := range a.Webhooks {
		if hook == nil {
			continue
		}

		hook.ID = strings.TrimSpace(hook.ID)
		hook.ButtonText = strings.TrimSpace(hook.ButtonText)
		hook.URL = strings.TrimSpace(hook.URL)
		hook.ConfirmationText = strings.TrimSpace(hook.ConfirmationText)

		if hook.ButtonStyle == "" {
			hook.ButtonStyle = WebhookButtonStyleDefault
		}

		if hook.AccessLevel == "" {
			hook.AccessLevel = WebhookAccessLevelGlobalAdmins
		}

		for _, input := range hook.PlainTextInput {
			if input == nil {
				continue
			}

			input.ID = strings.TrimSpace(input.ID)
			input.Description = strings.TrimSpace(input.Description)
			input.InitialValue = strings.TrimSpace(input.InitialValue)
		}

		for _, input := range hook.CheckboxInput {
			if input == nil {
				continue
			}

			input.ID = strings.TrimSpace(input.ID)
			input.Label = strings.TrimSpace(input.Label)
		}

		hook.AfterClick.clean()
	}

	if len(a.Escalation) > 0 {
		sort.Slice(a.Escalation, func(i, j int) bool {
			if a.Escalation[i] == nil {
				return true
			}
			if a.Escalation[j] == nil {
				return false
			}
			return a.Escalation[i].DelaySeconds < a.Escalation[j].DelaySeconds
		})

		for _, e := range a.Escalation {
			if e == nil {
				continue
			}

			e.Severity = AlertSeverity(strings.ToLower(strings.TrimSpace(string(e.Severity))))
			e.MoveToChannel = strings.ToUpper(strings.TrimSpace(e.MoveToChannel))

			for i, mention := range e.SlackMentions {
				e.SlackMentions[i] = strings.TrimSpace(mention)
			}
		}
	}
}

// Validate returns an error if one or more of the required fields are empty or invalid
func (a *Alert) Validate() error {
	if a == nil {
		return errors.New("alert is nil")
	}

	if err := a.ValidateSlackChannelIDAndRouteKey(); err != nil {
		return err
	}

	if err := a.ValidateRecipientKey(); err != nil {
		return err
	}

	if err := a.ValidateHandoff(); err != nil {
		return err
	}

	if err := a.ValidateHeaderAndText(); err != nil {
		return err
	}

	if err := a.ValidateIcon(); err != nil {
		return err
	}

	if err := a.ValidateLink(); err != nil {
		return err
	}

	if err := a.ValidateSeverity(); err != nil {
		return err
	}

	if err := a.ValidateCorrelationID(); err != nil {
		return err
	}

	if err := a.ValidateAutoResolve(); err != nil {
		return err
	}

	if err := a.ValidateFields(); err != nil {
		return err
	}

	if err := a.ValidateWebhooks(); err != nil {
		return err
	}

	if err := a.ValidateEscalation(); err != nil {
		return err
	}

	return a.ValidateIgnoreIfTextContains()
}

// ValidateSlackChannelIDAndRouteKey validates that SlackChannelID and RouteKey are valid, if set.
// Both values are allowed to be empty (in which case a fallback mapping must exist in the API).
func (a *Alert) ValidateSlackChannelIDAndRouteKey() error {
	if a.SlackChannelID != "" {
		if !SlackChannelIDOrNameRegex.MatchString(a.SlackChannelID) {
			return fmt.Errorf("slackChannelId '%s' is not valid", a.SlackChannelID)
		}

		return nil
	}

	if len(a.RouteKey) > MaxRouteKeyLength {
		return fmt.Errorf("routeKey is too long, expected length <=%d", MaxRouteKeyLength)
	}

	return nil
}

// ValidateRecipientKey validates that RecipientKey is not too long. An empty recipient key is valid.
func (a *Alert) ValidateRecipientKey() error {
	if len(a.RecipientKey) > MaxRecipientKeyLength {
		return fmt.Errorf("recipientKey is too long, expected length <=%d", MaxRecipientKeyLength)
	}

	return nil
}

// ValidateHandoff validates the handoff settings, if set.
func (a *Alert) ValidateHandoff() error {
	return a.Handoff.validate()
}

// ValidateHeaderAndText validates that at least one of Header or Text is non-empty.
// An alert must have either a header or text content to be meaningful.
func (a *Alert) ValidateHeaderAndText() error {
	if a.Header == "" && a.Text == "" {
		return errors.New("header and text cannot both be empty")
	}

	return nil
}

// ValidateIcon validates that IconEmoji, if set, matches the expected Slack emoji format ':emoji:'.
func (a *Alert) ValidateIcon() error {
	if a.IconEmoji == "" {
		return nil
	}

	if !IconRegex.MatchString(a.IconEmoji) {
		return fmt.Errorf("iconEmoji '%s' is not valid", a.IconEmoji)
	}

	return nil
}

// ValidateLink validates that Link, if set, is an absolute http or https URL of at most MaxLinkLength characters,
// without whitespace, < and >. Slack would show other schemes as text, and <!channel> in a link as a mention.
func (a *Alert) ValidateLink() error {
	if a.Link == "" {
		return nil
	}

	if len(a.Link) > MaxLinkLength {
		return fmt.Errorf("link is too long, expected length <=%d", MaxLinkLength)
	}

	u, err := url.ParseRequestURI(a.Link)
	if err != nil || u.Scheme == "" {
		return errors.New("link is not a valid absolute URL")
	}

	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("link is not a valid absolute URL, expected http:// or https://")
	}

	if strings.ContainsFunc(a.Link, func(r rune) bool { return r == '<' || r == '>' || unicode.IsSpace(r) }) {
		return errors.New("link cannot contain whitespace, < or >")
	}

	return nil
}

// ValidateSeverity validates that Severity is one of the allowed AlertSeverity values.
func (a *Alert) ValidateSeverity() error {
	if !SeverityIsValid(a.Severity) {
		return fmt.Errorf("severity '%s' is not valid, expected one of [%s]", a.Severity, strings.Join(ValidSeverities(), ", "))
	}

	return nil
}

// ValidateCorrelationID validates that CorrelationID, if set, does not exceed MaxCorrelationIDLength.
func (a *Alert) ValidateCorrelationID() error {
	if a.CorrelationID == "" {
		return nil
	}

	if len(a.CorrelationID) > MaxCorrelationIDLength {
		return fmt.Errorf("correlationId is too long, expected length <=%d", MaxCorrelationIDLength)
	}

	return nil
}

// ValidateAutoResolve validates that AutoResolveSeconds is within the allowed range
// when IssueFollowUpEnabled is true.
func (a *Alert) ValidateAutoResolve() error {
	if !a.IssueFollowUpEnabled {
		return nil
	}

	if a.AutoResolveSeconds < MinAutoResolveSeconds {
		return fmt.Errorf("autoResolveSeconds %d is too low, expected value >=%d", a.AutoResolveSeconds, MinAutoResolveSeconds)
	}

	if a.AutoResolveSeconds > MaxAutoResolveSeconds {
		return fmt.Errorf("autoResolveSeconds %d is too high, expected value <=%d", a.AutoResolveSeconds, MaxAutoResolveSeconds)
	}

	return nil
}

// ValidateIgnoreIfTextContains validates that the IgnoreIfTextContains slice
// does not exceed the maximum count and that each item does not exceed the maximum length.
func (a *Alert) ValidateIgnoreIfTextContains() error {
	if len(a.IgnoreIfTextContains) == 0 {
		return nil
	}

	if len(a.IgnoreIfTextContains) > MaxIgnoreIfTextContainsCount {
		return fmt.Errorf("too many ignoreIfTextContains items, expected <=%d", MaxIgnoreIfTextContainsCount)
	}

	for index, s := range a.IgnoreIfTextContains {
		if len(s) > MaxIgnoreIfTextContainsLength {
			return fmt.Errorf("ignoreIfTextContains[%d] is too long, expected length <=%d", index, MaxIgnoreIfTextContainsLength)
		}
	}

	return nil
}

// ValidateFields validates that the number of fields does not exceed MaxFieldCount, and that no field is nil.
func (a *Alert) ValidateFields() error {
	if len(a.Fields) > MaxFieldCount {
		return fmt.Errorf("too many fields, expected <=%d", MaxFieldCount)
	}

	for index, field := range a.Fields {
		if field == nil {
			return fmt.Errorf("field[%d] is nil", index)
		}
	}

	return nil
}

// ValidateWebhooks validates all webhooks in the alert.
// It checks that the webhook count is within limits, all required fields are present,
// URLs are valid, IDs are unique, and all nested inputs are properly configured.
func (a *Alert) ValidateWebhooks() error {
	if a.Webhooks == nil {
		return nil
	}

	if len(a.Webhooks) > MaxWebhookCount {
		return fmt.Errorf("too many webhooks, expected <=%d", MaxWebhookCount)
	}

	webhookIDs := make(map[string]struct{})

	for index, hook := range a.Webhooks {
		if hook == nil {
			return fmt.Errorf("webhook[%d] is nil", index)
		}

		if hook.ID == "" {
			return fmt.Errorf("webhook[%d].id is required", index)
		}

		if len(hook.ID) > MaxWebhookIDLength {
			return fmt.Errorf("webhook[%d].id is too long, expected length <=%d", index, MaxWebhookIDLength)
		}

		if _, ok := webhookIDs[hook.ID]; ok {
			return fmt.Errorf("webhook[%d].id must be unique", index)
		}

		webhookIDs[hook.ID] = struct{}{}

		if hook.URL == "" {
			return fmt.Errorf("webhook[%d].url is required", index)
		}

		if len(hook.URL) > MaxWebhookURLLength {
			return fmt.Errorf("webhook[%d].url is too long, expected length <=%d", index, MaxWebhookURLLength)
		}

		// For HTTP URLs, validate as absolute URL. For custom handler identifiers, validate as ASCII.
		if strings.HasPrefix(strings.ToLower(hook.URL), "http") {
			parsedURL, err := url.ParseRequestURI(hook.URL)
			if err != nil {
				return fmt.Errorf("webhook[%d].url is not a valid absolute URL", index)
			}

			if parsedURL.Scheme == "" || parsedURL.Host == "" {
				return fmt.Errorf("webhook[%d].url is not a valid absolute URL", index)
			}
		} else if !isValidASCII(hook.URL) {
			return fmt.Errorf("webhook[%d].url contains invalid characters, expected printable ASCII", index)
		}

		if hook.ButtonText == "" {
			return fmt.Errorf("webhook[%d].buttonText is required", index)
		}

		if len(hook.ButtonText) > MaxWebhookButtonTextLength {
			return fmt.Errorf("webhook[%d].buttonText is too long, expected length <=%d", index, MaxWebhookButtonTextLength)
		}

		if len(hook.ConfirmationText) > MaxWebhookConfirmationTextLength {
			return fmt.Errorf("webhook[%d].confirmationText is too long, expected length <=%d", index, MaxWebhookConfirmationTextLength)
		}

		if hook.ButtonStyle != "" && !WebhookButtonStyleIsValid(hook.ButtonStyle) {
			return fmt.Errorf("webhook[%d].buttonStyle '%s' is not valid, expected empty or one of [%s]", index, hook.ButtonStyle, strings.Join(ValidWebhookButtonStyles(), ", "))
		}

		if hook.SkipConfirmationDialog && hook.ButtonStyle == WebhookButtonStyleDanger {
			return fmt.Errorf("webhook[%d].skipConfirmationDialog must be false when buttonStyle is '%s'", index, WebhookButtonStyleDanger)
		}

		if hook.SkipConfirmationDialog && len(hook.PlainTextInput) > 0 {
			return fmt.Errorf("webhook[%d].skipConfirmationDialog must be false when plainTextInput is non-empty", index)
		}

		if hook.SkipConfirmationDialog && len(hook.CheckboxInput) > 0 {
			return fmt.Errorf("webhook[%d].skipConfirmationDialog must be false when checkboxInput is non-empty", index)
		}

		if hook.AccessLevel != "" && !WebhookAccessLevelIsValid(hook.AccessLevel) {
			return fmt.Errorf("webhook[%d].accessLevel '%s' is not valid, expected empty or one of [%s]", index, hook.AccessLevel, strings.Join(ValidWebhookAccessLevels(), ", "))
		}

		if hook.DisplayMode != "" && !WebhookDisplayModeIsValid(hook.DisplayMode) {
			return fmt.Errorf("webhook[%d].displayMode '%s' is not valid, expected empty or one of [%s]", index, hook.DisplayMode, strings.Join(ValidWebhookDisplayModes(), ", "))
		}

		if len(hook.Payload) > MaxWebhookPayloadCount {
			return fmt.Errorf("webhook[%d].payload item count is too large, expected <=%d", index, MaxWebhookPayloadCount)
		}

		if len(hook.PlainTextInput) > MaxWebhookPlainTextInputCount {
			return fmt.Errorf("webhook[%d].plainTextInput item count is too large, expected <=%d", index, MaxWebhookPlainTextInputCount)
		}

		if len(hook.CheckboxInput) > MaxWebhookCheckboxInputCount {
			return fmt.Errorf("webhook[%d].checkboxInput item count is too large, expected <=%d", index, MaxWebhookCheckboxInputCount)
		}

		inputIDs := make(map[string]struct{})

		for inputIndex, input := range hook.PlainTextInput {
			if input == nil {
				return fmt.Errorf("webhook[%d].plainTextInput[%d] is nil", index, inputIndex)
			}

			if input.ID == "" {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].id is required", index, inputIndex)
			}

			if _, ok := inputIDs[input.ID]; ok {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].id must be unique among all inputs", index, inputIndex)
			}

			inputIDs[input.ID] = struct{}{}

			if len(input.ID) > MaxWebhookInputIDLength {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].id is too long, expected <=%d", index, inputIndex, MaxWebhookInputIDLength)
			}

			if strings.TrimSpace(input.Description) == "" {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].description is required", index, inputIndex)
			}

			if len(input.Description) > MaxWebhookInputDescriptionLength {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].description is too long, expected <=%d", index, inputIndex, MaxWebhookInputDescriptionLength)
			}

			if input.MinLength < 0 {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].minLength must be >=0", index, inputIndex)
			}

			if input.MinLength > MaxWebhookInputTextLength {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].minLength must be <=%d", index, inputIndex, MaxWebhookInputTextLength)
			}

			if input.MaxLength < 0 {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].maxLength must be >=0", index, inputIndex)
			}

			if input.MaxLength > MaxWebhookInputTextLength {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].maxLength must be <=%d", index, inputIndex, MaxWebhookInputTextLength)
			}

			if input.MaxLength < input.MinLength {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].maxLength cannot be smaller than minLength", index, inputIndex)
			}

			if len(input.InitialValue) > input.MaxLength {
				return fmt.Errorf("webhook[%d].plainTextInput[%d].initialValue cannot be longer than maxLength", index, inputIndex)
			}
		}

		for inputIndex, input := range hook.CheckboxInput {
			if input == nil {
				return fmt.Errorf("webhook[%d].checkboxInput[%d] is nil", index, inputIndex)
			}

			if input.ID == "" {
				return fmt.Errorf("webhook[%d].checkboxInput[%d].id is required", index, inputIndex)
			}

			if _, ok := inputIDs[input.ID]; ok {
				return fmt.Errorf("webhook[%d].checkboxInput[%d].id must be unique among all inputs", index, inputIndex)
			}

			inputIDs[input.ID] = struct{}{}

			if len(input.ID) > MaxWebhookInputIDLength {
				return fmt.Errorf("webhook[%d].checkboxInput[%d].id is too long, expected <=%d", index, inputIndex, MaxWebhookInputIDLength)
			}

			if strings.TrimSpace(input.Label) == "" {
				return fmt.Errorf("webhook[%d].checkboxInput[%d].label is required", index, inputIndex)
			}

			if len(input.Label) > MaxWebhookInputLabelLength {
				return fmt.Errorf("webhook[%d].checkboxInput[%d].label is too long, expected <=%d", index, inputIndex, MaxWebhookInputLabelLength)
			}

			if len(input.Options) == 0 {
				return fmt.Errorf("webhook[%d].checkboxInput[%d].options must have at least one option", index, inputIndex)
			}

			if len(input.Options) > MaxWebhookCheckboxOptionCount {
				return fmt.Errorf("webhook[%d].checkboxInput[%d].options item count is too large, expected <=%d", index, inputIndex, MaxWebhookCheckboxOptionCount)
			}

			values := make(map[string]struct{})

			for optionIndex, option := range input.Options {
				if option == nil {
					return fmt.Errorf("webhook[%d].checkboxInput[%d].options[%d] is nil", index, inputIndex, optionIndex)
				}

				if option.Value == "" {
					return fmt.Errorf("webhook[%d].checkboxInput[%d].options[%d].value is required", index, inputIndex, optionIndex)
				}

				if len(option.Value) > MaxCheckboxOptionValueLength {
					return fmt.Errorf("webhook[%d].checkboxInput[%d].options[%d].value is too long, expected <=%d", index, inputIndex, optionIndex, MaxCheckboxOptionValueLength)
				}

				if _, ok := values[option.Value]; ok {
					return fmt.Errorf("webhook[%d].checkboxInput[%d].options[%d].value must be unique", index, inputIndex, optionIndex)
				}

				values[option.Value] = struct{}{}

				if strings.TrimSpace(option.Text) == "" {
					return fmt.Errorf("webhook[%d].checkboxInput[%d].options[%d].text is required", index, inputIndex, optionIndex)
				}

				if len(option.Text) > MaxWebhookCheckboxOptionTextLength {
					return fmt.Errorf("webhook[%d].checkboxInput[%d].options[%d].text is too long, expected <=%d", index, inputIndex, optionIndex, MaxWebhookCheckboxOptionTextLength)
				}
			}
		}
	}

	// After-click settings are validated last, since they may refer to any webhook in the alert.
	for index, hook := range a.Webhooks {
		if err := hook.AfterClick.validate(fmt.Sprintf("webhook[%d].afterClick", index), webhookIDs); err != nil {
			return err
		}
	}

	return nil
}

// IsSlackEmailMention reports whether s is a valid email mention, such as <@jane@example.com> (see
// [SlackEmailMentionRegex] and [MaxMentionEmailLength]).
func IsSlackEmailMention(s string) bool {
	m := SlackEmailMentionRegex.FindStringSubmatch(s)

	return m != nil && len(m[1]) <= MaxMentionEmailLength
}

// ValidateEscalation validates all escalation points in the alert.
// It checks that the escalation count is within limits, delays are properly spaced,
// severities are valid for escalation, and Slack mentions and channels are valid.
func (a *Alert) ValidateEscalation() error {
	if a.Escalation == nil {
		return nil
	}

	if len(a.Escalation) > MaxEscalationCount {
		return fmt.Errorf("too many escalation points, expected <=%d", MaxEscalationCount)
	}

	previousDelay := 0

	for index, e := range a.Escalation {
		if e == nil {
			return fmt.Errorf("escalation[%d] is nil", index)
		}

		if e.DelaySeconds < MinEscalationDelaySeconds {
			return fmt.Errorf("escalation[%d].delaySeconds '%d' is too low, expected value >=%d", index, e.DelaySeconds, MinEscalationDelaySeconds)
		}

		if previousDelay > 0 && e.DelaySeconds-previousDelay < MinEscalationDelayDiffSeconds {
			return fmt.Errorf("escalation[%d].delaySeconds '%d' is too small compared to previous escalation, expected diff >=%d", index, e.DelaySeconds, MinEscalationDelayDiffSeconds)
		}

		previousDelay = e.DelaySeconds

		if e.Severity != AlertPanic && e.Severity != AlertError && e.Severity != AlertWarning {
			return fmt.Errorf("escalation[%d].severity '%s' is not valid, expected one of [panic, error, warning]", index, e.Severity)
		}

		if len(e.SlackMentions) > MaxEscalationSlackMentionCount {
			return fmt.Errorf("escalation[%d].slackMentions item count is too large, expected <=%d", index, MaxEscalationSlackMentionCount)
		}

		for j, mention := range e.SlackMentions {
			if !SlackMentionRegex.MatchString(mention) && !IsSlackEmailMention(mention) && !SlackHandleMentionRegex.MatchString(mention) {
				return fmt.Errorf("escalation[%d].slackMentions[%d] is not valid", index, j)
			}
		}

		if e.MoveToChannel != "" {
			if !SlackChannelIDOrNameRegex.MatchString(e.MoveToChannel) {
				return fmt.Errorf("escalation[%d].moveToChannel is not valid", index)
			}
		}
	}

	return nil
}

func shortenAlertTextIfNeeded(text string) string {
	if utf8.RuneCountInString(text) <= MaxTextLength {
		return text
	}

	endsWithCodeBlock := strings.HasSuffix(text, "```")

	if endsWithCodeBlock {
		return strings.TrimSpace(truncateString(text, MaxTextLength-6)) + "...```"
	}

	return strings.TrimSpace(truncateString(text, MaxTextLength-3)) + "..."
}

// truncateStringIfNeeded truncates s to maxLen runes if it exceeds that limit, appending "...".
// Trailing whitespace is trimmed from the truncated portion before appending.
// If s is within maxLen runes, it is returned unchanged.
func truncateStringIfNeeded(s string, maxLen int) string {
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}

	return strings.TrimSpace(truncateString(s, maxLen-3)) + "..."
}

// truncateString truncates a string to maxRunes runes, safely handling multi-byte UTF-8 characters.
func truncateString(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}

	runes := []rune(s)

	return string(runes[:maxRunes])
}

// isValidASCII returns true if the string contains only printable ASCII characters (0x20-0x7E).
func isValidASCII(s string) bool {
	for i := range len(s) {
		if s[i] < 0x20 || s[i] > 0x7E {
			return false
		}
	}
	return true
}

func hash(input ...string) string {
	h := sha256.New()

	delimiter := []byte{0}

	for _, s := range input {
		h.Write([]byte(s))
		h.Write(delimiter)
	}

	bs := h.Sum(nil)

	return base64.URLEncoding.EncodeToString(bs)
}
