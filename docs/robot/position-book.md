# PositionBook — книга позиций

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [position-lifecycle/r01](../../spec/contracts/position-lifecycle/r01.md), [trade-accounting/r01](../../spec/contracts/trade-accounting/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Робот-агностичный реестр **сегментов** книги позиций (один сегмент на робота, ключ `robotID`). Владеет `Bootstrap`; после рестарта сегменты создаются заново из персистентных данных. Перенесено из `architecture.md` + диаграммы `spec/t-32` (position-manager-refactoring).

**Статус t-63:** [независимая проверка r4](<../../spec/backlog/t-63. account-identity-scoping/final-verification.md>) —
«ТРЕБУЕТ ДОРАБОТКИ». Описанные ниже требования к identity/replay/completeness задают обязательный
контракт; их полное выполнение текущей реализацией ещё не подтверждено. Ход исправлений и проверок
отражён в [журнале corrections и текущем status](<../../spec/backlog/t-63. account-identity-scoping/fixes-and-updates.md>).

## 1. Роль

Каждый segment привязан к явному `account_id` и robot UUID. Order/trade events проходят проверку
account/robot/position до создания segment, изменения canonical state или persistence; display name
не участвует в маршрутизации.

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
    opening --> open   : broker fill evidence, quantity>0 (стрим/GetOrders)
    opening --> failed : отказ размера / сбой MarkOpening / terminal-неисполненная при restore
    draft --> open     : restoreOpen — fill по брокеру (восстановление)
    draft --> failed   : откат «зависшего» draft (26a)
    draft --> opening  : restorePending→opening (ACTIVE, held-блок)
    open --> closing   : committed успешный ExecutionResult
    closing --> closed : terminal fact закрывающей заявки (стрим/сверка)
    open --> closed    : terminal fact пришёл раньше результата
    closing --> open   : recovery подтвердил неисполнение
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
- Для открытия `MarkOpening` сохраняется до размещения. Для закрытия сигнал только резервирует in-memory pending: `closing` записывается после успешного `ExecutionResult` вместе с canonical order identity.
- `opening→open` подтверждается broker fill evidence с положительным объёмом; `closing→closed` — исполненным terminal close-order fact из стрима или reconciliation. Same-effect повторный факт не создаёт второй переход; terminal состояние не регрессирует.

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
    Note over PM: Сигнал оставляет persisted status=open; в памяти устанавливается pending
    PM-->>F: ExecutionRequest (close, PositionID)
    F->>F: Executor.Place (inline): ордер закрытия у брокера
    F-->>F: ExecutionResult{Success:true}
    F->>PM: HandleExecutionResult
    PM->>PM: успех фиксирует closing; отказ размещения сохраняет open и снимает matching pending
    PM->>DB: успешный ExecutionResult: committed open→closing + canonical order identity
    Note over F,PM: Результат может прийти после terminal stream fact; тогда проверяется persisted status/evidence,<br/>закрытая позиция остаётся terminal и снимается только matching pending.
    PM->>DB: terminal close fact из OrderStreamHandler/reconciliation: open|closing→closed
    PM->>PM: синхронизировать канон и удалить закрытую позицию, снять matching pending
    Note over F,PM: Placement success не подтверждает fill. PARTIALLY_FILLED оставляет позицию в closing;<br/>FILLED/EXECUTED terminal fact закрывает её, а volume mismatch остаётся отдельным trade-catch-up warning.
```

### 4a. Ordering, транзакции и восстановление (t-65)

Результат размещения и order stream могут прийти в любом порядке. Все result, order и trade apply по позиции
сериализуются общим process-local ref-counted position lock в `PositionBook`, общим для сегментов. Перед
записью после ожидания владелец повторно читает актуальную scoped position/evidence. Это упорядочивает только
goroutines одного процесса: межпроцессную атомарность и повторную проверку owner/status обеспечивает SQL
транзакция с row locks.

Runtime вызывает `ApplyPositionCommitted`: метод сам открывает и завершает транзакцию, а snapshot становится
результатом только после успешного commit. Обычные store методы внутри caller transaction сохраняют borrowed
ownership и подчиняются caller commit/rollback. Runtime entry points отвергают ambient transaction context,
чтобы committed API не вложился в чужую транзакцию. Guard стоит на `HandleStrategySignal`,
`HandleExecutionResult`, `ApplyOrderState`/`ApplyOrderStateForCatchUp`, `ApplyTrade`, order/trade catch-up и
reconciliation (`ReconcileFromOrders`, `ReconcileFromOrdersForCatchUp`, `ReconcileFromTrades`,
`ReconcileFromTradesForCatchUp`, `ReconcileSymbol`), а также `RestorePositions` и `LoadHeld`.

`LoadHeld` использует первоначальный список только как набор candidate IDs. Для каждой позиции он берёт общий
lock и перечитывает строку; только актуальные `open|closing|opening` синхронизируются в канон. Исчезнувшая,
закрытая или сменившая owner/symbol позиция удаляется как candidate, без очистки другого `pendingPos`.
Heavy recovery также получает broker snapshot вне lock, затем по одной позиции блокирует, повторно читает
persisted state/evidence и применяет только ещё актуальный candidate. Сетевой read и retry не удерживают lock.

| Текущее состояние | Результат/факт с тем же canonical evidence | Результат/факт с другим или отсутствующим evidence |
|---|---|---|
| `open` | Успешный close result атомарно связывает `OrderRef.IdentityID` и ставит `closing`; terminal close fact может сразу поставить `closed` | Неуспешный или active/partial факт не закрывает позицию; несовпадающий typed evidence отклоняется |
| `closing` | Повторный result — same-effect no-op; terminal close fact переводит в `closed` | Identity conflict; статус, audit и чужой pending сохраняются |
| `closed` | Повторный result с той же identity — terminal no-op и cleanup только matching pending; stream replay — no-op без регрессии | Conflict/no-op без регрессии статуса и без broad cleanup |
| `draft`, `opening`, `failed` | Close transition недопустим | Без изменения persisted state и pending другого владельца |

Scoped runtime подтверждает account и typed `OrderRef.IdentityID`; совпадение сырого `OrderID` с `ExecID`
или одинаковая строка в другом account не доказывает same effect. Время доставки события не заменяет evidence.

Trade insert сериализован тем же position lock вместе с последующим пересчётом агрегатов. При transient DB
ошибке текущая попытка освобождает lock до bounded cancellable backoff; после ожидания lock берётся заново и
позиция/owner перечитываются перед следующей попыткой. Успешная вставка удерживает lock на apply агрегатов;
duplicate, refusal, exhaustion и cancellation выходят без удержания lock.

Ordering не превращает независимые ленты в гарантированно lossless intake. Trade-before-order без известной
attribution может быть проигнорирован и потребовать операторского разбора; durable inbox/late attribution
принадлежат [t-53](<../../spec/backlog/t-53. commission-external-trades/proposal.md>). Неопределённый результат
размещения сохраняет fail-safe pending до resolver [t-69](<../../spec/backlog/t-69. durable-placement-attempts/proposal.md>);
не следует повторять placement вручную, как будто заявка точно не создана. Order-apply escalation и
freshness/completeness resolver остаются у [t-51](<../../spec/backlog/t-51. reconciliation-protections/proposal.md>)/t-69.
Order/status facts сами по себе не доказывают net-position consistency (t-73/t-51). Transport lifecycle и
placement retry принадлежат [t-41](<../../spec/t-41. price-stream-staleness-closing/integration-contract-t50.md>).
Логи conflict/recovery и reconciliation/operator review дают диагностику; они не доказывают внешнее исполнение
и не обещают автоматическое восстановление.

Изменение runtime-only: схема БД и persistent shape не меняются. Совместимый runtime/store набор выпускается
одним релизом; rollback старого runtime не требует data rollback, но возвращает известный риск гонки status.
Live rollout этим описанием не выполняется.

## 5. Трейд-лента (исполнения) и сериализация двух лент (t-34)

Рядом со статус-лентой заявок работает **вторая лента — исполнения счёта** (`TradeStreamProvider` →
`ApplyTrade`, [order-management.md](order-management.md)):

- **ApplyTrade** — применяет исполнение к позиции через общий resolver: typed O/E lookup и
  сохранённая attribution сопоставляются с меткой `Comment`, account и persisted owners. Противоречие
  не разрешается молчаливым fallback на comment. Персист — в `finam_trades`; классификация вход/выход
  использует canonical identity UUID и entry/exit refs, а не равенство raw O/E строк.
- **Пересчёт агрегатов** (`entry_fill/exit_fill` VWAP по стороне, `profit`, `slippage_entry/exit = |fill − signal|`)
  — на двух точках: переход в `closed` и сохранение трейда при **уже закрытой** позиции (догон задним числом).
  Пока позиция открыта — агрегаты NULL (норма, AC-EDGE.3).
- **Единый автор метрик** — трейд-лента: committed close transition обновляет status/closed_at и typed
  close-order evidence; метрики (`profit`/цены`/slippage`) не пишет (треб. 8, AC-HAPPY.7).
- **Цены сигнала** — `signal_entry_price` (при создании `draft`), `signal_exit_price` (на `onCloseSignal`, операция
  `SetSignalExitPrice`; **НЕ на `MarkClosing`**): `closing` ставится после успешного close `ExecutionResult`.
- **Сериализация двух лент** `ApplyOrderState`/`ApplyTrade` — общий process-local per-position lock
  `PositionBook.lockPosition`, без внешних RPC/backoff под lock; после него кратко берётся `segMu`. Две ленты по одной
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
  атрибуция отсеивает сторонние, дедуп по `(account_id, trade_id)`, агрегаты закрытых пересчитываются на догоне. Сбой — НЕ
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

## 6. Account и broker identity (t-63)

Обязательный контракт t-63: заявки в книге хранят canonical `OrderRef`, поэтому E-only не превращается в O. Trade replay применяет
агрегаты ровно один раз: совместимый replay не повторяет effect, content conflict не перезаписывает
победивший факт. Raw inbox/late attribution/commission/external trades остаются t-53, а arbitration
гонок terminal status — t-65.

Recovery читает `ListKnownOrders` по canonical identity, включая nullable payload: observed fill остаётся
десятичным и объединяется с payload fill максимумом. Position transitions требуют canonical ref; source
lookup failure не разрешает raw-ID fallback. После account-wide `GetOrders` completeness проверяется
для каждой held/pending позиции отдельно: unresolved позиция остаётся gated, другие позиции открываются.
Для trade с исчезнувшим parent книга сначала передаёт сохранённое typed attribution в exact-replay
арбитр; только совместимый replay завершается no-op, новая запись по отсутствующему parent не создаётся.

Для canonical typed repeat после доказанного E/E→O/E исходная source history не переписывается;
его нельзя смешивать с более узким exact orphan replay без родителей. В task-9.1 plan r11
этот путь проверяется через реальную historical schema → D1/D3 → stream(O,E), отдельно с comment
и без него → новую книгу → O-only trade без comment. Повторный trade не создаёт segment и не
меняет сохранённые факты. Store возвращает прежний payload UUID при canonical repeat.
Отдельные сценарии проверяют payloadless durable evidence до позднего E-only placement,
позиционную ссылку E-only после Executor и мигрированный orphan replay без изменения чужих gates.
`LookupKnownOrder` возвращает attribution; наличие payload проверяется через `GetOrderByID`
и recovery-инвентарь `ListKnownOrders`. Это implementation evidence, а не закрытие FVER-005 в итоговом 06.
Подтверждённый run закрывающей заявки/исполнения может отличаться от run позиции при общем robot/account.
Resolver передаёт `KnownOrder.RunID` в evidence и trade persistence отдельно от полей позиции.
`orderRefForPosition` использует сохранённую identity; при отсутствии known metadata новый fact
получает неизвестный run (NULL), а не `position.RunID` или текущий `segment.runID`.
Task-9.2 plan r11 проверяет два ненулевых R1/R2 одного robot, live order/trade и новую книгу при
recovery: позиция сохраняет R1, известный закрывающий fact — R2. Чужой run по-прежнему отклоняет
store parent guard. Это исправление FVER-015 не меняет run manager, lease policy и исторические строки;
закрытие finding остаётся итоговому этапу 06 исполнителем.

Completeness обязательна на всех путях false→true `reconciled` и до записи derived aggregates,
quality/health effects. Поздний no-op закрытой позиции не открывает gate другой активной позиции
того же symbol. В task-9.3 plan r12 все production writers true используют общий completeness path:
под `segMu` снимаются полный отсортированный набор active IDs и token; `CheckLegacyPosition`
выполняется по каждому ID вне `book.mu/segMu`, затем commit под `segMu` сверяет оба значения.
`ResetGate`, `ResetAllGates` и legacy refusal facade атомарно меняют token и пишут false, даже если
символ уже не сведён. Поздний результат прежней проверки не отменяет reset. Следующий reconcile
после reset может открыть gate при полном inventory без unknown sources/refs.

Token — непустой объект в памяти segment; это не transport generation и не новая стадия readiness.
Смена inventory проверяется отдельно. Закрытая unrelated unknown history не блокирует чистую active
позицию; source-only и refs-only unknown сохраняют запрет для связанной позиции после restart/snapshot.
`recalcPosition` проверяет completeness до чтения trade aggregates, UPDATE metrics и quality/health
callbacks; typed refusal не запускает infra retry/fatal. Прямой executor сохраняет отдельный guard
перед open/close RPC. Runtime evidence находится в status task-9.3; FVER-006 закрывает только новый
независимый этап 06, не эта документация.

## 7. Связанные

- [position-facade.md](position-facade.md) — как робот получает доступ к сегменту.
- [order-management.md](order-management.md) — атрибуция событий стрима в сегмент.
- [store.md](store.md) — таблицы `finam_positions` / `finam_orders`.
- Задачи: t-22, t-23/t-32, t-27 (персист closing), t-37 (order-interleaving), t-39 (recovery).
