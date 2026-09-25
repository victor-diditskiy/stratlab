# Критерии приёмки: bugfix-fix-closing — серия багов закрытия (t-43)

Формат: КОГДА / ТОГДА / ДОЛЖЕН. Скоуп — баг №1 (T-1…T-5 из requirements.md).

## Happy path

### AC-HAPPY.1 [закрытие: ордер → closing, а не на сигнале]
КОГДА стратегия шлёт close-сигнал по символу с открытой позицией, и позиция валидна (PositionID совпадает),
и символ сведён (reconciled), и нет in-flight
ТОГДА `onCloseSignal` готовит закрывающий `ExecutionRequest` (гейты/pending/`closeSizeOfLocked` соблюдаются)
и возвращает его воркеру, **НЕ вызывая `MarkClosing`**
ДОЛЖЕН позиция остаться `open` в БД и в памяти
Тест: unit — `book_closing_test.go: TestClose_OrderCreated_ThenClosing` (первая часть)

### AC-HAPPY.2 [успех размещения → closing]
КОГДА воркер разместил близ-ордер успешно (заявка создана, `res.OrderID` не пуст), позиция ещё `open`, и применяет результат
ТОГДА `applyCloseResult` (success) переводит позицию `open → closing` с `close_order_id = res.OrderID`,
обновляет снапшот книги на closing и логирует
ДОЛЖЕН транзиент закрытия зафиксирован именно здесь (не на сигнале); снапшот `GetPosition(symbol)` отражает `closing`;
если же позиция уже не `open` (закрыта через стрим) — см. AC-EDGE-STREAM-CLOSE.
Тест: unit — `book_closing_test.go: TestClose_OrderCreated_ThenClosing` (вторая часть)

### AC-HAPPY.3 [closing → closed через стрим]
КОГДА близ-заявка исполнена полностью (fill по стриму/GetOrders подтверждает закрытие)
ТОГДА применяется штатный `applyCloseFilled` → `ClosePosition`
ДОЛЖЕН позиция перейти `closing → closed` (механика подтверждения филла не меняется; AC-EDGE-STREAM.3/T-1 не трогает)
Тест: unit — `order_apply_test.go` (существующий happy close-fill)/`book_closing_test.go`

### AC-HAPPY.4 [fallback-атрибуция по локальной заявке]
КОГДА у позиции есть близ/открывающая заявка в `finam_orders` (`PositionID == p.ID`), но брокерский
comment пуст/непарсим (fallback в `RestorePositions`/`byPos`)
ТОГДА восстановление находит заявку **приоритетно через `GetOrdersByPositionID(p.ID)`** (по `position_id`,
устойчиво к расхождению ключа OrderId/ExecId — t-42 баг №2) и включает её в `byPos[p.ID]`
(сторона из локальной записи), и сверка классифицирует её
ДОЛЖЕН заявка видима восстановлению без брокерской метки; сверка НЕ фейлит и обрабатывает заявку
(close активна/исполнена; opening — открывающая)
Тест: unit — `book_reconciled_test.go: TestRestore_CloseOrderViaLocalFallback`

### AC-HAPPY.5 [рестарт в окне «близ создан, позиция open»]
КОГДА близ-заявка создана (есть в `finam_orders`), позиция ещё `open` (fix T-1), процесс перезапущен
ТОГДА сверка через fallback находит локальную близ-заявку
ДОЛЖЕН позиция восстановлена как closing (`restoreCloseActive`) / closed (`restoreCloseClosed`) БЕЗ дубля SELL
Тест: integration — рестарт-окно (реальная БД, окно восстановления)

## Edge cases

### AC-EDGE.1 [свежий close-сигнал, близ размещается — фон не фейлит]
КОГДА фоновая сверка `converge` попадает в окно «close-сигнал получен, близ ещё размещается» (позиция `open`)
ТОГДА течение сверки не находит закрывающей заявки и НЕ переводит позицию
ДОЛЖЕН НЕ возникать `ErrPositionInvalidTransition` (нет гейта «closing без ордера»); позиция остаётся `open`
Тест: unit/integration — `book_reconciled_test.go` (наблюденный кейс прогона 12:30:00.378)

