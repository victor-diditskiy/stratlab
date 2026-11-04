package finam

import (
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"
)

func TestManagedStreamPublishesIdentityAndOneTerminalOutcome(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)
	identity := StreamIdentity{AccountID: "account-a", AuthGeneration: 2, TransportGeneration: 3, SubscriptionGeneration: 4}
	var calls atomic.Int64
	stream := NewManagedStream(context.Background(), ManagedStreamConfig[int]{
		Source: "trade", Identity: identity, Buffer: 1, Now: func() time.Time { return now },
		Subscribe: func(context.Context) (StreamRecv[int], error) {
			return func(context.Context) (int, error) {
				if calls.Add(1) == 1 {
					return 7, nil
				}
				return 0, io.EOF
			}, nil
		},
	})
	if err := stream.Start(); err != nil {
		t.Fatal(err)
	}
	if err := stream.Start(); err != nil {
		t.Fatal(err)
	}

	event, ok := <-stream.Events()
	if !ok {
		t.Fatal("expected one event")
	}
	if event.Payload != 7 || event.ReceivedAt != now || event.Identity != identity {
		t.Fatalf("unexpected event: %+v", event)
	}
	if _, ok := <-stream.Events(); ok {
		t.Fatal("events channel must close before terminal outcome")
	}
	outcome, ok := <-stream.Done()
	if !ok || outcome.Reason != StreamRemoteEOF || outcome.Source != "trade" || outcome.Identity != identity {
		t.Fatalf("unexpected terminal outcome: %+v, open=%v", outcome, ok)
	}
	if _, ok := <-stream.Done(); ok {
		t.Fatal("expected exactly one terminal outcome")
	}
	if err := stream.Start(); !errors.Is(err, ErrStreamClosed) {
		t.Fatalf("Start after terminal: got %v, want ErrStreamClosed", err)
	}
}

func TestManagedStreamOverflowTerminatesTheAttempt(t *testing.T) {
	t.Parallel()

	var value atomic.Int64
	stream := NewManagedStream(context.Background(), ManagedStreamConfig[int]{
		Source: "account", Buffer: 1,
		Subscribe: func(context.Context) (StreamRecv[int], error) {
			return func(context.Context) (int, error) { return int(value.Add(1)), nil }, nil
		},
	})
	if err := stream.Start(); err != nil {
		t.Fatal(err)
	}
	if _, ok := <-stream.Events(); !ok {
		t.Fatal("expected buffered first event")
	}
	outcome := <-stream.Done()
	if outcome.Reason != StreamOverflow || !errors.Is(outcome.Err, ErrStreamOverflow) {
		t.Fatalf("unexpected overflow result: %+v", outcome)
	}
}

func TestManagedStreamCloseBeforeStartIsIdempotent(t *testing.T) {
	t.Parallel()

	stream := NewManagedStream(context.Background(), ManagedStreamConfig[int]{Source: "bar"})
	if err := stream.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := stream.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if stream.State() != StreamClosed {
		t.Fatalf("state = %s, want %s", stream.State(), StreamClosed)
	}
	if _, ok := <-stream.Events(); ok {
		t.Fatal("events must be closed")
	}
	outcome, ok := <-stream.Done()
	if !ok || outcome.Reason != StreamShutdown {
		t.Fatalf("unexpected close outcome: %+v, open=%v", outcome, ok)
	}
	if err := stream.Start(); !errors.Is(err, ErrStreamClosed) {
		t.Fatalf("Start after Close: got %v, want ErrStreamClosed", err)
	}
}

func TestManagedStreamConcurrentCloseCancelsReceiveOnce(t *testing.T) {
	t.Parallel()

	var receiveCalls atomic.Int64
	receiverStarted := make(chan struct{})
	stream := NewManagedStream(context.Background(), ManagedStreamConfig[int]{
		Source: "order",
		Subscribe: func(context.Context) (StreamRecv[int], error) {
			return func(ctx context.Context) (int, error) {
				receiveCalls.Add(1)
				close(receiverStarted)
				<-ctx.Done()
				return 0, ctx.Err()
			}, nil
		},
	})
	if err := stream.Start(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-receiverStarted:
	case <-time.After(time.Second):
		t.Fatal("receiver did not start")
	}
	var closeErrors atomic.Int64
	var closers [2]chan struct{}
	for i := range closers {
		closers[i] = make(chan struct{})
		go func(done chan struct{}) {
			defer close(done)
			if err := stream.Close(context.Background()); err != nil {
				closeErrors.Add(1)
			}
		}(closers[i])
	}
	for _, done := range closers {
		<-done
	}
	if closeErrors.Load() != 0 || receiveCalls.Load() != 1 || stream.State() != StreamClosed {
		t.Fatalf("close errors=%d receive calls=%d state=%s", closeErrors.Load(), receiveCalls.Load(), stream.State())
	}
	if outcome := <-stream.Done(); outcome.Reason != StreamShutdown {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestManagedStreamCloseWaitsForTerminalOutcomePublication(t *testing.T) {
	t.Parallel()

	terminalTimestamp := make(chan struct{})
	continueFinish := make(chan struct{})
	var nowCalls atomic.Int64
	var receiveCalls atomic.Int64
	stream := NewManagedStream(context.Background(), ManagedStreamConfig[int]{
		Source: "bar", Buffer: 1,
		Now: func() time.Time {
			if nowCalls.Add(1) == 2 {
				close(terminalTimestamp)
				<-continueFinish
			}
			return time.Now()
		},
		Subscribe: func(context.Context) (StreamRecv[int], error) {
			return func(context.Context) (int, error) {
				if receiveCalls.Add(1) == 1 {
					return 1, nil
				}
				return 0, io.EOF
			}, nil
		},
	})
	if err := stream.Start(); err != nil {
		t.Fatal(err)
	}
	if _, ok := <-stream.Events(); !ok {
		t.Fatal("expected event")
	}
	<-terminalTimestamp

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := stream.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Close() error = %v, want deadline exceeded while outcome is unpublished", err)
	}
	close(continueFinish)
	if outcome := <-stream.Done(); outcome.Reason != StreamRemoteEOF {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
	if err := stream.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}
