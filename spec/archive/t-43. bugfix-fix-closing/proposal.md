# t-43. bugfix-fix-closing — серия багов атрибуции стрима заявок и сверки закрытия

Статус: PROPOSAL (не в работе; разбирается баг №1)
Источник: анализ рантайм-логов (основной чекаут, `logs2.txt`, прогон 2026-09-15T11:16–12:30+0300)
и стек-трейс `invalid position status transition` в фоновой сверке.
Закрывает: новые дефекты, найденные при разборе рантайм-логов (не из завершённых t-NN).

---

## 0. Контекст: о чём эта задача

Задача — **инициатива-зонтик на исправление багов**, найденных по рантайм-логам реального
прогона (11 роботов, символ CRU6@RTSX). Разбор ведётся по одному багу за раз; каждый пункт
ниже детализируется по мере проработки. Сейчас открыт и разобран **баг №1**. Остальные
зафиксированы в §8 как очередь (наполняются в следующих итерациях).

Общая лента — `logs2.txt`:
- стр. 12:30:00.378 — `background convergence reconcile failed … from closing to failed: invalid position status transition` (баг №1);
- стр. 16-20 (11:16:28) — `order event not attributable: comment absent and no local order` (баг №2);
- стр. 18, 20 — `order event ignored: unknown robot` (баг №3);
- стр. 74-355 — периодический reconcile-спам `restore: open position kept held` каждые 30 c (баг №4).

---

## 1. Баг №1 — `closing → failed: invalid position status transition` в сверке/восстановлении

### 1.1 Симптом

В логе `logs2.txt:358` (уровень **warn**, вызывается фоном):

```
background convergence reconcile failed: failed to mark inconsistent closing position
  68a5d2a7-04b6-4311-bf2d-387fd3fcd713 failed: from closing to failed: invalid position status transition
```

Стек: `Runner.converge → ReconcileSymbol → RestorePositions → reconcileOpenClosing →
restoreKeptHeld → failInconsistentClosing → MarkFailed → transition → ErrPositionInvalidTransition`.

### 1.2 Путь возникновения (по шагам, с кодом)

Фоновая сверка `converge` (`runner.go:285-301`) каждые ~30 c → `ReconcileSymbol`
(`order_apply.go:61-71`) → `RestorePositions` (`order_apply.go:66`) → `reconcileOpenClosing`
(`book_recovery.go:209`). В `reconcileOpenClosing` (`book_recovery.go:298-339`) для
`closing`-позиции без видимых брокерских заявок:
- `book_recovery.go:306` — эффективной закрывающей заявки нет (см. 1.2а «как ищем»);
- `book_recovery.go:324` — открывающей заявки в сегодняшнем срезе тоже нет (старше дня);
- `book_recovery.go:338` → `restoreKeptHeld` → `closing` → `failInconsistentClosing`
  (`book_recovery.go:475-501`) → `MarkFailed` (`book_recovery.go:496`).
- `PositionStore.MarkFailed` (`position_store.go:223-237`) допускает переход только из
  `draft|opening|open` (**`closing` в from-statuses отсутствует**, `position_store.go:236`);
  `transition` (`position_store.go:358-393`, проверка `!containsStatus` на `:370-372`) →
  `ErrPositionInvalidTransition` → `background convergence reconcile failed` (`runner.go:297-298`).

### 1.2а Как определяется «нет близ-заявки» (корень ненадёжности)

Наличие близ/открывающей заявки для восстановления определяется **только по брокерскому
comment-метке** `robotID:positionID:side`:
- `RestorePositions` строит `byPos` (`book_recovery.go:198-205`) исключительно по
  `parseOrderLabel(o.Comment)` с фильтром на наш `robotID`; пустой/непарсимый comment → заявка
  отбрасывается ещё до классификации;
- `reconcileOpenClosing` ищет близ-заявку `lastMatchingOrder(byPos[p.ID], opposite(p.Side))`
  (`book_recovery.go:306`), открывающую — `byPos[p.ID], p.Side` (`reconcileOpening:514`);
- `close_order_id` / `open_order_id` позиции в сверке **не участвуют** (по комментарию к
  recover-функциям вызвать нельзя);
