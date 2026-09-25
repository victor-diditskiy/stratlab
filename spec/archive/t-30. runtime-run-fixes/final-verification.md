# Финальная верификация: runtime-run-fixes (t-30)

Статус: **ПРОЙДЕНО**
Проблемы: 0 блокеров, 0 важных

> Вход: fixes-and-updates.md отсутствует (на шаге 6 его ещё нет — создаётся на шаге 7; для t-30 доработки
> были внесены на шаге 3 верификации и внутри фаз). Читались: proposal.md, requirements.md,
> acceptance_criteria.md, constraints.md, verification.md, plan.yaml, все checkpoint_phase-{1..5}.yaml,
> stage_changelog.md; весь затронутый код.

## 1. Сверка с proposal.md

- **Слой L1 (глобальный инстанс-лок `pg_advisory_lock`) — ОТМЕНЁН** по решению заказчика (Q1/A1, Q3/A3):
  множественные рантаймы на одной БД — штатный сценарий. Реализован только «fail-fast на метрический
  порт» (фаза 4) как защита от зависшего дубля, НЕ запрещая пакетные рантаймы. Соответствие ТЕКУЩИМ
  требованиям (треб. 1/8), а не исходному proposal. ✅
- **Слой L2 (owner-guard на статус-записях)** — реализован полностью (фазы 1–2): `AmIOwner`,
  финализация run/`robots.status` только владельцем, невладелец не гасит чужого runner'а. ✅
- **Слой L3 (устойчивое восстановление)** — реализован (фаза 3): retry `GetOrders`. ✅

## 2. Сверка с requirements.md

| Треб. | Суть | Статус | Где |
|-------|------|--------|-----|
| 1 | Множественные рантаймы разрешены, нет глобального лока | ✅ | нет лока; порт — fail-fast только |
| 2 | Уникальный партиальный индекс + ErrLeaseHeld не менять | ✅ | Store.AcquireRun/индекс не тронуты |
| 3 | Примитив AmIOwner (store→RunManager→RunLifecycle) | ✅ | store.AmIOwner, RunManager.AmIOwner, интерфейс |
| 4 | Только владелец финализирует run (не обнуляет lease нового владельца) | ✅ | failStart/onTerm guard до Finish |
| 5 | Только владелец пишет robots.status (MarkError/Stopped/Running) | ✅ | failStart/onTerm/STOP-guard |
| 6 | Невладелец не гасит активного runner'а в STOP-цикле | ✅ | reconcile STOP-guard (EDGE.4) |
| 7 | Стейл-run не торгует (ReasonLeaseLost, без MarkError/backoff) | ✅ | путь старта EDGE.9/ERR.4 + onTerm lease_lost |
| 8 | fail-fast на метрический порт | ✅ | cmd fail-fast (ERR.3) |
| 9 | Retry GetOrders (backoff, retryable-коды, ctx, CRITICAL после исчерпания) | ✅ | book_recovery retry (HAPPY.5/EDGE.6/ERR.1) |
| 10 | Откатываемость (независимые коммиты по точкам изменений) | ✅ | 5 фаз, каждая откатываема |
| 11 | Рантайм не запускает робота чужого владельца; владение подтверждается до движка; ErrLeaseHeld → без движка/active/статуса | ✅ | startRobot MarkRunning до движка; EDGE.9/11 |
| 12 | Take-over не трогает живого владельца; перехват только после истечения lease | ✅ | Store.AcquireRun (нет очистки по живому lease) + интеграции |

## 3. Сверка с acceptance_criteria.md — все 23 AC

### Happy path
- **AC-HAPPY.1** [несколько рантаймов сосуществуют] ✅ — integration: `RunManager_MultiInstance_OwnershipOnSharedDB` (inst-b независимо владеет r2); + store.
- **AC-HAPPY.2** [первый рантайм владеет роботом] ✅ — RunManager integration (A StartRun r1 → владеет, AmIOwner true).
- **AC-HAPPY.3** [AmIOwner true у владельца] ✅ — `store/robot_run_store_test.go: TestAmIOwner`; `RunManager.AmIOwner` проводка.
- **AC-HAPPY.4** [владелец финализирует краш] ✅ — `TestSupervisor_Reconcile_StartFailure_MarksError` (Finish crashed + MarkError + backoff от владельца); failStart guard.
- **AC-HAPPY.5** [транзиентный DeadlineExceeded ретраится] ✅ — `book_recovery_retry_test.go: RetryTransientThenSuccess` (calls=2, успех).
- **AC-HAPPY.6** [владелец финализирует штатный стоп] ✅ — `TestSupervisor_LastDay_NoRestart`/`StopByDesired` (owner→stopped без backoff); onTerm guard.
- **AC-HAPPY.7** [стейл-run не торгует] ✅ — supervisor unit: `Lease_MarkRunning_ErrLeaseLost_NotActive` (NewRunner=0, finish lease_lost без MarkError/backoff) + onTerm lease_lost.

