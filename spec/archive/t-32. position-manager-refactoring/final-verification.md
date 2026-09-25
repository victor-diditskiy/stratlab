# Финальная верификация: T-32 (position-manager-refactoring)

Проверено: `proposal.md`, `requirements.md`, `acceptance_criteria.md`, `constraints.md` против реализованного
кода (все фазы 1–5). Формат: AC → статус → свидетельство (тест / файл). Все unit-тесты зелёные под `-race`;
`go vet` — clean по затронутым пакетам. Интеграционные БД-тесты (`internal/store`, т-32 store-слои) требуют
`TEST_DATABASE_URL` — были прогнаны на локальном Postgres в фазе 2 (goose up применён); в этой среде env не задан,
поэтому они error-out (конвенция репо, не регресс).

## Раздел 1 — RiskManager
| AC | Статус | Свидетельство |
|----|--------|---------------|
| AC-HAPPY-RISK.1 дефолтный сайз | ПРОЙДЕНО | risk_management/risk_test.go (дефолт 1, без сети) |
| AC-HAPPY-RISK.2 сайз в request | ПРОЙДЕНО | book.go `onOpenSignal` (ComputePositionSize до построения req; `req.Size=int(size)` явное int64→int); RiskSizeInRequest |
| AC-EDGE-RISK.1 size≤0 → отказ+cleanup | ПРОЙДЕНО | book.go (opening→failed, pending снят, заявка не размещена); RiskSizeZeroRejected |
| AC-ERR-RISK.1 сбой Compute → отказ+cleanup | ПРОЙДЕНО | RiskErrorRejected (не критическая эскалация) |
| AC-EDGE-RISK.2 StrategySignal.Size удалён | ПРОЙДЕНО | events/types.go (поля нет); universal_classic.go без Size; `ExecutionRequest.Size` остаётся |
| AC-EDGE-RISK.3 размер close НЕ риск | ПРОЙДЕНО | book.go `onCloseSignal` → `closeSizeOfLocked` (из канона, не риск) |
| AC-EDGE-RISK.4 все вызовы NewPositionBook | ПРОЙДЕНО | сборка; все ~14 вызовов (ди+тесты/бенчи) обновлены |

## Раздел 2 — персистентный транзиент `opening`
| AC | Статус | Свидетельство |
|----|--------|---------------|
| AC-HAPPY-OPEN.1 MarkOpening до размещения | ПРОЙДЕНО | book.go (MarkOpening draft→opening перед Executor); TestBook_OpenAcceptedLeavesOpening |
| AC-HAPPY-OPEN.2 принято → opening, pending снят | ПРОЙДЕНО | applyOpenResult success держит opening, снимает pending; TestBook_OpenAcceptedLeavesOpening |
| AC-HAPPY-OPEN.3 opening→open при settled fill>0 | ПРОЙДЕНО | order_apply.go applyOpenFilled; TestApplyOpenFilledConfirmed |
| AC-HAPPY-OPEN.4 отказ → opening→failed | ПРОЙДЕНО | applyOpenResult failure → MarkFailed, pending снят; TestBook_*Failed |
| AC-HAPPY-OPEN.5 закрытие принято → closing, pending снят | ПРОЙДЕНО | applyCloseResult success держит closing; TestBook_CloseHappyPathAcceptedStaysClosing |
| AC-EDGE-OPEN.1 MarkOpening идемпотентен/недопустимый from | ПРОЙДЕНО | position_store_opening_test.go (БД-прогон фазы 2) |
| AC-EDGE-OPEN.2 MarkOpen из draft\|opening, MarkFailed draft\|opening\|open | ПРОЙДЕНО | position_store_opening_test.go (фаза 2) |
| AC-EDGE-OPEN.3 ClosePosition из opening запрещён | ПРОЙДЕНО | position_store_opening_test.go (fromStatuses без opening) |
| AC-EDGE-OPEN.4 held-гейт по opening | ПРОЙДЕНО | heldOfLocked `|| opening`; TestBook_OpeningHeldBlocksOpen (после markReconciled → duplicate_open) |
| AC-EDGE-OPEN.5 блокировка восстановленной opening | ПРОЙДЕНО | pendingPos / `open_pending`; TestBook_RestoreDraft_BrokerActiveToPending |
| AC-EDGE-OPEN.6 закрытие по opening → no_position до чтения объёма | ПРОЙДЕНО | onCloseSignal порядок: openOfLocked перед closeSizeOfLocked (структурная гарантия); TestBook_CloseByOpeningRejectedNoPosition |
| AC-ERR-OPEN.1 сбой MarkOpening → крит., не размещать | ПРОЙДЕНО | book.go (откат по фактическому состоянию draft→failed); различимый тест отката из draft |
| AC-ERR-OPEN.2 single-author воркер не пишет fill-open/closed | ПРОЙДЕНО | applyOpenResult/applyCloseResult не зовут MarkOpen/ClosePosition; TestBook_SingleAuthorWorkerNoFill |
| AC-ERR-OPEN.3 сбой персиста при применении → error, pending не снят | ПРОЙДЕНО | TestBook_ApplyClosePersistErrorCritical и др. |

