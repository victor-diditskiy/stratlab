# Задача: независимый position manager — риск, транзиент `opening`, восстановление и стрим заявок

## Контекст
Position-слой уже реализован и остаётся ядром: `PositionBook` (единый процессный, робот-агностичный слой владения позициями) → `bookSegment` (per-робот, короткая критическая секция `segMu`) → `RobotPositionFacade` (перед роботом; воркер + очередь `workerBus`, inline-исполнитель заявок). Задача — не переписать этот слой, а достроить его четырьмя связанными изменениями: риск-границей, персистентным транзиентом `opening`, переносом восстановления из `Start` и реальным стримом заявок счёта.

---

## 0. Затрагиваемые файлы (база)
```
internal/trading_robot/risk_management/risk.go          — новый: RiskManager, SizeRequest, FixedAllocationRisk
internal/trading_robot/position/book.go                 — ядро книги, сегменты, переходы
internal/trading_robot/position/book_recovery.go        — восстановление
internal/trading_robot/position/facade.go               — фасад робота, цепочка сигнала
internal/trading_robot/supervisor/runner.go             — старт/teardown робота
internal/trading_robot/order_management/order_placer.go — размещение, метка, GetOrders
internal/store/finam_position.go                        — статусы (enum)
internal/store/position_store.go                        — переходы статусов
internal/trengin/filtered_trend_v1/strategy.go          — стратегия (сайз)
internal/di/robot_process.go                            — DI (14 вызовов NewPositionBook)
internal/price/provider/realtime_provider.go            — образец для стрима
```

Поток исполнения сигнала сейчас: `facade.onStrategySignal` → `seg.HandleStrategySignal` (создаёт draft/`closing`, возвращает `ExecutionRequest`) → `exec.Place` (inline) → `seg.HandleExecutionResult` (переход статуса).

---

## 1. Размер позиции вынесен из стратегии в `RiskManager`

### Проблема
Определение сайза («сколько контрактов открыть») сейчас зашито внутрь торговых стратегий и бэктест-путей. Стратегия — бизнес-слой «когда и в какую сторону», а не «сколько», и она видит только одного робота, тогда как вопрос размера — это риск-решение всего портфеля.

### 1.1 Новый пакет `internal/trading_robot/risk_management`
```go
type RiskManager interface {
    ComputePositionSize(ctx context.Context, req *SizeRequest) (int64, error)
}

type SizeRequest struct {
    RobotID   string
    Symbol    string
    Side      v1.Side            // из proto finam-trade-api
    Price     decimal.Decimal    // действующая цена инструмента
    PriceStep decimal.Decimal    // шаг цены (контрактный множитель для числа фьючей)
}
```
`FixedAllocationRisk` — дефолт, **пока возвращает захардкоженный сайз** (`Size` int64, дефолт `1`). Формула (доля капитала, лимиты, агрегированная экспозиция) — позже, интерфейс не меняется.

**Цена/шаг** — из **хинта ядра**: движок/ядро передаёт последнюю доступную цену и шаг цены в `SizeRequest`
(источник — последняя свеча/PriceHistory); риск-слой **не** ходит в сеть. `FixedAllocationRisk` пока игнорирует
цену (сайз захардкожен `1`) — поля в интерфейсе задел на будущую формулу (решено, см. «Уточнения» req).

**Капитал/equity** — источник для будущей риск-аллокации: **`AccountService.GetAccount` раз на процесс** с
**фоллбэком на статичный конфиг**; `FixedAllocationRisk` сейчас не использует (только задел) (решено, см. «Уточнения» req).

