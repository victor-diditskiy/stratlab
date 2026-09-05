# Stage Changelog — T-23: Общий PositionManager (PM)

Текущий этап и прогресс по флоу разработки (см. `.claude/promts/task_flow.md`).

## Этапы

| # | Этап | Статус | Комментарий |
|---|------|--------|-------------|
| 1 | Определение задачи / выбор | ✅ done | Выбрана задача t-23; proposal.md прочитан |
| 2.1 | Документация: proposal → requirements (00) | ⏳ | |
| 2.2 | Документация: requirements → acceptance criteria (01) | ✅ done | `acceptance_criteria.md` создан (AC-HAPPY.1–8, AC-EDGE.1–9, AC-ERR.1–5) |
| 2.3 | Документация: architectural constraints (02) | ✅ done | `constraints.md` создан (дельта к skills) |
| 2.1м | Документация: proposal → requirements (00) | ✅ done | `requirements.md` создан; 4 уточнения (Q1–Q4) |
| 3 | Верификация (03) | ✅ done | status «ГОТОВО К РЕАЛИЗАЦИИ» (`verification.md`). По решению: AC-ERR.7→AC-ERR.6; рестарт при живых других ОТЛОЖЕН в T-24 (объектный контракт остаётся); fail-fast → `New` возвращает `(*Engine, error)`. Все 6 минорных закрыты (перенумерация M-блока 26–31→32–37 и др.) |
| 4 | План: task-list (04) | ✅ done | `plan.yaml` создан: 7 фаз, 14 задач, 3 контрольных точки. Порядок: события → метрики → ядро PositionBook → фасад → Executor → движок → main |
| 5 | Реализация (05) | ✅ все фазы 1–7 | phase-1 «События» ✅ (events/types.go; checkpoint_phase-1.yaml). phase-2 «Метрики» ✅ (SignalRejected(robotID,symbol,reason); checkpoint_phase-2.yaml). phase-3 «Ядро PositionBook» ✅ (book.go+book_recovery.go+book_test.go, 21 тест; N3/N4/N5; checkpoint_phase-3.yaml). phase-4 «Фасад RobotPositionFacade» ✅ (facade.go+facade_test.go, 9 тестов; K1/K2/AC-ERR.6; checkpoint_phase-4.yaml). phase-5 «Общий Executor: вынос эскалации + Critical» ✅ (executor.go: убраны onFatal/fatalOnce/SetFatalHandler/escalate, крит. сбой персиста → ExecutionResult{Critical:true}; подавление Subscribe убрано — NewExecutor возвращает (*Executor,error), facade.Start/ensureSubscribed возвращают error; main.go: WireFatal(ex) убран; checkpoint_phase-5.yaml). phase-6 «Движок: New возвращает error, fail-fast» ✅ (engine.New → (*engine,error), fail-fast при не-fatalHandlerSetter AC-ERR.3; WireFatal удалён; engine_test актуализирован + fail-fast тест + исправлен sym-беспорядок GetTickerFromSymbol; checkpoint_phase-6.yaml). phase-7 «Композиция main + N1 + редукция manager» ✅ (main.go: PositionBook+фасад+общий Executor, движку фасад M3; universal_classic: NewFuturesUniversalClassic(...,robotID,runID,logger), PositionID на close N5; менedжер manager.go/manager_test.go УДАЛЁН, общие декларации → shared.go, общие фейки → helpers_test.go, bench мигрирован на book+facade; checkpoint_phase-7.yaml) |
| 6 | Доработки / fixes (06) |  ✅ done | |

## Артефакты задачи

- [x] `proposal.md` — концепт (обновлён 2026-09-02): **выбрано решение B — PositionBook + per-robot фасады**
- [x] `requirements.md` — Шаг 2.1 (✅ 2026-09-02)
- [x] `acceptance_criteria.md` — Шаг 2.2 (✅ 2026-09-02)
- [x] `constraints.md` — Шаг 2.3 (✅ 2026-09-02)

## Закрытые неясности/граничные случаи (при прорабоке Шаг 2.1)

- Q5: подписки на общую шину регистрирует **каждый фасад**, фильтрует «свои» события
  (signal по robotID, result по requestID), затем зовёт ядро. Ядро без параметризации robotID
  в интерфейсе (сегмент держит фасад).
- Треб. 14–18 (конкурентность): несколько горутин-движков на одной шине; внутрироботный порядок
  из V-21, межроботный не требуется; сегментные локи реально защищают память; started-гейт
  per-робот; рестарт робота → сегмент переживает, повторный Restore; конфликт символа — per-сегмент.
- Orchestration рестарта одного робота при живых других — вынесена в T-24 (треб. 21).

## Закрытые пункты повторного анализа (A/B, 2026-09-02)

- **A1** robotID — из БД (EnsureRunning), не из YAML; стратегия узнаёт после саморегистрации.
- **A2** Executor — общий на процесс; per-robot аспекты (started/fatal/seen) доразвести, отметить кодома.
- **A3+B4** инвариант v1: ≤1 открыта на (robotID,symbol); doors-счётчик и bySymbol-срез — задел на
  мульти-позиции (комментарий в кодо); GetPosition одинарный на инварианте.
