# stage_changelog — t-22. async-bus

Статус по этапам флоу разработки (`.claude/promts/task_flow.md`).

- [x] Шаг 1. Определён текущий этап реализации
- [x] Шаг 2.1. Формирование документации: 00-proposal-to-requirements (см. `requirements.md`)
- [x] Шаг 2.2. Формирование документации: 01-requirements-to-acceptance-criteria (см. `acceptance_criteria.md`)
- [x] Шаг 2.3. Формирование документации: 02-architect-constraints (см. `constraints.md`)
- [x] Шаг 3. Верификация: 03-verification (см. `verification.md`)
- [x] Шаг 4. Построение плана: 04-task-list (см. `plan.yaml`)
- [x] Шаг 5. Реализация: 05-task-execution (все фазы plan.yaml 1–4, см. checkpoints + ниже)
- [x] Шаг 6. Финальная верификация: 06-final-verification (см. `final-verification.md`)
- [x] Шаг 7. Доработки: 07-fixes-and-updates (см. `fixes-and-updates.md`, `checkpoint-phase-5.md`, ниже)

## Заметки

- Задача выбрана: **t-22. async-bus** (ветка `release/robot-refactoring`).
- В spec/t-22 присутствует только `proposal.md` (двухплоскостной конвейер: P1 пери-ключевые
  партиции для PM, P2 единая серийная точка для Executor; выбран вариант 2 — пери-ключевые
  партиции с chain-гейтингом).
- Нет `requirements`, `acceptance criteria`, `architect constraints` — начинаем с Шага 2.
- Флоу требует остановки после каждого этапа и явного подтверждения пользователя.

## Шаг 2.1 — Analysis (00-proposal-to-requirements) — ВЫПОЛНЕНО (2026-09-03)

Проведён анализ proposal с учётом фактического кода T-23 (`internal/trading_robot/position`):
`PositionBook` + `bookSegment` (per-робот, pending/bySymbol под общим segMu) + `RobotPositionFacade`,
общий `Executor` (A2). Ключевой вывод: вся семантика двухплоскостного конвейера уже заложена на
синхронной шине (V-21); T-22 — перенос доставки на async, а не новый PM.

**Принятые решения заказчика (→ requirements.md):**
- **Гранулярность:** per-робот воркер/очередь; `bookSegment` НЕ разбивается на per-(robotID,symbol)
  партиции (остаётся как есть, Q1).
- **Scope:** только in-memory async-шина; pgqueue — будущая отдельная задача (Q2).
- **PlaceOrder:** в воркере РОБОТА (блокирует лишь свой воркер); единая серийная точка P2
  отклонена (Q3).
- **Chain-gating:** включён по умолчанию (Q4).
- **Decision-freshness:** гейт на воркере (сигнал S(n) диспатчится после ack in-flight); движок не
  ждёт сам, снапшот — фактический (Q5).
- **Цепочка:** вся цепочка (signal → pending+draft → PlaceOrder+persist → применение результата) в
  одной горутине робота; топики execution.request/execution.result как отдельные async-хопы не
  используются (Q6).
- **Backpressure:** bounded-очередь, drop-and-log, издатель не блокируется (Q7).

`requirements.md` создан (17 пунктов: доставка, порядок/freshness, жизненный цикл, backpressure,
эскалация, метрики, судьба синхронной шины, вне-scope).

**Доработка (решение заказчика, 2026-09-03):**
- П.1 анализа decision-freshness (снапшот движка при in-flight): барьер в движке НЕ вводится; кейс
  «на фактическом снапшоте нет открытой позиции» → стратегия НЕ эмитит close (доменное правило
  trading-strategy), откладывает/повторяет на следующих свечах. Отражено в треб. 10 и AC-EDGE.10.
- П.2 chain-gate HOLD vs REJECT: разведены ДВА механизма — гейт на уровне очереди/воркера HOLD
  (следующий сигнал символа не диспатчится до ack in-flight) + pending-reject в сегменте REJECT
  (защита от дублей, инвариант ≤1 открытой). Отражено в треб. 9, AC-HAPPY.9, AC-EDGE.6.
- П.4 drop-and-log: политика по intent — drop open (только метрика/лог) vs drop close (существенная
  потеря → счётчик + накопление эскалирует робота per-робот). Отражено в треб. 13, AC-EDGE.7,
  AC-HAPPY.13, новый AC-ERR.7.
