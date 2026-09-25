# fixes-and-updates — t-22 (async-bus)

Задачи Шага 7 (07-fixes-and-updates), сформированные по находкам `final-verification.md`.
Статус: смотри ниже по мере выполнения.

## Выполнение (2026-09-03)

- **M1 — DONE** (task-5.1): комментарий bus уточнён (universal_classic.go:32).
- **M2 — DONE** (task-5.2): gauge глубины очереди декрементируется на dequeue и сбрасывается в 0 на
  завершении воркера (async_bus.go: popNext/run) + тест `TestAsyncBus_QueueDepthGauge_TracksDequeueAndDrain`.
- **M3 — ОТКЛОНЕНО**: `InMemoryBus` нужен бектест-харнессу `cmd/strategy_comparison_tests`,
  правок нет.

Checkpoint: `checkpoint-phase-5.md`. `go test -race` affected-пакетов — PASS; build/vet/gofmt — чисто.

## Задача: M1 — устаревший комментарий bus в universal_classic.go

**Файл:** `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go:32`

Комментарий `// bus — узкая шина публикации событий (реализуется *events.InMemoryBus).` устарел после
T-22: в живом роботе узкий интерфейс `bus` (`Publish`) реализует `*events.AsyncBus`, а `*events.InMemoryBus`
остался только для бектест-харнесса (`cmd/strategy_comparison_tests/futures_simple`).

**Что сделать:** уточнить комментарий: узкий интерфейс `bus` реализуется `*events.AsyncBus`
(живой робот, T-22) и `*events.InMemoryBus` (бектест/сравнение стратегий). Поведение не меняется —
проверка `go build` + тесты пакета.

**Требования/AC:** не затрагиваются.

## Задача: M2 — gauge размера очереди робота не декрементируется на dequeue

**Файл:** `internal/events/async_bus.go`

`RobotQueueDepth` (async_robot_queue_depth, AC-HAPPY.13) обновляется только в `enqueue`
(`async_bus.go:241`) и не уменьшается при извлечении сигнала в `popNext`. В результате gauge не
отражает фактическую текущую глубину после обработки/drain (например, застревает на последнем
ненулевом значении после полного опустошения очереди).

**Что сделать:** фиксировать глубину и на dequeue: в `popNext` после удаления сигнала из `queue`
отчитываться `RobotQueueDepth(robotID, len(queue))`; при отбрасывании остатка очереди (Stop/
UnregisterRobot) и завершении drain — отчёт `RobotQueueDepth(robotID, 0)`. Это приведёт gauge к
семантике «текущая глубина очереди» (AC-HAPPY.13 «размер очереди gauge»). Gauge, не counter; дропы
не вводятся.

**Требования/AC:** функциональных изменений нет; подстройка метрики под спекацию AC-HAPPY.13.

## Задача: M3 — легаси InMemoryBus (ОТКЛОНЕНО)

**Находка final-verification:** легаси `InMemoryBus` в `internal/events/bus.go` остаётся
неиспользуемым торговым путём.

**Решение (после проверки использований):** НЕ удалять. `InMemoryBus` по-прежнему используется
бектест/сравнительным харнессом `cmd/strategy_comparison_tests/futures_simple` (main.go:112,
main_test.go:20) и собственным тестом `internal/events/bus_test.go` — синхронная доставка нужна там
для детерминированного захвата сигналов. Удаление сломало бы бектесты. Ad-ативность async-слоя
допустима по constraints («заменяется/дополняется»). Действия: правок нет; задача фиксирует обоснование.
