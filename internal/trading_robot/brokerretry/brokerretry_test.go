package brokerretry

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// immediateAfter — таймер, готовый мгновенно: backoff ретрая в юнит-тестах не спит (детерминизм).
func immediateAfter(time.Duration) <-chan time.Time {
	c := make(chan time.Time, 1)
	c <- time.Time{}
	return c
}

func cancelledCtx() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// pkgErrWrap оборачивает err в pkg/errors-совместимую обёртку (реализует интерфейс Cause()), воспроизводя
// поведение errors.Wrap в прод-цепочках (getHistory/GetTime/GetOrders/GetTrades).
func pkgErrWrap(err error) error { return &pkgWrap{err: err} }

type pkgWrap struct{ err error }

func (w *pkgWrap) Error() string { return "wrapped: " + w.err.Error() }
func (w *pkgWrap) Cause() error  { return w.err }

// ---------- IsTransient ----------

func TestIsTransient(t *testing.T) {
	ctx := context.Background()
	unavail := status.Error(codes.Unavailable, "flap")
	internal := status.Error(codes.Internal, "boom")

	cases := []struct {
		name string
		ctx  context.Context
		err  error
		want bool
	}{
		{"unavailable transient", ctx, unavail, true},
		{"deadline exceeded transient", ctx, status.Error(codes.DeadlineExceeded, "slow"), true},
		{"canceled transient", ctx, status.Error(codes.Canceled, "canceled"), true},
		{"resource exhausted transient", ctx, status.Error(codes.ResourceExhausted, "limit"), true},
		{"internal fatal", ctx, internal, false},
		{"invalid argument fatal", ctx, status.Error(codes.InvalidArgument, "bad symbol"), false},
		{"non-grpc fatal", ctx, errors.New("boom"), false},
		{"nil fatal", ctx, nil, false},
		{"ctx done overrides transient", cancelledCtx(), unavail, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, IsTransient(c.ctx, c.err))
		})
	}

	// Ошибка под pkg/errors-обёрткой распознаётся (Cause()-цепочка) — как в проде.
	assert.True(t, IsTransient(ctx, pkgErrWrap(unavail)),
		"grpc-статус распознаётся под pkg/errors-обёрткой")
}

// ---------- Retry ----------

func TestRetry(t *testing.T) {
	const attempts = 4
	const base = 10 * time.Millisecond
	const cap = 100 * time.Millisecond

	t.Run("transient then success", func(t *testing.T) {
		var n int64
		fn := func(context.Context) (int, error) {
			v := atomic.AddInt64(&n, 1)
			if v <= 2 {
				return 0, status.Error(codes.Unavailable, "flap")
			}
			return 42, nil
		}
		got, err := Retry(context.Background(), nil, immediateAfter, "call", attempts, base, cap, fn)
		require.NoError(t, err)
		assert.Equal(t, 42, got)
		assert.Equal(t, int64(3), atomic.LoadInt64(&n), "ретраится до успеха")
	})

	t.Run("persistent transient exhausted -> last error", func(t *testing.T) {
		var n int64
		fn := func(context.Context) (int, error) {
			atomic.AddInt64(&n, 1)
			return 0, status.Error(codes.Unavailable, "flap")
		}
		_, err := Retry(context.Background(), nil, immediateAfter, "call", attempts, base, cap, fn)
		require.Error(t, err)
		assert.Equal(t, int64(attempts), atomic.LoadInt64(&n), "исчерпано ровно attempts попыток")
	})

	t.Run("fatal non-transient -> single attempt", func(t *testing.T) {
		var n int64
		fn := func(context.Context) (int, error) {
			atomic.AddInt64(&n, 1)
			return 0, errors.New("boom")
		}
		_, err := Retry(context.Background(), nil, immediateAfter, "call", attempts, base, cap, fn)
		require.Error(t, err)
		assert.Equal(t, int64(1), atomic.LoadInt64(&n), "фатальная ошибка не ретраится")
	})

	t.Run("ctx done during backoff -> ctx.Err, no extra attempt", func(t *testing.T) {
		var n int64
		ctx, cancel := context.WithCancel(context.Background())
		// После первого транзиентного сбоя блокируемся на backoff до отмены ctx.
		after := func(time.Duration) <-chan time.Time {
			c := make(chan time.Time, 1)
			go func() { <-ctx.Done(); c <- time.Time{} }()
			return c
		}
		fn := func(context.Context) (int, error) {
			atomic.AddInt64(&n, 1)
			return 0, status.Error(codes.Unavailable, "flap")
		}
		go func() { time.Sleep(20 * time.Millisecond); cancel() }()
		_, err := Retry(ctx, nil, after, "call", 5, base, cap, fn)
		require.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, int64(1), atomic.LoadInt64(&n), "после стопа новая попытка не выполняется")
	})

	t.Run("backoff bounded by cap", func(t *testing.T) {
		// Экспоненциальный рост задержки ограничен сверху cap: дольше cap не ждём.
		var waits []time.Duration
		after := func(d time.Duration) <-chan time.Time {
			waits = append(waits, d)
			return immediateAfter(d)
		}
		fn := func(context.Context) (int, error) {
			return 0, status.Error(codes.Unavailable, "flap")
		}
		_, err := Retry(context.Background(), nil, after, "call", 10, base, cap, fn)
		require.Error(t, err)
		require.NotEmpty(t, waits, "должны быть задержки между попытками")
		for _, w := range waits {
			assert.LessOrEqual(t, w, cap, "ни одна задержка не превышает cap")
		}
		// base→×2: рост экспоненциален.
		if len(waits) >= 2 {
			assert.Equal(t, base, waits[0])
			assert.Equal(t, 2*base, waits[1])
		}
	})
}