### 1.2 Провязка в ядро
- `PositionBook` получает поле `risk RiskManager`; `NewPositionBook` — **сигнатура меняется** → правим **≈14 вызовов**: `internal/di/robot_process.go` + тесты/бенчи (`book_test.go`, `db_integration_test.go`, `async_worker_integration_test.go`, `tradepath_bench_test.go`, хелперы).
- В `onOpenSignal` **после гейтов и постановки in-memory pending, до построения request**:
  ```go
  size, err := s.book.risk.ComputePositionSize(ctx, &SizeRequest{...})
  // err || size <= 0 → детерминированный отказ открытия (не размещаем)
  req.Size = size
  ```
  В `onCloseSignal` сайз **не** считается риск-менеджером — **размер закрытия = фактически исполненное количество
  ОТКРЫВАЮЩЕЙ заявки у брокера** (объём из статуса/события открывающего ордера, персистится на заявке в
  колонке `filled` `finam_orders`, см. «Зафиксированные решения»; берётся из канона сегмента по `PositionID`).
  **НЕ из `ExecutionResult.FilledQuantity`** — Place синхронный, там `0`/partial на момент принятия.
  Чтение — единый метод `closeSizeOfLocked(positionID)` (returns `filled_quantity` открывающей из канона, live и
  restore — один источник), вызываемый **строго после** валидации `openOfLocked` (`Status==Open`): позиция
  `opening` уже отсечена `no_position` и до чтения объёма не доходит (структурная гарантия, §2.4).
- Сбой/`size≤0` → детерминированный отказ (reject/ошибка), **не** критическая эскалация (risk — бизнес-решение, не сбой слоя данных). `0` — отказ, отрицательный — инвариант-ошибка.

### 1.3 Удаление `Size` из сигнала
- Из `events.StrategySignal` убрать поле `Size`; удалить простановки в `filtered_trend_v1` и research-путях и чтения в тестах стратегий.
- `ExecutionRequest.Size` остаётся (объём к размещению) — заполняется ядром.

---

## 2. Персистентный транзиент `opening`

### 2.1 Статус и enum (`store/finam_position.go`)
- `PositionStatusPending = "pending"` → **`PositionStatusOpening = "opening"`**. Doc: «открывающая заявка размещена/размещается, позиция ещё не открыта» — зеркало `closing`.
- Полный enum: `draft, opening, open, closed, failed, closing`. `pending` в финальном коде не используется.

### 2.2 Переходы (`store/position_store.go`)
- `MarkPending(ctx, id, openOrderID)` → **`MarkOpening(ctx, id, openOrderID)`**: `draft → opening`, проставляет `open_order_id`, идемпотентен для already-`opening` (по образцу текущего `MarkPending`, исходный статус `draft`).
- **`MarkOpen`**: исходный статус теперь `draft | opening` (сейчас только `draft`) — расширить `fromStatuses`.
- **`MarkFailed`**: исходный статус `draft | opening | open` (сейчас `draft | open`) — добавить `opening`.
- **`ClosePosition`**: исходный остаётся `draft | open | closing` (закрывается уже открытая; `opening` сама по себе не «закрывается», а переходит в `open→closed` или `failed` — не добавлять `opening` в fromStatuses без обоснования).
- Аудит `position_events` (`insertEvent`) пишет `from→to` автоматически через `transition`.

### 2.3 Живой путь (`book.go`)
- `onOpenSignal` (контракт изменения):
  1. гейты: `in_flight` (in-memory pending), `duplicate_open` (held), `open_pending` (`pendingPos`/opening) — как сейчас;
  2. `CreatePosition(draft)` (вне лока) — как сейчас;
  3. **новое:** `MarkOpening(draft.ID)` (вне лока) **до** размещения. Сбой → снять in-memory pending + `MarkFailed` + критическая + **не размещать** (аналог AC-EDGE.7 для closing);
  4. связать `positionID` с in-memory pending;
  5. `ComputePositionSize` → `req.Size`;
  6. вернуть `ExecutionRequest` воркеру.
- `applyOpenResult`:
  - `success` («принято», fill может быть **partial/0**) → позиция остаётся `opening` (held); `open` здесь
    **НЕ ставится** — по завершённому исполнению (settled fill>0) это делает `OrderStreamHandler`
    (см. §2.6/req 18); частично открытая позиция после settled становится `open` и закрываема;
  - `failure` (отказ размещения) → `MarkFailed` (`opening→failed`), снять pending. **Без «реверта»** (в отличие от closing) — сделки нет.