- П.3/п.5 (scope реализации): методы-оркестраторы `onOpenSignal/onCloseSignal` реструктурируются
  (сегмент отдаёт request/draft, воркер размещает, затем применяет результат); `Executor` — общий
  компонент размещения (не подписчик execution.request), critical-признак доходит до фасада владельца
  → constraints.md.
- П.6 метрики: AC-HAPPY.13 расширен (in-flight, HOLD, drops по intent open/close, drop-close счётчик).
- П.7 недостающие тесты: добавлены AC-EDGE.11 (close рядом с open — стратегия повторяет оценку) и
  AC-EDGE.12 (порядок Restore → Start очереди при рестарте).

## Доработка-2 (решения заказчика, 2026-09-03)

- **п.3 мульти-роботы**: async-слой проектируется под мульти-роботов (per-робот очередь/воркер) с
  самого начала, даже при текущем одном роботе на процесс (B1) — треб. 1, constraints.
- **п.4 drop отменён**: backpressure — накопление (HOLD) без потерь; сигналы не дропаются, а
  удерживаются chain-гейтом и обрабатываются в порядке применения; drop-close-эскалация снята →
  треб. 13, AC-EDGE.7, AC-HAPPY.10, AC-HAPPY.13, AC-ERR.7 переписан.
- **п.5 атрибуция Critical**: разделяемый Executor возвращает воркеру исход с `Critical`; воркер
  робота эскалирует только своего робота через фасад владельца; broadcast/`hasPending` для атрибуции
  не нужны, остаётся RequestID-корреляция применения → треб. 14, AC-ERR.7, constraints.
- **п.6 метрики**: треб. 15 и AC-HAPPY.13 — глубина очереди, латентность воркера, in-flight, HOLD,
  применённые; без drop-счётчиков.
- **п.7**: AC-EDGE.11/AC-EDGE.12 добавлены; некорректные при новых решениях пункты исправлены
  (EDGE.7/HAPPY.10/HAPPY.13/ERR.7).

## Доработка-3 (решения заказчика, 2026-09-03)

- **п.1**: `proposal.md` переписан в соответствии с финальными решениями (per-робот, PlaceOrder в
  воркере, накопление без дропов, атрибуция Critical в воркере, мульти-роботы; прежний двухплоскостной
  конвейер уточнён).
- **п.2 (graceful-drain)**: треб. 12, AC-HAPPY.12, AC-EDGE.12, constraints — последовательность
  остановки в main.go обязана встроить `Close(drain)` воркера ДО финализации (синхронный барьер
  errCh больше не гарантирует доигранную in-flight).
- **п.3**: ограничение «робот торгует 1 символом» (head-of-line приемлем) → proposal, треб. 20,
  constraints.
- **п.4**: метрика размера очереди (gauge) обязательна; cap/эскалация по размеру НЕ вводятся →
  треб. 15, AC-HAPPY.13, proposal.
- **п.5**: казус стратегии «сброс состояния после publish, а не после подтверждения open» отмечен как
  ОТЛОЖЕННАЯ задача (TBD) → proposal «Отложенные работы», треб. 22.
- **п.6**: chain-gate сохраняется явно как задел под pgqueue (in-flight lease) → треб. 21, constraints.
- **п.7**: дизайн роутинга/владелец воркера — выбран ВАРИАНТ A: контракты Publish/Topic и события не
  меняются; Router внутри async-слоя роутит signal по RobotID в очередь робота; владелец очереди/воркера
  — робот-facade (Start/Stop вместо подписок), эскалация через onFatal; execution.request/result как
  value-objects. → constraints (Структура/Компоненты).

## Шаг 3 — Верификация (03-verification) — ВЫПОЛНЕНО (2026-09-03)

Создан `verification.md`: 0 блокеров, 2 важных и 2 минорных находки; статус сначала ТРЕБУЕТ ДОРАБОТКИ.
Сверка с кодом T-23 (bookSegment.onOpenSignal/onCloseSignal/applyOpenResult/applyCloseResult/hasPending;
Executor — подписчик execution.request; main.go:196-201 — errCh-барьер синхронной доставки).

Найденные расхождения устранены (решение «Исправить и продолжить»):
- **ВАЖНАЯ**: устаревшие ссылки на drop в `constraints.md` (метрики/drop-and-log) — противоречили
  отмене дропов (накопление HOLD). Исправлено: метрики — глубина/in-flight/HOLD/применённые без
  drop-счётчиков; тест — накопление HOLD вместо drop-and-log.
