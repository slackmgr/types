package types_test

import (
	"testing"

	"github.com/slackmgr/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMentionHelpers(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "<@U123>", types.UserMention(" U123 "))
	assert.Equal(t, "<@jane@example.com>", types.EmailMention("jane@example.com "))
	assert.Equal(t, "<!subteam^S123>", types.UserGroupMention("S123"))
	assert.Equal(t, "@oncall", types.HandleMention("oncall"))
	assert.Equal(t, "@oncall", types.HandleMention("@oncall"))
	assert.True(t, types.IsSlackEmailMention(types.EmailMention("jane@example.com")))
}

func TestMentionHelpers_ValidInEscalations(t *testing.T) {
	t.Parallel()

	mentions := []string{
		types.MentionHere,
		types.MentionChannel,
		types.UserMention("U0123456789"),
		types.EmailMention("jane.doe@example.com"),
		types.UserGroupMention("S0123456789"),
		types.HandleMention("oncall"),
	}

	a := &types.Alert{Header: "a", RouteKey: "b", Escalation: []*types.Escalation{{DelaySeconds: types.MinEscalationDelaySeconds, Severity: types.AlertError, SlackMentions: mentions}}}
	a.Clean()
	require.NoError(t, a.Validate())
}