- `applyCloseResult` (t-32 уточнение): `success` («принято») → `closed` **НЕ ставится** — только при
  ПОЛНОМ исполнении заявки закрытия (весь объём закрыт), подтверждение — `OrderStreamHandler`; частичное закрытие
  оставляет остаток в `open`; `failure` (отказ без сделок) → `RevertClosing` (`closing→open`).
- In-memory `pending`/`pendingPos` в сегменте — **только корреляция по `requestID`**, не статус: статус
  открывающей называется только `opening` (см. §2.1); слово «pending» после удаления `PositionStatusPending`
  статусом не является, in-memory `pending[symbol]` — in-flight-корреляция (гейт `in_flight`), `pendingPos[symbol]`
  — восстановленная `opening` (гейт `open_pending`).

### 2.4 Гейтинг (`heldOfLocked` / `onOpenSignal`)
- `heldOfLocked`: условие `Status == open || Status == closing` → добавить **`|| Status == opening`** (и `GetPosition` вернёт `opening` как held — блокирует повторный open).
- `pendingPos` (восстановленная opening) — по-прежнему блокирует (гейт `open_pending`, 26g).
- **Порядок проверок закрытия однозначен:** закрытие по `opening` отсекается `no_position` **до** чтения размера
  закрытия из канона; `filled_quantity` открывающей (`AC-EDGE-CLOSE.1`) читается **только** для закрытия по
  подтверждённой `open`.

### 2.5 Восстановление (`book_recovery.go`)
- Выборка: `GetClosingOrOpenPositionsByRobot` (`open|closing`) → расширить до **`open|closing|opening`** и
  **переименовать в `GetHeldPositionsByRobot`** (решение по имени принято — req «Уточнения»).
- `reconcileOpenClosing(ctx, p, byPos)` — ветка для `p.Status == opening` (контраст: для `closing` в том же
  случае — `closing → failed` + ошибка; для `open` — `keep`, доверие персист-состоянию):
  - открывающая (`lastMatchingOrder(byPos[p.ID], p.Side)`):
    - **FILLED** → `restoreOpenConfirmed` (`opening → open`, объём = полный fill);
    - **PARTIALLY_FILLED в завершённом (terminal) состоянии / settled-partial** (остаток CANCELED/EXPIRED) →
      `opening → open` с объёмом = **фактический fill** (согласуется с req 18);
    - **ACTIVE** (NEW / PARTIALLY_FILLED-в-процессе) → `restorePending → restoreOpening` (остаётся `opening`,
      held-блокировка);
    - **terminal не-исполненная (0 fill) / нет вовсе** → `opening → failed` + `errors.Errorf` (аналог
      `restorePhantomOpen`); рассинхрон + failMarkFail → обёрнутая ошибка наверх (AC-ERR.2).
  - **Данные для settled-partial:** различить «PARTIALLY_FILLED с завершившимся остатком» от «PARTIALLY_FILLED
    в-процессе» по одному `classifyOrder` (3-way: FILLED/ACTIVE/terminal) нельзя — нужны факт терминальности
    ордера и `filled`-объём (колонка `filled` / статус ордера в срезе `GetOrders`/стрим). Реализуется вместе
    с `filled`-колонкой (Раздел 2).
- Приоритет ордера закрытия: для `opening` релевантен **только** открывающий ордер (заявки закрытия ещё нет по
  определению).

### 2.6 Гонка со стримом (решено: single-author, см. ADR)
- Два источника подтверждения: локальный `ExecutionResult` (воркер) и событие стрима (другая горутина). Защита:
  - идемпотентность переходов по `orderID` / `status` (`transition` уже no-op для уже-в-целевом);
  - только монотонные переходы (`opening→open→closing→closed`, ± `failed`), stale игнорируются;
  - единый владелец **финального статуса** (`open`/`closed` — только `OrderStreamHandler`, single-author);
    команды (размещение open/close) — только из воркера, стрим лишь подтверждает/обновляет статус —
    явная стратегия владения против второго писателя (см. ADR).

---

## 3. Восстановление — не при развёртывании