- **ВАЖНАЯ**: треб. 13 ссылался на «(треб. 19)» при обосновании темпа сигналов (треб. 19 — вне-scope).
  Исправлено: указан темп сигналов движка/стратегии (≤1 на свечу).
- **МИНОР**: дублирующий заголовок «### Компоненты» в constraints (строки 44/52) — разведён
  (роутер и контракты / владелец воркера и эскалация).
- **МИНОР**: совмещение FIFO-воркера и пер-символьного HOLD — зафиксировано как руководство к impl
  (правки не требует; при 1 символе на робота механизмы совпадают).

Статус: **ГОТОВО К РЕАЛИЗАЦИИ**. Следующий этап — Шаг 4 (построение плана, 04-task-list → plan.yaml).

## Шаг 4 — Построение плана (04-task-list) — ВЫПОЛНЕНО (2026-09-03)

Создан `plan.yaml`: **8 фаз, 18 задач, все 33 AC покрыты** (AC-HAPPY.1–14, AC-EDGE.1–12, AC-ERR.1–7 —
пропусков нет), лимиты соблюдены (≤10 фаз, ≤7 задач/фазу), каждая фаза с checkpoint.

Декомпозиция (инфраструктура → бизнес-логика → композиция → метрики → интеграция):
- **phase-1** — async-ядро (`internal/events/async_bus.go`): роутер по RobotID, очередь/воркер на робота,
  chain-gate (HOLD без потерь), Close/drain.
- **phase-2** — реструктуризация сегмента под воркерную модель (onOpenSignal/onCloseSignal отдают
  request/draft; применение результата в воркере; цепочка Signal→PM→PlaceOrder→Result в одной горутине).
- **phase-3** — Executor как разделяемый inline-компонент (идемпотентность по RequestID, возврат Critical
  без топика-результата).
- **phase-4** — фасад владеет воркером/очередью + эскалация per-робот (Start/Stop вместо подписок,
  SetFatalHandler, задержка Restore→Start).
- **phase-5** — движок: асинхронная публикация signal без барьера + decision-freshness (доменное правило
  стратегии, инвалидный close не эмитится).
- **phase-6** — main.go: композиция async-шины + Close(drain) воркеров ДО RunManager.Finish.
- **phase-7** — метрики async-слоя в /metrics с robotID-лейблом (без drop-счётчиков).
- **phase-8** — интеграционные тесты (реальная БД) open/close, сбои, shutdown; независимость роботов +
  regression position.updated no-op.

Следующий этап — Шаг 5 (реализация, 05-task-execution).

## Шаг 5 — Реализация (05-task-execution) — phase-1 DONE (2026-09-03)

**phase-1 (async-ядро) выполнена:** `internal/events/async_bus.go` + `async_bus_test.go`. 13 тестов PASS,
в т.ч. `-race`; `go build`/`go vet`/`gofmt` чисто. Контракты Publish/Topic/события не менялись; в
движок/фасад не встраивалось (фазы 4–6). See `checkpoint_phase-1.yaml`.

- t-1.1 роутер по RobotID (AC-HAPPY.1/2, AC-EDGE.1/2)
- t-1.2 воркер + Start/Stop (AC-HAPPY.11)
- t-1.3 chain-gate HOLD + накопление без потерь (AC-HAPPY.9/10, AC-EDGE.6/7)
- t-1.4 Close(ctx,timeout) drain + таймаут (AC-HAPPY.12, AC-ERR.6)

**Доработка (заказчик): критическая эскалация ошибки цепочки до pgqueue.**
Так как цепочка Signal→PM→PlaceOrder→применение стала асинхронной, любая ошибка в ней означает потерю
in-flight состояния (draft/pending/заявка/порядок). Пока нет pgqueue — эскалация КРИТИЧЕСКАЯ:
- воркер по error от обработчика зовёт onFatal владельца (per-робот) и прекращает обработку сигналов робота
  (log-and-continue запрещён);
- бизнес-исходы (AC-ERR.1, in_flight/duplicate_open/no_position) ошибками цепочки НЕ являются.
Отражено: треб. 23, AC-ERR.8, constraints (Компоненты), RegisterRobot(onFatal) + тест
`TestAsyncBus_ChainError_EscalatesCritical_AndStopsWorker`.

