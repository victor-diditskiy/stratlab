package priceloader

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewModel(t *testing.T) {
	m := NewModel()

	assert.Equal(t, ScreenTickers, m.Screen)
	assert.NotNil(t, m.Progress)
	assert.Empty(t, m.SelectedTickers)
	assert.NotNil(t, m.TickerScreen)
	assert.NotNil(t, m.DatesScreen)
	assert.NotNil(t, m.ManualDatesScreen)
}

func TestModel_ScreenConstants(t *testing.T) {
	assert.Equal(t, Screen(0), ScreenTickers)
	assert.Equal(t, Screen(1), ScreenManualTickers)
	assert.Equal(t, Screen(2), ScreenDates)
	assert.Equal(t, Screen(3), ScreenManualDates)
	assert.Equal(t, Screen(4), ScreenTradingDates)
	assert.Equal(t, Screen(5), ScreenPriceLoadingConfirm)
	assert.Equal(t, Screen(6), ScreenProgress)
	assert.Equal(t, Screen(7), ScreenResult)
}

func TestModel_StatusConstants(t *testing.T) {
	assert.Equal(t, Status(0), StatusWaiting)
	assert.Equal(t, Status(1), StatusDownloadingPrices)
	assert.Equal(t, Status(2), StatusCalculatingCandles)
	assert.Equal(t, Status(3), StatusCalculatingCandleNum)
	assert.Equal(t, Status(4), StatusDone)
	assert.Equal(t, Status(5), StatusError)
}

func TestLoadResult(t *testing.T) {
	result := &LoadResult{
		ProcessedTickers: 5,
		ProcessedDays:    10,
		LoadedCandles:    1000,
		Errors:           map[string]error{"AAPL": assert.AnError},
	}

	assert.Equal(t, 5, result.ProcessedTickers)
	assert.Equal(t, 10, result.ProcessedDays)
	assert.Equal(t, 1000, result.LoadedCandles)
	assert.Len(t, result.Errors, 1)
}

func TestTickerProgress(t *testing.T) {
	p := TickerProgress{
		Status:   StatusDownloadingPrices,
		Progress: 50,
		Error:    "",
	}

	assert.Equal(t, StatusDownloadingPrices, p.Status)
	assert.Equal(t, 50, p.Progress)
	assert.Empty(t, p.Error)
}

func TestModel_SetLastLoadDate(t *testing.T) {
	m := NewModel()
	now := time.Now()
	m.LastLoadDate = &now

	assert.NotNil(t, m.LastLoadDate)
}

func TestModel_SetSelectedTickers(t *testing.T) {
	m := NewModel()
	m.SelectedTickers = []string{"AAPL", "GOOGL", "MSFT"}

	assert.Len(t, m.SelectedTickers, 3)
	assert.Equal(t, "AAPL", m.SelectedTickers[0])
}

func TestJoinLines(t *testing.T) {
	lines := []string{"line1", "line2", "line3"}
	result := joinLines(lines)

	assert.Equal(t, "line1\nline2\nline3", result)
}

func TestJoinLines_Empty(t *testing.T) {
	result := joinLines([]string{})
	assert.Empty(t, result)
}

func TestJoinLines_Single(t *testing.T) {
	result := joinLines([]string{"single"})
	assert.Equal(t, "single", result)
}