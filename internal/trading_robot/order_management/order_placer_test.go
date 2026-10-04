package order_management

import (
	"context"
	stderrors "errors"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func TestT63ExpectedAccountPlacer(t *testing.T) {
	placer := &orderPlacer{accountID: "account-a"}

	order := placer.buildOrder(v1.Side_SIDE_BUY, "SBER@MISX", decimal.NewFromInt(1))
	require.Equal(t, "account-a", order.AccountId)

	gotOrder, gotState, err := placer.PlaceOrderWithComment(
		context.Background(), "account-b", v1.Side_SIDE_BUY, "SBER@MISX", decimal.NewFromInt(1), "r:p:BUY",
	)
	require.ErrorIs(t, err, types.ErrOwnerMismatch)
	require.Nil(t, gotOrder)
	require.Nil(t, gotState)

	_, _, err = placer.PlaceOrderWithComment(
		context.Background(), "", v1.Side_SIDE_BUY, "SBER@MISX", decimal.NewFromInt(1), "r:p:BUY",
	)
	require.True(t, stderrors.Is(err, types.ErrInvalidScope))
}

func TestT63R14PureAccountGuard(t *testing.T) {
	for _, tc := range []struct {
		name, bound, expected string
		refusal               error
	}{
		{"own", "A", "A", nil}, {"foreign", "A", "B", types.ErrOwnerMismatch},
		{"empty_expected", "A", "", types.ErrInvalidScope}, {"empty_bound", "", "A", types.ErrInvalidScope},
		{"whitespace", "A", " A", types.ErrInvalidScope}, {"invalid_bound", "A B", "A B", types.ErrInvalidScope},
	} {
		t.Run(tc.name, func(t *testing.T) {
			placer := NewOrderPlacer(nil, tc.bound)
			err := placer.ValidateAccount(tc.expected)
			if tc.refusal == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.refusal)
			order, state, err := placer.PlaceOrderWithComment(context.Background(), tc.expected, v1.Side_SIDE_BUY, "X", decimal.NewFromInt(1), "r:p:BUY")
			require.ErrorIs(t, err, tc.refusal)
			require.Nil(t, order)
			require.Nil(t, state)
		})
	}
}
