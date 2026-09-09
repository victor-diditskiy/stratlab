# Персистентное закрытие и восстановление закрываемых позиций

> Задача: T-27. Проблема и решения — см. также обсуждение «закрытие не сверяется с брокером» и «panic barrier».

## Контекст

**Проблема.** Закрытие позиции не отказоустойчиво в отличие от открытия. Сейчас:
- close-сигнал идёт через `onCloseSignal` (book.go:250) с **in-memory** гейтом `pending[symbol]`, позиция в БД остаётся `open` до применения результата (`applyCloseResult` → `ClosePosition`);
- `RestorePositions` (book_recovery.go) сверяется с брокером только для **draft**; `open` — «в канон как есть» (AC-HAPPY.4);
- крэш между размещением close-ордера и `ClosePosition` => позиция локально `open`, у брокера она уже закрыта => после рестарта стратегия видит «открытую» позицию и может заново закрыть/открыть нежелательный экспо (в т.ч. шорт).

**Цель.** Сделать закрытие персистентным (transient-статус `closing`) и восстанавливать закрываемые позиции на рестарте по брокерской сверке.

**Принятые решения (от пользователя):**
1. Ввести персистентный статус **`closing`** — переводить позицию в него **до** размещения close-ордера (симметрия draft-механике открытия).
2. **Рестарт-политика «классифицировать на рестарте»:** по статусу брокерской close-заявки — FILLED→Closed, активная→остаться `closing` + переустановить in-flight (re-issue), нет заявки→откат в `open`. **Без** `CancelOrder` у брокера и **без** фонового поллера.
3. **Охват брокерской сверки:** `closing` **и все** `open`-позиции.

---

## 1. Слой store (`internal/store/`)

**`position_store.go` + `store`-статусы:**
- Добавить константу `PositionStatusClosing` (значение `"closing"`).
- Проверить, нет ли `CHECK`-ограничения на `finam_positions.status`. Если нет — миграция не нужна (статус — строка); если есть — goose-миграция на добавление значения.
- Новый метод `MarkClosing(ctx, id, closeOrderID string, requestedAt time.Time) error` — переход `open → closing`, по образцу `MarkPending` (position_store.go:221), атомарно с `insertEvent`. Проставляет `close_order_id` (если есть).
- **Адаптировать `ClosePosition`** (position_store.go:243): разрешить переход из `closing` (сейчас валидна только `draft|open`, строка 278).
- Новый метод `RevertClosing(ctx, id string) error` — `closing → open` (откат: close не подтверждён брокером / нет заявки).
- Для сверки нужен выбор `open + closing`: добавить `GetClosingPositionsByRobot(ctx, robotID)` и/или расширить выборку одним запросом `status IN ('open','closing')` (по образцу `getPositionsByRobotStatus`, position_store.go:139). Расширить узкий интерфейс `positionStore` (shared.go:29).

## 2. Книга `bookSegment` (`internal/trading_robot/position/book.go`, `shared.go`)

**`onCloseSignal` (book.go:250)** — перед возвратом request воркеру персистить `closing`:
- после валидации (гейт `pending`, `openOfLocked`, сверка `PositionID` — как сейчас) вызвать `MarkClosing(...)`; при его сбое — вернуть критическую ошибку (слой данных отказал, AC-ERR.2), не ставить pending;
- обновить in-memory снапшот позиции на `closing` (byPos/bySymbol), чтобы `GetPosition` отражал held-closing.

**`applyCloseResult` (book.go:375):**
- успех → `ClosePosition` (переход `closing → closed`) — остальное без изменений;
- неуспех → `RevertClosing` (close отклонён брокером → вернуть в `open`) и снять pending.

