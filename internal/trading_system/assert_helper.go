package trading_system

import (
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"testing"

	"github.com/stretchr/testify/assert"
)

// AssertDealCount validates number of deals
func AssertDealCount(t *testing.T, deals []*deals.Deal, expected int) {
	assert.Equal(t, expected, len(deals), "Expected %d deals, got %d", expected, len(deals))
}

// AssertDealStructure validates basic deal structure
func AssertDealStructure(t *testing.T, deal *deals.Deal, expectedTicker string, expectedType deals.DealType) {
	assert.NotNil(t, deal, "Deal should not be nil")
	assert.Equal(t, expectedTicker, deal.Ticker, "Ticker mismatch")
	assert.Equal(t, expectedType, deal.Type, "Deal type mismatch")
	assert.NotZero(t, deal.InDate, "Entry date should not be zero")
	assert.NotZero(t, deal.OutDate, "Exit date should not be zero")
	assert.Greater(t, deal.InPrice, 0.0, "Entry price should be positive")
	assert.Greater(t, deal.OutPrice, 0.0, "Exit price should be positive")
	assert.Greater(t, deal.Size, int64(0), "Size should be positive")
}

// AssertProfitRange validates profit is within expected range
func AssertProfitRange(t *testing.T, profit float64, min, max float64) {
	assert.GreaterOrEqual(t, profit, min, "Profit should be >= %.2f", min)
	assert.LessOrEqual(t, profit, max, "Profit should be <= %.2f", max)
}

// AssertMFEMAEExists validates risk metrics are present
func AssertMFEMAEExists(t *testing.T, deal *deals.Deal) {
	assert.NotNil(t, deal.MFE, "MFE should not be nil")
	assert.NotNil(t, deal.MFERel, "MFERel should not be nil")
	assert.NotNil(t, deal.MAE, "MAE should not be nil")
	assert.NotNil(t, deal.MAERel, "MAERel should not be nil")
}

// AssertCommission validates commission calculation
func AssertCommission(t *testing.T, deal *deals.Deal, expectedCommission float64, tolerance float64) {
	assert.InDelta(t, expectedCommission, deal.Commission, tolerance, "Commission mismatch")
}
