# Ограничения: Общий PositionManager через PositionBook + per-robot фасады (T-23)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Домен → .claude/skills/domain/trading-strategy.md (PositionBook/фасады, события, ordering-контракт)

Этот файл — только ДЕЛЬТА к skills: специфика T-23. Code style, структура пакетов,
обработка ошибок (pkg/errors + wrap), контекст первым параметром, тесты на реальной БД
для store — уже заданы skills и здесь не дублируются.

## Специфика задачи

### Структура (новые/изменяемые файлы)

- ОБЯЗАН: `internal/trading_robot/position/book.go` (+ тест) — `PositionBook` и `bookSegment`
  (сегменты по robotID, `byPos`/`bySymbol`/`pending`/`pendingPos`/`doors`, `segMu` per-сегмент) →
  AC-HAPPY.1, AC-EDGE.1, треб. 1–5, 13.
- ОБЯЗАН: `internal/trading_robot/position/facade.go` (+ тест) — `RobotPositionFacade`
  (robotID/runID/exchange/accountID, started/Start/Stop, onFatal/escalate/fatalOnce/consecutiveF,
  metrics, подписки+Unsubscribe, GetPosition/Restore) → AC-HAPPY.3/6/8, AC-EDGE.6, треб. 7–11, 16–17.
- ОБЯЗАН: `internal/events/types.go` — добавить `RobotID` и `PositionID` в `StrategySignal`, и
  признак критичности `Critical` в `ExecutionResult` → AC-HAPPY.1/2, AC-EDGE.4, AC-ERR.6, треб. 6/12, N1/N5, K1.
- ОБЯЗАН: `internal/trading_robot/position/manager.go` — логика расщепляется на book/facade;
  предпочтение — новые файлы book.go/facade.go, manager.go при этом редуцируется/заменяется →
  все AC.
- ОБЯЗАН: `cmd/trading_robot/main.go` — композиция: один `PositionBook`, общий Executor, per-робот
  фасад+движок+стратегия; движку передаётся фасад (M3); robotID/runID в конструктор стратегии (N1) →
  AC-HAPPY.3, треб. 12, M1/M3.
- ОБЯЗАН: `internal/trading_robot/engine/engine.go` — M6: fail-fast при нереализованном
  `fatalHandlerSetter`; сигнатуру `New` изменить на возврат `(*Engine, error)` (решение M6/треб. 37) →
  AC-ERR.3, треб. 37, M6.
- ОБЯЗАН: `internal/trading_robot/executor/executor.go` — убрать `onFatal`/`fatalOnce`/
  `SetFatalHandler`/`escalate` (Executor НЕ эскалирует сам, K1); при критическом сбое персиста
  публиковать `ExecutionResult{Success:false, Critical:true}`; убрать `WireFatal(ex)` в main →
  AC-ERR.6, треб. 12, K1.
- НЕ ДОЛЖЕН: добавлять `accountID` в `ExecutionRequest` / `OrderPlacer` / события исполнения —
  мульти-счёт вне scope (треб. 23). accountID остаётся константой процесса для Restore →
  AC-EDGE.7/8, треб. 23, B5.
- НЕ ДОЛЖЕН: вводить формат «списка роботов в конфиге» — робот инициализируется хардкодом
  (один на процесс), список — задел (треб. 12, B1) → AC-HAPPY.3.
- НЕ ДОЛЖЕН: расширять prometheus-лейблы (`signalsRejected`/`signalsPublished`) — M2 отложено;
  в T-23 меняется только интерфейс `metricsRecorder` (C2) → AC-HAPPY.8, треб. 33.
- НЕ ДОЛЖЕН: валидировать дублирующий символ между роботами (C4, треб. 22) — отсутствие валидации
  отметить комментарием в main (задел, B1); отдельного AC не требуется (негативное требование).

### Компоненты

- ОБЯЗАН: интерфейс ядра без явного robotID в вызовах — фасад держит сегмент и зовёт
  `HandleStrategySignal(ctx, sig)`, `HandleExecutionResult(ctx, res)`, `GetPosition(symbol)`,
  `RestorePositions(ctx, runID, accountID, symbol)` → AC-HAPPY.1/4, треб. 5 (Q5).