**Семантика «held» vs «closable» (влияние на стратегию):**
- `openOfLocked` (book.go:415) — оставить строго **`open`** (только её можно однозначно пере-closить). Позиция `closing` не «пере-close-абельна» через обычный путь.
- `GetPosition` (book.go:141, движок→стратегия, AC-EDGE.4) — возвращать **живую held-позицию (open | closing | pending)**, чтобы стратегия видела «что-то держим»: не открывала вторую позицию во время закрытия и не считала себя плоской. Гейты/открытие в `onOpenSignal` расширить на closing (иначе возможен двойной open).
  Требует проверки реакции `universal_classic` на non-nil позицию со статусом `closing` (стратегия «не владеет позицией» — читает снапшот и решает; свериться, что не падает и не шлёт повторный open).

**Re-issue существующего close для `closing` (переустановка in-flight):**
- `onCloseSignal` дополнить веткой: если `openOfLocked` == nil, но для символа есть позиция `closing` с совпадающим `PositionID` и её надо до-закрыть — **разрешить повторный close по тому же positionID** (re-affirm через воркер/Executor). Это и есть «пере-размещение» без Cancel.

## 3. Восстановление `RestorePositions` (`internal/trading_robot/position/book_recovery.go`)

Переписать шаги (a)/(b) на **единый алгоритм сверки открытия+закрытия по брокеру**:

1. Загрузить **все** позиции робота по символу: `open` + `closing` (+ существующие `draft`).
2. `GetOrders(accountID)` один раз; проиндексировать по `parseOrderLabel(comment)` → `robotID:positionID:side` (book_recovery.go:96), фильтр только нашего `robotID`.
3. Для каждой `open|closing` позиции найти **релевантную close-заявку**: `robotID` + `positionID` + `side = opposite(position.Side)` (для universal_classic лонга — SELL); при нескольких — **последняя по `TransactAt`** (защита «не перепутать old-заявку с текущей»).
4. Классификация (общий `classifyOrder`, shared.go:106):
    - **close FILLED/EXECUTED** → `ClosePosition(id, order.ID, ...)` → позиция `closed`, из held удалить;
    - **close NEW/PARTIALLY_FILLED (активна)** → оставить/привести к **`closing`**, проставить `close_order_id` и **переустановить in-flight** (re-issue);
    - **close отсутствует или терминальна-неисполнена** → позиция фактически открыта: если была `closing` — `RevertClosing` → `open`.
5. Существующая обработка **draft** (локальная заявка 26a-viii → брокер open/pending/rollback) — сохранить без изменений.
6. **Re-issue:** в фазе Start–Restore фасада (`RobotPositionFacade.Restore`, facade.go:176) после восстановления каждой позиции, оставшейся `closing` с активной брокерской close, опубликовать **свежий close-сигнал** (intent=close, positionID=closing.ID) в воркер — он зайдёт в расширенный `onCloseSignal` (п.2) и пере-разместит/до-подтвердит закрытие.

## 4. Проводка / интерфейсы

- **Без** нового метода `Cancel` (решение). `ordersReader.GetOrders`/`brokerOrderReader` (robot_process.go:298) переиспользуются как есть.
- `RobotPositionFacade.Restore` и `Runner` стартовый flow (runner.go:183) — встроить шаг re-issue из п.3.6. Лог/метрика по восстановленным `closing`-позициям.

## 5. Миграции

- Goose-миграция только если на `finam_positions.status` есть `CHECK`. `position_events.from_status/to_status` — свободные строки, `nullableStr`, менять не нужно.

## 6. Тесты

- **store:** `MarkClosing` (open→closing, недопустимые переходы), `RevertClosing` (closing→open), `ClosePosition` из `closing`, выборка `open+closing`. По образцу `trading_robot_stores_integration_test.go`/`position/db_integration_test.go` + юнит через фейк-`positionStore`.
- **book:** happy close через `closing`; close-отказ → revert в `open`; held/GetPosition: strategy видит `closing` как held; onOpenSignal блокирует open при `closing`; re-issue close для `closing` (double-close safe). По образцу `book_test.go` (`TestBook_CloseHappyPath`, `TestBook_CloseResultFailed`).
- **recover:** таблица случаев для `open|closing` × (FILLED / ACTIVE / no-order / terminal) — assert итогового статуса (`closed`/`closing`+re-issue/`open`); защита «последняя заявка по TransactAt». По образцу `book_recovery`-покрытия и `runner_test.go`.
- **runner/supervisor:** рестарт робота с восстановленной `closing`+active close → re-issue, без двойного open. По образцу `TestRunner_*`, `TestSupervisor_AutoRestart*`.

