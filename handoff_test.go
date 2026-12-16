package types_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/slackmgr/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandoff_IsDisabled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		handoff *types.Handoff
		want    bool
	}{
		{name: "nil", handoff: nil, want: false},
		{name: "empty", handoff: &types.Handoff{}, want: false},
		{name: "button text only", handoff: &types.Handoff{ButtonText: "Escalate"}, want: false},
		{name: "disabled", handoff: &types.Handoff{Disabled: true}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.handoff.IsDisabled())
		})
	}
}

func TestAlert_Clean_Handoff(t *testing.T) {
	t.Parallel()

	t.Run("nil handoff stays nil", func(t *testing.T) {
		t.Parallel()

		a := &types.Alert{Header: "a", RouteKey: "b"}
		a.Clean()
		assert.Nil(t, a.Handoff)
	})

	t.Run("button text is trimmed", func(t *testing.T) {
		t.Parallel()

		a := &types.Alert{Header: "a", RouteKey: "b", Handoff: &types.Handoff{ButtonText: "  Escalate  ", Disabled: true}}
		a.Clean()
		assert.Equal(t, "Escalate", a.Handoff.ButtonText)
		assert.True(t, a.Handoff.Disabled)
	})

	t.Run("NUL characters are removed", func(t *testing.T) {
		t.Parallel()

		a := &types.Alert{Header: "a", RouteKey: "b", Handoff: &types.Handoff{ButtonText: "Esc\x00alate"}}
		a.Clean()
		assert.Equal(t, "Escalate", a.Handoff.ButtonText)
	})
}

func TestAlert_ValidateHandoff(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		handoff *types.Handoff
		wantErr string
	}{
		{name: "nil", handoff: nil},
		{name: "empty", handoff: &types.Handoff{}},
		{name: "disabled", handoff: &types.Handoff{Disabled: true}},
		{name: "button text at max length", handoff: &types.Handoff{ButtonText: strings.Repeat("a", types.MaxHandoffButtonTextLength)}},
		{
			name:    "button text too long",
			handoff: &types.Handoff{ButtonText: strings.Repeat("a", types.MaxHandoffButtonTextLength+1)},
			wantErr: "handoff.buttonText is too long",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a := &types.Alert{Header: "a", RouteKey: "b", Severity: types.AlertError, Handoff: tt.handoff}

			err := a.ValidateHandoff()
			validateErr := a.Validate()

			if tt.wantErr == "" {
				require.NoError(t, err)
				require.NoError(t, validateErr)

				return
			}

			require.ErrorContains(t, err, tt.wantErr)
			require.ErrorContains(t, validateErr, tt.wantErr)
		})
	}
}

func TestAlert_Handoff_JSON(t *testing.T) {
	t.Parallel()

	t.Run("omitted when nil", func(t *testing.T) {
		t.Parallel()

		body, err := json.Marshal(&types.Alert{Header: "a"})
		require.NoError(t, err)
		assert.NotContains(t, string(body), "handoff")
	})

	t.Run("round trip", func(t *testing.T) {
		t.Parallel()

		var a types.Alert
		require.NoError(t, json.Unmarshal([]byte(`{"handoff":{"buttonText":"Escalate","disabled":true}}`), &a))
		require.NotNil(t, a.Handoff)
		assert.Equal(t, "Escalate", a.Handoff.ButtonText)
		assert.True(t, a.Handoff.Disabled)

		body, err := json.Marshal(&a)
		require.NoError(t, err)
		assert.Contains(t, string(body), `"handoff":{"buttonText":"Escalate","disabled":true}`)
	})
}