### 3.1 Сейчас
`Runner.Start` вызывает блокирующий `facade.Restore` (→ `RestorePositions`, `GetOrders` + ретраи до `restoreOrdersMaxAttempts`, backoff), т.е. deploy завязан на брокера.

### 3.2 Целевой поток
1. На старте (`Runner.Start`): **лёгкая неблокирующая загрузка** из БД — draft/open/closing/opening для символа в сегмент. Никаких `GetOrders` на пути старта.
2. **Фоновая конвергенция:** position manager запускает фоновую задачу сверки: primary — события реального стрима (раздел 4); fallback — периодический `GetOrders` (и по потере стрима).
3. **Гейт:** робот получает сигналы, но **не размещает** заявки по символу, пока его позиция не сведена со стримом. Флаг «reconciled» — **per-(robotID, symbol)** (собственный в `bookSegment` каждого робота, не общий на символ; роботы по одному символу его не «делят»). Гейт стоит **единым guard'ом перед ОБОИМИ путями размещения** — открывающим и закрывающим (`not_reconciled`), а не только в `onOpenSignal`. Снимается при первом событии/сверке. Неторгование по несведённому состоянию — вместо отказа старта.
4. Эскалация: только если конвергенция не завершилась за разумное время / стрим недоступен — по политике (не фатальный отказ deploy, а отложенный сигналами гейт).

### 3.3 Развилки (решены в требованиях, см. «Уточнения»/req 21)
- что считается «сведённой» позицией — **первое событие стрима по символу с меткой ЭТОГО робота ИЛИ первая
  успешная fallback-сверка** `GetOrders`; реплей-событие по символу тоже снимает гейт (req 27). При нескольких
  роботах на один символ сходимость снимает гейт **только у того робота, чьей меткой (`robotID`) атрибутировано
  событие** — у остальных символ остаётся несведённым (у них свой фактический инвентарь);
- таймаут/поведение, если стрим так и не поднялся — **робот остаётся введённым, но не размещает заявки по
  символу (холод во гейте) + эскалация по политике/порогам; НЕ фатальный стоп, деплой не валится** (req 22).
- **символ с пустым активным инвентарём** (нет open/closing/opening и draft/pendingPos) — сведён сразу, новое
  открытие не ждёт стрим (обоснование инварианта «non-terminal заявка ⇒ draft-строка» — в req 21);
- **два вида рестарта:** рестарт робота (сегмент жив) → гейт остаётся открытым; рестарт процесса (in-memory
  потерян) → гейт заново закрывается до первой сходимости (req 21.a/21.b).

---

## 4. Реальный стрим заявок счёта

### 4.1 `OrderStreamProvider`
- **Паттерн:** ОДИН поток на счёт на жизнь **процесса** (потребитель — `PositionBook`, а не робот; НЕ
  owner/refcount по роботам, в отличие от ценового провайдера); `Start(accountID, onLost)` идемпотентно
  создаёт стрим, `Stop()` гасит при остановке процесса; per-счёт `ctx`/`cancel`; reconnect/backoff (не более
  `MaxAttempts`), потеря потока → единый process-wide `onLost` (ре-арм гейтов reconciled всех роботов +
  GetOrders-сверка) → эскалация process-wide; `IsRunning` по аналогии.
- **События:** статусы заявок/позиций счёта из Finam `StreamingService` (order-status, position). Атрибуция: разбор метки `comment = robotID:positionID:side` → маршрутизация события в сегмент нужного робота.
- **Новые интерфейсы подписки:** `AccountOrderSubscriber` (аналог `RealtimePriceSubscriber`), очередь/воркер на подписчика.

### 4.2 Обработчик стрима заявок — `OrderStreamHandler`
`OrderStreamHandler` — **обработчик стрима заявок счёта** (имя компонента в документации/коде).
Потребитель `OrderStreamProvider` (через `AccountOrderSubscriber`, очередь/воркер на подписку). Для каждого
события:
  1. определить `(robotID, positionID, side)` по метке `comment`;
  2. найти сегмент (создать/получить по `robotID`) в ядре `PositionBook`, применить состояние заявки;
  3. идемпотентная/монотонная простановка (`opening→open→closing→closed`, ± `failed`), stale ignored;
  4. неизвестная позиция/чужой робот → log + ignore (аналог AC-EDGE.6 для restore, распространить на стрим);
  5. снимает гейт reconciled по символу (первая сходимость).
