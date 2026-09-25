package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// immediateAfter — таймер, готовый мгновенно: backoff ретрая в юнит-тестах движка не спит (детерминизм).
// Сам backoff/категоризация транзиентного живут в brokerretry и покрыты там (brokerretry_test.go).
func immediateAfter(time.Duration) <-chan time.Time {
	c := make(chan time.Time, 1)
	c <- time.Time{}
	return c
}

// ---------- интеграция: движок на старте ----------

// TestEngine_Run_TransientHistoryThenSuccess — транзиентный флаг брокера на getHistory НЕ роняет движок:
// ретраится до успеха, движок доходит до цикла решений (аномалия logs6 №1).
func TestEngine_Run_TransientHistoryThenSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.e.startupAfter = immediateAfter

	var n int64
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ string, _ marketdata.TimeFrame, _, _ time.Time) ([]*store.PriceCandle, error) {
			if atomic.AddInt64(&n, 1) <= 2 {
				return nil, status.Error(codes.Unavailable, "broker flap")
			}
			return []*store.PriceCandle{}, nil
		}).
		AnyTimes()
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC), nil).AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := fx.e.Run(ctx, testSymbol)

	// Движок жив (не краш): обрабатывает live-свечу.
	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 1, 12, 1, 0, 0, time.UTC), 10))
	waitHandled(t, fx.strat, 1)
	assert.Equal(t, int64(3), atomic.LoadInt64(&n), "2 транзиентных сбоя + успех")
	assertNoErrValue(t, errC)

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_PersistentTransientHistoryCrashes — транзиентная ошибка на getHistory НЕ исчерпавшая
// окно терпения → краш с прежним сообщением (длительная недоступность → существующий путь backoff/error).
func TestEngine_Run_PersistentTransientHistoryCrashes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.e.startupAfter = immediateAfter

	var n int64
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ string, _ marketdata.TimeFrame, _, _ time.Time) ([]*store.PriceCandle, error) {
			atomic.AddInt64(&n, 1)
			return nil, status.Error(codes.Unavailable, "broker down")
		}).
		Times(engineStartupMaxAttempts)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := fx.e.Run(ctx, testSymbol)

	err := readErr(t, errC)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to get history for "+testSymbol)
	assert.Equal(t, int64(engineStartupMaxAttempts), atomic.LoadInt64(&n), "все попытки исчерпаны перед крашем")

	waitErrClose(t, errC)
	require.Zero(t, fx.strat.len(), "при краше на истории стратегия не вызывается")
}