Следующая — phase-2 (реструктуризация сегмента под воркерную модель).

## Шаг 5 — Реализация (05-task-execution) — phase-2 DONE (2026-09-03)

**phase-2 (атомарная async-перестройка торгового пути) выполнена** по решению заказчика (все связанные
задачи сведены в одну phase-2). Цепочка робота теперь исполняется ВОРКЕРОМ робота в его горутине
(сегмент → Executor inline → применение результата); публичных хопов execution.request/execution.result
больше нет; Executor перестал быть подписчиком шины.

- **task-2.1 сегмент отдаёт request/draft, без Publish (book.go):**
  `HandleStrategySignal`/`onOpenSignal`/`onCloseSignal` возвращают `(*ExecutionRequest, SignalOutcome, error)`
  — готовый request для воркера (AC-HAPPY.3/7, AC-EDGE.3/4); гейты pending/duplicate_open/open_pending,
  валидация PositionID (N5), CreatePosition(draft) (AC-ERR.2) сохранены; `PositionBook` перестал держать шину
  (`NewPositionBook(positions, localOrders, orders, logger)`); из shared.go удалён мёртвый `bus`-интерфейс.
- **task-2.2 Executor inline + Critical (executor.go):**
  Executor — не подписчик execution.request; публичный `Place(ctx, req) (*ExecutionResult, error)` вызывается
  воркером: seen-идемпотентность по RequestID (AC-RACE.1), персист заявки (12b/12f), возврат value-object:
  success / отказ брокера (Success:false, AC-ERR.1) / КРИТИЧЕСКИЙ персист размещённого ордера
  (Success:false, Critical:true, AC-ERR.3/7); дубль → (nil,nil). Публикации ExecutionResult нет.
- **task-2.3 воркер-цепочка в одной горутине (facade.onStrategySignal):**
  вся цепочка в воркере робота (сегмент→executor→apply); порядок S1→e1→S2→e2 гарантируется горутиной
  (AC-HAPPY.5/6); PlaceOrder блокирует только свой воркер (AC-HAPPY.4); настоящий сбой → error →
  AsyncBus эскалирует критически (AC-ERR.8); бизнес-исходы — НЕ ошибки (AC-ERR.1).
- **task-2.4 фасад владеет воркером + эскалация per-робот (facade.go):**
  `NewRobotPositionFacade(book, workerBus, orderExecutor, robotID, accountID, logger)`; Start регистрирует
  robotID в AsyncBus (chain-хендлер + onFatal), Stop — UnregisterRobot (AC-EDGE.12); GetPosition работает
  после Stop (AC-EDGE.5); Critical от Executor → ошибка цепочки → стоп ТОЛЬКО своего робота (AC-ERR.6/7,
  треб. 23); канон фектов книги не менялся.
- **task-2.5 движок/стратегия: публикация в AsyncBus без барьера:**
  стратегия получает asyncBus и публикует StrategySignal без барьера (движок не ждёт применения);
  decision-freshness — доменное правило стратегии (закрытие только при открытой позиции), не менялось.
- **task-2.6 main.go: композиция async-шины + Close(drain) до Finish:**
  `asyncBus := events.NewAsyncBus(ctx, logger)`; Executor создаётся до фасада (A2, общий на процесс);
  фасад получает asyncBus+exec; стратегия публикует в asyncBus; на graceful shutdown —
  `asyncBus.Close(ctx, GracefulShutdownTimeout)` (drain воркеров, доигрывание in-flight, по timeout —
  восстановимый выход AC-ERR.6) ДО `RunManager.Finish/MarkStopped`; порядок Restore→Start (AC-EDGE.12).

**Тесты обновлены под воркерную модель** (executor_test, book_test, facade_test, bench): Executor тестируется
через inline `Place`; фасад — через публикацию в AsyncBus с Eventually-ожиданием применённой позиции +
фейк orderExecutor (success/reject/critical/fail); добавлены асинхронные per-робот тесты эскалации
(ChainError/CriticalEscalationPerRobot). `go test -race ./internal/trading_robot/... ./internal/events/` —
PASS. `go build ./cmd/trading_robot ./internal/events/... ./internal/trading_robot/...`, `go vet`, `gofmt` — чисто.

Следующая — phase-3 (метрики async-слоя с robotID-лейблом).

## Шаг 5 — Реализация — phase-3 и phase-4 DONE (2026-09-03)