`OrderStreamHandler` **не** является владельцем записи: команды open/close — только из воркера (фасад),
стрим лишь подтверждает/обновляет статус (req 18 → §2.6).

### 4.2а Ответственность в position manager
| Компонент | Ответственность |
|---|---|
| **RobotPositionFacade** | per-робот активность: воркер/очередь (AsyncBus), inline `Executor`, цепочка сигнала `onStrategySignal`, эскалация; `GetPosition` — чтение памяти ядра. Владелец «команды» open/close. |
| **PositionBook / `bookSegment` (ядро)** | факты книги: сегменты, канон `byPos/bySymbol`, `pending`/`pendingPos`, гейты (in_flight / duplicate_open / open_pending / reconciled), `HandleStrategySignal` + `HandleExecutionResult` (apply-переходы), `GetPosition` (только память). |
| **OrderStreamHandler** | потребление стрима и маршрутизация событий в ядро; атрибуция по метке; **владелец финального статуса** (`open`/`closed`, single-author, см. ADR). |

### 4.3 Fallback сверки
- Регулярная и по-потере `GetOrders` восстанавливает пропущенные между реконнектами события.

### 4.4 Метрики/наблюдаемость
- Счётчики по образцу `PriceStreamMetrics`: `StreamLost/Reconnected/ReconnectExhausted` для стрима заявок (атрибуция robotID).

---

## 5. Порядок и защита
- Раздел 1 (риск) и Раздел 2 (`opening`) независимы → параллельно.
- Раздел 4 (стрим) опирается на идемпотентные переходы Раздела 2 (иначе события стрима гоняются с локальным `ExecutionResult` без персистентной защиты).
- Раздел 3 (restore) — после Раздела 4 (стрим = источник истины).
- **Самый крупный/рискованный — Раздел 4**; не начинать, пока Раздел 2 не даст монотонных идемпотентных переходов.

---

## Зафиксированные решения
- Транзиент `opening` ставится **до** размещения (как closing, AC-HAPPY.1).
- Риск-пакет `internal/trading_robot/risk_management` создан: `RiskManager`, `SizeRequest`, `FixedAllocationRisk` (пока хардкод-сайз).
- Сайз в сигнале не передаётся (`StrategySignal.Size` удаляется).
- **Размер позиции не насчитывается и не персистится как самовычисленное значение на позиции** — источник
  истины размера для close (и восстановления) — **фактически исполненное количество открывающей заявки у
  брокера** (объём из статуса/события открывающего ордера — OrderStreamHandler/`GetOrders`/restore; **НЕ из
  `ExecutionResult.FilledQuantity`**, который на синхронном `Place` ещё `0`), с учётом partially-filled.
- **Персист fill на заявке, не на позиции:** объём заполнения — колонка `finam_orders.filled_quantity` (**уже
  существует**); T-32 переводит её из «снимок на размещении» (сейчас `0` на синхронном `Place`) в **авторитетный
  объём, обновляемый путём подтверждения** (стрим/`GetOrders`/restore). Близ-размер = `filled_quantity`
  открывающей; остаток после частичного закрытия = `filled_quantity`(открывающей) − Σ`filled_quantity`(закрывающих) —
  восстанавливается из заявок при рестарте. Новых DDL не нужно.
- **Статус `opening` без DDL:** `finam_positions.status` — `VARCHAR(20)` без CHECK; data-миграция
  `UPDATE ... SET status='opening' WHERE status='pending'` (легаси-pending при деплое).
- **Сверка заявок — по полученным заявкам, независимо от их даты:** брокер может присылать старые заявки
  (вплоть до вчерашних) в реплее и live-потоке; классификация только по фактическому статусу заявки
  (FILLED/ACTIVE/terminal), дата не участвует; регресс подтверждённого статуса недопустим. Прежняя
  эвристика «старше дня — не признак phantom» отменяется.
