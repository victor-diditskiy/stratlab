// order_stream_handler.go — OrderStreamHandler: потребитель OrderStreamProvider через
// AccountOrderSubscriber (t-32, разд. 4, треб. 26-29). Для каждого события заявки счёта маршрутизирует
// его в ядро PositionBook (ApplyOrderState): атрибуция по метке comment=robotID:positionID:side,
// неизвестная/чужой/непарсящаяся метка → ignore (AC-EDGE-STREAM.1), применение — идемпотентное/
// монотонное (single-author: стрим — владелец open/closed), вторая позиция не создаётся (реплей 27).
//
// Handler — единый на счёт (подписывается на общий order stream один раз); эскалацию критического
// сбоя персиста перехода выполняет ядро/фасад робота (ядро возвращает error, handler логирует).
package order_stream

import (
	"context"
	stderrors "errors"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// OrderApplier — ядро, применяющее факты заявок к позициям (реализация: *position.PositionBook).
// Вынесено интерфейсом, чтобы order_stream не зависел от position-представления и тестировался в изоляции.
type OrderApplier interface {
	ApplyOrderState(ctx context.Context, ev events.OrderStateEvent) error
}

// OrderStreamHandler — обработчик событий заявок счёта (t-32, треб. 26). Реализует
// events.AccountOrderSubscriber; подписывается на OrderStreamProvider. Получает OrderStateEvent
// из очереди подписчика (single-writer-воркер провайдера) и маршрутизирует в ядро книги.
type OrderStreamHandler struct {
	applier           OrderApplier
	logger            *zap.Logger
	onQuantityFailure func(context.Context, *types.QuantityFailure)
}

// SetOnQuantityFailure устанавливает process-level приёмник validation failure до старта стрима.
func (h *OrderStreamHandler) SetOnQuantityFailure(handler func(context.Context, *types.QuantityFailure)) {
	h.onQuantityFailure = handler
}

// NewOrderStreamHandler создаёт обработчик стрима заявок поверх ядра-applier (прод: *position.PositionBook;
// тест: фейк). logger необязателен.
func NewOrderStreamHandler(applier OrderApplier, logger *zap.Logger) *OrderStreamHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &OrderStreamHandler{applier: applier, logger: logger}
}

// SendOrderState реализует events.AccountOrderSubscriber: применяет факт заявки к ядру книги.
// Возврата-ack: синхронный вызов в горутине воркера подписчика провайдера. Критический сбой персиста
// перехода логируется (ядро вернуло error); фасад робота эскалирует по своей политике.
func (h *OrderStreamHandler) SendOrderState(ctx context.Context, ev *events.OrderStateEvent) {
	if ev == nil {
		h.logger.Debug("order stream: nil event ignored")
		return
	}
	if ev.QuantityFailure != nil {
		if h.onQuantityFailure != nil {
			h.onQuantityFailure(ctx, ev.QuantityFailure)
		} else {
			h.logger.Error("order stream: invalid filled quantity has no production receiver",
				zap.String("account", ev.QuantityFailure.AccountID),
				zap.String("source", ev.QuantityFailure.Source),
				zap.String("order_id", ev.QuantityFailure.OrderID),
				zap.String("exec_id", ev.QuantityFailure.ExecID),
				zap.String("reason", ev.QuantityFailure.Reason))
		}
		return
	}
	if err := h.applier.ApplyOrderState(ctx, *ev); err != nil {
		fields := []zap.Field{
			zap.String("event_source", "order_stream"),
			zap.String("account_id", ev.AccountID),
			zap.String("order_id", ev.OrderID), zap.String("exec_id", ev.ExecID),
			zap.String("comment", ev.Comment), zap.String("broker_status", ev.Status.String()),
			zap.String("filled_quantity", ev.FilledQuantity.Value.String()),
			zap.Bool("filled_quantity_present", ev.FilledQuantity.Present),
			zap.Time("transact_at", ev.TransactAt), zap.Time("accept_at", ev.AcceptAt),
		}
		var identityErr *types.IdentityError
		if stderrors.As(err, &identityErr) && identityErr.Diagnostics != nil {
			d := identityErr.Diagnostics
			fields = append(fields,
				zap.String("position_id", d.PositionID), zap.String("robot_id", d.RobotID), zap.String("run_id", d.RunID),
				zap.String("symbol", d.Symbol), zap.String("side", d.Side), zap.String("identity_id", d.IdentityID),
				zap.String("incoming_order_id", d.IncomingOrderID),
				zap.String("canonical_order_id", d.CanonicalOrderID),
				zap.String("mismatch_field", d.MismatchField),
				zap.String("expected_value", d.ExpectedValue), zap.String("actual_value", d.ActualValue))
		}
		fields = append(fields, zap.Error(err))
		h.logger.Error("order stream: failed to apply order state", fields...)
	}
}
