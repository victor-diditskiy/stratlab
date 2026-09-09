# Final verification — t-24. multi-robot

Дата: 2026-09-09. Объект: Шаги 5/6/7 (реализация + синхронизация доков + отложенные задачи 1/3/5
из fixes-and-updates.md). Источники проверки: proposal.md, requirements.md (R1–R7),
acceptance_criteria.md (HAPPY 1–19 / EDGE 1–19 / ERR 1–12), constraints.md, fixes-and-updates.md
(5 задач), stage_changelog.md. Код проверен чтением + `go vet` + `go test -race -count=1` по всем
затронутым пакетам (supervisor, engine, position, events, monitoring, config, di, price/provider,
cmd/trading_robot) — **все зелёные**, vet чист.

---

## 1. Статус задач fixes-and-updates.md

| Задача | Статус в доке | Факт кода |
|---|---|---|
| 1. Фабрика стратегий (пер-ран контекст) | ВЫПОЛНЕНО | ✅ Подтверждено: `StrategyConstructor func(robot, runID)` (strategy_factory.go:27), `Create(t, robot, runID)` (runner.go:191), `wireStrategyFactory` регистрирует реальный `NewFuturesUniversalClassic` + `ParseConfigJSON` + `Validate` (runner_wiring.go:83-100), заглушка удалена (`newStrategyFactory` — пустой реестр). AC-HAPPY.19 закрыт. |
| 2. In-flight при критической ошибке воркера (рассинхрон БД↔память) | БЕЗ статуса | ⚠️ **Не выполнялась** (краткосрочное решение «критическая ошибка воркера → errored без авто-рестарта» не реализовано: воркер по-прежнему эскалирует в ReasonCrash → авто-рестарт по backoff, async_bus.go:291-304 + supervisor.go:400-407). Честно не помечена выполненной — оставить в бэклоге (см. Finding-4). |
| 3. Errored — тупик без алерта | ВЫПОЛНЕНО | ✅ Подтверждено: Error-лог + `ErroredHook` (supervisor.go:419-442), проводка на `Recorder.RobotErrored` (supervisor_wiring.go:46-50), метрика `trading_robot_errored_total{robot}` (metrics.go:292-296, 232-234); тесты `TestSupervisor_BackoffLimit_StaysError`, `TestTradingRecorder_EmitsMetrics` (в теле `/metrics`, metrics_test.go:111-123). AC-HAPPY.10/11-исключение закрыты. |
| 4. Stuck-run'ы чистятся только при StartRun | БЕЗ статуса | ⚠️ **Не выполнялась**: `CloseStuckRuns` по-прежнему только в `RunManager.StartRun` (run_manager.go:26); периодической зачистки orphaned-running в reconcile нет. Честно не помечена — оставить в бэклоге. |
| 5. Реальный пер-робот barrier (паники A/B) | ВЫПОЛНЕНО | ✅ Подтверждено: (A) `engine.run` recover-дефер последним → LIFO первым → `escalate` в `errChan` ДО `close` (engine.go:137-148, 333-338); `safeSignal` на воркере шины (async_bus.go:186-200, 286); recover в `r.observe` (runner.go:276-284) и терминационном форвардере (supervisor.go:343-353); (B) per-step `runSafe` (supervisor.go:205-215) + main-level last-resort `os.Exit(1)` (main.go:86-103). Тесты: `TestEngine_StrategyPanic_Crashes`, `TestAsyncBus_ChainPanic_EscalatesCritical_AndStopsWorker`, `TestSupervisor_RunStep_RecoversPanic`, `TestSupervisor_Run_RecoversPanicInReconcile`. AC-EDGE.8, AC-ERR.3/6 закрыты (A/B). |

---

## 2. Соответствие кода требованиям (по требованиям с кодом)

### Подтверждено (выборка ключевых)