- **B1** список роботов — задел; сейчас робот хардкодом один на процесс (комментарий в main).
- **B2** Unsubscribe фасада от шины при остановке — добавить (задел мульти-робота, комментарий).
- **B3** V-21 multi-delivery каждому фасаду — оставлено; изменят при асинхронной шине (комментарий).
- **B4** объяснён по запросу (инвариант + межроботный bySymbol), зафиксирован в треб. 2.
- **B5** accountID — один на процесс (константа Restore); мульти-аккаунт — будущий задел (комментарий).
- **B6** порядок Restore vs движков при мульти-роботе — отложено на будущее (при одном роботе Restore до Run).
- **C1** распределение PnL/комиссии на неттинговом счёте — отложено (не считаем, треб. 24).
- **C2** тег robotID в metricsRecorder — добавить сразу в T-23 (треб. 11).
- **C3** GetPosition продолжает работать после Stop (вариант A, треб. 21).
- **C4** дублирующий символ между роботами — не валидируем (треб. 22).

## Закрытые пункты прохода №3 (N, 2026-09-02)

- **N1** robotID/runID прокидываются в стратегию через конструктор (треб. 6/12).
- **N2** фасад реализует positionManager + fatalHandlerSetter движка (явно, треб. 9).
- **N3** восстановление пишет в канон книги byPos/bySymbol, не в open[symbol] (треб. 4).
- **N4** side из метки заявки не используется → исправить (использовать как сверку или задокументировать) (треб. 4).
- **N5** StrategySignal.PositionID на IntentClose + валидация в фасаде/ядре (треб. 6).

## Закрытые пункты прохода №4 (M, 2026-09-02)

- **M1** RobotID/PositionID ломают тесты+издателя — отметить в плане/области изменений (треб. 32).
- **M2** расширение prometheus-лейблов (symbol→robotID+symbol) — отложено на потом (треб. 33).
- **M3** движку передаётся фасад, не ядро — отмечено явно (треб. 34).
- **M4** активация/метрики общего Executor — пока процессные, пересматривается позже (треб. 35).
- **M5** robotID-facade передаёт robotID как значение-лейбл; рекордер один на процесс (треб. 36).
- **M6** engine.go: fail-fast, если фасад не реализует fatalHandlerSetter (треб. 37).

## Закрытые пункты прохода №5 (K, 2026-09-02)

- **K1** эскалация УБРАНА из общего Executor: onFatal/fatalOnce/SetFatalHandler/escalate →
  Executor возвращает ExecutionResult с признаком `Critical`; критическую остановку выполняет фасад
  per-робот; `WireFatal(ex)` убран (треб. 12/6, AC-ERR.6).
- **K2** AC-ERR.6 добавлен и приведён в соответствие с K1: критический сбой персиста →
  `ExecutionResult{Success:false, Critical:true}` → фасад робота A эскалирует, B не затронут.
- **K3** AC-EDGE.10 добавлен: восстановление draft из ЛОКАЛЬНОЙ заявки без обращения к брокеру
  (tryRestoreFromLocalOrder, 26a-viii; side-сверка).
- **K4** AC-EDGE.12 добавлен: side из метки заявки используется при восстановлении (N4).
- **K5** AC-EDGE.11 добавлен: пустой/чужой StrategySignal.RobotID игнорируется всеми фасадами.
- **K6** треб. 6 расширен: position.ID доступен стратегии через HandleCandle; publishSignal расширяется
  параметром позиции для заполнения PositionID на close.
- **K10** отложено с комментарием: AC на «сигналы до Start» не требуется (V-13 сохранён из T-21),
  пометить комментарием (треб. 26).
- K7–K9 — валидации (подтверждено корректно).
- [ ] `constraints.md` — Шаг 2.3
- [x] `verification.md` — Шаг 3 (2026-09-03, статус ТРЕБУЕТ ДОРАБОТКИ)
- [x] `plan.yaml` — Шаг 4 (2026-09-03)

## Принятое решение (2026-09-02)

**Вариант B: PositionBook (ядро) + RobotPositionFacade (per-robot).**
- Ядро `PositionBook` владеет фактами: позиции (`byPos` по positionID + `bySymbol` индекс),
  корреляция (`pending` по requestID в сегменте робота), гейты (`doors (robotID,symbol)`).
  Сегменты по robotID со шрадированными локами. Robot-agnostic.
- Фасад `RobotPositionFacade` per-робот владеет активностью: `started`/Start/Stop, `runID`,
  `onFatal`/escalate, metrics, `Restore`. `GetPosition(symbol)` — сигнатура не меняется.

**Исключено (по решению заказчика):** поддержка разных `accountID` (мульти-счёт) — вне scope;
контракт «один робот → один счёт», accountID только в Restore.

## Заметки

- Proposal ссылается на T-22 (async-bus) как цель запуска нескольких роботов.
- robotID приходит внутри данных/API (`StrategySignal` — добавить `RobotID`; в `ExecutionRequest` уже есть).
- vs ранний черновик «один общий PM, всё внутри»: централизация книг сохранена, per-robot
  жизненный цикл (started/run/fatal/restore/metrics) вынесен в фасад, контенция лока — по сегментам.
- Плюс/минус и сравнение вариантов зафиксированы в диалоге (общий PM vs PositionBook+фасады).
