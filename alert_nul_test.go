package types_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/slackmgr/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAlert_RemoveNULCharacters(t *testing.T) {
	t.Parallel()

	t.Run("nil alert does not panic", func(t *testing.T) {
		t.Parallel()

		var a *types.Alert

		a.RemoveNULCharacters()
	})

	t.Run("removes NUL characters from every string", func(t *testing.T) {
		t.Parallel()

		a := &types.Alert{
			CorrelationID:        "corr\x00id",
			Header:               "head\x00er",
			Text:                 "\x00te\x00xt\x00",
			SlackChannelID:       "C123\x00",
			Severity:             types.AlertSeverity("err\x00or"),
			Fields:               []*types.Field{nil, {Title: "ti\x00tle", Value: "va\x00lue"}},
			Escalation:           []*types.Escalation{{SlackMentions: []string{"<!here>\x00"}, MoveToChannel: "C9\x00"}},
			IgnoreIfTextContains: []string{"no\x00ise"},
			Webhooks: []*types.Webhook{{
				ID:             "hook\x00",
				Payload:        map[string]any{"k\x00ey": "va\x00l", "nested": map[string]any{"list": []any{"a\x00", 1.5, true, nil}}},
				PlainTextInput: []*types.WebhookPlainTextInput{{ID: "in\x00put"}},
			}},
			Metadata: map[string]any{"m": "me\x00ta", "n": 42.0},
		}

		a.RemoveNULCharacters()

		body, err := json.Marshal(a)
		require.NoError(t, err)
		assert.NotContains(t, string(body), `\u0000`)

		assert.Equal(t, "corrid", a.CorrelationID)
		assert.Equal(t, "header", a.Header)
		assert.Equal(t, "text", a.Text)
		assert.Equal(t, "C123", a.SlackChannelID)
		assert.Equal(t, types.AlertError, a.Severity)
		assert.Nil(t, a.Fields[0])
		assert.Equal(t, "title", a.Fields[1].Title)
		assert.Equal(t, "value", a.Fields[1].Value)
		assert.Equal(t, []string{"<!here>"}, a.Escalation[0].SlackMentions)
		assert.Equal(t, "C9", a.Escalation[0].MoveToChannel)
		assert.Equal(t, []string{"noise"}, a.IgnoreIfTextContains)
		assert.Equal(t, "hook", a.Webhooks[0].ID)
		assert.Equal(t, map[string]any{"key": "val", "nested": map[string]any{"list": []any{"a", 1.5, true, nil}}}, a.Webhooks[0].Payload)
		assert.Equal(t, "input", a.Webhooks[0].PlainTextInput[0].ID)
		assert.Equal(t, map[string]any{"m": "meta", "n": 42.0}, a.Metadata)
	})

	t.Run("leaves an alert without NUL characters unchanged", func(t *testing.T) {
		t.Parallel()

		a := types.NewErrorAlert()
		a.Header = "header"
		a.Text = "text"
		a.Metadata["k"] = "v"

		before, err := json.Marshal(a)
		require.NoError(t, err)

		a.RemoveNULCharacters()

		after, err := json.Marshal(a)
		require.NoError(t, err)
		assert.JSONEq(t, string(before), string(after))
	})

	t.Run("Clean removes NUL characters", func(t *testing.T) {
		t.Parallel()

		a := types.NewErrorAlert()
		a.Text = " te\x00xt "
		a.CorrelationID = "\x00 corr "

		a.Clean()

		assert.Equal(t, "text", a.Text)
		assert.Equal(t, "corr", a.CorrelationID)
		assert.False(t, strings.ContainsRune(a.Text+a.CorrelationID, 0))
	})
}
