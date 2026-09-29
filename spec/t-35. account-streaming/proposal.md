# Proposal: account-streaming — трекинг размера счёта через SubscribeAccount (t-35)

## Что нужно сделать

Отслеживать размер счёта в режиме реального времени через стриминговую ручку
`/grpc.tradeapi.v1.accounts.AccountsService/SubscribeAccount`, реализуя персистентность
по принципу **event sourcing**:

- подписка на изменения счёта по `AccountId` через серверный gRPC-стрим;
- отслеживание полей: `equity`, `unrealized_profit`, `positions`, `cash`, `portfolio_mc`, `portfolio_forts`;
- сохранение **только тех событий, которые имеют изменения по отношению к сохранённому состоянию** счёта (без пустых/no-change тиков);
- после каждого сохранённого события — расчёт **снепшота** счёта;
- хранилище событий и снепшотов в PostgreSQL (`account_events`/`account_snapshots`, разд. 3). Это **первый
  в репо ES-журнал**: существующие журналы (`position_events`, таблицы `finam_*`) — типизированные колонки
  без `seq`/JSONB/снепшота, поэтому здесь вводится автономная ES-схема (разд. 3), а не переиспользуется
  конвенция `position_events`;
- получение событий по счёту из стрима и чтение истории/снепшота из БД.

## Зачем (мотивация / цель)

- Иметь достоверную историю изменения размера счёта (капитала) для будущей риск-аллокации
  и аналитики (сейчас `equity` не трекается вовсе; в t-32 упомянут лишь разовый `GetAccount`).
- Хранить неизменяемый аудит-журнал состояния счёта (event sourcing) + актуальное
  материализованное состояние (снепшот) для быстрого чтения текущего капитала.
- Не писать дублирующие записи: стрим шлёт полный срез счёта в каждом кадре, большую
  часть времени состояние не меняется — такие кадры не персистим.

## Ожидания и критерии успеха

- Стрим `SubscribeAccount` подписан, работает весь жизненный цикл процесса
  (Start/Stop), с reconnect/backoff и метриками в конвенции торгового робота.
- Каждый кадр, где изменилось хотя бы одно отслеживаемое поле **за пределами конфигурируемой точности
  эпсилонов `PriceTolerance`/`PriceThreshold` (разд. 4), сохранён как событие `account_events`;
  кадры без изменений (в пределах эпсилонов) отброшены.
- После каждого сохранённого события снепшот `account_snapshots` согласован (атомарно,
  в той же транзакции).
- Точность денежных значений не теряется (никакого float: decimal как строка,
  money через `Units + Nanos`).
- Репозиторий даёт: список событий по счёту, последний снепшот, реплей от seq.

## Известные ограничения

- Не тянем тяжёлые внешние ES-сторы (EventStoreDB и т.п.) — один сервис + PostgreSQL.
- Не используем сторонние ES-библиотеки (eventhorizon и пр.) — оверкил; события у нас —
  полные срезы, а не дельты.
- Предметки `finam_positions` / `position_events` (позиции роботов) не трогаем — счёт-лог
  независим и ключуется по `account_id`.
- Пока один счёт на процесс (B5), но провайдер держит карту `accounts` для общности.
- Реальный стрим по счёту уже предоставляет вендорский клиент go-finam-grpc
  (`Client.NewAccountStream*`, под капотом `SubscribeAccount`) — наш слой поверх него (см. раздел 2).

---

## Предлагаемое решение

### 1. Контракт и выбор полей

Метод — **серверный стрим**: `SubscribeAccount(ctx, *GetAccountRequest, ...) (grpc.ServerStreamingClient[GetAccountResponse], error)`.
Отдельных `SubscribeAccountRequest/Response` нет: запрос = `GetAccountRequest{AccountId}`,
ответ — `GetAccountResponse` (полный срез, не дельта).

| Требуемое | Поле proto (Go-тип) | Комментарий |
|---|---|---|
| `equity` | `Equity *decimal.Decimal` | «свободные средства + стоимость открытых позиций» |
| `unrealized_profit` | `UnrealizedProfit *decimal.Decimal` | |
| `positions` | `Positions []*Position` | повторяемое: `Symbol, Quantity, AveragePrice, CurrentPrice, MaintenanceMargin, DailyPnl, UnrealizedPnl` |
| `cash` | `Cash []*money.Money` | повторяемое: `Currency + Units + Nanos` |
| `portfolio_mc` | `GetPortfolioMc().*MC` | oneof: `MC{AvailableCash, InitialMargin, MaintenanceMargin}` |
| `portfolio_forts` | `GetPortfolioForts().*FORTS` | oneof: `FORTS{AvailableCash, MoneyReserved}` |

