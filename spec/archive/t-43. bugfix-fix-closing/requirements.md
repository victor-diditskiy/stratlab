# Требования: bugfix-fix-closing — серия багов закрытия (t-43)

## Резюме задачи

Исправить баг №1 из разбора рантайм-логов реального прогона (11 роботов, символ CRU6@RTSX):
недопустимый переход `closing → failed` (`ErrPositionInvalidTransition`) в фоновой сверке/восстановлении
позиций. Корень — порядок «MarkClosing → размещение близ-ордера» создаёт окно, в котором легитимно
закрывающаяся позиция выглядит как рассинхрон, а восстановление атрибутирует близ-заявку только по
брокерскому comment-тегу. Скоуп ограничен багом №1 (+ тесты); баги №2-4 из proposal §8 остаются
в очереди отдельными итерациями.

## Уточнения

[Q1] Скоуп задачи: весь зонтик §8 (баги 1-4) или только баг №1?
[A1] **Только баг №1.** Баги №2-4 (потеря атрибуции стрима, unknown robot, reconcile-спам) — отдельные
итерации вне этой задачи.

[Q2] G5: терминальная неисполненная близ-заявка (REJECTED/CANCELED, fill=0) на `closing` — что делать?
[A2] **RevertClosing → open + критическая эскалация (остановка робота)**, единообразно на live- и
сверке-пути (§4.4).

[Q3] G4: после N отказов размещения близ-ордера (retry не помог) — что делать?
[A3] **После N=3 отказов — критическая эскалация (остановка робота)**; позиция остаётся `open`,
близ не исполнен (§4.3).

## Финальные требования

### T-1. Порядок закрытия: заявка → closing (баг (a), ядро)
1. `onCloseSignal` (`book.go`) **не вызывает `MarkClosing`**. Позиция остаётся `open` в БД и памяти;
   сегмент готовит закрывающий `ExecutionRequest` (гейты/pending/`closeSizeOfLocked` сохраняются) и
   возвращает его воркеру.
2. Размещение близ-ордера выполняет воркер в фасаде (Executor inline, как сейчас). `persistOrder` уже
   фиксирует заявку в `finam_orders` с `PositionID` — источник для closing и fallback.
3. Применение результата — `applyCloseResult` (`book.go`), вызывается ТОЛЬКО на успешном размещении:
   - **успех** (заявка создана, `res.OrderID` есть): если позиция по-прежнему `open` — `MarkClosing(open→closing,
     close_order_id=res.OrderID)` + снапшот `closing` + лог. Транзиент закрытия фиксируется здесь, а не на сигнале.
   - **гард от гонки со стримом**: если стрим уже исполнил близ (позиция `closed`, см. T-1 NOTE-гонка) — НЕ
     вызывать `MarkClosing` (из `closed` это invalid transition); т.е. перевести `closing` только пока позиция
     ещё `open`; иначе снять `pending` и возвратить `nil` (no-op, без эскалации — закрытие и так прошло чисто).
   - **отказ** (заявка не создана): `closing` не ставился; после исчерпания retry T-3 → критическая эскалация,
     фасад снимает pending; позиция остаётся `open`. Fail-ветка внутри `applyCloseResult` удаляется (T-3.6).
   - **пустой `OrderID` при `Success`**: недостоверный успех — закрытие НЕ фиксировать, ошибка → критическая
     эскалация (T-1 NOTE-пустой OrderID / AC-EDGE.5).
4. Инвариант «≤1 открытая на (robotID,symbol)» сохраняется: пока позиция `open`, а близ размещается,
   held-позиция блокирует второй open (`duplicate_open`); `pending[symbol]` тоже блокирует.

   > **NOTE-гонка**: перенос `MarkClosing` на успех размещения создаёт окно «близ-ордер у брокера, позиция
   > в БД ещё `open`». Рыночный близ может исполниться почти мгновенно: стрим (другая горутина) доставляет
   > fill → `applyCloseFilled` → `ClosePosition(open→closed)` ДО того, как `Place` вернулся и фасад применил
   > результат. Если после этого `applyCloseResult`(success) вызовет `MarkClosing` — позиция уже `closed`,
   > а `MarkClosing` допускает только `open` → ложный `ErrPositionInvalidTransition` и остановка робота при
   > фактически чистом закрытии. Обрабатывается гардом в `applyCloseResult` (см. T-1.3 «гард от гонки»).
   >
   > **NOTE-пустой OrderID**: `Place`/`PlaceRetry` могут вернуть `Success=true` с пустым `OrderID`
   > (например, брокер отдал только `ExecId`, а `OrderState` пуст). Фиксировать `closing` с пустым
   > `close_order_id` нельзя — трактуем как недостоверный успех → критическая эскалация (AC-EDGE.5).

