# Stage changelog: robot-startup-retries — N ретраев попытки запуска робота (t-37)

Отслеживание прогресса по этапам флоу (`.claude/promts/task_flow.md`).

## Шаг 1. Определение текущего этапа
Статус: **В РАБОТЕ** (задача выбрана — t-37; работаем в главном чекауте).

## Шаг 2. Формирование документации
- [x] 00-proposal-to-requirements → `proposal.md` (добавление N ретраев запуска робота; текущая проблема из logs-28.09.26: стартовый крах → error → reconcile-stop → необратимая остановка)
- [x] Анализ против кода (2026-09-28): корень бага — `MarkError` на стартовом крахе отравляет желаемое состояние → reconcile-STOP гасит работающий рестарт. Крах движка происходит асинхронно после успешного `Start` (`engine.go:258-277`), поэтому управление «старт vs работа» — фазовый маркер + таймаутный fallback.
- [x] **Вынос воскрешения `stopped`/`error` на старте супервизора в отдельную задачу t-38** (supervisor-resurrect-stopped-error). Начальные требования 1–2 и связанные развилки/scope-пункты перемещены туда; здесь осталось только ядро — стартовые N-ретраи без отравления DB-статуса.
- [x] **Дизайн-решение: единый бюджет (вариант A1), принято.** Корень бага — общий для всех крахов (MarkError → отравление желаемого → reconcile-STOP гасит работающий рестарт), поэтому раздельные «стартовый/рабочий» бюджеты и фазовый маркер не вводятся. Единый N, дефер `MarkError`, дозаправка до N через T (60м) без крахов, компенсирующая наблюдаемость, guard reconcile-STOP не нужен (desired остаётся running на ретраях).
- [x] **Итоговые решения (закрыты все открытые пункты):** (1) дефолты N=5, backoff step=1s/max=5m; (2) `restart_backoff_limit` остаётся единым N + новые `restart_stable_ttl` (T=60м) — backward-compat конфига; (3) readiness-деградация флапа ВКЛЮЧЕНА (`HealthRegistry.SetRobotsStableOK`); (5) метрики финализированы — `trading_robot_in_retry`, `trading_robot_retry_budget_remaining` (gauge) поверх существующих `trading_robot_restart_total`/`errored_total`/`restart_backoff_seconds`.
- [x] **Разбор logs-28.09.26.txt:** паники нет (0 совпадений panic/goroutine); `0cc08b32` на старте сессии уже был `error` (причина — из прошлого запуска, в лог не попала). Добавлено требование 8 — видимость причины (`store.Robot.LastError`) в логах «робот не запускается» (`di/robot_process.go:568`, `supervisor.go:429`); правка логгерная.
- [x] **Проверка proposal против кода (детальный анализ):** подтверждены все ссылки (engine.go:258-277, onTerm/failStart/scheduleRestart, reconcile-STOP 444-477, observe 411-419, backoff, seed 568, LastError). Выявлены G-1..G-8 (см. ниже); решения приняты и внесены в proposal.
- [x] **Решения по замечаниям анализа (внесены в proposal):**
  - G-1 — механика ручных операций вне скоупа t-37; существующая отмена pending по stopped/pending_stop сохраняется.
  - G-2 — MarkError переносится в исчерпанную ветку scheduleRestart; общий хелпер для onTerm+failStart; сигнатура +причина/last_error.
  - G-3 — новые gauge пересчитываются каждый тик (J.30) + очистка label-сетов в ClearRobot; семантика retry_budget_remaining (1..N в окне / 0 вне).
  - G-4 — имя унифицировано: restart_stable_ttl (startup_stable_ttl удалён).
  - G-5 — треб. 4 переформулировано: восстановление бюджета до N после T стабильности; поле lastCrash (deps.Now).
  - G-6 — решение B+A: новый store-метод UpdateLastError (только last_error, status не трогается) на каждый терм при дефере + компенсирующие метрики.
  - G-7 — решение A: `/readyz` НЕ гейтится роботами; SetRobotsStableOK/RobotsStableOK не вводятся.
  - G-8 — решение a: lost тратит тот же бюджет N (текущее поведение).
  - Процессный gauge trading_robot_any_in_retry — не вводим. N=5, T=60м подтверждены.
