package position

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func TestT58RecoveryPreservesOrderFillPresence(t *testing.T) {
	segment := &bookSegment{robotID: "robot"}
	position := &store.FinamPosition{ID: "position"}
	side := "BUY"
	ref := types.OrderRef{AccountID: "account", OrderID: "order", ExecID: "exec"}

	absent := store.KnownOrder{
		Ref: ref, Side: &side,
		Payload: &store.FinamOrder{OrderID: "order", ExecID: "exec", Side: side, Quantity: decimal.NewFromInt(2), FilledQuantity: decimal.Zero},
	}
	projected := segment.knownOrderToBrokerOrder(position, absent)
	require.False(t, projected.FilledQuantity.Present, "default payload zero is not broker evidence")
	require.True(t, projected.FilledQuantity.Value.IsZero())

	explicitZero := absent
	explicitZero.ObservedFilledQuantity = types.OptionalDecimal{Value: decimal.Zero, Present: true}
	explicitZero.Payload = &store.FinamOrder{OrderID: "order", ExecID: "exec", Side: side, Quantity: decimal.NewFromInt(2), FilledQuantity: decimal.Zero, FilledQuantityPresent: true}
	projected = segment.knownOrderToBrokerOrder(position, explicitZero)
	require.True(t, projected.FilledQuantity.Present, "explicit zero keeps observation presence")
	explicitZero.Payload = nil
	projected = segment.knownOrderToBrokerOrder(position, explicitZero)
	require.True(t, projected.FilledQuantity.Present, "early identity evidence keeps presence before materialization")

	local := segment.localOrderToBrokerOrder(position.ID, absent.Payload)
	require.False(t, local.FilledQuantity.Present)
	require.Equal(t, projected.Status, local.Status)
}

func TestT58RecoveryConfirmationComparesExactDecimal(t *testing.T) {
	segment := &bookSegment{confirmLast: make(map[string]restoreConfirmState)}
	first := decimal.RequireFromString("1.25")
	second := decimal.RequireFromString("1.75")
	require.True(t, segment.confirmChanged("position", "open", first))
	require.False(t, segment.confirmChanged("position", "open", first))
	require.True(t, segment.confirmChanged("position", "open", second), "fractional fill change must remain observable")
}
