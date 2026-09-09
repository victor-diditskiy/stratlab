# Ограничения: Персистентное закрытие и восстановление закрываемых позиций (t-27)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md (testify; БД-интеграция только с TEST_DATABASE_URL)

## Специфика задачи

### Ключевые решения (из requirements — каркас проектирования)
- **Нет миграции** — на `finam_positions.status` нет CHECK, статус — строка (треб. 1, Q2).
- **Нет re-issue / повторного размещения close на рестарте** (треб. 13, Q1) — активному брокерскому
  близ-ордеру доверяем, fill детектится на следующем рестарте. Это АННУЛИРУЕТ proposal §2 re-issue
  ветку в `onCloseSignal` и §3.6 публикацию свежего близ-сигнала в `RobotPositionFacade.Restore`.
- **`openOfLocked` остаётся строго `open`** (треб. 8) — только `open` пере-close-абельна штатным близ-путь.
- **Стратегия `universal_classic` не меняется** (треб. 15, Q3).
- **Сверка `open`-позиций ведётся и по близ-, и по открывающим ордерам (Q7)** — детект phantom-open;
  `MarkFailed` допускает исходный `open` (помимо `draft`) для отката неподтверждённой позиции.
- **Метрика held-closing НЕ в t-27** (Q8) — дефер в t-26 robot-metrics.

### Структура (новые/изменяемые файлы)

**store (`internal/store/`)**
- ОБЯЗАН: `finam_position.go` — константа `PositionStatusClosing = "closing"` → AC-HAPPY.1, AC-EDGE.9
- ОБЯЗАН: `position_store.go` — рефактор общего `transition`: допустимые from-статусы выносятся в параметр
  (не глобально расширять текущий хардкод `draft|open` — иначе откроются недопустимые переходы) → AC-ERR.1
- ОБЯЗАН: `position_store.go` — `MarkClosing(ctx, id, closeOrderID string, requestedAt time.Time)` =
  переход `open→closing` + аудит, проставляет `close_order_id`, `updated_at`; недопустимый from → ошибка
  → AC-HAPPY.1, AC-EDGE.7/9
- ОБЯЗАН: `position_store.go` — `RevertClosing(ctx, id string)` = `closing→open` + аудит, `close_order_id IS NULL`
  → AC-HAPPY.6, AC-EDGE.9, AC-ERR.1
- ОБЯЗАН: `position_store.go` — `ClosePosition` допустимый from включает `closing` (вместе с draft|open) → AC-HAPPY.2/4
- ОБЯЗАН: `position_store.go` — выбор позиций `open + closing` робота: `GetClosingOrOpenPositionsByRobot(ctx, robotID)`
  (или общий селектор по `status IN ('open','closing')`), по образцу `getPositionsByRobotStatus` → AC-HAPPY.4/5/6
- ОБЯЗАН: `position_store.go` — `MarkFailed` допустимый from включает `open` (помимо `draft`) — откат
  phantom-open `open_not_confirmed` → AC-EDGE.11, AC-ERR.1
- ОБЯЗАН: `position_store.go` — `SetCloseOrderID(ctx, id, closeOrderID)` — проставление/сверка
  `close_order_id` у уже-`closing` позиции с активным близ-ордером (треб. 11, AC-HAPPY.5). НЕ через
  `MarkClosing` (на уже-в-целевом `transition` — идемпотентный no-op, ид не обновит): отдельная
  операция, обновляет только `close_order_id`/`updated_at` БЕЗ новой аудит-записи. Идемпотентна по
  уже-проставленному id (повторный Restore не дублирует аудит); при более позднем активном близ-ордере
  (по TransactAt) — обновляет на него. Если `close_order_id` подтверждённого закрытия уже есть —
  не перетирает.
- НЕ ДОЛЖЕН: `MarkPending`/`MarkFailed`/`MarkOpen` терять строгость (по-прежнему только из валидного
  исходного статуса — через пер-операционный набор from) — причина: инварианты восстановления draft

