package client

import (
	"context"
	"errors"
	"sync"

	finam "github.com/victor-diditskiy/go-finam-grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrAuthManagerClosed = errors.New("auth manager is closed")

// AuthRefresher описывает минимальный интерфейс обновления credentials.
type AuthRefresher interface {
	JwtRefresh(context.Context) error
}

type AuthClient interface {
	AuthRefresher
	Close() error
}

type authRefreshFlight struct {
	done       chan struct{}
	base       uint64
	generation uint64
	err        error
	waiters    int
	changed    chan struct{}
	cancel     context.CancelFunc
}

// AuthManager сериализует refresh и ведёт поколения credentials для client views.
// Замена транспорта и допуск RPC принадлежат внешней transport boundary.
type AuthManager struct {
	mu         sync.Mutex
	client     AuthClient
	generation uint64
	flight     *authRefreshFlight
	closed     bool
	closeDone  chan struct{}
	closeErr   error
	changes    chan uint64
}

func NewAuthManager(client AuthClient, initialGeneration uint64) *AuthManager {
	return &AuthManager{
		client: client, generation: initialGeneration, closeDone: make(chan struct{}), changes: make(chan uint64, 1),
	}
}

func (m *AuthManager) Generation() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.generation
}

func (m *AuthManager) Changes() <-chan uint64 { return m.changes }

func (m *AuthManager) Refresh(ctx context.Context) (uint64, error) {
	return m.RefreshAfter(ctx, m.Generation())
}

// RefreshAfter выполняет один refresh для вызовов, наблюдавших одно failed generation.
// Успешный конкурентный refresh используется повторно без обновления credentials.
func (m *AuthManager) RefreshAfter(ctx context.Context, observed uint64) (uint64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	for {
		m.mu.Lock()
		if m.closed {
			m.mu.Unlock()
			return 0, ErrAuthManagerClosed
		}
		if m.generation > observed {
			generation := m.generation
			m.mu.Unlock()
			return generation, nil
		}
		if m.generation < observed {
			generation := m.generation
			m.mu.Unlock()
			return generation, errors.New("observed auth generation is from the future")
		}
		if flight := m.flight; flight != nil && flight.base == observed {
			flight.waiters++
			close(flight.changed)
			flight.changed = make(chan struct{})
			m.mu.Unlock()
			select {
			case <-flight.done:
				return flight.generation, flight.err
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}
		flightCtx, cancel := context.WithCancel(ctx)
		flight := &authRefreshFlight{
			done: make(chan struct{}), base: observed, waiters: 1, changed: make(chan struct{}), cancel: cancel,
		}
		m.flight = flight
		client := m.client
		m.mu.Unlock()

		var err error
		if client == nil {
			err = errors.New("auth client is nil")
		} else {
			err = client.JwtRefresh(flightCtx)
		}
		cancel()

		m.mu.Lock()
		if err == nil && m.closed {
			err = ErrAuthManagerClosed
		}
		if err == nil {
			m.generation++
			m.publishGenerationLocked()
		}
		flight.generation = m.generation
		flight.err = err
		if m.flight == flight {
			m.flight = nil
		}
		flight.cancel = nil
		close(flight.done)
		generation := m.generation
		m.mu.Unlock()
		return generation, err
	}
}

func (m *AuthManager) publishGenerationLocked() {
	select {
	case m.changes <- m.generation:
	default:
		select {
		case <-m.changes:
		default:
		}
		m.changes <- m.generation
	}
}

func (m *AuthManager) Close(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	m.mu.Lock()
	if !m.closed {
		m.closed = true
		flight := m.flight
		if flight != nil && flight.cancel != nil {
			flight.cancel()
		}
		go m.finishClose(flight)
	}
	done := m.closeDone
	m.mu.Unlock()
	select {
	case <-done:
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *AuthManager) finishClose(flight *authRefreshFlight) {
	if flight != nil {
		<-flight.done
	}
	var err error
	if m.client != nil {
		err = m.client.Close()
	}
	m.mu.Lock()
	m.closeErr = err
	close(m.closeDone)
	close(m.changes)
	m.mu.Unlock()
}

// RetryUnauthenticated — legacy helper для повторяемых read-only unary RPC. При ошибке
// Unauthenticated библиотечный фоновый рефрешер обновил бы токен лишь на ближайшем тике,
// поэтому здесь реактивно вызывается finam.Client.JwtRefresh и повторяется чтение.
//
// Важно: не передавать сюда mutating RPC: ошибка после отправки запроса не доказывает,
// что брокер не применил эффект, поэтому такой вызов нельзя автоматически повторять.
// Свежий JWT для unary RPC берётся PerRPCCredentials при установке запроса. Открытые сервер-стриминговые потоки
// требуют новой подписки после смены auth generation.
//
// retries — сколько повторов после первого вызова (рекомендуется 1: первая попытка + одна
// после обновления токена). Возвращает ошибку последней попытки; если сам JwtRefresh падает —
// возвращается исходная ошибка Unauthenticated.
func RetryUnauthenticated(ctx context.Context, c *finam.Client, retries int, call func() error) error {
	var err error
	for attempt := 0; attempt <= retries; attempt++ {
		if attempt > 0 {
			// Не смогли перевыпустить токен — возвращаем исходную ошибку, не зацикливаясь.
			if rerr := c.JwtRefresh(ctx); rerr != nil {
				return err
			}
		}
		err = call()
		if err == nil {
			return nil
		}
		if status.Code(err) != codes.Unauthenticated {
			return err
		}
	}
	return err
}
