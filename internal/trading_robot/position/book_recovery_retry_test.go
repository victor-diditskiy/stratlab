package position

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// t-30 треб. 9 / AC-HAPPY.5 / AC-EDGE.6 / AC-ERR.1: ограниченный retry GetOrders при восстановлении.
// fakeOrders.failSeq/failGet + счётчик calls (helpers_test.go).

// TestBook_RecoverGetOrders_RetryTransientThenSuccess — AC-HAPPY.5: транзиентный DeadlineExceeded на
// GetOrders ретраится; через 1–2 попытки робот успешно стартует без ложного CRITICAL.
func TestBook_RecoverGetOrders_RetryTransientThenSuccess(t *testing.T) {
	positions := newPositionsWith("pos-o", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-o", "open-1", orders.OrderStatus_ORDER_STATUS_FILLED, "BUY", time.Now().UTC())}
	fo.failSeq = []error{
		status.Error(codes.DeadlineExceeded, "finam timeout"),
		nil, // следующая попытка успешна
	}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol),
		"транзиентный таймаут → retry → успех, без CRITICAL")
	require.Equal(t, 2, fo.calls, "GetOrders должен быть вызван 2 раза (1 транзиентный сбой + успех)")
}

// TestBook_RecoverGetOrders_NonRetryableSingleAttempt — AC-EDGE.6: не-retryable ошибка GetOrders
// выполняется ровно одной попыткой (без повторов) и эскалируется.
func TestBook_RecoverGetOrders_NonRetryableSingleAttempt(t *testing.T) {
	positions := newPositionsWith("pos-o", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.failSeq = []error{errors.New("internal server error"), nil}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	err := seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol)
	require.Error(t, err, "не-retryable ошибка эскалируется")
	require.Equal(t, 1, fo.calls, "не-retryable → одна попытка без повторов")
}

// TestBook_RecoverGetOrders_ExhaustedRetriesError — AC-ERR.1: устойчивая retryable ошибка GetOrders
// исчерпывает попытки → CRITICAL-эскалация после MaxAttempts вызовов.
func TestBook_RecoverGetOrders_ExhaustedRetriesError(t *testing.T) {
	positions := newPositionsWith("pos-o", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.failGet = status.Error(codes.Unavailable, "finam unavailable")
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	err := seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol)
	require.Error(t, err, "после исчерпания попыток → ошибка для эскалации")
	require.Equal(t, restoreOrdersMaxAttempts, fo.calls, "число вызовов = MaxAttempts (4)")
}

// TestBook_RecoverGetOrders_CtxCancelInterrupts — t-30: ретраи уважают ctx-отмену (не растягивают
// graceful-shutdown): при отменённом контексте retryable-ошибка прерывается после первой попытки.
func TestBook_RecoverGetOrders_CtxCancelInterrupts(t *testing.T) {
	positions := newPositionsWith("pos-o", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.failSeq = []error{status.Error(codes.Unavailable, "unavailable"), nil}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	err := seg.RestorePositions(ctx, "run-1", "acc-1", testSymbol)
	require.Error(t, err, "отменённый ctx → ошибка вместо продолжения ретраев")
	require.Equal(t, 1, fo.calls, "отменённый ctx прерывает ретраи после первой ошибки")
}
