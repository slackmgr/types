package types

// RouteMatchType is the kind of match that selected a routing rule for a route key. Rules are evaluated in this
// order of precedence: [RouteMatchEquals], [RouteMatchPrefix], [RouteMatchRegex] and [RouteMatchAll].
type RouteMatchType string

const (
	// RouteMatchEquals means that the route key equals one of the exact values of the rule.
	RouteMatchEquals RouteMatchType = "equals"

	// RouteMatchPrefix means that the route key starts with one of the prefixes of the rule.
	RouteMatchPrefix RouteMatchType = "prefix"

	// RouteMatchRegex means that the route key matches one of the regular expressions of the rule.
	RouteMatchRegex RouteMatchType = "regex"

	// RouteMatchAll means that the rule is a catch-all rule, which matches any route key. Such a rule is only
	// used when no more specific rule matches, so the route key is typically not explicitly owned by anyone.
	RouteMatchAll RouteMatchType = "matchAll"
)

// RouteMatch is the result of looking up the routing rule for a route key (GET /mappings/match in the REST API
// of the Slack Manager). It tells which rule alerts with the route key (and alert type) are routed by.
type RouteMatch struct {
	// RouteKey is the route key that was looked up, normalized (trimmed and lowercased) as used for matching.
	RouteKey string `json:"routeKey"`

	// AlertType is the alert type that was looked up, normalized (trimmed and lowercased). Empty if no alert
	// type was given.
	AlertType string `json:"alertType"`

	// Matched is true if a routing rule matches the route key and alert type.
	Matched bool `json:"matched"`

	// MatchType is the kind of match that selected [RouteMatch.Rule]. Empty when [RouteMatch.Matched] is false.
	MatchType RouteMatchType `json:"matchType,omitempty"`

	// Pattern is the value of the rule that matched the route key: the exact value ([RouteMatchEquals]), the
	// prefix ([RouteMatchPrefix]) or the regular expression ([RouteMatchRegex]), as listed in the rule's equals,
	// hasPrefix or matchesRegex (normalized as by the Slack Manager: exact values and prefixes in lower case,
	// regular expressions with the (?i) flag). When several values of the rule match, it is the first one in
	// the rule's list. Empty for [RouteMatchAll], and when [RouteMatch.Matched] is false.
	Pattern string `json:"pattern,omitempty"`

	// Rule is the matching routing rule. Nil when [RouteMatch.Matched] is false.
	Rule *RouteMatchRule `json:"rule,omitempty"`
}

// RouteMatchRule is the routing rule of a [RouteMatch].
type RouteMatchRule struct {
	// Name is the unique name of the rule.
	Name string `json:"name"`

	// Description is the optional, human-readable description of the rule.
	Description string `json:"description,omitempty"`

	// Owner is the optional owner of the rule, typically a team. It is free text, set in the routing rule
	// configuration. Empty when the rule has no owner, which callers should treat as "no known owner".
	Owner string `json:"owner,omitempty"`

	// AlertType is the alert type that the rule is restricted to. Empty if the rule applies to all alert types.
	AlertType string `json:"alertType,omitempty"`

	// Channel is the ID of the Slack channel that matching alerts are routed to.
	Channel string `json:"channel"`

	// ChannelName is the name of the Slack channel, if known. Empty when the name is not available, for example
	// when the Slack Manager is not a member of the channel.
	ChannelName string `json:"channelName,omitempty"`
}
