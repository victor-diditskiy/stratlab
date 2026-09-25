# Задача 1: исправить проблему strategyFactory регистрирует единственный конструктор как заглушку, возвращающую ошибку («deferred to Задача 5»). Прод-проводка (runner_wiring.go) в текущем виде не может фактически поднять ни одного живого робота — «управление готово, торговля нет». Стоит перепроверить трассировкой Runner.Start → Factory.Create.

**Статус: ВЫПОЛНЕНО** (см. stage_changelog.md, Задача 1, Шаг 5/6/7). Реализация: StrategyConstructor/Create принимают per-run контекст (robot, runID); prod-проводка wireStrategyFactory регистрирует реальный конструктор NewFuturesUniversalClassic (ParseConfigJSON + Validate); заглушка удалена; тесты обновлены; vet+build+test (-race) зелёные.

Контрольный контур готов и работает: main.go → di.BuildRobotProcess строит общий слой (PositionBook, AsyncBus, Executor, провайдер, Supervisor), seed'ит роботов, Supervisor запускает per-робот Runner и гоняет реконсиляцию. Это «управление готово».

Торговля всегда падает на шаге (3) Runner.Start (runner.go:189):

strategy, strategyErr := r.deps.Factory.Create(StrategyType(robot.StrategyType))
if strategyErr != nil { return ... }   // → AC-ERR.8: краш старта

В прод-проводке фабрика создаётся как newStrategyFactory() (runner_wiring.go:68), а та регистрирует ровно один конструктор — заглушку (strategy_factory.go:34-36):

func() (engine.Strategy, error) {
return nil, errors.New("strategy constructor wiring deferred to Задача 5 (t-24 задел)")
}

Поэтому любой Create(FuturesUniversalClassic) возвращает ошибку → Runner.Start фейлится до создания движка → супервизор классифицирует старт как краш (AC-ERR.8). Живой робот физически не поднимается. «Задача 5» так и не была выполнена, а задел-фабрика осталась честной фикцией.

Корень (архитектурный дефект)

Реальная стратегия уже есть и полностью функциональна — universal_classic.NewFuturesUniversalClassic(bus, securities, assets, config, robotID, runID, logger) (T-21, контракт engine.Strategy.HandleCandle соблюдён). Все process-зависимости доступны в RunnerProcessDeps: Bus, Securities, Asset (реализует scheduleProvider). Не достаёт ровно трёх per-run
величин, которые известны только в Runner.Start: robotID, runID и robot.Config (JSONB → trading_robot.ParseConfigJSON → *FuturesSimpleConfig).

Проблема в том, что сигнатура StrategyConstructor func() (engine.Strategy, error) — нулевой аргументов, фабрика слепа к роботу. Потому и «проводка не выполнена»: её невозможно было выполнить при текущем контракте.

Решение

Два изменения:

(A) Сделать фабрику осведомлённой о per-run контексте — передать robot + runID в конструктор и в Create:

type StrategyConstructor func(robot *store.Robot, runID string) (engine.Strategy, error)
func (f *strategyFactory) Create(t StrategyType, robot *store.Robot, runID string) (engine.Strategy, error)
// runner.go (3):
strategy, err := r.deps.Factory.Create(StrategyType(robot.StrategyType), robot, runID)

(B) В проводке зарегистрировать реальный конструктор вместо заглушки:

func wireStrategyFactory(pd RunnerProcessDeps) *strategyFactory {
f := newStrategyFactory()
_ = f.Register(StrategyFuturesUniversalClassic, func(robot *store.Robot, runID string) (engine.Strategy, error) {
cfg, err := trading_robot.ParseConfigJSON(robot.Config) // JSONB → FuturesSimpleConfig
if err != nil {
return nil, errors.Wrapf(err, "robot %s: parse strategy config", robot.ID)
}
return universal_classic.NewFuturesUniversalClassic(
pd.Bus, pd.Securities, pd.Asset, cfg, robot.ID, runID, pd.Logger), nil
})
return f
}

и в NewRunnerWithProcessDeps → Factory: wireStrategyFactory(pd).