Ключевой нюанс: `Portfolio` — **oneof**, в ответе ровно одна из веток `MC`/`MCT`/`FORTS`
(`MCT` — пустое сообщение, игнорируется; веток oneof ровно три, «US» нет). «portfolio_mc/portfolio_forts» отдельными полями не существуют —
это ветки oneof. При сравнении и хранении фиксируем активную ветку.

Точность: `decimal.Decimal` — строка (`google.type.decimal`), `money.Money` — `Units(int64)+Nanos(int32)`.
Никакого float. Внутри — `shopspring/decimal`, на хранение — строки/JSONB.

**Вне отслеживания (явно НЕ входят в детектор изменений):** `AccountId` (ключ счёта, в имени таблицы),
`Type`, `Status` счёта, `OpenAccountDate`/`FirstTradeDate`/`FirstNonTradeDate` (не меняются с кадрами).
Детектор игнорирует изменения только этих полей — это осознанное решение, а не случайность; при необходимости
`Status` счёта (потенциальный риск-сигнал) можно добавить в детектор отдельной правкой.

### 2. Архитектура (переиспользование паттернов репо)

```
брокер (gRPC SubscribeAccount)
   │
   ▼
go-finam-grpc: Client.NewAccountStream*   ← уже есть, авто-реконнект
   │   callback(GetAccountResponse)
   ▼
account_stream/RealAccountStreaming       ← адаптер: вендорный callback → канал доменных AccountState
   │  <-chan *AccountState   (AccountState — в internal/account_stream/state.go)
   ▼
account_stream/provider                   ← каркас order_stream_provider (reconnect/onLost/метрики)
   │  emits AccountState (полный срез)
   ▼
account/snapshot_reducer                  ← СРАВНЕНИЕ с последним состоянием (детектор изменений);
   │                                         ОДНА горутина на счёт; при изменении опционально публикует
   │                                         AccountEvent на in-memory шину internal/events
   │  если изменилось:
   ▼
store.AccountEventStore / AccountSnapshotStore  ← append event + upsert snapshot (ОДНА транзакция)
   │
   ▼
PostgreSQL: account_events + account_snapshots
```

**Интерфейс клиента — отдельный `AccountStreaming`, НЕ расширяем унарный `AccountService`.**
Стрим по счёту в вендоре уже есть (`Client.NewAccountStreamWithCallback` /
`NewAccountStreamStreamWithChannel`, под капотом `SubscribeAccount`); у `AccountServiceClient`
(унарная обёртка `GetAccount`) метода Subscribe нет и добавлять его туда нельзя — это не тот слой.
Поэтому:
- новый интерфейс `AccountStreaming` по образцу `OrderStreaming`
  (`order_stream_provider.go: NewOrderStream(ctx, accountID) (handle, <-chan ...)`);
- адаптер `RealAccountStreaming{*finam.Client}`, зеркалящий `RealOrderStreaming`
  (вендорный callback → канал `<-chan` событий, мост-горутина);
- gomock для `AccountStreaming`; `AccountService` и его мок не трогаем.

**Реконнект и onLost — решение (а): как у цен/заявок.** Reconnect-ом владеет **провайдер**
(`ReconnectConfig{1s, 30s, MaxAttempts=5}`), backoff, `onLost` (процессный колбэк) и метрики
`StreamLost/StreamReconnected/StreamReconnectExhausted` (атрибуция по account) — по образцу
реализованных **процессорных стрим-провайдеров**: ордерного (`order_stream_provider.go`, t-32) и
трейд-провайдера (`trade_stream_provider.go`, t-34). Ценовой стрим стартует per-robot
(`internal/supervisor/runner.go`); аккаунт-стрим — процессный, как order/trade-провайдеры.

Принято (а): слой провайдера — это страховка/метрики поверх авто-реконнекта вендора
go-finam-grpc (он сам переподключает транзиентные разрывы, backoff 2с→50с безлимитно, и не
закрывает канал данных). Следствие: на реальных транзиентных сетевых разывках провайдерский
reconnect/`onLost`/метрики могут не срабатывать (фактически так у цен и заявок). Альтернатива (б)
— явный сигнал потери от адаптера — вынесена в «Отложенные задачи» (разд. 9).

