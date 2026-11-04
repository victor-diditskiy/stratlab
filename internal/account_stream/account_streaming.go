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
	"time"

	accounts_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	finam "github.com/victor-diditskiy/go-finam-grpc"
	"go.uber.org/zap"
)

// AccountStreaming — транспорт потока счёта (прод: RealAccountStreaming; тест: мок).
// NewAccountStream открывает поток счёта accountID и возвращает handle для Start/Close + канал
// нормализованных AccountState. Канал закрывается на терминальном выходе стрима или ctx.Done —
// провайдер по закрытию канала переподключается (reconnect ≤ MaxAttempts).
type AccountStreaming interface {
	NewAccountStream(ctx context.Context, accountID string) (AccountStreamHandle, <-chan *AccountFrame)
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
	client        *finam.Client
	logger        *zap.Logger
	generation    func(string) GenerationIdentity
	streamFactory func(context.Context, string) (AccountStreamHandle, <-chan *accounts_service.GetAccountResponse)
}

// NewRealAccountStreaming создаёт адаптер потока счёта для реального finam.Client.
func NewRealAccountStreaming(client *finam.Client, logger *zap.Logger) *RealAccountStreaming {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &RealAccountStreaming{
		client: client, logger: logger,
	}
}

// SetGenerationProvider подключает владельца t-41. Identity считывается один раз при открытии
// конкретного stream handle и остаётся неизменной для всех кадров этого handle, включая late frames.
func (a *RealAccountStreaming) SetGenerationProvider(provider func(string) GenerationIdentity) {
	a.generation = provider
}

// NewAccountStream открывает поток счёта accountID и возвращает handle + канал AccountState.
// Под капотом — вендорный NewAccountStreamStreamWithChannel (канал респонсов) с нормализацией
// GetAccountResponse → доменный AccountState (FromProtoResponse, require 15). Канал НЕ закрывается
// вендором на транзиентных разрывах (вендор сам переподключается внутри); закрытие исходящего канала —
// по ctx.Done/Close, граница reconnect остаётся у провайдера (AC-HAPPY.1/AC-ERR.1).
func (a *RealAccountStreaming) NewAccountStream(ctx context.Context, accountID string) (AccountStreamHandle, <-chan *AccountFrame) {
	identity := GenerationIdentity{}
	if a.generation != nil {
		identity = a.generation(accountID)
	}
	if a.streamFactory == nil {
		attemptIdentity := finam.StreamIdentity{
			AccountID: accountID, AuthGeneration: identity.AuthGeneration,
			TransportGeneration: identity.TransportGeneration, SubscriptionGeneration: identity.SubscriptionGeneration,
		}
		attempt := a.client.NewAccountAttempt(ctx, accountID, attemptIdentity)
		stateCh := make(chan *AccountFrame, 100)
		go func() {
			defer close(stateCh)
			for event := range attempt.Events() {
				state := FromProtoResponse(event.Payload)
				if state == nil {
					continue
				}
				frame := &AccountFrame{State: state, Identity: identity, ReceivedAt: event.ReceivedAt}
				select {
				case stateCh <- frame:
				case <-ctx.Done():
					return
				}
			}
		}()
		return finam.NewManagedStreamHandle(attempt), stateCh
	}

	var h AccountStreamHandle
	var rawCh <-chan *accounts_service.GetAccountResponse
	h, rawCh = a.streamFactory(ctx, accountID)

	stateCh := make(chan *AccountFrame, 100)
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
				receivedAt := time.Now().UTC()
				st := FromProtoResponse(resp)
				if st == nil { // не шлём nil-срез
					continue
				}
				frame := &AccountFrame{State: st, Identity: identity, ReceivedAt: receivedAt}
				select {
				case stateCh <- frame:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return h, stateCh
}