### AC-EDGE.2 [инвариант ≤1 open при размещении близ]
КОГДА близ-заявка размещается воркером, но позиция ещё `open` (не `closing`), и приходит новый open-сигнал
ТОГДА `heldOfLocked` видит открытую позицию / `pending[symbol]` set
ДОЛЖЕН open-сигнал отклонён `duplicate_open` (или `in_flight`); второй open не создаётся
Тест: unit — `book_test.go` (гейт на held/pending)

### AC-EDGE.3 [opening: открывающая без comment]
КОГДА opening-позиция имеет открывающую заявку в `finam_orders` (`PositionID == p.ID`), но comment пуст
ТОГДА `reconcileOpening` через fallback (`GetOrdersByPositionID(p.ID)`) находит открывающую
ДОЛЖЕН opening-pабота не откатывается тихо в `failed` по потере метки (восстанавливается open/остаётся opening по классификации)
Тест: unit — `book_reconciled_test.go` (opening fallback)

### AC-EDGE.4 [удержание pending при retry]
КОГДА близ-размещение отказало и идёт retry (до N попыток)
ТОГДА `pending[symbol]` удерживается всё время retry
ДОЛЖЕН новые сигналы по символу блокируются до завершения retry/эскалации
Тест: unit — `facade_test.go` (retry + гейт pending)

### AC-EDGE.5 [пустой OrderID при успехе]
КОГДА `Place`/`PlaceRetry` вернул `Success=true`, но `res.OrderID` пуст (противоречивый исход)
ТОГДА `applyCloseResult` не должен фиксировать `closing` с пустым ордером
ДОЛЖЕН обработано как недостоверный успех (ошибка → критическая эскалация), без `closing` на пустом OrderID
Тест: unit — `book_closing_test.go`

### AC-EDGE.6 [retry реально переразмещает ордер (обход дедупа RequestID)]
КОГДА 1-я попытка близ-размещения вернула «заявка не создана» (`err != nil` ИЛИ `!Success && !Critical`),
и фасад запускает retry с тем же `RequestID`
ТОГДА 2-я..N-я попытки используют `Executor.PlaceRetry` (размещение БЕЗ подавления дубликатом по `RequestID`)
ДОЛЖЕН ордер реально уходит брокеру на каждой попытке (счётчик вызовов брокера растёт); обычный `Place`
и его дедуп не затрагиваются (защита at-least-once-доставки исходного запроса сохраняется)
Тест: unit — `executor_test.go: TestPlaceRetry_BypassesDedup` (2-й вызов PlaceRetry с тем же RequestID → реальный вызов брокера)
+ `facade_test.go` (retry-петля на отказ)

### AC-EDGE-STREAM-CLOSE [гонка: стрим закрыл позицию раньше применения результата]
КОГДА близ-заявка размещена и стрим (др. горутина) доставил полный fill → `applyCloseFilled` → `ClosePosition`
(позиция `closed`) раньше, чем `Place` вернулся и фасад вызывает `applyCloseResult`(success)
ТОГДА `applyCloseResult` НЕ вызывает `MarkClosing` (позиция уже `closed`; `MarkClosing` допускает только `open`)
ДОЛЖЕН НЕ возникает `ErrPositionInvalidTransition`/ложная критическая эскалация; `pending` снят, позиция остаётся `closed` (no-op)
Тест: unit — `book_closing_test.go: TestClose_StreamClosedBeforeApply_MarkClosingSkipped`

### AC-EDGE.8 [Warn-лог при retriable ошибке]
КОГДА очередная попытка размещения близ списана как «заявка не создана» (retriable) и фасад готовится к retry
ТОГДА фасад пишет лог уровня Warn с полями robot_id/robot_name/run_id/symbol, попыткой `(i/N)`, backoff и reason
ДОЛЖЕН каждая retriable-попытка наблюдаема по Warn-логу; критическая эскалация — отдельным Error; успех после retry — отдельным Info/Warn
Тест: unit — `facade_test.go` (zap observer / захват логгера на retry-пути)

## Ошибки

