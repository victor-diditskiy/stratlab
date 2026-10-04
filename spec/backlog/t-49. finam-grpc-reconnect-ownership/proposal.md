# Proposal: Единое владение reconnect в go-finam-grpc (t-49)

Статус: SUPERSEDED — поглощена [t-41](../../t-41.%20price-stream-staleness-closing/proposal.md).
Актуализировано: 2026-09-30. Отдельные requirements/plan/реализация t-49 не создаются.
Поглощение относится к постановке и не означает выполнения перечисленных исправлений.

## Карта переноса в t-41

| Исходный раздел t-49 | Канонический раздел t-41 |
|---|---|
| ADR, ManagedStream, terminal outcome, безопасный lifecycle | §1.3 Managed streams и безопасный lifecycle |
| Единственный владелец retry, стабильность, классификация завершений | §1.4–1.5 Auth-recovery и координация retry |
| Массовые сбои, auth singleflight, circuit breaker | §1.4–1.5 |
| Логирование recovery | §3 Ограничение шума в логах |
| Проверки и migration Bar/Order/Trade/Account | §1.3 и §5 Проверки и сценарии |

Актуальный контракт: [managed transport t-41](../../t-41.%20price-stream-staleness-closing/proposal.md#managed-transport).
Все потребители generation/lifecycle ссылаются на t-41. Account catch-up принадлежит t-50,
обязательное закрытие — t-48. Прежнее разделение «внешний recovery в t-41, внутренний managed
transport отдельной t-49» отменено.

## Историческая постановка

Ниже сохранены основания и исходные требования для трассировки. При расхождении канонична t-41.

## Что нужно сделать

Нужно устранить конкуренцию между внутренним бесконечным reconnect библиотеки `go-finam-grpc` и внешними
reconnect/recovery-контурами приложения. Для одной подписки должен существовать ровно один владелец retry,
общего бюджета попыток, backoff и решения об эскалации. Поток обязан сообщать владельцу не только данные,
но и детерминированный terminal outcome с причиной завершения. `Unauthenticated` не должен повторяться со
старым JWT: он передаётся единому process-wide auth coordinator. Успешным reconnect считается только после
подтверждения стабильности нового потока, а не сразу после принятия `Subscribe*`. Lifecycle `Start/Close`
должен быть идемпотентным, отменяемым и свободным от self-deadlock, double-close и утечек goroutine.

Решение должно охватывать Bar, Order, Trade и Account streams. Его нужно реализовать через сопровождаемый
fork зависимости или безопасный wrapper/adapter с явно зафиксированным контрактом; ручная несопровождаемая
правка `vendor/` не считается завершённым решением.

## Зачем это нужно

Текущий `go-finam-grpc` сам бесконечно переподписывает streaming RPC. Одновременно process-level providers
приложения содержат собственный reconnect, unary RPC используют отдельный `RetryUnauthenticated`, а фоновые
сверки создают дополнительные retry. Эти контуры не обмениваются состоянием и умножают запросы при одном
физическом отказе.

Особенно опасен auth-сценарий: Order/Trade/Account streams одновременно получают
`Unauthenticated: Invalid access key`, после чего каждый независимо повторяет подписку с тем же JWT. Backoff
библиотеки сбрасывается до начальных двух секунд сразу после успешного вызова `Subscribe*`, ещё до первого
полезного сообщения. Если сервер принимает RPC и немедленно завершает его, задержка никогда не растёт —
возникают постоянные reconnect и лог-шторм.

Кроме того, при ошибке первичного `Subscribe*` библиотека вызывает блокирующий `Close()` из собственной
goroutine, а `Close()` ждёт её `done`. Это self-deadlock на самом пути восстановления. Внешние callback-
адаптеры не всегда получают сигнал о terminal exit внутреннего stream, поэтому ограниченный retry provider
может вообще не включиться. Гарантировать отсутствие зависаний и штормов настройкой backoff поверх этой
модели невозможно — требуется исправить границу владения transport lifecycle.

## Что уже известно о реализации

### 0. ADR границы зависимости

До реализации выбрать и зафиксировать один сопровождаемый вариант:

1. локальный adapter над generated raw gRPC clients, который выполняет ровно один `Subscribe*/Recv` и
   полностью отдаёт retry приложению;
2. versioned fork `go-finam-grpc` с публичным managed/no-auto-reconnect режимом и upstream-compatible
   тестами.

Обычный wrapper над текущим callback API недостаточен, если внутренняя библиотека продолжает бесконечный
retry, скрывает terminal outcome или может self-deadlock. ADR должен сравнить стоимость сопровождения,
совместимость Bar/Order/Trade/Account streams и план обновления generated protobuf-кода.

### 1. Целевой контракт stream

Внешний владелец должен получать канал событий и однократный результат завершения:

```go
type StreamTermination struct {
	Code       codes.Code
	Cause      error
	Generation uint64
}

type ManagedStream[T any] interface {
	Events() <-chan T
	Done() <-chan StreamTermination
	Start() error
	Close(ctx context.Context) error
}
```

`Done` завершается ровно один раз для EOF, gRPC-ошибки, явной отмены и ошибки первичной подписки. Ошибка не
должна только логироваться и поглощаться внутренней goroutine. Внешний provider по outcome решает:
переподписаться локально, запросить auth recovery, заменить transport generation или завершиться.

### 2. Единственный владелец retry

- stream provider владеет локальным transport reconnect конкретной подписки;
- process-wide transport manager владеет JWT refresh и полной заменой клиента/`ClientConn`;
- account reconciler владеет retry unary catch-up;
- библиотека выполняет одну попытку streaming RPC и возвращает результат наружу;
- Runner и доменные компоненты не запускают сетевые retry самостоятельно.

Если полный отказ от внутреннего reconnect несовместим с upstream API, fork должен предоставить отдельный
managed/no-auto-reconnect режим. Старый режим можно оставить для других потребителей библиотеки, но этот
сервис должен использовать только управляемый режим.

### 3. Подтверждение стабильности

Создание RPC и успешный `Subscribe*` ещё не означают восстановление. Backoff и счётчик попыток сбрасываются
только после одного из подтверждений:

- получено первое валидное сообщение нового поколения;
- для допустимо молчащего account-level stream успешен lightweight probe/catch-up;
- stream пережил настраиваемое `StabilityWindow`, а контрольный unary RPC успешен.

До подтверждения цикл `Subscribe accepted → immediate error` продолжает существующий exponential backoff.
Ожидание использует full jitter, ограниченный общий budget/deadline и прерывается через context.

### 4. Классификация завершений

- `Unauthenticated` — наружу в auth coordinator; локальный retry со старым JWT запрещён;
- `Unavailable`, `Internal`, connection reset — локальный bounded reconnect, затем возможная эскалация;
- `DeadlineExceeded` — различать transport deadline и отмену вызывающего контекста;
- `Canceled`/`context.Canceled` при shutdown — штатное завершение;
- `NotFound`, `InvalidArgument`, `PermissionDenied` — terminal/configuration outcome без retry;
- повторный `Unauthenticated` после успешного refresh — terminal auth incident либо полная замена клиента;
- пустой `Unknown` — ограниченный retry в общем бюджете с обязательной диагностикой после исчерпания.

`shouldTerminate`, который фактически повторяет почти все неизвестные коды, должен быть заменён явной
таблицей политики и тестами каждого кода.

### 5. Безопасный lifecycle

Из `subscribeAndListen` нельзя вызывать `Close()` собственного stream. Он только возвращает ошибку в
управляющий цикл. `Close` должен быть:

- идемпотентным при конкурентных вызовах;
- bounded переданным context/deadline;
- безопасным до `Start`, во время `Subscribe`, `Recv`, callback и после terminal outcome;
- без ожидания goroutine под mutex;
- с однозначным владельцем закрытия каналов.

Создание stream по `symbol`/`accountID` выполняется атомарно. При конкурентном старте остаётся один ресурс;
проигравшие `ClientStream` отменяются и полностью закрываются. Повторный `Start` не создаёт вторую goroutine.

Каждое поколение `finam.Client` получает отменяемый lifecycle context. Порядок остановки:

```text
запретить новые RPC старого generation
→ отменить/закрыть streams
→ cancel client context
→ Client.Close
→ дождаться только управляемых goroutine
```

### 6. Защита от массовых сбоев

Process-wide auth refresh и замена transport выполняются через singleflight. Одновременные ошибки разных
streams присоединяются к одной операции поколения. После исчерпания попыток включается cooldown/circuit
breaker: новые вызывающие получают текущее degraded-состояние и не создают новые `ClientConn`, refreshers и
stream goroutine до разрешённой probe.

### 7. Логирование transport recovery

Низкий слой не должен одновременно возвращать и логировать одну ошибку. Решение об уровне принимает
владелец recovery:

- первый переход `HEALTHY → DEGRADED` — один `WARN`;
- попытки — метрики и `DEBUG`;
- восстановление — один `INFO` с длительностью и количеством попыток;
- terminal/exhausted — один `ERROR`;
- продолжающийся инцидент — rate-limited summary с числом подавленных повторов;
- shutdown/cancel — не выше `DEBUG`.

Логи библиотеки должны направляться в контролируемый handler приложения или отключаться в managed-режиме.
JWT и API key не логируются. Идентификаторы инцидентов и тексты ошибок не используются как Prometheus labels.

## Проверки

- каждый stream возвращает terminal outcome при ошибке первичного `Subscribe*`;
- ошибка подписки не вызывает self-deadlock;
- быстрый `Subscribe accepted → Unauthenticated` не сбрасывает backoff;
- три одновременных `Unauthenticated` запускают один refresh и не повторяют RPC со старым JWT;
- `InvalidArgument`/`PermissionDenied` не ретраятся;
- `Unavailable` использует bounded exponential backoff с full jitter;
- cancel во время backoff/Subscribe/Recv немедленно завершает stream;
- конкурентные `Start` оставляют одну goroutine и одну подписку;
- конкурентные повторные `Close` завершаются без panic/double-close/deadlock;
- проигравший конкурентный stream полностью освобождается;
- terminal outcome старого generation не меняет состояние нового generation;
- circuit breaker не допускает шторм создания клиентов;
- один инцидент создаёт один WARN начала, rate-limited summary и один итоговый INFO/ERROR;
- тесты lifecycle/reconnect проходят многократно с `-race` и проверкой отсутствия утечек goroutine.

## Исторические границы

Прежний независимый rollout t-49 отменён: ADR, lifecycle и переход всех четырёх streams включены
в фазы t-41. Торговые deadline-правила находятся в t-48, account catch-up — в t-50.
