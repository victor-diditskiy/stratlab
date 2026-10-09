# Постоянные контракты микросервиса

process_release_id: t80-process-20261009-01

[Методика](maintenance.md) применяется через выбранный flow. Эта карта задаёт область ответственности
и навигацию; отсутствие опубликованной редакции не означает отсутствия обязательств.
До публикации используй указанные код/spec/docs и task-local пункты по переходному правилу методики.
Кандидат в рабочей ветке не является действующей редакцией. Ранняя поставка процесса не передаёт
доменные нормы. Факт включения всего процессного пакета определяется целевым ref и evidence задачи,
не наличием process_release_id.

integration_id: t80-contracts-20261009-01
code_source_sha: c13fd5ea230c6e2404ee330573c98f847769ed2e
Состояние: пакет интегрирован в локальный `master` коммитами `b821380` и `5158775`;
INTEGRATED заявлен. Код B и T совпадает;
все 18 кандидатов сверены на T. Полный состав, evidence и безопасная процедура включения —
[итоговая поставка T-80](../backlog/t-80.%20system-contracts/integration.md).

## Карта обязанностей

Колонка покрытия относится только к опубликованным постоянным контрактам. На исходном срезе
редакции отсутствуют; прежние нормативные владельцы docs/spec сохраняются. Состояния миграции здесь
не ведутся. Пути к коду — ориентиры поиска, ещё не доказательство гарантии или её полноты.

