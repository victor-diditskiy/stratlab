# final-verification — t-28. instance-lease

Дата: 2026-09-09
Метод: два независимых агента-верификатора (по acceptance_criteria и по
proposal/requirements/constraints) + ручная перепроверка критичных мест по коду.
Локальный прогон: `go vet` изменённых пакетов чист; unit-тесты store/trading_robot/
supervisor/config/di/monitoring — зелёные. Интеграционные БД-тесты и goose up/down
НЕ прогонялись (нет TEST_DATABASE_URL в среде) — только короткий (short) режим.

## Вердикт

ОБЩАЯ ОЦЕНКА: **ГОТОВО К ЗАКРЫТИЮ** (после Шага 7).
Функциональное ядро t-28 реализовано и покрыто тестами. На Шаге 6 найдено **2
существенных отклонения**; на Шаге 7 отклонения #1/#2/#6 устранены или согласованы,
AC-ERR.2/4/6 покрыты unit-тестами (см. раздел «Что сделано на Шаге 7»). Осталось к
закрытию только: прогон интеграционных БД-тестов и миграции против TEST_DATABASE_URL
(в среде отсутствует) + наполнение помиграционного теста AC-EDGE.1/9/10.

## Соответствие требованиям (requirements 1–12)

| # | Требование | Вердикт |
|---|---|---|
| 1 | Не-дубль (unique-индекс + 23505→ErrLeaseHeld) | **Соответствует** — миграция (partial unique index), `leaseConflictOr` (errors.As по pq.Error), sentinel без оборачивания; конкурентный тест есть |
| 2 | Take-over | **Соответствует** — AcquireRun шаг 1 (зачистка NULL/истёкшего), exit_reason=lease_expired; тесты store + supervisor |
| 3 | Stuck-sweep (per-robot + глобальный) | **Соответствует (согласовано)** — глобальный sweep осознанно НЕ зачищает NULL-lease, чтобы не убивать живых lease-off соседей на общей БД; решение задокументировано в коде (см. п.1) |
| 4 | owner_instance сохраняется, lease_until=NULL | **Соответствует** — FinishRun; тест TestFinishRun_ResetsLeaseKeepsOwner |
| 5 | Единые часы БД | **Соответствует** (ремарка: started_at пишется из `startedAt` параметра, не `now()` — на lease не влияет) |
| 6 | Heartbeat RETURNING id, lease-lost без MarkError/backoff | **Соответствует** — RenewLeases RETURNING id; heartbeat → Stop(ReasonLeaseLost); onTerm без MarkError/backoff |
| 7 | Owner-guard MarkRunning | **Соответствует (исправлено)** — при ErrLeaseLost вызывается `runner.Stop(ReasonLeaseLost, err)` (см. п.2) |
| 8 | ErrLeaseHeld — не ошибка робота, rate-limited Warn 30s (deps.Now) | **Соответствует** |
| 9 | lease-off (NULL,NULL), единый путь | **Соответствует** — AcquireRun при TTL<=0; heartbeat/sweep гейтятся leaseEnabled() |
| 10 | LeaseTTL 120s, yaml/env, валидация 3*interval | **Соответствует** (ремарка: NewSupervisor не дефолтит LeaseTTL 0→120s) |
| 11 | Безопасная миграция | **Соответствует** — pre-clean до индекса, nullable, Down обратный порядок |
| 12 | Вне скоупа (метрики, advisory lock, флаг) | **Соответствует** |

## Соответствие ограничениям «НЕ ДОЛЖЕН» (constraints)

- Метрики / MetricsRecorder — **не тронуты**: Соответствует
- gracefulShutdown / finishRun — не изменены (FinishRun лишь +lease_until=NULL): Соответствует
- Process-level advisory lock / on-off флаг — отсутствуют: Соответствует
- runner.go teardown (Stop/observe) — только добавлена константа ReasonLeaseLost: Соответствует

