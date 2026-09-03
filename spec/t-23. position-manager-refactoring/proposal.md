# Proposal. Общий PositionManager (PM) через PositionBook + per-robot фасады

## Контекст

Цель T-22 (п.5) — запуск нескольких торговых роботов в одном рантайме. Ключевой вопрос
архитектуры: владение позициями. По результатам анализа принято: **единое ядро состояний
(PositionBook) обслуживает несколько роботов**, а жизненный цикл каждого робота
(started/run/fatal/metrics/restore) живёт в тонком **per-robot фасаде (RobotPositionFacade)**.

Это замена раннего черновика «один общий PM, всё внутри»: централизация владения позициями
сохраняется, но per-robot-аспекты не смешиваются в одном монолитном инстансе.

**Граница scope:** поддержка нескольких брокерских счетов (разные `accountID`) **исключена**
(решение заказчика). Контракт: «один робот → один счёт». При таком допущении `accountID`
не входит в события исполнения и используется только в восстановлении (Restore).

## Принятое решение (B): PositionBook + RobotPositionFacade

Два слоя с явной границей:
- **`PositionBook` (ядро) владеет ФАКТАМИ** — позиции, корреляция, гейты; robot-agnostic.
- **`RobotPositionFacade` (фасад) владеет АКТИВНОСТЬЮ** — started, run, fatal, metrics, restore.

`robotID` больше не является константой инстанса PM и приходит **внутрь данных/API**
(в `StrategySignal` — обязательно; в `ExecutionRequest` уже есть).

### Слой 1 — ядро `PositionBook`

Единственный владелец состояния всех книг. Не знает, сколько роботов и кто кого останавливает.

```go
type PositionBook struct {
    segments  map[string]*bookSegment // по robotID → шардированные лока
    positions positionStore           // БД (уже многороботная)
    localOrders localOrders
    orders    ordersReader
    bus       bus
    logger    *zap.Logger
}

type bookSegment struct {             // один на robotID
    segMu       sync.Mutex            // короткий лок: только память (V-20), SQL/Publish вне лока
    robotID     string                // контекст сегмента (не параметр каждого вызова, Q5)
    byPos       map[string]*store.FinamPosition // канон позиций по positionID
    bySymbol    map[string][]*store.FinamPosition // in-memory индекс для выборок (межроботные)
    pending     map[string]pendingEntry // symbol -> in-flight (корреляция по requestID)
    pendingPos  map[string]*store.FinamPosition // восстановленные pending (26g)
    doors       map[string]int        // (robotID,symbol) -> счётчик открытых (лимит на робота; задел)
}
```

**Интерфейс ядра без явной параметризации robotID (Q5):** фасад держит свой сегмент и зовёт его
напрямую — `HandleStrategySignal(ctx, sig)`, `HandleExecutionResult(ctx, res)`,
`GetPosition(symbol)`, `RestorePositions(ctx, runID, accountID, symbol)`. `robotID` сегмента —
контекст, а не аргумент каждого вызова.

#### Перевод карт (vs текущий единственный PM, manager.go)

| Структура PM | Было (один робот) | Стало (PositionBook) |
|---|---|---|
| Состояние позиций | `open map[symbol]*FinamPosition` | канон `byPos map[positionID]*FinamPosition` + индекс `bySymbol map[symbol][]*FinamPosition` |
| Корреляция in-flight | `pending map[symbol]`, scan по requestID | `pending map[symbol]{robotID, positionID, intent, side}` (в сегменте робота) |
| Гейты open/лимит | `duplicate_open[symbol]` (max 1) | `doors (robotID,symbol) → счётчик` (лимит на робота на символ) |
| `StrategySignal` | нет `RobotID`/`PositionID` (неявный) | **добавить `RobotID`** (роутинг к сегменту) и **`PositionID`** (валидация close, N5) |
| `ExecutionResult` | нет критичности | **добавить `Critical`** — признак критического сбоя персиста (K1: эскалация из Executor убрана, критичность несёт результат) |

**Контенция:** вместо одного глобального `Mutex` PM — по `bookSegment` на robotID.
Роботы с разными id не блокируют друг друга; внутрироботный ordering сохраняется
(сериализация в сегменте), межроботный интерливинг безопасен (независимые сегменты).
Лок-дисциплина V-20 (короткая критическая секция, SQL/Publish вне лока) сохраняется.

#### Распределение текущего кода manager.go

В **ядро** переходят: `onOpenSignal/onCloseSignal/onExecutionResult/applyOpenResult/
applyCloseResult/findPending`, карты `pending/open/pendingPos`, `sideString/reasonOrDef`,
`parseComment/classifyOrder/restoreOpen/restoreRollback` (логика восстановления как «факт»),
всё транзакционное взаимодействие со `store`.