### T-2. Fallback-атрибуция близ/открывающей заявки по `finam_orders` (баги (b) + новое окно)
1. В `RestorePositions`/`byPos` (`book_recovery.go`) при построении набора заявок позиции добавить
   источник помимо брокерского comment:
   - **приоритетно** — `GetOrdersByPositionID(p.ID)` по локальной `finam_orders` (`position_id`
     проставляется `persistOrder`; устойчив к расхождению ключа OrderId/ExecId — t-42 баг №2);
   - `GetOrderByID(order_id)` (`WHERE order_id = $1`) как единственный источник НЕ надёжен (persist
     пишет `ExecId`, событие/GetOrders несёт `OrderId`) — допустим только как дополнительный признак;
   - при `PositionID == p.ID` включить заявку в `byPos[p.ID]` (сторона — из локальной записи).
2. Применяется к закрывающей (в `reconcileOpenClosing`) и к открывающей (в `reconcileOpening`) заявкам
   симметрично.
3. Цель: видимость заявки не зависит от брокерской метки; закрывает (b) и окно «близ создан, позиция
   ещё open» (рестарт в окне → сверка находит локальную заявку → restoreCloseActive/closed).

### T-3. Retry размещения близ-ордера + эскалация (G4)
1. Retry-петля размещения близ-ордера живёт **в фасаде `onStrategySignal`** (`facade.go`), вокруг
   `f.exec.Place` для close-intent: книга/`bookSegment` права `Place` не имеет, она лишь готовит request
   и применяет результат (разделение слоёв T-22).
2. Повторные попытки **обязаны реально переразмещать ордер у брокера**: `Executor.Place` идемпотентен по
   `RequestID` (дедуп `e.seen` против двойной at-least-once-доставки, executor.go:130-143) — повторный
   вызов с тем ЖЕ `RequestID` возвращает `(nil,nil)`, то есть повторного размещения НЕ происходит.
   Поэтому в `Executor` добавляется метод `PlaceRetry(ctx, req)`, размещающий ордер БЕЗ подавления
   дубликатом по `RequestID` (гарантируется: фасад зовёт его ТОЛЬКО после подтверждённого «заявка не
   создана» и строго последовательно — двойного размещения нет). Обычный `Place` и его дедуп не меняются
   (продолжает защищать at-least-once-доставку исходного логического запроса). Метод добавляется в
   интерфейс `orderExecutor` (`facade.go:44`) и в тест-фейк `fakeExecutor` (`facade_test.go`).
   Семантика попыток: 1-я — `Place` (с дедупом), 2-я..N-я — `PlaceRetry` (без дедупа), с backoff
   до `N=3` попыток (первая + до 2 retry).
   ```go
   const (
       closePlaceMaxAttempts = 3                       // всего вызовов размещения (1-я Place + до 2 PlaceRetry)
       closePlaceBackoff0    = 200 * time.Millisecond  // перед retry №1
       closePlaceBackoff1    = 400 * time.Millisecond  // перед retry №2
   )
   ```
3. Попытка списывается как «заявка не создана» (можно retry), если размещение вернуло `err != nil`
   (инфра-сбой) **или** `!Success && !Critical` (брокер отклонил размещение; обычно nil-error —
   отказ — детерминированный исход, см. facade.go:252). А `!Success && Critical` (ордер у брокера, но
   не в БД — распределённая неоднозначность) — **НЕ retry**: критическая эскалация (рассинхронизация),
   в счётчик отказов не идёт.
