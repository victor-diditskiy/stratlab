# Критерии приёмки: Персистентное закрытие и восстановление закрываемых позиций (t-27)

## Happy path

### AC-HAPPY.1 [Позиция переходит в closing до размещения близ-ордера]
КОГДА стратегия присылает IntentClose для открытой позиции и сигнал проходит гейты (`pending`, `openOfLocked`, сверка PositionID)
ТОГДА сегмент вызывает `MarkClosing` (open→closing) и обновляет in-memory снапшоты (byPos/bySymbol) на `closing`
ДОЛЖЕН позиция в БД — `closing`, аудит `open→closing` записан, `GetPosition(symbol)` возвращает held-позицию со статусом `closing`, и закрывающий `ExecutionRequest` возвращён воркеру для размещения
Тест: unit (book_test.go, фейк-positionStore) + integration (db_integration_test.go, реальная БД)

### AC-HAPPY.2 [Успешный близ доводит closing → closed]
КОГДА по `closing`-позиции (pending intent=Close) возвращается успешный ExecutionResult
ТОГДА `applyCloseResult` вызывает `ClosePosition` (closing→closed, аудит) и удаляет позицию из канона сегмента, снимает pending
ДОЛЖЕН позиция в БД — `closed` с `close_order_id/closed_at`, в каноне и индексе bySymbol её нет, `GetPosition(symbol) == nil`, pending отсутствует
Тест: unit (book_test.go, TestBook_CloseHappyPath) + integration

### AC-HAPPY.3 [GetPosition видит closing как held (без двойного открытия)]
КОГДА у робота есть `closing`-позиция по символу
ТОГДА `GetPosition(symbol)` возвращает её (не nil)
ДОЛЖЕН движок/стратегия НЕ открывают вторую позицию на (robotID,symbol) за время незавершённого близ (стратегия универсальная: `position == nil` — закрыто)
Тест: unit (book_test.go, strategy/engine interplay)

### AC-HAPPY.4 [Восстановление: закрытая на момент рестарта позиция → closed]
КОГДА на рестарте позиция `closing`|`open`, а у брокера есть близ-ордер по ней со статусом FILLED/EXECUTED (side = opposite(Side))
ТОГДА классификация вызывает `ClosePosition`
ДОЛЖЕН позиция — `closed` (с брокерским id близ-ордера), из held удалена, аудит присутствует; робот не считает позицию открытой
Тест: unit (book_recovery_test.go, таблица) + integration

### AC-HAPPY.5 [Восстановление: активный близ-ордер доверяется без re-place]
КОГДА на рестарте позиция `closing`/`open`, а близ-ордер по ней активен (NEW/PARTIALLY_FILLED)
ТОГДА классификация приводит статус к `closing`, проставляет `close_order_id`
ДОЛЖЕН позиция в БД — `closing`, вторичный близ-ордер НЕ размещается (нет вызова Place/публикации близ-сигнала), позиция остаётся held (блокирует новый open); заполнение будет подтверждено классификацией на следующем рестарте
Тест: unit (book_recovery_test.go) + e2e (recordingOrderPlacer: фиксация, что повторного размещения нет)

### AC-HAPPY.6 [Восстановление: откат в open при отсутствии/терминальном близ-ордере]
КОГДА на рестарте позиция `closing`, а близ-ордера по ней нет или он терминальный-неисполненный (CANCELED/REJECTED/EXPIRED/...)
ТОГДА классификация вызывает `RevertClosing`
ДОЛЖЕН позиция — `open`, `close_order_id` очищен, held-позиция по символу восстановлена как открытая; робот видит позицию открытой и (при необходимости) закроет её штатным близ-путём
Тест: unit (book_recovery_test.go) + integration

## Edge cases

### AC-EDGE.1 [Выбор «последней» близ-заявки по TransactAt]
КОГДА у позиции несколько близ-заявок с совпадающим robotID:positionID и side=opposite
ТОГДА классификация берёт заявку с максимальным `TransactAt`
ДОЛЖЕН статус определяется по последней близ-заявке (не путает old-заявку с текущей)
Тест: unit (book_recovery_test.go)

