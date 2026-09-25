# Ограничения: независимый position manager — risk, opening, restore, стрим (T-32)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md / domain/trading-position, domain/trading-executor

## Специфика задачи

### Схема БД (уже выяснено при анализе)
- **ОБЯЗАН:** переиспользовать существующую колонку `finam_orders.filled_quantity` (миграция `20260826000004`),
  НЕ добавлять новую. Сейчас она пишется один раз при размещении (`executor.go:202/219` = `OrderState.ExecutedQuantity`
  на приёме, т.е. `0`). T-32 переводит её в **авторитетный объём**: write-through из пути подтверждения
  (OrderStreamHandler/`GetOrders`/restore) → AC-EDGE-CLOSE.1, AC-EDGE-STREAM.2.
- **ОБЯЗАН:** статус `opening` вводить **без DDL** (`finam_positions.status` — `VARCHAR(20)` без CHECK, миграция
  `20260831000001`): переименовать константу + добавить **data-миграцию**
  `UPDATE finam_positions SET status='opening' WHERE status='pending'` (легаси-строки) → AC-EDGE-OPEN.2.

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/trading_robot/risk_management/risk.go` (новый) — `RiskManager.ComputePositionSize(ctx, *SizeRequest)(int64,error)`,
  `SizeRequest{RobotID,Symbol,Side,Price,PriceStep}`, `FixedAllocationRisk` (сайз `Size`, дефолт `1`, цену/equity
  пока игнорирует) → AC-HAPPY-RISK.1/2, AC-EDGE-RISK.1/3, AC-ERR-RISK.1.
- ОБЯЗАН: `internal/store/position_store.go` — `MarkPending`→`MarkOpening` (`draft→opening`, идемпотентен);
  `MarkOpen` from `draft|opening`; `MarkFailed` from `draft|opening|open`; `ClosePosition` НЕ трогать (`opening`
  в fromStatuses не добавлять); `GetClosingOrOpenPositionsByRobot`→**`GetHeldPositionsByRobot`** (`open|closing|opening`)
  → AC-HAPPY-OPEN.1, AC-EDGE-OPEN.1/2/3, AC-HAPPY-RESTORE.8.
- ОБЯЗАН: `internal/store/order_store.go` — метод write-through **`UpdateOrderFilledQuantity(ctx, orderID, filled)`**
  (обновление `filled_quantity` подтверждённым fill) + чтение в `BrokerOrder.FilledQuantity`
  → AC-EDGE-STREAM.2, AC-EDGE-CLOSE.1.
- ОБЯЗАН: `internal/trading_robot/position/shared.go` — интерфейс `positionStore` (MarkOpening,
  GetHeldPositionsByRobot); `BrokerOrder` + поле `FilledQuantity int64`; интерфейc write-through заявки
  → AC-HAPPY-RESTORE.6, AC-EDGE-CLOSE.1.
- ОБЯЗАН: `internal/trading_robot/position/book.go` — `onOpenSignal`: гейты → CreatePosition(draft) →
  **MarkOpening** → риск-сайз → request; `applyOpenResult` success: остаётся `opening`, **класть `opening` в канон
  (held)**, снять pending, `open` НЕ ставить; `onCloseSignal`: размер закрытия из канона (`filled_quantity`), НЕ из
  риска; единый метод **`closeSizeOfLocked(positionID)`** (returns `filled_quantity` открывающей из канона),
  вызывается **только** после прохождения `openOfLocked` (`Status==Open`), live и restore — один источник;
  `heldOfLocked` +`|| opening`; флаг **`reconciled` per-(robotID,symbol)** (собственный в `bookSegment`
  каждого робота, не общий на символ) + **гейт в ОБОИХ путях размещения** — `onOpenSignal` И `onCloseSignal`
  (режект `not_reconciled`), единый общий guard перед открытием и закрытием → AC-HAPPY-OPEN.2-4,
  AC-EDGE-OPEN.4/6, AC-EDGE-RESTORE.1/.9, AC-EDGE-CLOSE.1.
  Порядок проверок закрытия: по `opening` отсекается `no_position` **до** чтения размера закрытия из канона;
  `filled_quantity` читается только для закрытия по подтверждённой `open` (→ AC-EDGE-CLOSE.2).
- ОБЯЗАН: `internal/trading_robot/position/book_recovery.go` — `reconcileOpenClosing` ветка `opening`
  (FILLED→open; ACTIVE→`restorePending→restoreOpening`; **settled-partial→open c факт.fill**; terminal-no-fill/
  нет→`opening→failed`+ошибка), использование `GetHeldPositionsByRobot` → AC-HAPPY-RESTORE.4-7, AC-EDGE-RESTORE.7.
- ОБЯЗАН: новый `internal/trading_robot/order_stream/` — `OrderStreamProvider` (один поток на счёт на жизнь
  ПРОЦЕССА: `Start(accountID, onLost)` идемпотентно, `Stop()` при остановке, НЕ refcount овнеров по роботам —
  потребитель заявок `PositionBook`; per-счёт ctx/cancel, reconnect/backoff ≤ `MaxAttempts`, единый
  process-wide `onLost`, `Stop`/`IsRunning`) и `OrderStreamHandler` (атрибуция `comment=robotID:positionID:side`,
  маршрут в сегмент, идемпотентно/монотонно, first-convergence) → AC-HAPPY-STREAM.1-7, AC-ERR-STREAM.1.
- ОБЯЗАН: `internal/trading_robot/supervisor/runner.go` — лёгкая загрузка held без `GetOrders`; фоновая
  конвергенция (стрим primary / GetOrders fallback); ре-арм гейта при рестарте процесса;
  робот-рестарт → гейт открыт пока жив стрим (onLost → закрыт) → AC-HAPPY-RESTORE.1/2, AC-EDGE-RESTORE.1-3.
- ОБЯЗАН: `internal/events/types.go` — удалить `StrategySignal.Size` → AC-EDGE-RISK.2; интерфейсы
  `AccountOrderSubscriber` (→AC-HAPPY-STREAM.3).
- ОБЯЗАН: `internal/di/robot_process.go` — `NewPositionBook(..., risk)` все ~14 вызовов → AC-EDGE-RISK.4.
- ОБЯЗАН: `internal/monitoring/metrics.go` — `StreamLost/Reconnected/ReconnectExhausted` (атрибуция robotID)
  → AC-HAPPY-STREAM.9.
- НЕ ДОЛЖЕН: добавлять `opening` в `ClosePosition.fromStatuses` и переход `opening→closing` — opening не
  закрывается напрямую, только `open→closed`/`failed` → AC-EDGE-OPEN.3, AC-EDGE-CLOSE.2.
- НЕ ДОЛЖЕН: из воркера вызывать `MarkOpen`/`ClosePosition` (fill-open/closed) — single-author
  → AC-ERR-OPEN.2.
- НЕ ДОЛЖЕН: персистить самовычисленный объём на позиции (нет колонки объёма у `finam_positions`, и она не
  нужна — источник `filled_quantity` открывающей) → AC-HAPPY-RESTORE.6, AC-EDGE-CLOSE.1.

### Компоненты / ответственность
- ОБЯЗАН (терминология): статус открывающей заявки — **только `opening`** (`pending` как статус удалён, req 15).
  In-memory `pending`/`pendingPos` в сегменте — **корреляция по requestID / восстановленная `opening`**, НЕ статусы
  (гейты `in_flight` по `pending`, `open_pending` по `pendingPos`). Для исключения путаницы со статусом при
  реализации рекомендуется переименовать in-memory поля: `s.pending` → `s.inFlight`, `s.pendingPos` →
  `s.openingHold` (или оставить с явным комментарием «не статус»).
- ОБЯЗАН: **single-author** — fill-подтверждаемые `opening→open`/`closing→closed` пишет только
  `OrderStreamHandler` (равнозначно `GetOrders`/restore); воркер — команды + rejection (`MarkFailed`,
  `RevertClosing`) → AC-ERR-OPEN.2, AC-HAPPY-STREAM.4/5, AC-EDGE-STREAM.3.
- ОБЯЗАН: гейт `reconciled` — per-(robotID,symbol) (собственный флаг в `bookSegment` каждого робота, роботы по
  одному символу его не «делят»), in-memory; блокирует **размещение** (open и close: оба размещают заявку,
  единый guard перед обоими путями) на несведённом символе (режект `not_reconciled`), пустой активный
  инвентарь → сведён сразу → AC-EDGE-RESTORE.1/.9, AC-HAPPY-RESTORE.2.
- ОБЯЗАН: канон сегмента хранит held-объём (`opening → open`) как факт брокера для размера закрытия → AC-EDGE-CLOSE.1.
- НЕ ДОЛЖЕН (типизация): `ExecutionRequest.Size` — `int` (`events/types.go:93`), тогда как `RiskManager` (→`int64`)
  и `filled_quantity`/`BrokerOrder.FilledQuantity` (→`int64`) — 64-битные. При простановке `req.Size` делать
  явное приведение `int64→int` (сайзы контрактов малы, переполнение не ожидается, но без implicit-конверсии)
  → AC-HAPPY-RISK.2, AC-EDGE-CLOSE.1.
- НЕ ДОЛЖЕН: вводить per-(robotID,symbol) партиции в `bookSegment` (инвариант v1, Q1) — только per-робот сегмент.
- НЕ ДОЛЖЕН: держать `segMu` поверх сети/БД (короткая critical section только памяти).

### Тестирование (пакеты/требования)
- ОБЯЗАН unit `internal/trading_robot/risk_management`: дефолт; size≤0/ошибка → отказ+cleanup (`opening→failed`,
  не критическая) → AC-HAPPY-RISK.1, AC-EDGE-RISK.1, AC-ERR-RISK.1.
- ОБЯЗАН unit `internal/store/position_store_test.go`: `MarkOpening` идемпотентен/недопустимый from;
  `MarkOpen`/`MarkFailed` из расширенных fromStatuses; `ClosePosition` из `opening` → ошибка; `GetHeldPositionsByRobot`
  возвращает `open|closing|opening` → AC-EDGE-OPEN.1/2/3, AC-HAPPY-RESTORE.8.
- ОБЯЗАН unit `internal/store/order_store`: `UpdateOrderFilledQuantity` (обновление, идемпотентность, чтение)
  → AC-EDGE-STREAM.2.
- ОБЯЗАН unit `internal/trading_robot/position/book_test.go`/`facade_test.go`: открытие-остаётся-opening+pending снят;
  held-гейт по `opening`; закрытие по `opening`→`no_position` (доп. проверка — чтение объёма из канона
  (`closeSizeOfLocked`) по `opening` НЕ вызывалось, напр. spy на канон); single-author (воркер не пишет
  fill-open/closed); отказ
  размера→cleanup (откат из `opening`, БД уже `opening`) и сбой `MarkOpening`→cleanup (откат из `draft`, БД осталась
  `draft`) — два различимых теста; reconciled-гейт — блокирует и open, и close (`not_reconciled` для обоих путей),
  пустой инвентарь→сведён → AC-HAPPY-OPEN.2, AC-EDGE-OPEN.4/6, AC-ERR-OPEN.2, AC-EDGE-RESTORE.1/.9,
  AC-HAPPY-RESTORE.2.
- ОБЯЗАН unit `book_recovery_test.go`: восстановление `opening` FILLED/ACTIVE/settled-partial/terminal; объём из
  `filled_quantity` → AC-HAPPY-RESTORE.4-7.
- ОБЯЗАН unit `order_stream/*_test.go`: идемпотентный `Start` один раз на счёт (без refcount по роботам) +
  подписка process-level хендлера без дубля; атрибуция метки; ignore чужой/непарсящейся; монотонность/stale;
  реплей=тот же путь+первая сходимость; полное закрытие→closed / частичный→остаток; единый process-wide
  `onLost` (ре-арм всех гейтов); метрики `{account}` → AC-HAPPY-STREAM.1-9, AC-ERR-STREAM.1.
- НЕ ДОЛЖЕН: реальная БД-за пейд только через `TEST_DATABASE_URL` (репо-конвенция); фейки допустимы только для
  orderPlacer/брокера.

## Область изменений
**Создать:**
- `internal/trading_robot/risk_management/risk.go` (+ `risk_test.go`)
- `internal/trading_robot/order_stream/order_stream_provider.go`, `order_stream_handler.go` (+ тесты)
- `migrations/<ts>_position_pending_to_opening.sql` (data: `UPDATE ... status='opening' WHERE status='pending'`)

**Изменить:**
- `internal/store/finam_position.go` (enum, PositionStatusOpening)
- `internal/store/position_store.go` (MarkOpening, fromStatuses, GetHeldPositionsByRobot)
- `internal/store/order_store.go` (UpdateOrderFilledQuantity)
- `internal/trading_robot/position/shared.go` (positionStore, BrokerOrder.FilledQuantity)
- `internal/trading_robot/position/book.go`, `book_recovery.go`, `facade.go` (описанное выше)
- `internal/trading_robot/supervisor/runner.go`, `internal/trading_robot/executor/executor.go` (write-through,
  только если требуется вне подтверждающего пути)
- `internal/events/types.go`, `internal/di/robot_process.go`, `internal/monitoring/metrics.go`
- `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go` (убрать `Size` в сигнале)
- тесты: `book_test.go`, `book_closing_test.go`, `book_recovery_test.go`, `facade_test.go`, `position_store_test.go`,
  `helpers_test.go`, бенчи/хелперы (`NewPositionBook`)

**Не трогать:**
- `internal/price/provider/realtime_provider.go` — только образец для `OrderStreamProvider`, сама не меняется;
- `finam-клиент`/`order_management/order_placer.go` — метка/GetOrders сохраняются, новых брокерских API не вводим
  кроме использования `StreamingService` заявок счёта;
- персист объёма на позиции — не заводить колонку `qty` у `finam_positions` (источник — `filled_quantity` заявки);
- `position`-инвариант v1 (≤1 открытая на (robotID,symbol)) и паттерн per-робот сегмента — сохранить.
