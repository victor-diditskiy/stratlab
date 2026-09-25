package client

import (
	"context"

	finam "github.com/Ruvad39/go-finam-grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RetryUnauthenticated выполняет call (через замыкание, захватывающее результат). При ошибке
// Unauthenticated библиотечный фоновый рефрешер обновил бы токен лишь на ближайшем тике
// (default 12 мин; см. factory.go — выставлен 1 мин), поэтому, чтобы не ждать таймера,
// здесь реактивно дёргаем finam.Client.JwtRefresh и повторяем вызов.
//
// Важно: работает только для unary RPC (размещение заявки, чтение заявок, история свечей) —
// свежий JWT берётся PerRPCCredentials в момент установки запроса. Для уже открытых
// сервер-стриминговых потоков авторизация закреплена при подписке, поэтому их восстанавливает
// собственный reconnect-цикл библиотеки (а интервал рефреша 1 мин минимизирует мёртвое окно).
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