Из **ядра исключаются** (уходят в фасад): `started`+`Start/Stop`, `SetFatalHandler/escalate/
fatalOnce/consecutiveF`, `metrics`, момент вызова и критичность Restore.

### Слой 2 — фасад `RobotPositionFacade` (один на робота)

```go
type RobotPositionFacade struct {
    seg       *bookSegment  // свой сегмент ядра (Q5: контекст robotID живёт здесь)
    runID     string        // per-робот; при рестарте — новый run, книги ядра живут
    exchange  string
    accountID string        // один на процесс (константа Restore; B5)

    stateMu    sync.Mutex
    started    bool         // per-робот
    onFatal    func(error)
    fatalOnce  sync.Once
    consecutiveF int
    metrics    metricsRecorder
}
```

**Отвечает за:**
- `Start()/Stop()` → `started` **per-робот**: остановка одного не замораживает книги других.
- `SetFatalHandler/escalate` → критическая ошибка позиции робота A останавливает A, не всех
  (эскалация PER-РОБОТ, см. N2/K1).
- `Restore(ctx, symbol)` → оборачивает `seg.RestorePositions(ctx, runID, accountID, symbol)`;
  метрика длительности и критичность — per-робот.
- `GetPosition(symbol)` → `seg.GetPosition(symbol)`: **сигнатура для стратегии/engine не меняется**.
  Фасад реализует интерфейсы движка `positionManager` + `fatalHandlerSetter` (N2/M3) —
  движку передаётся фасад (не ядро), эскалация фасада провязывается в errChan робота.
- Прокидывает тег `robotID` в метрики ядра (`SignalRejected(robotID, symbol, reason)`) — robotID
  как значение-лейбл на общем рекордере (M5).
- При остановке/рестарте отписывается от шины (Unsubscribe, B2).

**runID:** живёт в фасаде, не в ключах книг. При рестарте одного робота создаётся новый фасад
с тем же robotID и новым runID; сегмент ядра продолжает существовать. Корреляция `pending`
по `requestID` (uuid глобально уникален) — путаницы run нет.

## Дополнительные уточнения (по итогам проработки)

- **A1 — источник robotID:** robotID подтягивается из БД (EnsureRunning/CreateOrGetByName), в
  YAML-конфиге его нет; стратегия узнаёт его после саморегистрации и заполняет `StrategySignal.RobotID`.
- **A2 — Executor общий** на процесс (один подписчик execution.request, общая идемпотентность
  `seen`/RequestID). **K1:** эскалация из Executor УБРАНА (onFatal/fatalOnce/SetFatalHandler/escalate) —
  Executor возвращает `ExecutionResult` с признаком `Critical`; критическую остановку робота
  выполняет фасад (per-робот), `WireFatal(ex)` убран. `started`/метрики Executor — пока процессные
  (M4, пересмотр позже).
- **A3/B4 — инвариант v1:** ≤1 открытая позиция на (robotID, symbol); `doors`-счётчик и
  `bySymbol`-срез — задел на мульти-позиции; фактически сейчас лимит 1.
- **B1 — композиция:** формат «списка роботов» не реализуется (робот хардкодом, один на процесс);
  список — задел мульти-робота.
- **B2 — Unsubscribe:** фасад отписывается от шины при остановке (задел мульти-робота, добавить сейчас).
- **B3 — V-21 multi-delivery:** N фасадов получают каждый ExecutionResult; изменят при асинхронной шине.
- **B5 — accountID:** один на процесс (константа для Restore); мульти-аккаунт — будущий задел.
- **B6 — порядок запуска Restore vs движков** при мульти-роботе: отложен (задел); при одном роботе
  Restore строго до `engine.Run`.
- **C1 — PnL/комиссия:** распределение по роботам при встречных позициях на неттинговом счёте —
  отложено, в T-23 не рассчитывается.
- **C2 — метрики:** тег `robotID` в `metricsRecorder` (`SignalRejected(robotID, symbol, reason)`)
  добавляется сразу, в T-23 (изменение интерфейса метрик + nopMetrics/тесты — в этой задаче).
- **C3 — GetPosition после Stop:** вариант A — продолжает работать (поведение не меняется).
- **C4 — дублирование символа между роботами:** не валидируется (полагаемся на оператора).
- **N1 — robotID/runID в стратегию** прокидываются через конструктор (после EnsureRunning).
- **N2 — фасад** реализует `positionManager` + `fatalHandlerSetter` движка (эскалация в errChan робота).
- **N3 — восстановление** пишет в канон книги `byPos`/`bySymbol`, не в старые `open[symbol]`.
- **N4 — side метки заявки** при восстановлении используется (сверка направления метки с `d.Side`),
  устраняет былое расхождение док↔код (AC-EDGE.12).
