# Checkpoint — phase-5 (доработки M1/M2) — t-22

Статус: **ВЫПОЛНЕНО** (2026-09-03)

## task-5.1 (M1) — комментарий bus в universal_classic.go — DONE
Уточнён комментарий узкого интерфейса `bus`: реализуется `*events.AsyncBus` (живой робот, T-22)
и `*events.InMemoryBus` (бектест/сравнение стратегий). Поведение не менялось.
- `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go:32`

## task-5.2 (M2) — gauge глубины очереди на dequeue — DONE
`async_robot_queue_depth` (AC-HAPPY.13) теперь:
- декрементируется в `popNext` (отчёт `len(queue)` после извлечения);
- сбрасывается в 0 при завершении воркера (`defer RobotQueueDepth(robotID, 0)` в `run`) — покрывает
  Stop (отбрасывание остатка), Close-drain и крит. эскалацию.
Gauge, не counter; дропы не вводятся. Функциональных требований не меняет.
- `internal/events/async_bus.go` (popNext, run)
- тест `TestAsyncBus_QueueDepthGauge_TracksDequeueAndDrain` (`async_bus_test.go`): фейк-счётчик
  фиксирует, что после накопления (1,2,3) и полного drain gauge доходит до 0 и последнее значение 0.

## task-5.3 (M3) — легаси InMemoryBus — ОТКЛОНЕНО
`InMemoryBus` остаётся: используется бектест/сравнительным харнессом
`cmd/strategy_comparison_tests/futures_simple` (main.go:112, main_test.go:20) и собственным тестом
`internal/events/bus_test.go`. Удаление сломало бы бектесты. Правок нет (аддитивность async-слоя
допустима по constraints).

## Проверка
- `gofmt` — чисто (async_bus.go, async_bus_test.go, universal_classic.go).
- `go test -race ./internal/events/... ./internal/monitoring/... ./internal/trading_robot/strategies/...` — PASS.
- `go build ./cmd/trading_robot ./internal/events/... ./internal/monitoring/... ./internal/trading_robot/...` — OK.
- `go vet ./internal/events/...` — OK.
- Примечание: `go build ./...` целиком имеет pre-existing несвязанные поломки (untracked пакеты
  `cmd/app/trading_system/fund_index/`, `cmd/trading_robot_deprecated/`, `internal/trengin/`,
  `internal/trading_system/backtests/fund/index_outsiders`) — вне scope T-22.
