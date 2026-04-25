package priceloader

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
)

func TestTickerState_InitialState(t *testing.T) {
	state := &TickerState{
		Name:       "AAPL",
		Stage:      loader.StageWaiting,
		Progress:   0,
		lastUpdate: time.Now(),
	}

	assert.Equal(t, "AAPL", state.Name)
	assert.Equal(t, loader.StageWaiting, state.Stage)
	assert.Equal(t, 0, state.Progress)
	assert.Nil(t, state.Error)
}

func TestTickerState_WithError(t *testing.T) {
	testErr := assert.AnError
	state := &TickerState{
		Name:       "AAPL",
		Stage:      loader.StageError,
		Progress:   100,
		Error:      testErr,
		lastUpdate: time.Now(),
	}

	assert.Equal(t, "AAPL", state.Name)
	assert.Equal(t, loader.StageError, state.Stage)
	assert.Equal(t, 100, state.Progress)
	assert.Equal(t, testErr, state.Error)
}

func TestProgressScreen_InitialState(t *testing.T) {
	tickers := []string{"AAPL", "GOOGL", "MSFT"}
	l := &loader.PriceLoader{}

	screen := NewProgressScreen(l, tickers)

	assert.Equal(t, 3, screen.totalTickers)
	assert.Equal(t, 0, screen.completedCount)
	assert.Equal(t, 0, screen.errorCount)
	assert.NotNil(t, screen.progressBars)
	assert.NotNil(t, screen.tickerStates)

	// Check ticker states
	assert.Contains(t, screen.tickerStates, "AAPL")
	assert.Contains(t, screen.tickerStates, "GOOGL")
	assert.Contains(t, screen.tickerStates, "MSFT")
}

func TestProgressScreen_Update(t *testing.T) {
	tickers := []string{"AAPL", "GOOGL"}
	l := &loader.PriceLoader{}

	screen := NewProgressScreen(l, tickers)

	// Update AAPL progress
	screen.Update(loader.LoaderProgress{
		Ticker:     "AAPL",
		Stage:      loader.StageDownloadingPrices,
		Progress:   33,
		TotalDays:  10,
		LoadedDays: 3,
	})

	assert.Equal(t, loader.StageDownloadingPrices, screen.tickerStates["AAPL"].Stage)
	assert.Equal(t, 33, screen.tickerStates["AAPL"].Progress)
	assert.Equal(t, 10, screen.tickerStates["AAPL"].TotalDays)
	assert.Equal(t, 3, screen.tickerStates["AAPL"].LoadedDays)
}

func TestProgressScreen_UpdateCompletesTicker(t *testing.T) {
	tickers := []string{"AAPL"}
	l := &loader.PriceLoader{}

	screen := NewProgressScreen(l, tickers)

	// Complete AAPL
	screen.Update(loader.LoaderProgress{
		Ticker:     "AAPL",
		Stage:      loader.StageDone,
		Progress:   100,
		TotalDays:  10,
		LoadedDays: 10,
	})

	assert.Equal(t, 1, screen.completedCount)
	assert.True(t, screen.IsComplete())
}

func TestProgressScreen_UpdateWithError(t *testing.T) {
	tickers := []string{"AAPL"}
	l := &loader.PriceLoader{}

	screen := NewProgressScreen(l, tickers)

	// Error on AAPL
	screen.Update(loader.LoaderProgress{
		Ticker:     "AAPL",
		Stage:      loader.StageError,
		Progress:   100,
		TotalDays:  10,
		LoadedDays: 0,
		Error:      assert.AnError,
	})

	assert.Equal(t, 1, screen.errorCount)
	assert.True(t, screen.IsComplete())
}

func TestProgressScreen_IsNotComplete(t *testing.T) {
	tickers := []string{"AAPL", "GOOGL"}
	l := &loader.PriceLoader{}

	screen := NewProgressScreen(l, tickers)

	// Complete only one
	screen.Update(loader.LoaderProgress{
		Ticker:     "AAPL",
		Stage:      loader.StageDone,
		Progress:   100,
		TotalDays:  10,
		LoadedDays: 10,
	})

	assert.False(t, screen.IsComplete())
	assert.Equal(t, 1, screen.completedCount)
	assert.Equal(t, 1, screen.totalTickers-screen.completedCount-screen.errorCount)
}

func TestProgressScreen_StageToString(t *testing.T) {
	l := &loader.PriceLoader{}
	screen := NewProgressScreen(l, []string{})

	tests := []struct {
		stage    loader.LoaderStage
		expected string
	}{
		{loader.StageWaiting, "Ожидание"},
		{loader.StageDownloadingPrices, "Загрузка цен"},
		{loader.StageCalculatingCandles, "Расчёт свечей"},
		{loader.StageCalculatingCandleNum, "Расчёт номеров свечей"},
		{loader.StageDone, "Готово"},
		{loader.StageError, "Ошибка"},
	}

	for _, tt := range tests {
		result := screen.stageToString(tt.stage)
		assert.Equal(t, tt.expected, result, "stage %v", tt.stage)
	}
}

func TestProgressScreen_CompletedCount(t *testing.T) {
	tickers := []string{"AAPL", "GOOGL"}
	l := &loader.PriceLoader{}

	screen := NewProgressScreen(l, tickers)

	assert.Equal(t, 0, screen.CompletedCount())

	screen.Update(loader.LoaderProgress{
		Ticker:     "AAPL",
		Stage:      loader.StageDone,
		Progress:   100,
		TotalDays:  10,
		LoadedDays: 10,
	})

	assert.Equal(t, 1, screen.CompletedCount())
}

func TestProgressScreen_ErrorCount(t *testing.T) {
	tickers := []string{"AAPL", "GOOGL"}
	l := &loader.PriceLoader{}

	screen := NewProgressScreen(l, tickers)

	assert.Equal(t, 0, screen.ErrorCount())

	screen.Update(loader.LoaderProgress{
		Ticker:     "AAPL",
		Stage:      loader.StageError,
		Progress:   100,
		TotalDays:  10,
		LoadedDays: 0,
	})

	assert.Equal(t, 1, screen.ErrorCount())
}

func TestProgressScreen_TickerStates(t *testing.T) {
	tickers := []string{"AAPL"}
	l := &loader.PriceLoader{}

	screen := NewProgressScreen(l, tickers)
	states := screen.TickerStates()

	assert.NotNil(t, states)
	assert.Contains(t, states, "AAPL")
	assert.Equal(t, "AAPL", states["AAPL"].Name)
}