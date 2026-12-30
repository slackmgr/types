package types_test

import (
	"encoding/json"
	"testing"

	"github.com/slackmgr/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouteResolution_JSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		resolution *types.RouteResolution
		want       string
	}{
		{
			name: "all fields",
			resolution: &types.RouteResolution{
				RouteKey:    "payments-api",
				AlertType:   "security",
				Route:       &types.RouteResolutionRoute{Name: "PAY", Description: "Payments", Owner: "team-payments", Domain: "Commerce"},
				MatchType:   types.RouteKeyMatchPrefix,
				Key:         "payments",
				ChannelType: "security",
				Channel:     "C1234567890",
				ChannelName: "payments-security",
			},
			want: `{"routeKey":"payments-api","alertType":"security","route":{"name":"PAY","description":"Payments","owner":"team-payments","domain":"Commerce"},` +
				`"matchType":"prefix","key":"payments","fallback":false,"channelType":"security","channel":"C1234567890","channelName":"payments-security"}`,
		},
		{
			name: "no matching route",
			resolution: &types.RouteResolution{
				RouteKey:    "unknown",
				Fallback:    true,
				ChannelType: types.DefaultChannelType,
				Channel:     "C1234567890",
			},
			want: `{"routeKey":"unknown","alertType":"","fallback":true,"channelType":"default","channel":"C1234567890"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(tt.resolution)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(data))

			decoded := &types.RouteResolution{}
			require.NoError(t, json.Unmarshal(data, decoded))
			assert.Equal(t, tt.resolution, decoded)
		})
	}
}

func TestRouteKeyMatchType_Values(t *testing.T) {
	t.Parallel()

	assert.Equal(t, types.RouteKeyMatchExact, types.RouteKeyMatchType("exact"))
	assert.Equal(t, types.RouteKeyMatchPrefix, types.RouteKeyMatchType("prefix"))
	assert.Equal(t, types.RouteKeyMatchWildcard, types.RouteKeyMatchType("wildcard"))
}
