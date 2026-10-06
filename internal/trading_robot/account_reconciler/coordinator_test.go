package account_reconciler

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func applied(context.Context, string) SourceOutcome { return SourceOutcome{Status: SourceApplied} }

func TestCatchUpSharesCompleteKey(t *testing.T) {
	var calls atomic.Int32
	gate := make(chan struct{})
	block := func(context.Context, string) SourceOutcome {
		calls.Add(1)
		<-gate
		return SourceOutcome{Status: SourceApplied}
	}
	c := New(Config{Timeout: time.Second, Attempts: 1}, nil, block, applied)
	key := Key{AccountID: "a", Identity: GenerationIdentity{Auth: 1, Transport: 2, Subscription: 3}}
	var wg sync.WaitGroup
	results := make(chan Result, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- c.CatchUp(context.Background(), key) }()
	}
	deadline := time.Now().Add(time.Second)
	for calls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	close(gate)
	wg.Wait()
	close(results)
	for r := range results {
		if !r.Successful() {
			t.Fatalf("catch-up failed: %+v", r)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("order source called %d times", got)
	}
}

func TestCatchUpFencesChangedGeneration(t *testing.T) {
	var active atomic.Uint64
	active.Store(1)
	c := New(Config{Timeout: time.Second, Attempts: 1}, func(string) GenerationIdentity { return GenerationIdentity{Auth: active.Load()} }, func(context.Context, string) SourceOutcome {
		active.Store(2)
		return SourceOutcome{Status: SourceApplied}
	}, applied)
	r := c.CatchUp(context.Background(), Key{AccountID: "a", Identity: GenerationIdentity{Auth: 1}})
	if r.Successful() || !r.Stale {
		t.Fatalf("expected stale outcome: %+v", r)
	}
}

func TestCatchUpDoesNotMergeDifferentGenerationIdentity(t *testing.T) {
	var calls atomic.Int32
	gate := make(chan struct{})
	read := func(ctx context.Context, _ string) SourceOutcome {
		calls.Add(1)
		select {
		case <-gate:
		case <-ctx.Done():
		}
		return SourceOutcome{Status: SourceApplied}
	}
	c := New(Config{Timeout: time.Second, Attempts: 1}, nil, read, applied)
	first := make(chan Result, 1)
	go func() {
		first <- c.CatchUp(context.Background(), Key{AccountID: "same", Identity: GenerationIdentity{Auth: 1, Transport: 2, Subscription: 3}})
	}()
	deadline := time.Now().Add(time.Second)
	for calls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	second := make(chan Result, 1)
	go func() {
		second <- c.CatchUp(context.Background(), Key{AccountID: "same", Identity: GenerationIdentity{Auth: 1, Transport: 2, Subscription: 4}})
	}()
	deadline = time.Now().Add(time.Second)
	for calls.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if calls.Load() != 2 {
		close(gate)
		t.Fatalf("different subscription generation shared work: source calls=%d", calls.Load())
	}
	close(gate)
	if !(<-first).Successful() || !(<-second).Successful() {
		t.Fatal("both isolated catch-ups should complete")
	}
}

func TestCatchUpReportsSourceFailure(t *testing.T) {
	c := New(Config{Timeout: time.Second, Attempts: 1}, nil, func(context.Context, string) SourceOutcome { return SourceOutcome{Status: SourceApplyFailed} }, applied)
	r := c.CatchUp(context.Background(), Key{AccountID: "a"})
	if r.Successful() || r.Orders.Status != SourceApplyFailed {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestCatchUpPreservesReadAndIncompleteOutcomes(t *testing.T) {
	calls := atomic.Int32{}
	c := New(Config{Timeout: time.Second, Attempts: 4}, nil,
		func(context.Context, string) SourceOutcome {
			calls.Add(1)
			return SourceOutcome{Status: SourceReadFailed}
		},
		func(context.Context, string) SourceOutcome {
			calls.Add(1)
			return SourceOutcome{Status: SourceIncomplete, Applied: true}
		},
	)
	r := c.CatchUp(context.Background(), Key{AccountID: "a"})
	if r.Successful() || r.Orders.Status != SourceReadFailed || r.Trades.Status != SourceIncomplete || !r.Trades.Applied {
		t.Fatalf("source outcomes were lost: %+v", r)
	}
	if calls.Load() != 5 {
		t.Fatalf("incomplete source should be cached while read failure retries; calls=%d", calls.Load())
	}
}

func TestCatchUpIsolatesKeysAndStopsAtDeadline(t *testing.T) {
	var calls atomic.Int32
	started := make(chan struct{}, 1)
	blocked := func(ctx context.Context, _ string) SourceOutcome {
		calls.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		<-ctx.Done()
		return SourceOutcome{Status: SourceCanceled, Err: ctx.Err()}
	}
	c := New(Config{Timeout: 25 * time.Millisecond, Attempts: 1}, nil, blocked, applied)
	first := make(chan Result, 1)
	go func() { first <- c.CatchUp(context.Background(), Key{AccountID: "one"}) }()
	<-started
	second := c.CatchUp(context.Background(), Key{AccountID: "two"})
	if second.Successful() || calls.Load() != 2 {
		t.Fatalf("different keys were merged: calls=%d result=%+v", calls.Load(), second)
	}
	result := <-first
	if result.Successful() || result.Orders.Status != SourceCanceled {
		t.Fatalf("deadline outcome missing: %+v", result)
	}
	if result.Err != context.DeadlineExceeded {
		t.Fatalf("expected deadline result, got %v", result.Err)
	}
}