Побочный шаг (обязательный): раз реальный конструктор регистрируется в проводке, заглушку из newStrategyFactory() надо убрать (иначе Register вернёт «already registered»). Чище — newStrategyFactory() возвращает пустой registry, а регистрация живёт в проводке; тесты (runner_test.go/strategy_factory_test.go) регистрируют свои фейки уже по новому
контракту. Соответственно обновляются: TestStrategyFactory_RegisteredSingleType (дефера не станет), TestStrategyFactory_CreateKnown_Deferred (заменяется на проверку реальной проводки), а CreateUnknown остаётся. Желательно также позвать cfg.Validate() перед созданием стратегии.

Итог: после этого изменения NewRunnerWithProcessDeps из «управления» превращается в настоящую прод-проводку — Create(FuturesUniversalClassic) вернёт живую стратегию, и Runner.Start дойдёт до engine.Run + ценового стрима.

# Задача 2: Потерянное in-flight состояние при критической ошибке воркера (рассинхрон БД↔память)

**Статус: ОТЛОЖЕНО** (final-verification.md, Finding-5; фаза 6, task-6.4). Осознанно не реализовано в t-24:
критическая ошибка воркера по-прежнему даёт ReasonCrash + авто-рестарт по backoff (async_bus.go + supervisor.onTerm),
торговля на рассинхроне БД↔брокер возможна до сверки. Требует решения в t-26 или отдельной задаче:
краткосрочно — errored без авто-рестарта + сверка книги с брокером (brokerOrderReader) перед рестартом;
стратегически — pgqueue / transactional outbox. Не потеряно: зафиксировано здесь и в stage_changelog.md.

Путь (эскалация реально работает): воркер AsyncBus.run при ошибке обработчика (async_bus.go:275-289) зовёт onFatal и прекращает обработку → facade.escalate(true, err) (facade.go:272) → fatalOnce → движок через SetFatalHandler кладёт ошибку в errChan → runner.observe → ReasonCrash → supervisor.onTerm → Finish(crashed) + MarkError + scheduleRestart
(авто-рестарт по backoff).

Проблема: комментарий в async_bus.go:24-30 честно признаёт — до pgqueue in-flight (draft/pending/заявка/порядок применения) не имеет надёжности. Реальный риск не в «остановились», а в том, что произойдёт после: супервизор авто-рестартует робота до 5 раз (backoff 1s→5m, AC-HAPPY.10), и каждый рестарт делает facade.Restore из БД, а не из брокера.
Потерянный in-flight (ордер реально выставлен у брокера, но не персистнут) в БД отсутствует → книга рассинхронизирована с брокером → при рестарте возможна дублирующая или пропущенная сделка. Это и есть «рассинхрон БД↔память», сделанный молча торговлей на рассинхроне.

Решение (фазовое):
- Краткосрочно (сейчас, без pgqueue): критическую ошибку воркера трактовать как manual-error, а не рестартуемый crash — т.е. идти в errored сразу, БЕЗ авто-рестарта (переключить scheduleRestart→errored в этой ветке). Рестарт — только после сверки книги с брокером (brokerOrderReader из di уже умеет читать брокерские заявки; RestorePositions дострогать
  чтением broker-orders → классификация draft). Пока это не сделано, торговля на рассинхроне автоматически продолжается — недопустимо.
- Краткосрочно 2: залогировать/замерить этот переход явно (сейчас есть только Error-строка воркера).
- Стратегически: pgqueue / transactional outbox — единый персистентный канал (треб. 21), где in-flight живёт в БД и восстанавливается идемпотентно. Это убирает весь класс.

  ---
# Задача 3: errored — тупик без алерта

**Статус: ВЫПОЛНЕНО** (см. stage_changelog.md, Задача 3, Шаг 5). Реализация: переход в errored логируется на
Error (supervisor.scheduleRestart); `SupervisorDeps.ErroredHook func(robotID, message)` (nil-безопасен);
прод-проводка (supervisor_wiring.go) замыкает хук на `TradingRecorder.RobotErrored` (метрика
`trading_robot_errored_total{robot}` на /metrics, префикс trading_* — forward-compatible с Задачей 6); seam
под внешний алертинг (почта/телеграм). Тесты: supervisor_test (хук срабатывает ровно 1 раз на переходе и не
дублируется на no-op-тике), metrics_test (метрика в теле /metrics); vet+test (-race) зелёные.