## Покрытие acceptance criteria

- **AC-HAPPY.1/3/4/5/7/9** (store) — реализовано; тесты интеграционные (требуют БД) — не прогнаны.
- **AC-HAPPY.2/6/10/11** (supervisor) — реализовано; unit-тесты прогнаны. AC-HAPPY.6 (два рантайма на непересекающихся роботах) — буквальный сценарий не выделен, покрыт механикой.
- **AC-EDGE.1/9/10** (миграция) — **тестов нет**: SQL корректен, но помigrations-тест отсутствует (goose только в Makefile).
- **AC-EDGE.2** — частично: зачистка при Acquire есть; глобальный sweep сознательно НЕ зачищает NULL-lease (расхождение с буквой AC — см. Отклонения п.1).
- **AC-EDGE.3/6/7** — реализовано; store-часть требует БД (не прогнана), unit-часть прогнана.
- **AC-EDGE.4/8** (оживший владелец / смена владельца) — покрыты на фейках (take-over + revived), буквальное «смерть B → подхват A» отдельным тестом не выделено.
- **AC-ERR.1** — покрыт (unit). **AC-ERR.3/5** — покрыты (unit+store). **AC-ERR.2/4/6** — покрыты unit-тестами на Шаге 7 (см. ниже).

## ОТКЛОНЕНИЯ / ПРОБЛЕМЫ (ранжировано по важности)

