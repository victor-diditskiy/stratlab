# PositionBook — книга позиций

Робот-агностичный реестр **сегментов** книги позиций (один сегмент на робота, ключ `robotID`). Владеет `Bootstrap`; сегменты переживают рестарт процесса (restore идемпотентен). Перенесено из `architecture.md` + диаграммы `spec/t-32` (position-manager-refactoring).

## 1. Роль

- Единое место, где хранится **фактическое** состояние позиций/заявок всех роботов процесса.
- Робот работает **через свой сегмент** ([RobotPositionFacade](position-facade.md)) — не владеет состоянием напрямую.
- Видна всему процессу, что позволяет общим сервисам (поток счёта, ссверка) писать в сегмент.
- Персистентность в БД; восстановление (`Restore`) повторно применимо.

## 2. Статус-автомат позиции

Позиция в сегменте проходит стадии `draft → opening → open → closing → closed/failed` (диаграмма из `t-32`):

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

Ключевые правила:
- **Persist до side-эффекта** — `MarkOpening`/`MarkClosing` пишутся в БД *до* размещения заявки (иначе краш между эффектом и записью потеряет состояние).
- **Финальный статус — только от потока счёта**: `opening→open` ставит `OrderStreamHandler` при завершённом исполнении (settled fill>0), `closing→closed` — только при *полном* fill заявки закрытия (частичное закрытие оставляет остаток в `open` по фактическому объёму).

## 3. Reconciled-гейт

Чтобы не открывать позицию до сходимости с брокером, перед путями размещения стоит **гейт сходимости** (in-memory, per `(robotID, symbol)`, не персистится):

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

## 4. Полный поток: прогрев, восстановление, работа

Сводная сцена от старта (прогрев held), через сходимость с потоком счёта, до hit-пути сигналов стратегии и закрытия (диаграмма из `t-32`):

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

## 5. Трейд-лента (исполнения) и сериализация двух лент (t-34)

Рядом со статус-лентой заявок работает **вторая лента — исполнения счёта** (`TradeStreamProvider` →
`ApplyTrade`, [order-management.md](order-management.md)):

- **ApplyTrade** — применяет исполнение к позиции: атрибуция каскадом (приоритет `order_id` → локальная
  `finam_orders`; фолбэк — метка `Comment`), персист в `finam_trades` (`position_id NOT NULL`), **ленивая
  классификация** вход/выход по связи `order_id` ↔ `open_order_id`/`close_order_id`.
- **Пересчёт агрегатов** (`entry_fill/exit_fill` VWAP по стороне, `profit`, `slippage_entry/exit = |fill − signal|`)
  — на двух точках: переход в `closed` и сохранение трейда при **уже закрытой** позиции (догон задним числом).
  Пока позиция открыта — агрегаты NULL (норма, AC-EDGE.3).
- **Единый автор метрик** — трейд-лента: `ClosePosition` обновляет только `status/closed_at/close_order_id`,
  метрики (`profit`/цены`/slippage`) не пишет (треб. 8, AC-HAPPY.7).
- **Цены сигнала** — `signal_entry_price` (при создании `draft`), `signal_exit_price` (на `onCloseSignal`, операция
  `SetSignalExitPrice`; **НЕ на `MarkClosing`**): `closing` ставится на размещении close-ордера.
- **Сериализация двух лент** `ApplyOrderState`/`ApplyTrade` — per-position мьютекс `posMu` в `bookSegment`
  (`lockPosition`, без внешних RPC под локом, единый порядок захвата: `posMu → segMu`). Две ленты по одной
  позиции не теряют обновления друг друга (AC-ERR.5). Терминальная `closed` по статусу закрывающей заявки —
  мгновенно; объём/`profit`/`slippage`/сверка — на догонке трейдов (полнота по инварианту
  `Σ traded.size == order.filled_quantity`; рассинхрон после сходимости → ERROR + критическая эскалация).
- **Точки пересчёта агрегатов** — ровно две: (а) сохранение трейда при **уже закрытой** позиции (`applyTrade`,
  догон задним числом, с проверкой рассинхрона объёмов — escalate); (б) переход в `closed` (`applyCloseFilled`
  из стрима заявок, финализация, escalate=false — трейды могут ещё быть в пути). Агрегаты пишутся
  `UpdatePositionMetrics` **только для закрытой** позиции; для open/closing/draft — NULL (AC-EDGE.3).
- **Восстановление исполнений** — `ReconcileFromTrades` (`trade_recovery.go`): одноразовый на процесс (`sync.Once`)
  pull трейдов счёта через `AccountService.GetTrades` + `ToTradeEvent`, обёрнут в общий `brokerretry.Retry`
  (bounded-окно ~4 попытки, `base 300ms →×2`, `cap 8s`). Применяется **тем же путём**, что live-стрим (`ApplyTrade`):
  атрибуция отсеивает сторонние, дедуп по `trade_id`, агрегаты закрытых пересчитываются на догоне. Сбой — НЕ
  фатален (AC-ERR.2), робот продолжает live-обработку. Провязка источника (адаптер над `AccountService.GetTrades`)
  — фаза 6 (DI, `SetTradesReader`); без неё метод — no-op.

## 5a. Предохранитель «не открывать в последний день обращения» (t-46)

На уровне книги применяется второй рубеж (помимо skip-open в стратегии): сигнал `IntentOpen` отклоняется,
если `sig.Symbol` находится в день `LastDayOfAppeal` — защита от любой стратегии / ошибки конфига открыть
позицию, которую на экспирации нельзя штатно закрыть.

- `PositionBook` получает опциональный `lastDayGate` (`IsLastDayOfAppeal(symbol, now) (bool, error)`),
  реализуется в DI (`lastDayNoOpenGate`) из `SecuritiesStore` по TradeCode (символ `CRU6@RTSX` → `CRU6`).
- Проверка в `onOpenSignal` — **до** взятия `segMu` и до создания pending/draft (сетевой запрос к сторе).
  Отказ — детерминированный `SignalOutcome{Rejected:true, Reason:"last_day_no_open"}` + Warn-лог.
- **Fail-open:** `nil`-гейт / ошибка стора / security не найден / `LastDayOfAppeal` не заполнен — открытие
  НЕ блокируется (предохранитель не ломает торговлю).
- Согласуется с движком/стратегией ([engine.md](engine.md#2b-последний-день-обращения-t-46)): книга запрещает
  открытие, движок ждёт штатного закрытия, стратегия форс-закрывает на 15:00.

## 6. Связанные

- [position-facade.md](position-facade.md) — как робот получает доступ к сегменту.
- [order-management.md](order-management.md) — атрибуция событий стрима в сегмент.
- [store.md](store.md) — таблицы `finam_positions` / `finam_orders`.
- Задачи: t-22, t-23/t-32, t-27 (персист closing), t-37 (order-interleaving), t-39 (recovery).
