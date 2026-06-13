package planner_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gomock "github.com/golang/mock/gomock"

	"github.com/victor-diditskiy/finam-downloader/internal/dividend/planner"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"

	mock_planner "github.com/victor-diditskiy/finam-downloader/internal/dividend/planner/mocks"
)

func TestPlanner_Run_HappyPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	now := time.Now()
	future := now.AddDate(0, 1, 0)

	// Create mock loader - Load is called 7 times (for each year)
	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any(), gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil).AnyTimes()

	// Create mock parser
	mockParser := mock_planner.NewMockDividendParser(ctrl)
	mockParser.EXPECT().Parse(gomock.Any()).Return([]*planner.ParsedDividend{
		{
			Ticker:      "LKOH",
			Amount:      278.50,
			CutOffDate:  future,
			PaymentDate: &future,
			Quarter:     "4Q 2025",
		},
		{
			Ticker:      "SBER",
			Amount:      25.00,
			CutOffDate:  future,
			PaymentDate: &future,
			Quarter:     "4Q 2025",
		},
	}, nil).AnyTimes()

	// Create mock dividend store
	mockDividends := mock_store.NewMockDividendStore(ctrl)
	mockDividends.EXPECT().SaveDividends(gomock.Any(), gomock.Any()).Return(nil)

	// Create mock securities store
	mockSecurities := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockSecurities.EXPECT().GetAllTickers(gomock.Any()).Return([]string{"LKOH", "SBER", "GAZP"}, nil)

	// Create mock price candle store
	mockPriceCandle := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockPriceCandle.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{
		{Ticker: "LKOH", Close: 10000},
		{Ticker: "SBER", Close: 300},
	}, nil).AnyTimes()

	// Create planner
	planner := planner.NewPlanner(mockLoader, mockParser, mockDividends, mockSecurities, mockPriceCandle)

	// Run (7 years * 2 dividends = 14)
	count, err := planner.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, 14, count)
}

func TestPlanner_Run_LoadError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()

	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any(), gomock.Any()).Return(nil, errors.New("network error")).AnyTimes()

	// Create mock price candle store
	mockPriceCandle := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	planner := planner.NewPlanner(mockLoader, nil, nil, nil, mockPriceCandle)

	_, err := planner.Run(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "load page")
}

func TestPlanner_Run_ParseError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()

	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any(), gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil).AnyTimes()

	mockParser := mock_planner.NewMockDividendParser(ctrl)
	mockParser.EXPECT().Parse(gomock.Any()).Return(nil, errors.New("parse error")).AnyTimes()

	// Create mock price candle store
	mockPriceCandle := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	planner := planner.NewPlanner(mockLoader, mockParser, nil, nil, mockPriceCandle)

	_, err := planner.Run(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse HTML")
}

func TestPlanner_Run_EmptyDividends(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()

	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any(), gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil).AnyTimes()

	mockParser := mock_planner.NewMockDividendParser(ctrl)
	mockParser.EXPECT().Parse(gomock.Any()).Return([]*planner.ParsedDividend{}, nil).AnyTimes()

	// Create mock price candle store
	mockPriceCandle := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	planner := planner.NewPlanner(mockLoader, mockParser, nil, nil, mockPriceCandle)

	count, err := planner.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestPlanner_Run_SkipUnknownTickers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	now := time.Now()
	future := now.AddDate(0, 1, 0)

	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any(), gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil).AnyTimes()

	// Parser returns tickers that don't exist in securities
	mockParser := mock_planner.NewMockDividendParser(ctrl)
	mockParser.EXPECT().Parse(gomock.Any()).Return([]*planner.ParsedDividend{
		{
			Ticker:      "UNKNOWN",
			Amount:      100.00,
			CutOffDate:  future,
			PaymentDate: &future,
			Quarter:     "4Q 2025",
		},
	}, nil).AnyTimes()

	// Securities only has LKOH
	mockSecurities := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockSecurities.EXPECT().GetAllTickers(gomock.Any()).Return([]string{"LKOH", "SBER"}, nil)

	// Create mock price candle store
	mockPriceCandle := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	planner := planner.NewPlanner(mockLoader, mockParser, nil, mockSecurities, mockPriceCandle)

	count, err := planner.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count) // No dividends saved because ticker not in securities
}

func TestPlanner_Run_SaveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	now := time.Now()
	future := now.AddDate(0, 1, 0)

	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any(), gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil).AnyTimes()

	mockParser := mock_planner.NewMockDividendParser(ctrl)
	mockParser.EXPECT().Parse(gomock.Any()).Return([]*planner.ParsedDividend{
		{
			Ticker:      "LKOH",
			Amount:      278.50,
			CutOffDate:  future,
			PaymentDate: &future,
			Quarter:     "4Q 2025",
		},
	}, nil).AnyTimes()

	mockDividends := mock_store.NewMockDividendStore(ctrl)
	mockDividends.EXPECT().SaveDividends(gomock.Any(), gomock.Any()).Return(errors.New("db error"))

	mockSecurities := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockSecurities.EXPECT().GetAllTickers(gomock.Any()).Return([]string{"LKOH"}, nil)

	// Create mock price candle store
	mockPriceCandle := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockPriceCandle.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{
		{Ticker: "LKOH", Close: 10000},
	}, nil).AnyTimes()

	planner := planner.NewPlanner(mockLoader, mockParser, mockDividends, mockSecurities, mockPriceCandle)

	_, err := planner.Run(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "save dividends")
}