### AC-EDGE.2 [Open-позиция без близ-ордера — сверка открывающего ордера (треб. 12)]
КОГДА на рестарте позиция `open`, а эффективного близ-ордера по ней нет (отсутствует или терминальный-неисполненный)
ТОГДА классификация переходит к сверке ОТКРЫВАЮЩЕГО ордера (треб. 12)
ДОЛЖЕН статус определяется открывающим ордером (`side == Side`, последний по TransactAt): FILLED/EXECUTED → позиция остаётся `open` (AC-EDGE.12); активный → `open` + Warn (AC-EDGE.13); отсутствует/терминальный-неисполненный → `failed` (`open_not_confirmed`, phantom-open, AC-EDGE.11). Без близ-ордера позиция НЕ «закрывается» (нет ClosePosition), но и НЕ гарантированно остаётся `open` — при отсутствии открывающего подтверждения переходит в `failed`
Тест: unit (book_recovery_test.go)

### AC-EDGE.3 [Сверка направления близ-ордера]
КОГДА найден близ-ордер robotID:positionID, но его side == Side позиции (не противоположный)
ТОГДА такой ордер НЕ считается закрывающим для этой позиции
ДОЛЖЕН он игнорируется в классификации (не приводит к close/closing по ошибке)
Тест: unit (book_recovery_test.go)

### AC-EDGE.4 [Двойной рестарт / повторный Restore сегмента идемпотентен]
КОГДА сегмент переживает рестарт (тот же robotID) и позиции уже в каноне, затем Restore запускается снова
ТОГДА существующая `closing`-позиция не задваивается в bySymbol/byPos
ДОЛЖЕН ре-восстановление идемпотентно (дедуп по positionID), статус/held не ломаются
Тест: unit (book_recovery_test.go / book_test.go)

### AC-EDGE.5 [closing + pending gate: повторный близ-сигнал отклоняется]
КОГДА по символу уже идёт близ (`pending` intent=Close) — приходит ещё один IntentClose
ТОГДА гейт `pending[symbol]`
ДОЛЖЕН второй близ-сигнал отклоняется с `in_flight`, бухгалтерия не двоится
Тест: unit (book_test.go)

### AC-EDGE.6 [OnOpen-гейт при held-closing]
КОГДА приходит IntentOpen по символу, на котором есть `closing`-позиция (и нет pending)
ТОГДА `onOpenSignal` проверяет наличие held-closing
ДОЛЖЕН открытие отклоняется (reason `duplicate_open` или аналог), второй open за время близ невозможен
Тест: unit (book_test.go)

### AC-EDGE.7 [Сбой MarkClosing → критическая ошибка, pending не ставится]
КОГДА `MarkClosing` при размещении близ-сигнала завершается ошибкой
ТОГДА `onCloseSignal` возвращает критическую ошибку и НЕ ставит pending
ДОЛЖЕН робот эскалируется (фатал/крит), повторных близ-сигналов по отсутствующему pending нет; in-flight книга чиста
Тест: unit (book_test.go, фейк-сбой positionStore.MarkClosing)

### AC-EDGE.8 [Не-противоположная сторона / чужой близ-ордер игнорируется]
КОГДА у позиции `closing`/`open` найден близ-ордер, не относящийся к этому кругозору (чужой robotID)
ТОГДА фильтр по robotID/positionID
ДОЛЖЕН чужой ордер не влияет на классификацию (по каждому open|closing учитываются только свои близ-заявки)
Тест: unit (book_recovery_test.go)

### AC-EDGE.9 [position_events аудит всех новых переходов]
КОГДА выполняются `open→closing`, `closing→closed`, `closing→open`
ТОГДА каждый переход транзакционно пишет запись в `position_events` (from_status/to_status/order_id)
ДОЛЖЕН для каждого перехода есть строго одна аудит-запись (unit-of-work); повторная доставка результата идемпотентна (AC-EDGE.10)
Тест: integration (db_integration_test.go)

### AC-EDGE.11 [Phantom-open: нет открывающего ордера → rollback]
КОГДА на рестарте позиция `open` (или `closing` без эффективного близ-ордера), а открывающего ордера
(`side == Side`) у брокера НЕТ или он терминальный-неисполненный
ТОГДА сверка открывающего ордера (треб. 12)
ДОЛЖЕН позиция переходит в `failed` (`open_not_confirmed`), удаляется из held; робот не держит
«фантомную» открытую позицию, которой нет у брокера
Тест: unit (book_recovery_test.go) + integration

### AC-EDGE.12 [Подтверждённая открывающим ордером open-позиция остаётся open]
КОГДА на рестарте позиция `open` без эффективного близ-ордера, а открывающий ордер (`side == Side`)
у брокера FILLED/EXECUTED
ТОГДА сверка открывающего ордера
ДОЛЖЕН позиция остаётся `open` и восстанавливается в канон (не откатывается, статус не меняется)
Тест: unit (book_recovery_test.go) + integration

