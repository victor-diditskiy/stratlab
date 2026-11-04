package client

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	finam "github.com/victor-diditskiy/go-finam-grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestRetryUnauthenticated_RetriesAfterRefresh: первая попытка падает с Unauthenticated,
// затем реактивный JwtRefresh обновляет токен, и вторая попытка проходит. На клиенте с
// пустым token (но инициализированным TokenAgent, как в NewClient) JwtRefresh безопасно
// возвращает nil, поэтому сетевого вызова не происходит.
func TestRetryUnauthenticated_RetriesAfterRefresh(t *testing.T) {
	t.Parallel()

	c := &finam.Client{TokenAgent: finam.NewTokenAgent()}
	calls := 0
	err := RetryUnauthenticated(context.Background(), c, 1, func() error {
		calls++
		if calls == 1 {
			return status.Error(codes.Unauthenticated, "Invalid access key")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("ожидался nil после refresh+retry, получено %v", err)
	}
	if calls != 2 {
		t.Errorf("ожидалось 2 вызова (1 + retry после refresh), получено %d", calls)
	}
}

// TestRetryUnauthenticated_NoRetryOnOtherError: некорректная ошибка (не Unauthenticated)
// не дублирует вызов и не трогает refresh.
func TestRetryUnauthenticated_NoRetryOnOtherError(t *testing.T) {
	t.Parallel()

	c := &finam.Client{TokenAgent: finam.NewTokenAgent()}
	calls := 0
	err := RetryUnauthenticated(context.Background(), c, 3, func() error {
		calls++
		return errors.New("boom")
	})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("ожидалась исходная ошибка 'boom', получена %v", err)
	}
	if calls != 1 {
		t.Errorf("при некорректной ошибке вызов должен быть один, получено %d", calls)
	}
}

// TestRetryUnauthenticated_BackoffBound: после Unauthenticated retry происходит столько раз,
// сколько задано (не больше retries), а итог — ошибка последней попытки.
func TestRetryUnauthenticated_BoundRetries(t *testing.T) {
	t.Parallel()

	c := &finam.Client{TokenAgent: finam.NewTokenAgent()}
	retries := 2 // всего попыток = retries + 1 = 3
	calls := 0
	err := RetryUnauthenticated(context.Background(), c, retries, func() error {
		calls++
		return status.Error(codes.Unauthenticated, "Invalid access key")
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("ожидался Unauthenticated на исходе, получен %v", err)
	}
	if calls != retries+1 {
		t.Errorf("ожидалось %d вызовов, получено %d", retries+1, calls)
	}
}

type blockingRefresher struct {
	calls   atomic.Int64
	closed  atomic.Int64
	started chan struct{}
	release chan struct{}
	err     error
}

func (r *blockingRefresher) Close() error {
	r.closed.Add(1)
	return nil
}

func (r *blockingRefresher) JwtRefresh(ctx context.Context) error {
	if r.calls.Add(1) == 1 {
		close(r.started)
	}
	select {
	case <-r.release:
		return r.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestAuthManagerRefreshAfterCoalescesConcurrentCallers(t *testing.T) {
	t.Parallel()

	refresher := &blockingRefresher{started: make(chan struct{}), release: make(chan struct{})}
	manager := NewAuthManager(refresher, 4)
	const callers = 8
	results := make(chan uint64, callers)
	errors := make(chan error, callers)
	start := make(chan struct{})
	var ready sync.WaitGroup
	ready.Add(callers)
	for range callers {
		go func() {
			ready.Done()
			<-start
			generation, err := manager.RefreshAfter(context.Background(), 4)
			results <- generation
			errors <- err
		}()
	}
	ready.Wait()
	close(start)
	select {
	case <-refresher.started:
	case <-time.After(time.Second):
		t.Fatal("refresh did not start")
	}
	waitForAuthRefreshWaiters(t, manager, callers)
	close(refresher.release)

	for range callers {
		if err := <-errors; err != nil {
			t.Fatalf("RefreshAfter() error = %v", err)
		}
		if generation := <-results; generation != 5 {
			t.Fatalf("generation = %d, want 5", generation)
		}
	}
	if calls := refresher.calls.Load(); calls != 1 {
		t.Fatalf("refresh calls = %d, want 1", calls)
	}
}

func TestAuthManagerRefreshAfterSharesFailure(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("refresh failed")
	refresher := &blockingRefresher{started: make(chan struct{}), release: make(chan struct{}), err: wantErr}
	manager := NewAuthManager(refresher, 2)
	const callers = 4
	results := make(chan error, callers)
	start := make(chan struct{})
	var ready sync.WaitGroup
	ready.Add(callers)
	for range callers {
		go func() {
			ready.Done()
			<-start
			_, err := manager.RefreshAfter(context.Background(), 2)
			results <- err
		}()
	}
	ready.Wait()
	close(start)
	select {
	case <-refresher.started:
	case <-time.After(time.Second):
		t.Fatal("refresh did not start")
	}
	waitForAuthRefreshWaiters(t, manager, callers)
	close(refresher.release)

	for range callers {
		if err := <-results; !errors.Is(err, wantErr) {
			t.Fatalf("RefreshAfter() error = %v, want %v", err, wantErr)
		}
	}
	if calls := refresher.calls.Load(); calls != 1 {
		t.Fatalf("refresh calls = %d, want 1", calls)
	}
	if generation := manager.Generation(); generation != 2 {
		t.Fatalf("generation = %d, want unchanged 2", generation)
	}
}

func TestAuthManagerCloseCancelsRefreshAndClosesClientOnce(t *testing.T) {
	t.Parallel()

	refresher := &blockingRefresher{started: make(chan struct{}), release: make(chan struct{})}
	manager := NewAuthManager(refresher, 6)
	refreshResult := make(chan error, 1)
	go func() {
		_, err := manager.RefreshAfter(context.Background(), 6)
		refreshResult <- err
	}()
	select {
	case <-refresher.started:
	case <-time.After(time.Second):
		t.Fatal("refresh did not start")
	}
	if err := manager.Close(context.Background()); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := <-refreshResult; !errors.Is(err, context.Canceled) {
		t.Fatalf("RefreshAfter() error = %v, want context canceled", err)
	}
	if err := manager.Close(context.Background()); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
	if calls := refresher.closed.Load(); calls != 1 {
		t.Fatalf("client close calls = %d, want 1", calls)
	}
}

func waitForAuthRefreshWaiters(t *testing.T, manager *AuthManager, want int) {
	t.Helper()
	timeout := time.NewTimer(time.Second)
	defer timeout.Stop()
	for {
		manager.mu.Lock()
		flight := manager.flight
		if flight == nil {
			manager.mu.Unlock()
			t.Fatal("auth refresh flight disappeared before release")
		}
		if flight.waiters == want {
			manager.mu.Unlock()
			return
		}
		changed := flight.changed
		waiters := flight.waiters
		manager.mu.Unlock()
		select {
		case <-changed:
		case <-timeout.C:
			t.Fatalf("auth refresh waiters = %d, want %d", waiters, want)
		}
	}
}
