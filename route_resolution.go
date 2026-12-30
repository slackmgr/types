package types

// DefaultChannelType is the entry in the channels of a route (or of the fallback) that is used for alert types
// without an entry of their own.
const DefaultChannelType = "default"

// RouteKeyMatchType is the kind of match between a route key and a key of a route. See [RouteResolution].
type RouteKeyMatchType string

const (
	// RouteKeyMatchExact means that the route key is identical to a key of the route.
	RouteKeyMatchExact RouteKeyMatchType = "exact"

	// RouteKeyMatchPrefix means that the route key starts with a key of the route, followed by a key separator.
	RouteKeyMatchPrefix RouteKeyMatchType = "prefix"

	// RouteKeyMatchWildcard means that the route key matches a key of the route with a wildcard (*).
	RouteKeyMatchWildcard RouteKeyMatchType = "wildcard"
)

// RouteResolution is the result of looking up a route key (GET /routes/match in the REST API of the Slack
// Manager), when the Slack Manager is configured with routes. It tells which route the route key belongs to, and
// which channel alerts with the route key and alert type are sent to. For the older routing rules format, see
// [RouteMatch].
//
// The two are independent: a route key can belong to a route that has no channel for the alert type, in which case
// [RouteResolution.Route] is set and [RouteResolution.Fallback] is true.
type RouteResolution struct {
	// RouteKey is the route key that was looked up, normalized (trimmed and lowercased) as used for matching.
	RouteKey string `json:"routeKey"`

	// AlertType is the alert type that was looked up, normalized (trimmed and lowercased). Empty if no alert
	// type was given.
	AlertType string `json:"alertType"`

	// Route is the route that the route key belongs to, regardless of the alert type. Nil if no route has a
	// matching key.
	Route *RouteResolutionRoute `json:"route,omitempty"`

	// MatchType is how the route key matched [RouteResolution.Key]. Empty when [RouteResolution.Route] is nil.
	MatchType RouteKeyMatchType `json:"matchType,omitempty"`

	// Key is the key of the route that matched the route key, in lower case. Empty when [RouteResolution.Route]
	// is nil.
	Key string `json:"key,omitempty"`

	// Fallback is true if the channel is one of the fallback channels, and false if it belongs to
	// [RouteResolution.Route].
	Fallback bool `json:"fallback"`

	// ChannelType is the entry in the channels of the route (or of the fallback) that the channel was taken from:
	// the alert type, or [DefaultChannelType].
	ChannelType string `json:"channelType"`

	// Channel is the ID of the Slack channel that alerts are sent to.
	Channel string `json:"channel"`

	// ChannelName is the name of the Slack channel, if known. Empty when the name is not available, for example
	// when the Slack Manager is not a member of the channel.
	ChannelName string `json:"channelName,omitempty"`
}

// RouteResolutionRoute is the route of a [RouteResolution].
type RouteResolutionRoute struct {
	// Name is the unique name of the route.
	Name string `json:"name"`

	// Description is the optional, human-readable description of the route.
	Description string `json:"description,omitempty"`

	// Owner is the optional owner of the route, typically a team. It is free text. Empty when the route has no
	// owner, which callers should treat as "no known owner".
	Owner string `json:"owner,omitempty"`

	// Domain is the optional domain of the route, typically the part of the organization that the owner belongs
	// to. It is free text. Empty when the route has no domain.
	Domain string `json:"domain,omitempty"`
}
