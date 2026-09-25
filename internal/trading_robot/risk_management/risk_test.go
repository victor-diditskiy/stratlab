package risk_management

import (
	"context"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

// validReq — минимальный валидный SizeRequest для дефолтного риск-слоя.
func validReq() *SizeRequest {
	return &SizeRequest{
		RobotID:   "robot-1",
		Symbol:    "SBER@FX",
		Side:      v1.Side_SIDE_BUY,
		Price:     decimal.NewFromInt(100),
		PriceStep: decimal.NewFromInt(1),
	}
}

// TestFixedAllocationRisk_DefaultSize проверяет AC-HAPPY-RISK.1: дефолтный сайз возвращается
// без обращения в сеть, без зависимости от входных параметров.
func TestFixedAllocationRisk_DefaultSize(t *testing.T) {
	ctx := context.Background()
	r := NewFixedAllocationRisk()

	got, err := r.ComputePositionSize(ctx, validReq())
	require.NoError(t, err)
	require.True(t, got.Equal(decimal.NewFromInt(4)), "дефолтный сайз == defaultSize (4)")
}

// TestFixedAllocationRisk_ConfiguredSize проверяет пер-экземплярную настройку сайза (поле Size),
// в т.ч. дробный (t-34 §10): decimal сохраняет дробь.
func TestFixedAllocationRisk_ConfiguredSize(t *testing.T) {
	ctx := context.Background()
	r := NewFixedAllocationRisk()
	r.Size = decimal.NewFromFloat(4.5)

	got, err := r.ComputePositionSize(ctx, validReq())
	require.NoError(t, err)
	require.True(t, got.Equal(decimal.NewFromFloat(4.5)))
}

// TestFixedAllocationRisk_ZeroReachesCore проверяет AC-EDGE-RISK.1: риск возвращает 0 «как есть»,
// не подменяя дефолтом — детерминированный отказ интерпретирует ядро (onOpenSignal).
func TestFixedAllocationRisk_ZeroReachesCore(t *testing.T) {
	ctx := context.Background()
	r := NewFixedAllocationRisk()
	r.Size = decimal.Zero

	got, err := r.ComputePositionSize(ctx, validReq())
	require.NoError(t, err)
	require.True(t, got.Equal(decimal.Zero))
}
