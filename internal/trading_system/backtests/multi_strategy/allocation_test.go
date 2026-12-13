package multi_strategy

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestAllocationAcrossExecutions(t *testing.T) {
	for _, count := range []int{1, 2, 10} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			commission := 0.0
			cfg := &MultiStrategyConfig{StartCapital: 100000, AllocationPerPosition: 4, AbsoluteCommission: &commission}
			reader := &preflightExecutionReader{executions: make(map[string]*store.TradingSystemExecution), calls: make(map[string]int)}
			for i := 0; i < count; i++ {
				id := fmt.Sprint(i)
				cfg.ExecutionIDs = append(cfg.ExecutionIDs, id)
				reader.executions[id] = &store.TradingSystemExecution{ID: id}
			}
			entry := &store.PriceCandle{Ticker: "TEST", Close: 10, High: 10, Low: 10, Datetime: time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)}
			exit := *entry
			exit.Datetime = entry.Datetime.Add(time.Hour)
			ts := &MultiStrategyTS{config: cfg, executionStore: reader, dealFactory: deals.NewFactory(),
				futuresUniversalClassicTS: &snapshotNestedTS{execute: func(*trading_system.FuturesUniversalClassicConfig) ([]*store.Deal, string, error) {
					return []*store.Deal{{Ticker: "TEST", Type: deals.LongType, InDate: entry.Datetime, OutDate: exit.Datetime, InPrice: 10,
						InPrices: []*store.PriceCandle{entry}, OutPrices: []*store.PriceCandle{&exit}, History: []*store.PriceCandle{entry, &exit}}}, "", nil
				}}}
			result, _, err := ts.Execute(context.Background())
			require.NoError(t, err)
			require.Len(t, result, count)
			for _, deal := range result {
				// Стоимость контракта 10 / 0.001 = 10000; общий бюджет всех ТС = 400000.
				require.Equal(t, int64(40/count), deal.Size)
			}
		})
	}
}

func TestAllocationValidation(t *testing.T) {
	for _, value := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		cfg := &MultiStrategyConfig{StartCapital: 100000, AllocationPerPosition: value, ExecutionIDs: []string{"one"}}
		require.ErrorContains(t, cfg.Validate(), "allocation_per_position")
	}
}
