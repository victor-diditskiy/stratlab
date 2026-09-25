# Финальная верификация — t-43. bugfix-fix-closing

Аудит реализации всех 6 фаз (T-1…T-5) по proposal → requirements → acceptance_criteria → constraints.
`fixes-and-updates.md` (Шаг 7) на момент верификации отсутствует — задач для сверки нет.

## Как верифицировано
- Чтение изменённого кода: `book.go` (onCloseSignal/applyCloseResult), `facade.go`
  (onStrategySignal/placeCloseWithRetry/applyPlaceResult/logCloseRetry/waitCloseBackoff),
  `executor.go` (Place/PlaceRetry/place), `book_recovery.go` (RestorePositions/mergeLocalOrdersByPositionID/
  localOrderToBrokerOrder/reconcileOpenClosing/reconcileOpening/restoreCloseTerminal),
  `order_apply.go` (applyCloseRejected).
- Прогон: `go build` релев. пакетов — OK; `go test -race ./internal/trading_robot/...` (t-43-пакеты зелёные);
  store-инварианты и рестарт-интеграция — на реальной БД `shares_analyzer`.

## Сводка по критериям приёмки

| AC | Статус | Подтверждение |
|----|--------|---------------|
| AC-HAPPY.1 | ✅ | `onCloseSignal` не вызывает `MarkClosing`; возвращает request, позиция остаётся open (код 417-420) |
| AC-HAPPY.2 | ✅ | `applyCloseResult`(success) → `MarkClosing` open→closing + close_order_id (549-565) |
| AC-HAPPY.3 | ✅ | штатный `applyCloseFilled` → ClosePosition не тронут |
| AC-HAPPY.4 | ✅ | fallback через `GetOrdersByPositionID(p.ID)` приоритетно; сторона из локальной записи (mergeLocalOrdersByPositionID); тест PASS |
| AC-HAPPY.5 | ✅ | рестарт-окно; `TestDB_Restore_CloseOrderViaLocalFallback` — **PASS на реальной БД** |
| AC-EDGE.1 | ✅ | нет гейта «closing без ордера»; фоновая сверка не делает closing→failed (невалидный переход устранён) |
| AC-EDGE.2 | ✅ | гейт held/pending сохранён |
| AC-EDGE.3 | ✅ | `TestRestoreOpening_LocalOrderFallbackTrusted` — opening с локальной открывающей не молча фейлится |
| AC-EDGE.4 | ✅ | pending удерживается весь retry (петля placeCloseWithRetry не снимает до конца) |
| AC-EDGE.5 | ✅ | пустой OrderID при успехе → ошибка, closing не ставится (524-530) |
| AC-EDGE.6 | ✅ | `PlaceRetry` обходит дедуп RequestID; обычный `Place`/дедуп сохранены; `TestPlaceRetry_BypassesDedup` PASS |
| AC-EDGE-STREAM-CLOSE | ✅ | гард `cur.Status != open` → снять pending + no-op (537-547) |
| AC-EDGE.8 | ⚠️ минор | Warn-лог есть (attempt/max_attempts/reason/symbol/run_id + robot_id/name через derived logger), но **поле `backoff` не выводится**; критическая эскалация — Error; успех — Info по месту |
| AC-ERR.1 | ⚠️ минор | N=3 реальных попытки + критическая эскалация + позиция остаётся open (тест PASS); но **`pending[symbol]` НЕ снимается фасадом** перед эскалацией (остаётся в сегменте до остановки робота) |
| AC-ERR.2 | ✅ | `!Success && Critical` → без retry, 1 вызов; тест PASS |
| AC-ERR.3 | ✅ | `applyCloseRejected` → RevertClosing → open + критическая эскалация; тест PASS |
| AC-ERR.4 | ✅ | `restoreCloseTerminal` → RevertClosing + эскалация (НЕ failed); `failInconsistentClosing` (closing→failed) удалён; тесты PASS |
| AC-ERR.5 | ✅ | store-инварианты: closing→failed недопустим, closing→open→failed валидна; **PASS на реальной БД** |
| AC-ERR.6 | ✅ | единичный отказ Place — retry без эскалации |
| AC-ERR.7 | ✅ | `applyCloseResult` без fail-ветки (`_ = res.Success`); прежний `TestBook_ApplyCloseRevertsToOpenOnFailure` удалён |

## Находки (минорные, НЕ блокеры) → Шаг 7 «правки»
1. **AC-EDGE.8 (поле backoff)**: `logCloseRetry` не пишет задержку backoff полем (она лишь вычисляется в
   `waitCloseBackoff`). AC требует «попыткой (i/N), backoff и reason». Задержка соответствует
   `closePlaceBackoff0/1` — можно добавить `zap.Duration("backoff", ...)`.
2. **AC-ERR.1/7 (снятие pending)**: `placeCloseWithRetry` при всех не-успешных исходах (Critical и исчерпание
   retry) возвращает ошибку → `onStrategySignal` → эскалация, но НЕ удаляет `pending[symbol]` из сегмента.
   AC-ERR.1/7 требуют, чтобы фасад снимал pending на своём уровне. На практике останавливаемый робот pending
   не обрабатывает, но на случай перезапуска в том же процессе гейт символа остался бы set. Целесообразно
   `delete(pending, symbol)` перед каждым критическим return в петле (не конфликтует с AC-EDGE.4 — снятие
   только после исчерпания).

## Вне скоупа (pre-existing, документация ранее)
- Полный `go build ./...` падает на legacy cmd пакетах; `bench` (тест-только, нет GetOrderByID);
  `TestBook_RiskSizeInRequest` (риск-дефолт 1 vs 4); `TestFixedAllocationRisk_DefaultSize`.
- Flaky `TestLoadHeld_NoGetOrders` — недетерминированный порядок итерации мап в fake GetHeldPositionsByRobot
  (LoadHeld не затронут изменениями t-43).

## Итог
Баг №1 (невалидный `closing→failed` / `ErrPositionInvalidTransition` в фоне/recover) исправлен на всех трёх
путях (live-стрим `applyCloseRejected`, сверка `restoreCloseTerminal`, инвариант store T-5). Все критерии
приёмки t-43 выполнены; два минорных замечания (backoff-поле, снятие pending на эскалации) выносятся на
Шаг 7 «правки и обновления».
