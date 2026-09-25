# Ограничения: Серия багов атрибуции стрима заявок и сверки закрытия (t-42)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

#### Баг №2 — атрибуция по двум ключам
- ОБЯЗАН: миграция (goose) в `finam_orders` — колонка `exec_id TEXT` (nullable, `order_id` остаётся
  ключом строки) → AC-HAPPY.2
- ОБЯЗАН: `internal/store` (домен) — `store.FinamOrder.ExecID` + сканы/insert-ы → AC-HAPPY.2
- ОБЯЗАН: `internal/store/order_store.go` — поиск и write-through матчатся по
  `order_id IN (OrderId, ExecId) OR exec_id IN (OrderId, ExecId)` → AC-HAPPY.1 / AC-HAPPY.4
- ОБЯЗАН: `internal/trading_robot/executor/executor.go` `persistOrder` — пишет `order_id` (непустой)
  и `exec_id = state.ExecId` → AC-HAPPY.2
- ОБЯЗАН: `internal/trading_robot/order_stream/real_order_streaming.go` `convertOrderState` — событие
  несёт `OrderID` и `ExecID` → AC-HAPPY.1
- ОБЯЗАН: GetOrders-путь (`ReconcileFromOrders` → `brokerOrderToEvent`) — событие тоже несёт оба id
  (`OrderID` и `ExecID`) и гонится через тот же `ApplyOrderState`/fallback-матч, что и live (единый
  инпут, треб. 28/29) → AC-HAPPY.1. Расширить DTO `BrokerOrder` (shared.go:70-77) полем `ExecID`
  (сейчас только `ID`), заполнять его в адаптере GetOrders (main.go); `brokerOrderToEvent` кладёт
  `OrderID=bo.ID`, `ExecID=bo.ExecID`.
- ОБЯЗАН: `internal/events/types.go` — поле `OrderStateEvent.ExecID` → AC-HAPPY.1
- ОБЯЗАН: `internal/trading_robot/position/order_apply.go` — при нахождении по одному полю дописывать
  второе (установка связки) → AC-HAPPY.3
- НЕ ДОЛЖЕН: выполняться backfill исторических записей (их exec_id неизвестен) — догон через
  восстановление по `position_id` (t-43) → AC-EDGE.2

#### Баг №3 — сегмент по валидной метке
- ОБЯЗАН: `internal/trading_robot/position/order_apply.go` `ApplyOrderState` — при `!known`-сегменте
  читать `GetPositionByID`; если позиция есть и `RobotID == robotID` → `Segment(robotID)` + применить
  → AC-HAPPY.5
- НЕ ДОЛЖЕН: плодить сегменты для чужой/отсутствующей позиции (прежний `ignored`, AC-EDGE-STREAM.1
  сохранён) → AC-EDGE.3
- ОБЯЗАН: ошибка `GetPositionByID` возвращается (не глушится как ignore) → AC-ERR.1

#### Баг №4 — reconcile-спам
- ОБЯЗАН: `internal/trading_robot/position/book_recovery.go` `restoreKeptHeld` (и для единообразия
  `restoreOpenConfirmed`/`restoreOpenActiveWarn`) — `info` только при изменении `status` ИЛИ
  `filled_quantity` → AC-EDGE.4 / AC-EDGE.5
- ОБЯЗАН: `internal/trading_robot/supervisor/runner.go` `defaultConvergeInterval` = 1 мин (вместо 30 c)
  → AC-HAPPY.7
- ОБЯЗАН: `internal/trading_robot/supervisor/runner.go` `converge` — пер-роботный джиттер стартового
  тика, детерминированный от стабильного признака робота (напр. hash/индекс `robotID`), НЕ от
  `time.Now()` → AC-HAPPY.7

### Компоненты
- ОБЯЗАН: общий матчинг-признак заявки «OrderId OR ExecId» применяется согласованно в
  `GetOrderByID` и `UpdateOrderFilledQuantity` (одна и та же семантика поиска) → AC-HAPPY.1 / AC-HAPPY.4
- ОБЯЗАН: `Segment(robotID)` остаётся идемпотентным (созданный из события сегмент переиспользуется
  фасадом) → AC-HAPPY.6

### Тестирование
- ОБЯЗАН: integration с реальной БД для store-слоя (миграция, поиск по обоим ключам,
  idempotency CreateOrder, монотонность fill) → AC-HAPPY.1/2/4, AC-ERR.3
- ОБЯЗАН: unit для `ApplyOrderState` (ветки «новый робот»/чужой/ошибка БД, дописывание связки)
  → AC-HAPPY.3/5, AC-EDGE.3, AC-ERR.1
- ОБЯЗАН: unit для `book_recovery` с spy-logger (подавление повторного `info`) → AC-EDGE.4/5
- ОБЯЗАН: unit для `runner` (интервал 1 мин, джиттер) → AC-HAPPY.7

## Область изменений
Создать:
- миграция goose (колонка `finam_orders.exec_id`)

Изменить:
- `internal/store` (домен + `order_store.go`)
- `internal/trading_robot/executor/executor.go`
- `internal/trading_robot/order_stream/real_order_streaming.go`
- `internal/trading_robot/position/order_apply.go`
- `internal/trading_robot/position/book_recovery.go`
- `internal/trading_robot/position/shared.go` (DTO `BrokerOrder.ExecID`)
- адаптер GetOrders (main.go): заполнять `ExecID` в `BrokerOrder`
- `internal/trading_robot/supervisor/runner.go`
- `internal/events/types.go`
- GetOrders-путь восстановления (`brokerOrderReader`)

Не трогать:
- `internal/store/position_store.go` — `closing→failed` остаётся запрещённым (это t-43, баг №1)
- engine / strategies — механика сигналов не меняется
- механика подтверждения филла (закрытие через стрим/GetOrders) не меняется
