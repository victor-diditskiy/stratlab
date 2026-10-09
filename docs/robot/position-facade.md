# RobotPositionFacade — фасад позиции робота

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [position-lifecycle/r01](../../spec/contracts/position-lifecycle/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Per-роботная связка над [PositionBook](position-book.md): робот взаимодействует с **своим сегментом** книги, собственным воркером шины и исполнителем. Задачи: t-23/t-32 (рефакторинг position-manager).

## 1. Роль

- Даёт роботу «поверхность» на **его** сегмент книги — движок/стратегия не знают о глобальном реестре.
- Регистрирует **свой воркер** в [AsyncBus](event-bus.md) (`RegisterRobot`).
- Вызывает [Executor](executor.md) **inline** на обработку стратегического сигнала.
- Поднимает/опускается движком или раннером: `Start` / `Stop` / `SetRunID`.
- Передаёт один и тот же `account_id` в signal → request → result → book boundaries; несовпадение
  владельца завершается отказом до RPC или изменения сегмента.

```mermaid
classDiagram
    direction TB
    class RobotPositionFacade {
        +Start()
        +Stop()
        +SetRunID()
        +GetPosition(symbol)
        +SetFatalHandler(fn)
    }
    RobotPositionFacade --> bookSegment : сегмент (состояние в PositionBook)
    RobotPositionFacade ..> AsyncBus : воркер (Register/Unregister)
    RobotPositionFacade ..> Executor : Place (inline)
    RobotPositionFacade ..> PositionBook : GetPosition
```

## 2. Цепочка обработки сигнала

- Получает `StrategySignal` от шины (`onStrategySignal`).
- Передаёт в ядро книги (`HandleStrategySignal`) → гейты + размер → `ExecutionRequest`.
- Размещает заявку inline через `Executor.Place`.
- Применяет результат (`HandleExecutionResult`) к сегменту.
- Применяет canonical `OrderRef`; отсутствие O при доказанном E не заполняется fallback-строкой.
- Эскалирует фатальные ошибки позиции через `SetFatalHandler` в `errCh` раннера.

## 3. Связанные

- [position-book.md](position-book.md) — статус-автомат и гейты, над которыми фасад.
- [event-bus.md](event-bus.md), [executor.md](executor.md) — воркер и исполнитель.
- [runner.md](runner.md) — владелец фасада.
- Задачи: t-23/t-32.
