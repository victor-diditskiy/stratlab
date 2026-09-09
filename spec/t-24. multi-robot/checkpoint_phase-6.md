# Checkpoint — Phase 6: Доработки по final-verification (Findings 1–6)
Задача: T-24. multi-robot (Вариант C)
Дата: 2026-09-09
Статус: ✅ ВЫПОЛНЕНО (Fixings 1/2/3 кодом, 4/5/6 документами — по одобренному объёму)

## Объём (одобрен пользователем, Шаг 7)
- F1: BizStop-эмиттинг в движке — РЕАЛИЗОВАТЬ (task-6.1).
- F2: HealthSnapshot — РЕАЛИЗОВАТЬ (task-6.2).
- F3: дедуп addOpen — РЕАЛИЗОВАТЬ (task-6.3).
- F4 (MIC-сверка dispatchBar) — ОТЛОЖИТЬ: в `store.PriceCandle` нет board/MIC, честная сверка
  невозможна без изменения типа (t-25-слой); AC-HAPPY.4 помечен отложенным.
- F5 (Задачи 2 и 4 fixes-and-updates) — только доки: пометить осознанно отложенными (бэклог t-26).
- F6 (мелкие расхождения доков) — только доки.

## Прогресс по задачам
- task-6.1 (BizStop emit, AC-ERR.2/EDGE.6/HAPPY.10) — ✅ сделано.
- task-6.2 (HealthSnapshot, AC-HAPPY.12) — ✅ сделано.
- task-6.3 (дедуп addOpen, AC-EDGE.16) — ✅ сделано.
- task-6.4 (синхронизация доков F4/F5/F6) — ✅ сделано.

## Изменения

### task-6.1 — BizStop-эмиттинг (F1)
- **`internal/trading_robot/engine/engine.go`:** обе last-day ветки `run` (без позиции; CRITICAL с
  открытой позицией после 10:00) вместо голого `return` вызывают `sendBizStop(symbol)` → типизированная
  `&BizStop{Symbol}` в errChan ДО close. Новый метод `sendBizStop` идёт через общий `escalateOnce`:
  гонка с параллельным escalate-крашом (эскалация фасада в той же свече) не даёт второго send на
  unbuffered errChan — побеждает первый (краш приоритетнее бизнес-стопа), читатель получает ровно одно
  значение. Классификация супервизора (`errors.As(&BizStop)` → ReasonLastDay → MarkStopped без
  рестарта) теперь достижима end-to-end.
- **`internal/trading_robot/engine/engine_test.go`:** `TestEngine_Run_LastDayOfAppeal_NoPosition_Stops`
  и `TestEngine_Run_LastDayOfAppeal_OpenPosition_After10_Stops` переведены с `waitErrCloseClean`
  (пустой close) на новый хелпер `waitBizStop` (значение `errors.As(&BizStop)` ДО close + затем close).
  Хелпер `waitErrCloseClean` удалён (больше не используется).

### task-6.2 — HealthSnapshot (F2)
- **`internal/trading_robot/engine/engine.go`:** интерфейс `Engine` расширен `HealthSnapshot() HealthInfo`
  (задел t-26 наблюдаемости, R6.28/AC-HAPPY.12). `HealthInfo{LastProcessedAt, LoopAlive, ErrChOpen,
  ContextDone}` — факты владельца на атомиках, без блокировок:
  - `lastProcessedNano` (unix-nano последней обработанной свечи, 0 = прогрев) — пишется в цикле решений
    после dedupe-гейта;
  - `loopAlive` — сброс в defer горутины `run`;
  - `errChOpen` — ставится в `Run`, сбрасывается defer'ом `run` ДО `close(e.errChan)` (атомик-упорядочивание
    для читателя снимка из другой горутины);
  - `runCtx` (`atomic.Pointer[context.Context]`) — контекст последнего `Run`, `ContextDone = ctx.Err() != nil`
    (атомик вместо прямого поля — нет data race между caller-горутиной Run и читателями снимка).
- **Тесты:** `TestEngine_HealthSnapshot` — до Run (нулевые факты), после Run (LoopAlive/ErrChOpen),
  после свечи (LastProcessedAt заполнен), после cancel (ContextDone=true, LoopAlive=false, ErrChOpen=false).
- **`internal/trading_robot/supervisor/runner_test.go`:** `fakeEngine` дополнен `HealthSnapshot()`
  (compile-time соответствие интерфейсу).

### task-6.3 — дедуп addOpen (F3)
- **`internal/trading_robot/position/book.go`:** `bookSegment.addOpen` получил гейт
  `if _, ok := s.byPos[p.ID]; ok { return }` — повторный Restore того же снимка (рестарт робота в
  переживающий сегмент, AC-EDGE.16) идемпотентен: byPos не перезаписывается, bySymbol[symbol] не
  задваивается. Остальное поведение (снятие pendingPos) без изменений — на дедуп-выходе pending
  не трогаем (позиция уже в каноне).
