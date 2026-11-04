package finam

import (
	"context"
	"sync"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
)

// TradeStream adapts one managed trade attempt to the legacy callback API.
type TradeStream struct {
	attempt *ManagedStream[*v1.AccountTrade]
	onTrade func(*v1.AccountTrade)
	bridge  sync.Once
	done    chan struct{}
}

func (c *Client) NewTradeStream(parent context.Context, accountID string, callback func(*v1.AccountTrade)) *TradeStream {
	s := c.NewTradeStreamWithCallback(parent, accountID, callback)
	s.Start()
	return s
}

func (c *Client) NewTradeStreamWithCallback(parent context.Context, accountID string, callback func(*v1.AccountTrade)) *TradeStream {
	return &TradeStream{attempt: c.NewTradeAttempt(parent, accountID, StreamIdentity{AccountID: accountID}), onTrade: callback, done: make(chan struct{})}
}

func (s *TradeStream) Start() {
	s.bridge.Do(func() { go s.forward() })
	_ = s.attempt.Start()
}

func (s *TradeStream) Close() {
	s.bridge.Do(func() { go s.forward() })
	_ = s.attempt.Close(context.Background())
	<-s.done
}

func (s *TradeStream) Done() <-chan StreamOutcome { return s.attempt.Done() }

func (s *TradeStream) forward() {
	defer close(s.done)
	for event := range s.attempt.Events() {
		if s.onTrade != nil {
			s.onTrade(event.Payload)
		}
	}
}
