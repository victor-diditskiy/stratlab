package client

import (
	"context"
	"errors"
	"testing"

	finam "github.com/Ruvad39/go-finam-grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestRetryUnauthenticated_RetriesAfterRefresh: первая попытка падает с Unauthenticated,
// затем реактивный JwtRefresh обновляет токен, и вторая попытка проходит. На клиенте с
// пустым token (но инициализированным TokenAgent, как в NewClient) JwtRefresh безопасно
// возвращает nil, поэтому сетевого вызова не происходит.
func TestRetryUnauthenticated_RetriesAfterRefresh(t *testing.T) {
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
