// Package brokerretry — единый ограниченный ретрай транзиентных сбоев брокерских gRPC-вызовов (t-34,
// task-5.0, Доработка 1). Ранее дублировался приватными реализациями: isTransientBrokerError+retryBrokerCall
// (engine/startup_retry.go, t-45) и почти идентичным isRetryableOrderErr (position/book_recovery.go, t-30,
// но без Canceled). Общий контракт категоризации и backoff живёт в одном месте и покрыт одними тестами.
package brokerretry

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// IsTransient — транзиентна ли ошибка брокерского gRPC-вызова. Транзиентные коды
// (Unavailable/DeadlineExceeded/Canceled/ResourceExhausted) ретраятся; прочие grpc-коды и не-gRPC ошибки —
// фатальны (одна попытка). При ctx.Done — false: не маскируем остановку ретраем. Проходит по
// pkg/errors Cause()-цепочке, чтобы распознать grpc-статус под обёрткой.
func IsTransient(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	for err != nil {
		if st, ok := grpcstatus.FromError(err); ok {
			switch st.Code() {
			case codes.Unavailable, codes.DeadlineExceeded, codes.Canceled, codes.ResourceExhausted:
				return true
			}
			return false // определённый non-transient grpc-код — окончательный ответ
		}
		if c, ok := err.(interface{ Cause() error }); ok {
			err = c.Cause()
			continue
		}
		return false
	}
	return false
}

// Retry выполняет брокерский вызов fn с терпением к транзиентным флагам: до attempts попыток с
// экспоненциальным backoff (base→×2, cap), прерывая по ctx.Done или на фатальной (non-transient) ошибке.
// Возвращает результат успешной попытки; при исчерпании — последнюю ошибку; при стопе по ctx.Done —
// ctx.Err(). logger — Warn о каждой ретраируемой попытке (nil → молча). after — инжектируемый таймер для
// детерминированных юнит-тестов (nil → time.After).
func Retry[T any](ctx context.Context, logger *zap.Logger, after func(time.Duration) <-chan time.Time,
	name string, attempts int, base, cap time.Duration,
	fn func(context.Context) (T, error)) (T, error) {
	if after == nil {
		after = time.After
	}
	var zero T
	var lastErr error
	backoff := base
	for i := 0; i < attempts; i++ {
		v, err := fn(ctx)
		if err == nil {
			return v, nil
		}
		lastErr = err
		if ctx.Err() != nil || !IsTransient(ctx, err) || i == attempts-1 {
			break
		}
		if logger != nil {
			logger.Warn("broker call transient failure, retrying",
				zap.String("call", name),
				zap.Int("attempt", i+1), zap.Int("max_attempts", attempts),
				zap.Duration("backoff", backoff), zap.Error(err))
		}
		select {
		case <-ctx.Done():
			// Остановка во время терпеливого вызова — возврат ctx.Err() (не последняя ошибка).
			return zero, ctx.Err()
		case <-after(backoff):
		}
		backoff *= 2
		if backoff > cap {
			backoff = cap
		}
	}
	return zero, lastErr
}
