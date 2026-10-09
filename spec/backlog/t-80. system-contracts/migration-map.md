# Карта миграции T-80

Исходный состав области зафиксирован до извлечения доменных норм. Source snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Источник/доступность/прогресс — [status](status.md).
Полные пути исходного дерева: [инвентаризация](evidence/exec05-20261009/source-inventory.json).
Она получена из дерева B, без WIP и без чтения чувствительных путей. Перенесённая постановка T-80
служит инструкцией исполнения, не spec-источником поведения B.

## MIG-001 / ST-COMMON / common

Область: карта всего сервиса, точки запуска/DI и общие технические кандидаты.
Начальная инвентаризация дополнена завершёнными разборами MIG-002…019; итоговые ссылки ниже.

| Элемент / вход, режим | Владелец и потребители | Источники B / результат разбора |
|---|---|---|
| ST-IDENTITY: Account/robot ownership, typed broker identity; lifecycle заявок исключён | `identity`; store/executor/positions, stream и recovery | Разбор завершён; [контракт identity/r01](../../contracts/identity/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-REPORTS: Формулы, единицы, NULL/zero, provenance, публикация отчётов; общий API исключён | `report-metrics`; offline execution → report publisher → API/CSV/UI | Разбор завершён; [контракт report-metrics/r01](../../contracts/report-metrics/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-REFERENCE: Инструменты, symbol/board, units/steps, календарь; решение admission исключено | `reference-data`; market-data/live/offline/risk; securities и trading dates | Разбор завершён; [контракт reference-data/r01](../../contracts/reference-data/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-MARKET-DATA: Исторические цены, свечи, нумерация, склейка/cache; realtime transport исключён | `market-data`; Finam Export/MOEX → loader/cache → TS/engine/TUI | Разбор завершён; [контракт market-data/r01](../../contracts/market-data/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-TRANSPORT: gRPC, reconnect/auth, поколения и доставка цен; account freshness исключена | `broker-transport`; Finam → price/order/trade/account providers → потребители | Разбор завершён; [контракт broker-transport/r01](../../contracts/broker-transport/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-EVENTS: Маршрутизация/FIFO, cancellation/shutdown и ошибки доставки; торговая семантика исключена | `event-delivery`; engine/stream → bus → executor/book | Разбор завершён; [контракт event-delivery/r01](../../contracts/event-delivery/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-ORDERS: Placement и order-state/recovery, quantities; факты исполнения не заменяются order-state | `order-management`; executor/placer, stream/GetOrders → positions | Разбор завершён; [контракт order-management/r01](../../contracts/order-management/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-TRADES: Trade facts, attribution/dedup/replay, агрегаты/PnL/комиссии и close sizing; net-сверка исключена | `trade-accounting`; trade intake/GetTrades → store/book → positions/reports | Разбор завершён; [контракт trade-accounting/r01](../../contracts/trade-accounting/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-RECONCILIATION: Account frames/reducer, catch-up/freshness, coverage и net-сверка; placement resolver исключён | `account-reconciliation`; account stream/GetOrders/GetTrades → coordinator → supervisor/risk | Разбор завершён; [контракт account-reconciliation/r01](../../contracts/account-reconciliation/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-POSITIONS: Book/facade transitions, cleanup, held/recovery и закрытие; размер/placement имеют соседних владельцев | `position-lifecycle`; signals/orders/trades → book/store → close/diagnostics | Разбор завершён; [контракт position-lifecycle/r01](../../contracts/position-lifecycle/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-RISK: Policy/valuation/margin, admission/reservations; справочник и freshness потребляются | `risk-admission`; executor → risk → решение open; reservations/store | Разбор завершён; [контракт risk-admission/r01](../../contracts/risk-admission/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-ROBOT-LIFECYCLE: DI, leases, startup/retry, config и управление роботами; торговые решения исключены | `robot-lifecycle`; cmd/trading_robot → process/supervisor/runner/run-manager | Разбор завершён; [контракт robot-lifecycle/r01](../../contracts/robot-lifecycle/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-LIVE-STRATEGIES: Engine/WarmUp, свечи/сигналы и состояние live strategies; placement исключён | `live-strategies`; цены/календарь → engine/strategy → events | Разбор завершён; [контракт live-strategies/r01](../../contracts/live-strategies/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-ANALYTICS: SMA/momentum/dividends и общие индикаторы; решения стратегии и отчётные метрики исключены | `market-analytics`; цены/дивиденды → calculator/planner → offline/live/scenario | Разбор завершён; [контракт market-analytics/r01](../../contracts/market-analytics/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-OFFLINE: TradingSystem/config/execution и сделки симуляции; отчёты и перебор запусков у соседей | `offline-trading`; cmd/app/trading_system и factory → executor → deals/store | Разбор завершён; [контракт offline-trading/r01](../../contracts/offline-trading/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-SCENARIOS: Combinator/variator, labels, feature importance, сравнения; отдельный execution потребляется | `scenario-research`; cmd/app/scenario, feature_importance, strategy_comparison_tests → TS | Разбор завершён; [контракт scenario-research/r01](../../contracts/scenario-research/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-INTERFACES: API/TUI/CLI форматы/навигация/фильтры и управление executions; семантика reports/robots у владельцев | `user-interfaces`; cmd/api, cmd/app/matador, cmd/finam → API/console/export file | Разбор завершён; [контракт user-interfaces/r01](../../contracts/user-interfaces/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |
| ST-OBSERVABILITY: Logging/health/readiness/metrics/labels; сигнал не владеет торговым gate | `observability`; runtime/store → monitoring → health/metrics/TUI | Разбор завершён; [контракт observability/r01](../../contracts/observability/r01.md), подробная карта MIG ниже; актуальность на T — EV-RECONCILE-001 |

## MIG-004 / ST-REFERENCE / reference-data

| Вход/обязанность | Потребители | Источники B и результат |
|---|---|---|
| Security lookup по точному supertype/trade_code, nullable metadata и фильтры last-day | TUI/commands, market-data, offline backtests, live account/position/strategy | `internal/store/securities.go`; `migrations/20251018205208_securities.sql`; [REFERENCE-REQ/AC-001/002](../../contracts/reference-data/r01.md); статус: MAPPED |
| PriceStep и LastDayOfAppeal | futures backtests, account metadata, live engine/strategy/position gate | `Security`, `migrations/20260601000000_add_price_step_to_security.sql`, consumers; неполные units/nullable values и downstream ownership отражены в r01; GAP-REFERENCE-003 |
| Производный trading calendar | TUI Calculate → candles/store → calculator → trading_dates → momentum/offline/report readers | `price_candle_store.go`, `trading_dates/calculator.go`, `trading_date_store.go`; T-4 archive; r01 REQ/AC-003/004; GAP-REFERENCE-001/002 |
| Broker sessions | Live futures strategy → `AssetsService/Schedule` | Отдельный динамический источник Finam; отнесён к broker-transport, не выводится из trading_dates |

Смысловой разбор и список границ: [semantic-review.md](evidence/reference-20261009/semantic-review.md).
Три GAP RECORDED. Этот кандидат описывает B и не утверждает нормативную публикацию.

## MIG-005 / ST-MARKET-DATA / market-data

| Вход/обязанность | Потребители | Источники B и результат |
|---|---|---|
| MOEX historical provider и Finam Export alternatives | TUI loader, команды экспорта, offline inputs | `internal/price/provider`, `internal/moex`, `internal/collector`, `internal/finam`; [MARKET-REQ-001/005](../../contracts/market-data/r01.md) |
| Candle conversion/aggregation, persistence и numbering | PriceLoader → `price_candles` → TradingSystem/scenarios | `internal/price/candle_calculator`, `candle_num_calculator`, `internal/store/price_candle_store.go`; MARKET-REQ-002/003 |
| Glued futures history/cache | Futures backtests, scenario execution | `internal/price/gluer`, `internal/price/cache/glued_cache.go`; MARKET-REQ-004; GAP-001/002 |
| Cancellation/persistence failure | Provider → Loader → progress/saver → callers | `provider.go`, `loader.go`, `store/price_candle_store.go`; GAP-003/004 |

T-1/T-2/T-3/T-5/T-8/T-12/T-17 сверены как исторические source artifacts; отсутствующие task/status/final
verdict не выводились из archive path. [Смысловой разбор](evidence/market-data-20261009/semantic-review.md).
Кандидат [market-data/r01](../../contracts/market-data/r01.md) и четыре RECORDED GAP описывают B, не публикацию.

## MIG-006 / ST-TRANSPORT / broker-transport

Task-7.1 COMPLETE на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Кандидат: [broker-transport/r01](../../contracts/broker-transport/r01.md), 7 REQ/7 AC/1 CON,
8 фактических ограничений; GAP-TRANSPORT-001…006 RECORDED. Ни один GAP не закрыт документацией.
Источники и SHA-256: [sources-B](evidence/transport-20261009/sources-B.md); доступные vendor тексты
v0.8.1 сохранены рядом. Анализ: [semantic-review](evidence/transport-20261009/semantic-review.md).
SOURCES_FIXED → CODE_ANALYZED: исследованы adapters/providers, DI/callers, error/cancel/overload,
конкурентное создание, generation seam и unary consumers. CODE_ANALYZED → MAPPED: карта ниже,
исторические/будущие ожидания отделены; MAPPED → DRAFTED: создан кандидат и GAP.
DRAFTED → VERIFIED → COMPLETE: [EV-TRANSPORT-001](evidence/transport-20261009/validation.md)
подтвердил соответствие/покрытие на B; доступный снимок — checked.zip, состав — checked-manifest.json.

### Код → обязанность → результат отбора

Все пути ниже от корня репозитория на B. Номера REQ/AC обозначают TRANSPORT-REQ/AC соответствующего
номера в r01; каждый итоговый пункт имеет обратное основание в этой таблице.

| Вход / источник и цепочка | Потребитель / существенность | Результат отбора и адрес |
|---|---|---|
| `internal/di/factory.go`, vendor `client.go`, `token.go`, `options.go` → client/services | Production providers, unary callers; auth/соединение | Обязательство REQ/AC-001; TLS/per-RPC token и gated DI; client/refresher lifecycle L-008 передан robot-lifecycle |
| `internal/finam/client/services.go`, `refresh.go`; `adapter.go`, `order_management/order_placer.go` callers | Unary read/place; ошибки и retry | REQ/AC-001; GAP-006; mutating side effects L-007 → ST-ORDERS, не гарантия at-most-once |
| `internal/trading_robot/brokerretry/brokerretry.go`; `engine/engine.go`, `position/{book_recovery,order_apply,trade_recovery}.go` | Startup/recovery чтения | REQ/AC-002; предел attempts/context L-007; own retry policy callers не приписана helper |
| `internal/price/provider/realtime_provider.go`: Run/attachOwner/Release/dropOwner/Stop/IsRunning | Общие цены роботов; изоляция symbol | REQ/AC-003, L-004/L-006; GAP-004; registry identity не равна generation fencing |
| Там же Subscribe/Unsubscribe/dispatchBar/processQueue | Engine потребляет последовательные цены | REQ/AC-004/CON-001; L-002/L-003; GAP-002/003 |
| Там же runReader/reconnect/emit*/removeStream | Per-symbol loss/escalation | REQ/AC-005; L-001/L-005; GAP-001/005 |
| Vendor `bar_stream.go`, `errors.go`; `internal/price/provider/adapter.go` | Реальный upstream для price reader | L-001/L-003, GAP-001/003; внутренний retry не даёт local terminal outcome |
| `internal/trading_robot/order_stream/{real_order_streaming,real_trade_streaming}.go`, vendor order/trade streams | Account events; callback→канал | REQ/AC-006 в transport части, L-001/003; parsing/account validation → identity, order-state → ST-ORDERS, trade facts → ST-TRADES |
| `internal/trading_robot/order_stream/{order_stream_provider,trade_stream_provider}.go` | Общий process handler, per-account очередь | REQ/AC-005/006; L-001–005; блокирующий dispatch и Stop paths разобраны, handler business effects не перенесены |
| `internal/account_stream/{account_streaming,account_stream_provider,frame}.go`, vendor account stream | Canonical reducer | REQ/AC-005/006, L-001–004/L-008; identity snapshot на handle и ReceivedAt после raw queue — seam, не publisher |
| `internal/di/robot_process.go:SetAccountGenerationIdentity/currentAccountIdentity`, `account_reconciler/coordinator.go` | Fencing/catch-up/readiness | Другой домен ST-RECONCILIATION; результат завершён в MIG-010. Managed publisher — будущая T-41; отсутствующий production caller зафиксирован L-008 |
| `internal/price/provider/{adapter,latest_candles_provider}.go` | История/quote для engine/strategy | REQ/AC-007, L-006, GAP-006; достаточность WarmUp — ST-LIVE-STRATEGIES; Export/MOEX отдельно MIG-005 |
| `internal/di/robot_process.go:assetSchedule.Sessions`, `services.go:GetSchedule`, `supervisor/health.go`, `strategies/futures/universal_classic/universal_classic.go` | Session interpretation в health/strategy | Передано ST-ROBOT-LIFECYCLE/ST-LIVE-STRATEGIES: transport передаёт RPC/intervals, cached boolean/end boundary не превращаются в transport idle policy |
| `internal/trading_robot/supervisor/runner.go`, `engine/engine.go:SendPrice`, `internal/di/robot_process.go`, `cmd/trading_robot/main.go` | Run→Subscribe и Unsubscribe→cancel; процессный teardown | CON-001; полный lifecycle → ST-ROBOT-LIFECYCLE; L-008. На B отсутствует исторический `cmd/trading_robot_deprecated/main.go`, runtime гарантия из старой ссылки не выведена |
| Private map/mutex/clock/queue fields, gomock helpers | Устройство provider и тестовые seams | Детали реализации под REQ-003–006, самостоятельные REQ не создаются; capacity/blocking сохранены существенным ограничением L-002 |

### Прежние REQ/AC/CON → текущие адреса и остаток

| Полный источник на B / пункты | Классификация и итог |
|---|---|
| `spec/archive/t-25. multi-symbol-price-provider/requirements.md` п.1–3,5–12,17; AC HAPPY.1–5/8/10–11, EDGE.1/3–9, ERR.1–2; CON «Компоненты» routing/queue | REQ/AC-003/004, CON-001; private layout — детали. Shared-owner замена ниже; MIC/timeframe предел L-006 |
| Тот же requirements п.4/5 и AC EDGE.2/10/13, часть HAPPY.11, CON один Run/owner watcher | Заменено T-24 п.15 и текущим кодом: REQ-003. Второй Run разрешён, cancel снимает владельца, не всех соседей. При уже отменённом owner context watcher снимает его асинхронно |
| Тот же requirements п.13/13.1/14/20–23; AC HAPPY.6/7/12, EDGE.11/12, ERR.3–6; CON reconnect/cancel/teardown | REQ/AC-004/005, CON-001; прежние stronger oracles сохранены GAP-001/003/004/005; local queue safety не доказывает vendor safety |
| Тот же requirements п.15/16/18/19, AC HAPPY.9, CON «Структура», «Тестирование» и integration | Callsite обновления/test organization — историческая работа; runtime runner boundary CON-001; test PASS не переносится. Проверено `final-verification.md`, не только архивный путь |
| `spec/archive/t-24. multi-robot/requirements.md` п.15, `acceptance_criteria.md` HAPPY.6/EDGE.5/EDGE.17, `constraints.md` shared stream | REQ-003–005; backpressure oracle GAP-002. Полный `final-verification.md` имеет открытые findings, включая MIC; это не полная завершённость T-24. Supervisor/runs/restart/health остаток → ST-ROBOT-LIFECYCLE |
| `spec/archive/t-32. position-manager-refactoring/requirements.md` п.23/25, AC HAPPY-STREAM.1/2 и ERR-STREAM.1, CON transport/ownership | REQ-005/006. П.24/26–30: attribution/apply/fallback/gates → ST-ORDERS/ST-RECONCILIATION, observability → ST-OBSERVABILITY. `final-verification.md` содержит historical provider evidence, не vendor terminal proof |
| `spec/archive/t-34. trade-stream-metrics/requirements.md` transport/recovery п.8/13/16, `acceptance_criteria.md`, `constraints.md` §6; `final-verification.md` §8/9/13 | Retry subset REQ-002 и trade provider REQ-006; accounting/persistence → ST-TRADES. Исторический partial verdict readiness/metrics сохраняется для ST-OBSERVABILITY/ST-RECONCILIATION |
| `spec/archive/t-35. account-streaming/requirements.md` п.1/2/4–6; AC HAPPY.1/8/9, ERR.1; `constraints.md` отдельный streaming interface | REQ-005/006, CON-001. П.3/7+ reducer/store/replay/freshness → ST-RECONCILIATION, метрики → ST-OBSERVABILITY; `final-verification.md` исторический, не новый PASS |
| `docs/robot/price-provider.md`, `.claude/skills/domain/{finam-grpc-client,price-provider,order-management}.md` | Navigation/операционное описание; сведения проверены по B, normative owners не сняты. Ошибочные описания terminal/backoff не замещают L-001/L-005 |
| `spec/archive/t-29. provider-backpressure/proposal.md`; `spec/backlog/t-49. finam-grpc-reconnect-ownership/proposal.md` | Будущие дельты drop/ownership, поглощены T-41 в её постановке; не реализованный CODE_DIFF и не отмена GAP-002 |
| `spec/t-41. price-stream-staleness-closing/{task,requirements,acceptance_criteria,constraints,integration-contract-t50}.md` (REQ revision 4) | Будущая дельта managed streams/client/generations/recovery/activation; delta ожидает SPEC-03. Текущие seams зафиксированы L-008. TradingGate/placement → ST-ORDERS/ST-RISK, freshness/catch-up → ST-RECONCILIATION, shutdown → ST-ROBOT-LIFECYCLE. Не путать с архивной T-41 strategy-warmup |

Классификация CODE_ONLY для точных unary/conversion boundaries относится GAP-006; CODE_DIFF —
GAP-001…005. Будущие требования T-41 не классифицируются SPEC_ONLY. Неустановленных существенных
путей внутри описанной transport области не оставлено; соседние домены имеют явный остаток и не
считаются проверенными от этой передачи. Нормативное владение прежних источников пока сохраняется.

## Общие технические кандидаты и основания

Исследованы определения и вызывающие места следующих общих средств на B:

| Элемент | Вход / потребитель | Результат отбора |
|---|---|---|
| `internal/di/container.go`: New/Register/Resolve/MustResolve/RobotProcessDependencies | BuildContainer и live process; typed accessors ведут к конкретным services | Реестр и mutex — детали сборки; lifecycle/wiring передан robot-lifecycle. Общая для всех режимов межпроцессная/транзакционная гарантия не следует из этого реестра |
| `internal/tools/symbol.go:GetTickerFromSymbol` | engine и realtime provider; regex извлекает часть до `@`, иначе пустая строка | Вспомогательная реализация reference-data; поведение consumers исследуется там и в live/transport. Private regex не получает самостоятельный common REQ |
| `internal/saver/saver.go:SaveToFile/SaveToFileV2` | CLI callers обоих helpers исследованы MIG-018 | Формат/ошибка записи переданы user-interfaces и market-data. Обратный/прямой порядок двух helpers не общая норма; актуальный результат legacy — MIG-018, INTERFACES-REQ-009 |
| `internal/debug/debug.go:IsEnabled/Log/SetMessageFunc` | loader/provider и console; ENABLE_DEBUG и callback | observability с потребителем user-interfaces. Асинхронный callback не даёт общую гарантию доставки |
| `internal/store/context.go:GetTx/WithTx` | report publisher, account/order/trade/position stores, supervisor | Передача sql.Tx через context — механизм; обязательства atomicity и владельцы commit принадлежат reports/identity/trades/lifecycle/reconciliation. Сам helper не создаёт транзакцию и не гарантирует участие всех операций |
| `frontend`, `deploy`, `researches`, `files`, `testdata`, корневые build/docs | UI отчётов/сценариев, monitoring и offline-данные | UI отнесён user-interfaces с семантикой report-metrics/scenario-research; deploy — observability; исследования и fixtures — источники сценариев/проверок. Данные не доказывают гарантии и не читаются как секреты/эксплуатационные факты |
| `internal/types`, `internal/store`, `migrations`, `config` | typed identity/quantities, сохранение и режимы разных доменов | Разделение по семантике: identity/orders/trades/reports/reference/analytics/lifecycle. Общий каталог не назначает владельца common |
| `internal/testdb`, mocks, test helpers, vendor | Только поддержка проверки/внешние библиотеки | Вспомогательная реализация; не самостоятельный продуктовый домен. Ограничения тестовой среды остаются у действующих инструкций |

Отдельная общесервисная обязанность common в исследованных общих средствах не установлена:
существенные обязанности принадлежат перечисленным доменам, заменяемые механизмы — детали.
Поэтому common/rNN не создаётся. Это результат отбора, не утверждение об отсутствии дефектов
или полноте ещё не выполненного доменного анализа. Позднее найденная общая норма переоткрывает MIG-001.

## Источники spec и будущие дельты

Список всех spec/docs на B сохранён в инвентаризации; релевантные полные пути выбираются в доменных
этапах. У каждой выполненной части проверяются task/status/final evidence. Папка archive не PASS.
Незакоммиченные новые/изменённые backlog-постановки исходного worktree не импортированы в B;
при включении в master они попадут в B..T. Ориентиры будущих задач из migration_flow — инструкции
поиска, не доказательства реализации. Для одинаковых t-29/t-41 обязательны полные пути.

## Шаблон единицы и связей

`MIG-NNN / stage_id / domain_id; состав входов/режимов; source_snapshot SHA:путь:символ;
потребитель; происхождение; результат отбора; REQ/AC/CON/ограничение либо основание;
GAP-ID; будущая дельта и её владелец; split/merge/прежний → новый адрес`.
Состояние, проверенный текст, evidence/digest, pending и следующий шаг хранятся только в status.
Классификация происхождения (CODE_ONLY/CODE_DIFF/SPEC_ONLY/будущее/историческое/неустановленное)
не равна результату отбора или готовности. Существенный пробел получает запись в
[реестре GAP](requirements_discrepancies.md); незнание не объявляется доказанным отсутствием.
Постоянные шаблоны контракта/отбора — `spec/contracts/maintenance.md` в migration-worktree.

## MIG-002 / ST-IDENTITY / identity — исходная область пилота

Source_snapshot: B = `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Процесс применяется из P, код/spec поведения читаются из B. Это начальная инвентаризация,
ещё не результат доменного анализа/переноса; состояние и остаток — status, ST-IDENTITY.

| Элемент / вход и режим | Владелец / потребители | Доступные источники B / дальнейший разбор |
|---|---|---|
| Account/name validation и типизированные ошибки | identity; config/store/executor/streams | `internal/types/account_identity.go`, `order_ref.go`, `internal/store/account_scope.go`; определения просмотрены, все consumers предстоит сверить |
| Robot/account/parent ownership, прямые store-вызовы | identity; robot-lifecycle, позиции/заявки/сделки | `internal/store/robot_store.go`, `robot_run_store.go`, `position_store.go`, `order_store.go`, `finam_trade.go`; guards и DB constraints требуют сквозного разбора |
| Durable canonical identity и typed aliases | identity; placer/store/live/recovery | `internal/store/order_identity_store.go`, `migrations/20261001000001_t63_account_identity.sql`, `20261001000002_t63_broker_identity.sql`; mapping/locks/legacy и альтернативные входы разобраны MIG-002 |
| Live OrderId-only и missing OrderId | identity; order-management, position-lifecycle | `internal/trading_robot/position/order_apply.go`, `internal/trading_robot/order_stream/order_stream_handler.go`; сравнить с текущим T-74, ExecId оставить source-scoped |
| GetOrders/recovery provenance и fail-closed preflight | identity; recovery/reconciliation | `internal/di/robot_process.go`, `internal/trading_robot/position/book_recovery.go`; проверить весь snapshot до снятия gate |
| Trade identity, replay content и owner | identity; trade-accounting | `internal/trading_robot/position/trade_apply.go`, `internal/store/finam_trade.go`, trade stream/adapter; агрегаты/atomic apply передаются trade-accounting |
| Исторические/текущие ожидания и будущий fallback | identity и order-management | `docs/robot/broker-id-contract.md`, `spec/t-74. order-identity-diagnostics/task.md`; T-74 COMPLETE содержит scope замены T-63 и перенос fallback в T-75 |

Первичное наблюдение: отдельные task/spec artifacts T-63 и T-75 отсутствуют в дереве B;
соответствующий untracked WIP исходного checkout не импортируется. Это не blocker: используются
доступные docs, T-74 и код; достаточность описания/существенные пробелы ещё предстоит определить.
T-74 заменяет только перечисленную order-state/recovery часть прежнего контракта, не всю account identity.
Отсутствие статуса/spec в B не используется как доказательство отсутствия поведения.


### MIG-002 — результат двунаправленного разбора на B

Кандидат: `spec/contracts/identity/r01.md` в migration-worktree. Каждый ID ниже имеет ревизию 1.
Source_snapshot для всех строк: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Полные пути/символы и тексты норм находятся в кандидате; проверенный снимок и evidence — status.

| Элемент исходной области / вход | Классификация и отбор | Итог и граница |
|---|---|---|
| account/name validators → config/store | Подтверждено кодом; CODE_ONLY точных пределов | IDENTITY-REQ/AC-001, L-002, GAP-IDENTITY-002; SQL не приравнен к Go validator |
| RobotStore/CreateOrGetByName/read/update, run и parent guards | Подтверждено кодом; обязанность | REQ/AC-002; scoped nil, OwnerMismatch и lease CAS различаются |
| typed identity lookup/evidence/materialization, прямой store | Подтверждено кодом; обязанность | REQ/AC-003, CON-001; evidence без payload и чистый lookup |
| legacy source, unresolved refs, exact replay | Подтверждено кодом; обязанность/совместимость | REQ/AC-004; строгий parent guard нового факта не переносится на exact historical replay |
| live/GetOrders/placement/Trade IDs | Частично заменено T-63/T-42 → T-74, обязанность | REQ/AC-005, L-003; operation E не смешан с typed placement E |
| assembly, live payload, broker readers, ApplyOrderState/ApplyTrade | Подтверждено кодом; обязанность с фактическим пределом | REQ/AC-006, L-001; GAP-IDENTITY-001, нет универсального guard каждого публичного метода |
| live missing O/comment/known owner и повтор под lock | Подтверждено кодом; обязанность, CODE_DIFF комментария | REQ/AC-007, L-004, GAP-IDENTITY-003; ранний no-O строго до lookup/evidence |
| GetOrders reconcile/catch-up/RestorePositions | Подтверждено кодом; обязанность | REQ/AC-008; preflight snapshot не обещает rollback раннего local restore; catch-up applied=true отдельно |
| TradeStore replay/explicit canonical ref/ApplyTrade | Объединено T-34 + docs/store + T-74; обязанность | REQ/AC-009; финансовые формулы и полнота остаются trade-accounting |
| Executor Place/PlaceRetry, PlaceOrderWithComment и direct PlaceOrder | Подтверждено кодом с CODE_DIFF общей формулировки | REQ/AC-010, L-001; broker outcome/Critical переданы orders |
| locks/ambient tx/parent reread и unique schema | Подтверждено кодом/docs; межпроцессная граница | CON-001; точное кодирование нужно совместимым writers, не общий common REQ |
| ConfigLoader selected/foreign account, duplicate identity и immutable snapshot | Подтверждено кодом, split владельцев | Identity key/validation — REQ-001/002; выбор config/duplicate conflict/validate→apply→start — ST-ROBOT-LIFECYCLE, `internal/trading_robot/robot_config_set.go:Load/Configs`, `internal/di/robot_process.go` |
| D1/D3 historical conversion и rollback runbook | Историческая процедура/эксплуатационная граница | Сохранённый typed/unresolved результат — REQ-003/004; операция rollout не выполняется; `docs/robot/account-identity-rollout.md` остаётся эксплуатационным источником, ST-ROBOT-LIFECYCLE проверит lifecycle start/maintenance |
| Display/diagnostic fields, source-scoped E logs, metrics labels | Другой владелец; не закрыто одной ссылкой | ST-OBSERVABILITY: `internal/trading_robot/order_stream/order_stream_handler.go`, `trade_stream_handler.go`, `internal/types/account_identity.go` diagnostics, broker-id-contract «Bootstrap, диагностика и метрики» |
| Суммы fill/quantity/PnL, gates/status transitions, retries | Другие владельцы | ST-ORDERS/TRADES/POSITIONS/RECONCILIATION: order_apply/book_recovery/trade_apply/trade_recovery; здесь только identity prerequisites, полная гарантия ожидает соседа |

Обратный проход: REQ/AC-001…010 и CON-001 имеют соответствующие строки выше и реальные источники B.
L-001…004 адресуют фактические ограничения; GAP сохраняют прежнее ожидание, не превращают дефект в REQ.
Детали исключены осознанно: private SQL column order, имена helper/DTO, параметры logger и layout
пакетов не отдельные продуктовые нормы; алгоритм межпроцессного lock оставлен CON по совместимости.

### Исторические источники и частичная передача identity

- `docs/robot/store.md` §2/«Канонический повтор сделки»: typed namespaces, locks, parents,
  replay, nullable payload и unknown source → REQ-002/003/004/009, CON-001; completeness/gates и
  derived aggregates → соседние domains. Указанный независимый verdict T-63 остаётся незакрытым.
- `docs/robot/broker-id-contract.md` разделён между identity (все REQ), orders (Critical),
  robot-lifecycle (bootstrap), trades (агрегаты), observability (gauges/logs). Нормативного переключения нет.
- `spec/archive/t-42. bugfix-stream-closing-reconcile/requirements.md` «Баг №2» 1–6, соответствующие
  AC и final-verification.md: исторически выполнен, но cross-namespace поиск и enrichment при чтении
  заменены typed store; live/recovery затем заменены T-74. Прочие баги T-42 переданы orders/positions.
- `spec/archive/t-34. trade-stream-metrics/requirements.md` R4.6 req 9/10 и AC-EDGE.10:
  глобальный trade_id уточнён scoped/content-aware replay; final-verification исторический,
  последующие фазы 8–9 относятся к trades. Ни archive, ни исторический PASS не новый запуск на B.
- `spec/t-74. order-identity-diagnostics/task.md`, «Результат»/«Приёмка»/«Проверено и осталось»:
  COMPLETE фактической O-only дельты; T-63 REQ-DATA-016/AC-DATA-015/REQ-REC-007 заменены только
  в указанном scope. Полных исходных artifacts T-63 нет на B; их текст не восстанавливается по ID.
- T-74 явно оставляет watermark+attempt fallback до T-75 будущим. T-75 artifact отсутствует на B;
  `spec/backlog/t-69. durable-placement-attempts/requirements.md` — будущая order-management дельта.
  Отсутствие spec T-63/T-75 не доказательство отсутствия кода; код разобран независимо.

Сохраняемые изменения от предыдущих ожиданий не требуют GAP там, где замена явно документирована
T-74/typed контрактом. Три существенных оставшихся расхождения/пробела имеют GAP-IDENTITY-001…003.


## MIG-003 / ST-REPORTS / report-metrics — область второго пилота

Source_snapshot: B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Область задана до извлечения норм:

| Вход/режим/потребитель | Источники для разбора | Граница |
|---|---|---|
| Новый offline execution → general/capital/deal facts | `internal/trading_system/report_context.go`, `metrics_config.go`, `executor.go`, `report/publisher.go`, `report/general_report.go`, `report/capital_report.go` | Общий context, формулы и атомарность публикации; стратегия/сделки как вход |
| Прямой report generator и legacy helpers | `report/generator.go`, `report/general_batch_report.go`, `statistic/*` | Достижимость старых helper, CSV и DB пути проверяются отдельно |
| Store nullable mappings/projections и result identity | `internal/store/metrics_contract.go`, `report_store.go`, `report_projection.go`, `report_mapping.go`, `execution.go` | NULL/zero/provenance/fingerprint, filters/sorts |
| Legacy normalization, offline bounded режим | `report/normalizer.go`, `internal/store/metrics_normalization_store.go`, `docs/trading_system/report-metrics-rollout.md` | Нет пересчёта при обычном чтении; операция не запускается |
| API/CSV/TUI/UI consumer | `internal/api/get_general_reports*.go`, `get_executions.go`, report formatters, frontend normalizers/formatters/components | Canonical presence, единицы/aliases, unknown/zero |
| Точные oracle/история | `spec/t-67. report-metrics-correctness/{requirements,acceptance_criteria,constraints,status,final-verification}.md`, `testdata/t67_report_contract.json`, report/statistic tests | T-67 COMPLETE на B; исторические PASS не новые прогоны |

Происхождение metrics-context и result fingerprint передаётся offline-trading только в части запуска;
семантикой report context/provenance и формул владеет report-metrics. Валюта/цены входных deal facts
приходят от offline-trading/reference-data; эта миграция не пересчитывает экономику стратегии.

### MIG-003 — результат двунаправленного разбора

Кандидат: `spec/contracts/report-metrics/r01.md`, все пункты ревизии 1, B из шапки.
Точное покрытие: [coverage.json](evidence/reports-20261009/coverage.json) — 13 групп,
48 исходных REQ, 50 AC и 25 CON T-67, paths/symbols и адресные результаты классификации.
Число пунктов не доказывает полноту; смысловые границы и исключения ниже сверены с потоками.

| Вход/режим → обязанность | Код B / существенный путь | Итог / причина отбора |
|---|---|---|
| Current metrics → unit/NULL/provenance | `internal/store/metrics_contract.go`, `report_mapping.go`, T-67 §7.1 | REPORTS-REQ/AC-001; публичная семантика каждого поля, известный 0 не unknown |
| Config/preflight → full result identity | `internal/trading_system/metrics_config.go:AdaptMetricsConfig/ComputeResultFingerprint`, `executor.go:Execute`, `internal/store/execution_store.go:GetExecutionByIdentity` | REQ/AC-002; rate/версии/входы исключают ложный cache hit; детали reflection/JSON hashing заменяемы |
| Calendar → daily curve/capital | `statistic/capital_curve.go:BuildCanonicalCapitalCurve/CanonicalTradingDays`, `report/capital_report.go` внутри `internal/trading_system/` | REQ/AC-003; UTC/inclusive/first return/invalid equity; первичный календарь reference-data |
| Daily returns → risk metrics | `internal/trading_system/statistic/metric_results.go:CalculateRiskMetrics` | REQ/AC-004, CON-001; сохранены точные независимые oracle, N=0/1/2 и denominators |
| Equity/deals → drawdown/annual/recovery | `statistic/drawdown_results.go`, `metric_results.go:CompoundedReturn`, `report/general_report.go` внутри trading_system | REQ/AC-005; независимость money/relative maxima, exact duration, first ties |
| Deal facts → aggregates/payoff | `internal/trading_system/statistic/deal_metric_results.go:CalculateDealMetrics` | REQ/AC-006; sums/counts/means/neutral без изменения economics; totals/relative полная матрица |
| Holding dates → bars | тот же CalculateDealMetrics + CanonicalTradingDays | REQ/AC-007; unique inclusive dates, fractional averages/median, missing calendar |
| Ordinals → series/drag | CalculateDealMetrics, `report/publisher.go:Publish`, report_ordinal schema | REQ/AC-008; фактическая последовательность вместо случайного SQL порядка, worst money ≠ longest count |
| Executor/direct/scenario → Publish | `internal/trading_system/{executor,direct_execution}.go`, `report/publisher.go`, `internal/scenario/executor.go`, `cmd/app/trading_system/momentum/main.go` | REQ/AC-009, CON-002; computation→transaction→optional CSV, rollback/cancellation/replay; no-save/context каждой комбинации |
| Offline normalization → evidence/current fields | `report/normalizer.go`, `internal/store/metrics_normalization_store.go` | REQ/AC-010, CON-002, L-002; GAP-REPORTS-001; immutable raw, per-execution tx, partial cursor; нет production CLI/daemon |
| Persisted results → API/analytics | `internal/store/{report_projection,report_mapping,report_store,execution_store}.go`, `internal/api/{get_executions,get_reports,get_general_reports,get_general_reports_v2,get_metric_distribution}.go`, canonical SQL view | REQ/AC-011; filters/distributions работают после provenance projection, JSONB/detail не обходят его |
| API → UI/display/preferences и CSV | `frontend/src/api/hooks.ts`, utils metricContract/formatting/api/savedFilters/heatmap, pages Executions/Comparison/Cube/Scatter3D, components reports/charts; `report/generator.go`, `deal_list_report.go`, `general_batch_report.go` | REQ/AC-012; own-property canonical NULL/0, alias wire conversion, finite numeric consumers, exact strings. GAP-REPORTS-003 по naming; L-001 по частичным file effects |
| Dividend report → готовые bins/strings | `internal/trading_system/report/div_dispersion_report.go:GenerateDividendProfitDispersionReport` → Publisher/GenerateV2 → JSONB/raw adapter | REQ/AC-013, L-006, GAP-REPORTS-002; CODE_ONLY точных bins, не новая numeric fraction схема |

Кодовые directory abbreviations в таблице уточнены полными source paths в coverage.json.
Полные прочитанные источники и смежные supporting files сохранены в sources-B.zip; сам факт помещения
теста в архив не заявление о его запуске или смысловом прочтении каждой строки.

### История T-67, T-13 и T-16

- `spec/t-67. report-metrics-correctness/status.md` COMPLETE и final-verification успешны на B;
  REQ r3 / AC r4 / CON r5. Их точные исходные пункты → текущие targets находятся в coverage.json;
  соответствие REQ дополнительно прослежено через исходные REQ→AC связи. T67 cross-surface fixture
  `testdata/t67_report_contract.json` сохранён без изменения oracle. Все прежние runtime PASS исторические.
- T-67 REQ-FUNC-001…014/INV объединены по самостоятельно изменяемым обязанностям в REQ-001…009/012;
  DOC/SEC, CON-TEST/SCOPE относятся к исходной разработке и эксплуатации, а не новой runtime функции.
  Три миграции/guarded DOWN — L-004; их выполнение не требуется для документарного PASS.
- `spec/archive/t-13. trading-system-reports/stage_changelog.md` сообщает завершение 5 фаз и 40 тестов,
  отдельного final-verification нет. AC-HAPPY.1…4: наличие general/capital CSV и directory — REQ-012;
  прежние naming/location расходятся с B — GAP-REPORTS-003/L-005. Количество «33 колонки» заменено
  current field catalog/vertical general rows. AC-HAPPY.5…8/EDGE.1…9/ERR.1…2: формулы/empty/zero/risk
  явно уточнены T-67 (REQ-FUNC/INV/CONF), перенесены в REQ-001/003…008; старые Sortino/zero policy
  не параллельная норма. «Доход за бар» явно исключён из T-67 scope §5; не создаётся фиктивное поле.
  AC-ERR.3: file errors возвращаются, но полного file rollback нет, L-001.
- `spec/archive/t-16. save-deals/stage_changelog.md` сообщает Implementation completed, phase8 not_started
  и прежний failing DivFarming test. Запись 2026-05-29 явно снимает status у Execution; stale AC-HAPPY.1/3,
  AC-EDGE.1, AC-ERR.1/2 про running/completed/failed не восстанавливают снятую модель.
  AC-HAPPY.2/4 persistence/replay → REQ-009 с полной identity T-67, не key-only overwrite.
  AC-EDGE.2 и формат GenerateKey → offline-trading; report сохраняет его результат (REQ-002).
  Старая сумма ProfitRel для execution заменена T-67 total_profit/E0. DealFactory/CRUD/enable flags
  переданы offline-trading, поля отчётного ordinal/provenance остаются здесь. T-16 fixes-and-updates
  с метками execution_labels → scenario-research, не дельта числовых метрик.

### Исключения, детали и междоменные обязательства

- Общая математика report — CON-001, DB atomicity/identity — CON-002. Имена private helpers,
  выбор math.Hypot, binary search и последовательность mapper arrays сами по себе не CON;
  причина существенности — public units, boundary и oracle, а не наличие метода.
- Старый `statistic.BuildCapitalCurve` с OutDate fallback: поиск non-test callers в internal/cmd на B
  не нашёл вызова; canonical writers используют новый путь. Не переносится как current fallback;
  достигаемые GenerateV2/прямые store helpers разобраны отдельно (L-001/L-003), не исключены по имени legacy.
- `internal/console/trading_systems/{screen,confirm_screen}.go` →
  `internal/console/matador/model.go:Update` вызывает factory.Execute и сохраняет TSDeals;
  `RunTradingSystem` остаётся TODO. `matador/result.go` показывает загрузку цен, не report metrics.
  В просмотренном TS TUI пути самостоятельного canonical calculator/renderer нет; wiring/TUI полнота
  переданы user-interfaces/offline-trading, а не объявлены отсутствием всех console возможностей.
- Calendar source и securities/units фактов → reference-data; исходная экономика/сигналы/комиссии,
  поддерживаемые concrete configs, managed/direct execution → offline-trading; batch combinations,
  result labels/cubes selection → scenario-research/user-interfaces. Report owns per-item context,
  numeric filtering/units. Передача владельцу ещё не PASS его обязанностей.
- Удаление compatibility aliases, production rollout/normalization и исправление GAP вне T-80.
  Отдельной незавершённой report-metrics дельты, меняющей этот контракт на B, не установлено;
  будущие работы остальных доменов и B..T будут сверяться штатно. Прежние owners не сняты.

## MIG-007 / ST-EVENTS / event-delivery

Task-8.1 COMPLETE на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Кандидат [event-delivery/r01](../../contracts/event-delivery/r01.md): 6 REQ/6 AC/1 CON, 6 ограничений,
GAP-EVENTS-001…004 RECORDED. [27 входов B](evidence/events-20261009/sources-B.json),
[baseline](evidence/events-20261009/before.zip), [смысловой разбор](evidence/events-20261009/semantic-review.md).
SOURCES_FIXED → CODE_ANALYZED: рассмотрены sync/async paths, queue/worker/callback/teardown,
production DI/callers и конкурирующие lifecycle операции. CODE_ANALYZED → MAPPED → DRAFTED:
классификация и обратные основания ниже. DRAFTED → VERIFIED → COMPLETE:
[EV-EVENTS-001](evidence/events-20261009/validation.md) PASS static; проверенный текст — checked.zip.

### Код → результат отбора

Пути относятся к B; номера REQ/AC/CON обозначают EVENTS-* в r01.

| Вход/режим и источник | Обязанность/потребитель | Результат и адрес |
|---|---|---|
| `internal/events/async_bus.go:Publish,enqueue`, `types.go:StrategySignal`, `bus.go:stampIfZero`; strategy universal_classic Publish | Неблокирующее относительно handler принятие по RobotID | REQ/AC-001; L-001/L-004/L-005, GAP-001/004; timestamp не даёт порядок concurrent publishers |
| `async_bus.go:run,popNext`; `internal/trading_robot/position/facade.go:onStrategySignal,applyPlaceResult,placeCloseWithRetry` | FIFO одного worker, inline ack | REQ/AC-002/CON-001; handler return не подтверждает fill, durable apply остаётся positions/orders/trades |
| `async_bus.go:RegisterRobot,UnregisterRobot,stopWorker`; facade Start/Stop, runner Start/terminate | Владение worker и повторный последовательный restart | REQ/AC-003, L-001–003; GAP-002. Конкурентная замена не получила общей гарантии |
| `async_bus.go:safeSignal,run`; facade escalate, Engine.escalate, Runner.observe | Ошибка/panic handler → per-robot fail-stop | REQ/AC-004/CON-001; onFatal и metrics outside panic barrier L-003; reboot/restart policy — ST-ROBOT-LIFECYCLE |
| `async_bus.go:Close,waitWork`; `internal/trading_robot/supervisor/supervisor.go:gracefulShutdown`, `internal/di/robot_process.go:Close`, `cmd/trading_robot/main.go` | Admission stop/drain/budget и process orchestration | REQ/AC-005; L-001/L-003/L-006; GAP-001/003. Полная delivery на process shutdown не выведена из API drain |
| `internal/events/bus.go:Publish,Subscribe,handlersOf`; `bus_test.go` | Sync topic delivery/test API | REQ/AC-006: отдельный offline consumer cmd/strategy_comparison_tests/futures_simple/main.go:runBacktest/signalRecorder; Git-поиск на B подтвердил путь, пропущенный glob !**/*test*. Snapshot handlers/registration order/first error — действующая библиотечная граница harness |
| `internal/events/{types,trade_event,account_event}.go`; `internal/account_stream/reducer.go` | DTO и subscriber interfaces | Event Topic/Timestamp включены REQ-001; business payload/quantity/account identity → identity/orders/trades/reconciliation. AccountEvent присутствует как тип, production bus publication не найдена |
| `internal/trading_robot/executor/executor.go:Place/seen`, `position/book.go:HandleStrategySignal/HandleExecutionResult` | RequestID dedup/correlation, state apply | Передано ST-ORDERS/ST-POSITIONS, не свойство bus; GAP-004 исправляет интерпретацию docs. Проверенный bus ack не закрывает эти доменные результаты |
| `async_bus.go:asyncMetrics/run/enqueue/popNext` | Queue/in-flight/applied/panic telemetry | События вызовов установлены; RobotApplied вызывается и после handler error, gauge updates могут опаздывать. Полная метрика/oracle — ST-OBSERVABILITY |
| Private queue slice, ready/stop/done, locks | Реализация FIFO/HOLD | Детали под REQ-001–005; capacity/pointers/cancellation остаются существенными L-003/L-005, без отдельной нормы для каждого поля |

### Прежние требования → текущие адреса и остаток

Полный исходный каталог: `spec/archive/t-22. async-bus/`, версии requirements/AC/CON/final/fixes на B
зафиксированы в manifest. Нормативные владельцы ещё не сняты.

| Источник / пункты | Итог |
|---|---|
| requirements п.1/2/13/16; AC HAPPY.1/2/10, EDGE.1/2/7/9; CON router/накопление/без drop | REQ/AC-001, L-001/004/005. Q7 drop и stale «bounded» в CON «Структура» заменены явным финальным HOLD п.13; это не новая обязанность ограничивать очередь |
| requirements п.4/5/8/9/20/21; AC HAPPY.3–6/9/14, EDGE.6; CON worker chain/no public hops | REQ/AC-002/CON-001; business часть п.4/9 → orders/positions. Causal order ограничен одной queue/handler, multi-symbol/durable pgqueue не реализованы |
| requirements п.11/12; AC HAPPY.11, EDGE.2/12; CON facade owner | REQ/AC-003, GAP-002; Restore/LoadHeld и startup/finalization — ST-POSITIONS/ST-ROBOT-LIFECYCLE |
| requirements п.14/23; AC ERR.2–5/7/8; CON critical/no-log-and-continue | REQ/AC-004 в части error propagation; происхождение Critical/persistence и recovery — ST-ORDERS/ST-POSITIONS. onFatal/per-worker guard пределы GAP-003 |
| requirements п.12; AC HAPPY.12/ERR.6; CON shutdown-before-finalization | REQ/AC-005 в области bus API; production chain/recovery оставлены L-006 и переданы robot-lifecycle. GAP-001/003 сохраняют concurrent/cancel пределы; полный historical oracle не объявлен выполненным на B |
| requirements п.3/6/7/10; AC HAPPY.7/8, EDGE.3/4/5/8/10/11, ERR.1 и доменные части ERR.2–7 | Segment/store/RequestID/position snapshot/decision freshness → ST-ORDERS/ST-POSITIONS/ST-LIVE-STRATEGIES. Ack/inline граница CON-001; результаты соседей завершены в MIG-008/MIG-011/MIG-014 |
| requirements п.15, AC HAPPY.13; CON metrics | Владелец ST-OBSERVABILITY. Вызовы metric hooks найдены; гарантия точного gauge/durable applied здесь не создаётся |
| requirements п.17–19/22; CON pgqueue/per-symbol/multi-account exclusions | Будущие/отложенные дельты. Нет фиктивных SPEC_ONLY/GAP за нереализованный pgqueue или изменение strategy state |
| `final-verification.md`, `fixes-and-updates.md`, events unit sources | Историческое подтверждение/исправления, не запуск тестов на B; финальное число AC в тексте не используется как доказательство покрытия. Sequential tests не проверяют указанные конкурентные schedules |
| `docs/robot/event-bus.md` §1–3a; `.claude/skills/domain/async-bus.md`; T-26 `requirements.md` | CODE_DIFF GAP-004: docs misattribute dedup/account/wiring. Совпадающая operational информация — navigation; метрики T-26 остаются ST-OBSERVABILITY |

InMemoryBus имеет отдельную offline обязанность REQ/AC-006; T-21 requirements п.4/7/24a и CON V-21,
T-22 fixes M3 → сохранённый harness. Его trading/report semantics переданы ST-SCENARIOS/ST-OFFLINE.
Первоначальное исключение по рабочему rg исправлено после Git-поиска на B; вход сохранён в evidence sources/. CODE_ONLY GAP-003 фиксирует существенные context/callback пределы, CODE_DIFF GAP-001/002/004
сохраняют прежние ожидания. Все 6 итоговых обязанностей имеют обратные кодовые/spec основания;
соседний остаток не объявлен покрытием этого этапа.

## MIG-008 / ST-ORDERS / order-management

Исходная область task-9.1 на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Область: placement/executor, order-state/recovery, decimal quantities, неизвестный исход и persistence.
Источники исследуются вместе с identity, trade accounting и position lifecycle consumers.
Транспортные и event-delivery ограничения не считаются подтверждением orders.

[Inventory и hashes](evidence/orders-20261009/sources-B.json), [тексты](evidence/orders-20261009/sources-B.zip),
[рабочий разбор и остаток](evidence/orders-20261009/semantic-review.md). Состояние выполнения — в status.

| Вход / режим | Обязанность / адрес источника на B | Граница переноса |
|---|---|---|
| Live facade → Executor.Place / PlaceRetry | RequestID dedup, outcomes, comment, persist; executor.go и facade.go | Orders; scope/ref consumes identity; status/cleanup → ST-POSITIONS |
| Standalone PlaceOrder | `internal/trading_system/strategies/filtered_trend_v1/strategy.go:placeOrder` → orderPlacer | Прямой int API вне Executor; стратегические решения → ST-LIVE-STRATEGIES / ST-OFFLINE |
| Offline recording placer | `cmd/strategy_comparison_tests/filtered_trend_v1/main.go:runBacktest` | Исследовательский consumer, не broker placement; ST-SCENARIOS |
| Place/live/GetOrders quantity | types/order_quantity.go, executor, real_order_streaming.go, di/robot_process.go | T-58 r4 реализованная дельта; отсутствие/zero/max/failure в orders |
| Live/replay order-state | order_stream_handler.go → position/order_apply.go | O-only identity у MIG-002; переходы/ordering → ST-POSITIONS; apply error stop не доказан |
| Обычный GetOrders / coordinator catch-up | ReconcileFromOrders / ReconcileFromOrdersForCatchUp | Отличаются retry и unattributed oracle; полнота/gates → ST-RECONCILIATION |
| Symbol/position recovery | book_recovery.go:RestorePositions, mergeLocalOrdersByPositionID, reconcileOpenClosing | Отдельный алгоритм, local synthesized status и повторный read; не тот же live путь |
| Order quantity persistence/read | store/order_store.go, order_identity_store.go, finam_order.go | Cumulative максимум и presence; не сумма trade facts и не гарантия net position |
| Durable attempts / fallback | T-69 task.md; T-74 → будущая T-75 | Будущие дельты; не заявлены реализованными на B |

### Прежние требования orders → текущие адреса

Все версии ниже — полные тексты B в sources-B.zip; номера T-N сокращены только внутри строки,
где указан полный каталог. Кандидат — `spec/contracts/order-management/r01.md`, все пункты ревизии 1.
Исторические тесты/вердикты показывают завершённость поставок, не runtime PASS на B.

| Прежний источник / обязанность | Перенос, замена и неперенесённый остаток |
|---|---|
| `spec/archive/t-21. robot-refactoring/requirements.md` 12a–g, AC HAPPY.3/17, EDGE.12/13, RACE.1, ERR.1/7; CON executor/persist/short lock | ORDERS-REQ/AC-001/002, CON-001; async publication request/result заменена inline T-22. Success=принятие+persist сохранён, final open из result заменён T-32. Unknown transport failure ограничен GAP-001, scope/alias — identity |
| Тот же T-21 requirements 26a, AC EDGE.15–19, recovery CON | ORDERS-REQ/AC-008, L-004: local draft restore, no-work skip, broker classification. Позднейшие T-27/31/32/43/65 уточняют held и apply ordering. Persistent status/audit 25a/26/26b–g → ST-POSITIONS; startup → ST-ROBOT-LIFECYCLE |
| `spec/archive/t-22. async-bus/requirements.md` 4–9/14, AC HAPPY.3–6, EDGE.3/4, ERR.1/3/5/7/8; constraints inline executor / error ownership | ORDERS-REQ/AC-001/002/009; delivery/FIFO и fatal propagation уже EVENTS-REQ/AC-002/004. Position pending/result correlation и его очистка → ST-POSITIONS. П.12 — lifecycle bus, не источник placement нормы |
| `spec/archive/t-27. persistent-closing/requirements.md` 10–13, AC HAPPY.4/5 и EDGE recovery | ORDERS-REQ/AC-008: close priority, active без reissue, latest matching, no-work skip. П.6 closing до RPC заменён T-43; п.7 closed из result заменён T-32; п.15 только следующий рестарт заменён фоновым recovery T-32. Status/audit 1–9 → ST-POSITIONS; логи 14 → ST-OBSERVABILITY |
| `spec/archive/t-30. runtime-run-fixes/requirements.md` 9/Q6, AC HAPPY.5/EDGE.6/ERR.1, CON retry; plan.yaml resolved MINOR-2 | ORDERS-REQ/AC-009: 4 total calls и 200/400/800 ms. Неоднозначное «3 попытки» требований разрешено plan, не новый GAP. Lease/owner/metrics-port 1–8 → ST-ROBOT-LIFECYCLE/ST-OBSERVABILITY |
| `spec/archive/t-31. order-restoration-refactoring/requirements.md` 1–9 и AC/CON recovery | ORDERS-REQ/AC-008: open без snapshot evidence не phantom. П.2/3 closing→failed заменены T-43 на revert+error; отсутствие заявок не равнозначно terminal отказу. Схема/API no-change — историческая граница задачи, не вечный запрет |
| `spec/archive/t-32. position-manager-refactoring/requirements.md` 17/18/26–29; AC HAPPY-OPEN.3, HAPPY-RESTORE.4–6, EDGE-RESTORE.7, HAPPY-STREAM.3–8, EDGE-STREAM.1–3; CON single-author/write-through | ORDERS-REQ/AC-005/006/007/008, GAP-003. Fill precision/absence усилены T-58; typed attribution заменена T-63/T-74 (identity). Partial close→open заменён T-34 п.19. Active/settled opening противоречие сохранено L-003 |
| Тот же T-32 requirements 1–7, 8–16, 19–25/30/31 и остальные AC/CON | Risk/size → ST-RISK/ST-TRADES; position status/held/pending → ST-POSITIONS; readiness/convergence → ST-RECONCILIATION; provider/reconnect → MIG-006; метрики → ST-OBSERVABILITY. Порядок реализации исторический, не новая runtime норма |
| `spec/archive/t-34. trade-stream-metrics/requirements.md` 4/8/12/14/15/19 и §10 decimal, AC EDGE.5/13, CON separation/status-trade | ORDERS-REQ/AC-002/003/005/007, CON-001; closed без ожидания trades и decimal order ingress. Trade facts/атомарность/комиссии/PnL/size/финальная сходимость и прочие AC/CON → ST-TRADES; readiness → ST-RECONCILIATION/ST-OBSERVABILITY |
| `spec/archive/t-42. bugfix-stream-closing-reconcile/requirements.md` баги 2/3; AC HAPPY.1–6, EDGE.1–3, ERR.1–3; CON matching/evidence | ORDERS-REQ/AC-002/005/006. Cross-namespace O/E match заменён typed identity T-63 и O-only T-74, не текущий oracle. Передача сырого ExecId diagnostics сохранена. Live write-through error log ограничен GAP-002, сегмент/canonical state → ST-POSITIONS |
| Тот же T-42 баг 4, AC HAPPY.7/EDGE.4/5 и CON cadence/jitter/log | ST-OBSERVABILITY и ST-ROBOT-LIFECYCLE; наличие `confirmChanged` само по себе не доказывает decimal value dedup или точный interval. Этот handoff остаётся обязательным у соседей |
| `spec/archive/t-43. bugfix-fix-closing/requirements.md` T-2/T-3/T-4, AC HAPPY.4/5, EDGE.3/4/6, ERR.1–4/6/7; CON facade retry и local fallback | ORDERS-REQ/AC-008/009, L-001/002. Отсутствие broker side effect не проверяется (GAP-001); helper error не доходит до live stop (GAP-002). T-1/T-5, AC HAPPY.1–3/EDGE.1/2/5/STREAM-CLOSE/ERR.5 → ST-POSITIONS с заменой guards T-65. Retry logs EDGE.8 → ST-OBSERVABILITY |
| `spec/backlog/t-58. decimal-filled-quantities/requirements.md` r4 REQ-001/002, AC HAPPY-001/ERR-001/003, CON-002/004 | ORDERS-REQ/AC-003/004/005, CON-001: exact decimal, numeric domain, SQL без typmod и DOWN отказ. Units/step → ST-REFERENCE/ST-RISK, close sizing → ST-TRADES, не округлять filled к торговому шагу |
| Тот же T-58 REQ-003, AC ERR-001/002, CON-005, COR-001/COR-002 final-verification | ORDERS-REQ/AC-004: typed Place outcome, live process StopCancel, GetOrders source error. Политика дальнейшего catch-up → ST-RECONCILIATION; durable attempt journal не реализован |
| Тот же T-58 REQ-004/005/006, AC EDGE-001/002/COMP-001, CON-001/003 | ORDERS-REQ/AC-005, CON-001: max/absence/zero, atomic evidence+payload, независимый read/recovery; order fill не суммируется с trades. Исторические DB/race evidence сохранены, повторный запуск не заявлен |
| `spec/t-65. close-order-stream-race/requirements.md` r3 REQ-INV-003, REQ-CONC-003 и EVD-013/014; final-verification | ORDERS-REQ/AC-002/006/008, CON-001 как consumer boundaries. Остальные status ordering/transition/audit/cleanup AC/CON → ST-POSITIONS; trade retry/read models → ST-TRADES. EVD-013/014 подтверждают незакрытые attempts/escalation; исторические 58 AC не присваиваются orders |
| `spec/t-74. order-identity-diagnostics/task.md` COMPLETE, O-only и snapshot preflight | ORDERS-REQ/AC-006/008; typed identity владелец MIG-002. Live missing O ignore, GetOrders missing O preflight error; T-75 fallback остаётся будущим. Поля логов → ST-OBSERVABILITY |
| `docs/robot/{executor,order-management,position-book,store,broker-id-contract}.md` и domain skills | Совпадающие нормы имеют указанные owners; устаревшие single executor/partial close/resolver копии GAP-004; identity ограничения не дублируются. Полезные operational сведения сохраняются, старые owners ещё не сняты |
| `spec/backlog/t-69. durable-placement-attempts/` и T-74→T-75 | Будущая delta, не SPEC_ONLY defect за ещё не обещанную реализацию. T-69 task.md явно ждёт SPEC-03; T-75 отдельного artifact на B нет |

### Обратная карта и технические границы

ORDERS-REQ/AC-001 ← executor Place/PlaceRetry + bound placer, T-21/T-22/T-43.
ORDERS-REQ/AC-002 ← executor persist/ref + facade, T-21/T-32/T-65.
ORDERS-REQ/AC-003 ← types decoder + три ingress, T-58 exact representation.
ORDERS-REQ/AC-004 ← typed quantity production handoffs, T-58 r4.
ORDERS-REQ/AC-005 ← identity/order SQL + read models и migration, T-58.
ORDERS-REQ/AC-006 ← order_apply + handler + broker reader, T-32/T-74.
ORDERS-REQ/AC-007 ← classifyOrder/applyCloseFilled, T-32 с replacement T-34.
ORDERS-REQ/AC-008 ← book_recovery, T-21/T-27/T-31/T-43/T-65.
ORDERS-REQ/AC-009 ← facade/read loops/brokerretry, T-30 resolved MINOR-2/T-43.
CON-001 связывает boundary ownership, exact persistence и отсутствие distributed transaction.

`seen`/короткий mutex, DTO helpers, `lastMatchingOrder`, backoff constants и SQL projection —
механизмы этих обязанностей; самостоятельный REQ на каждый helper не создаётся. Standalone int
placer/research recorder включены L-005, не пропущены по имени каталога. T-40 отдельного spec
в сохранённом inventory B не найден: typed lookup replacement обоснован имеющимися T-42/T-74 и identity,
не восстановлен по догадке. Метрики/log fields, lifecycle gates и position transition internals
не объявляются проверенными этой миграционной единицей.

## MIG-009 / ST-TRADES / trade-accounting

Исходная область: trade stream/GetTrades → attribution/ledger → aggregate/recovery/close sizing.
Source snapshot B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Входы: `internal/trading_robot/position/{trade_apply,trade_recovery}.go`,
`internal/store/finam_trade.go`, trade stream adapters/handler и process DI.
T-34/T-40/T-53/T-58/T-65 и поздние дельты проверяются по фактической реализации B.
Исторические order fill и status не заменяют trade facts; net-сверка принадлежит следующему домену.

Состояние: COMPLETE на B; EV-TRADES-001 PASS static; [183 входов](evidence/trades-20261009/sources-B.json),
[рабочий смысловой разбор](evidence/trades-20261009/semantic-review.md).
Подготовлен [кандидат r01](../../contracts/trade-accounting/r01.md).
Таблица фиксирует покрытие на B и явные передачи соседям; актуальность на T проверяется в ST-FINAL.

| Исходный элемент B | Кандидат / решение |
|---|---|
| T-34 `spec/archive/t-34. trade-stream-metrics/requirements.md` п.3/10, AC HAPPY.3/4, EDGE.8/11/12, CON §1/2 | TRADES-REQ/AC-001/002; canonical account/content guards → identity/r01. Старый permissive Side и trade_id-only dedup заменены scoped baseline. Raw intake до attribution не реализован; T-53 proposal — будущая delta |
| Тот же T-34 п.5–8/11/12, AC HAPPY.5–8, EDGE.1–4/9/10/13, CON §3/4 | TRADES-REQ/AC-002/004/005, L-002/003/007/008. Отдельная запись metrics и replay no-op сохраняются как ограничения; GAP-TRADES-001 не отменяет T-65 запрет финансовых эффектов replay |
| T-34 п.14, AC ERR.1/5, CON §4 | TRADES-REQ/AC-003, CON-001. T-65 REQ-INV-004/CONC уточняет общий локальный линейный порядок; FIFO времени прихода из mutex не следует |
| T-34 п.15/19, AC EDGE.5/13, ERR.3/6, CON §4 | TRADES-REQ/AC-006 и L-004/005; GAP-TRADES-002/003. Grace и общая readiness → ST-RECONCILIATION/ST-OBSERVABILITY, проверены MIG-010/MIG-019 |
| T-34 п.16, AC HAPPY.9/10, ERR.2, CON §6 | TRADES-REQ/AC-007 и L-006; production catch-up отделён от legacy sync.Once. Источник окна: `internal/di/container.go:RobotProcessDependencies`; GetTrades bound reader — robot_process.go |
| T-34 п.1/2/17/18, AC HAPPY.1/2, EDGE.6/7 и LD.1–5, CON §5 | Сигнальные цены/size/admission/last-day → ST-POSITIONS/ST-LIVE-STRATEGIES/ST-RISK/ST-ROBOT-LIFECYCLE; trade формулы используют сохранённые цены. Точный split LD и история oracle приведены ниже |
| T-34 п.4/9/13/20/21, CON §2/7; docs/skills | Schema compatibility → TRADES-REQ/AC-009; fractional quantity, docs и metric consumers распределены ниже. Order quantity уже ORDERS-REQ-003/005; accounting formula TRADES-005; наблюдаемость → ST-OBSERVABILITY. История отбора ниже |
| `spec/backlog/t-58. decimal-filled-quantities/requirements.md` scope/close sizing | TRADES-REQ/AC-008, L-007/009; exact order filled не означает произвольную scale trade.size и не заменяет order-based размер закрытия |
| `spec/t-65. close-order-stream-race/requirements.md` REQ-COMP-007, REQ-OBS-004, EVD-006 и CONC | TRADES-REQ/AC-001/002/003; no-op compatible replay, отказ без parent, recheck после retry. Residual trade-before-order относится к будущему inbox T-53 |
| `spec/backlog/t-53. commission-external-trades/proposal.md` BACKLOG/PROPOSAL, фазы A/B/C | Будущие raw inbox/late attribution, commissions/net PnL; не импортировать текущие WIP REQ/AC с иного среза. Утверждение proposal «decimal prices» не меняет фактический float B |
| T-35 account-streaming; T-39 position-capital-dashboards | Account state/capital/metrics → ST-RECONCILIATION/ST-OBSERVABILITY; T-39 не является реализацией grace-сверки из старых комментариев T-34 |

Обратные связи: TRADES-001 ← converter/attribution/handler; 002 ← finam_trade InsertOutcome;
003 ← position lock/retry/DI callbacks; 004/005/006 ← recalcPosition/computeTradeLens/syncMismatch;
007 ← trade_recovery + production reader/coordinator; 008 ← onCloseSignal/fillBreakdown.
CON-001 связывает store commit, local lock, derived metrics и coordinator.
Функции/helpers не выделены в отдельные нормы без самостоятельного потребителя.
GAP-TRADES-001…005 RECORDED; прежние нормативные копии сохранены в GAP-005.

### Завершение двунаправленного прохода на B

| Источник / обязательство | Отбор / передача и граница |
|---|---|
| T-34 REQ 1/2/17/18, HAPPY.1/2, EDGE.7, CON §5 | Цена решения universal_classic → book CreatePosition/SetSignalExitPrice, RevertClosing сохраняет её: ST-LIVE-STRATEGIES/ST-POSITIONS. TRADES-005 только потребляет уже записанную цену. Остальные стратегии не получают выдуманной обязанности universal_classic |
| T-34 EDGE.6, CON §5 дробный quantity | Risk/open admission → ST-RISK/ST-POSITIONS; decimal placement → ORDERS-REQ/AC-001/003. Отказ open при size<=0 не переносится на close: L-009 отдельно сохраняет отсутствие close guard |
| T-34 REQ 3/4/9, EDGE.12, CON §2 | TRADES-002/009 и identity/r01: immutable scoped ledger и schema compatibility, NOT NULL/index. Отсутствие цены в order payload/market placement — ORDERS-001. Старый trade_id-only UNIQUE заменён account+trade_id T-63; SQL typmod trade.size остался прежним L-007 |
| T-34 REQ 5–8/11–13, HAPPY.5–8, EDGE.1–4/9/10/13 | TRADES-002/004/005/009, L-002/003/007. Отдельный классификационный проход без записи признан необязательным в fixes §8.9: производная классификация на recalc, не дополнительный эффект на MarkOpen. Crash/replay предел — GAP-001 |
| T-34 REQ 10, HAPPY.3/4, EDGE.8/11, ERR.4, CON §1 | TRADES-001/002 и identity/r01. Старый best-effort fallback после любой lookup error заменён typed conflict/scope guards; strict refusal не смягчается. Новые trades без attribution теряются, будущая T-53 сохраняется как delta |
| T-34 REQ 14, ERR.1/5, CON §4 serialization | TRADES-003/CON-001; T-65 REQ-INV-004/CONC/COMP-007. Local mutex+recheck, не межпроцессный lock и не FIFO. Own bounded insert loop принят fixes §9.6; отсутствие FIFO — §8.6 и GAP-005 |
| T-34 REQ 15/19, EDGE.5/13, ERR.3/6, CON §4 convergence | TRADES-006/L-004/005/010, GAP-002/003/004. Историческая deferred grace не реализуется автоматически от существования GetTrades; ST-RECONCILIATION получает отдельный handoff closed coverage/repair и budget<=grace |
| T-34 REQ 16, HAPPY.9/10, ERR.2, CON §6 | TRADES-007/L-006; legacy bounded GetTrades и production single-pass catch-up различены. Счётчики, retries и generation policy → ST-RECONCILIATION/ST-OBSERVABILITY; ledger coverage не доказывает net/financial repair |
| T-34 REQ 20/21, CON §7, fixes §7.1–7.5/8.1–8.8/9.1–9.7 | TRADES-003/006 определяют эффекты callbacks, формулы quality → TRADES-005. Метрики/labels/histograms/gauge lifecycle/lag/readiness dashboards и `/health/robots` → ST-OBSERVABILITY; stream reconnect → MIG-006; delivery queues → MIG-007. Deferred queue_depth, recovery_pending и coarse re-arm не считаются реализованными |
| T-34 REQ 22, LD.1, t46-impact D1/D2 | TRADES-009: process handler/book после Facade.Stop; termination/grace/shutdown → ST-ROBOT-LIFECYCLE. Доставка и допустимая attribution — явные предусловия |
| T-34 LD.2, t46-impact D4 | Цена форс-свечи 15:00 → ST-LIVE-STRATEGIES, запись на принятом close → ST-POSITIONS; финансовая разница с исполнением — TRADES-005, не ошибка сама по себе |
| T-34 LD.3, t46-impact D5 | Last-day gate до создания draft → ST-POSITIONS/ST-ROBOT-LIFECYCLE; отсутствие ledger — следствие отсутствия допустимой позиции, TRADES-001, не самостоятельная trade-календарная логика |
| T-34 REQ 23, LD.4, t46-impact D6 | Non-FILLED partial status → ORDERS-007/ST-POSITIONS; partial trade ledger не меняет status, TRADES-004/CON-001. Terminal FILLED закрывает без гарантии полноты; multi-close limit fixes §9.7/L-003 |
| T-34 LD.5, t46-impact D3, fixes §7.6 | Grace/recovery budget и cluster/нагрузка → ST-RECONCILIATION/ST-OBSERVABILITY; ночной gate Runner.converge → ST-ROBOT-LIFECYCLE. Одноразовые/событийные пути не объявляются gated этим правилом |
| T-34 CON «Компоненты», «Тестирование», «Область изменений» | DTO/interfaces/расположение файлов — детали механизма уже отобранных обязанностей; test intentions — способы проверки, не выполненный runtime PASS. Исторические тесты и ограничения сохраняются в source archive |

Полные пути T-34 в таблицах — `spec/archive/t-34. trade-stream-metrics/{requirements,acceptance_criteria,constraints,fixes-and-updates,t46-impact}.md`.
Это разбор всех 23 финальных REQ, HAPPY.1–10, EDGE.1–13, LD.1–5, ERR.1–6 и существенных CON;
handoff не объявляется завершённой нормой соседа. Непокрытых элементов без адресного решения не осталось.

История источников: final-verification T-34 датирована фазами 6–7 и сама направляет к fixes/checkpoints 8/9;
phase-9 сообщает закрытые corrections и известные coarse re-arm/multi-close/FIFO ограничения.
T-35 final-verification повторно принимает A/B/C account reducer, не торговые агрегаты.
T-39 final-verification содержит два MAJOR и направляет в phase-7; checkpoint_phase-7 сообщает corrections,
поэтому сам архив не принимается за финальный PASS. Детальная актуальность этих наблюдательных норм
передана ST-OBSERVABILITY. T-32 close-size источники сохранены отдельно, их terminal-close oracle
заменён T-34 только в явно изменённой части. T-53 proposal BACKLOG, T-58 и T-65 завершённые дельты
рассматриваются по области, не дают общего PASS trade-accounting.

Обратная карта итоговых пунктов:

- TRADES-REQ/AC-001 ← live converter/handler, apply attribution, T-34 REQ 3/10, typed identity/T-74.
- TRADES-REQ/AC-002 ← store InsertOutcome, T-34 REQ 3/16 и T-65 REQ-COMP-007.
- TRADES-REQ/AC-003 ← shared lock/insert retry/DI, T-34 ERR.1/5, fixes §8/9, T-65 CONC.
- TRADES-REQ/AC-004 ← recalc triggers/classifier/closed guard, T-34 REQ 8/11–13.
- TRADES-REQ/AC-005 ← computeTradeLens/vwap, T-34 REQ 3/5–7 и R4.1.
- TRADES-REQ/AC-006 ← syncMismatch/closeOrderFilled/callbacks, T-34 REQ 15/19 с GAP-002/003/004.
- TRADES-REQ/AC-007 ← trade_recovery, DI reader/container, T-34 REQ 16 и production catch-up.
- TRADES-REQ/AC-008 ← book close size + fillBreakdown, T-32 и scope T-58; не будущая T-76.
- TRADES-REQ/AC-009 ← process DI/Facade.Stop/handler/store SQL/DDL, T-34 REQ 9/22 и LD.1.

Технические границы: direct store APIs не являются обходным production recalc; Git B callers
UpdatePositionMetrics ведут только через recalcPosition, вызываемый новым trade и terminal close.
Legacy sync.Once не имеет production caller; его наличие сохраняется L-006 без объявления актуальной
production гарантией. Retry constants/DTO/backoff helpers и SQL projection не создают отдельный REQ.
Trade.size precision, отсутствие multiplier/commission, permissive converter, current-ref multi-close,
fixed reader window и <=0 close result сохранены как фактические пределы, не нормы сохранения дефекта.

## MIG-010 / ST-RECONCILIATION / account-reconciliation

Состояние: COMPLETE на B; EV-RECON-001 PASS static. Source snapshot B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
[243 входа и hashes](evidence/reconciliation-20261009/sources-B.json),
[полные исходники](evidence/reconciliation-20261009/sources-B.zip),
[рабочий разбор](evidence/reconciliation-20261009/semantic-review.md).
Область: account frames/normalization/reducer/store, catch-up generation/read/apply/coverage,
freshness evidence и фактическое подключение net/admission consumers.
T-35/T-39 — исторические account/metrics источники; T-50/51/52/53 и T-41 требуют разделения
внедрённых hooks и будущих норм. Источник B не подменяется текущими WIP T-73 и соседних задач.
Кандидат [r01](../../contracts/account-reconciliation/r01.md) подготовлен; VAL-DOMAIN-RECONCILIATION PASS static, runtime NOT_RUN.
Carryover: MIG-006 generation publisher/transport, MIG-008 order outcomes,
MIG-009 held-only coverage и ограничения closed aggregate repair/readiness.

### Двунаправленная карта B

| Источник / вход | Отбор и границы |
|---|---|
| `spec/archive/t-35. account-streaming/requirements.md` п.1–3/15, AC HAPPY.1/5, EDGE.5/7, CON streaming/types/normalization | RECON-REQ/AC-001; actual adapter → frame → reducer. Unary GetAccount не seed-ит reducer. Transport life/reconnect → MIG-006; MCT игнорируется только как ветка, не весь account |
| T-35 п.8/11, HAPPY.3, EDGE.1/2/3/6, CON thresholds | RECON-REQ/AC-002, L-003/GAP-RECON-001. Threshold absolute; position current_price не trigger. Multiset для equal sort keys не доказан; reference-data symbol normalization не подменяет identity элементов среза |
| T-35 п.7/9–12, HAPPY.2/4/7, ERR.2, CON single writer/atomicity | RECON-REQ/AC-003, CON-001, L-005/006. Own event+snapshot transaction; retention отсутствует; несколько процессов не координируются worker mutex. Unknown commit не объявляется гарантированным rollback |
| T-35 п.13/14, HAPPY.6/7, EDGE.4/6, ERR.5, CON hydration | RECON-REQ/AC-004; snapshot self-heal только missing; отдельный MAX(seq). Ошибки hydrate — GAP-RECON-002 CODE_ONLY, stale existing snapshot — L-006. Happy oracle не ослабляется ради отказного fallback |
| T-35 п.4–6, HAPPY.1/8, ERR.1, CON provider/reconnect | RECON-REQ/AC-007 как lifecycle consumer; фактические transport loops и известные GAP принадлежат MIG-006. Provider ожидает reducer ack, но не гарантирует сохранение каждого промежуточного кадра |
| T-35 п.16, HAPPY.9, CON readiness | RECON-REQ/AC-007 и L-001/004; AccountStreamOK отдельно от Fresh/catch-up/net. Наблюдаемость /readyz/liveness/metric labels → ST-OBSERVABILITY, а не доказанная risk admission gate |
| T-35 ERR.3/4, CON DI/start/stop | Process builder account validation/main validateEnv, finamClient presence gate → ST-ROBOT-LIFECYCLE/ST-INTERFACES; RECON-007 потребляет уже bound account. Offline commands без credentials не получают обязательного stream |
| T-35 п.17, CON bus-type | `internal/events/account_event.go` существует, публикация разрешена spec как optional. Runtime publisher не требуется для журнала; event-delivery владеет шиной, будущие risk consumers не объявляются подключёнными |
| T-35 fixes A/B/C и повторный final-verification | A поля MC/FORTS → RECON-001/002; B LIMIT → RECON-004; C NUMERIC без typmod/materialized columns → RECON-001/003/004. Завершённость подтверждена историческим повторным verdict, не названием archive |
| `spec/backlog/t-50. net-position-reconciliation/proposal.md` ранний account catch-up | RECON-REQ/AC-006/007 для фактического coordinator/DI: sequential sources, singleflight только in-flight, errors/incomplete, budget/context. Spec остаётся BACKLOG/PROPOSAL; внедрённое подмножество не закрывает все обещания раннего этапа (cache/transport barriers/targeted reads) |
| T-50 §Typed account-state read/freshness | RECON-REQ/AC-005, L-001/004/007: frame/ack/clone/identity hooks реализованы. TTL/max-age/admission, broker watermark, publication protocol T-59 — будущая delta, не действующая гарантия. Receiver time после vendor raw queue ограничен MIG-006 |
| T-50 T1…net/gates/watermark/periodic; T-51 protections; T-52 lifecycle | Будущие дельты. Путь AccountState.Positions сейчас используется для Changed/serialization/notional; подписанного broker-net comparator/admission consumer не найдено. Существующий order-based gate book/runner → ST-POSITIONS/ST-ROBOT-LIFECYCLE, не full net gate |
| `spec/t-41. price-stream-staleness-closing/` managed runtime/generation | Publisher ещё будущий по MIG-006; SetAccountGenerationIdentity не имеет production callers. RECON-005 локально поддерживает заданные generations, но нулевая identity не доказывает live reconnect fencing |
| T-58/T-65/T-74 order/read/apply contracts | Sources через MIG-008/009: read/apply errors и O-only preflight; local position ordering не даёт snapshot atomicity между sources. SourceIncomplete и held coverage остаются отдельны от closed financial completeness |
| `spec/archive/t-39. position-capital-dashboards/` notional/metrics | `reducer.emitStateMetrics/emitPositionNotional`: account gauges до dedup/write, normalized symbol netting, price_step checks, branch clear → ST-OBSERVABILITY. Metadata supply → MIG-004. Эти scalar gauges не используются как canonical risk-state read |
| T-35 CON testing/files/modules | Способы исторической проверки и заменяемое размещение функций; соответствующие обязанности уже адресованы выше. Runtime tests не исполнялись; не создают дополнительных REQ только по имени файла |

Обратная карта:

- RECON-REQ/AC-001 ← FromProtoResponse/Serialize/Deserialize, T-35 п.3/9/15, corrections A/C.
- RECON-REQ/AC-002 ← Changed + reducer dedup, T-35 п.8/11, corrections A и GAP-001.
- RECON-REQ/AC-003 ← processFrame + SaveEventAndSnapshot/inTx + DDL, T-35 п.7/9–12.
- RECON-REQ/AC-004 ← repository read/hydrate, T-35 п.13/14, correction B, GAP-002.
- RECON-REQ/AC-005 ← frame/ack/generation lock/read copy, частичный T-50 read API.
- RECON-REQ/AC-006 ← coordinator.go + production config, частичный T-50 ранний catch-up.
- RECON-REQ/AC-007 ← RobotProcess Start/Close/callbacks/sources, T-35 lifecycle и T-50.

Полнота: все 17 финальных REQ T-35, HAPPY.1–9, EDGE.1–7, ERR.1–5 и существенные CON разобраны.
CON-001 объединяет необходимые границы single writer/transaction/freshness; 8 ограничений адресуют
неподключённые consumers, permissive input, sort-key, gauges, hydrate/commit, self-heal, ctx/ack и budget.
GAP-RECON-001/002 RECORDED; carryover GAP-TRADES не создаёт дубли. Отдельных spec T-63/T-73 на B
не найдено; scoped identity опирается на MIG-002, не на нынешний WIP.
Хелперы сортировки/SQL projection/DTO и read methods без consumer не превращены в самостоятельные
обязательства. Отдельной universal net-сверки из наличия namespace account_reconciler не выводится.


## MIG-011 — position-lifecycle / ST-POSITIONS

Состояние: COMPLETE на B; task-12.1 завершена. Срез B: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Входы: [sources-B.json](evidence/positions-20261009/sources-B.json), 326 файлов;
доступные тексты — sources-B.zip рядом. Это inventory, не утверждение полного разбора.
Рабочие выводы: [semantic-review.md](evidence/positions-20261009/semantic-review.md).
Область: signal → draft/opening → placement result → order/trade apply → recovery,
committed transitions и audit, canonical indexes, pending ownership, междоменные gates.
MIG-008/009/010 поставляют order/trade/account факты; risk sizing и robot worker lifecycle
передаются ST-RISK/ST-ROBOT-LIFECYCLE. Контракт и двунаправленная карта приведены ниже;
VAL-DOMAIN-POSITIONS / EV-POSITIONS-001 PASS static, runtime NOT_RUN. Нормы не опубликованы.

### MIG-011 — смысловая карта и обратное покрытие

Кандидат: [position-lifecycle/r01](../../contracts/position-lifecycle/r01.md), 8 REQ/8 AC/2 CON,
7 ограничений. Источники всех строк — B, доступные тексты sources-B.zip; нормы ещё не опубликованы.

| Источник / исходная обязанность | Итог разбора |
|---|---|
| `spec/archive/t-21. robot-refactoring/requirements.md` п.10/12c/25/26, AC draft/pending/audit; corrections 26a | POSITIONS-REQ/AC-001/003/004/006. Старое accepted→open заменено T-32 для live opening; local draft exception 26a(i) сохранён L-003. Изменение layout/имён PM не отдельная норма |
| T-21 п.26a(i…vii), 26b…g; `docs/robot/position-book.md` recovery/store | REQ/AC-004/006, L-002/003/007. Local-first, broker classification, rollback/audit, time fallback. GAP-POSITIONS-002 сохраняет отличие памяти после failed; никакого silent восстановления старого oracle нет |
| `spec/archive/t-23. position-manager-refactoring/requirements.md` п.1…6/13…17: book/segment, v1 per robot/symbol, N5, restart | REQ/AC-001/002/008, CON-001/002. Доменная предпосылка одного held не DB unique guarantee; pendingPos и bySymbol не net aggregation. Синхронные подписки исторически заменены T-22 |
| T-23 п.7…12: facade/fatal, DI/run/metrics | REQ/AC-008. Регистрация/очередь — MIG-007; общая сборка/run termination — ST-ROBOT-LIFECYCLE; метрики/labels — ST-OBSERVABILITY. Старая многоподписная доставка не выдана за текущую |
| `spec/archive/t-22. async-bus/requirements.md` inline worker, RequestID, result, critical/noncritical, Stop | REQ/AC-003/008, CON-002. Книга не публикует execution.request; facade вызывает shared Executor. Routing/drain/backpressure уже MIG-007; persist/RPC unknown — MIG-008/L-005 |
| `spec/archive/t-27. persistent-closing/requirements.md` close transient и held/recovery | REQ/AC-002/004/006. MarkClosing до placement заменён T-43; closing blocks open сохраняется. Выбор latest side/time и active/filled recovery сохранён; не durable attempt resolver |
| `spec/archive/t-30. runtime-run-fixes/requirements.md` п.9: restore retry и cancellation | REQ/AC-006/008, L-007. GetOrders до 4 attempts, transient classifier, 200/400/800ms; прочие run/restart obligations → ST-ROBOT-LIFECYCLE |
| `spec/archive/t-31. order-restoration-refactoring/requirements.md` п.1/4…9 | REQ/AC-006: open без заявок keep, active held, local draft. П.2/3 closing→failed заменены T-43 RevertClosing→open+error, старые тексты сохранены. Idempotent add без обновления snapshot ограничен GAP-POSITIONS-001 |
| `spec/archive/t-32. position-manager-refactoring/requirements.md` п.1…7/13 | REQ/AC-001/002: risk до draft уточнён T-34; risk implementation/price-capital hints → ST-RISK, размер закрытия → MIG-009. Не переносим ранний int64 поверх decimal T-34/T-58 |
| T-32 п.8…18, AC OPEN/CLOSE/STREAM/RESTORE state matrix | REQ/AC-003…006, CON-002. Opening before placement, fill author, terminal monotonicity. Settled/active partial — GAP-ORDERS-003, close quantity semantics обновлены T-34. Draft local exception — L-003 |
| T-32 п.19…23 (light startup/convergence), п.24…31 (stream/fallback) | REQ/AC-006/007/008; order transport — MIG-006/008, process catch-up — MIG-010. Gates identity completeness не net/freshness. Смена snapshot не атомарна across positions, L-007 |
| `spec/archive/t-34. trade-stream-metrics/requirements.md`, fixes-and-updates, T-58 decimal contracts | REQ/AC-001/002/005, CON-002. Persist size/signal prices; financial fields принадлежат MIG-009. Status closed и financial completeness различны; GAP-TRADES не дублируются. Partial fill precision — MIG-008 |
| `spec/archive/t-42. bugfix-stream-closing-reconcile/requirements.md` п.1…9 | Attribution O/E и early segment — MIG-002/008; process fact после facade Stop — REQ/AC-008. Исторический cross-field OR matching заменён typed/O-only profile T-74 |
| T-42 п.10…12: logs/default interval/jitter | ST-OBSERVABILITY/ST-ROBOT-LIFECYCLE; recovery helpers рассмотрены как consumers. Log dedup не evidence полноты и не причина сохранить ошибку coherence |
| `spec/archive/t-43. bugfix-fix-closing/requirements.md` T-1…5 | REQ/AC-002/003/005/006/008. Result-first closing, local fallback, facade retry, terminal revert. Unknown placement retry — L-005/MIG-008; background error не гарантирует fatal (GAP-ORDERS-002). T-65 усиливает same-status guard evidence и locks |
| `spec/t-65. close-order-stream-race/requirements.md` INV-001…008, FUNC-001…010 | REQ/AC-003…006/008, CON-001/002. Exact cleanup, terminal, acceptance/broker split, canonical outcome. GAP-POSITIONS-001/002 сохраняют coherence oracle вместо объявления всеобщего PASS |
| T-65 CONC-001…007, DATA-001…005; AC CONC-001…011, DATA-001…006 | REQ/AC-003/004/006/008, CON-001. Lock registry, row serialization, ordinary reads, borrowed vs committed, 12 runtime guard entries incl catch-up. Trade retry/read/replay → MIG-009; parent lock sources — store/account_scope |
| T-65 REC-001…005, ERR-001…006; AC REC/ERR | REQ/AC-003/006/008; same-effect cleanup, no broad lifecycle prune, missing/conflict/infrastructure distinction. Trade ERR-006…008 → MIG-009; unknown placement/order error → L-005/GAP-ORDERS-002 |
| T-65 COMP-001…007; AC COMP-001…007/SEC-001 | REQ/AC-003/004/008 и MIG-002/009. Production scoped, baseline raw fixtures только historical testing. AC-COMP-002 расходится с raw O predicate — GAP-POSITIONS-003. Test-only helper не объявлен проверкой production |
| T-65 OBS/NFR/DOC, соответствующие AC; CON архитектура/data/concurrency/lifecycle/errors/security/test/docs | CON-001/002 и ограничения, metric/log handoff ST-OBSERVABILITY. Runtime tests не выполнялись; schema no-change — историческая задача, не новая норма отсутствия будущих migrations. Размещение helper/test seams — детали реализации |
| `spec/backlog/t-48. independent-close-deadline-guard/proposal.md` | BACKLOG/PROPOSAL, L-006: persisted CloseDeadline и независимый guard отсутствуют. Текущий last-day/candle close → ST-LIVE-STRATEGIES/ST-ROBOT-LIFECYCLE; отсутствие будущего контракта не SPEC_ONLY выполненной задачи |
| `spec/backlog/t-51. reconciliation-protections/proposal.md`, `spec/backlog/t-69. durable-placement-attempts/` | Будущие protections/attempts; L-005/007. Gate/error/readiness не получает этих гарантий от existing mutex/retry. Нынешний WIP этих задач не источник поведения B |

Обратная карта:

- POSITIONS-REQ/AC-001 ← onOpenSignal, T-21/23/32, T-34 sizing; lastDay → reference-data supplier.
- POSITIONS-REQ/AC-002 ← onCloseSignal/fillBreakdown, T-23 N5, T-32/T-43.
- POSITIONS-REQ/AC-003 ← HandleExecutionResult/committed outcome, T-65 state/evidence matrix.
- POSITIONS-REQ/AC-004 ← position_store + account_scope + audit DDL, T-21/T-65.
- POSITIONS-REQ/AC-005 ← order_apply + MIG-008/009, T-32/34/43/65.
- POSITIONS-REQ/AC-006 ← LoadHeld/RestorePositions + runner wiring, T-21/27/30/31/32/43/65.
- POSITIONS-REQ/AC-007 ← completeness token/IDs + CheckLegacyPosition, T-32 и MIG-002.
- POSITIONS-REQ/AC-008 ← segment/facade/lock registry/process DI, T-22/23/43/65.

Основной исходный каталог содержит runtime, store/DDL, spec/history и existing test text.
Инвентаризация не означает, что каждый test выполнен или каждый устаревший helper имеет consumer.
Read/caller inspection использует B; legacy transition wrappers не вызываются runtime вне bound adapters.
Точные исторические результаты T-65 находятся в final-verification; ранние T-21/23 не имеют
одноимённого final-verification/status и учитываются по checkpoints/corrections, а не только archive.
Формальные source paths и неизменные тексты сохранены, старые spec не удаляются.


## MIG-012 — risk-admission / ST-RISK

Состояние: COMPLETE на B, task-13.1. B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Источники: [manifest](evidence/risk-20261009/sources-B.json), 66 файлов и sources-B.zip.
Область: managed robot sizing и фактическая граница admission; future policy/reservations/valuation
отделяются от реализованной fixed allocation. EV-RISK-001 / VAL-DOMAIN-RISK PASS static.

### MIG-012 — прямое и обратное покрытие

| Источник на B | Результат |
|---|---|
| `spec/archive/t-32. position-manager-refactoring/requirements.md` п.1/2; AC-HAPPY-RISK.1 | RISK-REQ/AC-001, default GAP-RISK-001. Decimal interface заменён T-34 §10; constant sizing не capital allocation |
| T-32 «Цена/Капитал», п.1/2; SizeRequest/DI | L-002/GAP-RISK-002: hints отсутствуют. `docs/robot/risk-management.md` future limits не доказаны; account data → MIG-010/ST-OBSERVABILITY |
| T-32 п.3/4/6/7, HAPPY-RISK.2, EDGE-RISK.1/2/4, ERR-RISK.1; T-34 §10/size-before-draft | RISK-REQ/AC-002, CON-001; guards/cleanup → MIG-011. Отказ до draft заменяет ранний MarkFailed oracle. Signature/build historical evidence не новый runtime PASS |
| T-32 п.5/AC-EDGE-RISK.3; T-34/T-58 decimal fill | RISK-REQ/AC-003; ledger formula и close-size limitations → MIG-009, state → MIG-011. No default quantity replacement для close |
| `internal/trading_robot/risk_management/risk.go`, risk_test.go; `internal/di/robot_process.go`, `position/book.go` | Единственный production implementation/caller; все RISK-001…003 и CON-001. Context/request validation не производится placeholder, L-003 |
| `spec/t-36. aggregate-risk-limits/proposal.md`, анализы; `spec/backlog/t-59. partial-fill-reservation-accounting/proposal.md` | PROPOSAL/BACKLOG: policy/gross limits/account locking/reserve/accounting отсутствуют на B, L-001. Нет требования сохранять отсутствие; будущие дельты не SPEC_ONLY completed задачи |
| `spec/backlog/t-62. instrument-risk-specification/proposal.md` | Будущие quantity step/lot/multiplier/currency/FX/margin/freshness; L-001/002, metadata supplier MIG-004. PriceStep не выдаётся за quantity step |
| `spec/backlog/t-33. active-risk-manager/proposal.md` | Пустой файл на B, не доказательство реализованности; нынешние main T-38/T-72 не импортированы в baseline |

Обратно: RISK-REQ/AC-001 ← fixed implementation + T-32 default/decimal T-34;
RISK-REQ/AC-002 ← onOpenSignal + T-32 guards/T-34 order;
RISK-REQ/AC-003 ← onCloseSignal + T-32 close ownership/MIG-009.
CON-001 ← production DI и отсутствие другого production sizing caller.
Skill/docs исправляются при финальной передаче владельцев, прежние тексты сохранены.

## MIG-013 — robot-lifecycle

ST-ROBOT-LIFECYCLE / task-14.1. Source snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
120 входов: [manifest](evidence/lifecycle-20261009/sources-B.json),
[полные тексты](evidence/lifecycle-20261009/sources-B.zip).
Кандидат: [robot-lifecycle/r01.md](../../contracts/robot-lifecycle/r01.md), 8 REQ/AC, 2 CON,
10 ограничений; GAP-LIFECYCLE-001…009 RECORDED. COMPLETE на B;
[EV-LIFECYCLE-001](evidence/lifecycle-20261009/validation.md) PASS static.
[Разбор](evidence/lifecycle-20261009/semantic-review.md),
[production caller search](evidence/lifecycle-20261009/caller-search.json).

### Прямой проход источников и прежних обязанностей

| Источник B / исходный элемент | Результат / область |
|---|---|
| `cmd/trading_robot/main.go:prepareRobotProcess,runWithBootstrap`; `internal/di/robot_process.go:BuildRobotProcessWithDependencies,Start,Close,applyRobotConfigs`; `docs/robot/broker-id-contract.md` Bootstrap | REQ/AC-001/007, CON-001: validate→apply→start, StopCancel и cleanup. T-63 полного spec на B нет; его ID не реконструируются. CODE-факт и доступные docs сохраняются. Account/type ownership — MIG-002 |
| `internal/trading_robot/robot_config_set.go:Load,readConfig,Configs`; `robot_config.go:decodeRobotConfig,Validate`; `robot_service.go:EnsureRunning`; `internal/store/robot_store.go:CreateOrGetByName` | REQ/AC-001/002, L-007. Scoped semantic dedup и immutable выдача; SQL upsert CASE сохраняет stop-status даже при изменении после lookup. Набор не atomic package apply. LoadRobotConfig — legacy file API, production callers поиск не нашёл; managed bootstrap использует Loader |
| `spec/archive/t-24. multi-robot/requirements.md` R1.1–4, R2.5–10; AC HAPPY.1–3/5/6/19, EDGE.1/13/18, ERR.8; CON уровни и порядок старта | REQ/AC-001/003/005, CON-001. Shared provider — MIG-006, facade registration — MIG-007; T-32 меняет тяжёлый Restore перед стартом на LoadHeld + background reconcile. Strategy factory/JSON schema — ST-LIVE-STRATEGIES |
| T-24 R3.11–14/17, R4.18–20; AC HAPPY.7/14/15/17, EDGE.4/7/14, ERR.7; CON desired/ctx | REQ/AC-002/005/006. Один control loop исключает параллельные ticks; starting marker не отдельная гарантия. Неуспех seed не изолируется по файлу: поздний docs broker-id bootstrap требует полный fail-closed snapshot. Исторический EDGE.2 сохранён как заменённый, не новый дефект |
| T-24 R3.15; HAPPY.4/6, EDGE.3/5/17, provider CON | MIG-006 REQ-003…005/L-003/004 и GAP-TRANSPORT-002…004: shared owners, pressure, lifecycle. Local Runner Unsubscribe/Done — REQ-005, без обещания полного transport join. MIC был явно отложен в HAPPY.4, не новая lifecycle норма |
| T-24 R3.16; AC HAPPY.8, EDGE.9/10; CON WithoutCancel/timeout | REQ/AC-007, GAP-002/004, L-004. REQ и AC противоречат друг другу по Bus.Close order; actual Finish→Close сохранён вместе с обоими ожиданиями. Terminated уточняет исторический MarkStopped после process stop |
| T-24 R5.21–25; AC EDGE.6/8/11/12/13, ERR.1–6/9–12; CON panic | REQ/AC-005/006, L-010: BizStop/lost/crash/stop, recover per control step; R5.24 уточняет общий fail-fast R5.23. Engine panic/decision semantics — ST-LIVE-STRATEGIES; bus handlers — MIG-007; transport panic — MIG-006. Force exit только main escaped panic/повторный сигнал, не любое recover |
| T-24 R6.26–30/26a; AC HAPPY.11–13, EDGE.9/15; CON metrics/health | ST-OBSERVABILITY: `supervisor/health.go`, emitHealth, process logger/metrics. Здесь hook при budget exhaustion — REQ-006; будущие labels/readiness не объявлены доказанными. T-37 R8 снимает robot gate с process readiness |
| T-24 R7.31/32, Q2/Q5/Q6; HAPPY.9/10/18, ERR.8; backoff/config CON | REQ/AC-006/L-009. Дефолты и Validate, env wiring GAP-009; N semantics уточнены T-37. Persist desired/budget — future T-57 |
| T-24 HAPPY.16/EDGE.16/19, position CON и historical findings | MIG-011 REQ-001/006 и GAP-POSITIONS-001/002; trade partial fills — MIG-009, RequestID — MIG-008. Наличие Done не доказательство сохранности ордеров/позиции |
| `spec/archive/t-28. instance-lease/requirements.md` 1–8/10–12, AC HAPPY.1–8/10/11, EDGE.1–8/9/10, ERR.1–6; CON acquire/guard/migration | REQ/AC-003/004/006, CON-002, L-001/002/009. DDL `migrations/20260910000001_add_robot_run_lease.sql` pre-clean/partial UNIQUE/nullable/Down прочитан, не исполнялся. StartedAt host clock не lease clock. Takeover bound имеет scheduler/DB prerequisites |
| T-28 req9/HAPPY.9, CON lease-off; supervisor_lease_test.go | GAP-006/L-006: fake проверяет no heartbeat/sweep, не NULL-owner SQL-композицию. Main lease-on; отдельный test/backtest API scope |
| T-28 HAPPY.5/EDGE.2, final-verification finding1/Шаг7 | Согласованное исключение NULL из глобального sweep — REQ-004. Acquire чистит NULL отдельно. Старый oracle сохранён, не объявлен новой неисправленной регрессией |
| T-28 ERR.3 / CON errors.As | Входной pq23505 извлекается в leaseConflictOr, наружу bare ErrLeaseHeld. Stable caller contract errors.Is сохранён; комментарий о pq.Error наружу неточен, helper/error representation не отдельная обязанность. Constraints test требует именно errors.Is |
| `spec/archive/t-30. runtime-run-fixes/requirements.md` 1–7/11/12, все lifecycle HAPPY.1–4/6/7, EDGE.1–5/7–11, ERR.2/4/5; CON owner-first | REQ/AC-002…006, CON-002; GAP-001/003, L-002. Guard применяется в failStart/onTerm, не graceful/start ErrLeaseLost. Lease SQL uniqueness не равнозначна торговому fencing |
| T-30 req8/ERR.3; req9/HAPPY.5/EDGE.6/ERR.1; req10 | Metric bind: main синхронно до Supervisor.Run, но после producers; ST-OBSERVABILITY/ST-INTERFACES. GetOrders retry — MIG-008/011. Отдельные коммиты исторической реализации не вечная runtime норма |
| `spec/archive/t-37. robot-startup-retries/requirements.md` 1–6/9/11; HAPPY.1–6, EDGE.1–6/8, ERR.1–3; CON shared helper/backoff/owner | REQ/AC-006, GAP-005: N+1, N=0, UpdateLastError, reset; stableTTL от lastCrash включает downtime. Исторический TestSupervisor_TRefill_BudgetAfterStable не доказывает отсутствие refill без работы |
| T-37 req7/8/10, HAPPY.7–9, EDGE.7, ERR.4; metrics/health/log CON | ST-OBSERVABILITY; здесь лишь отсутствие robot readiness gate и логируемость nonfatal ошибок. Nil last_error — zap.Stringp, не отдельная продуктовая норма |
| `spec/archive/t-42. bugfix-stream-closing-reconcile/requirements.md` 10–12, HAPPY.7/EDGE.4/5, CON cadence/jitter | REQ/AC-008/L-008, GAP-007/008: production 30s переопределяет fallback minute; uint32 сужает duration. Confirm log dedup req10 — ST-OBSERVABILITY; не evidence recovery completeness |
| `supervisor/convgate.go`, `runner_wiring.go:OvernightConvergeGate`; T-34 last-day handoff MIG-009 | REQ/AC-008: MSK [00,07) skip только background; stream/one-shot не gated. Last-day решение/close deadline — ST-LIVE-STRATEGIES/MIG-011, не calendar guarantee lifecycle |
| `spec/backlog/t-56. account-robot-config-packages/proposal.md` R1–5 | Будущие manifest/templates/plan/apply. Текущий loader не package transaction, L-007. Account scopes уже MIG-002, не вся T-56 выполнена |
| `spec/backlog/t-57. supervisor-desired-state/proposal.md` R1–6 | Future persistent desired/observed/generation/budget; L-007. Текущий status сохраняет mixed semantics; нет обещания запуска stopped/error |
| `spec/backlog/t-61. missing-config-terminal-state/proposal.md` R1–4 | Future terminal config_missing/authoritative set; L-007. Отсутствующий YAML не удаляет registry/history и не выключает running. Не SPEC_ONLY выполненной задачи |
| `spec/t-64. trading-robot-config-refactoring/{proposal,stage_chengelog}.md` | Future config inventory/unification; текущие env/DI hardcodes описаны, задача не объявлена выполненной. T-55 API — ST-INTERFACES |

### Обратное покрытие и отбор

| Итоговый пункт rev1 | Основание и потребитель |
|---|---|
| LIFECYCLE-REQ/AC-001 | Loader/main/RobotProcess, docs broker-id Bootstrap; оператору нужен отказ до producers и предел partial seed |
| LIFECYCLE-REQ/AC-002 | RobotService/store/reconcile, T-24/T-37; registry commands и актуальный restart config |
| LIFECYCLE-REQ/AC-003 | Acquire/MarkRunning/DDL, T-28/T-30; запрет второго live run перед торговлей |
| LIFECYCLE-REQ/AC-004 | Heartbeat/sweep/AmIOwner, T-28/T-30; backup owner и сохранность history |
| LIFECYCLE-REQ/AC-005 | Runner Start/Stop/observe/terminate, T-24/T-32; изоляция ресурсов и причина остановки |
| LIFECYCLE-REQ/AC-006 | Backoff/scheduleRestart/config, T-37; bounded recovery и operator error |
| LIFECYCLE-REQ/AC-007 | Graceful/Close/main, T-24; process cleanup и предел завершения |
| LIFECYCLE-REQ/AC-008 | Converge/convgate/DI, T-32/T-42; fallback recovery без ночных фоновых запросов |
| LIFECYCLE-CON-001/002 | Владелец process/child/saga и SQL scope/lease; нарушение границы меняет изоляцию/эффекты |

Private helpers, имена map/DTO, log format и исторический список изменённых файлов не отдельные
обязательства. RunSafe/forwarder goroutines — механизм с существенными пределами L-010,
не обещание атомарного rollback. Future задачи не превращены в SPEC_ONLY выполненных.

## MIG-014 — live-strategies

ST-LIVE-STRATEGIES / task-15.1. COMPLETE на B
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
[98 исходных текстов](evidence/strategies-20261009/sources-B.zip),
[manifest](evidence/strategies-20261009/sources-B.json),
[смысловой разбор](evidence/strategies-20261009/semantic-review.md),
[callers](evidence/strategies-20261009/caller-search.json).
Кандидат [live-strategies/r01.md](../../contracts/live-strategies/r01.md): 7 REQ/AC, 1 CON,
8 ограничений; GAP-STRATEGIES-001…008 RECORDED.
[EV-STRATEGIES-001](evidence/strategies-20261009/validation.md) PASS static, runtime NOT_RUN.

### Прямой проход источников

| Источник B / прежняя обязанность | Итог / передача |
|---|---|
| T-20 R1/config + AC-HAPPY.1–6/15, EDGE.4/8, ERR.1/2/5–7; CON registry/run/config | MIG-013, identity MIG-002. Общий FuturesSimpleConfig не гарантирует равенство live/offline решения; здесь REQ-004/L-003 |
| T-20 R3/4/7, HAPPY.7–11/14, EDGE.1/3/5/6, ERR.3/4; CON RestorePosition/private state | MIG-008…011. Snapshot API T-21 заменяет private восстановление стратегии; REQ-002/004, CON-001 сохраняют запрет повторного open по ненулевой позиции |
| T-20 R5/6, HAPPY.12/13, EDGE.2/7; T-21 req27–30/39, HAPPY.12–16, EDGE.14; log/metric CON | ST-OBSERVABILITY. Наличие log statement не доказательство latency/rotation/отсутствия секретов |
| T-21 req6/13–17/23, HAPPY.5, EDGE.4/12/20, Strategy CON | REQ-004/005/007, CON-001: UUID signal, snapshot, opposite side, open-only close. Actual placement/fill state принадлежит MIG-008/009/011; старое success=accepted не заменяет fill |
| T-21 req18/19, HAPPY.6, EDGE.7/13, RACE.4; Engine CON | REQ-002/AC-002/L-002: dedupe последней минуты, startup brokerTime, без OHLC aggregation. Snapshot consistency — MIG-011, публикация не блокирует изменение позиции |
| T-21 req20–22, ERR.2/4–6/8; fatal CON | REQ-007/L-007/008, GAP-007. Once first-wins; consumer Runner — MIG-013. Критичность store effects — MIG-008/011; логический crash не полный drain |
| T-21 req24a, EDGE.8; `cmd/strategy_comparison_tests/futures_simple/main.go` | CON-001; прямой HandleCandle на синтетической позиции, без Engine/WarmUp. Handoff ST-OFFLINE/ST-SCENARIOS; build NOT_RUN |
| T-21 прочие AC placement/recovery/events/races и CON | MIG-007…011/013: не дублируются в стратегии. Поздние T-22/23/27/32 меняют bus/PM/segmentation, их разбор и исходники у этих владельцев |
| T-41 req1–3/6–9; HAPPY.1–3/5, EDGE.1–5/7/9, ERR.1/2; startup/brokerTime CON | REQ-001…003, AC-001…003, L-001/002: history→brokerTime→WarmUp, accepted dead zone/OpenDeal-in-history skip. Retry helper не ограничивает длительность RPC |
| T-41 req4/5, HAPPY.4, EDGE.6/8; WarmUp/purity CON | REQ-003/L-003/004, GAP-001/002/004. Нет Publish при WarmUp; partial nil panic и UTC-day input различаются с обещанным safe/equivalent; same-input idempotence не смена дня |
| T-41 final-verification / universal_classic tests | Историческое evidence, не новый runtime PASS. FullWindows/Idempotent/PartialWarmupOpens дают ограниченные оракулы; недостаточный prefix и прошлый день разобраны отдельно |
| T-34 req5/22–26, AC-LD.1–5; docs/robot/engine.md §2b, trading-strategy skill last-day | REQ-006/007, L-005/006, GAP-005/006. Signal.Close price — не broker limit price/fill. Last-day open book gate — MIG-011; PnL/settlement после Runner — MIG-009 |
| docs/robot/engine.md §1/2/3; price-provider skill; engine.go/price_history.go/startup_retry.go | REQ-001/002/007, L-008, GAP-003; закрытый priceDone не задаёт приоритет select send. Transport queue teardown — MIG-006 |
| universal_classic.go/indicators/sma.go/ts_config.go/helper/time.go | REQ-003…006/L-003…006. SMA предыдущих до5, exact minute, BUY threshold priority, stale koef, finite/time validation отсутствует. Формула индикатора также ST-ANALYTICS |
| universal_classic.go:hasTradingTomorrow; T-34 proposal; t-xx trading-system-deduplication proposal | REQ-005/GAP-008: существующее календарное закрытие описано кодом, полного historical AC нет. Proposal будущего объединения live/offline не исполнение |
| `supervisor/runner_wiring.go`, strategy_factory.go, robot_config.go; price/provider/adapter.go | Fresh managed instance/JSON Validate — CON-001; timestamps Local — L-006. Provider caller не гарантирует MSK |
| T-48 independent-close-deadline-guard proposal | Future независимый deadline, L-005; не SPEC_ONLY завершённой задачи. Сохранено отсутствие гарантированного close без свечи/после rejected Publish |

### Обратное покрытие

| Пункт rev1 | Основание / потребитель |
|---|---|
| STRATEGIES-REQ/AC-001 | Engine startup/retry + T-41, managed Runner |
| STRATEGIES-REQ/AC-002 | Engine history/dedupe + T-21/T-41, Strategy/PositionBook |
| STRATEGIES-REQ/AC-003 | WarmUp/SMA + T-41, live startup и analytics |
| STRATEGIES-REQ/AC-004 | HandleCandle + T-21, signal/risk/position handoff |
| STRATEGIES-REQ/AC-005 | closeOpenPosition/hasTradingTomorrow, T-21 opposite side и GAP-008 |
| STRATEGIES-REQ/AC-006 | Engine/force close + docs/T-34, lifecycle/position/trade accounting |
| STRATEGIES-REQ/AC-007 | publishSignal/recordStrategyError/escalate, T-21, event-delivery/Runner |
| STRATEGIES-CON-001 | Managed factory + Engine/Strategy ownership и альтернативный harness |

Private helpers, точные имена state fields и исторический список файлов не отдельные вечные
обязанности. Старая synchronous доставка T-21 заменена async владельцем MIG-007; Strategy не
получает гарантию исполнения по возврату Publish. Дефекты остаются GAP, нормы ещё не опубликованы.

## MIG-015 — market-analytics

ST-ANALYTICS / task-16.1. COMPLETE на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
[81 исходный текст](evidence/analytics-20261009/sources-B.zip),
[manifest](evidence/analytics-20261009/sources-B.json),
[разбор](evidence/analytics-20261009/semantic-review.md),
[callers](evidence/analytics-20261009/caller-search.json).
Кандидат [market-analytics/r01.md](../../contracts/market-analytics/r01.md):8 REQ/AC,1 CON,
8 ограничений;11 GAP-ANALYTICS RECORDED. [EV-ANALYTICS-001](evidence/analytics-20261009/validation.md)
PASS static; runtime/HTTP/БД NOT_RUN, нормативное переключение не выполнено.

### Прямое покрытие источников

| Источник/исходный элемент | Итог и владелец |
|---|---|
| T-7 req1–6/8, Q формула/идемпотентность, HAPPY.1–3/5/6, EDGE.1–3, ERR.1/2, calculation/store CON | REQ-001/002,L-001/002,GAP-001/002/004. Первые N предшествующих, skip, реальные batch/type; частичный SQL commit и Count без RowsAffected |
| T-7 req7,HAPPY.4,ERR.3 и screen CON | ST-INTERFACES: sma_screen Calculate1d/defaults→stat.Errors→logs/sma. Сюда REQ-002 для формата частичного результата; ошибка лог-файла не превращает SQL успех в failure |
| T-7 req9–12, ARCH.1/2, package/doc CON/checkpoints | Кандидат/карта/будущие указатели; private paths не вечная норма. Старые checkpoint batch10000/string не подтверждают B |
| T-9 FR-1/4/5,HAPPY.1/5,EDGE.1/2/3/4, calculation CON | REQ-003/L-002,GAP-003/004. Percent вместо ratio, доступные пары, zero skip, securities Акции; no-data сообщение принадлежит UI |
| T-9 FR-2,HAPPY.2/3,ERR.1/2, entity/store CON | REQ-002/003/008: momentums plural, surrogate PK+unique(ticker,datetime,code), FK; отсутствие миграции возвращается как SQL error в Errors, не новый friendly error type. Date uniqueness в REQ уточнена datetime CON |
| T-9 FR-3/6,HAPPY.4,DOC.1/2, screen CON | ST-INTERFACES, указатели навыков на финале; экран отображает Statistics.Errors. Historical fixes pending, runtime не подтверждён |
| T-10 req1/6/7/16/17,HAPPY.1,ERR.1/2.1, Loader CON/config | REQ-005,L-003,GAP-009:2 года/config60s/retry3, failure before Save. TUI ctx180s — ST-INTERFACES |
| T-10 req2–5/8/9/11/14,HAPPY.1,EDGE.1–4,ERR.2/2.1, parser CON | REQ-006,L-004/005,GAP-005/006/007. Header/class/field/date mapping, panic short rows, silent skip. Fixture исходный oracle сохранён отдельно от ошибочного текущего test |
| T-10 req10/12/13/15,HAPPY.2/3,EDGE.2/5/6,ERR.3, store/Planner CON | REQ-007,L-005/006,GAP-007/008; ticker membership, amount validation отсутствует, post-by-post upsert, nullable dates/string quarter |
| T-10 req18/19,HAPPY.4,logging Q | UI → ST-INTERFACES; отсутствие per-row logging зафиксировано GAP-007, handoff ST-OBSERVABILITY |
| sma/calculator.go,sma_store.go,20260426 DDL | REQ-001/002,L-001/002; PriceCandle supplier MIG-005, securities identity MIG-002/004 |
| momentum/calculator.go,config.go,momentum_store.go,20260428 DDL,unit tests | REQ-002/003/008; процентные входы MomentumTS, без гарантии stable pagination. Test percent не меняет старое T-9 ожидание |
| indicators/sma.go + live universal_classic/futures_simple callers | REQ-004, CON-001: partial prefix без current; dereference panic у live — GAP-STRATEGIES-001, offline обработка — ST-OFFLINE |
| dividend planner/loader/parser/stores/models,price_candle_store.go,20260501/08 DDL | REQ-005…008,L-003…006/008; schema profit добавлен отдельной миграцией, не предположение о live DB |
| 20251021 prices_sma /20251022 momentum /20251101 momentum_prices DDL; Store,cmd/momentum/classic | REQ-008,L-007,GAP-010: отдельный legacy read model; returns study→ST-SCENARIOS. RefreshViews API есть, production caller отсутствует в refresh-search |
| DividendStore.GetBy + div_farming/long/v2/momentum; MomentumTS.GetBy | REQ-008,L-008,GAP-011; независимые consumers подтверждают значимость cutoff/ratio/filter. Strategies capital/deals — ST-OFFLINE; report provenance — MIG-003 |
| domain sma/momentum/dividends skills | Фактические инструкции сопоставлены, устаревшие timeout/depth/parser описания сохранены GAP-009/006. Перевод на указатели — ST-FINAL, не немедленное снятие владельца |

### Обратное покрытие

| Пункт rev1 | Источник / потребитель |
|---|---|
| ANALYTICS-REQ/AC-001 | T-7/calculator/store; momentum и TUI |
| ANALYTICS-REQ/AC-002 | T-7/9 worker loops/SQL batches; TUI statistics |
| ANALYTICS-REQ/AC-003 | T-9/calculator/config/DDL; MomentumTS процентные thresholds |
| ANALYTICS-REQ/AC-004 | SMA helper; MIG-014 и offline futures |
| ANALYTICS-REQ/AC-005 | T-10/loader/config/TUI ctx; Planner |
| ANALYTICS-REQ/AC-006 | T-10/parser/fixture/тестовые оракулы; Planner |
| ANALYTICS-REQ/AC-007 | T-10/Planner/store/PriceCandleStore; dividend backtests |
| ANALYTICS-REQ/AC-008 | Store filters/legacy DDL/callers; offline/scenarios |
| ANALYTICS-CON-001 | Разделение calculators/store/decisions/report и различающиеся math inputs |

Существенные дефекты сохранены GAP, не переписаны в обязанности сохранять ошибку.
Миграции прочитаны, не применены; public API preconditions не объявлены безопасными raw inputs.

## MIG-016 — offline-trading

ST-OFFLINE/task-17.1. COMPLETE на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
[188 исходных текстов](evidence/offline-20261009/sources-B.zip), [manifest](evidence/offline-20261009/sources-B.json),
[разбор](evidence/offline-20261009/semantic-review.md), [поиск spec](evidence/offline-20261009/spec-search.json).
Кандидат [offline-trading/r01](../../contracts/offline-trading/r01.md):11 REQ/AC,1 CON,11 ограничений,12 GAP.
EV-OFFLINE-001 — documentary validation; runtime/DB NOT_RUN, кандидат не опубликован.

### Прямое покрытие

| Источник/обязанность | Итог/остаток |
|---|---|
| T-11 requirements1–7, HAPPY1–9/EDGE/ERR, config/factory/store CON | REQ001/007,L007; UI выбор/CSV→ST-INTERFACES; momentum поставщик MIG015. Старый Crossover удалён, не новый public API |
| T-14 все REQ/AC/CON per-system config/constructor/Apply/factory | REQ001/006,L001/006; T-14 отсутствие config в Factory не обещает immutable active selection; file layout заменяемая деталь |
| T-16 REQ/AC save/key/transactions, CON WithExecutionID | REQ002/003,L002/003; T-67 identity/publication заменяет старые statuses/суммы, MIG003. Историческая интеграционная проверка не новый запуск |
| T-19 REQ/AC parse/create/bind/search/batch/delete, store/DDL CON | REQ003,L003,GAP003/004; UNIQUE пары и CASCADE сохраняются; binding search отдельно от JSONB. Исследовательские labels фильтры→ST-SCENARIOS |
| T-66 proposal/plan/status metadata/fixed/signal snapshot | REQ004/005/008; tests assertions прочитаны; status awaiting final verification не закрыт миграцией |
| T-67 strict MultiStrategy preflight, effective config/key, publisher | REQ002/011, общий coordinator MIG003; remaining economics GAP012, не отмена строгого missing oracle |
| Factory/DI/TS/config/direct adapter | REQ001/002/006; Simple/V2 legacy, AntiMomentum/FundIndex stubs явно ограничены |
| DealFactory, BatchCreator, margin.Alfa, model/store/DDL/tests | REQ003…006,L003…006; batch helper summaries не канонические report formulas, consumers example/tests, не новая TS |
| Momentum/Simple, per-system configs | REQ007/L007; data supplier MIG015, no fixed Size guarantee |
| FuturesSimple/RTC loops/config/metadata | REQ008/L008; market-data/cache MIG005, calendar MIG004; decision differences с live MIG014 сохранены |
| backtests/futures TrendCheck/SimpleTrend/FilteredTrend | REQ009/L009; не direct RPC стратегия и не live engine |
| Dividend base/Long/Momentum/V2 | REQ010/L010; parser/cutoff/yield MIG015, clone handoff scenarios |
| MultiStrategy/preflight/parameter mapper | REQ011/L011; nested prototype и result arithmetic отдельно от publication |
| standalone strategies/filtered_trend_v1 + comparison cmd | CON001 →ST-SCENARIOS, direct recording placer не broker execution evidence |
| backtest skill/старые verification/status | Разобраны против B; устаревшие interface/registrations→GAP001; нормативные указатели подготовить ST-FINAL |

### Обратное покрытие

| Пункт rev1 | Источник/потребитель |
|---|---|
| OFFLINE-REQ/AC-001 | T-11/14,TradingSystem/Factory/DI; CLI/scenarios |
| OFFLINE-REQ/AC-002 | T-16/67,executor/direct/key; report publisher |
| OFFLINE-REQ/AC-003 | T-16/19/66,stores/DDL/label parser; reports/research |
| OFFLINE-REQ/AC-004 | DealFactory/Alfa/T-13/66; capital/report |
| OFFLINE-REQ/AC-005 | DealFactory/T-66/tests; deal consumers |
| OFFLINE-REQ/AC-006 | Clone/Reset/config/legacy clones; scenario isolation |
| OFFLINE-REQ/AC-007 | T-11/Momentum/Simple; offline execution |
| OFFLINE-REQ/AC-008 | FuturesSimple/RTC/T-66; scenario/facts |
| OFFLINE-REQ/AC-009 | backtests/futures loops; scenario |
| OFFLINE-REQ/AC-010 | Dividend loops/config; offline reports |
| OFFLINE-REQ/AC-011 | T-67/MultiStrategy mapper; nested execution |
| OFFLINE-CON-001 | TS→DealFactory→Executor/Publisher→store; самостоятельные owners и direct harness |

## MIG-017 — scenario-research

ST-SCENARIOS/task-18.1. COMPLETE на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
[81 источник](evidence/scenarios-20261009/sources-B.zip), [manifest](evidence/scenarios-20261009/sources-B.json),
[разбор](evidence/scenarios-20261009/semantic-review.md), [callers](evidence/scenarios-20261009/caller-search.json).
Кандидат [scenario-research/r01](../../contracts/scenario-research/r01.md):8 REQ/AC,1 CON,8 L/8 GAP.

### Прямое покрытие

| Источник/пункт | Итог/владелец |
|---|---|
| T-15 req1/2,HAPPY1–3/6,EDGE1–3,ERR1,config/variator CON | REQ001,L001; enabled/генерация, nested bounds |
| T-15 req3,HAPPY4,combinator CON; both/or YAML/tests | REQ002,L001/002; newline/group expansion, materialization |
| T-15 req4/5,HAPPY5,ERR3,tag CON | REQ003,L003; shallow clone/conversion/unknown silently |
| T-15 req1/5,ERR2,period Q/base_config | REQ004,L004; actual DI config и2024 default, не obsolete filepath |
| T-15 req7/ERR4; T-67 CON-ERR-001/status/tests | REQ004/CON001: согласованно заменено fail-fast, не требование log-and-continue |
| T-15 req6/HAPPY7,aggregator CON | REQ005/L005/GAP005 SPEC_ONLY aggregate; individual helper stub, альтернативный CSV MIG003 |
| Executor prewarm/parallel/recover/CLI/DI | REQ004/005; цены MIG005, clone MIG016, signals/pprof→OBS/INTERFACES |
| T-19 parse/dictionaries/search consumers | MIG016 REQ003; research key parse REQ006; HTTP фильтры→INTERFACES |
| Feature plan/две ML CLI/report batches/store/DDL | REQ006/007,L006/007; canonical math MIG003, ошибки consumer не новая формула |
| Comparison mains/tests/direct strategy/sync bus | REQ008/L008/CON001; MIG014/016 границы подтверждены |
| Momentum classic/store forward prices; execution statistic | REQ008/L008; legacy data MIG015, возврат доходности не торговый сигнал |
| docs 3D/4D Кубы | Передано ST-INTERFACES: frontend axes/filter/heatmap, не ML calculation |

### Обратное покрытие

| Пункт rev1 | Источник/consumer |
|---|---|
| SCENARIOS-REQ/AC-001 | конфигурация и значения: исходники/пункты в прямой карте и semantic-review |
| SCENARIOS-REQ/AC-002 | комбинации и группы: исходники/пункты в прямой карте и semantic-review |
| SCENARIOS-REQ/AC-003 | применение и изоляция конфигурации: исходники/пункты в прямой карте и semantic-review |
| SCENARIOS-REQ/AC-004 | исполнение, ошибки и отмена: исходники/пункты в прямой карте и semantic-review |
| SCENARIOS-REQ/AC-005 | прогрев и результат комбинации: исходники/пункты в прямой карте и semantic-review |
| SCENARIOS-REQ/AC-006 | feature importance: исходники/пункты в прямой карте и semantic-review |
| SCENARIOS-REQ/AC-007 | хранение исследовательских результатов: исходники/пункты в прямой карте и semantic-review |
| SCENARIOS-REQ/AC-008 | предел исследовательского сравнения: исходники/пункты в прямой карте и semantic-review |
| SCENARIOS-CON-001 | Scenario→TSExecutor/Publisher и research consumers; T-67 propagation |

## MIG-018 — user-interfaces

ST-INTERFACES/task-19.1. COMPLETE на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
[206 источников](evidence/interfaces-20261009/sources-B.zip), [manifest](evidence/interfaces-20261009/sources-B.json),
[разбор](evidence/interfaces-20261009/semantic-review.md).
Кандидат [user-interfaces/r01](../../contracts/user-interfaces/r01.md):9 REQ/AC,1 CON,9 ограничений/GAP.

### Прямое покрытие

| Источник/пункт | Итог/владелец |
|---|---|
| T-5 requirements_app1–4,все HAPPY.APP/EDGE.APP/ERR.APP | REQ007/L007, отмена/формат/empty-history/progress расхождения сохранены; Loader semantics MIG005 |
| T-6 req1–5,HAPPY1–5,EDGE1,CON interface/dependencies | CON001/L007; StateAccessor SPEC ожидание не выполнено, layout не вечный REQ |
| T-7 req7/HAPPY4/ERR3, T-9 FR3/6/HAPPY4, T-10 req18/19/HAPPY4 | REQ008: statistics/logs/errors; calculators/parser MIG015, no error-log rollback |
| T-11 UI/CSV/config/selection | REQ008/L008; actual Factory execution MIG016, выбранный UI config не применяется |
| T-18 proposal список прогонов/сделок/отчётов/графики/запуск | REQ001…006; чтение реализовано, запуск отсутствует как route, будущая дельта сохранена |
| T-19 dictionaries/bindings/filters | REQ002/004; labels storage MIG016, binding mismatch не скрыт JSONB API |
| T-67 API/CSV/frontend compatibility AC/CON | REQ004…006 + MIG003 REQ011/012; aliases/null/context/units и error handling |
| internal/api handlers/server + cmd/api/store delete | REQ001…004/L001…004; health→OBS; неатомарное delete/code-only фильтры |
| frontend routes/hooks/state/modals/metrics/heatmap/cube/scatter | REQ005/006,L005/006; 3D-4D docs сопоставлены с actual3D |
| console menu/common/matador/TS/sma/momentum/dividends | REQ007/008/CON001; счётчики/состояние/ошибки, provider owners не заменены |
| Finam/MOEX cmd + saver | REQ009/L009; экспортное представление, source prices→MIG005 |

### Обратное покрытие

| Пункт rev1 | Источник/consumer |
|---|---|
| INTERFACES-REQ/AC-001 | HTTP маршруты и ответы; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-REQ/AC-002 | фильтры executions/reports/deals; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-REQ/AC-003 | удаление executions; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-REQ/AC-004 | метрики, справочники и scenario filters; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-REQ/AC-005 | frontend фильтры и локальное состояние; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-REQ/AC-006 | куб, графики и отчёты; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-REQ/AC-007 | TUI выбор цен и прогресс; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-REQ/AC-008 | TUI аналитика и TS; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-REQ/AC-009 | экспорт CLI и границы UI; точные символы/источники в semantic-review и прямой карте |
| INTERFACES-CON-001 | T-6 dependency direction; T-67/MIG003 canonical reports и frontend consumers |

## MIG-019 — observability

ST-OBSERVABILITY/task-20.1. COMPLETE на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
[107 источников](evidence/observability-20261009/sources-B.zip), [manifest](evidence/observability-20261009/sources-B.json),
[разбор](evidence/observability-20261009/semantic-review.md), [setters](evidence/observability-20261009/readiness-search.json).
Кандидат [observability/r01](../../contracts/observability/r01.md):7 REQ/AC,1 CON,6 ограничений/GAP.

### Прямое покрытие

| Источник/пункт | Итог/владелец |
|---|---|
| T-26A1–4/B5–8/C9–10/D11–13,HAPPY1–4/7,EDGE1 | REQ001/005/006, identity per-call; panic boundary lifecycle MIG013 |
| T-26E14–17,HAPPY5/6/12/13,ERR4 | REQ003/L002: фактическое readiness wiring, не предположение по типам |
| T-26F18–21/G22–23,HAPPY8/9,EDGE2/3/5/6 | REQ004/L003:session/TTL/bootstrap/defaults и невостребованные fields |
| T-26H24–27/I28/J29–30,HAPPY10/14/15/16,EDGE4,ERR1/2 | REQ001/002/005,L001; DB scope MIG002, event counters не DB history |
| T-26K31/L32/M33–35,HAPPY11/17,ERR3,registry/deploy CON | REQ001/007/L006; имена деклараций сохранены; compose не запускался |
| T-34/35 stream/trade/account metrics and readiness | REQ003/005,L004; correctness trade/state MIG009/010; actual registered collectors против устаревших docs |
| T-42 req10,EDGE4/5, recovery logging | REQ006; req11/12 cadence→MIG013, identity replacement→MIG002 |
| T-70 REQ001…004,HAPPY001/EDGE001…003/ERR001/INV001,CON001…003 | REQ006/CON001:segment episode, exact fill/run/ExecId,reset/no-reminders; все пункты сохраняются |
| Metrics/health/recorders/helper/debug,DI/main,config | REQ001…007/L001…005; no shared logger attribution, safe diagnostics |
| Grafana/Prometheus/alerts/catalog/docs/skills | REQ007/L006; не выдуман runtime deployment; docs normative pointer ST-FINAL |
| Analytics row errors и TUI logging | MIG015 GAP007/MIG018 REQ008; не универсальное обещание каждую ошибку логировать |

### Обратное покрытие

| Пункт rev1 | Источник/consumer |
|---|---|
| OBS-REQ/AC-001 | реестр и атрибуция; соответствующая строка прямой карты/semantic-review |
| OBS-REQ/AC-002 | DB snapshot метрик; соответствующая строка прямой карты/semantic-review |
| OBS-REQ/AC-003 | health и readiness; соответствующая строка прямой карты/semantic-review |
| OBS-REQ/AC-004 | свежесть цен и расписание; соответствующая строка прямой карты/semantic-review |
| OBS-REQ/AC-005 | сигналы торгового пути; соответствующая строка прямой карты/semantic-review |
| OBS-REQ/AC-006 | логи и recovery episode; соответствующая строка прямой карты/semantic-review |
| OBS-REQ/AC-007 | экспозиция и эксплуатационная конфигурация; соответствующая строка прямой карты/semantic-review |
| OBS-CON-001 | T-70 locks/no trading changes,T-26 recorder DI,T-63 account attribution |
