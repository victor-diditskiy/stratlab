package types

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestT63OrderRef(t *testing.T) {
	identityID := uuid.New()

	t.Run("E-only does not fabricate O", func(t *testing.T) {
		ref, err := NewOrderRef("00123", identityID, "", "E-42")
		require.NoError(t, err)
		require.Equal(t, identityID, ref.IdentityID)
		require.Empty(t, ref.OrderID)
		require.Equal(t, "E-42", ref.ExecID)
		require.False(t, ref.HasOrderID())
		require.True(t, ref.HasExecID())
	})

	t.Run("equal O and E remain separate fields", func(t *testing.T) {
		ref, err := NewOrderRef("AbC", identityID, "same", "same")
		require.NoError(t, err)
		require.Equal(t, "same", ref.OrderID)
		require.Equal(t, "same", ref.ExecID)
		require.True(t, ref.HasOrderID())
		require.True(t, ref.HasExecID())
	})

	t.Run("account is validated without coercion", func(t *testing.T) {
		ref, err := NewOrderRef("A B", identityID, "O-1", "")
		require.ErrorIs(t, err, ErrInvalidScope)
		require.Equal(t, OrderRef{}, ref)
	})

	t.Run("local identity is required and never derived from broker IDs", func(t *testing.T) {
		ref, err := NewOrderRef("A", uuid.Nil, "550e8400-e29b-41d4-a716-446655440000", "E-1")
		require.ErrorIs(t, err, ErrInvalidIdentity)
		require.Equal(t, OrderRef{}, ref)
	})
}
