# Требования: Серия багов атрибуции стрима заявок и сверки закрытия (t-42)

## Резюме задачи

Исправить три дефекта торгового робота, найденных по рантайм-логам (11 роботов, CRU6@RTSX):
потерю атрибуции stream/GetOrders-событий из-за расхождения ключей OrderId/ExecId (баг №2),
потерю prereplay-событий на старте до создания сегмента робота (баг №3) и периодический
reconcile-спам held-позиций (баг №4). Решения зафиксированы в proposal.md; баг №1
(`closing→failed`) ведётся отдельно в t-43.

## Уточнения

[Q]: Как поступить с историческими записями finam_orders, у которых ExecId не сохранялся?
[A]: Не backfill. Старые записи догоняются через восстановление по `position_id` (t-43);
новые записи пишут оба id.

[Q]: Допустимо ли создавать сегмент робота из ApplyOrderState до старта его фасада?
[A]: Да. Segment(robotID) идемпотентен, фасад при старте переиспользует тот же сегмент и
проставляет runID/robotName.

[Q]: Что считать «изменением состояния» для подавления info-лога подтверждения (баг №4/B)?
[A]: Статус позиции + заполненный объём (filled_quantity).

## Финальные требования

### Баг №2 — атрибуция по двум ключам OrderId/ExecId
1. Добавить в `finam_orders` колонку `exec_id` (TEXT, nullable; `order_id` остаётся ключом строки)
   и поле `store.FinamOrder.ExecID`.
2. `persistOrder` пишет `order_id = orderIDOf(state)` (непустой, как сейчас) и `exec_id = state.ExecId`.
3. `convertOrderState` (stream) и путь GetOrders кладут в событие оба id — `OrderID` и `ExecID`.
   GetOrders-путь (`ReconcileFromOrders` → `brokerOrderToEvent`) строит события по обоим id и гонит их
   через тот же `ApplyOrderState`/fallback-матч, что и live-стрим (единый инпут, треб. 28/29). Для этого
   DTO `BrokerOrder` (shared.go:70-77, сейчас только `ID`) расширяется полем `ExecID`, заполняется в
   адаптере GetOrders; `brokerOrderToEvent` кладёт `OrderID=bo.ID`, `ExecID=bo.ExecID`.
4. Поиск записи и write-through заполнения fill (`UpdateOrderFilledQuantity`) матчатся по
   `order_id IN (O,E) OR exec_id IN (O,E)`, где O/E — оба id события. Сбой write-through возвращается
   ошибкой (НЕ подавляется) — фасад эскалирует (AC-ERR.2).
5. При нахождении по одному полю дописывать отсутствующее второе в запись (установка связки).
6. Исторические записи не бэкфилятся; их конвергенция обеспечивается восстановлением по
   `position_id` (см. t-43). Новые записи несут оба id.

### Баг №3 — событие с валидной меткой до создания сегмента
7. В `ApplyOrderState` при `!known`-сегменте: читать позицию по `GetPositionByID`; если найдена и
   `RobotID` совпадает с меткой — создать/получить сегмент `Segment(robotID)` и применить событие.
8. Для отсутствующей/чужой позиции сохранить прежний `ignored` (AC-EDGE-STREAM.1); сегмент не
   плодится от мусорных меток.
9. Сбой чтения позиции из БД возвращается ошибкой (не глушится как ignore).

### Баг №4 — reconcile-спам
10. `info`-подтверждение восстановления (`restoreKeptHeld`; для единообразия `restoreOpenConfirmed`
    и `restoreOpenActiveWarn`) выдаётся только при изменении статуса позиции или `filled_quantity`
    с прошлого тика; иначе подтверждение не логируется на `info`.
11. `defaultConvergeInterval` = 1 мин (вместо 30 c).
12. Стартовый тик `converge` сдвигается пер-роботным джиттером — смещение детерминированное, от
    стабильного признака робота (напр. hash/индекс `robotID`), НЕ от `time.Now()`: роботы не стартуют
    сверку синхронно на одной временной границе, тест джиттера стабилен.

## Область изменений

- Домены этого сервиса: trading robot position/stream/executor, store, supervisor/runner,
  order_stream.
- File патчи: `internal/store/order_store.go`, `internal/store/*domain*`, миграции (goose),
  `internal/trading_robot/executor/executor.go`, `internal/trading_robot/order_stream/real_order_streaming.go`,
  `internal/trading_robot/position/order_apply.go`, `internal/trading_robot/position/book_recovery.go`,
  `internal/trading_robot/position/shared.go` (DTO `BrokerOrder.ExecID`), адаптер GetOrders (main.go),
  `internal/trading_robot/supervisor/runner.go`, `internal/events/*`.
- Зависимости от других сервисов: нет (только Finam API — для информации; реализация не в этом
  микросервисе).
