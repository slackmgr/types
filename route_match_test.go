package types_test

import (
	"encoding/json"
	"testing"

	"github.com/slackmgr/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouteMatch_JSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		match *types.RouteMatch
		want  string
	}{
		{
			name: "match with all fields",
			match: &types.RouteMatch{
				RouteKey:  "prod-payments",
				AlertType: "security",
				Matched:   true,
				MatchType: types.RouteMatchPrefix,
				Pattern:   "prod-",
				Rule: &types.RouteMatchRule{
					Name:        "payments-prod",
					Description: "Production alerts for payments",
					Owner:       "team-payments",
					AlertType:   "security",
					Channel:     "C1234567890",
					ChannelName: "payments-alerts",
				},
			},
			want: `{"routeKey":"prod-payments","alertType":"security","matched":true,"matchType":"prefix","pattern":"prod-","rule":{` +
				`"name":"payments-prod","description":"Production alerts for payments","owner":"team-payments",` +
				`"alertType":"security","channel":"C1234567890","channelName":"payments-alerts"}}`,
		},
		{
			name: "match without optional rule fields",
			match: &types.RouteMatch{
				RouteKey:  "anything",
				Matched:   true,
				MatchType: types.RouteMatchAll,
				Rule:      &types.RouteMatchRule{Name: "catch-all", Channel: "C1234567890"},
			},
			want: `{"routeKey":"anything","alertType":"","matched":true,"matchType":"matchAll","rule":{"name":"catch-all","channel":"C1234567890"}}`,
		},
		{
			name:  "no match",
			match: &types.RouteMatch{RouteKey: "unknown"},
			want:  `{"routeKey":"unknown","alertType":"","matched":false}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(tt.match)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(data))

			decoded := &types.RouteMatch{}
			require.NoError(t, json.Unmarshal(data, decoded))
			assert.Equal(t, tt.match, decoded)
		})
	}
}

func TestRouteMatchType_Values(t *testing.T) {
	t.Parallel()

	assert.Equal(t, types.RouteMatchEquals, types.RouteMatchType("equals"))
	assert.Equal(t, types.RouteMatchPrefix, types.RouteMatchType("prefix"))
	assert.Equal(t, types.RouteMatchRegex, types.RouteMatchType("regex"))
	assert.Equal(t, types.RouteMatchAll, types.RouteMatchType("matchAll"))
}
