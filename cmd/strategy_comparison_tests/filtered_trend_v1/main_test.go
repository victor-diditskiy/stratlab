package main

import (
	"context"
	"os"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func candleAt(dt time.Time, close float64) *store.PriceCandle {
	return &store.PriceCandle{Ticker: "CNY", Datetime: dt, Close: close}
}

func TestCandlesProvider_ForLastDays_WarmupOnly(t *testing.T) {
	glued := make([]*store.PriceCandle, 0, 10)
	for i := 0; i < 10; i++ {
		glued = append(glued, candleAt(time.Date(2026, 1, 1, 10, i, 0, 0, time.UTC), float64(i)+1))
	}
	p := &candlesProvider{glued: glued, warmup: 4} // longMA=3 → longMA+1=4

	got, err := p.ForLastDays(context.Background(), "CNY", marketdata.TimeFrame_TIME_FRAME_M1, 5)
	require.NoError(t, err)
	require.Len(t, got, 4, "нужно вернуть только греющий горизонт longMA+1")
	require.Equal(t, float64(1), got[0].Close)
	require.Equal(t, float64(4), got[3].Close)
}

func TestCandlesProvider_ForLastDays_AllWhenShorter(t *testing.T) {
	glued := []*store.PriceCandle{
		candleAt(time.Now(), 1),
		candleAt(time.Now(), 2),
	}
	p := &candlesProvider{glued: glued, warmup: 5}

	got, err := p.ForLastDays(context.Background(), "CNY", marketdata.TimeFrame_TIME_FRAME_M1, 5)
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestRecordingOrderPlacer_RecordsOrder(t *testing.T) {
	m := &recordingOrderPlacer{}
	at := time.Date(2026, 1, 15, 10, 5, 0, 0, time.UTC)
	m.setNow(at)

	order, state, err := m.PlaceOrder(context.Background(), v1.Side_SIDE_BUY, "CNY", 1)
	require.NoError(t, err)
	require.Equal(t, execID, state.ExecId)
	require.Equal(t, "CNY", order.Symbol)
	require.Equal(t, v1.Side_SIDE_BUY, order.Side)

	recs := m.takeRecords()
	require.Len(t, recs, 1)
	require.Equal(t, 1, recs[0].N)
	require.Equal(t, execID, recs[0].ExecID)
	require.Equal(t, at, recs[0].At)
	require.Equal(t, v1.Side_SIDE_BUY, recs[0].Side)
}

func TestBuildTrades_PairsOpenClose(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	records := []orderRecord{
		{N: 1, ExecID: execID, Side: v1.Side_SIDE_BUY, At: base},
		{N: 2, ExecID: execID, Side: v1.Side_SIDE_SELL, At: base.Add(time.Hour)},
		{N: 3, ExecID: execID, Side: v1.Side_SIDE_SELL, At: base.Add(2 * time.Hour)},
		{N: 4, ExecID: execID, Side: v1.Side_SIDE_BUY, At: base.Add(3 * time.Hour)},
	}

	trades := buildTrades(records)
	require.Len(t, trades, 2)

	require.Equal(t, v1.Side_SIDE_BUY, trades[0].EntrySide)
	require.Equal(t, base, trades[0].EntryAt)
	require.Equal(t, v1.Side_SIDE_SELL, trades[0].ExitSide)
	require.Equal(t, base.Add(time.Hour), trades[0].ExitAt)

	require.Equal(t, v1.Side_SIDE_SELL, trades[1].EntrySide)
	require.Equal(t, v1.Side_SIDE_BUY, trades[1].ExitSide)
}

func TestBuildTrades_UnpairedTailIgnored(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	records := []orderRecord{
		{N: 1, ExecID: execID, Side: v1.Side_SIDE_BUY, At: base},
		{N: 2, ExecID: execID, Side: v1.Side_SIDE_SELL, At: base.Add(time.Hour)},
		{N: 3, ExecID: execID, Side: v1.Side_SIDE_SELL, At: base.Add(2 * time.Hour)},
	}
	trades := buildTrades(records)
	require.Len(t, trades, 1, "незакрытая заявка (3) не образует сделку")
}

func TestCompareEntryExit_OK(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	trades := []Trade{
		{ExecID: execID, Symbol: "CNY", EntrySide: v1.Side_SIDE_BUY, EntryAt: base, ExitSide: v1.Side_SIDE_SELL, ExitAt: base.Add(2 * time.Hour)},
	}
	require.True(t, compareEntryExit(trades))
}

func TestCompareEntryExit_Violations(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		trade Trade
	}{
		{
			name: "выход раньше входа",
			trade: Trade{ExecID: execID, Symbol: "CNY",
				EntrySide: v1.Side_SIDE_BUY, EntryAt: base.Add(time.Hour),
				ExitSide: v1.Side_SIDE_SELL, ExitAt: base},
		},
		{
			name: "стороны одинаковые",
			trade: Trade{ExecID: execID, Symbol: "CNY",
				EntrySide: v1.Side_SIDE_BUY, EntryAt: base,
				ExitSide: v1.Side_SIDE_BUY, ExitAt: base.Add(time.Hour)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.False(t, compareEntryExit([]Trade{tc.trade}))
		})
	}
}

func TestReadTradesByExecID_FiltersByExecID(t *testing.T) {
	path := t.TempDir() + "/trades.txt"
	content := "execID\tentry_order\tentry_date\tentry_side\texit_order\texit_date\texit_side\tsymbol\n" +
		"OTHER-EXEC\t1\t2026-01-01T10:00:00Z\tBUY\t2\t2026-01-01T11:00:00Z\tSELL\tCNY\n" +
		"BACKTEST-FILTERED-TREND-001\t3\t2026-01-02T10:00:00Z\tSELL\t4\t2026-01-02T12:00:00Z\tBUY\tCNY\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	trades, err := readTradesByExecID(path, execID)
	require.NoError(t, err)
	require.Len(t, trades, 1)
	require.Equal(t, "CNY", trades[0].Symbol)
	require.Equal(t, v1.Side_SIDE_SELL, trades[0].EntrySide)
	require.Equal(t, v1.Side_SIDE_BUY, trades[0].ExitSide)
}