4. **Логирование retriable-исхода — уровень WARN** (в фасаде, при каждой списываемой как «заявка не создана»
   попытке, перед backoff): поля — robot_id/robot_name/run_id/symbol/position_id, номер попытки `(i/N)`,
   размер backoff и `reason` (реальная ошибка/`Reason` результата). Цель — наблюдаемость повторных сбоев
   размещения близ без зашумления критической эскалацией. При успехе ПОСЛЕ хотя бы одного retry — отдельный
   `Info`/Warn «close order placed after N attempt(s)». На терминальное исчерпание — `Error`/CRITICAL в эскалации.
5. `pending[symbol]` удерживается всё время retry (блокирует новые сигналы); задержки уважают `ctx`
   (прерываются по `ctx.Done()`, не растягивают graceful-shutdown). `pending` коррелирует по ИСХОДНОМУ
   `RequestID` сигнала (менять key не требуется — все попытки несут тот же `RequestID`).
6. После `N` устойчивых отказов (заявка не создана) — **критическая эскалация робота** (onFatal) с
   понятным сообщением; фасад снимает `pending[symbol]`; позиция остаётся `open`, близ НЕ исполнен.
   Закрывающий не-успех ДО `applyCloseResult` НЕ доводится, `closing` при этом не ставился. На одиночный
   отказ эскалации нет — идёт retry.
7. `applyCloseResult` вызывается фасадом ТОЛЬКО на успешном размещении (см. T-1.3): fail-ветка
   (`!res.Success` → прежний `RevertClosing`) из `applyCloseResult` **удаляется** (недостижима и, после
   фикса T-1, некорректна — позиция на отказе `open`, а `RevertClosing` допускает только `closing`).

### T-4. Терминальная неисполненная близ-заявка → критическая остановка (G5, баг (c))
1. Заявка принята брокером (Place успешен → `closing`), затем REJECTED/CANCELED с fill=0 — штатно
   принятый, но не исполненный близ. Единая семантика на обеих ветках:
   - live-путь `applyCloseRejected` (`order_apply.go`): `RevertClosing → open` + **критическая эскалация**
     (вместо тихого nil).
   - сверка-путь (терминальная близ для `closing` в `book_recovery.go`): та же реакция — `RevertClosing
     → open` + критическая эскалация (вместо `failed`).
2. Прямой переход `closing → failed` **не вводится**: `MarkFailed` остаётся без `closing` в from-statuses;
   выход из `closing` — только через `RevertClosing` (валидный `closing → open`).

### T-5. Инварианты переходов состояния позиций
1. `MarkFailed` (`position_store.go`) по-прежнему не допускает `closing → failed`
   (`ErrPositionInvalidTransition`) — изменение не требуется.
2. `MarkClosing`, `RevertClosing`, `ClosePosition` — без изменений набора from-statuses;
   никакие новые переходы не вводятся.
3. Ожидаемый путь после фикса: `open → (заявка создана) → closing → (fill) → closed` / `→ RevertClosing → open`.

## Область изменений
- Внутри этого сервиса (finam-downloader), домены робота:
  - `internal/trading_robot/position/book.go` — `onCloseSignal` (без MarkClosing), `applyCloseResult`
    (MarkClosing по успеху) (T-1).
  - `internal/trading_robot/position/facade.go` — `onStrategySignal`: retry-петля `Place` близ-ордера (T-3).
  - `internal/trading_robot/position/order_apply.go` — `applyCloseRejected` → критическая эскалация (T-4).
  - `internal/trading_robot/position/book_recovery.go` — fallback-атрибуция `RestorePositions`/`byPos`,
    `reconcileOpenClosing`/`reconcileOpening`, терминальная близ для closing → RevertClosing + эскалация (T-2, T-4).
  - `internal/store/position_store.go` — без изменений (T-5, только тесты).
  - `internal/trading_robot/executor/executor.go` — добавить метод `PlaceRetry(ctx, req)` (размещение без
    RequestID-дедупа, для подтверждённого «заявка не создана»; обычный `Place` и `persistOrder`/источник
    fallback не меняются) (T-3).
  - `internal/trading_robot/supervisor/runner.go` — `converge` без изменений.
- Зависимости от других сервисов: нет.
- Механика подтверждения филла (закрытие через стрим/GetOrders) не меняется.