### Edge cases
- **AC-EDGE.1** [конкурентный захват — ровно один владелец] ✅ — `store: TestAcquireRun_ConcurrentRace`.
- **AC-EDGE.2** [AmIOwner false по истёкшему lease] ✅ — `store: TestAmIOwner`.
- **AC-EDGE.3** [AmIOwner false после перезахвата] ✅ — `store: TestAmIOwner`.
- **AC-EDGE.4** [невладелец не гасит runner'а в STOP] ✅ — `TestSupervisor_StopCycle_NonOwner_NoStop`.
- **AC-EDGE.5** [невладелец не финализирует run/статус] ✅ — `TestSupervisor_Reconcile_StartFailure_NonOwner_SkipsFinalization`, `TestSupervisor_OnTerm_NonOwner_SkipsFinalization`.
- **AC-EDGE.6** [не-retryable — одна попытка] ✅ — `RetryNonRetryableSingleAttempt` (calls=1).
- **AC-EDGE.7** [take-over не трогает живого владельца] ✅ — `store: TestAcquireRun_TakeoverAndErrLeaseHeld` + RunManager integration (B→ErrLeaseHeld при живом A).
- **AC-EDGE.8** [take-over после истечения lease] ✅ — `store: TestAcquireRun_TakeoverExpired` + RunManager integration (после expiry B перехватывает).
- **AC-EDGE.9** [нет бесхозного торгующего движка] ✅ — startRobot MarkRunning ДО движка; `Lease_MarkRunning_ErrLeaseLost_NotActive`.
- **AC-EDGE.10** [lease-off не в мульти-рантайм проде] ✅ — документировано (треб./constraints); store `TestAcquireRun_LeaseOff`/`LegacyNullLease`; прод всегда lease-on.
- **AC-EDGE.11** [ErrLeaseHeld: старт невозможен без владения] ✅ — `TestSupervisor_Start_ErrLeaseHeld_NoEngineNoStatus` (движок не создан, active пуст, статус не пишется).

### Ошибки
- **AC-ERR.1** [исчерпание ретраев GetOrders] ✅ — `RetryExhaustedRetriesError` (MaxAttempts=4 вызовов → ошибка для эскалации).
- **AC-ERR.2** [сбой чтения желаемого состояния] ✅ — `TestSupervisor_Reconcile_ReadErrorSkipTick` (был) — тик прерывается, без ложной записи статуса.
- **AC-ERR.3** [занятый метрический порт — fail-fast] ✅ — `TestStartMetricsServer_OccupiedPort_FailsFast` + `FreePort_Starts`.
- **AC-ERR.4** [MarkRunning ErrLeaseLost] ✅ — `Lease_MarkRunning_ErrLeaseLost_NotActive` (teardown lease_lost без MarkError/backoff).
- **AC-ERR.5** [сбой AmIOwner] ✅ — консервативный guard (failStart/onTerm/STOP): `TestSupervisor_Reconcile_StartFailure_AmIOwnerError_Conservative`.

## 4. Сверка с constraints.md

- **ОБЯЗАН**: `store.AmIOwner` — чтение (EXISTS), SQL-семантика точна (status IN (started,running) AND lease valid) ✅.
- **ОБЯЗАН**: проводка run_manager + интерфейс RunLifecycle ✅.
- **ОБЯЗАН**: owner-guard в failStart/onTerm/STOP + проверка ДО Finish/Mark* (Q5/A5) ✅.
- **ОБЯЗАН**: невладелец пропускает Finish и Mark* ✅.
- **ОБЯЗАН**: retryable по gRPC codes (DeadlineExceeded/Unavailable/ResourceExhausted); не извлекается → одна попытка ✅; ctx-учёт + жёсткий лимит ✅.
- **ОБЯЗАН**: порядок на старте подтверждает владение (started→running) до движка ЛИБО teardown lease_lost (выбран первый вариант) ✅.
- **НЕ ДОЛЖЕН**: глобальный инстанс-лок ✅ (отсутствует); менять seed/EnsureRunning ✅ (не тронут); менять индекс/lease-модель ✅ (только добавлен read-only AmIOwner).
- **Область изменений**: файлы соответствуют плану (store, run_manager, supervisor.go, position, cmd, тесты); вне зоны (book.go, facade.go, robot_service.go, async_bus.go) не тронуты ✅.

## 5. Согласованность и качество

- `go build` + `go vet` затронутых пакетов (store, trading_robot/..., cmd/trading_robot) — без ошибок (кроме предсущ. `report.go` vet-замечания вне задачи).
- `go test -short` затронутых пакетов — все ок; интеграции (store + RunManager) корректно скипаются без `TEST_DATABASE_URL`.
- Кодстайл (code-style.md): ctx первым параметром, `errors.Wrap` (не голый err), sentinel-ошибки сохранены (ErrLeaseHeld/ErrLeaseLost), комментарии-русские/код-англ. ✅
- Связанные файлы обновлены: фейк `fakeRuns` (AmIOwner), фейк `fakeOrders` (failSeq/calls), lease-тест адаптирован под новый порядок MarkRunning; интерфейс RunLifecycle расширен единообразно. ✅

## 6. Открытые пункты (не блокеры)

- **Рантайм-прогон интеграций на реальной БД** (`TEST_DATABASE_URL`): `go test -run TestRunManager_MultiInstance ./internal/trading_robot/` и store-интеграции — на хосте с БД.
- **Ручной smoke fail-fast порта** (AC-ERR.3): запуск процесса с занятым `:9090` → внятный exit 1 (юнит покрыт, ручной — при развёртывании).
- `fixes-and-updates.md` не создавался — доработки внесены в рамках шагов 3–5.

## Вывод

Реализация t-30 соответствует proposal (в части неотменённых слоёв L2/L3 и заменённого L1), полному
набору AC — **HAPPY.1–7 + EDGE.1–11 + ERR.1–5 = 23 AC**, требованиям 1–12 и constraints.
Статус: **ПРОЙДЕНО**.