- **Тест:** `TestBook_RestoreTwice_Idempotent` — два Restore одного снимка → ровно одна позиция в
  bySymbol и byPos, GetPosition возвращает ту же позицию.

### task-6.4 — синхронизация доков (F4/F5/F6)
- **`spec/t-24. multi-robot/fixes-and-updates.md`:** Задача 2 (in-flight при критической ошибке воркера)
  и Задача 4 (stuck-sweep) помечены **ОТЛОЖЕНО** с указанием объёма (краткосрочно errored-без-рестарта +
  сверка с брокером; стратегически pgqueue/outbox; stuck-sweep в reconcile) — не потеряны, бэклог t-26.
- **`spec/t-24. multi-robot/proposal.md`:** §3.2 — фактическое расположение Runner
  (`internal/trading_robot/supervisor/runner.go`, пакет один) вместо `runner/`; §3.3 — наблюдатель
  фактически на `Done()` (`RobotTermination` с reason), `Errors()` — совместимая поверхность errCh;
  таблица слоёв ошибок и «Ответственность Runner/Supervisor» актуализированы под факт кода
  (наблюдение errCh в Runner → Done() → супервизор); BizStop-ветка помечена реализованной (фаза 6).
- **`internal/trading_robot/supervisor/supervisor.go`:** опечатка в комментарии «теasedown» → «teardown».
- **`spec/t-24. multi-robot/acceptance_criteria.md` / `requirements.md`:** AC-EDGE.6, AC-ERR.2,
  AC-EDGE.16, AC-HAPPY.12 — помечены реализованными (фаза 6); AC-HAPPY.4 (MIC-сверка) — отложена
  (нет board в `store.PriceCandle`, t-25-слой); R5.22, R6.28 — актуализированы.

## Осознанно отложенные (не в этом заходе)
> Все перенесены в `spec/upcoming_backlog.md` (пункты 1–7 из t-24).
- **F4 (AC-HAPPY.4 MIC-сверка dispatchBar):** сверка Ticker+SecurityBoard невозможна — `store.PriceCandle`
  не несёт board/MIC. Перенос в t-25/t-26 (заодно вопрос обогащения свечи площадкой).
- **Задача 2 fixes-and-updates (in-flight):** бэклог t-26 (pgqueue/outbox — стратегически; errored-без-рестарта
  — краткосрочно).
- **Задача 4 fixes-and-updates (stuck-sweep):** бэклог t-26.

## Верификация соответствия
- requirements.md: R5.22 (движок шлёт типизированный BizStop в обеих last-day ветках) — выполнено;
  R6.28 (интерфейс HealthSnapshot как задел t-26) — выполнено.
- acceptance_criteria.md: AC-ERR.2/AC-EDGE.6 (end-to-end last_day, exit_reason `last_day` в robot_runs
  через супервизорную половину + генерирующую) — закрыто; AC-EDGE.16 (идемпотентный Restore) — закрыто;
  AC-HAPPY.12 (интерфейс снимка) — закрыто.
- constraints.md: пункты «ОБЯЗАН» (engine BizStop, engine HealthSnapshot, book addOpen дедуп) — закрыты;
  пункт realtime_provider (MIC-сверка) — осознанно отложен с правкой AC.

## Проверка (команды)
- go build ./internal/trading_robot/engine/ ./internal/trading_robot/position/ → OK.
- go vet по scope (trading_robot/..., events, monitoring, config, di, price/provider, cmd/trading_robot) → чисто.
- go test -race -count=1 (scope: trading_robot/... incl. engine/supervisor/position/executor,
  events, monitoring, config, di, price/provider) → все ok (engine 2.37s, supervisor 3.37s, position 2.98s).
- Примечание: go build ./... падает в предсуществующих, не связанных с t-24 местах
  (cmd/app/feature_importance/wlattner — сломан в HEAD; cmd/app/trading_system/fund_index — untracked) — вне scope.

## Критерии checkpoint (из plan.yaml, phase-6)
- [x] BizStop достижим end-to-end: движок эмиттит, супервизорная половина уже была (тесты
      TestRunner_BizStopTermination / TestSupervisor_LastDay_NoRestart + новые LastDay-тесты движка).
- [x] HealthSnapshot реализован и покрыт тестом; снимок читается без блокировок (атомики).
- [x] addOpen идемпотентен по positionID (тест RestoreTwice).
- [x] Доки синхронизированы: fixes-and-updates (Задачи 2/4 — ОТЛОЖЕНО), proposal (пути, Done(),
      BizStop-статусы), AC/requirements (реализовано/отложено).

## Следующий шаг
СТОП (требование 07-fixes-and-updates.md, п.5) → запрос подтверждения → этап «Приёмка»
(Шаг 7, п.6): скилы по задачам, сверка требований/AC/кодстайла, финальный прогон тестов.