### AC-EDGE.13 [Активный открывающий ордер: консервативно остаёмся open + Warn]
КОГДА на рестарте позиция `open` без эффективного близ-ордера, а открывающий ордер активен
(NEW/PARTIALLY_FILLED)
ТОГДА сверка открывающего ордера (треб. 12 п.3)
ДОЛЖЕН позиция НЕ откатывается (остаётся `open`), пишется Warn-лог с position_id/order_id; held сохраняется
Тест: unit (book_recovery_test.go)

### AC-EDGE.14 [Restored-holding closing не даёт стратегии open и close]
КОГДА после рестарта восстановлена `closing`-позиция (статус `closing`, без pending-записи)
ТОГДА `GetPosition(symbol)` возвращает её (held), стратегия universal_classic обрабатывает как non-open
ДОЛЖЕН стратегия НЕ открывает новую позицию (`position != nil`) и НЕ шлёт повторный близ
(`status != open` → близ не генерится); двойного действия нет
Тест: unit (engine/strategy interplay + book_test.go)

### AC-EDGE.15 [Ранний выход из GetOrders]
КОГДА на рестарте по символу нет ни `open`, ни `closing`, ни `draft`, требующего брокерской сверки
ТОГДА RestorePositions пропускает `GetOrders` (ранний выход)
ДОЛЖЕН робот стартует без обращения к брокеру (недоступность GetOrders не мешает старту, когда сверять нечего)
Тест: unit (book_recovery_test.go, фейк: GetOrders не вызывается)

### AC-EDGE.16 [Last-day при held-closing не вводит в заблуждение]
КОГДА движок видит held-позицию со статусом `closing` в последний день обращения фьючерса
ТОГДА движок трактует `closing` как находящуюся в процессе закрытия
ДОЛЖЕН не формируется ошибочный CRITICAL-стоп «has open position» (или он корректно помечается близ-идущим);
поведение не приводит к штатному краху при корректном закрытии
Тест: unit (engine_test.go / book_test.go)

### AC-EDGE.10 [Идемпотентность переходов closing]
КОГДА `ClosePosition`/`RevertClosing`/`MarkClosing` вызываются повторно для уже достигнутого целевого статуса
ТОГДА общий `transition` (уже-в-целевом — no-op)
ДОЛЖЕН повторный вызов не падает и не дублирует аудит (идемпотентен, как существующие переходы AC-EDGE.10)
Тест: unit/integration (store/position)

## Ошибки

### AC-ERR.1 [Недопустимый переход статуса → ошибка]
КОГДА `MarkClosing` на не-open, `RevertClosing` на не-closing, `ClosePosition` на статусе вне draft|open|closing,
`MarkFailed(open_not_confirmed)` на статусе вне draft|open
ТОГДА store возвращает `ErrPositionInvalidTransition` (или NotFound)
ДОЛЖЕН переход не применяется, аудит/строки БД не меняются
Тест: unit (store через фейк) + integration

### AC-ERR.2 [Сбой GetOrders при восстановлении — критический]
КОГДА `RestorePositions` не может получить брокерские заявки (GetOrders ошибка) на этапе сверки open|closing
ТОГДА Restore возвращает ошибку
ДОЛЖЕН ошибка критическая → фасад эскалирует/останавливает робота (потенциально реально открытая позиция не теряется молча)
Тест: unit (book_recovery_test.go, фейк-ошибка orders.GetOrders)

### AC-ERR.3 [Сбой персиста перехода при restore — критический]
КОГДА классификация (close/revert/lead-to-closing) не может записать переход в БД
ТОГДА Restore возвращает ошибку
ДОЛЖЕН фасад эскалирует робота; частичная запись не оставляет «молчаливого» состояния
Тест: unit (book_recovery_test.go, фейк-сбой transition)

### AC-ERR.4 [Сбой RevertClosing/ClosePosition в applyCloseResult — критический]
КОГДА при применении результата близ `ClosePosition` (успех) или `RevertClosing` (неуспех) падает персист
ТОГДА `applyCloseResult` возвращает error (не глотает)
ДОЛЖЕН воркер/фасад эскалирует критически (AC-ERR.4/5), pending снимать нельзя до успешного персиста
Тест: unit (book_test.go, фейк-сбой персиста)

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда (testify, БД-интеграция только с TEST_DATABASE_URL)
- domain/trading-position — книга/восстановление/фасад, pending-гейты, apply-переходы
- domain/store — PositionStore, transition, аудит position_events
- domain/async-bus — воркер робота, onStrategySignal (при e2e-сценарии re-issue/restore)
