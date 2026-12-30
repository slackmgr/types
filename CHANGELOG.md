# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.27.0] - 2026-12-30

### Added
- `RouteResolutionRoute.Domain`: the optional domain of a route (free text), returned by `GET /routes/match`

## [0.26.0] - 2026-12-29

### Removed
- **Breaking:** everything about the database moved to `github.com/slackmgr/core` v0.49.0. Alert clients (users of `Alert`, `Webhook` etc.) are not affected, and need no changes. Host applications must upgrade `core` together with this version, see the [migration guide](https://github.com/slackmgr/core/blob/main/CHANGELOG.md):
  - `DB` is now `manager.DB`
  - `Issue`, `MoveMapping`, `ChannelProcessingState`, `InMemoryDB` and all `Insights*` types, constants and errors are now in the `storage` package, with the same names

## [0.25.0] - 2026-12-28

### Changed
- `DB`: document the requirements for consistency, uniqueness and atomicity, and that `MoveIssue` creates an issue that is not stored in the source channel
- `InMemoryDB.MoveIssue` creates the issue if it does not exist (previously it did nothing), and returns an error if the issue channel is not the target channel

### Removed
- **Breaking:** the `dbtests` package. PostgreSQL is the only remaining database plugin, and the tests are now part of it (v0.11.0). Upgrade `github.com/slackmgr/plugins/postgres` to v0.11.0 or later together with this version, since `go mod tidy` may otherwise fail to find the package

## [0.24.0] - 2026-12-23

### Added
- `RouteResolution`, `RouteResolutionRoute` and `RouteKeyMatchType`: the result of looking up a route key with `GET /routes/match`, for a Slack Manager configured with routes. `RouteMatch` (`GET /mappings/match`) is unchanged
- `DefaultChannelType` (`default`): the channel entry of a route used for alert types without an entry of their own

## [0.23.0] - 2026-12-22

### Changed
- **Breaking:** `Alert.Validate` and `Alert.ValidateWebhooks` reject webhook inputs that Slack cannot show in the confirmation dialog: `WebhookPlainTextInput.Description`, `WebhookCheckboxInput.Label` and `WebhookCheckboxOption.Text` are required (not empty or only whitespace), and `WebhookCheckboxInput.Options` must have at least one option
- **Breaking:** `Alert.ValidateLink` only accepts `http` and `https` URLs with a host, without whitespace, `<` and `>`, of at most `MaxLinkLength` (3000) characters. A link with `<!channel>` notified the channel in Slack
- **Breaking:** `Alert.ValidateFields` rejects nil fields, which made the Slack Manager panic

### Fixed
- The `Webhook.ConfirmationText` comment no longer says that the default header references the webhook URL

## [0.22.1] - 2026-12-17

### Changed
- Documented that `channel.stats` insights events (`InsightsEventChannelStats`) of direct messages carry the recipient as actor (`ActorID`, `ActorName`), and the recipient name as `Detail`

## [0.22.0] - 2026-12-16

### Added
- `Alert.Handoff` (`handoff`) and the `Handoff` type: optional settings for the handoff of issues in direct messages to the channel of their route key and alert type. `buttonText` overrides the default button text (max `MaxHandoffButtonTextLength` characters), and `disabled` turns the handoff off. Cleaned and validated by `Alert.Clean` and `Alert.Validate` (`Alert.ValidateHandoff`)
- `InsightsReasonHandoff`: reason of `issue.moved` events for issues handed off from a direct message

## [0.21.0] - 2026-12-11

### Added
- `Alert.RemoveNULCharacters`: removes NUL characters (U+0000) from every string in the alert, including `metadata`, webhook payloads and map keys
- Insights reason `InsightsReasonCorruptMoveMapping` (`corrupt_move_mapping`) for `InsightsEventAlertDropped`: the move mapping for the alert could not be read from the database

### Changed
- `Alert.Clean` removes NUL characters. PostgreSQL cannot store them in text or JSONB, so an alert with one could never be saved

## [0.20.0] - 2026-12-09

### Added
- Insights event type `InsightsEventChannelRateLimit` (`channel.rate_limit`): the alert rate limit of a channel over one minute, recorded by the API server, with the value keys `InsightsValueRateLimitTokensMin` (`rate_limit_tokens_min`, lowest number of tokens left in the bucket), `InsightsValueRateLimitBurst` (`rate_limit_burst`, bucket size) and `InsightsValueRateLimitDenied` (`rate_limit_denied`, rate limited checks)

## [0.19.0] - 2026-12-08

### Added
- Mention helpers: `UserMention`, `EmailMention`, `UserGroupMention`, `HandleMention`, `MentionHere` and `MentionChannel`
- User group mentions in escalations: `Escalation.SlackMentions` accepts `<!subteam^S0123456789>`, and handles (`@oncall`, at most `MaxMentionHandleLength`, 80, characters, `SlackHandleMentionRegex`), which the API translates to a user group mention when a user group has the handle
- Email mentions in escalations: `Escalation.SlackMentions` accepts `<@jane@example.com>` (email address at most `MaxMentionEmailLength`, 254, characters), which the API translates to a user mention. New `SlackEmailMentionRegex` and `IsSlackEmailMention`
- Slack mention rules documented on the `Alert` fields (`Text` lists the supported forms and muting; other fields note that mentions notify no one) and in the README

## [0.18.0] - 2026-12-07

### Added
- `Alert.RecipientKey` (`recipientKey`): optional key that routes the alert to a single Slack user (as a direct message), resolved by the pluggable `RecipientResolver`. Ignored when `SlackChannelID` is set; takes precedence over `RouteKey`, which is the fallback when the resolver finds no recipient. Trimmed by `Clean`, at most `MaxRecipientKeyLength` (1000) characters (`ValidateRecipientKey`)
- `RecipientResolver` (and `RecipientResolverFunc`) and `Recipient` (with `Validate`): resolve a recipient key to a Slack user ID or email

## [0.17.0] - 2026-12-02

### Added
- `RouteMatch.Pattern` (`pattern`): the exact value, prefix or regular expression of the rule that matched the route key. Empty for catch-all matches

## [0.16.0] - 2026-12-02

### Added
- `RouteMatch`, `RouteMatchRule` and `RouteMatchType` (`RouteMatchEquals`, `RouteMatchPrefix`, `RouteMatchRegex`, `RouteMatchAll`): the result of looking up the routing rule for a route key (`GET /mappings/match` in the REST API), including the optional rule owner

## [0.15.0] - 2026-11-24

### Added
- `ChannelAuthorizer` (and `ChannelAuthorizerFunc`): optional extension of `Authorizer` that decides whether a principal may send alerts to a Slack channel

## [0.14.0] - 2026-11-24

### Added
- Authentication and authorization types for the REST API: `Principal` (with `HasScope`), the `Authenticator` and `Authorizer` interfaces (and `AuthenticatorFunc`, `AuthorizerFunc`), `ChainAuthenticators`, the errors `ErrNoCredentials`, `ErrInvalidCredentials` and `ErrForbidden`, and the scopes `ScopeAlertsWrite`, `ScopeAlertsTest`, `ScopeConfigRead` and `ScopeAll` (`KnownScopes`, `IsKnownScope`)

## [0.13.0] - 2026-11-15

### Changed
- `Alert` and its nested types (`Field`, `Escalation`, `Webhook`, `WebhookPlainTextInput`, `WebhookCheckboxInput`, `WebhookCheckboxOption`, `WebhookAfterClick`) omit zero-valued fields from JSON (`omitzero`). Decoding is unchanged: a missing field is the zero value, as before, so old and new JSON are compatible in both directions. Clients no longer send empty strings for unset enum fields such as `severity` or `buttonStyle`
- Lint checks the format strings of `types.Logger` methods (`Debugf`, `Infof`, `Errorf`) like `fmt.Printf`

## [0.12.0] - 2026-11-06

### Added
- `InsightsEventAlertFireAndForget` (`alert.fire_and_forget`): alert outcome for a fire-and-forget notification (an alert with follow-up disabled, including every new info alert). It replaces `alert.new_issue`, `issue.created` and `issue.archived` for such alerts

### Changed
- Documented that issues are always issues with follow-up: fire-and-forget notifications are not issues, never produce issue events, and are never counted as open, alerting, resolved or archived (`InsightsValueOpen` and the other channel stats values, `ChannelProcessingState.OpenIssues`, `Alert.IssueFollowUpEnabled`)
- `InsightsReasonFollowUpDisabled` is documented as a repeated alert for a recent fire-and-forget notification

### Deprecated
- `InsightsReasonFireAndForget`: fire-and-forget notifications are no longer archived with an `issue.archived` event. The reason only appears in events recorded by older versions

## [0.11.0] - 2026-11-05

### Added
- `Alert.Client` (`json:"client,omitempty"`): optional, free-form identifier of the client (monitoring tool or integration) that produced the alert. Used only for grouping, filtering and reporting (insights and dashboards), never for routing or Slack rendering. Trimmed and truncated at `MaxClientLength` (100) characters by `Clean()`
- `Alert.EffectiveClient()`: the trimmed `Client`, else the trimmed `Username`, else `UnknownClient` (`"unknown"`). The `Username` fallback is permanent, supported behaviour
- Constants `MaxClientLength`, `UnknownClient` and `InsightsMaxClientLen`
- `InsightsEvent.Client` (the effective client of the alert or issue), truncated to `InsightsMaxClientLen` characters by `Normalize`
- `InsightsDimensionClient`, `InsightsFilter.Clients` (at most `MaxInsightsFilterValues` values) and `InsightsGroupKey.Client`
- `dbtests`: the DB suite checks that `Alert.Client` round-trips through issues, and the insights suite covers the client field, filter and dimension

## [0.10.2] - 2026-11-04

### Changed
- Documented that `alert.rejected` and `alert.filtered` insights events carry a channel value that is not a channel ID in `Detail`, with an empty `ChannelID`

## [0.10.1] - 2026-11-03

### Changed
- Documented that `WebhookPlainTextInput.MinLength` 0 makes the input optional
- Fixed the `WebhookPlainTextInput.Description` doc: it is the input's label, not its placeholder

## [0.10.0] - 2026-11-03

### Added
- `WebhookResult` and `WebhookResponse`: optional feedback from a synchronous webhook receiver, wrapped in the `slackManagerResult` key (`WebhookResultKey`). Contains an optional `Message` for the clicking user (max 1000 chars) and an optional `AfterClick` that overrides `Webhook.AfterClick` for the click (ignored when the request was rejected). Acceptance is signalled by the response itself (e.g. HTTP 2xx/4xx), not by the body. `Clean()` applies defaults, `Validate()` checks the result
- Constants `WebhookResultKey`, `MaxWebhookResultMessageLength`

## [0.9.0] - 2026-11-03

### Added
- `Webhook.AfterClick` (`WebhookAfterClick`): optional post-click state for a webhook button, applied by Slack Manager once the webhook is delivered and cleared by the next alert or after `ResetAfterSeconds` (default 300, max 86400). It can hide the clicked button, all webhook buttons or listed webhooks (`HideButtons`, `HideWebhookIDs`), and show a `StatusText` (max 200 chars). Validated by `Alert.Validate`, defaults applied by `Alert.Clean`
- `WebhookHideButtons` enum (`none`, `clicked`, `all`) with `WebhookHideButtonsIsValid` and `ValidWebhookHideButtons`
- Constants `MaxWebhookAfterClickStatusTextLength`, `DefaultWebhookAfterClickResetSeconds`, `MaxWebhookAfterClickResetSeconds`

## [0.8.0] - 2026-10-21

### Added
- Insights: `InsightsEvent` with documented event types (`InsightsEvent*`), reasons (`InsightsReason*`) and value keys (`InsightsValue*`), and `InsightsEvent.Normalize`
- Optional insights interfaces, discovered by type assertion on a `DB`: `InsightsSink` and `InsightsSinkProvider` (recording), `InsightsReader` and `InsightsReaderProvider` (reading). `DB` is unchanged
- Insights query types `InsightsFilter`, `InsightsGrouping`, `InsightsCountQuery`, `InsightsStatsQuery`, `InsightsListQuery` with `Validate()` and shared limits, result types `InsightsCountRow`, `InsightsStatsRow`, `InsightsEventPage`, and enums `InsightsDimension` and `InsightsAggregate`
- `ErrInsightsNotSupported`, and `ErrInsightsTooManyRows` for count and stats queries without an explicit limit that match more than `MaxInsightsRows` groups (instead of a silently truncated result)
- `dbtests.RunAllInsightsTests` and individual insights compliance tests

## [0.7.1] - 2026-10-21

### Changed
- CI and code scanning workflows read the Go version (major.minor) from `go.mod` and install the latest patch release (`check-latest: true`), so all jobs, including both govulncheck runs, use the same Go version
- Update GitHub Actions to latest versions in code scanning (`actions/checkout` v7.0.1, `actions/setup-go` v7.0.0, `github/codeql-action` v4.39.0)
- CLAUDE.md: Go version updated to 1.26

## [0.7.0] - 2026-10-20

### Added
- `Alert.DeletionDelaySeconds` (deprecated, JSON `deletionDelaySeconds`, omitted when zero): legacy alias for `ArchivingDelaySeconds`, accepted for compatibility with older clients. Only honoured by the core manager when legacy features are enabled. `Clean()` clamps negative values to zero
- `WebhookCallback.Input` (deprecated, JSON `input`, omitted when empty): legacy copy of `PlainTextInput` for older webhook receivers. Only populated by the core manager when legacy features are enabled

### Changed
- Minimum Go version is now 1.26
- Bump `github.com/stretchr/testify` to v1.12.1
- Update GitHub Actions to latest versions (`actions/checkout` v7.0.1, `actions/setup-go` v7.0.0, `golangci/golangci-lint-action` v9.3.0)
- Disable the `exhaustruct_v5` linter (renamed in golangci-lint 2.15), matching the existing `exhaustruct` exclusion

## [0.6.1] - 2026-05-08

### Changed
- `Alert.ValidateWebhooks()` now rejects `Webhook.SkipConfirmationDialog: true` when `PlainTextInput` or `CheckboxInput` is non-empty (input fields are collected via the confirmation dialog, so skipping the dialog leaves nowhere to render them)

## [0.6.0] - 2026-05-08

### Added
- `Webhook.SkipConfirmationDialog` (bool, defaults to `false`): when `true`, the core manager posts the webhook without first showing a confirmation dialog. Validation rejects `SkipConfirmationDialog: true` together with `ButtonStyle: WebhookButtonStyleDanger`

## [0.5.2] - 2026-05-08

### Changed
- `Alert.ValidateWebhooks()` no longer rejects `WebhookPlainTextInput.InitialValue` when its length is shorter than `MinLength` — `MinLength` constrains the user-submitted value, not the pre-filled initial value

## [0.5.1] - 2026-05-07

### Changed
- Fix incorrect godoc on `Webhook.ConfirmationText`, `AccessLevel`, `DisplayMode`, and on `WebhookPlainTextInput`/`WebhookCheckboxInput`/`WebhookCheckboxOption` (replace ambiguous "webhook payload" wording with the correct `WebhookCallback` field references)
- `Clean()` now defaults empty `Webhook.ButtonStyle` to `WebhookButtonStyleDefault` and empty `Webhook.AccessLevel` to `WebhookAccessLevelGlobalAdmins` (previously `Clean()` normalised `"default"` to empty string for `ButtonStyle`)
- `WebhookButtonStyleDefault` is now an exported constant and accepted as a valid style
- Clarify that `WebhookAccessLevelChannelAdmins`/`ChannelMembers` include higher access levels

## [0.5.0] - 2026-05-06

### Changed
- `WebhookCallback.Input` renamed to `PlainTextInput`; JSON tag changed from `"input"` to `"plainTextInput"` (**breaking** — consumers must update field references and any JSON deserialization)
- Fix incorrect and incomplete godoc comments on `Alert` fields: `CorrelationID` hash order, `HeaderWhenResolved`/`TextWhenResolved` state description, `IssueFollowUpEnabled` fire-and-forget behavior, `AutoResolveAsInconclusive` conditions, `NotificationDelaySeconds` dependency on `IssueFollowUpEnabled`, `IgnoreIfTextContains` case-sensitivity and field scope, `Webhook.Payload`/`PlainTextInput`/`CheckboxInput`
- Add struct-level and field-level godoc to `WebhookCallback`

## [0.4.1] - 2026-04-14

### Changed
- Refactor `Clean()`: extract `truncateStringIfNeeded` helper to eliminate repetition
- `Clean()` now normalises severity aliases `"resolve"`, `"recovered"`, and `"recover"` to `AlertResolved`

## [0.4.0] - 2026-02-26

### Changed
- `Metrics` interface: replace `Add`, `Inc`, `Set` with type-prefixed `CounterAdd`, `CounterInc`, `GaugeSet`; add `GaugeAdd` for atomic gauge adjustments (breaking — consumers must update call sites)

## [0.3.1] - 2026-02-20

### Added
- `InMemoryDB`: in-memory implementation of the `DB` interface for test use, modelled after `InMemoryFifoQueue`

### Changed
- Update README

### Fixed
- `dbtests.TestMoveIssue`: reset DB state before running to avoid interference from prior tests
- `dbtests.TestConcurrentSaveIssue`: copy issue per goroutine to eliminate data race under `-race`

## [0.3.0] - 2026-02-19

### Changed
- Rename repository from `slack-manager-common` to `types`: update module path to `github.com/slackmgr/types`, all import paths, README badges/links, and CHANGELOG comparison links
- Rename Go package from `common` to `types`: consumers must update `common.Xxx` references to `types.Xxx` (**breaking**)
- Update README usage example to use `types.` package prefix

## [0.2.2] - 2026-02-19

### Changed
- Migrate GitHub organisation from `peteraglen` to `slackmgr`: update module path to `github.com/slackmgr/slack-manager-common`, all import paths, README badges/links, and CHANGELOG comparison links
- Add tagging, release, and git conventions to CLAUDE.md

## [0.2.1] - 2026-02-18

### Added
- Concurrency control in CI: cancel outdated workflow runs when new commits are pushed to the same ref

### Changed
- Standardize on `google/uuid`, remove `ksuid` dependency
- Expand dbtests with comprehensive test coverage
- Clarify in README when to use this library directly
- Update README license section
- Reduce CI test output verbosity: remove `-v` flag, show per-package coverage instead of per-function
- Simplify CI to test only Go 1.25
- Pin all GitHub Actions to specific versions

### Fixed
- Fix lint issues flagged by golangci-lint
- Fix golangci-lint v2 incompatibility (`--out-format` flag removed, output format configured in `.golangci.yaml`)

## [0.2.0] - 2026-02-18

### Added
- Comprehensive README with installation, usage examples, and API documentation
- MIT License for open source distribution
- Package-level documentation in doc.go for godoc/pkg.go.dev
- GitHub Actions CI workflow (testing, linting, security scanning)
- Badges in README (pkg.go.dev, Go Report Card, license, CI status)

### Changed
- Repository prepared for public open source release

## [0.1.4] - (Previous Release)

See git history for changes in v0.1.4 and earlier versions.

[Unreleased]: https://github.com/slackmgr/types/compare/v0.27.0...HEAD
[0.27.0]: https://github.com/slackmgr/types/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/slackmgr/types/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/slackmgr/types/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/slackmgr/types/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/slackmgr/types/compare/v0.22.1...v0.23.0
[0.22.1]: https://github.com/slackmgr/types/compare/v0.22.0...v0.22.1
[0.22.0]: https://github.com/slackmgr/types/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/slackmgr/types/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/slackmgr/types/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/slackmgr/types/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/slackmgr/types/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/slackmgr/types/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/slackmgr/types/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/slackmgr/types/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/slackmgr/types/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/slackmgr/types/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/slackmgr/types/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/slackmgr/types/compare/v0.10.2...v0.11.0
[0.10.2]: https://github.com/slackmgr/types/compare/v0.10.1...v0.10.2
[0.10.1]: https://github.com/slackmgr/types/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/slackmgr/types/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/slackmgr/types/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/slackmgr/types/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/slackmgr/types/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/slackmgr/types/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/slackmgr/types/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/slackmgr/types/compare/v0.5.2...v0.6.0
[0.5.2]: https://github.com/slackmgr/types/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/slackmgr/types/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/slackmgr/types/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/slackmgr/types/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/slackmgr/types/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/slackmgr/types/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/slackmgr/types/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/slackmgr/types/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/slackmgr/types/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/slackmgr/types/compare/v0.1.4...v0.2.0
[0.1.4]: https://github.com/slackmgr/types/releases/tag/v0.1.4
