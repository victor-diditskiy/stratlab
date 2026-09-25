# Stage changelog: t-32 (position-manager-refactoring)

Статусы этапов флоу (task_flow.md):
- [x] Шаг 1 — выбрана задача t-32, создан stage_changelog.md
- [x] Шаг 2.1 — proposal → requirements.md (4 уточнения + повторный анализ полноты: size close из открывающей заявки — не персист самовычисленного; cleanup при отказе размера; reconciled без held-позиций; гейт закрыт/открыт (терминология); реплей + сверка заявок независимо от их даты; асимметрия исполнения: opening→open при settled fill>0 (частично открытая закрываема), closing→closed только при полном fill закрытия (OrderStreamHandler); ADR single-author (заскоуплен на fill-подтверждаемые open/closed; worker — rejection-переходы failed/revert); pending снимается при принятом-не-открытом; restore settled-partial→open; хранение fill-объёма в каноне для размера закрытия; остаток после частичного закрытия; раздел Тестирование)
- [x] Шаг 2.1 — третий проход (сверка с исходным кодом): (a) источник размера закрытия — статус ОРДЕРА брокера, НЕ `ExecutionResult.FilledQuantity` (Place синхронный, fill=0, `FinamPosition` без колонки объёма) — скорректированы req 5 и Зафиксированные решения; (b) окно `opening`: закрытие по `opening` → `no_position` (штатно по `open`), `opening→closing` не вводится — добавлено в req 18 + тест; (c) остаток после частичного закрытия — фиксируется решение: в `finam_orders` колонка `filled` (fill открывающей и закрывающих); размер закрытия = filled открывающей, остаток = filled(open)−Σfilled(close), восстанавливается из заявок при рестарте (не на позиции)
- [x] Шаг 2.2 — requirements → acceptance_criteria.md (формат КОГДА/ТОГДА/ДОЛЖЕН; домейн-префиксы RISK/OPEN/RESTORE/STREAM/CLOSE; happy+edge+err; close-size через `filled`; окно opening → no_position; single-author граница)
- [x] Шаг 2.3 — architect → constraints.md (дельта к skills; single-author, reconciled-гейт блокирует open И close; переиспользование `filled_quantity` (уже есть) как write-through, НЕ новая колонка; `opening` без DDL + data-миграция pending→opening; no per-(robot,symbol) партиции; segMu короткая)
- [x] Сверка source vs proposal/requirements/AC/constraints: (a) AC-дыра — закрытие принято → остаётся closing + pending снят (текущий applyCloseResult на success вызывает ClosePosition book.go:436 — при single-author обязан меняться) → добавлен AC-HAPPY-OPEN.5; (b) `ExecutionRequest.Size`=int vs risk/filled= int64 → явное приведение (constraints); (c) proposal §2.6 «задел» → решён (single-author). Подтверждено: NewPositionBook ≈14 вызовов; StrategySignal.Size только в universal_classic:356; pending-путь только restore
- [x] Шаг 3 — верификация → verification.md: ГОТОВО К РЕАЛИЗАЦИИ (0 блокеров, 2 важных, 4 минорных). Важные: (1) reconciled-гейт блокирует и open и close, но в constraints гейт указан только в onOpenSignal и нет AC-теста на блокировку close на несведённом символе; (2) однозначность «закрытие по opening → no_position» vs чтение размера закрытия из канона (чтение только по подтверждённому open). Факты кода подтверждены: filled_quantity (20260826000004), status VARCHAR(20) без CHECK (20260831000001), ExecutionRequest.Size int, GetClosingOrOpenPositionsByRobot/MarkPending/Pending существуют
- [x] Шаг 7 (доработка документации по итогам верификации) — ISSUE-1 «гейт reconciled: место и покрытие close-пути» решён: единый guard перед обоими путями размещения (onOpenSignal И onCloseSignal, not_reconciled); флаг уточнён как per-(robotID,symbol) (собственный в bookSegment каждого робота, роботы по символу не «делят», сходимость снимает по метке у конкретного робота); добавлен AC-EDGE-RESTORE.9 + тест. ISSUE-2 «постулат чтения объёма закрытия» решён: закрытие по opening отсекается no_position ДО чтения filled_quantity из канона (чтение только по подтверждённой open) — req 18, AC-EDGE-CLOSE.2, constraints, §2.4/Зафиксированные решения proposal. Минорные: разграничен pending-статус БД vs in-memory-корреляция; AC-ERR-OPEN.1 уточнён (откат из draft при сбое MarkOpening); два различимых cleanup-теста (откат из opening vs из draft). Все правки внесены в requirements.md, acceptance_criteria.md, constraints.md, proposal.md; verification.md обновлён («все проблемы закрыты»).
- [x] Шаг 7 (минор №3 «двойное употребление pending») — решён: статус открывающей — ТОЛЬКО `opening`; слово
  «pending» после удаления `PositionStatusPending` статусом не является; in-memory `pending`/`pendingPos` явно
  разграничены (корреляция requestID → гейт `in_flight`; восстановленная opening → гейт `open_pending`); в
  constraints — рекомендация переименовать поля в `s.inFlight`/`s.openingHold`. Внесено в req 15, constraints
  (Компоненты), proposal §2.3; verification.md обновлён (миноры №3-№6 закрыты).
