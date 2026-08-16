package statistic

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func makeDeal(profit, commission, slippage, mfe, mae, profitRel float64) *deals.Deal {
	return &deals.Deal{
		Profit:     profit,
		Commission: commission,
		Slippage:   slippage,
		MFE:        mfe,
		MAE:        mae,
		ProfitRel:  profitRel,
	}
}

func TestSumProfit(t *testing.T) {
	assert.InDelta(t, 0, SumProfit(nil), 0.001)
	assert.InDelta(t, 0, SumProfit([]*deals.Deal{}), 0.001)

	deals := []*deals.Deal{
		makeDeal(100, 0, 0, 0, 0, 0),
		makeDeal(200, 0, 0, 0, 0, 0),
		makeDeal(-50, 0, 0, 0, 0, 0),
	}
	assert.InDelta(t, 250.0, SumProfit(deals), 0.001)
}

func TestSumCommission(t *testing.T) {
	assert.InDelta(t, 0, SumCommission(nil), 0.001)

	deals := []*deals.Deal{
		makeDeal(0, 10, 0, 0, 0, 0),
		makeDeal(0, 20, 0, 0, 0, 0),
	}
	assert.InDelta(t, 30.0, SumCommission(deals), 0.001)
}

func TestSumSlippage(t *testing.T) {
	assert.InDelta(t, 0, SumSlippage([]*deals.Deal{}), 0.001)

	deals := []*deals.Deal{
		makeDeal(0, 0, 5, 0, 0, 0),
		makeDeal(0, 0, 15, 0, 0, 0),
	}
	assert.InDelta(t, 20.0, SumSlippage(deals), 0.001)
}

func TestSumMFE(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(0, 0, 0, 100, 0, 0),
		makeDeal(0, 0, 0, 200, 0, 0),
	}
	assert.InDelta(t, 300.0, SumMFE(deals), 0.001)
}

func TestSumMAE(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(0, 0, 0, 0, 50, 0),
		makeDeal(0, 0, 0, 0, 150, 0),
	}
	assert.InDelta(t, 200.0, SumMAE(deals), 0.001)
}

func TestAvgProfit(t *testing.T) {
	assert.InDelta(t, 0, AvgProfit(nil), 0.001)
	assert.InDelta(t, 0, AvgProfit([]*deals.Deal{}), 0.001)

	deals := []*deals.Deal{
		makeDeal(100, 0, 0, 0, 0, 0),
		makeDeal(200, 0, 0, 0, 0, 0),
		makeDeal(300, 0, 0, 0, 0, 0),
	}
	assert.InDelta(t, 200.0, AvgProfit(deals), 0.001)
}

func TestAvgProfitPercent(t *testing.T) {
	assert.InDelta(t, 0, AvgProfitPercent(nil), 0.001)

	deals := []*deals.Deal{
		makeDeal(0, 0, 0, 0, 0, 1.0),
		makeDeal(0, 0, 0, 0, 0, 2.0),
		makeDeal(0, 0, 0, 0, 0, 3.0),
	}
	assert.InDelta(t, 2.0, AvgProfitPercent(deals), 0.001)
}