- **Гейт reconciled** (два состояния): **закрыт** = блокирует размещение по символу до сходимости (**и open,
  и close** — единый guard перед обоими путями размещения); **открыт** = размещение разрешено. per-(robotID,
  symbol) (собственный в `bookSegment` каждого робота, не общий на символ), in-memory, не персистится.
- **Исполнение и переходы (по заказчику).** Синхронный `ExecutionResult.Success` («принято») `open`/`closed`
  **не** ставит (fill может быть partial/0, контракт Executor). **Opening `opening→open`** — при
  **завершённом исполнении с ненулевым fill** (settled: FILLED / PARTIALLY_FILLED с завершившимся остатком),
  объём = фактический fill; частично открытая позиция закрываема (close не теряется). **Closing
  `closing→closed` — только при ПОЛНОМ исполнении закрывающей заявки** (весь объём закрыт); частичное закрытие
  оставляет остаток в `open`. Authority завершённого/полного исполнения — `OrderStreamHandler` (равнозначно
  fill-конвергенция `GetOrders`/restore).
- **Окно `opening` не closeable.** Близ штатно по `open` (settled fill>0, подтверждён стримом); закрытие по `opening`
  (принято-не-подтверждено) отклоняется `no_position` — допустимое узкое окно (следующее решение по
  `open`-снапшоту закрывает). Переход `opening→closing` не вводится; `ClosePosition` без `opening` in fromStatuses.
  Порядок проверок однозначен: закрытие по `opening` отсекается `no_position` **до** чтения размера закрытия из канона;
  `filled_quantity` открывающей читается только для закрытия по подтверждённой `open`. (Решение заказчика.)

---

## Диаграммы

### 1. Состояния позиции (жизненный цикл с транзиентом `opening`)

```mermaid
stateDiagram-v2
    direction LR
    [*] --> draft : CreatePosition (вне лока)
    draft --> opening : MarkOpening (персист ДО размещения)
    opening --> open   : OrderStreamHandler — завершённое исполнение, settled fill>0 (стрим FILLED/GetOrders)
    opening --> failed : отказ размера / сбой MarkOpening / terminal-неисполненная при restore
    draft --> open     : restoreOpen — fill по брокеру (восстановление)
    draft --> failed   : откат «зависшего» draft (26a)
    draft --> opening  : restorePending→opening (ACTIVE, held-блок)
    open --> closing   : MarkClosing (персист ДО размещения закрытия)
    closing --> closed : ClosePosition (fill)
    closing --> open   : RevertClosing (отказ закрытия — сделки нет)
    open --> failed    : restorePhantomOpen (не подтверждён)
    closed --> [*]
    failed --> [*]

    note right of opening
        pending → opening (t-32).
        opening = held: блокирует новый open
        (heldOfLocked + duplicate_open/open_pending)
    end note
```

### 2. Гейт reconciled (закрыт / открыт)

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Closed : рестарт процесса (флаг сброшен)
    Closed --> Closed : сигнал (размещение блокируется)
    Closed --> Open : первая сходимость по символу (событие стрима ИЛИ успешная GetOrders)
    Open --> Open : сигнал (размещение разрешено)
    Open --> [*]

    note right of Closed
        per-(robotID, symbol), in-memory, НЕ персистится.
        Гейт стоит перед ОБОИМИ путями размещения (open и close).
        Пустой активный инвентарь (нет open/closing/opening
        и нет draft/pendingPos; closed/failed не в счёт) → сразу Open:
        сверять нечего, инвариант «non-terminal заявка ⇒ draft-строка»
        ⟹ нет скрытой позиции. Символ открывается заново после закрытия
        без ожидания стрима.
        Несколько роботов на символ не «делят» флаг: сходимость по метке
        робота снимает гейт только у него.
        Рестарт робота (жив сегмент) → гейт остаётся открытым,
        пока жив стрим (потеря стрима → onLost → Closed).
    end note
