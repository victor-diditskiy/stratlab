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

// TradeRawIntake — durable raw intake live-фактов до атрибуции (t-53, phase-2 task-2.1/2.2; REQ-001/003,
// CON-002/003). Опциональная зависимость (SetTradeRawIntake; DI — task-4.2): реализация
// (*raw_intake.Gateway).IntakeLive сама держит текущий live-проход счёта (source_kind=live,
// generation_id per live-сессия, CON-011) и только durable-сохраняет факт — без robot-эффектов (CON-003).
// nil — live-путь живёт по прежней семантике T-34 (intake не провязан).
type TradeRawIntake interface {
	IntakeLive(ctx context.Context, ev *events.TradeEvent) error
}

// TradeStreamHandler — обработчик событий сделок счёта (t-34). Реализует events.AccountTradeSubscriber;
// подписывается на TradeStreamProvider. Получает TradeEvent из очереди подписчика (single-writer-воркер
// провайдера) и маршрутизирует в ядро трейд-ленты.
type StoredTradeApplier interface {
	ApplyStored(context.Context, string, string) (bool, bool, error)
}

func (h *TradeStreamHandler) SetStoredTradeApplier(applier StoredTradeApplier) {
	h.storedApplier = applier
}

type TradeStreamHandler struct {
	storedApplier StoredTradeApplier
	applier       TradeApplier
	rawIntake     TradeRawIntake
	logger        *zap.Logger
}

// NewTradeStreamHandler создаёт обработчик потока сделок поверх ядра-applier (прод: *position.PositionBook;
// тест: фейк). logger необязателен.
func NewTradeStreamHandler(applier TradeApplier, logger *zap.Logger) *TradeStreamHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &TradeStreamHandler{applier: applier, logger: logger}
}

// SetTradeRawIntake подключает durable raw intake live-фактов (t-53, task-2.1; DI — task-4.2).
// Идемпотентно; nil — no-op (intake не провязан, прежняя семантика T-34 без изменений).
func (h *TradeStreamHandler) SetTradeRawIntake(in TradeRawIntake) {
	if in == nil {
		return
	}
	h.rawIntake = in
}

// SendTrade реализует events.AccountTradeSubscriber: применяет факт сделки к ядру трейд-ленты.
// Синхронный вызов в горутине воркера подписчика провайдера. Критический сбой персиста трейда
// логируется (ядро вернуло error); фасад/сверка эскалирует по своей политике.
func (h *TradeStreamHandler) SendTrade(ctx context.Context, ev *events.TradeEvent) {
	if ev == nil {
		h.logger.Debug("trade stream: nil event ignored")
		return
	}
	// Отказ durable intake запрещает эффект этого факта, но не следующего события.
	if h.rawIntake != nil {
		if err := h.rawIntake.IntakeLive(ctx, ev); err != nil {
			h.logger.Error("trade stream: raw intake refused apply", zap.String("account_id", ev.AccountID),
				zap.String("trade_id", ev.TradeID), zap.Error(err))
			return
		}
	}
	if h.storedApplier != nil {
		if _, _, err := h.storedApplier.ApplyStored(ctx, ev.AccountID, ev.TradeID); err != nil {
			h.logger.Error("trade stream: stored handoff failed", zap.Error(err))
		}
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
