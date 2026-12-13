# Торговый робот `cmd/trading_robot` — документация

> Историческая документация. Код запуска роботов удалён из share_analyzer.

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [robot-lifecycle/r01](../../spec/contracts/robot-lifecycle/r01.md), [identity/r01](../../spec/contracts/identity/r01.md), [order-management/r01](../../spec/contracts/order-management/r01.md), [trade-accounting/r01](../../spec/contracts/trade-accounting/r01.md), [position-lifecycle/r01](../../spec/contracts/position-lifecycle/r01.md), [observability/r01](../../spec/contracts/observability/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Живая торговля (мультироботы, один счёт). Требует `FINAM_API_KEY`. _Единый источник документации архитектуры: содержимое перенесено из корневого `architecture.md`, обогащено диаграммами из `spec/` и переписано на mermaid._

Навигация: [README проекта](../../README.md) → **документация торгового робота**.

Для последовательного чтения начните с [высокоуровневой архитектуры](architecture.md), затем используйте
карту компонентов ниже. Независимая оценка текущих решений и приоритетов развития находится в
[архитектурном ревью](../../ARCHTECTURE_REVIEW.md).

## 🗺 Карта страниц

### Архитектура
| Страница | Что описывает |
|---|---|
| [architecture.md](architecture.md) | Общая картина: назначение, концептуальная модель «желаемое ↔ факт», уровни (процессный / per-роботный), модель исполнения, инварианты, схема связей; процессные потоки счёта — заявок (статус-лента) и сделок (трейд-лента `finam_trades`) |
| [lifecycle.md](lifecycle.md) | Жизненный цикл робота и run'ов: bootstrap, статусы, lease-владение, авто-рестарт, graceful shutdown, восстановление |

### Компоненты процессного (общего) слоя
| Страница | Компонент |
|---|---|
| [position-book.md](position-book.md) | `PositionBook` — робот-агностичный реестр сегментов книги, статус-автомат позиции, reconciled-гейт |
| [event-bus.md](event-bus.md) | `AsyncBus` / `InMemoryBus` — асинхронная шина торгового пути |
| [executor.md](executor.md) | `Executor` — единственный исполнитель заявок, идемпотентность, 3-исходовая модель |
| [order-management.md](order-management.md) | `OrderPlacer` / `OrderStreamProvider` / `OrderStreamHandler` — заявки и поток счёта, атрибуция, write-through филлов; трейд-лента (t-34): `TradeStreamProvider` / `TradeStreamHandler` / `ApplyTrade` / `ReconcileFromTrades` |
| [risk-management.md](risk-management.md) | `RiskManager` — определение размера позиции, агрегатные лимиты (t-36), протекции сверки (t-38) |
| [price-provider.md](price-provider.md) | `RealtimePriceCandleProvider` — мультисимвольные цены realtime, shared-stream, backpressure |
| [run-manager.md](run-manager.md) | `RunManager` + lease — жизненный цикл run'ов и владение между процессами |
| [robot-service.md](robot-service.md) | `RobotService` — желаемое состояние роботов (`robot.status`) |
| [store.md](store.md) | Store-слой: `robots`, `robot_runs`, `finam_orders`, `finam_positions`, `finam_trades`; сверка DB↔брокер |
| [broker-id-contract.md](broker-id-contract.md) | Каноническая identity заявки: typed O/E aliases, `OrderRef`/`KnownOrder`, provenance и отказ для unresolved legacy |
| [account-identity-rollout.md](account-identity-rollout.md) | Operator runbook D1/D4: maintenance window, backup/restore, migrations, проверки допуска и unknown legacy |

### Компоненты per-роботного слоя (`Runner`)
| Страница | Компонент |
|---|---|
| [runner.md](runner.md) | `Runner`, фабрика стратегий, проводка (`wireStrategyFactory`), фоновая сверка символа |
| [position-facade.md](position-facade.md) | `RobotPositionFacade` — фасад позиции робота (поверхность на свой сегмент) |
| [engine.md](engine.md) | `Engine` — цикл свечей, эскалация, WarmUp |
| [strategy.md](strategy.md) | `FuturesUniversalClassic` — стратегия решений |

### Инфраструктура
| Страница | Что описывает |
|---|---|
| [observability.md](observability.md) | Метрики, здоровье, управление, журналирование; трейд-лента: `trading_trade_stream_*` и `trading_trade_recovery_*` |

## Итоговые разделы README
[Корневой README](../../README.md) является точкой входа и ссылается на эту страницу из раздела
«Торговый робот». Корневой [architecture.md](../../architecture.md) сохранён как указатель для обратной
совместимости. Актуальное описание архитектуры находится в [architecture.md](architecture.md), а его оценка —
в [ARCHTECTURE_REVIEW.md](../../ARCHTECTURE_REVIEW.md).

## Связь с задачами `spec/`
| Задача | Раздел |
|---|---|
| t-20/t-21 — каркас/рефакторинг робота | architecture, runner, engine, strategy |
| t-22 — async-bus, executor, position | event-bus, executor, position-book |
| t-23/t-32 — рефакторинг position-manager | position-book, position-facade |
| t-24 — multi-robot/supervisor | architecture, lifecycle, runner |
| t-25/t-29 — ценовой провайдер | price-provider |
| t-26 — метрики | observability |
| t-27 — персистентное closing | position-book, lifecycle |
| t-28 — lease/владение | run-manager, lifecycle |
| t-30 — runtime-run-fixes | runner, lifecycle |
| t-31 — order-restoration | executor, order-management |
| t-33/t-36/t-38 — риск | risk-management |
| t-34/t-40 — атрибуция филлов, трейд-лента | order-management, position-book, store, observability |
| t-35 — сверка DB↔broker | store, order-management |
| t-37 — order-interleaving | position-book, executor |
| t-39 — lifecycle-position-recovery | position-book, lifecycle |
| t-41 — strategy-warmup | engine, strategy |
| t-63 — account identity и broker identity | architecture, lifecycle, store, broker-id-contract, observability |

T-63 делает `account_id` обязательной непрозрачной строкой процесса. Локальное имя уникально только в
паре `(account_id, name)`; отображаемую подпись нельзя разбирать как identity. Runtime одного процесса
по-прежнему обслуживает один account.
