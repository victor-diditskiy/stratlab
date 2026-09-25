# Ограничения: runtime-run-fixes (t-30)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Домены → .claude/skills/domain/trading-strategy.md, trading-position.md, async-bus.md, store.md

## Специфика задачи

Цель архитектурно сводится к одному: **владельцем живого run'а робота может быть ровно один рантайм, и только он финализирует run и желаемый статус**. Множественные рантаймы на одной БД разрешены; инвариант уникального владения уже обеспечен уникальным партиальным индексом `robot_runs`.

### Структура (новые/изменяемые файлы)

- ОБЯЗАН: `internal/store/robot_run_store.go` — метод `AmIOwner(ctx, runID, ownerInstance) (bool, error)`; чистое чтение (EXISTS), без мутаций → AC-HAPPY.3, AC-EDGE.2/3, AC-ERR.5
- ОБЯЗАН: `internal/trading_robot/run_manager.go` — тонкая проводка `AmIOwner` (обёртка над store), как у прочих методов → AC-HAPPY.3
- ОБЯЗАН: `internal/trading_robot/supervisor/supervisor.go`:
  - расширить интерфейс `RunLifecycle` методом `AmIOwner`;
  - owner-guard в `failStart` (до `MarkError`), во всех ветках `onTerm` (до `MarkStopped`/`MarkError`), в STOP-цикле `reconcile` → AC-EDGE.4/5, AC-ERR.4
- ОБЯЗАН: `internal/trading_robot/supervisor/*_test.go` — обновить ВСЕ фейки `RunLifecycle` (иначе не соберётся) → AC-HAPPY.4/6, AC-EDGE.4/5
- ОБЯЗАН: `internal/trading_robot/position/book_recovery.go` — ограниченный retry вокруг `GetOrders` → AC-HAPPY.5, AC-EDGE.6, AC-ERR.1
- ОБЯЗАН: `cmd/trading_robot/main.go` — fail-fast: не удалось занять метрический порт → явная ошибка + exit(1) → AC-ERR.3
- Параметры retry (попытки/задержки): константы пакета `position` либо конфиг `RobotProcessConfig` (`internal/di/robot_process.go`) с дефолтами 3/200/400/800ms — на усмотрение плана, но единый источник → AC-HAPPY.5

### Компоненты

- ОБЯЗАН: `AmIOwner` — SQL-семантика: `EXISTS (SELECT 1 FROM robot_runs WHERE id=$1 AND owner_instance=$2 AND status IN ('started','running') AND (lease_until IS NULL OR lease_until > now()))`. `lease_until IS NULL` валиден (lease-off) → AC-EDGE.2/3
- ОБЯЗАН: проверка владения ВЫПОЛНЯЕТСЯ **до** `Finish`/`Mark*` (после `FinishRun` статус run уже не live и `AmIOwner` для настоящего владельца был бы false) → AC-EDGE.5
- ОБЯЗАН: невладелец пропускает и `Finish`, и `MarkError`/`MarkStopped`/`MarkRunning` (финализацию довершает новый владелец) → AC-EDGE.5
- ОБЯЗАН: retryable-классификация GetOrders — по gRPC `codes.Status`: `DeadlineExceeded`/`Unavailable`/`ResourceExhausted`; статус не извлекается → одна попытка → AC-EDGE.6, AC-ERR.1
- ОБЯЗАН: retry учитывает `ctx`-отмену и жёсткий лимит (не растягивать graceful-shutdown) → AC-HAPPY.5, AC-ERR.1
- ОБЯЗАН: порядок на старте подтверждает владение (`started→running` owner-guarded) до подъёма движка, ЛИБО гарантирует teardown `ReasonLeaseLost` без `MarkError`/backoff → AC-EDGE.9, AC-ERR.4
- НЕ ДОЛЖЕН: добавлять глобальный инстанс-лок/запрет второго рантайма → AC-HAPPY.1 (решение заказчика)
- НЕ ДОЛЖЕН: менять семантику seed/`EnsureRunning` (разделяемое желаемое состояние остаётся как есть) → AC-EDGE.10
- НЕ ДОЛЖЕН: менять уникальный партиальный индекс `robot_runs` и lease-модель (это источник гарантии владения) → AC-EDGE.1/7/8

### Тестирование

- ОБЯЗАН (unit): `AmIOwner` — владелец / не-владелец / истёкший lease / перехваченный run / сбой запроса → AC-HAPPY.3, AC-EDGE.2/3, AC-ERR.5
- ОБЯЗАН (unit): `failStart`/`onTerm` невладельца НЕ вызывают `MarkError`/`MarkStopped`/`Finish` → AC-EDGE.5
- ОБЯЗАН (unit): STOP-цикл `reconcile` невладельца НЕ вызывает `Stop(ReasonStopped)` и не пишет `MarkStopped` → AC-EDGE.4
- ОБЯЗАН (unit, фейк `ordersReader`): retry `GetOrders` — N транзиентных сбоев→успех; устойчивый→ошибка после исчерпания; не-retryable→одна попытка; `ctx`-отмена прерывает → AC-HAPPY.5, AC-EDGE.6, AC-ERR.1
- ОБЯЗАН (integration, реальная БД `TEST_DATABASE_URL`): конкурентный `AcquireRun` → ровно один владелец; no-op по живому lease; перехват после истечения; два рантайма на одной БД с разными роботами → AC-EDGE.1/7/8, AC-HAPPY.1/2

## Область изменений

Создать:
- (при выборе конфига) параметры retry в `internal/di/robot_process.go` / либо константы пакета `position` — не более.

Изменить:
- `internal/store/robot_run_store.go` — `AmIOwner`
- `internal/trading_robot/run_manager.go` — проводка `AmIOwner`
- `internal/trading_robot/supervisor/supervisor.go` — `RunLifecycle.AmIOwner`, owner-guard (`failStart`/`onTerm`/STOP-цикл)
- `internal/trading_robot/supervisor/*_test.go` — фейки `RunLifecycle`
- `internal/trading_robot/position/book_recovery.go` — retry `GetOrders`
- `cmd/trading_robot/main.go` — fail-fast на порт метрик

Не трогать:
- `internal/trading_robot/robot_service.go` (`EnsureRunning`/seed) — семантика желаемого состояния разделяема, меняется (AC-EDGE.10)
- `internal/store/robot_run_store.go` (кроме добавления `AmIOwner`): `AcquireRun`/уникальный индекс/lease — источник гарантии владения
- `internal/trading_robot/position/book.go`, `facade.go` (кроме вызова ретрей внутри `RestorePositions`) — ядро книги и воркер, регрессии не вносим
- `internal/events/async_bus.go` — воркер/корреляция, не затрагивается