- ОБЯЗАН: `RobotPositionFacade` реализует `positionManager` + `fatalHandlerSetter` движка
  (compile-time: `var _ positionManager = (*RobotPositionFacade)(nil)` и аналогично для
  `fatalHandlerSetter`) → AC-HAPPY.3, AC-ERR.1, треб. 9, N2.
- ОБЯЗАН: `StrategySignal.RobotID` заполняет стратегия (robotID из БД через конструктор, N1);
  `StrategySignal.PositionID` — при IntentClose (валидация в фасаде/ядре, N5) →
  AC-HAPPY.1/2, AC-EDGE.4, треб. 6.
- ОБЯЗАН: восстановление в канон книги сегмента `byPos`/`bySymbol` (не в старые `open[symbol]`, N3)
  → AC-HAPPY.4/5, AC-EDGE.7/8, треб. 4.
- ОБЯЗАН: Unsubscribe фасада от шины при остановке/рестарте (B2) — дисциплина фасада, комментарий
  в коде → треб. 17; юнит-покрытие рестарта при живых других — в T-24 (AC-EDGE.6 отложен).
- ОБЯЗАН: robotID как значение-лейбл метрики на общем `TradingRecorder` (не отдельный рекордер
  на робота, M5) → AC-HAPPY.8, треб. 11, M5.

### Тестирование

- ОБЯЗАН: юнит-тесты фасада/ядра на fake `positionStore`/`localOrders`/`ordersReader` + `InMemoryBus`
  (store-слой — только реальная БД, core/testing) → все AC-HAPPY, AC-EDGE.
- ОБЯЗАН: интерфейсные compile-time утверждения (facade == positionManager+fatalHandlerSetter) →
  AC-HAPPY.3, AC-ERR.3.
- ОБЯЗАН: тест на межроботную независимость (два фасада, один символ, общий PositionBook) →
  AC-EDGE.1.
- ОБЯЗАН: тест на изоляцию критической эскалации (ошибка робота A не останавливает робота B) →
  AC-ERR.1/5.
- ОБЯЗАН: тест fail-fast (engine.New с не-фасадом возвращает ошибку) → AC-ERR.3, M6.
- ОБЯЗАН: обновить существующие тесты, создающие `StrategySignal` (добавить RobotID/PositionID) →
  M1 (bus_test, manager_test, bench, cmd/strategy_comparison_tests). Иначе не компилируются.

## Область изменений

**Создать:**
- `internal/trading_robot/position/book.go`, `book_test.go` — PositionBook/сегменты
- `internal/trading_robot/position/facade.go`, `facade_test.go` — RobotPositionFacade

**Изменить:**
- `internal/events/types.go` — RobotID/PositionID в StrategySignal (M1)
- `internal/trading_robot/position/manager.go` — логика → book/facade (или замена)
- `cmd/trading_robot/main.go` — композиция: общий PositionBook/Executor, per-робот фасад/движок/
  стратегия; N1 (robotID/runID в стратегию), M3 (движок — фасад)
- `internal/trading_robot/engine/engine.go` — M6 (fail-fast, возможно сигнатура New)
- `internal/trading_robot/executor/executor.go` — K1: убрать эскалацию (onFatal/fatalOnce/
  SetFatalHandler/escalate), публиковать `Critical` в ExecutionResult; `started`/метрики — процессные
  (M4, комментируемые) (треб. 12, 29)
- `internal/monitoring/metrics.go` — C2: сигнатура `metricsRecorder` (robotID в SignalRejected);
  лейблы prometheus — НЕ менять (M2 отложено)
- `cmd/trading_robot/main.go` — убрать `WireFatal(ex)` (K1: Executor не fatalHandlerSetter)
- тесты: `position/manager_test.go`, `events/bus_test.go`, `bench/tradepath_bench_test.go`,
  `cmd/strategy_comparison_tests/futures_simple/main_test.go` (M1)

**Не трогать:**
- `internal/order_management/order_placer.go` — accountID один на процесс; без изменения (треб. 23, B5)
- `internal/store/` schema (миграции) — многороботность уже в схеме; без изменения (треб. область)
- `internal/order_management/order_placer.go` — accountID один на процесс; без изменения (треб. 23, B5)
- `universal_classic` (логика стратегии) — НЕ менять, кроме конструктора (N1: robotID/runID) и
  заполнения Signal.PositionID на close (N5); поведение HandleCandle сохранить
- `finam-client`/`moex` — источники цен/исполнения, не изменяются