Причина: scheduleRestart при исчерпании backoff (supervisor.go:387-394) ставит errored[id]=true, а reconcile (строки 247-249, 261-263) вечно пропускает такого робота. В БД статус error пишется (MarkError), но больше ничего не происходит: ни метрики, ни события, ни одного повторного упоминания в логах. Робот «выпадает из поля зрения» до ручного
вмешательства или перезапуска процесса (который свежим fresh=true сбросит счётчик и снова попробует — возможно, снова 5 раз и снова молча).

Решение:
- Продублировать переход в errored заметным логом (сейчас только Warn, один раз) и, опционально, колбэком/хуком для внешнего алертинга (почта/телеграм) — отдельный ErroredHook в SupervisorDeps по аналогии с NewRunner.

  ---
# Задача 4: Stuck-run'ы чистятся только при повторном StartRun

**Статус: ОТЛОЖЕНО** (final-verification.md, Finding-5; фаза 6, task-6.4). Осознанно не реализовано в t-24:
CloseStuckRuns по-прежнему только в RunManager.StartRun (run_manager.go:26); периодической зачистки
orphaned running-run'ов в reconcile нет. Требует решения в t-26 или отдельной задаче: stuck-sweep в
reconcile для неактивных роботов (running → crashed, exit_reason="stuck_sweep") или отдельный StuckSweeper.
Не потеряно: зафиксировано здесь и в stage_changelog.md.

Причина: RunManager.StartRun (run_manager.go:26) единственный вызывает CloseStuckRuns (AC-EDGE.4). Stuck-запуски появляются, когда процесс упал жёстко (SIGKILL/падение/supervisor-паника) до finishRun — в БД остаётся running, а процесса нет. Если робот после этого в errored (проблема 2) и не рестартуется, его running-run висит в БД вечно —
reconciliation/метрики показывают призрачный запуск.

Решение:
- В reconcile добавить периодическую зачистку stuck-запусков для роботов, которых нет в active (их run не может легитимно быть running): в одном тике для неактивных роботов закрывать orphaned running → crashed с exit_reason="stuck_sweep". Это не требует отдельного StartRun и ловит и errored-роботов (п.2), и осиротевшие run'ы после падения процесса.
- Или отдельный StuckSweeper на интервале реконсиляции.

  ---
# Задача 5: Реальный пер-робот barrier — на границе исполнения робота

**Статус: ВЫПОЛНЕНО** (см. stage_changelog.md, Задача 5, Шаг 5 + дореализация). Реализация по п.1–4:
1) engine.run recover → escalate (значение в errChan ДО close → ReasonCrash); 2) robotQueue.run safeSignal
(паника chain → критический onFatal + стоп воркера); 3) r.observe + терминационный форвардер recover
(пере-классификация в crash); 4) main-level last-resort os.Exit(1) («умри громко», без самовосстановления).
Тесты: engine (StrategyPanic→crash), events (ChainPanic→critical+stop), supervisor (runSafe+smoke Run). Также
сохранён supervisor per-step runSafe (доп. защита control-plane горутины). vet+build+test (-race) зелёные;
предсуществующий flaky InMemoryBus-тест (bus_test) — вне scope.

Где реально живут паники робота (после возврата Start)

Runner.Start синхронен (restore/стратегия/движок/подписка) и его ошибки уже обрабатываются как стартовый краш → failStart. После Start исполнение робота — в четырёх горутинах:

┌─────────────────────────────────────────────┬─────────────────────────────┬───────────────────────────────────────────────────────┐
│                  Горутина                   │      Паник-поверхность      │                Уже имеет канал ошибок?                │
├─────────────────────────────────────────────┼─────────────────────────────┼───────────────────────────────────────────────────────┤
│ engine.run (engine.go:129)                  │ strategy.HandleCandle       │ да — errChan (через escalate, sync.Once)              │
├─────────────────────────────────────────────┼─────────────────────────────┼───────────────────────────────────────────────────────┤
│ robotQueue.run → facade.onStrategySignal    │ chain → book/executor/Place │ да — критическая onFatal → escalate(true) → fatalOnce │
├─────────────────────────────────────────────┼─────────────────────────────┼───────────────────────────────────────────────────────┤
│ r.observe(errCh) (runner.go:210)            │ сам чтение/латент           │ да — terminate → r.done                               │
├─────────────────────────────────────────────┼─────────────────────────────┼───────────────────────────────────────────────────────┤
│ супервизорный go func(){term := <-r.Done()} │ forwarding                  │ тривиальна, опционально                               │
└─────────────────────────────────────────────┴─────────────────────────────┴───────────────────────────────────────────────────────┘