- локальная `finam_orders` как fallback в восстановлении **не используется** (в отличие от
  live-пути `ApplyOrderState`, где при пустом comment есть `GetOrderByID`,
  `order_apply.go:159-174`).

Поэтому «нет видимой по comment заявки» НЕ доказывает отсутствие ордера: существует три пути,
дающих ложное «closing без ордера»:
- **(a)** окно «MarkClosing → размещение»: `closing` ставится ДО размещения
  (`onCloseSignal` → `MarkClosing`, `book.go:419`), размерялось воркером после; в окне близ-ордера
  ещё нет/не виден в GetOrders (наблюденный случай: signal :177 → closing :256 → order :407);
- **(b)** заявка реально создана, но comment пуст/непарсим → не атрибутируется (баг №2);
- **(c)** близ-заявка была принята брокером (Place успешен), затем REJECTED/CANCELED с fill=0 —
  видна по comment, но терминальная-неисполненная (`book_recovery.go:313-316`).

Для **opening** проверка аналогична (`reconcileOpening` также только по comment), и потеря
метки ещё опаснее: переход `opening→failed` разрешён → реально открытая позиция **тихо
откатывается** в `failed` без ошибки.

### 1.3 Гоночный триггер (из прогона)

`closing` — персистентный транзиент, по дизайну ставящийся ДО размещения близ-ордера
(`MarkClosing` в `onCloseSignal`, `book.go:417-425`; `MarkClosing` → `position_store.go:290-310`).
Фоновая сверка в 12:30:00.378 попала в окно между `MarkClosing` (:256) и размещением (:407) →
легитимное закрытие принято за рассинхрон. На стартовом пути (`фасад.Restore`,
`restoreKeptHeld`-ветка) это грозило бы не Warn, а **ложным критическим остановом робота**.

---

## 2. Цели / не-цели

**Цели**
- G1. Устранить недопустимый переход `closing→failed` из пути сверки/восстановления
  (нет `ErrPositionInvalidTransition`).
- G2. Состояния «closing без созданной близ-заявки» больше не существует (порядок: заявка → closing).
- G3. Существующая близ/открывающая заявка всегда видима восстановлению независимо от
  брокерского comment (fallback-атрибуция по локальной `finam_orders`).
- G4. Несозданная близ-заявка не «зависает»: retry размещения (без ожидания новых сигналов),
  после N устойчивых отказов — критическая эскалация робота с понятным сообщением.
- G5. Терминальная неисполненная близ-заявка (REJECTED/CANCELED, fill=0) на `closing`
  обрабатывается единообразно на live и сверке-пути и завершается понятной **критической
  остановкой** робота (по решению).

**Не-цели**
- Потеря атрибуции стрима (пустой `comment`) для live-событий — баг №2 (частично смыкается с G3).
- Периодический reconcile-спам — баг №4.
- Механика подтверждения филла (закрытие через стрим/GetOrders) не меняется.

---

## 3. Рассмотренные альтернативы (баг №1)

| Вариант | Плюсы | Минусы | Решение |
|---|---|---|---|
| **A. Добавить `closing` в from-statuses `MarkFailed`** | минимально; `closing→failed` «законен» | усиливает ложную гонку: нормально закрывающаяся позиция реально фейлится/останавливает робота | отклонён |
| **B. Доверять `closing` как `open` (keep/held)** | убирает гонку | реальный рассинхрон зависает в held, блокирует новый open | частью |
| **C. Не фейлить свежий closing c in-flight pending** | адресно убирает гонку | не решает (b) и (c) | частью |
| **D. Переворот порядка: closing после создания заявки** | полностью устраняет (a) (корень); окно ордер-без-closing закрывается fallback-атрибуцией | требует закрыть новое окно (решается G3) | **выбран, ядро** |
| **E. fallback-атрибуция по `finam_orders` в восстановлении** | заявку видно без брокерской метки; чинит (b) и новое окно | чуть логики в `RestorePositions` | **выбран** |
| **F. retry размещения + эскалация после N** | несозданный близ не «замерзает»; стратегия может не дать новый сигнал | нужна retry-петля в воркере | **выбран (п.2)** |
| **G. Терминальная близ → критическая остановка (live и сверка)** | единая семантика (c) | останавливает робота на отменённом близ-ордере (требование пользователя) | **выбран (п.3)** |

