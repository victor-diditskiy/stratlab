package finam

import (
	"context"
	"sync"

	orders_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
)

// OrderStream adapts one managed order attempt to the legacy callback API.
type OrderStream struct {
	attempt *ManagedStream[*orders_service.OrderState]
	onOrder func(*orders_service.OrderState)
	bridge  sync.Once
	done    chan struct{}
}

func (c *Client) NewOrderStream(parent context.Context, accountID string, callback func(*orders_service.OrderState)) *OrderStream {
	s := c.NewOrderStreamWithCallback(parent, accountID, callback)
	s.Start()
	return s
}

func (c *Client) NewOrderStreamWithCallback(parent context.Context, accountID string, callback func(*orders_service.OrderState)) *OrderStream {
	return &OrderStream{attempt: c.NewOrderAttempt(parent, accountID, StreamIdentity{AccountID: accountID}), onOrder: callback, done: make(chan struct{})}
}

func (s *OrderStream) Start() {
	s.bridge.Do(func() { go s.forward() })
	_ = s.attempt.Start()
}

func (s *OrderStream) Close() {
	s.bridge.Do(func() { go s.forward() })
	_ = s.attempt.Close(context.Background())
	<-s.done
}

func (s *OrderStream) Done() <-chan StreamOutcome { return s.attempt.Done() }

func (s *OrderStream) forward() {
	defer close(s.done)
	for event := range s.attempt.Events() {
		if s.onOrder != nil {
			s.onOrder(event.Payload)
		}
	}
}
