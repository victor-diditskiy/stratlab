package types

import (
	stderrors "errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestT63IdentityPrimitives(t *testing.T) {
	t.Run("account is opaque", func(t *testing.T) {
		for _, accountID := range []string{"00123", "AbC"} {
			require.NoError(t, ValidateAccountID(accountID))
		}
	})

	t.Run("account rejects empty and Unicode whitespace", func(t *testing.T) {
		for _, accountID := range []string{"", " ", "A B", "A\u00a0B", "\u2003A"} {
			err := ValidateAccountID(accountID)
			require.ErrorIs(t, err, ErrInvalidScope)
			var scopeErr *ScopeError
			require.ErrorAs(t, err, &scopeErr)
			require.Equal(t, "account_id", scopeErr.Field)
		}
	})

	t.Run("name boundaries count Unicode characters", func(t *testing.T) {
		require.ErrorIs(t, ValidateName(""), ErrInvalidScope)
		for _, length := range []int{1, 254, 255} {
			require.NoError(t, ValidateName(strings.Repeat("я", length)))
		}
		require.ErrorIs(t, ValidateName(strings.Repeat("я", 256)), ErrInvalidScope)
	})

	t.Run("name rejects only surrounding whitespace", func(t *testing.T) {
		require.NoError(t, ValidateName("robot one"))
		for _, name := range []string{" robot", "robot ", "\u00a0robot", "robot\u2003"} {
			require.ErrorIs(t, ValidateName(name), ErrInvalidScope)
		}
	})

	t.Run("wrapped typed errors preserve classification", func(t *testing.T) {
		original := &IdentityError{Kind: ErrIdentityConflict, Reason: "two broker candidates"}
		wrapped := fmt.Errorf("lookup failed: %w", original)
		require.True(t, stderrors.Is(wrapped, ErrIdentityConflict))
		var identityErr *IdentityError
		require.True(t, stderrors.As(wrapped, &identityErr))
		require.Equal(t, original.Reason, identityErr.Reason)

		legacy := fmt.Errorf("recovery failed: %w", &LegacyIdentityError{Reason: "raw ID kind is unknown"})
		require.True(t, stderrors.Is(legacy, ErrLegacyIdentityUnresolved))
		require.True(t, stderrors.Is(legacy, ErrIdentityAmbiguous))
		var legacyErr *LegacyIdentityError
		require.True(t, stderrors.As(legacy, &legacyErr))
	})

	t.Run("error vocabulary remains distinct", func(t *testing.T) {
		require.ErrorIs(t, &OwnerMismatchError{Entity: "robot"}, ErrOwnerMismatch)
		require.NotErrorIs(t, &OwnerMismatchError{Entity: "robot"}, ErrNotFound)
		require.ErrorIs(t, &ContentConflictError{Entity: "trade"}, ErrContentConflict)
		require.NotErrorIs(t, &ContentConflictError{Entity: "trade"}, ErrIdentityConflict)
	})
}