**Reducer** — единственный владелец in-memory «текущего состояния» счёта (ключ `account_id`),
сравнивает кадры и отбрасывает пустые. **Предусловие: ровно одна горутина на счёт**, чтобы
не было гонки на `lastSeq`/`lastState` (аналог очереди+воркера у ордер-стрима).

### 3. Модель данных (event sourcing + снепшот)

События — **полные срезы** счёта (как шлёт стрим), поэтому событие хранит полное состояние.
Канон всех данных — `payload` (JSONB с raw-строками decimal/money); материализованная колонка
`equity` нужна только в снепшоте (самый частый запрос — текущий капитал).

```sql
-- account_events: append-only лог
CREATE TABLE account_events (
    id          BIGSERIAL PRIMARY KEY,
    account_id  VARCHAR(100) NOT NULL,
    seq         BIGINT       NOT NULL,        -- монотонный вершинный номер в рамках счёта
    occurred_at TIMESTAMPTZ  NOT NULL,        -- время среза
    payload     JSONB        NOT NULL,        -- positions[], cash[], portfolio{type,...}, equity, unrealized_profit
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    UNIQUE (account_id, seq)
);
CREATE INDEX account_events_account_seq_idx ON account_events (account_id, seq);

-- account_snapshots: материализованное состояние
CREATE TABLE account_snapshots (
    account_id         VARCHAR(100) PRIMARY KEY,
    seq                BIGINT       NOT NULL,       -- CHECKPOINT: версия последнего применённого события
    event_id           BIGINT       NOT NULL REFERENCES account_events(id),
    equity             DECIMAL(20,6),               -- материализованный текущий капитал
    unrealized_profit  DECIMAL(20,6),
    payload            JSONB        NOT NULL,
    calculated_at      TIMESTAMPTZ  NOT NULL
);
```

> **Точность материализованных колонок (`equity`/`unrealized_profit` `DECIMAL(20,6)`).** Канон всех данных —
> JSONB `payload` с raw-строками decimal/money (полная брокерская точность, «как пришло»). Материализованные
> колонки — **грубое приближение для быстрого чтения текущего капитала**, а не канон: значение с дробной
> частью глубже 6 знаков (например, из `money.Nanos`, до 9 знаков) при записи в колонку Postgres **округляет
> до 6 знаков** и может **расходиться с `payload`**. Читать текущий капитал для аналитики/риск-аллокации
> следует из `payload` (или из колонки с явным допущением о погрешности ≤ 1e-6); при необходимости строгой
> точности и на материализованной колонке — хранить её как строку из proto, а не `DECIMAL(20,6)`.

