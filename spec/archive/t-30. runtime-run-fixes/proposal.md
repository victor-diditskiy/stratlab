# t-29. runtime-fixes — общее описание

**Статус:** proposal
**Тип:** bugfix / устойчивость рантайма
**Затронутая архитектура:** `internal/trading_robot` (supervisor, position, provider), `cmd/trading_robot/main.go`
**Связанные документы:** `plan.yaml`

---

## 1. Контекст и симптомы (по фактическим логам)

Запуск робота (`cmd/trading_robot/main.go`) показал «прерывание работы робота». Ключевые события из runtime-лога:

1. **`listen tcp :9090: bind: address already in use`** — HTTP-сервер метрик не смог занять порт → **остался жив второй экземпляр процесса** (зависший с предыдущего запуска).
2. `CRITICAL failed to read broker orders for position restore: rpc error: code = DeadlineExceeded` — восстановление позиций (`position/book_recovery.go:132`, `GetOrders`) упёрлось в таймаут Finam API.
3. Ошибка считается **CRITICAL** (`AC-ERR.2/3`): `failStart` → `MarkError` + авто-рестарт с backoff (`supervisor.go`). Робот `cny-fuc-...` зацикливается в «start failed → backoff» (backoff 1, 2, ...).
4. Роботы, которые всё же стартуют, через ~1.5 с получают `engine stopped` и `robot terminated reason=stopped` (`supervisor.go:524`).
5. Побочно — откаты фантомных open-позиций (`book_recovery.go:323`, `open_not_confirmed`).

## 2. Корневые причины

- **Дубль инстанса.** Два supervisor'а на одной БД, порт `:9090` занят — признак живого старого процесса. Lease (T-28) блокирует одновременный *run*, но **разделяемые записи желаемого статуса не защищены владением**: `EnsureRunning`/`MarkError`/`MarkStopped` пишут общую строку `robots`.
- **Кросс-инстансная гонка статусов.** `failStart` пишет `MarkError` → сосед на следующем тике видит желаемый статус ≠ running и гасит *свой* активный runner через `Stop(ReasonStopped)` (`reconcile` STOP-цикл `supervisor.go:310-323`) → `MarkStopped` → каскад до `stopped`, который seed не воскрешает (`AC-HAPPY.17`).
- **Хрупкое восстановление.** Одиночный `DeadlineExceeded` на `GetOrders` без внутреннего retry мгновенно валит старт робота в CRITICAL → шум и лишние записи статуса.

## 3. Цель

Убрать «прерывание»: гарантировать единственный активный инстанс и корректное разведение владения так, чтобы желаемый статус робота не «мигался» сторонними записями, а транзиентные сбои Finam не роняли старт.

## 4. Решение — три слоя

- **Слой 1 — fail-fast «один процесс».** Инстанс-лок при старте (`pg_advisory_lock` на общей БД), повторный запуск завершается явной ошибкой вместо поднятия второго супервизора. Устраняет корень «два живых инстанса».
- **Слой 2 — owner-guard на статус-записях.** Новый примитив `AmIOwner`; только владелец живого run'а финализирует `robots.status` (`MarkError`/`MarkStopped`/`MarkRunning`); невладелец не пишет статус и не гасит активного runner'а по «stopped». Лечит фактическую гонку из логов. **Seed/`EnsureRunning` не трогаем** (желаемое состояние разделяемо).
- **Слой 3 — устойчивое восстановление позиций.** Ограниченный retry+backoff вокруг `GetOrders`, `DeadlineExceeded`/`Unavailable`/`ResourceExhausted` трактуются как retryable; CRITICAL — только после исчерпания попыток. Убирает триггер каскада.

## 5. Объём

**В рамках:** `cmd/trading_robot/main.go`, `internal/di/robot_process.go` (конфиг процесса), `internal/store/robot_run_store.go`, `internal/trading_robot/run_manager.go`, `internal/trading_robot/supervisor/` (интерфейс `RunLifecycle`, `reconcile`, `startRobot`, `failStart`, `onTerm`), `internal/trading_robot/position/book_recovery.go`, тесты.

**Вне зоны (намеренно):**
- Изменение семантики seed/желаемого состояния (`EnsureRunning` остаётся как есть).
- Отказ от lease/backup-owner модели (HA-свойство сохраняется).

## 6. Риски

- **Слой 1:** блокировка живёт в выделенной `*sql.Conn`-сессии; на cold-restart нужно, чтобы старый инстанс освободил её. Интеграционные тесты требуют БД.
- **Слой 2:** расширение интерфейса `RunLifecycle` → обновление всех фейков в тестах супервизора (иначе не соберётся).
- **Слой 3:** жёсткий лимит попыток + `ctx`-timeout, чтобы ретраи не растягивали graceful-shutdown.

## 7. Acceptance criteria

- [ ] Второй живой экземпляр не стартует (явная ошибка + ненулевой код), метрики не конфликтуют.
- [ ] При моделируемом take-over желаемый статус не «мигается» между `error` и `stopped`; финальный стоп пишет только владелец run'а.
- [ ] Транзиентный таймаут Finam (`DeadlineExceeded`) ретраится; через 1–2 попытки робот стартует; в логах нет ложных `robot start failed`.
- [ ] `go build ./...` успешен; тесты затронутых пакетов проходят.
