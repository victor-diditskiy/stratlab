# Runner — per-роботный компоновщик

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [robot-lifecycle/r01](../../spec/contracts/robot-lifecycle/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Собирает для одного активного робота движок, стратегию и фасад позиции. Не имеет собственной горутины — это упорядоченный контракт старт/стоп поверх общего слоя. Задачи: t-20/t-21, t-24, t-30 (runtime-run-fixes).

## 1. Роль

Runner получает уже проверенные `account_id`, UUID робота и run ID. Он не выводит account из имени,
display label или broker payload и не меняет владельца scoped объектов.

- Компоновщик **без собственной горутины**: управляет ЖЦ дочерних сущностей (движок/фасад) в правильном порядке.
- Пер-роботный `ctx`, единая поверхность ошибок `errCh`, reason терминации.
- Создаётся супервизором на каждый желаемый к запуску робота.

```mermaid
classDiagram
    direction TB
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
    Runner o-- Engine : владеет (движок)
    Runner o-- Strategy : владеет (стратегия)
    Runner ..> RobotPositionFacade : управляет ЖЦ (SetRunID → Restore → Start → Stop)
```

## 2. Упорядоченный старт

Процессный bootstrap до создания Runner завершает полный `validate → apply`; внутри Runner restore
выполняется до регистрации producers/воркера. Ошибка scope или recovery запрещает старт конкретного
runtime, не превращаясь в успешную запись о запуске.

`Runner.Start(ctx, robot, runID)` — жёсткий порядок подъёма:
1. `Restore` — восстановление состояния.
2. `facade.Start` — активировать воркер фасада.
3. `engine.Run` — запустить цикл свечей.
4. `provider.Run + SubscribePrices` — включить подписки цен.

Обратный порядок — на `Stop` (остановить подписки/движок/фасад, без новых заявок).

## 2a. Единая точка teardown: terminate (t-45)

`Stop` фиксирует reason/err и только `cancel()` (движок + ценовой стрим). Снятие воркера фасада
(`facade.Stop` = `UnregisterRobot`) вынесено в `terminate` — оно вызывается на ЛЮБОЙ терминации (закрытие
`errCh` движка → `observe` → `terminate`). Причины:
- **корректность (аномалия logs6)** — на пути краша `facade.Stop` раньше не вызывался вовсе, воркер AsyncBus
  оставался зарегистрирован → авто-рестарт падал на `RegisterRobot` («robot … already registered») →
  двойной Start → каскад. Теперь воркер снимается всегда, до отправки итоговой терминации в `done`;
- **единая точка** — без двойного снятия из `Stop` и `terminate` (лишняя конкуренция) и без пропуска на
  краш-пути.

Порядок в `terminate`: `Unsubscribe` (остановить очередь цен, инвариант t-44) → `cancel()` → `facade.Stop()`
(идемпотентный, ждёт завершения in-flight воркера — рестарт не опередит старый воркер) → отправить
терминацию и закрыть `done`.

## 3. Фабрика стратегий и проводка

- `wireStrategyFactory` — связывает конфигурацию робота с конкретной стратегией.
- `StrategyConstructor` — фабрика, возвращающая `engine.Strategy` (см. [strategy.md](strategy.md)); обязательное `securities` при сборке `FuturesUniversalClassic` (t-41).

## 4. Торговый путь (data-plane)

Полный поток от цены до заявки — через движок, стратегию, шину, воркер-фасад и исполнителя (диаграмма из `spec/t-24`):

```mermaid
sequenceDiagram
    autonumber
    participant P as RealtimeProvider (общий)
    participant E as Engine (per-робот)
    participant S as Strategy (per-робот)
    participant B as AsyncBus (общий)
    participant F as RobotPositionFacade (per-робот)
    participant K as bookSegment (в PositionBook)
    participant X as Executor (общий)

    P->>E: SendPrice(candle)
    E->>E: цикл решения (dedupe/грелка/IsLastDay)
    E->>S: HandleCandle(...)
    S->>B: Publish(StrategySignal{robotID, ...})
    B->>B: роут по robotID → очередь/воркер
    B->>F: onStrategySignal(sig)
    F->>K: HandleStrategySignal(sig)
    K-->>F: ExecutionRequest + outcome
    F->>X: Place(req) — inline
    X-->>F: ExecutionResult
    F->>K: HandleExecutionResult(res)
    K-->>F: переход подтверждён (persist)
```

## 5. Фоновая сверка символа

Раннер обеспечивает фоновую сверку позиций символа с брокером (см. [order-management.md](order-management.md#5-сверка-db--брокер-t-35)) — часть восстановления истины из потока счёта.

## 6. Связанные

- [architecture.md](architecture.md), [lifecycle.md](lifecycle.md) — место в слое и ЖЦ.
- [engine.md](engine.md), [strategy.md](strategy.md), [position-facade.md](position-facade.md) — компоненты раннера.
- Задачи: t-20/t-21, t-24, t-30.