---

## 4. Предлагаемое решение (баг №1)

### 4.1 Порядок закрытия: заявка → closing (ядро, D)

`closing` ставится **только после успешного создания близ-ордера**:
- `onCloseSignal` (`book.go:366`): гейты/pending/`closeSizeOfLocked`; **НЕ вызывает** `MarkClosing`
  (позиция остаётся `open` в БД и памяти); возвращает request воркеру.
- `applyCloseResult` (`book.go:538`):
  - **успех** (`Place` создал заявку, `persistOrder` уже записал её в `finam_orders` с
    `PositionID` — `executor.go:208-226`): `MarkClosing(open→closing, close_order_id=res.OrderID)`
    + снапшот `closing` + лог. Именно здесь (а не на сигнале) фиксируется транзиент закрытия.
  - **отказ** (заявка не создана): `closing` не ставился → retry п.4.3 → по исчерпании N →
    критическая эскалация; позиция остаётся `open`.
- held-блокировка второго open в окне «ордер размещается, позиция ещё open» сохраняется самой
  открытой позицией (`open` held → `duplicate_open`).

### 4.2 Fallback-атрибуция в восстановлении (E / G3)

В `RestorePositions` (`book_recovery.go:198-205`) при построении `byPos` для близ/открывающей
заявки добавить источник помимо брокерского comment:
- приоритетно искать по `GetOrdersByPositionID(p.ID)` (`finam_orders.position_id` — проставляется
  `persistOrder`, `executor.go:214-220`, проверено на БД: все BUY/SELL записи CRU6@RTSX имеют
  корректный `position_id`). Поиск по `position_id` устойчив к расхождению ключа `OrderId/ExecId`
  (см. t-42, баг №2): событие/GetOrders несёт `OrderId`, а запись может лежать под `ExecId`;
- `GetOrderByID(order_id)` (`WHERE order_id = $1`) как единственный источник НЕ надёжен при
  расхождении ключа (разобрано в t-42, баг №2) — допустим только как дополнительный признак.
- при совпадении `PositionID == p.ID` — включить заявку в `byPos[p.ID]` (`Side` берётся из
  локальной записи).
- Это делает «видимость заявки» независимой от брокерской метки; чинит (b) открывающей и
  закрывающей, а также закрывает новое окно «ордер создан, позиция ещё open» (см. 4.4).
- По symmetry применяется и к `reconcileOpening` (opening-позиция видит свою открывающую).

### 4.3 Retry размещения близ-ордера + эскалация (F / G4)

Размещение близ-ордера происходит один раз на близ-сигнал (воркер, `onStrategySignal` →
`Place`); стратегия может не дать второй close-сигнал, поэтому retry выполняется в рамках
обработки **одного** close-сигнала:
- при `Place`-отказе (заявка не создана) повторять `Place` с тем же request (side/size) с
  backoff до `N` попыток;
- `pending` по символу удерживается всё время retry (блокирует новые сигналы);
- после `N` устойчивых отказов — **критическая эскалация робота** (onFatal) с понятным
  сообщением (позиция остаётся `open`, близ не исполнен, требует вмешательства);

**Параметры retry (зафиксированы для бага №1):**
```go
const (
    closePlaceMaxAttempts = 3                       // N: всего попыток размещения (1-ая + до 2 retry)
    closePlaceBackoff0    = 200 * time.Millisecond  // задержка перед retry №1
    closePlaceBackoff1    = 400 * time.Millisecond  // задержка перед retry №2
)
```
Семантика как у `restoreOrdersBackoff` (`book_recovery.go:88-105`): `closePlaceMaxAttempts` —
всего вызовов `Place`, `closePlaceBackoff0/1` — задержки между попытками, уважают `ctx`
(не растягивают graceful-shutdown, прерываются по `ctx.Done()`). `N=3`, интервалы 200/400 мс.
При `len(submission)`: попытка размещения считается only если `Place` вернул ошибку
(заявка точно не создана); распределённая неоднозначность (создана, но ответ потерян)
обрабатывается сверкой как обычно (не считается отказом для счётчика).
- `closing` ставится только при успешном создании заявки (4.1), поэтому во время retry позиция
  честно `open`, а не подвешенный `closing`.