**position (`internal/trading_robot/position/`)**
- ОБЯЗАН: `shared.go` — интерфейс `positionStore` дополняется `MarkClosing`, `RevertClosing`,
  `SetCloseOrderID`, `GetClosingOrOpenPositionsByRobot` → AC-HAPPY.1/4/5/6
- ОБЯЗАН: `book.go` — `onCloseSignal`: в коротком гейт-локе зарезервировать pending (как onOpenSignal),
  вне лока вызвать `MarkClosing`; при сбое — снять pending (rollback), вернуть критическую ошибку; при успехе —
  зафиксировать pending.positionID и обновить снапшоты byPos/bySymbol на `closing` → AC-HAPPY.1, AC-EDGE.7
  (порядок «резерв-затем-персист-с-rollback» — П4/AC-RACE.8, симметрично onOpenSignal/CreatePosition)
- ОБЯЗАН: `book.go` — `applyCloseResult`: success → `ClosePosition` + удаление из канона; failure →
  `RevertClosing` + снятие pending → AC-HAPPY.2, AC-HAPPY.6, AC-ERR.4
- ОБЯЗАН: `book.go` — `GetPosition`: возвращать held `open | closing | pending` (через новую
  `heldOfLocked`-проверку), `openOfLocked` оставить как есть → AC-HAPPY.3
- ОБЯЗАН: `book.go` — `onOpenSignal`: гейт на существующую `closing` позицию (аналог open-гейта),
  чтобы закрыть второй open → AC-EDGE.6. Гейт использует held-проверку (всегда `open | closing |
  pending`), а НЕ только `openOfLocked` (строго `open`) — иначе held-`closing` не блокирует второй open.
  Треб. 9/AC-EDGE.6/AC-EDGE.3.
- ОБЯЗАН: `book_recovery.go` — переписать `RestorePositions`: загрузить open+closing+draft; при непустой
  выборке один раз `GetOrders` (ранний выход, если сверять нечего — AC-EDGE.15/П2); индексировать ордера по
  `parseOrderLabel`; для каждой open|closing классифицировать: (1) релевантный близ-ордер
  (robotID+positionID+side=opposite, последний по TransactAt): FILLED→ClosePosition, ACTIVE→стать closing +
  close_order_id БЕЗ размещения, нет/терминальный→перейти к (2); (2) сверка открывающего ордера
  (side==Side): FILLED→open, нет/терминальный→MarkFailed(open_not_confirmed), ACTIVE→open+Warn. Draft-обработку
  сохранить без изменений → AC-HAPPY.4/5/6, AC-EDGE.1/2/3/8/11/12/13/15, AC-ERR.2/3
- ОБЯЗАН: `book_recovery.go` — восстановленная `closing` кладётся в held (канон byPos/bySymbol, статус
  closing) без повторного размещения; идемпотентность повторного Restore (дедуп по positionID) → AC-EDGE.4
- ОБЯЗАН: `facade.go` — `Restore`: НЕ публикует близ-сигнал; только восстанавливает позиции и логирует
  с `robot_id/run_id/symbol/position_id/order_id` → AC-HAPPY.5, треб. 14
- НЕ ДОЛЖЕН: меняться поток `Restore → Start` (порядок восстановления до активации воркера AC-EDGE.12)

**engine (`internal/trading_robot/engine/`)**
- ОБЯЗАН: `engine.go` (last-day ветка, ~стр. 279-286, `position != nil && hour > 10`): if
  `position.Status == PositionStatusClosing` — трактовать как близ-ИДУЩУЮ, а НЕ «has open position»:
  НЕ логировать CRITICAL и не останавливать как ошибку; корректно завершить через `sendBizStop`
  (last_day → stopped) с Info/Warn-логом «close in progress». Стратегия `universal_classic` НЕ трогается
  (генерирует близ только для `open`) → AC-EDGE.16. Тест: engine_test.go (held-closing в last day).
- НЕ ТРОГАТЬ: логику `isLastDayOfAppeal`, гейты стратегии, супервизорную финализацию last_day.

