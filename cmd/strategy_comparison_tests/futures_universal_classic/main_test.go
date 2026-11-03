package main

import (
	"context"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TestSignalRecorder_RecordsSignalFromBus проверяет, что signalRecorder ловит
// StrategySignal с шины (треб. 24a: харнесс слушает strategy.signal) и пишет заявку
// с интентом, стороной и моментом текущей свечи.
func TestSignalRecorder_RecordsSignalFromBus(t *testing.T) {
	bus := events.NewInMemoryBus(zap.NewNop())
	rec := &signalRecorder{}
	_, err := bus.Subscribe(events.TopicStrategySignal, rec.handle)
	require.NoError(t, err)

	at := time.Date(2026, 1, 15, 10, 5, 0, 0, time.UTC)
	rec.setNow(at)

	err = bus.Publish(context.Background(), &events.StrategySignal{
		Intent:  events.IntentOpen,
		Symbol:  "CNY@RTSX",
		Side:    v1.Side_SIDE_BUY,
		Size:    1,
		RobotID: "robot-a",
	})
	require.NoError(t, err)

	recs := rec.takeRecords()
	require.Len(t, recs, 1)
	require.Equal(t, 1, recs[0].N)
	require.Equal(t, events.IntentOpen, recs[0].Intent)
	require.Equal(t, execID, recs[0].ExecID)
	require.Equal(t, "CNY@RTSX", recs[0].Symbol)
	require.Equal(t, v1.Side_SIDE_BUY, recs[0].Side)
	require.Equal(t, at, recs[0].At, "момент заявки берётся из текущей свечи (setNow)")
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

func TestDealsEqual_Matches(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	deal := &store.Deal{ExecutionID: execID, Ticker: "CNY", InDate: base, OutDate: base.Add(2 * time.Hour)}
	trade := Trade{Symbol: "CNY", EntryAt: base, ExitAt: base.Add(2 * time.Hour)}

	require.True(t, dealsEqual(deal, trade))
}

func TestDealsEqual_NormalizesTimezone(t *testing.T) {
	// БД хранит те же моменты, но в другой таймзоне — сравнение должно пройти
	// после нормализации к UTC.
	entryUTC := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	exitUTC := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	msk := time.FixedZone("MSK", 3*3600)
	deal := &store.Deal{
		ExecutionID: execID,
		Ticker:      "CNY",
		InDate:      entryUTC.In(msk), // 13:00 +03:00
		OutDate:     exitUTC.In(msk),  // 15:00 +03:00
	}
	trade := Trade{Symbol: "CNY", EntryAt: entryUTC, ExitAt: exitUTC}

	require.True(t, dealsEqual(deal, trade))
}

func TestDealsEqual_Mismatch(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	deal := &store.Deal{ExecutionID: execID, Ticker: "CNY", InDate: base, OutDate: base.Add(2 * time.Hour)}

	// Разный выход
	require.False(t, dealsEqual(deal, Trade{Symbol: "CNY", EntryAt: base, ExitAt: base.Add(time.Hour)}))
	// Разный вход
	require.False(t, dealsEqual(deal, Trade{Symbol: "CNY", EntryAt: base.Add(time.Hour), ExitAt: base.Add(2 * time.Hour)}))
}

func TestCompareDealsToTrades_AllMatch(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	deals := []*store.Deal{
		{ExecutionID: execID, Ticker: "CNY", InDate: base, OutDate: base.Add(time.Hour)},
		{ExecutionID: execID, Ticker: "CNY", InDate: base.Add(2 * time.Hour), OutDate: base.Add(3 * time.Hour)},
	}
	trades := []Trade{
		{Symbol: "CNY", EntryAt: base, ExitAt: base.Add(time.Hour)},
		{Symbol: "CNY", EntryAt: base.Add(2 * time.Hour), ExitAt: base.Add(3 * time.Hour)},
	}

	require.True(t, compareDealsToTrades(deals, trades))
}

func TestCompareDealsToTrades_Missing(t *testing.T) {
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	deals := []*store.Deal{
		{ExecutionID: execID, Ticker: "CNY", InDate: base, OutDate: base.Add(time.Hour)},
		{ExecutionID: execID, Ticker: "CNY", InDate: base.Add(5 * time.Hour), OutDate: base.Add(6 * time.Hour)},
	}
	trades := []Trade{
		{Symbol: "CNY", EntryAt: base, ExitAt: base.Add(time.Hour)},
	}

	require.False(t, compareDealsToTrades(deals, trades))
}