| domain_id | Обязанности и исключения | Входы / потребители | Код и прежние источники | Покрытие / редакция |
|---|---|---|---|---|
| `identity` | Account/robot ownership, typed broker identity; lifecycle заявок исключён | store/executor/positions, stream и recovery | [internal/types/account_identity.go](../../internal/types/account_identity.go), [internal/store/order_identity_store.go](../../internal/store/order_identity_store.go); [docs/robot/broker-id-contract.md](../../docs/robot/broker-id-contract.md) | кандидат [r01](identity/r01.md), сверён на T; не опубликован |
| `report-metrics` | Формулы, единицы, NULL/zero, provenance, публикация отчётов; общий API исключён | offline execution → report publisher → API/CSV/UI | [internal/trading_system/report](../../internal/trading_system/report), [internal/trading_system/statistic](../../internal/trading_system/statistic), [internal/store/report_store.go](../../internal/store/report_store.go); [docs/trading_system/report-metrics-contract.md](../../docs/trading_system/report-metrics-contract.md) | кандидат [r01](report-metrics/r01.md), сверён на T; не опубликован |
| `reference-data` | Инструменты, symbol/board, units/steps, календарь; решение admission исключено | market-data/live/offline/risk; securities и trading dates | [internal/store/securities.go](../../internal/store/securities.go), [internal/trading_dates](../../internal/trading_dates), [internal/tools/symbol.go](../../internal/tools/symbol.go) | кандидат [r01](reference-data/r01.md), сверён на T; не опубликован |
| `market-data` | Исторические цены, свечи, нумерация, склейка/cache; realtime transport исключён | Finam Export/MOEX → loader/cache → TS/engine/TUI | [internal/collector](../../internal/collector), [internal/finam/exporter](../../internal/finam/exporter), [internal/moex](../../internal/moex), [internal/price/loader](../../internal/price/loader), [internal/price/cache](../../internal/price/cache) | кандидат [r01](market-data/r01.md), сверён на T; не опубликован |
| `broker-transport` | gRPC, reconnect/auth, поколения и доставка цен; account freshness исключена | Finam → price/order/trade/account providers → потребители | [internal/finam/client](../../internal/finam/client), [internal/price/provider](../../internal/price/provider), [internal/trading_robot/brokerretry](../../internal/trading_robot/brokerretry); [docs/robot/price-provider.md](../../docs/robot/price-provider.md) | кандидат [r01](broker-transport/r01.md), сверён на T; не опубликован |
| `event-delivery` | Маршрутизация/FIFO, cancellation/shutdown и ошибки доставки; торговая семантика исключена | engine/stream → bus → executor/book | [internal/events](../../internal/events); [docs/robot/event-bus.md](../../docs/robot/event-bus.md) | кандидат [r01](event-delivery/r01.md), сверён на T; не опубликован |
| `order-management` | Placement и order-state/recovery, quantities; факты исполнения не заменяются order-state | executor/placer, stream/GetOrders → positions | [internal/trading_robot/executor](../../internal/trading_robot/executor), [internal/trading_robot/order_management](../../internal/trading_robot/order_management), [internal/trading_robot/order_stream](../../internal/trading_robot/order_stream), [internal/store/order_store.go](../../internal/store/order_store.go); [docs/robot/order-management.md](../../docs/robot/order-management.md) | кандидат [r01](order-management/r01.md), сверён на T; не опубликован |
| `trade-accounting` | Trade facts, attribution/dedup/replay, агрегаты/PnL/комиссии и close sizing; net-сверка исключена | trade intake/GetTrades → store/book → positions/reports | [internal/store/finam_trade.go](../../internal/store/finam_trade.go), [internal/trading_robot/position/trade_apply.go](../../internal/trading_robot/position/trade_apply.go), [internal/trading_robot/position/trade_recovery.go](../../internal/trading_robot/position/trade_recovery.go); [docs/robot/position-book.md](../../docs/robot/position-book.md) | кандидат [r01](trade-accounting/r01.md), сверён на T; не опубликован |
| `account-reconciliation` | Account frames/reducer, catch-up/freshness, coverage и net-сверка; placement resolver исключён | account stream/GetOrders/GetTrades → coordinator → supervisor/risk | [internal/account_stream](../../internal/account_stream), [internal/trading_robot/account_reconciler](../../internal/trading_robot/account_reconciler), [internal/store/account_event_store.go](../../internal/store/account_event_store.go) | кандидат [r01](account-reconciliation/r01.md), сверён на T; не опубликован |
| `position-lifecycle` | Book/facade transitions, cleanup, held/recovery и закрытие; размер/placement имеют соседних владельцев | signals/orders/trades → book/store → close/diagnostics | [internal/trading_robot/position](../../internal/trading_robot/position), [internal/store/position_store.go](../../internal/store/position_store.go); [docs/robot/position-book.md](../../docs/robot/position-book.md) | кандидат [r01](position-lifecycle/r01.md), сверён на T; не опубликован |
| `risk-admission` | Policy/valuation/margin, admission/reservations; справочник и freshness потребляются | executor → risk → решение open; reservations/store | [internal/trading_robot/risk_management](../../internal/trading_robot/risk_management), [internal/tariff](../../internal/tariff), [internal/di/last_day_gate.go](../../internal/di/last_day_gate.go); [docs/robot/risk-management.md](../../docs/robot/risk-management.md) | кандидат [r01](risk-admission/r01.md), сверён на T; не опубликован |
| `robot-lifecycle` | DI, leases, startup/retry, config и управление роботами; торговые решения исключены | cmd/trading_robot → process/supervisor/runner/run-manager | [internal/di/robot_process.go](../../internal/di/robot_process.go), [internal/trading_robot/supervisor](../../internal/trading_robot/supervisor), [internal/trading_robot/run_manager.go](../../internal/trading_robot/run_manager.go); [docs/robot/lifecycle.md](../../docs/robot/lifecycle.md) | кандидат [r01](robot-lifecycle/r01.md), сверён на T; не опубликован |
| `live-strategies` | Engine/WarmUp, свечи/сигналы и состояние live strategies; placement исключён | цены/календарь → engine/strategy → events | [internal/trading_robot/engine](../../internal/trading_robot/engine), [internal/trading_robot/strategies](../../internal/trading_robot/strategies); [docs/robot/strategy.md](../../docs/robot/strategy.md) | кандидат [r01](live-strategies/r01.md), сверён на T; не опубликован |
| `market-analytics` | SMA/momentum/dividends и общие индикаторы; решения стратегии и отчётные метрики исключены | цены/дивиденды → calculator/planner → offline/live/scenario | [internal/sma](../../internal/sma), [internal/momentum](../../internal/momentum), [internal/dividend](../../internal/dividend), [internal/trading_system/indicators](../../internal/trading_system/indicators) | кандидат [r01](market-analytics/r01.md), сверён на T; не опубликован |
| `offline-trading` | TradingSystem/config/execution и сделки симуляции; отчёты и перебор запусков у соседей | cmd/app/trading_system и factory → executor → deals/store | [internal/trading_system/executor.go](../../internal/trading_system/executor.go), [internal/trading_system/backtests](../../internal/trading_system/backtests), [internal/trading_system/deals](../../internal/trading_system/deals) | кандидат [r01](offline-trading/r01.md), сверён на T; не опубликован |
| `scenario-research` | Combinator/variator, labels, feature importance, сравнения; отдельный execution потребляется | cmd/app/scenario, feature_importance, strategy_comparison_tests → TS | [internal/scenario](../../internal/scenario), [internal/store/execution_label_store.go](../../internal/store/execution_label_store.go), [internal/store/feature_importance_store.go](../../internal/store/feature_importance_store.go); [docs/3D-4D Кубы.md](../../docs/3D-4D%20Кубы.md) | кандидат [r01](scenario-research/r01.md), сверён на T; не опубликован |
| `user-interfaces` | API/TUI/CLI форматы/навигация/фильтры и управление executions; семантика reports/robots у владельцев | cmd/api, cmd/app/matador, cmd/finam → API/console/export file | [internal/api](../../internal/api), [internal/console](../../internal/console), [internal/saver](../../internal/saver), [frontend](../../frontend) | кандидат [r01](user-interfaces/r01.md), сверён на T; не опубликован |
| `observability` | Logging/health/readiness/metrics/labels; сигнал не владеет торговым gate | runtime/store → monitoring → health/metrics/TUI | [internal/monitoring](../../internal/monitoring), [internal/debug](../../internal/debug), [internal/trading_robot/helper](../../internal/trading_robot/helper), [deploy](../../deploy); [docs/robot/observability.md](../../docs/robot/observability.md) | кандидат [r01](observability/r01.md), сверён на T; не опубликован |
| `common` | Только доказанные общие обязанности сервиса; техническая общность пакетов не создаёт норму | Владелец сквозного сценария определяется отдельно | DI/store/types распределяются по семантическим владельцам выше | отсутствует; самостоятельная норма на исходном разборе не установлена |

## Границы и словарь

- Order-state сообщает состояние заявки; Trade — факт исполнения; net-position — агрегированное
  состояние счёта; PnL — финансовый результат. Эти уровни не заменяют друг друга.
- OrderId и source-scoped ExecId относятся к identity; жизненный цикл попытки — к order-management.
- Режимы live, recovery, offline, research и достижимый legacy устанавливаются по реальным входам.
  Название каталога не является доказательством отсутствия потребителя.
- Общие store/DI/types/config/migrations распределяются по смыслу. У общей гарантии один владелец;
  передача соседу требует проверки его результата, а не только ссылки.
- Новый домен добавляется вместе с обоснованием устойчивой обязанности и связями. Новая редакция
  и её опубликованное покрытие записываются только после соответствующей поставки.


## Подготовленное покрытие T-80

Все 18 редакций r01 перечислены в карте выше. Самостоятельный common-контракт не создан:
DI/store/types распределены по семантическим владельцам. Двунаправленная миграция и границы
подтверждения — [карта T-80](../backlog/t-80.%20system-contracts/migration-map.md).
Публикация и устранение GAP не следуют из завершения подготовки. До интеграции работает
переходное правило методики; новые и непокрытые обязанности сохраняют прежние источники.