- **R2.5–R2.10 / Runner** (runner.go): упорядоченный старт `SetRunID/SetExchange → Restore → фабрика →
  BuildEngine → facade.Start (ДО engine.Run, AC-EDGE.18) → engine.Run → наблюдатель `observe`
  НЕМЕДЛЕННО (runner.go:209-211, AC-EDGE.13) → `provider.Run + Subscribe`; один и тот же `childCtx`
  в движок и провайдер; rollback при любом сбое старта (cancel + facade.Stop, runner.go:166-176);
  при ошибке Subscribe — `Release` (не Stop) своего владения, shared-стрим соседей не гасится
  (runner.go:219-224). Runner сервисами реестра не пользуется; финализация — супервизор. ✅
- **R3 (Supervisor)**: одна горутина `Run` (supervisor.go:186-199), реестр `active` + фазы
  `running/stopping` (гонка медленного старта AC-EDGE.4 закрыта по построению — reconcile однопоточен),
  `facade.Stop()` на любом стопе (через `Runner.Stop`), классификация терминаций
  `BizStop → crash → stopped` (runner.observe: `errors.As(&engine.BizStop{})` ПЕРВЫЙ, runner.go:285-303;
  onTerm: last_day/stopped → Finish(stopped)+MarkStopped без рестарта; lost/crash → Finish(crashed)+
  MarkError+backoff — AC-EDGE.12 `lost` рестартуется как краш, supervisor.go:400-407). ✅
- **R5.22/Q7 (классификация)**: порядок `errors.As(&BizStop)` → значение → close-без-значения
  реализован в `runner.observe` (единственное место чтения терминации) + `onTerm`. ✅ (супервизорная
  половина контракта; генерирующая — см. Finding-1)
- **R7.31/32 / AC-HAPPY.18 (конфиг)**: `config.SupervisorConfig` — дефолты, `Validate` (≤0, max<step —
  ошибка старта), `ApplyYAML` (частичное переопределение, duration-строки/числа); env `ROBOT_CONF_INTERVAL`,
  YAML-блок `supervisor:` (di/robot_process.go:75-122). Тесты supervisor_test/robot_process_test. ✅
- **R4 (Bootstrap/seed)**: `main.go` — общий слой один раз (`BuildRobotProcess`), seed glob
  `config/robot/*.yaml`, невалидный YAML — пропуск с логом (di/robot_process.go:269-286, AC-EDGE.2),
  `/metrics` сохранён в том же mux, SIGINT/SIGTERM → graceful, повторный сигнал → принудительный выход,
  last-resort recover. `EnsureRunning` не воскрешает `stopped/error/pending_stop`
  (robot_service.go:41-68, AC-HAPPY.2/17). ✅
- **R6.26/26a (метрики)**: существующие коллекторы/gauge'ы не переименованы, регистрация в один `reg`
  без дублей; добавлен РОВНО один control-plane коллектор `trading_robot_errored_total{robot}` —
  зафиксированное осознанное отклонение (Задача 3). ✅
- **R6.29 (журнал)**: единый процессный логгер с ротацией (`NewProcessLogger`), лейблы
  `robot_id/run_id/symbol` в Runner (runner.go:155-159), провайдер переведён на zap (`SetLogger`,
  проводка в di/robot_process.go:190-191). ✅
- **AC-ERR.9/10 (идемпотентность)**: `terminate` — `closeOnce`; `onTerm` no-op при отсутствии в active;
  `stopWorker`/`Close` — идемпотентны; `RegisterRobot` дубль — ошибка «already registered». Тест
  `TestSupervisor_StopByIdempotent`. ✅
- **Точки восстановления (R5.25)**: `Restore` (book_recovery.go: 26a — локальная заявка → брокерская
  сверка → draft/pending/rollback), `CloseStuckRuns` в StartRun, желаемое состояние из `robots`
  (первая реконсиляция поднимает всех running). ✅

### Отмечено в доках как открытое — совпадает с кодом (не дефект)

- **Паники C per-symbol провайдера** (`runReader`/`reconnect`) — recover не добавлялся; в requirements
  R5.24/proposal §4.4 явно помечено «открыто, t-26». Совпадает. AC-ERR.4 остаётся контрактом.
- **Паник-счётчики** `robot_panic_total`/`shared_panic_total` — t-26. Совпадает (в коде инкрементов нет).
- **HealthRegistry/`/healthz`/`/readyz`/`robot_ready`** — t-26. Совпадает (не реализовано).
- **M2 (robotID-лейблы сигнальных/исполнительных метрик), унификация `trading_*`** — t-26/Задача 6.
  Совпадает (`SignalRejected(_ /*robotID*/, …)` — robotID по-прежнему дропается).
- **Задачи 1–4/6/7 proposal §7** (fills-атрибуция, DB↔broker, риск-лимиты, order-interleaving,
  очистка `Executor.seen`) — отложены, код не тронут. Совпадает.

---

## 3. Findings (несоответствия док ↔ код)

### Finding-1 (Major): движок НЕ эмиттит `BizStop` — генерирующая половина контракта last_day отсутствует
Тип `engine.BizStop` существует (bizstop.go), классификация супервизора готова
(`errors.As` в `runner.observe` → `ReasonLastDay` → `MarkStopped` без рестарта; тесты
`TestRunner_BizStopTermination`, `TestSupervisor_LastDay_NoRestart` — на фейковом движке).
НО в самом движке ветки last-day (engine.go:220-238: «без позиции» и «с открытой позицией после 10:00»)
завершаются голым `return` → `close(errChan)` **без значения** → наблюдатель классифицирует это по
умолчанию как `ReasonStopped` (exit_reason «stopped»), а не `last_day`. Следствия:
1. `errors.As(&BizStop)`-ветка в проде недостижима (dead path); AC-ERR.2/AC-EDGE.6 end-to-end
   не выполняются — только супервизорная половина.
2. CRITICAL last-day с открытой позицией финализируется как обычный `stopped` — exit_reason
   `last_day` не записывается в `robot_runs` (потеря различения, proposal §3.3: «CRITICAL last-day
   с открытой позицией теперь достигает статуса в БД как отдельный бизнес-стоп»).
3. Побочно: реальная потеря цен (`onLost`) корректно даёт `ReasonLost`, но close-без-значения от
   ветки `prices channel closed` движка тоже классифицируется как `stopped` — здесь поведение
   совпадает с целевым (не бизнес-стоп), расхождение только в reason-атрибуции.
Доки частично это признают (requirements R5.22: «целевой контракт … добавляются»; AC-EDGE.6:
«в текущем коде его нет»), но proposal §4.1-1/§8 заявляет «возврат типизированного бизнес-стопа
BizStop» как изменение t-24 со статусом «Добавить» — в stage_changelog Шага 5 оно не отмечено
выполненным и не перенесено в отложенные. **Рекомендация:** либо реализовать эмиттинг `BizStop`
в обеих ветках last-day движка (маленькое изменение), либо явно перенести в t-26/бэклог с
фиксацией в proposal §8/§7.

### Finding-2 (Major): AC-HAPPY.12/R6.28 — интерфейс хелс-снимка движка НЕ реализован
constraints («ОБЯЗАН engine.go — хелс-снимок движка — интерфейс-задел») и requirements R6.28
оставляют в t-24 «только интерфейс» (`HealthSnapshot`/свежесть цен/`lastProcessedAt`/живость цикла).
В коде `engine.Engine` состоит только из `Run`+`SendPrice` (engine.go:26-31); grep `Snapshot` по
engine — пусто. t-26 опирается на этот задел («интерфейс engine.Engine, t-24»). Либо добавить
метод-заготовку снимка в интерфейс, либо синхронизировать constraints/R6.28 с фактом «задел
перенесён в t-26 целиком».

### Finding-3 (Major): AC-EDGE.16/AC-HAPPY.16 — дедуп `addOpen` по positionID НЕ реализован
constraints «ОБЯЗАН position/book.go — addOpen дедуп по positionID (идемпотентный повторный Restore;
сейчас append без дедупа)». Факт: `addOpen` по-прежнему `byPos[p.ID]=p; bySymbol[...]=append(...)`
без проверки наличия (book.go:425-433), `restoreOpen` → `addOpen` без дедупа (book_recovery.go:203).
Повторный `Restore` в переживающий сегмент (рестарт робота, AC-EDGE.16 — ровно его сценарий)
создаст дубликат записи одной позиции в `bySymbol[symbol]` (byPos перезапишется тем же ключом,
но срез задвоится → задвоение в выборках `GetPosition`/отчётах). В comment-трекинге сегмента
заявлено «повторный Restore восстанавливает позиции в тот же сегмент» — без дедупа это не
идемпотентно. Рекомендация: `if _, ok := s.byPos[p.ID]; ok { return }` в `addOpen` + unit-тест
«два Restore одного снимка → одна позиция».

### Finding-4 (Minor): AC-HAPPY.4 — dispatchBar сверяет только `Ticker`, без `SecurityBoard`/MIC
constraints «ОБЯЗАН realtime_provider.go — dispatchBar сверяет полную идентификацию (Ticker +
SecurityBoard/MIC)». Факт: защита осталась `candle.Ticker != s.ticker` (realtime_provider.go:581).
Одинаковые trade codes на разных площадках кросс-доставляются. Частично наследие t-25-слоя,
но AC/ограничение t-24 это фиксирует как обязательное. Рекомендация: либо реализовать сверку,
либо перенести AC в t-25/t-26 с пометкой в acceptance_criteria.

### Finding-5 (Info): Задачи 2 и 4 fixes-and-updates не взяты в работу и не переоформлены
Обе без статуса «ВЫПОЛНЕНО» и без отметки в stage_changelog как выбранные/отложенные:
- Задача 2 (потерянное in-flight при критической ошибке воркера → краткосрочно errored без
  авто-рестарта): не реализована — критическая ошибка цепочки по-прежнему даёт ReasonCrash +
  авто-рестарт по backoff (торговля после рассинхрона возможна до сверки с брокером). Это
  известный риск до pgqueue/outbox; предложение краткосрочного смягчения из доки не воплощено.
- Задача 4 (периодический stuck-sweep в reconcile): не реализована — orphaned `running`-run
  висит до следующего `StartRun` робота.
Рекомендация: перенести обе в план (t-26 или отдельные задачи) с явным решением «принято/
отложено», чтобы не потерять.

### Finding-6 (Info): документация — мелкие расхождения с кодом
- proposal §3.2/Приложение А: `internal/trading_robot/runner/` — фактическое расположение
  `internal/trading_robot/supervisor/` (runner.go рядом с supervisor.go); в constraints указано
  верно, в proposal местами нет.
- proposal §3.3 диаграмма упоминает наблюдателя на `Errors()` как источник терминаций — фактически
  супервизор использует `Done()` (`RobotTermination` c reason), `Errors()` остался для совместимости
  (RobotRunner.Errors). В runner.go/supervisor.go это отражено, в тексте proposal не актуализировано.
- supervisor.go:13 опечатка «теasedown» (teardown).

---

## 4. Итог

- **Сборка/тесты:** `go vet` чист; `go test -race -count=1` по всем затронутым пакетам — зелёные
  (supervisor, engine, position, events, monitoring, config, di, price/provider).
- **Выполненные задачи 1/3/5** — подтверждены кодом и тестами; заявленные в них AC
  (AC-HAPPY.19, AC-HAPPY.10/11-исключение, AC-EDGE.8, AC-ERR.3/6) закрыты.
- **Каркас t-24** (Runner, Supervisor, backoff, BizStop-тип, конфиг `supervisor:`, Bootstrap/seed,
  errored-метрика, recover A/B) — соответствует proposal/requirements/constraints.
- **Три Major-findings** (BizStop не эмиттится движком; интерфейс хелс-снимка отсутствует;
  дедуп addOpen отсутствует) — это требования, явно помеченные в constraints как «ОБЯЗАН» для t-24,
  но не реализованные и не перенесённые в отложенные. Блокировать приёмку они могут ровно в части
  AC-EDGE.16, AC-HAPPY.12, AC-ERR.2/EDGE.6 (end-to-end). Рекомендация: закрыть Findings 1–3 точечными
  изменениями (все три локальны: engine.go, book.go, engine-интерфейс) либо документировать перенос;
  Findings 4–6 — переоформить в бэклог.
