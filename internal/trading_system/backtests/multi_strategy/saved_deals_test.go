package multi_strategy

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

type savedDealReader struct {
	rows []*store.Deal
	err  error
	ids  []string
}

func (r *savedDealReader) FindBy(_ context.Context, filter store.DealFilter) ([]*store.Deal, error) {
	r.ids = append(r.ids, filter.ExecutionID)
	return r.rows, r.err
}

func TestSavedDealsOrReexecute(t *testing.T) {
	for _, mode := range []string{"saved", "empty", "read error"} {
		t.Run(mode, func(t *testing.T) {
			from := time.Date(2025, 11, 5, 12, 0, 0, 0, time.UTC)
			commission := 0.0
			original := &store.Deal{ID: "source-deal", ExecutionID: "one", Ticker: "TEST", DealType: store.DealTypeLong,
				InDate: from, OutDate: from.Add(time.Hour), InPrice: 10, OutPrice: 11, Size: 10,
				MFE: 20, MAE: -10, MFESingle: 2, MAESingle: -1, DailyMFE: []float64{2}, DailyMAE: []float64{-1},
				Slippage: 5, SlippageIn: 2, SlippageOut: 3, Metadata: []byte(`{"signal":"original"}`)}
			reader := &savedDealReader{}
			if mode == "saved" {
				reader.rows = []*store.Deal{original}
			}
			if mode == "read error" {
				reader.err = errors.New("read unavailable")
			}
			calls := 0
			ts := &MultiStrategyTS{
				config:         &MultiStrategyConfig{StartCapital: 100000, AllocationPerPosition: 4, AbsoluteCommission: &commission, ExecutionIDs: []string{"one"}},
				executionStore: &preflightExecutionReader{executions: map[string]*store.TradingSystemExecution{"one": {ID: "one"}}, calls: make(map[string]int)},
				dealStore:      reader, dealFactory: deals.NewFactory(),
				futuresUniversalClassicTS: &snapshotNestedTS{execute: func(*trading_system.FuturesUniversalClassicConfig) ([]*store.Deal, string, error) {
					calls++
					return nil, "", nil
				}},
			}
			result, _, err := ts.Execute(context.Background())
			require.Equal(t, []string{"one"}, reader.ids)
			switch mode {
			case "saved":
				require.NoError(t, err)
				require.Zero(t, calls)
				require.Len(t, result, 1)
				require.Equal(t, int64(40), result[0].Size)
				require.InDelta(t, 39980, result[0].Profit, 1e-8)
				require.InDelta(t, 80, result[0].MFE, 1e-8)
				require.InDelta(t, -40, result[0].MAE, 1e-8)
				require.Equal(t, original.Metadata, result[0].Metadata)
				require.Equal(t, original.DailyMFE, result[0].DailyMFE)
				require.Equal(t, int64(10), original.Size)
				require.Nil(t, original.InPrices)
			case "empty":
				require.NoError(t, err)
				require.Equal(t, 1, calls)
				require.Empty(t, result)
			case "read error":
				require.ErrorIs(t, err, reader.err)
				require.Zero(t, calls)
			}
		})
	}
}
