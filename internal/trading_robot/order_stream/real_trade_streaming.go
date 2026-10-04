// real_trade_streaming.go — реальный транспорт потока сделок счёта (t-34, фаза 2, task-2.3; треб. 8/13).
// Реализует order_stream.TradeStreaming поверх finam.Client.NewTradeStreamWithCallback (Ruvad39):
// callback вендорного TradeStream конвертируется в канал TradeEvent (по образцу RealOrderStreaming /
// RealClientAdapter.NewBarStreamWithChannel в price/provider/adapter.go). Сделки атрибутируются
// обработчиком трейд-ленты (ApplyTrade, фаза 4) по связи order_id/local finam_orders; пакет order_stream
// лишь доставляет факт (Comment переносится как метка robotID:positionID:side, 12g).
//
// Вендорный TradeStream (Ruvad39 v0.8.1) сам переподключается внутри (backoff до 50с); закрытие канала
// провайдером (Close) либо терминальный выход вендора (shouldTerminate) — границы reconnect остаются у
// провайдера (accountStream.reconnect по своему таймауту/попыткам), как в RealOrderStreaming.
package order_stream

import (
	"context"
	"fmt"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/Ruvad39/go-finam-grpc"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
)

// tradeStreamHandleCloser — вендорный *finam.TradeStream, приведённый к TradeStreamHandle.
type tradeStreamHandleCloser struct{ s *finam.TradeStream }

func (h tradeStreamHandleCloser) Start() { h.s.Start() }
func (h tradeStreamHandleCloser) Close() { h.s.Close() }

// RealTradeStreaming — транспорт TradeStreaming поверх finam.Client (прод-проводка).
type RealTradeStreaming struct {
	client *finam.Client
	logger *zap.Logger
}

// NewRealTradeStreaming создаёт адаптер потока сделок счёта для реального finam.Client.
func NewRealTradeStreaming(client *finam.Client, logger *zap.Logger) *RealTradeStreaming {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &RealTradeStreaming{client: client, logger: logger}
}

// NewTradeStream открывает поток сделок указанного счёта и возвращает handle + канал TradeEvent.
// Под капотом — вендорный TradeStreamWithCallback с конвертацией AccountTrade → TradeEvent
// (id сделки, заявки, метка comment, цена float, размер decimal, направление, время).
func (a *RealTradeStreaming) NewTradeStream(ctx context.Context, accountID string) (TradeStreamHandle, <-chan *events.TradeEvent) {
	evCh := make(chan *events.TradeEvent, 100)
	convertedCh := make(chan *events.TradeEvent, 100)

	stream := a.client.NewTradeStreamWithCallback(ctx, accountID, a.eventCallback(ctx, accountID, evCh))
	h := tradeStreamHandleCloser{s: stream}

	// Мост callback → исходящий канал: закрываем convertedCh, когда вендорский стрим завершился
	// (ctx отменён / Close); граница reconnect/попыток остаётся у провайдера.
	go func() {
		defer close(convertedCh)
		for {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-evCh:
				if !ok {
					return
				}
				select {
				case convertedCh <- ev:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return h, convertedCh
}

// ToTradeEvent — экспортируемая конвертация AccountTrade → TradeEvent (t-34, фаза 5). Используется
// и стримом сделок (NewTradeStream), и восстановлением исполнений заявок (position.ReconcileFromTrades,
// task-5.1): единый источник преобразования вендорной сделки в событие трейд-ленты.
func ToTradeEvent(accID string, t *v1.AccountTrade) *events.TradeEvent {
	ev, _ := ValidateTradeEvent(accID, t)
	return ev
}

// ValidateTradeEvent проверяет обязательный AccountTrade.AccountId до conversion/stamping.
func ValidateTradeEvent(accID string, t *v1.AccountTrade) (*events.TradeEvent, error) {
	if t == nil {
		return nil, nil
	}
	if t.GetAccountId() == "" || t.GetAccountId() != accID {
		return nil, fmt.Errorf("trade payload account %q does not match request account %q", t.GetAccountId(), accID)
	}
	return convertTrade(accID, t), nil
}

// convertTrade приводит брокерскую сделку AccountTrade к TradeEvent (only нужные поля для трейд-ленты).
// Цена — float64 (R4.1), размер — decimal.Decimal (§10): дробные лоты переносятся без потери. Nil-trade
// не шлём; отсутствующий размер — decimal.Zero (не nil-указатель, decimal-арифметика безопасна).
func convertTrade(accID string, t *v1.AccountTrade) *events.TradeEvent {
	if t == nil {
		return nil
	}
	ev := &events.TradeEvent{
		AccountID: accID,
		TradeID:   t.GetTradeId(),
		OrderID:   t.GetOrderId(),
		Comment:   t.GetComment(),
		Symbol:    t.GetSymbol(),
		Side:      t.GetSide(),
	}
	if ts := t.GetTimestamp(); ts != nil {
		ev.TransactAt = ts.AsTime().UTC()
	}
	if t.GetPrice() != nil && t.GetPrice().GetValue() != "" {
		if d, err := decimal.NewFromString(t.GetPrice().GetValue()); err == nil {
			ev.Price, _ = d.Float64()
		}
	}
	if t.GetSize() != nil && t.GetSize().GetValue() != "" {
		if d, err := decimal.NewFromString(t.GetSize().GetValue()); err == nil {
			ev.Size = d
			return ev
		}
	}
	ev.Size = decimal.Zero
	return ev
}

// eventCallback связывает scope подписки с каждым payload до диагностики и доставки.
func (a *RealTradeStreaming) eventCallback(ctx context.Context, accountID string, evCh chan<- *events.TradeEvent) func(*v1.AccountTrade) {
	return func(t *v1.AccountTrade) {
		ev, err := ValidateTradeEvent(accountID, t)
		if err != nil {
			a.logger.Warn("trade stream payload account mismatch", zap.String("account", accountID), zap.Error(err))
			return
		}
		if ev != nil {
			select {
			case evCh <- ev:
			case <-ctx.Done():
			}
		}
	}
}