> **Источник `occurred_at`.** В `GetAccountResponse` **нет** поля времени среза (есть только
> `OpenAccountDate`/`FirstTradeDate`/`FirstNonTradeDate` — даты открытия счёта, а не момент кадра). Поэтому
> `occurred_at` фиксируем как **локальное время приёма кадра на нашей стороне** (`time.Now().UTC()` в reducer'е),
> а не брокерское время. Порядок/реплей привязаны к локальным часам процесса и могут слегка отличаться от
> брокерского времени; для recovery это допустимо — `seq` вершинный, а `occurred_at` — лишь метка.

> **`id BIGSERIAL` vs UUID-конвенция репо.** Журналы репо (`position_events` — `id UUID PRIMARY KEY
> DEFAULT gen_random_uuid()`; `finam_trades` — ключ идемпотентности `trade_id VARCHAR UNIQUE`, без UUID `id`)
> не используют `BIGSERIAL`. Здесь заявлен `BIGSERIAL`, чтобы номер удобно сшивать с
> `seq` (снепшот ссылается на `account_events.id`); допускается унифицировать на UUID, оставив `seq`
> отдельным вершинным номером по счёту.

### 4. Паттерн записи и детектор изменений

На каждый кадр стрима (`reducer`, одна горутина на счёт):

1. Декодировать `GetAccountResponse` → `AccountState{AccountID, Equity, UnrealizedProfit, Positions[], Cash[], Portfolio}`.
2. **Сравнить** с последним сохранённым состоянием. Изменение = отличается хотя бы одно:
   `equity`, `unrealized_profit`, мультимножество `positions`, мультимножество `cash` (по валюте),
   активная ветка `portfolio` и её поля.
   **Все числовые сравнения — строгая decimal-арифметика с конфигурируемыми эпсилонами (конвенция t-34,
   R4.2/§9):** два значения считаются равными, если `|a−b| ≤ tol`. Используются **два** параметра редуктора:
   - **`PriceTolerance`** — общий денежный/ценовой эпсилон для `equity`/`unrealized_profit`, значений активной
     ветки `portfolio` (`MC{AvailableCash,InitialMargin,MaintenanceMargin}` / `FORTS{AvailableCash,MoneyReserved}`)
     и элементов `cash` (по валюте). Дефолт — `1e-6` (порядок минимальной доли цены/размера);
   - **`PriceThreshold`** — эпсилон для ценовых/пл-полей **позиции** (`CurrentPrice`, `MaintenanceMargin`,
     `DailyPnl`, `UnrealizedPnl`); дефолт `0` (точное числовое сравнение), ненулевой выставляется настройкой,
     чтобы price-jitter не порождал непрерывный поток событий. `Quantity`/`AveragePrice` — всегда изменение
     (порог не применяется, см. ниже).
   Оба параметра `shopspring.Decimal`, выносятся в конфигурацию с задокументированными дефолтами.
   Для `positions` ключ сравнения — `Symbol` (в `Position` proto нет поля «класс», только `Symbol`); на ЕТС
   символы разных рынков в одном срезе различаются самим `Symbol`, отдельных опций/разметки не требуется.
   Исключение из `tol` — **`Quantity` и `AveragePrice`: любое их изменение — всегда изменение** (персистим
   безусловно, без порога; это требований и AC-EDGE.1).
   Ценовые/пл-поля (`CurrentPrice`, `MaintenanceMargin`, `DailyPnl`, `UnrealizedPnl`) сравниваются с
   `PriceThreshold`; иначе обычный price-jitter порождал бы непрерывный поток событий (противоречит цели
   «только изменения»). Детерминизм: фиксированный эпсилон даёт один результат для одной пары значений (без
   флапа «изменилось/не изменилось» между кадрами). В активные торговые периоды `equity` флуктуирует
   непрерывно — даже с `PriceTolerance` журнал в часы торгов плотный: это природа трекинга капитала,
   эпсилон лишь ограничивает поток, но не устраняет его полностью.
3. **Без изменений → пропуск** (это и есть «сохранять только события с изменениями относительно
   сохранённого состояния»).
4. **Изменилось** → в **одной транзакции**: insert в `account_events` (`seq = last_seq + 1`)
   + upsert в `account_snapshots` (`seq = seq события`, `payload = payload` события);
   обновить in-memory `lastState`.

**Нормализация nil (обязательный шаг).** Все отслеживаемые величины — указатели (`*decimal.Decimal`,
`*money.Money`, `[]*Position`), и брокер может оставить часть полей пустыми (например, `AveragePrice`/
`MaintenanceMargin`/`DailyPnl` для FORTS-позиций, отдельные поля `MC`/`FORTS`/`cash`). Перед сравнением и
сериализацией каждый nil приводится к детерминированному значению, чтобы детектор и снепшот были
однозначными:
- числовые decimal-поля (equity, unrealized_profit, поля позиции/portfolio/cash-значение) — nil → нулевой
  `decimal.Zero` (по валюте для money);
- `cash`/`positions` — nil-срез эквивалентен пустому `[]` (не создаём события при nil↔пусто);
- активная ветка `portfolio` отсутствует (oneof не выставлен) → трактуется как отдельное детерминированное
  состояние «нет ветки» (равное самому себе, отличное от MC/FORTS).
Правило фиксируется в разд. «Нормализация» (constraints), покрыто AC-HAPPY.5.

Идемпотентность: стрим может переотправить кадр — сравнительный дедупликатор отсеет идентичное
состояние. Порядок в рамках одного стрима сохраняется; на реконнекте сравниваем с последним
сохранённым. Брокер не даёт seq в ответе, поэтому `seq` генерим в reducer (одна горутина на счёт).

**Гидрация reducer'а при старте процесса (обязательный шаг).** При запуске reducer инициализирует in-memory
`lastState`/`lastSeq` из БД, прежде чем принимать первый кадр стрима:
1. источник `lastSeq` — всегда `MAX(seq)` из `account_events` по счёту (0 при пустом журнале): это гарантирует
   монотонность `seq` и защищает даже от «отстающего» снепшота (`snapshot.seq < MAX(accounts.seq)` после
   частичного/ручного воздействия);
2. `lastState` — из последнего снепшота (`snapshot.payload`) для корректного дедупа «от последнего
   сохранённого»; если снепшота/данных нет (новый счёт) — `lastState = nil` (первый кадр запишется как
   изменение);
3. `nextSeq = lastSeq + 1`.
Без гидрации первый кадр после рестарта сравнялся бы с пустым состоянием и записался бы как «изменение»,
а `seq` мог бы начаться заново с 1 → конфликт `UNIQUE(account_id, seq)` либо дубль-снепшот. Гидрация
однократна: повторная установка стрима (реконнект) её не перезапускает — состояние уже в памяти. Инвариант
на нормальном пути: снепшот пишется в той же транзакции, что и событие, поэтому `snapshot.seq == MAX(seq)`;
взятие `MAX(seq)` как источника `lastSeq` делает гидрацию устойчивой к рассинхрону.

### 5. Ответы на ключевые вопросы

**Стоит ли использовать open-source библиотеки?**
Нет, тяжёлые не нужны. EventStoreDB — внешняя инфраструктура, противоречит «один сервис +
PostgreSQL»; ES-библиотеки (eventhorizon, cqrs-go) навязывают свои шину/абстракции и оверкил.
Ручной ES на Postgres JSONB тривиален, т.к. события — полные срезы. Стрим уже даёт вендорский
go-finam-grpc; используем имеющиеся `lib/pq`, `squirrel`, `shopspring/decimal` — в конвенциях репо.

**Снепшот: синхронно или асинхронно?**
Синхронно, в той же транзакции, что и запись события. Записи редки (только при изменении),
снепшот = payload последнего события (один upsert), атомарность исключает torn-read и
запаздывание. Асинхронность — лишний writer без выигрыша.

**Снепшот: по всем событиям или от чекпоинта?**
От последнего события (чекпоинт), без реплея всех событий. Классический «пересобрать снепшот
из события от чекпоинта вперёд» нужен, когда события — дельты; у нас события полные, поэтому
на нормальном пути снепшот = последнее событие (синхронно). Поле `seq` в `account_snapshots` —
чекпоинт для отказоустойчивого восстановления: при потере/повреждении снепшота ребилд = взять
последнее событие счёта (`MAX(seq)`) и записать как снепшот; полный реплей не требуется.
`Replay(ctx, accountID, fromSeq)` предоставляем как API для диагностики/катчапа.

### 6. Чтение и получение событий по счёту

- **Read-back из БД** (репозиторий):
  `ListEvents(ctx, accountID, afterSeq, limit)` — постраничный реплей;
  `GetLatestSnapshot(ctx, accountID)` — текущий размер счёта; `Replay(ctx, accountID, fromSeq)`.
- **Живой поток**: `SubscribeAccount` → провайдер → reducer → store, плюс опциональная публикация
  на in-memory шину событий (`internal/events`) для других потребителей (риск-аллокация, мониторинг).
  Локация типов зафиксирована однозначно:
  - **`AccountState`** — доменный тип (в `internal/account_stream/state.go`): нормализованный срез,
    которым обмениваются адаптер/провайдер/reducer по каналу; не является bus-событием;
  - **`AccountEvent`** — **новый** bus-тип в `internal/events` (по образцу `PositionEvent`,
    `TopicPositionUpdated`), реализует `Event.Topic()`; reducer публикует его на шину **опционально**
    (для риск-аллокации/мониторинга). Образец — `PositionEvent`, а **не** `OrderStateEvent`: у того нет
    `Topic()` и он на шину не публикуется (идёт провайдер→подписчик напрямую).
  Если на этом этапе потребители шины не требуются — публикацию можно отложить в «Отложенные задачи»,
  сохранив `AccountEvent` в `internal/events` для будущей проводки.

### 7. Промышленные проверки / риски

- Точность: никакого float; decimal->строка; money->decimal **в decimal-арифметике**, НЕ через float-деление:
  `decimal.NewFromInt(Units).Add(decimal.NewFromInt(int64(Nanos)).Div(1e9))` (учёт валюты).
- Реконнект владеет провайдер (onLost/метрики) поверх вендорского стрима — без двойного backoff.
- **Readiness/наблюдаемость — по образцу t-34** (`TradeStreamOK`): добавить флаг `AccountStreamOK` в
  `ProcessHealth` и `SetAccountStreamOK(true/false)` на успешный reconnect / onLost (исчерпание) в
  `robot_process.go`, чтобы потеря потока счёта (источника истины для риск-аллокации) деградировала `/readyz`
  (liveness/healthz остаётся зелёным). Метрики — только счётчики, readiness нужен дополнительно.
- Один счёт на процесс (B5); провайдер держит карту `accounts` для общности.
- `finam_positions` / `position_events` не трогаем — независимый счёт-лог по `account_id`.
- Reducer — одна горутина на счёт (безопасная `seq`-генерация).

### 8. Этапы реализации

1. Миграции: `20260926000001_create_account_events.sql`, `20260926000002_create_account_snapshots.sql`
   (префикс выше последней применённой — `20260916...` занят, goose требует монотонный рост).
2. `AccountStreaming` интерфейс + `RealAccountStreaming` (адаптер над
   `finam.Client.NewAccountStreamWithCallback`), gomock, тесты.
3. Провайдер `internal/account_stream`: на базе order_stream_provider (частичное копирование
   каркаса), владение reconnect/onLost, метрики.
4. Домен + reducer: `AccountEvent` (internal/events), `AccountState` (state.go), детектор изменений
   (decimal-сравнение с эпсилонами `PriceTolerance`/`PriceThreshold`, конвенция t-34) + unit-тесты.
5. Store: `account_events_store.go` / `account_snapshot_store.go` (inTx, seq-генерация,
   upsert, list/replay/get) + тесты.
6. Wiring/DI:
   - в finam-блоке `internal/di/factory.go` (гейт `FINAM_API_KEY`) создать аккаунт-провайдер
     (`NewRealAccountStreaming` + провайдер по образцу `order_stream.NewOrderStreamProvider`) и
     зарегистрировать в контейнере; `AccountEventStore`/`AccountSnapshotStore` — **самостоятельные сторы**
     (по конвенции вынесения сторов из deprecated `store.Store`, как `Positions`/`Orders`/`Trades`/`Executions`):
     создать над `DB()` в `factory.go`, зарегистрировать отдельно от `store.Store`, добавить типизированные
     аксессоры `AccountEvents()`/`AccountSnapshots()` в `internal/di/container.go`**;
   - `FINAM_ACCOUNT_ID` читается в `internal/di/robot_process.go` (~:232, там же fail-fast ~:234), старт
     аккаунт-стрима рядом с `orderStreamProvider.Start(accountID, onLost)` в
     `internal/di/robot_process.go` (после ~:344, где стартует ордерный, и ~:372 — трейд-провайдер t-34),
     Stop — `cmd/trading_robot/main.go` (после ~:106/`:110`, где гаснут order/trade-стримы);
   - метрики `AccountStreamMetrics` в `internal/monitoring/account_stream_metrics.go` по образцу
     `OrderStreamMetrics`; **новый** префикс Прометея `trading_account_stream_*` — по модели существующего
     `trading_order_stream_*` (свой префикс для счёта, не переиспользуем ордерный).
7. Дополнить requirements / acceptance_criteria / constraints / plan.yaml по конвенции `spec/howto.md`.

### 9. Отложенные задачи (backlog)

- **(решение по реконнекту, вариант б):** дать провайдеру **явный сигнал потери от адаптера**
  (отслеживание завершения вендорского стрима go-finam-grpc), чтобы `reconnect`/`onLost`/метрики
  реально срабатывали на транзиентных сетевых разрывах, а не только как страховка. Отложено по
  решению (а); применимо к ценовому, ордерному и трейд-провайдерам (t-34) тоже.
- **Retention/компакция `account_events`:** журнал растёт неограниченно (каждый кадр-изменение). При наличии
  снепшота старые события чисто для «текущего капитала» не нужны — политика архивирования/prune (например,
  снепшот + события последних N дней) выносится в отдельную задачу, в текущем скоупе не реализуется.
- ~~Учесть этот же нюанс в t-34 (трейды)~~ — **выполнено**: t-34 реализован как тонкий адаптер над
  вендорским `TradeStream` (`trade_stream_provider.go`, `real_trade_streaming.go`, `internal/trading_robot/order_stream`),
  авто-реконнект go-finam-grpc (2с→50с) сохранился.
