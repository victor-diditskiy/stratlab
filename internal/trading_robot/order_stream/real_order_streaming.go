// real_order_streaming.go — реальный транспорт потока заявок счёта (t-32, разд. 4, треб. 23-24).
// Реализует order_stream.OrderStreaming поверх finam.Client.NewOrderStreamWithCallback (Ruvad39):
// callback вендорного OrderStream конвертируется в канал OrderStateEvent (по образцу
// RealClientAdapter.NewBarStreamWithChannel в price/provider/adapter.go). Канал НЕ закрывается
// вендором на транзиентных ошибках (вендор сам переподключается внутри с backoff до 50с); закрытие
// канала провайдером (Close) либо терминальный выход вендора (runs до shouldTerminate → callback
// больше не зовётся; живого сигнала закрытия нет, поэтому привилегия закрытия — у провайдера:
// accountStream.reconnect по своему таймауту/попыткам) — границы reconnect остаются у провайдера.
package order_stream

import (
	"context"
	"errors"
	"fmt"

	orders_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/Ruvad39/go-finam-grpc"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// orderStreamHandleCloser — вендорный *finam.OrderStream, приведённый к OrderStreamHandle.
type orderStreamHandleCloser struct{ s *finam.OrderStream }

func (h orderStreamHandleCloser) Start() { h.s.Start() }
func (h orderStreamHandleCloser) Close() { h.s.Close() }

// RealOrderStreaming — транспорт OrderStreaming поверх finam.Client (прод-проводка).
type RealOrderStreaming struct {
	client *finam.Client
	logger *zap.Logger
}

// NewRealOrderStreaming создаёт адаптер потока заявок счёта для реального finam.Client.
func NewRealOrderStreaming(client *finam.Client, logger *zap.Logger) *RealOrderStreaming {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &RealOrderStreaming{client: client, logger: logger}
}

// NewOrderStream открывает поток заявок указанного счёта и возвращает handle + канал OrderStateEvent.
// Под капотом — вендорный OrderStreamWithCallback с конвертацией OrderState → OrderStateEvent
// (извлечение метки comment, статуса, исполненного объёма и временных меток для OrderStreamHandler).
func (a *RealOrderStreaming) NewOrderStream(ctx context.Context, accountID string) (OrderStreamHandle, <-chan *events.OrderStateEvent) {
	evCh := make(chan *events.OrderStateEvent, 100)
	convertedCh := make(chan *events.OrderStateEvent, 100)

	stream := a.client.NewOrderStreamWithCallback(ctx, accountID, a.eventCallback(ctx, accountID, evCh))
	h := orderStreamHandleCloser{s: stream}

	// Мост callback → исходящий канал: закрываем convertedCh, когда вендорский transport завершился
	// (ctx отменён / Close). Вендор не сигналит о shouldTerminate в канал напрямую, поэтому закрытие
	// исходящего канала — по ctx/Close; граница recconnect/попыток остаётся у провайдера.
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

// convertOrderState приводит брокерский OrderState к OrderStateEvent (only нужные поля для Handler).
// Комментарий (метка robotID:positionID:side) копируется, чтобы атрибуция осталась у handler'а
// (пакет order_stream знает формат метки, но не владеет реестром роботов). Nil дер не шлём.
func convertOrderState(accID string, st *orders_service.OrderState) *events.OrderStateEvent {
	ev, _ := validateAndConvertOrderState(accID, st)
	return ev
}

// validateAndConvertOrderState проверяет account вложенного Order до stamping subscription scope.
// OrderState без Order — допустимая форма протокола; её scope задаёт проверенная подписка.
func validateAndConvertOrderState(accID string, st *orders_service.OrderState) (*events.OrderStateEvent, error) {
	if st == nil {
		return nil, nil
	}
	if order := st.GetOrder(); order != nil {
		if order.GetAccountId() == "" || order.GetAccountId() != accID {
			return nil, fmt.Errorf("order payload account %q does not match subscription account %q", order.GetAccountId(), accID)
		}
	}
	ev := &events.OrderStateEvent{
		AccountID: accID,
		OrderID:   st.GetOrderId(),
		ExecID:    st.GetExecId(), // raw operation ID from OrderStream; diagnostics only, not order identity
		Status:    st.GetStatus(),
	}
	if st.GetOrder() != nil {
		ev.Comment = st.GetOrder().GetComment()
	}
	if v := st.GetExecutedQuantity(); v != nil {
		filled, err := types.ParseOptionalQuantity(&v.Value, accID, "live_order_stream", true)
		if err != nil {
			var failure *types.QuantityFailure
			if errors.As(err, &failure) {
				failure.OrderID = st.GetOrderId()
				failure.ExecID = st.GetExecId()
			}
			return nil, err
		}
		ev.FilledQuantity = filled
	}
	if ts := st.GetTransactAt(); ts != nil {
		ev.TransactAt = ts.AsTime().UTC()
	}
	if ts := st.GetAcceptAt(); ts != nil {
		ev.AcceptAt = ts.AsTime().UTC()
	}
	return ev, nil
}

// eventCallback связывает scope подписки с каждым payload до диагностики и доставки.
func (a *RealOrderStreaming) eventCallback(ctx context.Context, accountID string, evCh chan<- *events.OrderStateEvent) func(*orders_service.OrderState) {
	return func(st *orders_service.OrderState) {
		ev, err := validateAndConvertOrderState(accountID, st)
		if err != nil {
			var failure *types.QuantityFailure
			if errors.As(err, &failure) {
				ev = &events.OrderStateEvent{AccountID: accountID, OrderID: st.GetOrderId(), ExecID: st.GetExecId(), QuantityFailure: failure}
				select {
				case evCh <- ev:
				case <-ctx.Done():
				}
				return
			}
			a.logger.Warn("order stream payload account mismatch", zap.String("account", accountID), zap.Error(err))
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