```

### 3. Последовательность «старт → гейт закрыт → событие стрима → гейт открыт → open»

```mermaid
sequenceDiagram
    autonumber
    participant S as Робот/Strategy
    participant F as RobotPositionFacade<br/>(воркер + inline Executor)
    participant PM as Ядро PositionBook / bookSegment
    participant DB as PostgreSQL
    participant OH as OrderStreamHandler<br/>(обработчик стрима заявок)
    participant ST as OrderStreamProvider<br/>(Finam Streaming)

    Note over S,ST: ══ ПРОГРЕВ (СТАРТ) ══
    F->>F: Runner.Start — лёгкая загрузка held (open|closing|opening)
    F->>PM: загрузить held по символу в сегмент (Restore→Start, AC-EDGE.12)
    PM->>DB: выборка held (open|closing|opening)
    Note right of PM: reconciled[SYM] = false → ГЕЙТ ЗАКРЫТ
    F->>F: активировать воркер робота (после загрузки)

    Note over S,ST: ══ ВОССТАНОВЛЕНИЕ / КОНВЕРГЕНЦИЯ ══
    Note over OH,ST: стрим заявок уже поднят на жизнь процесса (Start один раз, OH подписан process-level)
    OH->>ST: subscribe (один раз на счёт, НЕ refcount по роботам)
    ST-->>OH: реплей/снапшот заявок (включая старые/вчерашние) + live
    OH->>OH: атрибуция метки robotID:positionID:side
    OH->>PM: событие по SYM — источник истины (подтверждение, не команда)
    PM->>PM: применить идемпотентно/монотонно (по статусу, дата не участвует)
    PM->>DB: подтвердить/обновить статус персистентно (MarkOpen/MarkFailed/ClosePosition) — реплей = тот же путь, что live
    Note right of PM: reconciled[SYM] = true → ГЕЙТ ОТКРЫТ
    ST-->>OH: live-события (продолжение)

    Note over S,ST: ══ РАБОТА ПО СТРИМУ ЗАЯВОК (ФОНОВАЯ) ══
    ST-->>OH: live-события статусов заявок/позиций счёта
    OH->>OH: атрибуция метки → сегмент робота
    OH->>PM: применить статус (подтверждение, не команда)
    PM->>PM: идемпотентно/монотонно (opening→open→closing→closed, ±failed)
    PM->>DB: MarkOpen (opening→open) — завершённое исполнение, settled fill>0 (FILLED/terminal), иначе MarkFailed
    PM->>DB: подтверждает/обновляет статус персистентно

    Note over S,ST: ══ РАБОТА ПО СИГНАЛАМ СТРАТЕГИЙ (ХИТ-ПУТЬ) ══
    S->>F: движок: снапшот позиции для решения
    F->>PM: GetPosition(SYM) — чтение памяти ядра
    PM-->>F: позиция по SYM (nil → открывать / Open → закрытие)
    F-->>S: снапшот позиции
    S->>F: StrategySignal(IntentOpen, SYM) [позиции нет] — в шину робота
    F->>F: воркер: onStrategySignal (цепочка, inline Executor)
    F->>PM: HandleStrategySignal (onOpenSignal)
    PM->>PM: гейт reconciled[SYM]? → открыт
    PM->>PM: гейты in_flight / duplicate_open / open_pending → ok
    PM->>DB: CreatePosition(draft)
    PM->>DB: MarkOpening (draft→opening)
    PM->>PM: risk.ComputePositionSize → size (size>0)
    PM-->>F: ExecutionRequest(SYM, Side, Size, PositionID)
    F->>F: Executor.Place (inline): PlaceOrderWithComment → у брокера
    F-->>F: ExecutionResult{Success:true, FilledQuantity}
    F->>PM: HandleExecutionResult
    PM->>PM: принято — остаётся opening (полный fill не подтверждён),<br/>отказ → MarkFailed (opening→failed)
    Note over F,PM: open при завершённом исполнении (settled fill>0) ставит OrderStreamHandler<br/>(тот же идемпотентный MarkOpen). Воркер командует и подтверждает отказ, стрим владеет финальным статусом.

    Note over S,ST: ══ ЗАКРЫТИЕ (ЗЕРКАЛЬНО) ══
    S->>F: StrategySignal(IntentClose, SYM, PositionID) [позиция Open]
    F->>F: воркер: onStrategySignal
    F->>PM: HandleStrategySignal (onCloseSignal)
    PM->>PM: гейт in_flight → ok, PositionID == открытая позиция (сверка, N5)
    PM->>DB: MarkClosing (open→closing) — до размещения заявки закрытия
    PM-->>F: ExecutionRequest (close, PositionID)
    F->>F: Executor.Place (inline): ордер закрытия у брокера
    F-->>F: ExecutionResult{Success:true}
    F->>PM: HandleExecutionResult
    PM->>PM: принято — закрытие не подтверждено, отказ без сделок → RevertClosing (closing→open)
    PM->>DB: ClosePosition (closing→closed) — только при ПОЛНОМ fill закрытия (OrderStreamHandler)
    PM->>PM: удалить из канона, снять pending
    Note over F,PM: закрытие завершается только при полном исполнении заявки закрытия,<br/>частичное закрытие оставляет остаток в open (объём = фактический fill).