## 7. Верификация (end-to-end)

1. `go build ./...` и `go test ./internal/store/... ./internal/trading_robot/position/... ./internal/trading_robot/supervisor/...` (юнит-путь, без TEST_DATABASE_URL).
2. DB-интеграция: `TEST_DATABASE_URL=... go test ./internal/trading_robot/position/...` — статусы/аудит `open→closing→closed`, `closing→open`.
3. Ручной сценарий с фейковым брокером (recordingOrderPlacer, как в `cmd/strategy_comparison_tests`): разместить close, имитировать крэш до applyCloseResult, рестарт → `RestorePositions` классифицирует (FILLED→closed; ACTIVE→closing+re-issue; no-order→open).
4. Проверить метрику/логи: восстановленные `closing` позиции и re-issue видны в zap-логе с `robot_id/run_id/position_id`.

## 8. Риски и границы (сознательно)

- **Без поллера и Cancel** окончательное закрытие активной-на-момент-рестарта close-заявки доводится **следующим** решением/рестартом (re-issue). Если брокерская заявка застрянет в `NEW` надолго — позиция держится `closing`; поллер — отдельное будущее расширение, здесь сознательно не вводится.
- **Поведение стратегии при held=`closing`** — нужно сверить `universal_classic.HandleCandle`, чтобы она не шла в нежелательную ветвь (не открывала новую позицию). Основной риск этой фичи.
- **Сверка всех `open`** на каждый рестарт = лишний `GetOrders` по счёту; приемлемо (один на рестарт процесса), но стоит логировать объём.
- **Ключевые файлы:** `internal/store/position_store.go`, `internal/trading_robot/position/{book,book_recovery,shared,facade}.go`, `internal/di/robot_process.go` (без правок кроме, при необходимости, log), тесты в `internal/trading_robot/position/`.

### Отдельно приведет список корнеров из других задач, которые нужно учесть

Следствия решений t-27 (Q1/Q7/Q8), которые **не реализуются здесь**, но должны быть учтены/подхвачены
в других задачах (в первую очередь t-26. robot-metrics и бэклог):

1. **Наблюдаемость held-closing (stuck-closing).** Из-за отказа от re-issue/polling `closing`-позиция
   с паркованным активным близ-ордером, заполнившимся после крэша, остаётся held-closing (символ
   заблокирован для новых открытий) до следующего рестарта. В t-27 вводится только лог восстановленных
   `closing` (причина классификации). **Задача t-26 (robot-metrics):** метрика/алярм по числу held-closing
   (напр. счётчик или гистограмма, развязанный по robot_id/symbol), чтобы stuck был виден в мониторинге →
   перенести поверхность из proposal §4/треб. 14.
2. **PARTIALLY_FILLED часть не отражается в книге.** Размер позиции при частичном близ-сокращении
   (PARTIALLY_FILLED, «доверяем паркованному») не обновляется до рестарта. Для стратегии (open/not-open)
   некритично, но bookkeeping qty расходится с брокером. **Кандидат в бэклог/сверка DB↔broker (t-24 #7).**
3. **last-day-of-appeal движок трактует held-closing как «has open position» (CRITICAL-стоп).**
   engine.go:280 выводит критическую ошибку «has open position» для любого `GetPosition != nil`; для
   `closing` это вводящий в заблуждение текст (идёт закрытие). **t-26/минор:** уточнить семантику/лог
   для `closing` (движок уже держит held развязано от статуса — только сообщение).
