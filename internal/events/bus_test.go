package events

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestBus(t *testing.T) *InMemoryBus {
	t.Helper()
	return NewInMemoryBus(zap.NewNop())
}

// recordingHandler собирает доставленные события в порядке получения.
func recordingHandler(mu *sync.Mutex, got *[]Event) Handler {
	return func(_ context.Context, ev Event) error {
		mu.Lock()
		defer mu.Unlock()
		*got = append(*got, ev)
		return nil
	}
}

func TestPublish_DeliversToSubscribedTopic(t *testing.T) {
	bus := newTestBus(t)
	var mu sync.Mutex
	var got []Event
	_, err := bus.Subscribe(TopicStrategySignal, recordingHandler(&mu, &got))
	require.NoError(t, err)

	sig := &StrategySignal{Intent: IntentOpen, Symbol: "CRU6@RTSX", RobotID: "robot-a"}
	require.NoError(t, bus.Publish(context.Background(), sig))

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, got, 1)
	assert.Same(t, sig, got[0])
}

func TestPublish_UnsubscribedTopic_NoOp(t *testing.T) {
	bus := newTestBus(t)
	var calls int
	_, err := bus.Subscribe(TopicStrategySignal, func(_ context.Context, _ Event) error {
		calls++
		return nil
	})
	require.NoError(t, err)

	// Публикуем событие на топик, где нет подписчиков — обработчики не вызываются, ошибок нет.
	require.NoError(t, bus.Publish(context.Background(), &ExecutionRequest{}))

	assert.Equal(t, 0, calls)
}

func TestPublish_MultipleSubscribers_AllReceive(t *testing.T) {
	bus := newTestBus(t)
	var mu sync.Mutex
	var got []Event
	const n = 3
	for i := 0; i < n; i++ {
		_, err := bus.Subscribe(TopicStrategySignal, recordingHandler(&mu, &got))
		require.NoError(t, err)
	}

	require.NoError(t, bus.Publish(context.Background(), &StrategySignal{RequestID: uuid.New()}))
	require.NoError(t, bus.Publish(context.Background(), &StrategySignal{RequestID: uuid.New()}))

	mu.Lock()
	defer mu.Unlock()
	assert.Len(t, got, n*2) // 3 подписчика × 2 события
}

func TestSubscribe_Unsubscribe_StopsDelivery(t *testing.T) {
	bus := newTestBus(t)
	var calls int
	sub, err := bus.Subscribe(TopicStrategySignal, func(_ context.Context, _ Event) error {
		calls++
		return nil
	})
	require.NoError(t, err)

	require.NoError(t, bus.Publish(context.Background(), &StrategySignal{}))
	sub.Unsubscribe()
	require.NoError(t, bus.Publish(context.Background(), &StrategySignal{}))

	assert.Equal(t, 1, calls)
}

func TestPublish_HandlerError_ContinuesOthersAndReturnsError(t *testing.T) {
	bus := newTestBus(t)
	var calls []string
	_, err := bus.Subscribe(TopicStrategySignal, func(_ context.Context, _ Event) error {
		calls = append(calls, "first")
		return errors.New("boom")
	})
	require.NoError(t, err)
	_, err = bus.Subscribe(TopicStrategySignal, func(_ context.Context, _ Event) error {
		calls = append(calls, "second")
		return nil
	})
	require.NoError(t, err)

	err = bus.Publish(context.Background(), &StrategySignal{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "boom")
	assert.Equal(t, []string{"first", "second"}, calls)
}

func TestPublish_SynchronousDelivery_RunsBeforeReturn(t *testing.T) {
	bus := newTestBus(t)
	var ran bool
	_, err := bus.Subscribe(TopicStrategySignal, func(_ context.Context, _ Event) error {
		ran = true // доступается только в горутине вызывающего (синхронно)
		return nil
	})
	require.NoError(t, err)

	require.NoError(t, bus.Publish(context.Background(), &StrategySignal{}))

	assert.True(t, ran, "синхронная доставка: обработчик завершился до возврата Publish")
}

func TestPublish_AutoStampsTimestamp(t *testing.T) {
	bus := newTestBus(t)
	sig := &StrategySignal{}
	before := time.Now().UTC()

	require.NoError(t, bus.Publish(context.Background(), sig))

	require.False(t, sig.Timestamp().IsZero(), "шина должна проставить время, если издатель не задал")
	assert.True(t, sig.Timestamp().After(before.Add(-time.Second)))
	assert.True(t, sig.Timestamp().Before(time.Now().UTC().Add(time.Second)))
}

func TestPublish_KeepsPreSetTimestamp(t *testing.T) {
	bus := newTestBus(t)
	want := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	sig := &StrategySignal{}
	sig.SetTimestamp(want)

	require.NoError(t, bus.Publish(context.Background(), sig))
	assert.Equal(t, want, sig.Timestamp())
}

func TestTopics_ResolveCorrectly(t *testing.T) {
	cases := []struct {
		name string
		ev   Event
		want string
	}{
		{"strategy.signal", &StrategySignal{}, TopicStrategySignal},
		{"execution.request", &ExecutionRequest{}, TopicExecutionRequest},
		{"execution.result", &ExecutionResult{}, TopicExecutionResult},
		{"position.updated", &PositionEvent{}, TopicPositionUpdated},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.ev.Topic())
		})
	}
}

func TestSubscribe_Validation(t *testing.T) {
	bus := newTestBus(t)
	_, err := bus.Subscribe("", func(_ context.Context, _ Event) error { return nil })
	require.Error(t, err)
	_, err = bus.Subscribe(TopicStrategySignal, nil)
	require.Error(t, err)
}

// TestConcurrentPublishSubscribe_NoRace проверяет отсутствие гонок при конкурентной
// доставке и модификации подписок под go test -race (AC-RACE.3).
func TestConcurrentPublishSubscribe_NoRace(t *testing.T) {
	bus := newTestBus(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sub, err := bus.Subscribe(TopicStrategySignal, func(_ context.Context, _ Event) error { return nil })
			require.NoError(t, err)
			defer sub.Unsubscribe()
			for j := 0; j < 200; j++ {
				_ = bus.Publish(ctx, &StrategySignal{RequestID: uuid.New()})
			}
		}()
	}
	wg.Wait()
}