```

Ключевые отличия от текущего состояния (t-27/t-26):
- ~~`pending`~~ → `opening`; открывающий статус персистится **до** размещения (как `closing`).
- Восстановление **не** на пути `Runner.Start` (нет `GetOrders` на старте) — гейт reconciled закрывает
  размещение до сходимости.
- Live-путь (шаг PlaceOrder→ExecutionResult) не меняется для робота; команды — из воркера, финальный
  статус (`open`/`closed`) — только из `OrderStreamHandler` (single-author, см. ADR ниже).

---

## ADR: владелец финального статуса позиции — `OrderStreamHandler` (single-author)

**Контекст.** У позиции два связанных, но разных понятия «записи»: (1) **команды** — создать/открыть
(`draft`/`opening`/`closing`), разместить заявку, обработать отказ; (2) **финальный статус** — переход в
`open`/`closed` по факту исполнения. `OrderStreamHandler` нужен в любом случае (стрим/конвергенция/
восстановление), поэтому развилка не «есть ли стрим», а **кто пишет финальный статус**.

**Решение.**
- **`OrderStreamHandler` — единственный владелец FILL-подтверждаемого финального статуса**: `opening→open`
  при завершённом исполнении с ненулевым fill (settled, объём = фактический fill) и `closing→closed` при
  полном исполнении заявки закрытия пишет только он. Равнозначная fill-конвергенция `GetOrders`/restore — тот
  же концептуальный источник (подтверждение исполнения), а не конкурент.
- **Воркер не пишет fill-`open`/`closed`**; его зона — команды: `CreatePosition`, `MarkOpening`/`MarkClosing`,
  размещение, и **rejection-переходы** (`MarkFailed` при отказе, `RevertClosing` `closing→open` при отказе
  закрытия). Эти переходы — исходы команды (не fill-подтверждения) и в single-author не входят: single-author
  распространяется только на переходы, вызванные подтверждением исполнения (`opening→open`, `closing→closed`).
  `ExecutionResult.Success` («принято») не является подтверждением исполнения и эти переходы не инициирует.

**Почему (complexity-обоснование).** Раз стрим/`GetOrders` обязательны, альтернатива «воркер пишет
`open`/`closed`» приводила бы к **двум владельцам финального статуса** и пожизненному арбитражу
(ExecutionResult vs стрим: кто прав, приоритет объёма) + некорректности при partial-fill (открытие по
приёму). Single-author (`OrderStreamHandler`) убирает арбитраж финального статуса и делает отложенную
запись детерминированной и легко тестируемой. Цена — лишь deferred-латентность перехода в `open`/`closed`,
что для long-running рантайма некритично.

**Следствия для документации/кода.**
- Термины: «единый владелец записи» трактуется как **«финальный статус пишет один компонент —
  `OrderStreamHandler`»**; «команды из воркера» — про размещение/первичные переходы и обработку отказа.
- `MarkOpen`/`ClosePosition` вызываются только из подтверждающего пути (стрим/сходимость).
- Монотонность/идемпотентность переходов (req 18) — обязательный каркас, на котором держится single-author.
