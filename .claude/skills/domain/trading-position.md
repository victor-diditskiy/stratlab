# Domain skill: trading-position (книга позиций робота)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [position-lifecycle/r01](../../../spec/contracts/position-lifecycle/r01.md), [trade-accounting/r01](../../../spec/contracts/trade-accounting/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

_Для AI-агента. Обновлено: 2026-10-02 (t-63: scope, typed recovery и single apply)._

## Суть домена
Книга позиций — источник истины о позициях робота (треб. 2/7/8). Состоит из трёх слоёв:

1. `PositionBook` — общая книга, индексирует per-робот **сегменты** (`segments[robotID]`).
2. `bookSegment` — сегмент ОДНОГО робота, владеет в памяти фактами книги (канон позиций, pending).
3. `RobotPositionFacade` — per-робот фасад активности: владеет воркером/очередью (через AsyncBus),
   общим `Executor`, эскалацией; вызывается движком и воркером.

⚠️ **Ключевое после T-22:** ядро книги **не публикует `execution.request`** и не держит шину
(`NewPositionBook` получает явный account). Сегмент лишь **готовит `ExecutionRequest`
и применяет результат**; размещение исполняет воркер робота через Executor inline.

## Место в коде

| Компонент | Файл |
|---|---|
| `PositionBook`, `bookSegment`, pending-гейты, apply-переходы | `internal/trading_robot/position/book.go` |
| Восстановление позиций (26a, Restore) | `internal/trading_robot/position/book_recovery.go` |
| `RobotPositionFacade` (Start/Stop/Restore/onStrategySignal/эскалация) | `internal/trading_robot/position/facade.go` |
| Интерфейсы store (positionStore/localOrders/ordersReader) | `internal/trading_robot/position/shared.go` |

## Факты книги bookSegment (НЕ менять без необходимости — constraint T-22)

`byPos` хранит канон по positionID, `bySymbol` — позиции по symbol (≤1 open на robot/symbol).
`pending` — in-flight requestID/intent/side/positionID по symbol; `pendingPos` — восстановленная
pending-позиция, блокирующая open (26g). `doors` — счётчик по symbol, задел на мульти-позицию.
Эти поля защищены `segMu sync.Mutex`.

`segMu` — короткая критическая секция только памяти (не поверх сети/БД). Межроботная конкуренция —
между РАЗНЫМИ сегментами (разные segMu). Сегмент **переживает рестарт** робота (треб. 17).

### Ordering и persistence transitions (T-65)

- `segMu` защищает только in-memory indexes. Result, order, trade и position-specific recovery по одному
  `positionID` используют общий ref-counted lock `PositionBook.lockPosition`, в том числе через разные
  сегменты одного процесса. Этот lock не сериализует разные процессы.
- Межпроцессную атомарность status/evidence обеспечивают store transactions с row locks и повторной проверкой
  account/owner/status. Runtime применяет `ApplyPositionCommitted`, который владеет commit и публикует snapshot
  только после успешного commit. Direct store calls в caller-owned transaction сохраняют borrowed ownership;
  runtime entry points отвергают ambient transaction, чтобы committed outcome не оказался внутри внешней tx.
- Не держать position lock на broker/network I/O или retry backoff. Trade retry освобождает lock на ожидание,
  затем reacquires его и повторно читает position/owner перед новой попыткой. Recovery получает внешний snapshot
  вне lock и revalidates candidate под lock. `LoadHeld` трактует выборку как candidate IDs и перечитывает каждую
  позицию перед синхронизацией канона; cleanup pending всегда ограничен точным владельцем/candidate.

## Invariant v1
**≤1 открытая позиция на (robotID, symbol).** `openOfLocked(symbol)` возвращает первую open по индексу.
Per-(robotID,symbol) партиции — НЕ вводились (Q1): «партиция» = очередь+воркер на робота (см. [[async-bus]]).

## Вход сигнала: HandleStrategySignal (воркер робота, T-22)

Сегмент различает `IntentOpen`/`IntentClose` (прочее → rejected `unknown_intent`), возвращает
`(*ExecutionRequest, SignalOutcome, error)`.

### onOpenSignal (book.go)
1. Короткий lock: если `pending[symbol]` → rejected `in_flight`; если `openOfLocked` → `duplicate_open`;
   если `pendingPos[symbol]` → `open_pending` (26g). Ставит `pending[symbol]={requestID,intent:Open,side}`.
2. Вне лока — `CreatePosition(draft)` в БД (status=draft). Ошибка → снять pending + вернуть error
   (критическая эскалация воркером, AC-ERR.2/AC-ERR.8).
3. Короткий lock — связать `pending[symbol].positionID = draft.ID`.
4. Возврат `ExecutionRequest{RequestID: sig.RequestID, PositionID: draft.ID, ...}` — размещение НЕ здесь.

### onCloseSignal (book.go)
1. Короткий lock: `pending[symbol]` → `in_flight`; нет open → `no_position`; **PositionID сигнала (N5)**
   обязан совпасть с открытой позицией → иначе `no_position` (детерминированный reject, AC-EDGE.4).
   Ставит `pending[symbol]={requestID, positionID: openPos.ID, intent: Close}`.
2. Возврат закрывающего `ExecutionRequest` (SQL для close нет — обновление при результате).

**Бизнес-исходы (`in_flight`/`duplicate_open`/`open_pending`/`no_position`) — НЕ ошибки цепочки** (rejected,
робот жив). Error возвращается ТОЛЬКО при настоящем сбое (например, персист draft).

