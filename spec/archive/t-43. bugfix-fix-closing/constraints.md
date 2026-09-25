# Ограничения: bugfix-fix-closing — серия багов закрытия (t-43)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md (wrap ошибок через `pkg/errors`; sentinel — `ErrPositionInvalidTransition`; контекст первым параметром)
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md (юнит на фейках/моках; store-интеграция за `TEST_DATABASE_URL`; `-race` для async)
- Домен → .claude/skills/domain/trading-position.md (слои PositionBook/segment/facade, segMu, pending, invariant v1)

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/trading_robot/position/book.go`
  - `onCloseSignal` — убрать блок `MarkClosing` (+ снапшот/лог closing); сохранить гейты/pending/`closeSizeOfLocked`/возврат request → AC-HAPPY.1, AC-EDGE.1/2
  - `applyCloseResult` — success → `MarkClosing(p.ID, res.OrderID, now)` + снапшот closing + лог; fail (после исчерпания retry, retry в фасаде) → позиция остаётся open → AC-HAPPY.2, AC-ERR.1
- ОБЯЗАН: `internal/trading_robot/position/facade.go`
  - `onStrategySignal` — retry-петля для close-intent (backoff до N): 1-я попытка `f.exec.Place(request)`,
    2-я..N-я — `f.exec.PlaceRetry(request)` (БЕЗ RequestID-дедупа — повторно реально переразмещает, см. executor)
    → AC-EDGE.4, AC-EDGE.6, AC-ERR.1/2/6
  - НЕ переносить retry в `bookSegment` (`applyCloseResult`) — у сегмента нет `Place`, разделение слоёв T-22
  - на отказ НЕ доводить результат до `applyCloseResult`: терминальный отказ обрабатывает фасад
    (снять `pending[symbol]`, критическая эскалация, позиция остаётся `open`) → AC-ERR.1/7
  - ОБЯЗАН: логировать retriable-исход уровнем **Warn** (перед backoff): robot_id/robot_name/run_id/symbol/
    position_id, попытка `(i/N)`, backoff, reason; при успехе после ≥1 retry — Info/Warn «placed after N attempt(s)» → T-3.4
- ОБЯЗАН: `internal/trading_robot/position/book_recovery.go`
  - `RestorePositions`/`byPos` — fallback-атрибуция для заявок без корректного comment: **приоритетно
    `GetOrdersByPositionID(p.ID)`** (по `position_id`, устойчиво к расхождению ключа OrderId/ExecId —
    t-42 баг №2); `GetOrderByID(order_id)` — только доп. признак → AC-HAPPY.4/5, AC-EDGE.3
  - `reconcileOpenClosing`(терминальная близ для closing) и `failInconsistentClosing`/`restoreKeptHeld` — терминальная близ → `RevertClosing` + критическая эскалация (вместо `MarkFailed` из closing) → AC-ERR.4
  - `reconcileOpening` — fallback-атрибуция открывающей → AC-EDGE.3
- ОБЯЗАН: `internal/trading_robot/position/order_apply.go`
  - `applyCloseRejected` — `RevertClosing` + возврат критической ошибки (вместо тихого nil) → AC-ERR.3
- НЕ ДОЛЖЕН: менять `internal/store/position_store.go` (from-statuses `MarkFailed`/`MarkClosing`/`RevertClosing`) — инвариант `closing→failed` запрещён, изменения только в тестах → AC-ERR.5
- ОБЯЗАН: `internal/trading_robot/executor/executor.go` — добавить метод `PlaceRetry(ctx, req)`: размещение ордера
  без подавления дубликатом по `RequestID` (обходит `e.seen`; безопасно, т.к. вызывается только после подтверждённого
  «заявка не создана» и строго последовательно фасадом). Дедуп `Place` по `RequestID` и `persistOrder` (Пишет `PositionID`)
  НЕ меняются → AC-EDGE.6, AC-ERR.1; интерфейс `orderExecutor` (facade.go:44) и фейк `fakeExecutor` (facade_test.go) — +метод
- Провод: `NewRobotPositionFacade` принимает `orderExecutor` (теперь +`PlaceRetry`); тип, передаваемый через
  `supervisor.Executor` (runner_wiring.go:29), обязан тоже нести `PlaceRetry` (добавить в этот интерфейс)
  ЛИБО BuildFacade должен работать с конкретным `*executor.Executor`. Зафиксировать вариант при реализации (компиляция).
- НЕ ДОЛЖЕН: менять `internal/trading_robot/supervisor/runner.go` (`converge`) — Warn на остаётся, регрессий нет → AC-ERR.4

### Компоненты
- ОБЯЗАН: константы retry (в фасаде, семантика как `restoreOrdersBackoff`):
  ```go
  const (
      closePlaceMaxAttempts = 3                       // всего вызовов Place (1-я + до 2 retry)
      closePlaceBackoff0    = 200 * time.Millisecond  // перед retry №1
      closePlaceBackoff1    = 400 * time.Millisecond  // перед retry №2
  )
  ```
  → AC-ERR.1, AC-EDGE.4
- ОБЯЗАН: цикл retry уважает `ctx.Done()` (не растягивает graceful-shutdown); `pending[symbol]` удерживается всё время retry → AC-EDGE.4
- ОБЯЗАН: критерий «заявка не создана» для списания попытки = `err != nil` ИЛИ `!Success && !Critical`;
  `!Success && Critical` → не retry, критическая эскалация → AC-ERR.1/2
- ОБЯЗАН: защита от пустого `res.OrderID` при `Success` (не фиксировать `closing` на пустом ордере) → AC-EDGE.5
- ОБЯЗАН (`book.go` `applyCloseResult`, success): вызывать `MarkClosing` ТОЛЬКО пока позиция ещё `open`;
  если стрим уже закрыл её (`closed`) — снять `pending`, вернуть nil (no-op, без эскалации) → AC-EDGE-STREAM-CLOSE
- ОБЯЗАН (`book.go` `applyCloseResult`): удалить ветку `!res.Success` → `RevertClosing` (после T-1 позиция на отказе
  `open`, а `RevertClosing` допускает только `closing`); fail обрабатывает фасад → AC-ERR.7
- ОБЯЗАН: выход из `closing` — только через `RevertClosing` (валидный `closing→open`); прямой `closing→failed` не вводить → AC-ERR.4/5
- НЕ ДОЛЖЕН: нарушать дисциплину `segMu` (короткие критсекции «только память», не поверх сети/БД) и invariant v1 (≤1 open на (robotID,symbol)) → AC-EDGE.2

### Тестирование
- ОБЯЗАН юнит: `book_closing_test.go` — `TestClose_OrderCreated_ThenClosing`, `TestClose_PlaceFail_Retries_ThenEscalate`, защита OrderID → AC-HAPPY.1/2, AC-ERR.1, AC-EDGE.5
- ОБЯЗАН юнит: `order_apply_test.go` — `TestCloseRejectedEscalates` → AC-ERR.3
- ОБЯЗАН юнит: `book_reconciled_test.go` — `TestRestore_CloseOrderViaLocalFallback`, `TestRestore_TerminalClose_Escalates`, opening-fallback → AC-HAPPY.4, AC-ERR.4, AC-EDGE.3
- ОБЯЗАН юнит: `facade_test.go` — retry + pending-гейт, `!Success && Critical` → AC-EDGE.4, AC-ERR.2
- ОБЯЗАН юнит: `executor_test.go` — `TestPlaceRetry_BypassesDedup` (2-й `PlaceRetry` с тем же `RequestID` → реальный
  вызов брокера; `Place`-дедуп по `RequestID` сохранён, `TestExecutor_DeduplicatesByRequestID` остаётся) → AC-EDGE.6
- ОБЯЗАН юнит: `book_closing_test.go` — `TestClose_StreamClosedBeforeApply_MarkClosingSkipped` (гонка close-fill
  vs `applyCloseResult`) → AC-EDGE-STREAM-CLOSE
- ОБЯЗАН интеграция: `internal/store/db_integration_test.go` — `closing→failed` остаётся invalid; `closing→open→failed` валидна → AC-ERR.5
- ОБЯЗАН интеграция: рестарт-окно «близ создан (finam_orders), позиция open → восстановление без дубля SELL» → AC-HAPPY.5
- Убедиться: существующие тесты t-27/t-32, основанные на порядке «closing до заявки» (book_closing, book_reconciled), приведены к новому порядку (T-1)

## Область изменений
Создать: тестовые кейсы в существующих файлах (book_closing_test.go, order_apply_test.go, book_reconciled_test.go, facade_test.go, db_integration_test.go); новых прод-файлов нет.
Изменить: `book.go`, `facade.go`, `book_recovery.go`, `order_apply.go`.
Не трогать: `position_store.go` (прод-логика; только тесты), `runner.go`, `engine.go`, `strategy*` — причины выше.
`executor.go` — только добавить `PlaceRetry` (дедуп `Place`/`persistOrder` не менять).