- [x] Шаг 7 (доп. правки по ISSUE-2 «закрытие по opening vs чтение объёма») — решение оформлено как **структурная
  гарантия**: единый метод `closeSizeOfLocked(positionID)` (`filled_quantity` открывающей из канона, live и restore
  — один источник), вызывается строго после `openOfLocked` (`Status==Open`) — т.е. `opening` отсекается
  `no_position` до чтения объёма не отдельным `if`, а позиционированием кода. Внесено: req 5 + Раздел 2 (тест
  «объём по opening не читался»), AC-EDGE-OPEN.6 (доп. проверка, spy на канон) и AC-EDGE-CLOSE.1 (метод/структ.
  гарантия), constraints (book.go — `closeSizeOfLocked`; тестовая часть), §1.2 proposal. verification.md обновлён.
- [x] Шаг 4 — план (plan.yaml): 5 фаз / 24 задачи по порядку req 31 — ph-1 RiskManager (Risk package, NewPositionBook+risk, onOpen/onCloseSize, StrategySignal.Size удалён), ph-2 opening инфраструктура (enum+переходы, data-миграция pending→opening, write-through filled), ph-3 opening живой путь (MarkOpening до размещения, applyOpen/applyClose, held-гейт+no_position, single-author), ph-4 стрим заявок (Provider, Subscriber, Handler, монотонность/single-author, частичный близ, fallback GetOrders, метрики), ph-5 restore (лёгкий старт без GetOrders, гейт reconciled per-(robotID,symbol) open+close, восстановление opening-ветки, фоновая сходимость). Каждая задача: ac_coverage, skills_to_load, context_budget, validation; в каждой фазе checkpoint.
- [x] Шаг 5 — реализация, фаза 1 (Риск) ЗАВЕРШЕНА: task-1.1..1.5 + checkpoint_phase-1.yaml.
  Риск-сайз в open из RiskManager, размер закрытия = filled открывающей (closeSizeOfLocked, из канона),
  StrategySignal.Size удалён. Все тесты торгового пути зелёные.
- [x] Шаг 5 — реализация, фаза 2 (opening: инфраструктура переходов) ЗАВЕРШЕНА: task-2.1..2.3 +
  checkpoint_phase-2.yaml. Enum PositionStatusOpening + переходы position_store, миграция
  pending→opening, write-through UpdateOrderFilledQuantity + BrokerOrder.FilledQuantity. Store-БД-тесты
  прогнаны на локальном Postgres (goose up применён); исправлены 2 некорректных предсуществующих t-27
  store-теста (вскрылись при реальном БД-прогоне). Известное вне-скоупа падение TestAmIOwner (t-28).
- [x] Шаг 5 — реализация, фаза 3 (opening: живой путь book.go) ЗАВЕРШЕНА: task-3.1..3.5 +
  checkpoint_phase-3.yaml. Single-author: воркер доводит открытие до opening, близ — до closing,
  НЕ пишет fill-open/closed (только стрим, phase-4); failure-пути — MarkFailed/RevertClosing;
  held-гейт включает opening; близ по opening → no_position до чтения объёма; сбой MarkOpening →
  MarkFailed + критическая. Все book/closing/facade/async-worker тесты переведены под новую семантику
  (held-opening вместо open в воркер-пути, open/closed сидируются через openHeldPosition + стрим);
  go vet && go test -race ./internal/trading_robot/... — PASS. Вне-скоуп предсуществующие падения
  filtered_trend_v1/trengin/deprecated cmd/feature_importance — не фаза 3, не изменялись.
