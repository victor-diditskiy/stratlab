// trade_stream_handler.go — TradeStreamHandler: потребитель TradeStreamProvider через
// AccountTradeSubscriber (t-34, фаза 2, треб. 8/13; проводка в фазе 6). Для каждого события сделки
// счёта маршрутизирует его в ядро трейд-ленты PositionBook (ApplyTrade): атрибуция по order_id →
// локальная finam_orders с фолбэком на метку comment=robotID:positionID:side, сторонние/чужой →
// ignore (AC-EDGE.8), применение идемпотентное по trade_id (AC-EDGE.10). Единый автор агрегирующих
// метрик позиции — трейд-лента (треб. 8/20).
//
// Handler — единый на счёт (подписывается на общий поток сделок один раз); критический сбой персиста
// трейда логируется (ядро вернуло error) — эскалацию фатального персиста выполняет ядро/фасад.
package order_stream

import (
	"context"
	stderrors "errors"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// TradeApplier — ядро, принимающее факты исполнений (реализация: *position.PositionBook).
// Вынесено интерфейсом, чтобы order_stream не зависел от position-представления и тестировался в изоляции.
type TradeApplier interface {
	ApplyTrade(ctx context.Context, ev *events.TradeEvent) error
}

// TradeStreamHandler — обработчик событий сделок счёта (t-34). Реализует events.AccountTradeSubscriber;
// подписывается на TradeStreamProvider. Получает TradeEvent из очереди подписчика (single-writer-воркер
// провайдера) и маршрутизирует в ядро трейд-ленты.
type TradeStreamHandler struct {
	applier TradeApplier
	logger  *zap.Logger
}

// NewTradeStreamHandler создаёт обработчик потока сделок поверх ядра-applier (прод: *position.PositionBook;
// тест: фейк). logger необязателен.
func NewTradeStreamHandler(applier TradeApplier, logger *zap.Logger) *TradeStreamHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &TradeStreamHandler{applier: applier, logger: logger}
}

// SendTrade реализует events.AccountTradeSubscriber: применяет факт сделки к ядру трейд-ленты.
// Синхронный вызов в горутине воркера подписчика провайдера. Критический сбой персиста трейда
// логируется (ядро вернуло error); фасад/сверка эскалирует по своей политике.
func (h *TradeStreamHandler) SendTrade(ctx context.Context, ev *events.TradeEvent) {
	if ev == nil {
		h.logger.Debug("trade stream: nil event ignored")
		return
	}
	if err := h.applier.ApplyTrade(ctx, ev); err != nil {
		fields := []zap.Field{
			zap.String("event_source", "trade_stream"),
			zap.String("account_id", ev.AccountID),
			zap.String("trade_id", ev.TradeID), zap.String("order_id", ev.OrderID),
			zap.String("comment", ev.Comment),
		}
		var contentConflict *types.ContentConflictError
		if stderrors.As(err, &contentConflict) && len(contentConflict.Mismatches) > 0 {
			fields = append(fields, zap.Any("content_mismatches", contentConflict.Mismatches))
		}
		fields = append(fields, zap.Error(err))
		h.logger.Error("trade stream: failed to apply trade", fields...)
	}
}
