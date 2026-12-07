package types_test

import (
	"context"
	"testing"

	"github.com/slackmgr/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecipientResolverFunc(t *testing.T) {
	t.Parallel()

	alert := &types.Alert{RecipientKey: "key"}
	principal := &types.Principal{ID: "client"}

	var resolver types.RecipientResolver = types.RecipientResolverFunc(func(_ context.Context, a *types.Alert, p *types.Principal) (*types.Recipient, error) {
		assert.Same(t, alert, a)
		assert.Same(t, principal, p)

		return &types.Recipient{Email: "someone@example.com"}, nil
	})

	recipient, err := resolver.ResolveRecipient(t.Context(), alert, principal)
	require.NoError(t, err)
	assert.Equal(t, "someone@example.com", recipient.Email)
}

func TestRecipientValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		recipient *types.Recipient
		wantErr   string
	}{
		{name: "user ID", recipient: &types.Recipient{UserID: "U0123456789"}},
		{name: "email", recipient: &types.Recipient{Email: "someone@example.com"}},
		{name: "nil", recipient: nil, wantErr: "recipient is nil"},
		{name: "empty", recipient: &types.Recipient{}, wantErr: "neither user ID nor email"},
		{name: "whitespace only", recipient: &types.Recipient{UserID: " ", Email: "\t"}, wantErr: "neither user ID nor email"},
		{name: "both", recipient: &types.Recipient{UserID: "U0123456789", Email: "someone@example.com"}, wantErr: "both user ID and email"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.recipient.Validate()
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}

			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