### 4.4 Терминальная неисполненная близ-заявка → критическая остановка (G / G5)

Заявка была принята брокером (Place успешен → `closing`), затем брокер отклонил/отменил её
(REJECTED/CANCELED, fill=0) — это уже не «не создана», а штатно принятый, но не исполненный близ.
Единая семантика на обеих ветках:
- live-путь `applyCloseRejected` (`order_apply.go:426-441`): вместо текущего тихого
  `RevertClosing → open` (без остановки) — `RevertClosing → open` + **критическая эскалация** с
  понятным сообщением;
- сверка-путь (`book_recovery.go:313-316`, терминальная близ для `closing`) — та же реакция
  (вместо `failed`/: `RevertClosing → open` + критическая эскалация).
- Прямой `closing→failed` при этом не вводится (формально `MarkFailed` остаётся без `closing`
  в from-statuses) — выход из закрытия всегда через `RevertClosing` (валидный `closing→open`).

### 4.5 Сводно по исходам бага №1

| Исход | Обработка | Баг закрыт? |
|---|---|---|
| (a) окно closing-до-размещения | упразднено переворотом порядка (4.1) | да, полностью |
| (b) заявка есть, comment пуст | fallback-атрибуция (4.2) | да (смыкается с №2) |
| (c) близ принят, затем REJECTED/CANCELED | RevertClosing + критическая остановка (4.4) | да, единая семантика |
| новое: близ создан, позиция ещё open (рестарт в окне) | fallback-сверка находит локальную заявку → restoreCloseActive/filled (4.2) | да |
| несозданная близ-заявка (отказ Place) | retry N раз → критическая эскалация (4.3) | да, G4 |

---

## 5. Интеграция с кодом (предварительно)

- `internal/trading_robot/position/book.go`
  - `onCloseSignal` (`:366-452`): убрать блок `MarkClosing` (+ снапшот/лог closing) — он
    переносится в `applyCloseResult`; оставить гейты/pending/`closeSizeOfLocked`/return request.
  - `applyCloseResult` (`:538-569`): `success` → `MarkClosing(p.ID, res.OrderID, now)` + снапшот
    `closing`; `fail` → запуск retry (4.3), по исчерпании — критическая ошибка наверх
    (эскалация), позиция `open`.
- `internal/trading_robot/position/order_apply.go`
  - `applyCloseRejected` (`:426-441`): `RevertClosing` + возврат критической ошибки (эскалация
    хендлером) вместо тихого nil; понятное сообщение.
- `internal/trading_robot/position/book_recovery.go`
  - `RestorePositions`/`byPos` (`:198-205`): fallback-атрибуция по `GetOrdersByPositionID`
    (`localOrders`, по `position_id` — устойчиво к расхождению ключа, t-42 баг №2) для заявок без
    корректного comment (4.2).
  - `reconcileOpenClosing` (`:313-316`) и `restoreKeptHeld` (`:475-489`)/`failInconsistentClosing`
    (`:495-501`): терминальная близ для `closing` → `RevertClosing` + критическая эскалация
    (4.4); прямой `closing→failed` не используется.
  - `reconcileOpening` (`:513-529`): использует fallback-атрибуцию открывающей (4.2).
- `internal/trading_robot/executor/executor.go` — `persistOrder` (`:208-226`) уже фиксирует
  `PositionID` — источник для fallback; дополнительных правок не требуется.
- `internal/store/position_store.go` — `closing→failed` остаётся запрещённым (изменения не
  нужны); новые переходы не вводятся (выход из closing — только `RevertClosing`).
- `internal/trading_robot/supervisor/runner.go` — `converge` (`:285-301`) без изменений
  (семантика терминальной близ задаётся в celk-слоях); Warn на ошибку остаётся, но регрессий
  больше не даёт.

---

## 6. Краевые случаи (баг №1)