**phase-3 (метрики async-слоя) выполнена:** async-метрики доставки в /metrics с robotID-лейблом.
- `internal/events/async_bus.go`: узкий интерфейс `asyncMetrics` (no-op по умолчанию) + `SetAsyncMetrics` +
  провязка в enqueue (глубина очереди gauge) и run() (in-flight/HOLD gauge, applied counter, латентность
  histogram). Drop-счётчиков нет (дропы отменены, треб. 13/15).
- `internal/monitoring/metrics.go`: `TradingRecorder` реализует asyncMetrics → async_robot_queue_depth/
  in_flight/hold/applied_total/worker_duration_seconds [robot].
- `cmd/trading_robot/main.go`: `asyncBus.SetAsyncMetrics(rec)` (до RegisterRobot).
- unit-тест экспонирования с robotID-лейблом (`TestTradingRecorder_AsyncMetrics_RobotIDLabel`).

**phase-4 (интеграционные тесты + regression) выполнена:**
- `internal/trading_robot/position/async_worker_integration_test.go` — полный торговый путь на async-воркере
  (AsyncBus + фасад + Executor inline + фейки store), без живой БД:
  - open→close через воркер в порядке S1→e1→S2→e2 (AC-HAPPY.6/7);
  - отказ размещения → draft→failed, робот жив (AC-ERR.1);
  - сбой CreatePosition → критическая эскалация (AC-ERR.2);
  - критический персист размещённого ордера → эскалация и стоп робота (AC-ERR.3/7);
  - graceful shutdown: Close дренирует in-flight до возврата (AC-HAPPY.12/AC-ERR.6).
  Вариант с реальным PostgreSQL — за загрузкой TEST_DATABASE_URL (репо-конвенция).
- `internal/events/async_bus_test.go` — regression: position.updated (не StrategySignal) — no-op (треб. 1/A2);
  `TestAsyncBus_Close_DrainsWorkerChain` — Close доигрывает все накопленные сигналы до возврата, публикация
  после Close — ошибка.
- независимость роботов — TestFacade_ConcurrentTwoRobots / TestAsyncBus_Routing_IsolatedPerRobot (phase-2).

`go test -race ./internal/events/... ./internal/monitoring/... ./internal/trading_robot/...` — PASS;
`go build ./cmd/trading_robot ./internal/events/... ./internal/monitoring/... ./internal/trading_robot/...`,
`go vet`, `gofmt` — чисто.

## Шаг 6 — Финальная верификация (06-final-verification) — ВЫПОЛНЕНО (2026-09-03)

Создан `final-verification.md`. Верификация кода против proposal/requirements/acceptance_criteria/
constraints: **0 блокеров, 0 важных находок, 3 минорных** (M1 — устаревший комментарий bus в
universal_classic.go:32; M2 — RobotQueueDepth gauge не декрементируется на dequeue; M3 — легаси
InMemoryBus остаётся аддитивно). Все 33 AC покрыты тестами; `go build` + `go test -race` — PASS.

Следующий этап — Шаг 7 (доработки, 07-fixes-and-updates).

## Шаг 7 — Доработки (07-fixes-and-updates) — ВЫПОЛНЕНО (2026-09-03)

Создан `fixes-and-updates.md` (задачи по минорам final-verification). Добавлена **phase-5** в
`plan.yaml` (task-5.1 M1, task-5.2 M2; M3 — отклонено). Requirements/AC не менялись (M1 — комментарий,
M2 — подстройка метрики под уже заданный AC-HAPPY.13).

- **task-5.1 (M1) DONE**: комментарий узкого `bus` в universal_classic.go:32 уточнён (AsyncBus в живом
  роботе, InMemoryBus — в бектесте).
- **task-5.2 (M2) DONE**: gauge `async_robot_queue_depth` декрементируется на dequeue (popNext) и
  сбрасывается в 0 на завершении воркера (run-defers); тест
  `TestAsyncBus_QueueDepthGauge_TracksDequeueAndDrain`.
- **task-5.3 (M3) ОТКЛОНЕНО**: `InMemoryBus` нужен бектест-харнессу `cmd/strategy_comparison_tests`;
  удаление сломало бы его.

Checkpoint: `checkpoint-phase-5.md`. `go test -race` affected-пакетов — PASS (в т.ч. новый тест),
`go build`/`go vet`/`gofmt` T-22-пакетов — чисто. Флоу t-22 пройден (Шаги 1–7).
