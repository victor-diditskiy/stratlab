package planner_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/victor-diditskiy/finam-downloader/internal/dividend/planner"
	_ "github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"

	mock_planner "github.com/victor-diditskiy/finam-downloader/internal/dividend/planner/mocks"
)

func TestPlanner_Run_HappyPath(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	now := time.Now()
	future := now.AddDate(0, 1, 0)

	// Create mock loader
	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil)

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
	}, nil)

	// Create mock dividend store
	mockDividends := mock_store.NewMockDividendStore(ctrl)
	mockDividends.EXPECT().SaveDividends(gomock.Any(), gomock.Any()).Return(nil)

	// Create mock securities store
	mockSecurities := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockSecurities.EXPECT().GetAllTickers(gomock.Any()).Return([]string{"LKOH", "SBER", "GAZP"}, nil)

	// Create planner
	planner := planner.NewPlanner(mockLoader, mockParser, mockDividends, mockSecurities)

	// Run
	count, err := planner.Run(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, count)
}

func TestPlanner_Run_LoadError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()

	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any()).Return(nil, errors.New("network error"))

	planner := planner.NewPlanner(mockLoader, nil, nil, nil)

	_, err := planner.Run(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "load page")
}

func TestPlanner_Run_ParseError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()

	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil)

	mockParser := mock_planner.NewMockDividendParser(ctrl)
	mockParser.EXPECT().Parse(gomock.Any()).Return(nil, errors.New("parse error"))

	planner := planner.NewPlanner(mockLoader, mockParser, nil, nil)

	_, err := planner.Run(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse HTML")
}

func TestPlanner_Run_EmptyDividends(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()

	mockLoader := mock_planner.NewMockLoader(ctrl)
	mockLoader.EXPECT().Load(gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil)

	mockParser := mock_planner.NewMockDividendParser(ctrl)
	mockParser.EXPECT().Parse(gomock.Any()).Return([]*planner.ParsedDividend{}, nil)

	planner := planner.NewPlanner(mockLoader, mockParser, nil, nil)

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
	mockLoader.EXPECT().Load(gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil)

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
	}, nil)

	// Securities only has LKOH
	mockSecurities := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockSecurities.EXPECT().GetAllTickers(gomock.Any()).Return([]string{"LKOH", "SBER"}, nil)

	planner := planner.NewPlanner(mockLoader, mockParser, nil, mockSecurities)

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
	mockLoader.EXPECT().Load(gomock.Any()).Return(bytes.NewReader([]byte("<html></html>")), nil)

	mockParser := mock_planner.NewMockDividendParser(ctrl)
	mockParser.EXPECT().Parse(gomock.Any()).Return([]*planner.ParsedDividend{
		{
			Ticker:      "LKOH",
			Amount:      278.50,
			CutOffDate:  future,
			PaymentDate: &future,
			Quarter:     "4Q 2025",
		},
	}, nil)

	mockDividends := mock_store.NewMockDividendStore(ctrl)
	mockDividends.EXPECT().SaveDividends(gomock.Any(), gomock.Any()).Return(errors.New("db error"))

	mockSecurities := mock_store.NewMockSecuritiesStoreInterface(ctrl)
	mockSecurities.EXPECT().GetAllTickers(gomock.Any()).Return([]string{"LKOH"}, nil)

	planner := planner.NewPlanner(mockLoader, mockParser, mockDividends, mockSecurities)

	_, err := planner.Run(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "save dividends")
}