- **N5 — `StrategySignal.PositionID`** на IntentClose + валидация с открытой позицией (reject при
  расхождении, AC-RACE.2). **K6:** `position.ID` доступен стратегии через `HandleCandle`;
  `publishSignal` расширяется параметром позиции.
- **M1** RobotID/PositionID ломают существующие тесты+издателя — обновить в рамках T-23.
- **M2** prometheus-лейблы (robotID в метриках) — отложено; в T-23 меняется только интерфейс metricsRecorder.
- **M3** движок получает фасад, а не ядро (в main).
- **M4** активация/метрики общего Executor — пока процессные (M-пересмотр в будущем).
- **M5** robotID — значение-лейбл; рекордер один на процесс.
- **M6** engine.go: fail-fast, если фасад не реализует fatalHandlerSetter.
- **K1** эскалация из Executor убрана (см. A2); критичность несёт `ExecutionResult.Critical`, эскалацию
  делает фасад per-робот.
- **K3/K4/K5** — дополнительные AC: восстановление локальной заявки (EDGE.10), side метки (EDGE.12),
  пустой/чужой RobotID (EDGE.11).

## Контракт порядка под PositionBook

- **Внутрироботный ordering сохраняется** сериализацией в `bookSegment` (сегмент робота),
  а не глобальным порядком процесса.
- **Межроботный интерливинг безопасен:** события разных роботов независимы (разные сегменты),
  роутятся по `robotID`/`requestID` к своей книге — независимость гарантируется ключом/сегментом.
- **Stale-анализ per-робот не меняется:** робот остаётся v1 (одна позиция), stale-снапшот
  даёт безопасные reject/no-action по сегменту робота.

## Граница решения и декомпозиция по маркировке

Общее ядро **не убирает broker-неттинг**: у брокера одна чистая позиция на `(account, instrument)`.
PositionBook — центральное место, где живёт **политика атрибуции филлей** и сверка DB↔broker.

Атрибуция опирается на существующий механизм маркировки заявок: Executor помечает каждую заявку
комментарием `robotID:positionID:Side` (треб. 12g). Раз ядро отслеживает заявки через Executor,
агрегатная нетто-позиция брокера **декомпозируется в книги роботов детерминированно**:
накопленная сумма размещённых ордеров по `robotID` = книга робота; сумма по всем = broker-net.

Пример: broker-net `= 2` → `robot1:pos1`(1) + `robot2:pos2`(1) ⇒ книги `robot1=1, robot2=1`.
Даже при встречных направлениях расклад сходится: `robot1` long `+1` + `robot2` short `−1`
⇒ `1 + (−1) = 0` = broker-net.

**Условия корректности маркировочной бухгалтерии (иначе — неразложимый дрейф):**
1. каждый ордер, меняющий позицию символа, несёт верный коммент с точной стороной и размером;
2. для close учитывается **заполненный объём** (`ExecutionResult.FilledQuantity`), а не «намерение» —
   при partial fill broker-net уменьшается на filled-qty;
3. **нет внекнижных движений** (ручные сделки, корп. действия) — иначе появляется остаток,
   который не отнести ни к одному роботу (это и есть дрейф DB↔broker, Задача 2);
4. явная политика «как close-ордер уменьшает свою книгу» + корректная обработка отмен/отклонений;
5. маркировка даёт «чей ордер», но **не автоматически «чей PnL/комиссия»** при встречных позициях
   на неттинговом счёте — распределение PnL тоже остаётся политикой (Задача 1).

## Явные исключения (scope)

- **Мульти-счёт (разные `accountID`) — вне scope.** Контракт «один робот → один счёт»;
  `accountID` используется только в Restore. (Если понадобится позже: `accountID` в
  `ExecutionRequest` + `OrderPlacer` выбор счёта per-request + возможно `account_id` в позициях
  БД — отдельная подзадача.)
- **PnL/комиссия на реальном пути** — остаются NULL (как сейчас); распределение PnL — отложено.

## Ключевой вывод

Реализуется не «map[symbol] → map[robotID]», а два слоя: **PositionBook** с распадом на карты
по трём ключам (позиции по `positionID`, корреляция по `requestID`, гейты по `(robotID,symbol)`)
и шардированными сегментами, плюс **RobotPositionFacade** per-робот для жизненного цикла.
Общность книг + маркировка заявок делают **атрибуцию решаемой задачей на существующих данных**;
края (FilledQuantity, off-book, PnL) выносятся в отложенные работы.