### 1. [Функциональное, важно] Глобальный sweep не зачищает legacy NULL-lease run'ы
`internal/store/robot_run_store.go:218` — предикат
`lease_until IS NOT NULL AND lease_until < now()` вместо спеки
`(lease_until IS NULL OR lease_until < now())` (proposal §5.7, требование 3, корнер 7.9/7.15).
Следствие: живой run с NULL lease у робота, которого никто больше не стартует, глобально
не зачищается никогда и искажает `CountByStatus('running')` (зомби). Это осознанный
компромисс с lease-off (NULL-lease run'ы не должны умирать от sweep чужого рантайма),
но он расходится с буквой треб. 3. **СОГЛАСОВАНО на Шаге 7**: и legacy zombie, и
post-migration NULL-lease — статус временный и исчезает после перехода всех рантаймов
на lease-on; единственный устойчивый источник NULL-lease — режим lease-off (тесты/
бэктесты, InstanceID=""), где heartbeat/sweep не исполняются вовсе. Зачищать их
глобальным sweep продом было бы ошибкой (убило бы живых lease-off соседей на общей БД).
Решение зафиксировано в коде: развёрнутый комментарий `SweepExpiredLeases`
(robot_run_store.go) + восстановление таких run'ов per-robot шагом 1 AcquireRun.

### 2. [Функциональное, потенциально опасно] MarkRunning → ErrLeaseLost: runner не останавливается
`internal/trading_robot/supervisor/supervisor.go:348-358`: при ErrLeaseLost вызывается
только `finishRun(crashed, lease_lost)` + Warn + return. Но `runner.Start` уже выполнен
(строка 344) — движок и ценовой стрим запущены. Без `runner.Stop(ReasonLeaseLost, err)`
движок остаётся «бесхозным» (не в active, нет teardown) и может продолжать торговать —
ровно та кросс-рантаймовая интерференция, от которой lease защищает. Спека proposal §6.3
(кейс 7.13) и plan task-2.3 требуют `Stop(ReasonLeaseLost)`. Текущий тест
`TestSupervisor_Lease_MarkRunning_ErrLeaseLost_NotActive` не проверяет вызов Stop.
**ИСПРАВЛЕНО на Шаге 7**: в ветку MarkRunning→ErrLeaseLost добавлен
`runner.Stop(ReasonLeaseLost, err)` (supervisor.go); тест расширен и теперь ассертит,
что runner остановлен ровно один раз с ReasonLeaseLost и нет MarkError.

### 3. [Мелкое] Зачистки не обнуляют lease_until
Шаг 1 AcquireRun и SweepExpiredLeases ставят status=finished, но не `lease_until = NULL`
(SQL proposal §5.2/§5.7 содержат обнуление). На корректность lease не влияет (индекс
по статусу), но остаётся «висящий» lease_until у crashed-run'а.

### 4. [Мелкое] started_at из хостовых часов; сигнатуры шире спековых
`AcquireRun(..., startedAt)` пишет хостовое время, а не `now()`. Сигнатуры AcquireRun/
RenewLeases с явными параметрами вместо замыкания-адаптера — функционально эквивалентно,
но отступает от зафиксированных в §6.1/§6.3 сигнатур.

### 5. [Мелкое] SupervisorDeps.LeaseTTL==0 не дефолтится к 120s
NewSupervisor не применяет default 120s при нуле (proposal §6.3 «0 → DefaultLeaseTTL»).
В проде дефолт всегда из конфига; при ручной сборке deps с нулём — молчаливый lease-off.

### 6. [Косметика] Опечатка в логе — **ИСПРАВЛЕНО на Шаге 7**
`supervisor.go` — "sweep: expired leases sweeep failed" (лишняя 'e') → "sweep failed".

### 7. [Служебное] `e.factory.last()` в тесте возвращает `*fakeRunner`, а не интерфейс
В `TestSupervisor_Lease_MarkRunning_ErrLeaseLost_NotActive` типовая ассерция
`.(*fakeRunner)` лишняя — убрана (factory.last() уже возвращает *fakeRunner).

## Что сделано на Шаге 7 (доработки)

- **Отклонение #1 (sweep и NULL-lease)** — согласовано как осознанное решение, зафиксировано комментарием в `SweepExpiredLeases`. Код-предикат не менялся (IS NOT NULL остаётся).
- **Отклонение #2 (runner.Stop при ErrLeaseLost)** — исправлено: добавлен `runner.Stop(ReasonLeaseLost, err)`; тест расширен на проверку Stop.
- **Отклонение #6 (опечатка)** — исправлено.
- **AC-ERR.2** — добавлен `TestSupervisor_Lease_AcquireError_NonLeaseHeld_Retry` (generic-ошибка AcquireRun → Error-лог, НЕ ErrLeaseHeld, без failStart/MarkError/backoff, retry следующим тиком).
- **AC-ERR.4** — добавлен `TestSupervisor_Lease_SweepError_NonFatal` (ошибка SweepExpiredLeases → Warn, робот остаётся active).
- **AC-ERR.6** — добавлен `TestSupervisor_Lease_MarkRunning_TransientError_StillActive` (транзиентная ошибка MarkRunning → Warn, робот в active, без MarkError).
- fakeRuns расширен: `sweepErr`, `markRunningErr`; попутно убрана лишняя типовая ассерция в test.

## Осталось к закрытию (требует TEST_DATABASE_URL, в среде отсутствует)

- Прогон интеграционных store-тестов (RobotRunStore lease-сценарии) против TEST_DATABASE_URL.
- Помиграционный тест AC-EDGE.1/9/10 (goose up/down/up на грязной и чистой БД) — SQL корректен, автотест-обёртки нет.

## Что подтверждено зелёным (в этой сессии)

- `go vet` store/trading_robot/supervisor/config/di/monitoring — чисто (кроме
  предсуществующего report.go json-tag).
- unit-тесты supervisor (включая lease-сценарии 7.17/7.18), trading_robot, position,
  config, di, store (short) — зелёные.
- `go build` целевых пакетов — чисто; ошибки в `cmd/app/...`, `internal/trengin/`,
  `internal/trading_system/backtests/fund/` — предсуществующие чужие untracked, не t-28.
- Проводка InstanceID/LeaseTTL до SupervisorDeps подтверждена (wiring + config/di-тесты);
  compile-time assertions RunLifecycle/RobotState/BusCloser проходят.
