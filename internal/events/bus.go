package events

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/pkg/errors"
	"go.uber.org/zap"
)

// Handler обрабатывает событие, доставленное подписчику.
type Handler func(ctx context.Context, ev Event) error

// Subscription управляет жизненным циклом одной подписки.
type Subscription interface {
	// Unsubscribe отменяет подписку: обработчик перестаёт получать события.
	Unsubscribe()
}

type subscription struct {
	unsub func()
}

func (s *subscription) Unsubscribe() { s.unsub() }

type subscriber struct {
	id      uint64
	topic   string
	handler Handler
}

// InMemoryBus — синхронная, детерминированная in-memory шина событий (треб. 4, V-21).
//
// Доставка синхронная (та же горутина): Publish вызывает обработчики подписчиков в порядке
// регистрации. Это намеренно — цепочка Signal→PM→Executor→Result детерминирована и
// исполняется в одном вызове, что минимизирует риск гонок и регресса (AC-HAPPY.10).
// Неподписанные топики — no-op (треб. 7). Подписчиков нет у position.updated (A2).
//
// TODO(robot-refactoring): async delivery — out of scope T-21. Перевод на асинхронную
// доставку (очередь/горутина на топик execution.result или целиком) — отдельная задача;
// до этого синхронная доставка и корректный порядок блокировок PM (V-20, треб. 31) обязательны.
type InMemoryBus struct {
	logger *zap.Logger

	mu        sync.RWMutex
	subs      map[string]map[uint64]*subscriber
	nextSubID uint64
}

// NewInMemoryBus создаёт синхронную in-memory шину (треб. 4, 29a).
func NewInMemoryBus(logger *zap.Logger) *InMemoryBus {
	return &InMemoryBus{
		logger: logger,
		subs:   make(map[string]map[uint64]*subscriber),
	}
}

// Publish доставляет событие всем подписчикам его топика синхронно, в порядке регистрации
// (треб. 4, V-21). Неподписанные топики — no-op (возвращает nil). Логирует публикацию и
// латентность обработки по топикам на уровне debug (29i/29j).
func (b *InMemoryBus) Publish(ctx context.Context, ev Event) error {
	start := time.Now()
	topic := ev.Topic()

	stampIfZero(ev)

	b.logger.Debug("event publish", zap.String("topic", topic))

	var firstErr error
	for _, h := range b.handlersOf(topic) {
		if err := h(ctx, ev); err != nil && firstErr == nil {
			firstErr = errors.Wrapf(err, "event handler failed, topic %s", topic)
		}
	}

	b.logger.Debug("event processed",
		zap.String("topic", topic),
		zap.Int64("duration_ms", time.Since(start).Milliseconds()),
	)
	return firstErr
}

// handlersOf возвращает снимок обработчиков топика под RLock (короткая секция).
func (b *InMemoryBus) handlersOf(topic string) []Handler {
	b.mu.RLock()
	defer b.mu.RUnlock()

	m := b.subs[topic]
	if len(m) == 0 {
		return nil
	}
	// Доставка — в порядке регистрации (треб. 4, V-21): nextSubID монотонно растёт, поэтому сортируем
	// ключи по id. Ранее обход map давал случайный порядок (Go-итерация map), что ломало
	// TestPublish_HandlerError_ContinuesOthersAndReturnsError и контракт «в порядке регистрации».
	ids := make([]uint64, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]Handler, 0, len(m))
	for _, id := range ids {
		out = append(out, m[id].handler)
	}
	return out
}

// Subscribe регистрирует обработчик на топик. На один топик можно зарегистрировать несколько
// обработчиков; каждая подписка управляется собственной Subscription.
func (b *InMemoryBus) Subscribe(topic string, h Handler) (Subscription, error) {
	if topic == "" {
		return nil, errors.New("topic is required")
	}
	if h == nil {
		return nil, errors.New("handler is required")
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	b.nextSubID++
	id := b.nextSubID
	if b.subs[topic] == nil {
		b.subs[topic] = make(map[uint64]*subscriber)
	}
	b.subs[topic][id] = &subscriber{id: id, topic: topic, handler: h}

	return &subscription{unsub: func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.subs[topic], id)
	}}, nil
}

// stampIfZero проставляет на событие время публикации, если издатель не задал его.
func stampIfZero(ev Event) {
	if !ev.Timestamp().IsZero() {
		return
	}
	type tsSetter interface{ SetTimestamp(time.Time) }
	if s, ok := ev.(tsSetter); ok {
		s.SetTimestamp(time.Now().UTC())
	}
}