- [x] Шаг 5 — реализация, фаза 4 (реальный стрим заявок OrderStreamHandler) ЗАВЕРШЕНА: task-4.1..4.7 +
  checkpoint_phase-4.yaml. OrderStreamProvider (shared-stream по счёту, refcount, reconnect≤MaxAttempts,
  onLost, подписка через очередь/воркера); OrderStateEvent+AccountOrderSubscriber (events); ядро
  PositionBook.ApplyOrderState (атрибуция по метке, ignore чужого, монотонное открытие/закрытие,
  частичный близ→open, RevertClosing, single-author open/closed); fallback ReconcileFromOrders
  независимо от даты; метрики order_stream_*; DI-провязка. go vet + go test -race
  ./internal/trading_robot/... ./internal/events/ ./internal/monitoring/ — PASS. Гейт reconciled и
  владельцы/подписка в Runner — фаза 5. Вне-скоуп предсуществующие падения ./... — не фаза 4.
- [x] Шаг 5 — реализация, фаза 5 (восстановление + гейт reconciled + фоновая конвергенция) ЗАВЕРШЕНА:
  task-5.1..5.4 + checkpoint_phase-5.yaml. Лёгкая загрузка LoadHeld на старте (без GetOrders, AC-HAPPY-RESTORE.1);
  гейт reconciled per-(robotID,symbol) единым guard'ом в onOpenSignal и onCloseSignal (not_reconciled,
  AC-EDGE-RESTORE.9; пустой инвентарь сведён сразу, AC-HAPPY-RESTORE.2; рестарт процесса → перевооружение,
  робот-рестарт → гейт жив; onLost стрима → ре-арм); восстановление opening-ветки (FILLED→open,
  PARTIALLY_FILLED fill>0→open, NEW→opening, terminal/нет→failed+ошибка, AC-HAPPY-RESTORE.4/5/6, AC-EDGE-RESTORE.7);
  фоновая конвергенция (стрим primary / GetOrders fallback ReconcileSymbol, не фатальна, AC-EDGE-RESTORE.1).
  Все тесты затронутых пакетов зелёные (-race); go vet clean. Предсуществующие вне-скоупа падения ./...
  (filtered_trend_v1/trengin/deprecated cmd/fund_index) — не фаза 5.
- [x] Шаг 6 — финальная верификация: создан final-verification.md. Все AC Разделов 1–4 + сквозные ПРОЙДЕНЫ;
  код соответствует proposal/requirements/acceptance_criteria/constraints (включая req 5/13/14/15/18/19-22/26/27/29,
  одно ограничение «переименовать pending→inFlight» оставлено как разрешённая альтернатива с комментариями).
  Вердикт: t-32 ГОТОВ к завершению.
- [x] Пост-фаза-5 дизайн-фикс «владение OrderStream = позишн менеджер, не робот» (уровень 2).
  Потребитель заявок счёта — PositionBook (process-синглтон), робот заявки не потребляет; owner/refcount
  (скопирован с ценового провайдера) для стрима заявок — артефакт, а per-owner onLost не отражает
  account-wide потерю. Переработано:
  - `OrderStreamProvider.Start(accountID, onLost)` (идемпотентно) вместо `Run`+owners; удалены
    `attachOwner/spawnOwnerObserver/dropOwner/Release` и `orderStreamOwner`; жизнь стрима = процесс
    (`Stop` в main после `runSupervisor`). Хендлер подписывается один раз на процесс (SetOrderHandler).
  - `onLost` process-wide: `PositionBook.ResetAllGates()` (ре-арм всех сегментов) + фоновая
    `ReconcileFromOrders(accountID)`; проводка — в BuildRobotProcess (closure на book).
  - Runner: удалены OrderStreamer/OrderStream/onLostOrder/ResetGate/facade.ResetGate; остаётся символьная
    converge (ReconcileSymbol). RunnerProcessDeps/NewRunnerWithProcessDeps — без OrderStream.
  - Метрики: лейбл {robot} → {account} (monitoring.OrderStreamMetrics; AC-HAPPY-STREAM.9 уточнён).
  Тесты: TestProvider_StartIdempotentSubscribesHandlerOnce/StartBeforeHandler/ReconnectExhausts (один
  process-wide onLost), TestBook_ResetAllGatesRearmsAllSegments, runner OrderStream-тесты удалены,
  order_stream_metrics_test — label account. Верификация: go vet clean + go test -race
  ./internal/trading_robot/... ./internal/di/... ./internal/events/ ./internal/monitoring/ — PASS.
