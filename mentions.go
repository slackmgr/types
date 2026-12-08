package types

import "strings"

// Slack mentions for alert texts (Alert.Text) and escalations (Escalation.SlackMentions). Mentions only notify in
// the alert text and in escalations; elsewhere they are shown as plain text.
const (
	// MentionHere notifies the active members of the channel.
	MentionHere = "<!here>"

	// MentionChannel notifies all members of the channel.
	MentionChannel = "<!channel>"
)

// UserMention returns a mention of the Slack user with the given ID, such as <@U12345678>.
func UserMention(userID string) string {
	return "<@" + strings.TrimSpace(userID) + ">"
}

// EmailMention returns a mention of the Slack user with the given email address, such as <@jane@example.com>.
// The API translates it to a user mention. If no Slack user has the address, it is posted as plain text in the
// alert text, and dropped from escalations.
func EmailMention(email string) string {
	return "<@" + strings.TrimSpace(email) + ">"
}

// UserGroupMention returns a mention of the Slack user group with the given ID, such as <!subteam^S12345678>.
func UserGroupMention(groupID string) string {
	return "<!subteam^" + strings.TrimSpace(groupID) + ">"
}

// HandleMention returns a mention by handle, such as @oncall (a leading @ in handle is optional). The API
// translates the handle of a user group to a user group mention. Other handles are posted as they are, and Slack
// resolves the handles of users.
func HandleMention(handle string) string {
	return "@" + strings.TrimPrefix(strings.TrimSpace(handle), "@")
}