## Применение результата: HandleExecutionResult (воркер, T-22)

Коррелирует по `RequestID` через `findPending`; неизвестный RequestID → игнор (AC-EDGE.3/RACE.2).
- **applyOpenResult**: `!Success` → `MarkFailed` + снятие pending (draft→failed, AC-ERR.1/AC-ERR.4);
  `Success` → `MarkOpen` + `GetPositionByID` как источник истины + добавить в канон (byPos/bySymbol)
  + снятие pending.
- **applyCloseResult**: `!Success` → только снятие pending (позиция остаётся открытой); `Success` →
  `ClosePosition` + удаление из канона.

Ошибка персиста перехода → error (AC-ERR.4/5, эскалация воркером).

## Фасад RobotPositionFacade

Узкий `workerBus` реализован `*events.AsyncBus`: `RegisterRobot(robotID, handler, onFatal...) error`
и `UnregisterRobot(robotID)`. `orderExecutor` реализован `*executor.Executor`:
`Place(ctx, *events.ExecutionRequest) (*events.ExecutionResult, error)`.

- **Владелец воркера**: `Start` = `RegisterRobot(robotID, f.onStrategySignal, onFatal→escalate)`;
  `Stop` = `UnregisterRobot` (AC-EDGE.12).
- **`onStrategySignal`** — chain-хендлер воркера, исполняет ВСЮ цепочку в одной горутине:
  1. фильтр чужой/пустой RobotID;
  2. `seg.HandleStrategySignal` → rejected → метрика, nil; error → возврат (крит. эскалация);
  3. `f.exec.Place(ctx, request)` inline; `result==nil` (дубль RequestID) → nil;
  4. `!Success && Critical` → error (крит. эскалация per-робот, AC-ERR.7);
  5. `seg.HandleExecutionResult(ctx, result)`; error → возврат.
- **`GetPosition(symbol)`** — чтение памяти, работает и после Stop (AC-EDGE.5), гейта по started нет.
- **Эскалация per-робот**: `escalate(critical, err)` — критическая сразу (AC-ERR.3), некритичные — по порогу
  `defaultFatalThreshold` (AC-ERR.4); `fatalOnce` гарантирует ровно одну остановку; колбэк `onFatal` читается
  лениво (порядок SetFatalHandler/Start не важен).
- **Порядок Restore→Start** при рестарте (AC-EDGE.12): восстановить позиции в сегмент ДО активации воркера.

## Восстановление (26a)
`Restore`/`RestorePositions` восстанавливает открытые позиции и откатывает «зависшие» draft;
`addOpen` атомарно кладёт открытую в канон и снимает восстановленную pending по символу.
`addOpen`/`addOpening`/`addClosing` возвращают `bool`: `true` — позиция добавлена сейчас, `false` —
уже лежала в каноне (идемпотентный дедуп по `positionID`). По этому флагу `restoreOpenConfirmed`
логирует только реальные добавления/переходы и НЕ пишет «position confirmed open» на каждый тик
фоновой GetOrders-сверки для уже-held позиции (no-op-фон не нужен). Корнер-кейс:
`MarkOpen` не успел → поиск локальных заявок позиции (26a-viii) / брокерских заявок (26a-i).

**Наблюдаемость восстановления (t-44):** восстановление идёт в двух путях, и оба логируют стартовое
состояние позиций одним Info-сообщением (без потик-шума):
- лёгкий `LoadHeld` (старт): позиции есть → `light restore: positions loaded into canon` со счётчиками
  `open/closing/opening/draft`; позиций нет → `light restore: no positions for symbol at startup`;
- тяжёлый `RestorePositions` (фоновая конвергенция): при пустом снимке символа — **одноразовый**
  `heavy restore: no positions for symbol at startup` (флаг `restoreEmptyLogged` под `segMu`, не
  персистится; следующиe пустые тики — тихие).

Эти логи показывают начальное состояние канона; повторные подтверждения уже-held позиции подавлены.

## Грабли
- Account/сохранённый owner проверяются до создания сегмента, изменения канона/gates или RPC.
- Apply/recovery используют `OrderRef`/`KnownOrder` и раздельные O/E; comment не заменяет typed lookup.
  Unresolved legacy даёт refusal до эффекта; не снимать reconciled-гейт и не угадывать mapping.
- Trade apply — единственный owner `size`, fill prices, profit/slippage; order status path их не пишет.
  Inserted trade применяется один раз; compatible/legacy replay не повторяют apply. Content/identity/
  legacy conflicts не retryable; первый persisted факт остаётся неизменным.
- Детали typed evidence и границы t-53/t-58/t-65 — [broker contract](../../../docs/robot/broker-id-contract.md).
- Не мутировать факты книги вне `segMu`; НЕ держать `segMu` поверх сети/БД.
- Не вводить per-(robotID,symbol) партиции в `bookSegment` (Q1) — только per-робот сегмент.
- Reject-гейты pending — защита от подлинных дублей; НЕ убирать их даже при chain-gate в воркере.
- PositionID на закрытии (N5) обязателен — иначе тихое/двойное действие вместо reject.

## Тестирование
- Unit (`book_test.go`, `facade_test.go`): гейты reject, идемпотентность, apply-переходы, GetPosition после
  Stop, независимость двух роботов на одном символе.
- Интеграция (`async_worker_integration_test.go`): полный путь open→close через воркер + сбои + shutdown;
  реальная БД — за `TEST_DATABASE_URL` (репо-конвенция), фейки допустимы только для orderPlacer/брокера.
- См. также [[async-bus]] и [[trading-executor]].
