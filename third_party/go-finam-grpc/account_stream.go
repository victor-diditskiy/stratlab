package finam

import (
	"context"
	"sync"

	accounts_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
)

// AccountStream adapts one managed account attempt to the legacy callback/channel API.
type AccountStream struct {
	attempt     *ManagedStream[*accounts_service.GetAccountResponse]
	onAccount   func(*accounts_service.GetAccountResponse)
	dataChannel chan *accounts_service.GetAccountResponse
	bridge      sync.Once
	done        chan struct{}
}

func (c *Client) NewAccountStream(parent context.Context, accountID string, callback func(*accounts_service.GetAccountResponse)) *AccountStream {
	s := c.NewAccountStreamWithCallback(parent, accountID, callback)
	s.Start()
	return s
}

func (c *Client) NewAccountStreamWithCallback(parent context.Context, accountID string, callback func(*accounts_service.GetAccountResponse)) *AccountStream {
	return &AccountStream{attempt: c.NewAccountAttempt(parent, accountID, StreamIdentity{AccountID: accountID}), onAccount: callback, done: make(chan struct{})}
}

func (c *Client) NewAccountStreamStreamWithChannel(parent context.Context, accountID string) (*AccountStream, chan *accounts_service.GetAccountResponse) {
	s := &AccountStream{attempt: c.NewAccountAttempt(parent, accountID, StreamIdentity{AccountID: accountID}), dataChannel: make(chan *accounts_service.GetAccountResponse, 100), done: make(chan struct{})}
	return s, s.dataChannel
}

func (s *AccountStream) Start() {
	s.bridge.Do(func() { go s.forward() })
	_ = s.attempt.Start()
}

func (s *AccountStream) Close() {
	s.bridge.Do(func() { go s.forward() })
	_ = s.attempt.Close(context.Background())
	<-s.done
}

func (s *AccountStream) Done() <-chan StreamOutcome { return s.attempt.Done() }

func (s *AccountStream) forward() {
	defer close(s.done)
	if s.dataChannel != nil {
		defer close(s.dataChannel)
	}
	for event := range s.attempt.Events() {
		if s.dataChannel != nil {
			select {
			case s.dataChannel <- event.Payload:
			case <-s.attempt.ctx.Done():
				return
			}
		}
		if s.onAccount != nil {
			s.onAccount(event.Payload)
		}
	}
}
