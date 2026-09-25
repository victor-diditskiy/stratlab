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

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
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
	applier OrderApplier
	logger  *zap.Logger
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
	if err := h.applier.ApplyOrderState(ctx, *ev); err != nil {
		h.logger.Error("order stream: failed to apply order state",
			zap.String("order_id", ev.OrderID), zap.String("comment", ev.Comment), zap.Error(err))
	}
}