- [x] **00-proposal-to-requirements:** создан `requirements.md` (Резюме, Уточнения Q/A, Финальные требования 1-11, Область изменений). Требования согласованы с решениями G-1..G-8.
- [x] **01-requirements-to-acceptance-criteria:** создан `acceptance_criteria.md` (AC-HAPPY.1-9, AC-EDGE.1-8, AC-ERR.1-4, формат КОГДА/ТОГДА/ДОЛЖЕН) — покрывает требования R1-R11; добавлены Skills для impl-агента (robot-supervisor, robot-metrics, store).
- [x] **02-architect-constraints:** создан `constraints.md` (дельта к skills): общий хелпер дефер-финализации, перенос MarkError в scheduleRestart, lastCrash/T-дозаправка, новые gauge с J.30, store `UpdateLastError`, лог last_error; readyz не гейтится; engine/store-статусы не трогаем. Обновлены существующие файлы, явный список.
- [x] **ИТОГ ЭТАПА 2 (документация):** proposal.md + requirements.md + acceptance_criteria.md + constraints.md готовы. Переход к Этапу 3 (верификация) — по подтверждению.

## Шаг 3. Верификация
- [x] **03-verification.md → `verification.md` создан.** Статус: **ГОТОВО К РЕАЛИЗАЦИИ** (0 блокеров, 0 важных, 2 минорных). Все ключевые ссылки проверены по фактическому коду: root-баг подтверждён (MarkError → desired=error → reconcile-STOP на след. тике гасит поднявшегося робота, supervisor.go:444-477 vs 733-741); перенос MarkError в scheduleRestart:768-784; failStart:653-678; bounded-семантика backoff.Next(); lease_lost:743-751; отмена pending:479-490; метрики restart_total/backoff_seconds/errored_total(RobotErrored) на месте; readyz не гейтится (health_registry не меняется); UpdateLastError — новая реализация (есть UpdateStatus/MarkError); лог last_error в supervisor.go:429 и di/robot_process.go:~567; конфиг RestartStableTTL — backward-compat. Миноры: (1) AC-HAPPY.5 формулировка off-by-one vs семантика «>= N сrash-рестартов», уточнить (кода не меняет); (2) ссылка engine.go:258-277 в proposal устарела (сдвиг t-41), структурно верна. Переход к Этапу 4 (план) — по подтверждению.
- [x] **Миноры исправлены.** (1) Формулировка off-by-one устранена: requirements R5 + AC-HAPPY.5 + AC-EDGE.8 приведены к точной семантике `RestartBackoff.Next()` — «N разрешённых авто-рестартов подряд, парковка на неудаче при `consecutive == restart_backoff_limit` (N+1-я последовательная неудача; при N=0 — первая же)». (2) Минор про proposal-ссылку снят как ложное срабатывание: повторная сверка подтвердила точность `engine.go:258-277`, `supervisor.go:737/674/444-477/723-731`, `runner.go:254/411-419`. `verification.md` приведён к **1 минору** (всего), статус ГОТОВО К РЕАЛИЗАЦИИ не изменился. Переход к Этапу 4 (план) — по подтверждению.

## Шаг 4. Построение плана
- [x] **04-task-list.md → `plan.yaml` создан.** 6 фаз, 17 задач (инфраструктура → интерфейсы → бизнес-логика):
  phase-1 config RestartStableTTL (task-1.1/1.2); phase-2 store UpdateLastError + RobotService + интерфейс RobotState
  + фейки (2.1/2.2/2.3); phase-3 метрики in_retry/retry_budget_remaining + интерфейс + ClearRobot + readyz-регрессия
  (3.1/3.2/3.3); phase-4 backoff T-дозаправка (4.1/4.2); phase-5 супервизор ядро: дефер MarkError + общий хелпер,
  lastCrash/T + SupervisorDeps.RestartStableTTL, пересчёт gauge per-тик, лог last_error, unit AC-HAPPY.1-7/EDGE.1-7/
  ERR.1-4 (5.1-5.5, HIGH); phase-6 проводка RestartStableTTL в di + сквозная сборка/тесты/сверка AC (6.1/6.2).
  `status.md` первично заполняется в task-6.2. Переход к Этапу 5 (реализация) — по подтверждению.