### AC-ERR.1 [исчерпание retry → критическая эскалация]
КОГДА N=3 попытки размещения близ завершились «заявка не создана» (err != nil ИЛИ `!Success && !Critical`),
и все были реальными попытками размещения (Place, затем PlaceRetry — без подавления дедупом RequestID)
ТОГДА фасад эскалирует критически (onFatal) с понятным сообщением, снимает `pending[symbol]`;
позиция остаётся `open`, `closing` не ставился; `applyCloseResult` на отказ НЕ вызывается (fail-ветка удалена)
ДОЛЖЕН робот остановлен; повторного размещения по другим сигналам нет (стратегия может не дать новый close-сигнал); символ не заблокирован навсегда
Тест: unit — `book_closing_test.go: TestClose_PlaceFail_Retries_ThenEscalate` + `facade_test.go` (pending-гейт снимается)

### AC-ERR.2 [рассинхронизация `!Success && Critical` — не retry]
КОГДА `Place` вернул `!Success && Critical` (ордер у брокера, но не в БД — распределённая неоднозначность)
ТОГДА retry НЕ запускается, счётчик отказов не растёт
ДОЛЖЕН критическая эскалация (AC-ERR.6 текущего кода, facade.go:265); рассинхрон обрабатывается сверкой как обычно
Тест: unit — `facade_test.go`

### AC-ERR.3 [терминальная близ на live → закрытие + остановка]
КОГДА близ-заявка принята брокером (closing), затем REJECTED/CANCELED с fill=0 (событие стрима, `applyCloseRejected`)
ТОГДА `RevertClosing → open` + критическая эскалация с понятным сообщением
ДОЛЖЕН робот остановлен (вместо тихого nil); позиция `open`, символ разблокирован для повторного подхода
Тест: unit — `order_apply_test.go: TestCloseRejectedEscalates`

### AC-ERR.4 [терминальная близ в сверке → закрытие + остановка]
КОГДА сверка находит терминальную неисполненную близ-заявку (REJECTED/CANCELED, fill=0) для `closing`-позиции
ТОГДА вместо `closing → failed` применяется `RevertClosing → open` + критическая эскалация
ДОЛЖЕН НЕ вызывается `MarkFailed` из `closing` (нет `ErrPositionInvalidTransition`); робот остановлен
Тест: unit — `book_reconciled_test.go: TestRestore_TerminalClose_Escalates`

### AC-ERR.5 [инварианты переходов store]
КОГДА `MarkFailed` вызван на `closing`
ТОГДА переход отклоняется
ДОЛЖЕН остаётся `ErrPositionInvalidTransition`; а `closing → open` (RevertClosing) → `failed` валидна
(выход из closing — только через RevertClosing; `MarkFailed` без `closing` в from-statuses)
Тест: integration — `internal/store/db_integration_test.go`

### AC-ERR.6 [единичный отказ Place — эскалации нет]
КОГДА первый вызов `Place` близ вернул отказ (заявка не создана, не `Critical`)
ТОГДА запускается retry (T-3); на одиночный отказ эскалации нет
ДОЛЖЕН после N неудач — AC-ERR.1; при успехе на retry — AC-HAPPY.2
Тест: unit — `book_closing_test.go` / `facade_test.go`

### AC-ERR.7 [fail-ветка `applyCloseResult` удалена]
КОГДА близ-размещение не удалось (исчерпание retry ИЛИ `!Success && Critical`)
ТОГДА фасад обрабатывает исход на своём уровне (эскалация + снятие pending), НЕ доводя не-успех до `applyCloseResult`
ДОЛЖЕН в `applyCloseResult` отсутствует ветка `!res.Success` → `RevertClosing` (после фикса T-1 позиция на отказе `open`,
а `RevertClosing` допускает только `closing` — прежний код давал бы `ErrPositionInvalidTransition`)
Тест: unit — `book_closing_test.go` (нет перехода на fail; существующий `TestBook_ApplyCloseRevertsToOpenOnFailure` пересмотрен/удалён)

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда (фейки/моки для unit; TEST_DATABASE_URL для store-интеграции; `-race` для async)
- domain/trading-position — книга позиций (closing/open), apply/reconcile, fallback (T-1/T-2/T-4)
- domain/trading-executor — `Place`/`persistOrder`, `ExecutionResult.Success/Critical` (T-3)
- domain/order-management — `applyCloseRejected`/стрим заявок (T-4)
