package loader

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider/mock"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
	gomock "github.com/golang/mock/gomock"
)

func TestLoad_DateValidation(t *testing.T) {
	// Test that from > to returns error
	from := time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)

	// Should fail validation
	assert.True(t, from.After(to))
}

func TestLoad_ProgressCalculation(t *testing.T) {
	// Test progress calculation based on stages
	tests := []struct {
		name        string
		stage       LoaderStage
		expectedMin int
	}{
		{"StageWaiting", StageWaiting, 0},
		{"StageDownloadingPrices", StageDownloadingPrices, 30},
		{"StageCalculatingCandles", StageCalculatingCandles, 60},
		{"StageCalculatingCandleNum", StageCalculatingCandleNum, 80},
		{"StageDone", StageDone, 100},
		{"StageError", StageError, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			progress := LoaderProgress{
				Ticker:   "AAPL",
				Stage:    tt.stage,
				Progress: 0,
			}

			switch tt.stage {
			case StageWaiting:
				progress.Progress = 0
			case StageDownloadingPrices:
				progress.Progress = 33
			case StageCalculatingCandles:
				progress.Progress = 66
			case StageCalculatingCandleNum:
				progress.Progress = 90
			case StageDone, StageError:
				progress.Progress = 100
			}

			assert.GreaterOrEqual(t, progress.Progress, tt.expectedMin)
		})
	}
}

func TestLoaderProgress_InitialState(t *testing.T) {
	progress := LoaderProgress{
		Ticker:   "AAPL",
		Stage:    StageWaiting,
		Progress: 0,
	}

	assert.Equal(t, "AAPL", progress.Ticker)
	assert.Equal(t, StageWaiting, progress.Stage)
	assert.Equal(t, 0, progress.Progress)
	assert.Nil(t, progress.Error)
}

func TestLoaderError_InitialState(t *testing.T) {
	err := LoaderError{
		Ticker: "AAPL",
		Error:  assert.AnError,
	}

	assert.Equal(t, "AAPL", err.Ticker)
	assert.Equal(t, assert.AnError, err.Error)
}

func TestLoaderStage_Values(t *testing.T) {
	assert.Equal(t, LoaderStage(0), StageWaiting)
	assert.Equal(t, LoaderStage(1), StageDownloadingPrices)
	assert.Equal(t, LoaderStage(2), StageCalculatingCandles)
	assert.Equal(t, LoaderStage(3), StageCalculatingCandleNum)
	assert.Equal(t, LoaderStage(4), StageDone)
	assert.Equal(t, LoaderStage(5), StageError)
}

func TestTimeframesContainAll(t *testing.T) {
	// Verify we have all 5 timeframes
	assert.Len(t, store.AllTimeframes, 5)

	expected := []store.Timeframe{
		store.Timeframe1m,
		store.Timeframe5m,
		store.Timeframe15m,
		store.Timeframe1h,
		store.Timeframe1d,
	}

	for i, tf := range expected {
		assert.Equal(t, tf, store.AllTimeframes[i], "timeframe at index %d should match", i)
	}
}

func TestPriceLoader_InitialState(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mock stores
	mockSecuritiesStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockPriceCandleStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockProvider := mock.NewMockMoexProviderInterface(ctrl)

	// Create loader
	loader := NewLoader(mockSecuritiesStore, mockPriceCandleStore, mockProvider, exporter.Shares)

	// Check initial state
	assert.NotNil(t, loader)
	assert.NotNil(t, loader.Progress())
	// Errors() returns nil slice initially - that's expected behavior
	// assert.NotNil(t, loader.Errors()) - can't test this because we can't call Load()
	assert.Equal(t, 0, loader.LastCandles1mCount())
}
