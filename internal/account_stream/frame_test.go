package account_stream

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestApplyAccountFramePublishesCoherentReadAndDedupAck(t *testing.T) {
	events := &fakeEvents{}
	reducer := NewAccountReducer("acc-frame", events, &fakeSnapshots{})
	reducer.SetGenerationIdentity(GenerationIdentity{AuthGeneration: 3, TransportGeneration: 7, SubscriptionGeneration: 11})
	reducer.Start()
	defer reducer.Stop()
	received := time.Now().Add(-time.Minute).UTC()
	input := &AccountFrame{State: frame("10"), Identity: GenerationIdentity{AuthGeneration: 3, TransportGeneration: 7, SubscriptionGeneration: 11}, ReceivedAt: received}
	outcome, err := reducer.ApplyAccountFrame(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, ApplyPersisted, outcome)
	first := reducer.ReadAccountState()
	require.True(t, first.Fresh)
	require.Equal(t, received, first.ReceivedAt)
	require.Equal(t, input.Identity, first.Identity)
	require.Equal(t, uint64(1), first.Version)
	require.True(t, first.AppliedAt.After(received))
	first.State.Equity = first.State.Equity.Add(decimal.NewFromInt(5))
	require.Equal(t, "10", reducer.ReadAccountState().State.Equity.String(), "typed read возвращает копию canonical state")

	frame2 := &AccountFrame{State: frame("10"), Identity: input.Identity, ReceivedAt: received.Add(time.Second)}
	outcome, err = reducer.ApplyAccountFrame(context.Background(), frame2)
	require.NoError(t, err)
	require.Equal(t, ApplyDeduplicated, outcome)
	second := reducer.ReadAccountState()
	require.Equal(t, first.Version, second.Version)
	require.Equal(t, received.Add(time.Second), second.ReceivedAt)
	require.Equal(t, 1, events.count(), "dedup frame must not persist another event")

	for _, oldIdentity := range []GenerationIdentity{
		{AuthGeneration: 2, TransportGeneration: 7, SubscriptionGeneration: 11},
		{AuthGeneration: 3, TransportGeneration: 6, SubscriptionGeneration: 11},
		{AuthGeneration: 3, TransportGeneration: 7, SubscriptionGeneration: 10},
	} {
		old := &AccountFrame{State: frame("99"), Identity: oldIdentity, ReceivedAt: received.Add(2 * time.Second)}
		outcome, err = reducer.ApplyAccountFrame(context.Background(), old)
		require.Error(t, err)
		require.Equal(t, ApplyRejected, outcome)
		third := reducer.ReadAccountState()
		require.Equal(t, second.Version, third.Version)
		require.Equal(t, second.ReceivedAt, third.ReceivedAt)
		require.Equal(t, 1, events.count())
	}
	reducer.SetGenerationIdentity(GenerationIdentity{AuthGeneration: 3, TransportGeneration: 7, SubscriptionGeneration: 12})
	current := reducer.ReadAccountState()
	require.False(t, current.Fresh)
	require.Equal(t, input.Identity, current.Identity, "payload evidence retains the generation of its frame")
	require.Equal(t, uint64(12), current.CurrentIdentity.SubscriptionGeneration)
}

func TestApplyAccountFramePersistFailureAndCancellationDoNotAck(t *testing.T) {
	events := &fakeEvents{errOnNext: true}
	reducer := NewAccountReducer("acc-failure", events, &fakeSnapshots{})
	reducer.Start()
	defer reducer.Stop()
	outcome, err := reducer.ApplyAccountFrame(context.Background(), &AccountFrame{State: frame("10"), ReceivedAt: time.Now().UTC()})
	require.Error(t, err)
	require.Equal(t, ApplyRejected, outcome)
	read := reducer.ReadAccountState()
	require.False(t, read.Fresh)
	require.Zero(t, read.Version)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	outcome, err = reducer.ApplyAccountFrame(ctx, &AccountFrame{State: frame("11")})
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, ApplyRejected, outcome)
	require.False(t, reducer.ReadAccountState().Fresh)
}
