package events

import (
	"context"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
)

// TradeEvent — факт сделки счёта (t-34, фаза 2, task-2.1, треб. 8/13; R4.1/§10). Приходит со стрима
// сделок (TradeStreamProvider) либо из fallback-проверки GetTrades — единый живой инпут трейд-ленты.
// Несёт источник истины брокера: id сделки (de-дуп по trade_id), id заявки (атрибуция), цену и объём
// исполнения. Единый автор метрик позиции (profit/цены/слайппедж) — трейд-лента (треб. 8), поэтому
// событие несёт фактические цену/объём, а не суррогаты.
//
// Поля следуют контракту R4.1/§10: цена — float64, размер — decimal.Decimal (дробные лоты не теряют
// дробь). Side — чисто хранение направления сделки (в атрибуции/классификации не участвует, Ревизия 3).
//
// От обработчика не зависит (пакет events не знает про позиционную книгу): обработчик
// (ApplyTrade) разбирает атрибуцию по связи order_id ↔ локальная finam_orders (приоритет, AC-HAPPY.3)
// с фолбэком на метку Comment (AC-HAPPY.4) и классифицирует вход/выход по open/close_order_id.
// TradeSourcePass фиксируется reader до очереди, чтобы reconnect не менял provenance.
// GenerationID nil означает явно отсутствующий provenance legacy события.
type TradeSourcePass struct {
	AccountID    string
	GenerationID *string
}

type TradeEvent struct {
	SourcePass *TradeSourcePass // nil: legacy источник без capture перед очередью

	RawNumbers *RawTradeNumbers // nil: legacy payload без доказательства исходной точности

	AccountID  string          // счёт, к которому относится сделка (контекст подписки)
	TradeID    string          // биржевой id сделки — глобально уникален (de-дуп трейд-ленты, AC-EDGE.12)
	OrderID    string          // биржевой id заявки (связка с order-стримом/локальной finam_orders)
	Comment    string          // метка robotID:positionID:side (12g)
	Symbol     string          // символ инструмента
	Side       v1.Side         // направление сделки (только хранение, Ревизия 3)
	Price      float64         // цена исполнения (R4.1: цена — float)
	Size       decimal.Decimal // объём сделки (R4.1/§10: размер — decimal, дробные лоты)
	TransactAt time.Time       // момент исполнения сделки
}

// AccountTradeSubscriber — подписчик событий сделок счёта (аналог AccountOrderSubscriber заявок; t-34,
// фаза 2). Обработчик трейд-ленты (ApplyTrade, фаза 4+) подписывается через TradeStreamProvider на поток
// сделок счёта; провайдер доставляет TradeEvent через очередь/воркера на подписчика. SendTrade обязана
// вернуться (ack) — синхронный вызов в горутине воркера подписчика.
type AccountTradeSubscriber interface {
	SendTrade(ctx context.Context, ev *TradeEvent)
}

// PartialTradeBatchError сохраняет принятые строки даже при ошибке в другой строке batch.
type PartialTradeBatchError struct {
	Trades []*TradeEvent
	Cause  error
}

func (e *PartialTradeBatchError) Error() string { return "partial trade batch: " + e.Cause.Error() }
func (e *PartialTradeBatchError) Unwrap() error { return e.Cause }