Паника в первых двух горутинах обходит эти каналы и валит процесс. Это и есть ровно тот пробел.

Как сделать barrier (минимально, переиспользуя штатные пути)

1. Движок — engine.run: recover → e.escalate(...)

Обернуть тело run:
func (e *engine) run(ctx, symbol) {
defer func() {
if r := recover(); r != nil {
e.logger.Error("PANIC in engine.run", zap.Any("panic", r), zap.ByteString("stack", debug.Stack()))
// переиспользуем существующий канал: sync.Once + запись в errChan
e.escalate(fmt.Errorf("strategy panic: %v", r))
}   
}()
... текущее тело (деферы close(errChan)/close(prices) остаются) ...
}
- Порядок деферов (LIFO): recover-дефер должен быть зарегистрирован первым, чтобы escalate записал значение в errChan до close(e.errChan). Читатель (r.observe, запускается сразу после Run) получит «значение + close» → корректный ReasonCrash.
- Это даёт именно те семантики, что вы хотели: паника стратегии = маркировать робот error + backoff + авто-рестарт со свежим состоянием, остальные роботы не тронуты. Никакого «продолжаем обрабатывать следующую свечу после паники» — это скрывало бы баг и допускало двойное действие.

2. Воркер фасада — robotQueue.run: recover → критический onFatal

В run() вокруг r.handler(r.ctx, sig):
func (r *robotQueue) run() {
...
err := safeSignal(r.handler)(r.ctx, sig)  // обёртка: recover → error
...
}
- Паника → error → попадает в существующую ветку «ошибка цепочки = CRITICAL»: onFatal(err) → facade.escalate(true, err) → fatalOnce + stopWorker(false). Повторное исполнение очереди после паники не начинаем (состояние цепи может быть битым).
- Проверка при реализации: провязан ли facade.onFatal в Runner.terminate(RobotTermination{Reason:Crash})? Если да — воркер-паника тоже штатно уходит в onTerm→backoff. Если нет — провязать (это отсутствующее звено, его нужно найти в Runner.Start).

3. r.observe + терминационный форвардер — опционально

Дешёвая страховка (малая паник-вероятность, но «потеря терминации» молча зависла бы робота в active). recover + лог; пере-классифицировать как crash.

4. main-level: только last-resort «умри громко», без самовосстановления

defer recover() вокруг proc.Supervisor.Run(ctx): лог debug.Stack() + os.Exit(1) (не continue, не пересоздание супервизора — рекавер в супервизоре не достаёт до роботных горутин, а continue рискует двойным стартом). Рестарт — зона ответственности process manager (k8s/systemd), как и раньше.

Границы/ограничения метода (важно зафиксировать)

1. recover() не ловит fatal error (stack overflow, OOM) — для них процесс так и умирает; это нормально и ожидаемо.
2. Паника в середине chain после размещения заявки → crash+restart → восстанавливается comment-сверкой на стороне открытия (как разбирали); дыры на стороне закрытия и реплей решения — отдельные задачи, не лечатся этим barrier'ом.
3. Изоляция per-робот на Go-одном-процессе — лишь паллиатив: паника в общей (разделяемой всеми роботами) части — PositionBook, Executor, AsyncBus, общий priceProvider — произойдёт в чужой горутине исполнителя, и наш recover превратит её в краш одного робота, хотя бит-состояние общее. Настоящая изоляция (общий executor/book не может быть отравлен одним
   роботом) достигается только раздельными процессами. Это стоит явно проговорить, чтобы не создавать ложное ощущение защищённости control-plane.

Тесты (по образцу существующих runner_test/supervisor_test)

- engine: тест «стратегия паникует в HandleCandle» → канал отдаёт значение+close и ReasonCrash, а не close-без-значения (иначе уйдёт в stopped/lost, а не в backoff).
- worker: тест «chain паникует» → критическая эскалация + воркер остановлен, очередь не продолжается.
- supervisor: тест «паника движка → onTerm(Crash) → MarkError + auto-restart по backoff» — переиспользовать TestSupervisor_AutoRestartAfterCrash.

  ---
