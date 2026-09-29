//go:generate mockgen -destination=mock/account_streaming_mock.go -package=mock -source=$GOFILE

// account_streaming.go — транспорт потока счёта (t-35, require 2, AC-HAPPY.1).
//
// Интерфейс AccountStreaming — ВЫДЕЛЕННЫЙ стрим-контракт по образцу OrderStreaming (order_stream),
// НЕ расширяющий унарный AccountService (services.go не меняем, require 2/constraints «Структура»).
// Реальная проводка — RealAccountStreaming поверх вендорного finam.Client.NewAccountStream*; адаптер
// нормализует брокерский GetAccountResponse в доменный AccountState (proto наружу не протаскивается).
package account_stream

import (
	"context"

	finam "github.com/Ruvad39/go-finam-grpc"
	"go.uber.org/zap"
)

// AccountStreaming — транспорт потока счёта (прод: RealAccountStreaming; тест: мок).
// NewAccountStream открывает поток счёта accountID и возвращает handle для Start/Close + канал
// нормализованных AccountState. Канал закрывается на терминальном выходе стрима или ctx.Done —
// провайдер по закрытию канала переподключается (reconnect ≤ MaxAttempts).
type AccountStreaming interface {
	NewAccountStream(ctx context.Context, accountID string) (AccountStreamHandle, <-chan *AccountState)
}

// AccountStreamHandle — управление одним открытым потоком счёта.
type AccountStreamHandle interface {
	Start()
	Close()
}

// accountStreamHandleCloser — вендорный *finam.AccountStream, приведённый к AccountStreamHandle
// (Start/Close — жизнь стрима; reconnect внутри вендора, границу попыток владеет провайдер).
type accountStreamHandleCloser struct{ s *finam.AccountStream }

func (h accountStreamHandleCloser) Start() { h.s.Start() }
func (h accountStreamHandleCloser) Close() { h.s.Close() }

// RealAccountStreaming — транспорт AccountStreaming поверх finam.Client (прод-проводка).
type RealAccountStreaming struct {
	client *finam.Client
	logger *zap.Logger
}

// NewRealAccountStreaming создаёт адаптер потока счёта для реального finam.Client.
func NewRealAccountStreaming(client *finam.Client, logger *zap.Logger) *RealAccountStreaming {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &RealAccountStreaming{client: client, logger: logger}
}

// NewAccountStream открывает поток счёта accountID и возвращает handle + канал AccountState.
// Под капотом — вендорный NewAccountStreamStreamWithChannel (канал респонсов) с нормализацией
// GetAccountResponse → доменный AccountState (FromProtoResponse, require 15). Канал НЕ закрывается
// вендором на транзиентных разрывах (вендор сам переподключается внутри); закрытие исходящего канала —
// по ctx.Done/Close, граница reconnect остаётся у провайдера (AC-HAPPY.1/AC-ERR.1).
func (a *RealAccountStreaming) NewAccountStream(ctx context.Context, accountID string) (AccountStreamHandle, <-chan *AccountState) {
	rawStream, rawCh := a.client.NewAccountStreamStreamWithChannel(ctx, accountID)
	h := accountStreamHandleCloser{s: rawStream}

	stateCh := make(chan *AccountState, 100)
	go func() {
		defer close(stateCh)
		for {
			select {
			case <-ctx.Done():
				return
			case resp, ok := <-rawCh:
				if !ok {
					return
				}
				st := FromProtoResponse(resp)
				if st == nil { // не шлём nil-срез
					continue
				}
				select {
				case stateCh <- st:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return h, stateCh
}