## Раздел 3 — восстановление не при развёртывании + гейт reconciled
| AC | Статус | Свидетельство |
|----|--------|---------------|
| AC-HAPPY-RESTORE.1 лёгкая загрузка без GetOrders | ПРОЙДЕНО | runner.go LoadHeld; TestLoadHeld_NoGetOrders (fo.calls==0); TestRunner_Start_Order (load_held без restore) |
| AC-HAPPY-RESTORE.2 пустой инвентарь → сведён сразу | ПРОЙДЕНО | reconciledGateLocked (нет held/pendingPos → false); TestBook_ReconciledEmptyInventoryImmediately |
| AC-EDGE-RESTORE.1 held → гейт закрыт до сходимости | ПРОЙДЕНО | reconciledGateLocked + markReconciled (стрим/GetOrders); TestBook_ReconciledGateBlocksOpenAndClose |
| AC-EDGE-RESTORE.2 рестарт процесса → гейт заново закрыт | ПРОЙДЕНО | новый сегмент → reconciled пуст; TestBook_ReconciledResetRearmsAndRobotRestartKeeps |
| AC-EDGE-RESTORE.3 рестарт робота → гейт открыт; onLost → закрыт | ПРОЙДЕНО | флаг в переживающем сегменте; resetReconciled (onLostOrder.ResetGate); TestBook_ReconciledResetRearmsAndRobotRestartKeeps |
| AC-HAPPY-RESTORE.4 opening FILLED → open | ПРОЙДЕНО | book_recovery.go reconcileOpening → restoreOpeningToOpen; TestRestoreOpening_FilledToOpen |
| AC-HAPPY-RESTORE.5 opening ACTIVE → остаётся opening | ПРОЙДЕНО | restoreOpening (addOpening, held-блок); TestRestoreOpening_ActiveStaysOpening |
| AC-HAPPY-RESTORE.6 settled-partial → open с факт. fill | ПРОЙДЕНО | restoreOpeningToOpen (write-through filled); TestRestoreOpening_SettledPartialToOpen |
| AC-EDGE-RESTORE.7 opening terminal/нет → failed + ошибка | ПРОЙДЕНО | failOpeningUnconfirmed; TestRestoreOpening_TerminalFails / _NoOrderFails |
| AC-EDGE-RESTORE.8 GetHeldPositionsByRobot (open\|closing\|opening) | ПРОЙДЕНО | positionStore + position_store (переименовано); LoadHeld/restore используют его |
| AC-EDGE-RESTORE.9 гейт блокирует И open, И close (per-robot) | ПРОЙДЕНО | reconciledGateLocked первым в обоих путях; TestBook_ReconciledGateBlocksOpenAndClose; флаг per-(robotID,symbol) |