# Задача 6: graceful shutdown не освобождает lease роботов (ErrLeaseHeld после перезапуска)

**Статус: ВЫПОЛНЕНО** (см. stage_changelog.md, «Фикс graceful shutdown»; от пользователя — отчёт о
продовом симптоме после внедрения lease T-28: «при корректном прерывании процесса через сигнал
завершения не происходит освобождение роботов; при последующем запуске ошибки "robot run held by
another instance, retrying next tick"»).

Причина: `Supervisor.Run` выходит в graceful по отмене контекста (`case <-ctx.Done()`), и отменённый
ctx передавался в `gracefulShutdown`. Все БД-финализации на нём (`RunManager.Finish` — тот самый
`lease_until = NULL`, `MarkStopped`) падали с `context canceled` (ошибки глотались как Warn), а
`Bus.Close` внутри делал `context.WithTimeout` от отменённого родителя — таймер стрелял мгновенно.
Run оставался started/running с живым lease (TTL 120s) → новый инстанс до истечения TTL получал
`ErrLeaseHeld` на `StartRun` (unique_violation 23505, owner-guard индекса).

Решение:
- финализация run/статусов и `Bus.Close` — на `context.WithoutCancel(ctx)`: снимает отмену, СОХРАНЯЯ
  значения (GetTx в store читает транзакцию из значений — `context.Background()` нельзя);
- роботы, не уложившиеся в бюджет Graceful, финализируются `crashed`/`exit_reason=shutdown_timeout`
  (ранее не финализировались вовсе): `FinishRun` сбрасывает `lease_until` в NULL — следующий инстанс
  захватывает робота сразу (шаг 1 `AcquireRun` зачищает NULL/истёкший lease), статус робота не меняется
  (желаемое `running` подхватит рестарт);
- контракты: requirements R3.16, AC-HAPPY.8, proposal §3.3, constraints (инвариант graceful-lease).
---
# Задача 7: роботы после graceful-остановки процесса не возобновляются при перезапуске («запуск завис»)

**Статус: ВЫПОЛНЕНО.** Отчёт пользователя: процесс штатно остановлен сигналом, при повторном запуске
роботы в реестре остались `stopped` (пустой `last_error`, логов сбоя нет), супервизор их не поднял —
процесс жив, метрики доступны, но торговля не идёт («запуск завис»).

Причина (дизайн-конфликт двух намерений):
- `RobotService.EnsureRunning` (seed) намеренно НЕ воскрешает роботов со stop-статусом — защита от
  перезаписи РУЧНОГО стопа из backoffice (`isStopStatus` = stopped/error/pending_stop);
- но `gracefulShutdown` при ЛЮБОЙ остановке процесса (даже штатной по SIGINT/SIGTERM) финализировал
  ВСЕХ роботов в `stopped` (`MarkStopped`) — стирая желаемое `running`.

Итог: каждый штатный перезапуск процесса «выключал» всех роботов, и они не возвращались без ручного
вмешательства в БД.

Решение — ввести отдельный статус **`terminated`** (процессный стоп):
- `gracefulShutdown` переводит робота в `terminated` (`MarkTerminated`), а НЕ в `stopped`;
- `terminated` НЕ входит в `isStopStatus` → при перезапуске рантайма seed (`EnsureRunning`) доходит до
  `CreateOrGetByName`, чей upsert возвращает робота в `running` — желаемое состояние восстанавливается;
- `stopped`/`error`/`pending_stop` (ручной стоп/сбой) по-прежнему НЕ воскрешаются.

Изменения: `store.RobotStatusTerminated` (robot.go), `RobotService.MarkTerminated`, `EnsureRunning`
(terminated не stop, восстанавливается), `RobotState.MarkTerminated` (supervisor интерфейс),
`gracefulShutdown` → `MarkTerminated`. Тесты: `TestIsStopStatus`, БД-тесты восстановления
`terminated`→`running` и не-воскрешения `stopped` (robot_lifecycle_test.go), graceful-тесты
супервизора проверяют `MarkTerminated` вместо `MarkStopped`. Документация: requirements R1-3,
constraints (желаемое состояние + EnsureRunning), proposal (таблица желаемого состояния, state-diagram,
graceful-раздел).
