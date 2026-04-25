package priceloader

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
)

func TestResultScreen_AllSuccess(t *testing.T) {
	tickerStates := map[string]*TickerState{
		"AAPL": {Name: "AAPL", Stage: loader.StageDone, LoadedDays: 10},
		"GOOGL": {Name: "GOOGL", Stage: loader.StageDone, LoadedDays: 10},
	}

	screen := NewResultScreen(
		2, // completed
		0, // errors
		2, // total
		nil,
		tickerStates,
		30*time.Second,
		1000,
	)

	assert.Equal(t, 2, screen.CompletedCount())
	assert.Equal(t, 0, screen.ErrorCount())
	assert.False(t, screen.HasErrors())
	assert.Equal(t, 30*time.Second, screen.Duration())
	assert.Equal(t, 1000, screen.LastCandles1m())
}

func TestResultScreen_WithErrors(t *testing.T) {
	tickerStates := map[string]*TickerState{
		"AAPL": {Name: "AAPL", Stage: loader.StageDone, LoadedDays: 10},
		"GOOGL": {Name: "GOOGL", Stage: loader.StageError, Error: assert.AnError},
	}

	errors := []loader.LoaderError{
		{Ticker: "GOOGL", Error: assert.AnError},
	}

	screen := NewResultScreen(
		1,   // completed
		1,   // errors
		2,   // total
		errors,
		tickerStates,
		45*time.Second,
		500,
	)

	assert.Equal(t, 1, screen.CompletedCount())
	assert.Equal(t, 1, screen.ErrorCount())
	assert.True(t, screen.HasErrors())
}

func TestResultScreen_RenderSuccess(t *testing.T) {
	tickerStates := map[string]*TickerState{
		"AAPL": {Name: "AAPL", Stage: loader.StageDone, LoadedDays: 10},
	}

	screen := NewResultScreen(
		1, 0, 1, nil, tickerStates, 10*time.Second, 500,
	)

	output := screen.Render()
	assert.Contains(t, output, "Загрузка завершена успешно")
	assert.Contains(t, output, "Успешно: 1/1")
	assert.Contains(t, output, "AAPL")
}

func TestResultScreen_RenderWithErrors(t *testing.T) {
	tickerStates := map[string]*TickerState{
		"GOOGL": {Name: "GOOGL", Stage: loader.StageError, Error: assert.AnError},
	}

	errors := []loader.LoaderError{
		{Ticker: "GOOGL", Error: assert.AnError},
	}

	screen := NewResultScreen(
		0, 1, 1, errors, tickerStates, 10*time.Second, 0,
	)

	output := screen.Render()
	assert.Contains(t, output, "Загрузка завершена с ошибками")
	assert.Contains(t, output, "Ошибки:")
	assert.Contains(t, output, "GOOGL")
}

func TestResultScreen_Duration(t *testing.T) {
	screen := NewResultScreen(
		1, 0, 1, nil, nil, 2*time.Minute+30*time.Second, 100,
	)

	assert.Equal(t, 2*time.Minute+30*time.Second, screen.Duration())
}

func TestResultScreen_LastCandles1m(t *testing.T) {
	screen := NewResultScreen(
		1, 0, 1, nil, nil, 10*time.Second, 1500,
	)

	assert.Equal(t, 1500, screen.LastCandles1m())
}

func TestResultScreen_EmptyTickerStates(t *testing.T) {
	screen := NewResultScreen(
		0, 0, 0, nil, nil, 0, 0,
	)

	assert.NotNil(t, screen.Render())
}

func TestResultScreen_MultipleErrors(t *testing.T) {
	tickerStates := map[string]*TickerState{
		"AAPL":  {Name: "AAPL", Stage: loader.StageError, Error: assert.AnError},
		"GOOGL": {Name: "GOOGL", Stage: loader.StageError, Error: assert.AnError},
		"MSFT":  {Name: "MSFT", Stage: loader.StageDone},
	}

	errors := []loader.LoaderError{
		{Ticker: "AAPL", Error: assert.AnError},
		{Ticker: "GOOGL", Error: assert.AnError},
	}

	screen := NewResultScreen(
		1, 2, 3, errors, tickerStates, 60*time.Second, 300,
	)

	assert.Equal(t, 1, screen.CompletedCount())
	assert.Equal(t, 2, screen.ErrorCount())
	assert.True(t, screen.HasErrors())
}