## Раздел 4 — реальный стрим заявок счёта
| AC | Статус | Свидетельство |
|----|--------|---------------|
| AC-HAPPY-STREAM.1 shared-stream по счёту | ПРОЙДЕНО | order_stream_provider_test.go (refcount/одна-стрим на счёт) |
| AC-HAPPY-STREAM.2 reconnect/backoff ≤ MaxAttempts | ПРОЙДЕНО | provider (backoff, исчерпание → onLost+метрика ReconnectExhausted); тесты reconnect |
| AC-HAPPY-STREAM.3 атрибуция по метке | ПРОЙДЕНО | OrderStreamHandler + order_apply (parseOrderLabel → сегмент) |
| AC-EDGE-STREAM.1 неизвестная/чужой/непарсящаяся → ignore | ПРОЙДЕНО | TestApplyIgnoreUnknownRobot / UnparseableLabel / ApplyOrderState-log+ignore |
| AC-HAPPY-STREAM.4 монотонное применение | ПРОЙДЕНО | applyOrderState монотонно/stale; TestApplyOpenStaleNoRegress и др. |
| AC-HAPPY-STREAM.5 closing→closed только при полном fill | ПРОЙДЕНО | applyCloseFilled (closedTotal>=openFilled → ClosePosition); TestApplyCloseFilledFull |
| AC-EDGE-STREAM.2 частичное → open с остатком | ПРОЙДЕНО | applyCloseFilled partial → RevertClosing + остаток; TestApplyClosePartialKeepsOpen |
| AC-EDGE-STREAM.3 отказ закрытия → RevertClosing | ПРОЙДЕНО | applyCloseRejected; TestApplyCloseRejectedReverts |
| AC-HAPPY-STREAM.6 реплей не создаёт вторую позицию + первая сходимость | ПРОЙДЕНО | TestApplyReplayNoSecondPosition; markReconciled(p.Symbol) |
| AC-HAPPY-STREAM.7 классификация по статусу, дата не участвует | ПРОЙДЕНО | applyOrderState классификация по статусу; ReconcileFromOrders без фильтра по дню; TestReconcileFromOrdersFallback |
| AC-HAPPY-STREAM.8 fallback GetOrders | ПРОЙДЕНО | OrderStreamProvider подключён в Runner + ReconcileSymbol/ReconcileFromOrders; TestRunner_Start_WiresOrderStream |
| AC-ERR-STREAM.1 onLost → эскалация per-счёт; робот не роняет стрим | ПРОЙДЕНО | provider onLost всем владельцам; Runner.onLostOrder (ре-арм + сверка, робот жив); тесты provider + runner |
| AC-HAPPY-STREAM.9 метрики стрима | ПРОЙДЕНО | order_stream_metrics.go (robotID-лейбл) + тест; DI-провязка |

## Сквозные
| AC | Статус | Свидетельство |
|----|--------|---------------|
| AC-EDGE-CLOSE.1 размер закрытия = filled открывающей (единый источник) | ПРОЙДЕНО | closeSizeOfLocked→remainingOfLocked→fillBreakdown (write-through filled_quantity из finam_orders, live и restore один источник); TestBook_CloseSizeFromCanon |
| AC-EDGE-CLOSE.2 окно opening не closeable (порядок: no_position до чтения объёма) | ПРОЙДЕНО | onCloseSignal структурный порядок; TestBook_CloseByOpeningRejectedNoPosition (+spy, объём по opening не читался) |

## Проверка требований (ключевые, сверх AC)
- **req 5 / 18** (объём из статуса ОРДЕРА, а не `ExecutionResult.FilledQuantity`; write-through в
  `filled_quantity`; остаток = filled(open)−Σfilled(close) из заявок): ПРОЙДЕНО — `closeSizeOfLocked`/
  `fillBreakdown` читают `finam_orders.filled_quantity` (UpdateOrderFilledQuantity монотонный write-through);
  авторитет открывающего объёма — подтверждающий путь (стрим/GetOrders/restore).