**monitoring (`internal/monitoring/`)**
- НЕ ДОЛЖЕН: вводить метрику в t-27 — held-closing наблюдаемость отложена в t-26 robot-metrics (Q8).
  В t-27 — только логирование восстановленных `closing` (поле-причина классификации) в book_recovery/facade.

### Компоненты (сигнатуры/инварианты)
- ОБЯЗАН: `transition` принимает набор допустимых from-статусов; идемпотентность по to-статусу сохраняется
  (уже-в-целевом → no-op), недопустимый from → `ErrPositionInvalidTransition` → AC-ERR.1, AC-EDGE.10
- ОБЯЗАН: `positionStore` интерфейс — только добавления (ничего не удалять/переименовывать из существующих
  методов) → область изменения, минимум хирургии
- ОБЯЗАН: held=closing-позиция блокирует open (движок через `GetPosition` уже передаёт non-nil) и НЕ
  пере-close-абельна (стратегия близ только при status==open) → AC-HAPPY.3, AC-EDGE.6
- НЕ ДОЛЖЕН: появляться `CancelOrder` (решение) и фоновый поллер по близ-заявкам → причина: границы
  proposal §8 (закрытие активной-на-рестарте заявки доводится следующим рестартом)

### Тестирование
- ОБЯЗАН: store — `MarkClosing` (open→closing; недопустимый from), `RevertClosing` (closing→open; недопустимый),
  `ClosePosition` из `closing`, выборка open+closing, идемпотентность → AC-HAPPY.1/2, AC-EDGE.9/10, AC-ERR.1
- ОБЯЗАН: book (unit, фейк-positionStore) — happy close через closing; failure → revert в open; held/GetPosition
  возвращает closing; onOpen блокируется при closing; сбой MarkClosing → крит без pending
  → AC-HAPPY.1/2/3, AC-EDGE.5/6/7, AC-ERR.4
- ОБЯЗАН: book_recovery (unit, таблица) — open|closing × {FILLED/ACTIVE/no-order/terminal} × {side-совпадает/
  отличается}; «последняя по TransactAt»; идемпотентность; critical GetOrders/transition
  → AC-HAPPY.4/5/6, AC-EDGE.1/2/3/4/8, AC-ERR.2/3
- ОБЯЗАН: e2e с recordingOrderPlacer (cmd стратегия) — крэш после размещения close, рестарт: FILLED→closed,
  ACTIVE→closing k брокеру ПОВТОРНО ордер НЕ уходит (решение Q1) → AC-HAPPY.5
- ОБЯЗАН: БД-интеграция — статусы/аудит `open→closing→closed`, `closing→open` (под TEST_DATABASE_URL)
  → AC-HAPPY.1/2/6, AC-EDGE.9

## Область изменений
Создать:
- (тесты) `position/book_recovery_*_test.go` расширение, `store/position_*_closing` тесты — под TEST_DATABASE_URL

Изменить:
- `internal/store/finam_position.go` (PositionStatusClosing), `internal/store/position_store.go` (transition/MarkClosing/RevertClosing/ClosePosition/выборка)
- `internal/store/robot_*_store.go` — нет (не относится)
- `internal/trading_robot/position/shared.go`, `book.go`, `book_recovery.go`, `facade.go`
- тесты: `book_test.go`, `book_recovery`/`facade_test.go`, `db_integration_test.go`, store `position`-тесты

Не менять (метрика перенесена): `internal/monitoring/metrics.go`, интерфейс `position/metricsRecorder`,
`nopMetrics` — метрика held-closing в t-26 (Q8); в t-27 только лог через существующий zap-логирование.

Не трогать:
- `internal/trading_robot/strategies/...` — стратегия не меняется (треб. 15)
- `internal/trading_robot/executor/...`, `order_management/...` — размещение/брокер без изменений (нет Cancel, нет поллера)
- `internal/events/async_bus.go` — воркер-хендлер/эскалация не меняются
- `internal/store/robot_run_store.go` / supervisor / lease — вне t-27
- точная имплементация `GetPosition` held и open-of-locked не должна ломать AC-EDGE.4/5 поведение GetPosition после Stop