## Шаг 5. Реализация
- [x] Выполнены ВСЕ 6 фаз / 17 задач (`checkpoint_phase-1..6.yaml`, первично `status.md`). Изменены:
  config/supervisor.go(+test), store/robot_store.go(+UpdateLastError test), robot_service.go,
  monitor/supervisor_metrics.go(+test, in_retry/budget+ClearRobot), health_registry_test.go,
  supervisor/backoff.go(+test, ResetConsecutive/Remaining), supervisor/supervisor.go (finalizeAborted,
  дефер MarkError→исчерпанная ветка scheduleRestart(ctx,robot,emsg), lastCrash/T, RestartStableTTL deps,
  gauge per-тик, лог last_error), supervisor_wiring.go (проводка RestartStableTTL), di/robot_process.go (seed-лог),
  supervisor_test.go (3 существующих теста переведены на дефер + 8 новых: дефер/reconcile-STOP, парковка после N,
  T-дозаправка, N=0, lost=тот же бюджет, AC-ERR.1/2, метрики per-тик), controlplane_metrics_test.go (spy).
- [x] **Прогоны зелёные:** `go test -race ./internal/trading_robot/... ./internal/events/... ./internal/config/...`
  `./internal/monitoring/...`; `go test ./internal/di/...`; `go test ./internal/store/... -run UpdateLastError`
  (shares_analyzer_test); `go build` релевантных пакетов + cmd/trading_robot. gofmt применён.
- [x] **Предсуществующие поломки сборки вне скоупа** (`internal/trengin/...`, `internal/trading_system/backtests/fund/index_outsiders`)
  — не трогаем (незакоммиченные новые директории, к t-37 не относятся).
- [x] **ИТОГ ЭТАПА 5:** все задачи DONE.

## Шаг 6. Финальная верификация
- [x] **06-final-verification.md → `final-verification.md` создан.** Статус **УСПЕХ**. Проверено против requirements
  R1–R11 (все ✅), acceptance_criteria AC-HAPPY.1-9/EDGE.1-8/ERR.1-4 (тесты перечислены), constraints (дельта соблюдена,
  НЕ введены фазовый маркер/отдельные бюджеты/guard/any_in_retry/RobotsStableOK). Прогоны зелёные (race unit + store
  integration UpdateLastError + di + vet). Замечаний к реализации t-37 нет. Этап 7 (доработки) не требуется — финальная
  верификация не выявила несоответствий; переход по подтверждению/готово.
- [x] **Пост-верификационные правки B1–B5 (детальный анализ итогового решения против архитектуры/кода и документации):**
  B1 — устаревшие комментарии startRobot/onTerm → деферное поведение; B2 — `docs/robot/lifecycle.md` (переход сбой
  старта→scheduleRestart, легенда backoff/error про status=running/дефер/T-дозаправку); B3 — новый `ResetRetryGauges()`
  (GaugeVec-Reset как ResetActiveDesired, per-тик до пересчёта) закрыл J.30-дыру «залипший in_retry=1» для робота,
  пропавшего из реестра в pending (+ интерфейс/nop/spy); B5 — guard `RestartStableTTL>0` в T-дозаправке. B4 (предсущ.
  доки корня) вне скоупа, B6 (задокументированное поведение) без изменений. Прогоны после правок зелёные
  (`go test -race ./internal/trading_robot/supervisor/... ./internal/monitoring/...`), gofmt применён. Статус УСПЕХ сохранён.