| № | Случай | Поведение после фикса |
|---|---|---|
| 6.1 | Свежий close-сигнал; близ-ордер ещё размещается (наблюденный кейс) | позиция `open`; близ создаётся; `closing` после успеха; фоновая сверка не фейлит (гейта «closing без ордера» нет) |
| 6.2 | Place отказ при размещении близ | retry N раз с backoff; после N — критическая эскалация; позиция `open` |
| 6.3 | Близ создан, позиция ещё open; процесс умер в окне | рестарт: fallback-сверка находит локальную близ-заявку → restoreCloseActive/filled → closing/closed |
| 6.4 | Близ-заявка comment пуст (баг №2) | fallback-атрибуция (4.2) видит её по `finam_orders`; закрытие корректно |
| 6.5 | Близ принят брокером, затем REJECTED/CANCELED, fill=0 | `RevertClosing → open` + критическая эскалация (единообразно live/сверка), понятное сообщение |
| 6.6 | Opening: открывающая заявка есть, но comment пуст | fallback-атрибуция (4.2) не даёт тихо-откатить открытую позицию в `failed` (бывшая слабость) |
| 6.7 | Стартовое восстановление в окно закрытия (не фон) | как 6.1/6.3: робот не останавливается критически на нормальном закрытии; критическая остановка — только 6.5/после исчерпания retry |

---

## 7. Тесты (баг №1)

- **position (`book_closing_test.go`):**
  - `TestClose_OrderCreated_ThenClosing` — `onCloseSignal` не ставит closing; после успешного
    `Place` позиция `closing` с `close_order_id`.
  - `TestClose_PlaceFail_Retries_ThenEscalate` — Place отказ: retry до N, после N — критическая
    эскалация, позиция `open`, closing не ставился.
- **order_apply (`order_apply_test.go`):** `TestCloseRejectedEscalates` — терминальная близ
  заявка → `RevertClosing` + критическая ошибка (вместо тихого nil).
- **book_recovery (`book_reconciled_test.go`):** `TestRestore_CloseOrderViaLocalFallback` —
  заявка без comment найдена через `GetOrderByID(finam_orders)`, сверка классифицирует (close
  активна/исполнена) и не фейлит; `TestRestore_TerminalClose_Escalates` — REJECTED близ →
  RevertClosing + эскалация.
- **store (`db_integration_test.go`):** прямой `closing→failed` остаётся
  `ErrPositionInvalidTransition`; `closing→open→failed` (через RevertClosing) валидна.
- Окно рестарта: интеграция «близ создан (в `finam_orders`), позиция open, рестарт» → сверка
  восстанавливает closing/closed без дубля SELL.

---

## 8. Очередь других багов из прогона (детализируются в следующих итерациях t-43)

- **Баг №2. Потеря атрибуции стрима (расхождение ключа OrderId/ExecId).** Ведётся в `t-42`
  (детализирован, корень подтверждён на данных). Здесь используется только связь с §4.2:
  fallback-атрибуция восстановления идёт по `position_id` (`GetOrdersByPositionID`), а не по
  `order_id`, т.к. persist пишет `ExecId`, а событие несёт `OrderId`.
- **Баг №3. `order event ignored: unknown robot` при старте** (`logs2.txt:18,20`): события
  заявок обработаны до создания сегмента робота → гонка старта роутинга.
- **Баг №4. Периодический reconcile-спам** (`logs2.txt:74-355`): фоновая сверка held-позиций
  каждые 30 c бесконечно; устранить после сходимости/большой интервал.

---

## 9. Не-скоуп / ограничения

- Каждый баг из §8 — отдельная итерация в этой задаче; объём решается при его разборе.
- Переворот порядка (closing после размещения) меняет инвариант т-27/т-32 «персистентный
  транзиент до размещения» — переформулируется в требованиях (§4.1), тесты t-27/т-32
  (book_closing, book_reconciled) сверяются с новым порядком.
- Критическая остановка на терминальной близ-заявке и после исчерпания retry — по решению
  пользователя (G5, §4.4); на разовый отказ Place эскалации нет — идёт retry.
- Механика подтверждения филла (закрытие через стрим/GetOrders) не меняется.
