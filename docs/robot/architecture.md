# Архитектура торгового робота

> Историческая документация. Код запуска роботов удалён из share_analyzer.

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [robot-lifecycle/r01](../../spec/contracts/robot-lifecycle/r01.md), [event-delivery/r01](../../spec/contracts/event-delivery/r01.md), [order-management/r01](../../spec/contracts/order-management/r01.md), [trade-accounting/r01](../../spec/contracts/trade-accounting/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Статус документации: **перенесено из корневого `architecture.md`** (единый источник — `docs/robot/`), обогащено диаграммами из `spec/t-24` (multi-robot).

Навигация: [README проекта](../../README.md) → [карта документации робота](README.md) → **архитектура**.
Оценка сильных и слабых сторон этой архитектуры: [ARCHTECTURE_REVIEW.md](../../ARCHTECTURE_REVIEW.md).

## 1. Назначение

`cmd/trading_robot` — **живой торговый процесс** поверх Finam gRPC Trade API. В отличие от бектеста (offline, исторические данные), робот торгует на реальном счёте и требует `FINAM_API_KEY`.

Ключевые свойства:
- **Мультироботы, один счёт** — в одном процессе живёт много роботов, каждый со своей [стратегией](strategy.md) и [движком](engine.md).
- **Управляемость персистентная** — желаемое состояние (`robot.status`) хранится в БД; смена статуса без рестарта процесса.
- **Восстановление** — после рестарта процесса торговое состояние робота восстанавливается (позиции, run'ы, заявки).
- **Наблюдаемость** — метрики Prometheus, health/управление, журналирование (см. [observability.md](observability.md)).

## 2. Концептуальная модель: «желаемое ↔ факт»

Вся архитектура держится на одной оси: **желаемое состояние** (declared) против **факта** (fact). Это позволяет процессу быть идемпотентным и восстанавливаемым:

| Полюс | Что | Где хранится | Владелец решения |
|---|---|---|---|
| Желаемое (robot) | какие роботы должны работать (`running`/`stopped`/`error`) | БД `robots` | [RobotService](robot-service.md) |
| Желаемое (run) | текущий run робота, heartbeat | БД `robot_runs` | [RunManager](run-manager.md) |
| Факт (позиции/заявки) | открытые позиции, статусы ордеров | БД + брокер | [PositionBook](position-book.md), [OrderManagement](order-management.md) |

Механика: процесс читает желаемое из БД и приводит факт (в памяти + в брокере) в соответствие. Никакого «мнения» процесса, которое не выразимо в БД, — иначе после краша оно пропадёт.

## 3. Уровни архитектуры

Робот разделён на два уровня владения ресурсами:

### 3.1 Процессный (общий) слой — владеет `Bootstrap`
Независимые от робота ресурсы, создаются ровно один раз на процесс и переживают жизнь конкретных роботов:

- `PositionBook` — робот-агностичный реестр сегментов книги позиций
- `AsyncBus` — асинхронная шина торгового пути
- `Executor` — единственный исполнитель заявок
- `RealtimePriceCandleProvider` — мультисимвольный поток цен
- `RobotService` — желаемое состояние роботов
- `RunManager` — ЖЦ run'ов + lease
- `OrderStreamProvider`/`OrderStreamHandler` — поток **заявок** счёта (статус-лента, t-32)
- `TradeStreamProvider`/`TradeStreamHandler` — поток **сделок** счёта (трейд-лента `finam_trades`, t-34): жизнь
  стрима = жизнь процесса, потребитель — экземплярная трейд-лента `PositionBook`

### 3.2 Per-роботный слой — владеет `Runner`
Собирается для каждого активного робота и умирает вместе с ним:

- `Runner` — компоновщик без собственной горутины
- `RobotPositionFacade` — фасад позиции робота
- `Engine` — цикл свечей
- `Strategy` — логика решений

### 3.3 Связи и владение

```mermaid
classDiagram
    direction TB

    class Bootstrap {
        +BuildContainer()
        +Run()
    }

    class Supervisor {
        -registry : map~robotID, *Runner~
        +Run(ctx)
        -reconcile()
        -startRobot(robot)
        -stopRobot(robotID)
    }

    class Runner {
        -robot : *store.Robot
        -runID : string
        -facade : *RobotPositionFacade
        -eng : engine.Engine
        -errCh : <-chan error
        +Start(ctx) error
        +Stop(reason, err)
        +SubscribePrices(ctx, symbol, onLost)
        +RobotID() Symbol() RunID()
    }

    class Strategy
    class Engine

    %% --- общий слой: независимые ресурсы процесса (владеет Bootstrap) ---
    class PositionBook {
        -segments : map~robotID, bookSegment~
    }
    class bookSegment
    class AsyncBus {
        +RegisterRobot(robotID, h, onFatal)
        +UnregisterRobot(robotID)
        +Publish(ev)
        +Close(ctx, timeout)
    }
    class Executor {
        +Place(ctx, req)
    }
    class RealtimePriceCandleProvider
    class RobotService
    class RunManager
    class OrderStreamProvider {
        +Start(account, onLost)
        +Stop()
    }
    class OrderStreamHandler
    class TradeStreamProvider {
        +Start(account, onLost)
        +Stop()
    }
    class TradeStreamHandler
    class RobotPositionFacade {
        +Start()
        +Stop()
        +SetRunID()
        +GetPosition(symbol)
        +SetFatalHandler(fn)
    }

    %% Bootstrap владеет общим слоем (композиция)
    Bootstrap *-- PositionBook : владеет
    Bootstrap *-- AsyncBus : владеет
    Bootstrap *-- Executor : владеет
    Bootstrap *-- RealtimePriceCandleProvider : владеет
    Bootstrap *-- RobotService : владеет
    Bootstrap *-- RunManager : владеет
    Bootstrap *-- OrderStreamProvider : владеет (поток заявок)
    Bootstrap *-- OrderStreamHandler : владеет
    Bootstrap *-- TradeStreamProvider : владеет (поток сделок, трейд-лента)
    Bootstrap *-- TradeStreamHandler : владеет

    %% сегменты — состояние книги робота; переживают рестарт
    PositionBook *-- bookSegment : сегменты (по robotID)

    %% потоки счёта — жизнь процесса; обработчики шлют события в книгу
    TradeStreamProvider ..> TradeStreamHandler : доставляет TradeEvent
    TradeStreamHandler ..> PositionBook : ApplyTrade
    OrderStreamProvider ..> OrderStreamHandler : доставляет OrderStateEvent
    OrderStreamHandler ..> PositionBook : подтверждение статусов

    Bootstrap --> Supervisor : создаёт и запускает
    Supervisor o-- Runner : реестр активных, владеет

    %% супервизор управляет ЖЦ robot/run через сервисы реестра
    Supervisor ..> RobotService : ЖЦ robot (EnsureRunning/MarkStopped/MarkError)
    Supervisor ..> RunManager : ЖЦ run (StartRun/MarkRunning/Finish)

    %% Runner владеет per-робот движком и стратегией
    Runner o-- Engine : владеет (движок)
    Runner o-- Strategy : владеет (стратегия)

    %% Runner управляет ЖЦ фасада (создаёт/Start/Stop)
    Runner ..> RobotPositionFacade : управляет ЖЦ

    %% фасад — per-робот связка: держит сегмент книги,
    %% регистрирует СВОЙ воркер в AsyncBus, зовёт Executor inline
    RobotPositionFacade --> bookSegment : сегмент (состояние в книге)
    RobotPositionFacade ..> AsyncBus : воркер (Register/Unregister)
    RobotPositionFacade ..> Executor : Place (inline)
    RobotPositionFacade ..> PositionBook : GetPosition

    %% поток: стратегия публикует → AsyncBus → воркер-фасад
    Strategy ..> AsyncBus : публикует StrategySignal
    AsyncBus ..> RobotPositionFacade : доставка → onStrategySignal
    Engine ..> Strategy : HandleCandle
    Engine ..> RobotPositionFacade : GetPosition + SetFatalHandler
Engine ..> RealtimePriceCandleProvider : подписка (SendPrice)
```

### 3.4 Сборка production и offline процесса

`cmd/trading_robot` сначала загружает и проверяет snapshot конфигураций, затем строит production `Container`
и общий `RobotProcess`. Ошибка перечисления конфигов останавливает bootstrap до открытия контейнера; ошибки
сборки процесса закрывают уже открытый DB handle. Перед запуском producers процесс применяет проверенный
snapshot, назначает корневой `StopCancel` и только затем поднимает account-level streams и recovery.

`Container.RobotProcessDependencies` собирает production adapters за проверкой `FINAM_API_KEY` и передаёт
их в `BuildRobotProcessWithDependencies`. Тот же builder принимает явный `RobotProcessDependencies` от offline
tests: stores остаются реальными, а feeds, broker placer, market data и asset services заменяются fake
реализациями. `AccountID` приходит через `RobotProcessConfig`; сборка core-компонентов не читает account из
окружения. Такой seam проверяет тот же wiring и callbacks, что и production, без сетевого Finam-клиента.

## 4. Модель исполнения: control-plane / data-plane

Поток исполнения разделён на **control-plane** (управление ЖЦ роботов — одна горутина `Supervisor.Run`) и **data-plane** (торговый путь цен/сигналов — движок → стратегия → шина → воркер-фасад):

```mermaid
flowchart TB
    subgraph S["Supervisor — control-plane, ОДНА горутина Run(ctx)"]
        direction TB
        A["reconcile(ctx) по тику<br/>active[]: реестр активных раннеров<br/>старты / стопы / авто-рестарт по backoff"]
        T["termCh (буфер)<br/>доставка терминаций от раннеров"]
        G["gracefulShutdown(ctx) по ctx.Done()"]
        A --> T
        A --> G
    end

    subgraph Runners["N × Runner — per-робот, БЕЗ своей горутины"]
        direction TB
        R1["Runner#1 — движок/стратегия/фасад"]
        R2["Runner#… — движок/стратегия/фасад"]
    end

    subgraph St["Желаемое состояние и финализация (БД)"]
        RS["RobotService — ListRunning (желаемое)<br/>MarkStopped / MarkError"]
        RM["RunManager — StartRun / MarkRunning / Finish"]
    end

    A -- "startRobot / stopRobot / авто-рестарт" --> R1
    A -- "…" --> R2
    R1 -- "Done(): {robotID, symbol, runID, reason}" --> T
    R2 --> T
    S -- "ListRunning" --> RS
    S -- "StartRun / Finish" --> RM
    S -- "MarkStopped / MarkError" --> RS
```

- **Control-plane** владеет реестром активных роботов и сводит его с желаемым состоянием из БД.
- **Data-plane** — вся торговля (цены, решения, заявки, позиции) происходит независимо от управляющего цикла.

Пограничные случаи:
- Робот живёт торговлей, даже пока супервизор реконсилит — data-plane не блокируется control-plane.
- Терминация раннера доставляется в `termCh` супервизора, который классифицирует reason (краш/штатный стоп/last_day) и решает: backoff-рестарт, финализация, или ничего.

## 5. Инварианты

- Процесс имеет один обязательный непрозрачный `account_id`; все runtime boundaries передают его явно.
- Identity робота — UUID и составной ключ `(account_id, name)`. Display label не является ключом.
- Broker order identity — canonical UUID с раздельными typed aliases `OrderId` и `ExecId`; равные строки
  разных типов не сливаются без evidence.
- Bootstrap выполняет `validate → apply → start`: producers стартуют только после успешного полного apply.
- Aggregates позиции (`fill price`, `size`, `profit`, `slippage`) имеет одного production owner — trade path.
- Процесс не становится multi-account runtime: изоляция обеспечивается отдельными process assemblies.

Основные инварианты процесса (подробнее — на страницах компонентов):

1. **Единственный исполнитель** — все заявки размещает ровно один `Executor` (см. [executor.md](executor.md)).
2. **Изменение статуса позиции персистентно до side-эффекта** — `MarkOpening`/`MarkClosing` записываются в БД *до* отправки заявки.
3. **Истина идёт из потока счёта** — финальные статусы (open/closing→closed) подтверждает `OrderStreamHandler`, воркер лишь командует и подтверждает отказы.
4. **Идемпотентность восстановления** — `Restore` повторно применимо, реплей стрима эквивалентен live-событию.
5. **Желаемое состояние выразимо в БД** — никакого значимого состояния процесса вне БД.
6. **Единый автор агрегирующих метрик позиции — трейд-лента** (`finam_trades`, t-34): `profit`/цены исполнения (VWAP)/`slippage`
   считаются только из трейд-ленты (`recalcPosition`/`computeTradeLens`) и пишутся `UpdatePositionMetrics`;
   статус-лента (`ClosePosition`) метрики не пишет. Две ленты (order-стрим и trade-стрим) по одной позиции
   сериализуются per-position мьютексом (`posMu`) — обновления не теряются (AC-ERR.5).

## 6. Жизненный цикл

Полный разбор ЖЦ робота и run'ов — в [lifecycle.md](lifecycle.md): bootstrap, статусы, lease-владение, авто-рестарт, graceful shutdown, восстановление.

## 7. Дальнейшие шаги

Границы соседних задач сохранены: raw inbox/late attribution/commission/external trades — t-53;
placement-unknown resolver — t-58; missing-config terminal state — t-61; arbitration гонок статуса
позиции — t-65. Account scoping t-63 не объявляет эти механизмы реализованными.

- Компоненты процессного слоя: [position-book](position-book.md), [event-bus](event-bus.md), [executor](executor.md), [order-management](order-management.md), [risk-management](risk-management.md), [price-provider](price-provider.md), [run-manager](run-manager.md), [robot-service](robot-service.md), [store](store.md).
- Компоненты Runner-слоя: [runner](runner.md), [position-facade](position-facade.md), [engine](engine.md), [strategy](strategy.md).
- Инфраструктура: [observability](observability.md).
