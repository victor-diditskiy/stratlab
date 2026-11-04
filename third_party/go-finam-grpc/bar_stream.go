package finam

import (
	"context"
	"sync"

	marketdata_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
)

// BarStream adapts one managed bar attempt to the legacy callback/channel API.
type BarStream struct {
	attempt *ManagedStream[*Bar]
	onBar   BarFunc
	barChan chan *Bar
	bridge  sync.Once
	done    chan struct{}
}

func (c *Client) NewBarStream(parent context.Context, symbol string, timeframe marketdata_service.TimeFrame, callback func(bar *Bar)) *BarStream {
	s := c.NewBarStreamWithCallback(parent, symbol, timeframe, callback)
	s.Start()
	return s
}

func (c *Client) NewBarStreamWithCallback(parent context.Context, symbol string, timeframe marketdata_service.TimeFrame, callback func(bar *Bar)) *BarStream {
	return &BarStream{attempt: c.NewBarAttempt(parent, symbol, timeframe, StreamIdentity{}), onBar: callback, done: make(chan struct{})}
}

func (c *Client) NewBarStreamWithChannel(parent context.Context, symbol string, timeframe marketdata_service.TimeFrame) (*BarStream, chan *Bar) {
	s := &BarStream{attempt: c.NewBarAttempt(parent, symbol, timeframe, StreamIdentity{}), barChan: make(chan *Bar, 100), done: make(chan struct{})}
	return s, s.barChan
}

func (s *BarStream) Start() {
	s.bridge.Do(func() { go s.forward() })
	_ = s.attempt.Start()
}

func (s *BarStream) Close() {
	s.bridge.Do(func() { go s.forward() })
	_ = s.attempt.Close(context.Background())
	<-s.done
}

func (s *BarStream) Done() <-chan StreamOutcome { return s.attempt.Done() }

func (s *BarStream) forward() {
	defer close(s.done)
	if s.barChan != nil {
		defer close(s.barChan)
	}
	for event := range s.attempt.Events() {
		if s.barChan != nil {
			select {
			case s.barChan <- event.Payload:
			case <-s.attempt.ctx.Done():
				return
			}
		}
		if s.onBar != nil {
			s.onBar(event.Payload)
		}
	}
}
