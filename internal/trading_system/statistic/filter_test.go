package statistic

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestFilterWins(t *testing.T) {
	assert.Len(t, FilterWins(nil), 0)
	assert.Len(t, FilterWins([]*deals.Deal{}), 0)

	deals := []*deals.Deal{
		makeDeal(100, 0, 0, 0, 0, 0),
		makeDeal(-50, 0, 0, 0, 0, 0),
		makeDeal(0, 0, 0, 0, 0, 0),
		makeDeal(200, 0, 0, 0, 0, 0),
	}

	wins := FilterWins(deals)
	assert.Len(t, wins, 2)
	assert.InDelta(t, 100, wins[0].Profit, 0.001)
	assert.InDelta(t, 200, wins[1].Profit, 0.001)
}

func TestFilterWins_AllLosses(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(-10, 0, 0, 0, 0, 0),
		makeDeal(-20, 0, 0, 0, 0, 0),
	}
	assert.Len(t, FilterWins(deals), 0)
}

func TestFilterLosses(t *testing.T) {
	assert.Len(t, FilterLosses(nil), 0)

	deals := []*deals.Deal{
		makeDeal(100, 0, 0, 0, 0, 0),
		makeDeal(-50, 0, 0, 0, 0, 0),
		makeDeal(0, 0, 0, 0, 0, 0),
		makeDeal(-200, 0, 0, 0, 0, 0),
	}

	losses := FilterLosses(deals)
	assert.Len(t, losses, 2)
	assert.InDelta(t, -50, losses[0].Profit, 0.001)
	assert.InDelta(t, -200, losses[1].Profit, 0.001)
}

func TestFilterLosses_AllWins(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(10, 0, 0, 0, 0, 0),
		makeDeal(20, 0, 0, 0, 0, 0),
	}
	assert.Len(t, FilterLosses(deals), 0)
}

func TestFilterFloat64_EmptyInput(t *testing.T) {
	result := filterFloat64(nil, func(v float64) bool { return v > 0 })
	assert.Len(t, result, 0)

	result = filterFloat64([]float64{}, func(v float64) bool { return v > 0 })
	assert.Len(t, result, 0)
}

func TestFilterFloat64_AllMatch(t *testing.T) {
	result := filterFloat64([]float64{1, 2, 3}, func(v float64) bool { return v > 0 })
	assert.Equal(t, []float64{1, 2, 3}, result)
}

func TestFilterFloat64_NoneMatch(t *testing.T) {
	result := filterFloat64([]float64{-1, -2, -3}, func(v float64) bool { return v > 0 })
	assert.Len(t, result, 0)
}

func TestFilterFloat64_PartialMatch(t *testing.T) {
	result := filterFloat64([]float64{-2, -1, 0, 1, 2}, func(v float64) bool { return v < 0 })
	assert.Equal(t, []float64{-2, -1}, result)
}