- **req 13/14** (MarkOpening до размещения; success → остаётся opening; pending снят): ПРОЙДЕНО (см. §2).
- **req 15** (терминология: `opening` — единственный статус открывающей; in-memory pending/pendingPos —
  структуры корреляции, «не статус»): ПРОЙДЕНО — константа PositionStatusOpening; `pending`/`pendingPos`
  документированы как корреляция (constraints допускали «оставить с явным комментарием»).
- **req 19/20/21/22** (лёгкий старт, фоновая сверка стрим-primary/GetOrders-fallback, гейт обоих путей,
  два вида рестарта, эскалация по политике не фатально): ПРОЙДЕНО (см. §3; converge/escalation не останавливают робота).
- **req 26** (single-author: воркер — команды/rejection, OrderStreamHandler — владелец open/closed; ядро —
  факты/переходы): ПРОЙДЕНО (см. §2/§4).
- **req 27** (реплей = снимает гейт, не создаёт вторую позицию): ПРОЙДЕНО (TestApplyReplayNoSecondPosition;
  AC-HAPPY-STREAM.6; старые вчерашние заявки допустимы — классификация по статусу, req 29).
- **req 29** (сверка независимо от даты; монотонность, регресс недопустим): ПРОЙДЕНО (TestApplyOpenStaleNoRegress,
  TestApplyClosedRedeliveryNoOp, TestReconcileFromOrdersFallback).

## Constraints — соблюдение
- Переиспользована `finam_orders.filled_quantity` (write-through), новая колонка объёма НЕ вводится; объём на
  позицию НЕ персистится. ПРОЙДЕНО.
- `opening` введён без DDL + data-миграция `pending→opening` (`20260912000001_position_pending_to_opening.sql`). ПРОЙДЕНО.
- `ClosePosition` без из `opening`; перехода `opening→closing` нет. ПРОЙДЕНО.
- Single-author (воркер не пишет MarkOpen/ClosePosition). ПРОЙДЕНО.
- `ExecutionRequest.Size int` + явное `int64→int`. ПРОЙДЕНО.
- Гейт reconciled per-(robotID,symbol), in-memory, паters в обоих путях; пустой инвентарь → сразу. ПРОЙДЕНО.
- Нет per-(robotID,symbol) партиций (только per-робот сегмент); segMu — короткая секция только памяти. ПРОЙДЕНО.
- `realtime_provider`/finam-клиент/order_placer не менялись (образец/переиспользование). ПРОЙДЕНО.
- Рекомендация «переименовать pending→inFlight / pendingPos→openingHold» — оставлено как разрешённое
  («или оставить с явным комментарием „не статус“»); комментарии присутствуют. Приемлемо (минор, не блокер).

## Известные ограничения / вне-скоупа
- Интеграционные БД-тесты `internal/store` требуют `TEST_DATABASE_URL`: прогнаны на локальном Postgres в фазе 2
  (goose up применён, `position_store_opening_test.go`/`order_store_filled_test.go` зелёные). В этой среде env не
  задан → skips/error — не регресс t-32.
- Предсуществующие вне-скоупа сбои сборки/тестов `./...`: `cmd/.../filtered_trend_v1`, `cmd/trading_robot_deprecated`,
  `internal/trengin/filtered_trend_v1`, `cmd/app/trading_system/fund_index`, `cmd/app/feature_importance` — НЕ
  относятся к t-32, не изменялись.
- Гейт reconciled НЕ персистится: рестарт процесса всегда перевооружает гейт (по замыслу, AC-EDGE-RESTORE.2).

## Вердикт
Все критерии приёмки Разделов 1–4 и сквозных решений **ПРОЙДЕНЫ**. Код соответствует proposal/requirements/
acceptance_criteria/constraints. Единственные не-зелёные тесты в чистой среде — pre-existing вне-скоупа падения
(не t-32) и БД-интеграция за `TEST_DATABASE_URL`. **t-32 ГОТОВ к завершению.**
