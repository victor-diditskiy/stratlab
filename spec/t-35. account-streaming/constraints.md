# Ограничения: account-streaming — трекинг размера счёта (t-35)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Домены → .claude/skills/domain/{finam-grpc-client,order-management,store,robot-metrics}.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

**Создать:**
- `internal/account_stream/account_streaming.go` — интерфейс `AccountStreaming` (по образцу
  `OrderStreaming`) + `RealAccountStreaming` (адаптер над `finam.Client.NewAccountStream*`):
  `NewAccountStream(ctx, accountID) (AccountStreamHandle, <-chan *AccountState)`; handle =
  `Start()/Close()`; **нормализация `GetAccountResponse` → доменный `AccountState` в адаптере**
  (не протаскиваем proto наружу).
- `internal/account_stream/account_stream_provider.go` — `AccountStreamProvider`: каркас
  `order_stream_provider` (Start/Stop/подписка через очередь+воркер/reconnect/onLost/метрики),
  `ReconnectConfig{1s,30s,MaxAttempts=5}`, `WithReconnect/WithClock/WithLogger`, setter метрик.
- `internal/account_stream/state.go` — доменные `AccountState`/`AccountEvent` (нормализованный
  срез: equity, unrealized_profit, positions[], cash[], portfolio{MCT игнор}). Детерминированная
  сериализация (стабильный порядок, decimal как строка) — чтобы «снепшот = payload события».
- `internal/account_stream/reducer.go` — редуктор: одиночный воркер на счёт, синхронная запись
  в store; гидрация lastSeq/lastState при старте (снепшот+MAX(seq)); детектор изменений
  (дедуп, мультимножество, порог, смена ветки); генерация `seq`.
- `internal/store/account_event.go` — сущности `AccountEvent`/`AccountSnapshot`.
- `internal/store/account_event_store.go` — `AccountEventStore` (inTx: insert event + upsert
  snapshot одной транзакцией; ListEvents/Replay/GetLatestSnapshot/maxSeq).
- `internal/monitoring/account_stream_metrics.go` — `AccountStreamMetrics`
  (`trading_account_stream_{lost,reconnected,reconnect_exhausted}_total{account}`).
- `migrations/20260916000001_create_account_events.sql`,
  `migrations/20260916000002_create_account_snapshots.sql`.

**Изменить:**
- `internal/finam/client/services.go` — **НЕ расширяем** `AccountService` (унарный) — AC-HAPPY.1;
  интерфейс `AccountStreaming` кладём в `internal/account_stream/`, а не в `finam/client` (по
  образцу `OrderStreaming`, который живёт в `order_stream`). `services.go` в этой задаче не меняем.
- `internal/di/factory.go` — в finam-блоке (за гейтом `FINAM_API_KEY`) создать и зарегистрировать
  `accountStreamProvider`.
- `internal/di/container.go` — типизированный доступ `AccountStreamProvider()`.
- `internal/di/robot_process.go` — старт `accountStreamProvider.Start(accountID, onLost)` рядом с
  `orderStreamProvider.Start(...)`; onLost учёта — независимый (счёт-лог не трогает гейты заявок).
- `cmd/trading_robot/main.go` — `proc.AccountStream.Stop()` при остановке (после/рядом с ордерным).

### Компоненты

- **Grand-сепарация:** редуктор — ровно один воркер/горутина на счёт; `seq` генерится в редукторе
  (после гидрации `MAX(seq)+1`), НЕ через SQL-последовательность — AC-HAPPY.7/AC-EDGE.
- **Атомарность:** событие + снепшот пишутся **в одной транзакции** (`inTx`); частичная запись
  невозможна — AC-HAPPY.2/AC-ERR.2.
- **Гидрация:** при старте редуктор читает снепшот (lastState) и `MAX(seq)` (lastSeq); если снепшота
  нет — lastState = nil, lastSeq = MAX(seq); дедуп от восстановленного. — AC-HAPPY.7/AC-EDGE.4.
- **Нормализация:** `occurred_at := time.Now()` ставится в reducer при получении кадра (proto не даёт
  времени среза) — require 12. Деньги: decimal — shopspring (числовое сравнение, не строковое);
  money → `{currency, units, nanos}`, значение = Units + Nanos/1e9. Никакого float — AC-HAPPY.5.
- **Порог позиций:** параметр редуктора `PriceThreshold` (shopspring), дефолт `0` (точное числовое
  сравнение); ненулевой дефолт для подавления price-jitter — настройкой. `quantity`/`average_price`
  — всегда изменение — AC-EDGE.1.
- **Провайдер/реконнект:** владелец — провайдер (решение (а)); onLost учёта — собственный колбэк,
  НЕ задевает reconciled-гейты заявок (у счёт-лога нет реконсиляции позиций) — AC-ERR.1/AC-HAPPY.8.

### Тестирование

- reducer (юнит, без БД): дедуп идентичных кадров, мультимножество позиций, порог, смена ветки,
  гидрация seq, MCT-игнор — AC-HAPPY.3/AC-EDGE.1/2/3/6, AC-HAPPY.7.
- store (интеграция, `TEST_DATABASE_URL`, через `testdb.URL(t)`): одна транзакция event+snapshot,
  list/replay/get-latest, ребилд из MAX(seq), rollback при ошибке — AC-HAPPY.2/4/6, AC-EDGE.4, AC-ERR.2.
- provider (юнит по образцу `order_stream_provider_test.go`): reconnect/backoff/исчерпание/onLost —
  AC-ERR.1, AC-HAPPY.8.
- миграции: применяются; `UNIQUE(account_id, seq)` — AC-HAPPY.7/AC-ERR.2.

## Область изменений

**Создать:** `internal/account_stream/*` (streaming, provider, state, reducer),
`internal/store/{account_event.go, account_event_store.go}`,
`internal/monitoring/account_stream_metrics.go`,
`migrations/2026091600000{1,2}_*.sql`.

**Изменить:** `internal/di/{factory.go, container.go, robot_process.go}`, `cmd/trading_robot/main.go`
(+ при необходимости конфиг порога редуктора).

**Не трогать:** `finam_positions`/`position_events` и позиционные книга/гейты (счёт-лог независим
по `account_id`); ценовые и ордерные провайдеры с их метриками (только переиспользуем паттерн);
унарный `AccountService` и его мок (стрим — отдельный интерфейс).
