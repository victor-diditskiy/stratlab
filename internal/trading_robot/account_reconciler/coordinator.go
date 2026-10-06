// Package account_reconciler координирует process-wide источники восстановления счёта.
package account_reconciler

import (
	"context"
	"errors"
	"sync"
	"time"
)

type GenerationIdentity struct{ Auth, Transport, Subscription uint64 }
type Key struct {
	AccountID string
	Identity  GenerationIdentity
}

type SourceStatus uint8

const (
	SourcePending SourceStatus = iota
	SourceApplied
	SourceReadFailed
	SourceApplyFailed
	SourceIncomplete
	SourceCanceled
)

type SourceOutcome struct {
	Status  SourceStatus
	Applied bool
	Err     error
}

func (o SourceOutcome) Successful() bool { return o.Status == SourceApplied && o.Err == nil }

type Result struct {
	Key            Key
	Orders, Trades SourceOutcome
	Err            error
	Stale          bool
}

func (r Result) Successful() bool {
	return !r.Stale && r.Err == nil && r.Orders.Successful() && r.Trades.Successful()
}

type Source func(context.Context, string) SourceOutcome
type Config struct {
	Timeout    time.Duration
	Attempts   int
	RetryDelay time.Duration
}

type call struct {
	done   chan struct{}
	result Result
}
type Coordinator struct {
	mu             sync.Mutex
	calls          map[Key]*call
	config         Config
	current        func(string) GenerationIdentity
	orders, trades Source
}

func New(config Config, current func(string) GenerationIdentity, orders, trades Source) *Coordinator {
	if config.Timeout <= 0 {
		config.Timeout = 10 * time.Second
	}
	if config.Attempts <= 0 {
		config.Attempts = 1
	}
	return &Coordinator{config: config, current: current, orders: orders, trades: trades, calls: make(map[Key]*call)}
}

// CatchUp объединяет незавершённую работу по счёту и полной identity поколений.
func (c *Coordinator) CatchUp(ctx context.Context, key Key) Result {
	c.mu.Lock()
	if existing := c.calls[key]; existing != nil {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return Result{Key: key, Err: ctx.Err()}
		case <-existing.done:
			return existing.result
		}
	}
	work := &call{done: make(chan struct{})}
	c.calls[key] = work
	c.mu.Unlock()
	work.result = c.run(ctx, key)
	c.mu.Lock()
	delete(c.calls, key)
	close(work.done)
	c.mu.Unlock()
	return work.result
}

func (c *Coordinator) run(parent context.Context, key Key) Result {
	result := Result{Key: key, Orders: SourceOutcome{Status: SourcePending}, Trades: SourceOutcome{Status: SourcePending}}
	ctx, cancel := context.WithTimeout(parent, c.config.Timeout)
	defer cancel()
	for attempt := 0; attempt < c.config.Attempts; attempt++ {
		if ctx.Err() != nil {
			result.Err = ctx.Err()
			break
		}
		if c.current != nil && c.current(key.AccountID) != key.Identity {
			result.Stale = true
			result.Err = errors.New("account generation changed")
			break
		}
		if result.Orders.Status != SourceApplied && result.Orders.Status != SourceIncomplete {
			result.Orders = runSource(ctx, c.orders, key.AccountID)
			if ctx.Err() != nil {
				result.Orders = SourceOutcome{Status: SourceCanceled, Err: ctx.Err()}
			}
		}
		if ctx.Err() == nil && (c.current == nil || c.current(key.AccountID) == key.Identity) && result.Trades.Status != SourceApplied && result.Trades.Status != SourceIncomplete {
			result.Trades = runSource(ctx, c.trades, key.AccountID)
			if ctx.Err() != nil {
				result.Trades = SourceOutcome{Status: SourceCanceled, Err: ctx.Err()}
			}
		} else if ctx.Err() != nil {
			result.Trades = SourceOutcome{Status: SourceCanceled, Err: ctx.Err()}
		} else if c.current != nil && c.current(key.AccountID) != key.Identity {
			result.Stale = c.current != nil && c.current(key.AccountID) != key.Identity
		}
		if ctx.Err() != nil {
			result.Err = ctx.Err()
			break
		}
		if c.current != nil && c.current(key.AccountID) != key.Identity {
			result.Stale = true
			result.Err = errors.New("account generation changed")
			break
		}
		if result.Orders.Successful() && result.Trades.Successful() {
			break
		}
		if result.Orders.Status == SourceIncomplete && (result.Trades.Successful() || result.Trades.Status == SourceIncomplete) ||
			result.Trades.Status == SourceIncomplete && result.Orders.Successful() {
			break
		}
		if attempt+1 < c.config.Attempts && c.config.RetryDelay > 0 {
			t := time.NewTimer(c.config.RetryDelay)
			select {
			case <-ctx.Done():
				if !t.Stop() {
					<-t.C
				}
			case <-t.C:
			}
		}
	}
	if !result.Successful() && result.Err == nil && !result.Stale {
		result.Err = errors.New("account catch-up incomplete")
	}
	return result
}

func runSource(ctx context.Context, source Source, account string) SourceOutcome {
	if source == nil {
		return SourceOutcome{Status: SourceReadFailed, Err: errors.New("source is not configured")}
	}
	if err := ctx.Err(); err != nil {
		return SourceOutcome{Status: SourceCanceled, Err: err}
	}
	outcome := source(ctx, account)
	if outcome.Status == SourceApplied {
		outcome.Applied = true
	}
	return outcome
}
