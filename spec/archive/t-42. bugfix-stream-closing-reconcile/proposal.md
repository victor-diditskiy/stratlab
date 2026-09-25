# t-42. bugfix-stream-closing-reconcile — серия багов атрибуции стрима заявок и сверки закрытия

Статус: PROPOSAL (не в работе; решения по багам №2 (§1.5), №3 (§2.4), №4 (§3.3) зафиксированы)
Источник: анализ рантайм-логов (основной чекаут, `logs2.txt`, прогон 2026-09-15T11:16–12:30+0300)
и данные БД (схема `finam_orders`/`finam_positions`, символ CRU6@RTSX).
**Баг №1 (`closing→failed: invalid position status transition`) вынесен в отдельную задачу
`spec/t-43. bugfix-fix-closing/proposal.md`** — здесь не дублируется, аналитика и решение — там.

---

## 0. Контекст: о чём эта задача

Задача — **инициатива-зонтик на исправление багов атрибуции стрима заявок**, найденных по
рантайм-логам реального прогона (11 роботов, символ CRU6@RTSX). Баг №1 (сверка закрытия) ведётся
в t-43; настоящий документ охватывает оставшиеся дефекты атрибуции и фоновой сверки:

Общая лента — `logs2.txt`:
- стр. 16-20 (11:16:28) — `order event not attributable: comment absent and no local order` (баг №2);
- стр. 18, 20 — `order event ignored: unknown robot` (баг №3);
- стр. 74-355 — периодический reconcile-спам `restore: open position kept held` каждые 30 c (баг №4).

---

## 1. Баг №2 — потеря атрибуции стрима: расхождение ключа OrderId/ExecId

### 1.1 Симптом

В логе `logs2.txt:16,17,19` (11:16:28, старт/prereplay) — повторяющийся уровень **debug**:

```
order event not attributable: comment absent and no local order
  order_id=2022430555577306438 / 2022430555577356786 / 2022430555577370278
  status=ORDER_STATUS_FILLED  filled_quantity=4  comment=""
```

(`order_apply.go:167`). Fill-события открывающих заявок не атрибутируются → write-through
`UpdateOrderFilledQuantity` не выполняется → `openFilled` остаётся необновлённым → на закрытии
`closeSize = openFilled − closedTotal` может дать `0` (корень `size=0` на закрытии).

### 1.2 Путь возникновения (по шагам, с кодом)

`convertOrderState` (`real_order_streaming.go:88-112`) кладёт в событие `ev.OrderID = st.GetOrderId()`
(строго `OrderId`, **без** фолбэка на `ExecId`). `ApplyOrderState` (`order_apply.go:150-183`):
метка из `comment` пустая → fallback `b.localOrders.GetOrderByID(ctx, ev.OrderID)`
(`order_apply.go:159`, поиск `WHERE order_id = $1`, `order_store.go:71`) → запись по этому `order_id`
не найдена → debug «not attributable» (`order_apply.go:167`) → `return nil` (событие теряется).

Параллельно `persistOrder` (`executor.go:208-226`) пишет `finam_orders.order_id = orderIDOf(state)`
= `state.OrderId || state.ExecId` (`executor.go:231-240`): при размещении брокер может отдать
состояние **без** `OrderId` (только `ExecId`) → сохраняется `ExecId`. Исполненная заявка в
replay приходит уже под настоящим `OrderId`.

### 1.3 Корень (подтверждён на данных, 2026-09-15)

Проверка БД по символу CRU6@RTSX:
- `finam_orders` имеет **только** колонку `order_id`, колонки `exec_id` **нет** (`order_store.go:28`);
- локальный стор **консистентен**: `finam_positions.open_order_id`/`close_order_id` совпадают с
  `finam_orders.order_id` для всех позиций (в т.ч. BUY-открытия `…84379760/65/67/59/…83938909/10/07`);
- неатрибутируемые события `2022430555577306438/…7356786/…7370278` **отсутствуют** и в
  `finam_orders`, и в `open/close_order_id` любых позиций → событийный `OrderId` ≠ persist-ключ
  той же заявки (расхождение ключа);
- свежие заявки дня (SELL `2022430555578176600` и др.) в событии и в БД совпадают → расхождение
  проявляется на **исторических (вчерашних) открытиях** при prereplay на старте.

Все BUY/SELL записи при этом имеют корректный `position_id` — надёжный ключ для fallback.

### 1.4 Влияние на t-43 (баг №1)

Fallback `GetOrderByID(order_id)` в live `ApplyOrderState` НЕ спасает баг №2 (ключ разошёлся).
Для восстановления книги устойчив `GetOrdersByPositionID(position_id)` — поэтому в t-43 §4.2
fallback переориентирован на `position_id` (правка внесена).

### 1.5 Итоговое решение (ЗАФИКСИРОВАНО)

#### Модель

У одной биржевой заявки брокер держит два идентификатора — `OrderId` и `ExecId`, и в разных
источниках отдаёт их несимметрично:
- на **Place** (reply размещения) `order_id` часто ещё **пустой** — есть только `exec_id`;
- в **stream/GetOrders** после принятия — и `order_id`, и `exec_id` (связку `(OrderId, ExecId)`
  одной заявки брокер отдаёт в составе одного `OrderState`; именно поэтому `orderIDOf` фолбэчит
  на `ExecId`, а не наоборот).

Текущий код пишет в `finam_orders.order_id` единственный «угаданный» ключ `orderIDOf = OrderId || ExecId`,
а событие берёт строго `OrderId` — когда заявку записали под `ExecId`, а FILLED-событие приходит под
`OrderId`, промах → потеря атрибуции и fill.

Решение — **не полагаться на единственный ключ**: хранить и матчить оба идентификатора,
устанавливая связку из одного `OrderState`.

#### Изменения по слоям

1. **Миграция (goose).** `ALTER TABLE finam_orders ADD COLUMN exec_id TEXT;` — nullable, `order_id`
   остаётся ключом строки.
2. **Домен.** `store.FinamOrder.ExecID string` + сканы/insert-ы по новой колонке.
3. **Событие несёт оба id (stream + GetOrders).** `convertOrderState` (`real_order_streaming.go:88-112`)
   кладёт `OrderID = st.GetOrderId()` и `ExecID = st.GetExecId()` (сейчас — только OrderId); тот же
   контракт распространяется на `brokerOrderReader.GetOrders` (путь восстановления/сверки) — на
   реализацию проверить при кодинге.
4. **Persist (executor.go).** `persistOrder` заполняет `order_id = orderIDOf(state)` (непустой, как
   сейчас) **и** `exec_id = state.ExecId`.
5. **Матч по обоим полям события.** `WHERE order_id IN ($1,$2) OR exec_id IN ($1,$2)`, где `$1/$2` —
   `OrderId` и `ExecID` события. Применяется в fallback `ApplyOrderState` (`order_apply.go:159-174`)
   и в write-through `UpdateOrderFilledQuantity` (`order_store.go:114-124`, с сохранением условия
   `AND filled_quantity < $2`).
6. **Дописывание связки.** Если заявка найдена по одному полю, а второго в записи ещё нет — дописать
   его (событие с `OrderId` дополняет запись под `ExecId`, и наоборот), чтобы последующие события
   по любому ключу находились.

#### Гарантии/инварианты

- **`order_id` никогда не пуст** — `UNIQUE(order_id)` и идемпотентность `ON CONFLICT` целы: заявка с
  пустым `OrderId` на размещении сохраняется под ключом `ExecId`, и вторая такая не конфликтует
  (исходный вариант «разнести на две независимые колонки с PK=order_id» — отклонён: `UNIQUE('')`
  ломался бы).
- Fill атрибутируется независимо от того, под каким из двух ключей записана заявка.
- Связка `(OrderId, ExecId)` устанавливается один раз из `OrderState` и живёт в записи.

#### Страховка / операция

- Если событие несёт только один id, не совпавший ни с `order_id`, ни с `exec_id` записи — best-effort
  + сверка по `position_id` (t-43 §4.2).
- На время перехода warn-лог с обоими ключами при расхождении — подтвердить устранение корня на
  реальном прогоне.
- Восстановление книги (fallback без метки) остаётся по `position_id` (`GetOrdersByPositionID`) —
  зафиксировано в t-43, не зависит от расхождения ключей.

### 1.6 Краевые случаи (баг №2)

| № | Случай | Поведение после фикса |
|---|---|---|
| 2.1 | Историческое открытие, событие с `OrderId`, запись под `ExecId` | матч по `exec_id` → fill простал, атрибуция корректна |
| 2.2 | Свежая заявка дня, `OrderId` совпадает | по-прежнему матч по `order_id` (без изменений) |
| 2.3 | `OrderId` и `ExecId` оба пустые | событие остаётся неатрибутируемым (best-effort), сходится сверкой GetOrders |

### 1.7 Тесты (баг №2)

- **order_stream:** `convertOrderState` кладёт в событие и `OrderID`, и `ExecID`
  (`TestConvertOrderState_CarriesBothIDs`).
- **order_store:** `TestGetOrderByID_MatchesEitherID` — запись находится по `OrderId` ИЛИ `ExecId`
  события; миграция добавляет колонку (`db_integration_test.go`).
- **order_apply:** `TestApplyOrderState_FallbackLinksPair` — событие с `OrderId`, запись под `ExecId`
  → атрибуция, write-through заполнился, отсутствующий ключ дописан (связка зафиксирована).

---

## 2. Баг №3 — `order event ignored: unknown robot` при старте

### 2.1 Симптом

В логе `logs2.txt:18,20` (11:16:28.251, старт):

```
order event ignored: unknown robot
  robot_id=9c6f21d1... position_id=022a8d66... order_id=2022430555577185598
  robot_id=57e4b0a1... position_id=fe6bda38... order_id=2022430555576534089
```

(`order_apply.go:178`). Оба события — FILLED закрытий (SELL, fill=4) заявок, размещённых
утром (закрытия позиций 022a8d66, fe6bda38), пришедшие в prereplay на старте.

### 2.2 Путь возникновения (по шагам, с кодом)

- Стрим заявок счёта стартует при подписке процесса (`order_stream started` 11:16:28.210) и сразу
  отдаёт prereplay исторических/сессионных событий.
- Роботы регистрируются в `PositionBook` (создание сегмента) на шаге (5) `Runner.Start` — `facade.Start`
  (RegisterRobot), который выполняется **после** построения движка, т.е. ~11:16:29-30 (движки
  стартуют в 11:16:30.x; `57e4b0a1` → `engine.go:164` 11:16:30.276).
- Событие `.251` для этих роботов обработано `ApplyOrderState` раньше регистрации: метка из
  `comment` разобралась (робот/позиция есть), но `segmentOf(robotID)` ещё не known
  (`order_apply.go:176-181`) → `ignored: unknown robot` → событие теряется на live-пути.

### 2.3 Последствия

Потеря fill-события закрытия на старте. В прогоне компенсируется фоновой сверкой
(GetOrders): позиции 022a8d66/fe6bda38 в итоге `closed`. Риск — если брокер не переотдаст событие
и сверка запоздает/сдвинется: fill не простанет → общий корень «openFilled=0 / size=0». Для
исторических заявок наложение на баг №2 (расхождение ключа) усиливает риск.

### 2.4 Решение (ЗАФИКСИРОВАНО, Вариант B)

**Сегмент создавать по валидной метке с подтверждением позиции по БД** — вместо молчаливого
`ignored: unknown robot`. Корень устраняется, защита от мусорных меток (AC-EDGE-STREAM.1) сохраняется.

Правка — только в `ApplyOrderState` (`order_apply.go:176-183`):
```go
seg, known := b.segmentOf(robotID)
if !known {
    // подтверждаем легитимность по позиции в БД, а не плодим сегменты от мусора
    p, err := b.positions.GetPositionByID(ctx, positionID)
    if err != nil {
        return errors.Wrap(err, "failed to read position for unknown-robot order event")
    }
    if p == nil || p.RobotID == nil || *p.RobotID != robotID {
        b.logger.Debug("order event ignored: unknown robot (position not confirmed)", ...)
        return nil   // чужой/мусорный — прежнее поведение AC-EDGE-STREAM.1
    }
    seg = b.Segment(robotID)   // вернёт существующий сегмент, если уже создан фасадом
}
return seg.applyOrderState(ctx, ev, positionID, side)
```

Обоснование:
- `Segment(robotID)` идемпотентен и переживает рестарт робота (`book.go:76-88`): фасад при старте
  переиспользует тот же сегмент, перезапишет `robotName/runID`, сделает `LoadHeld`/`Restore` —
  применённые ранее факты остаются в каноне.
- `applyOrderState` уже монотонен/идемпотентен по статусам → повторное применение на старте безопасно;
  `markReconciled` (снятие гейта) срабатывает по этому событию.
- Подтверждение по `FinamPosition.RobotID == robotID` отсекает чужую/битую метку → прежний
  `ignored` сохраняется только для позиций, которых нет в БД (не плодим сегменты от мусора).
- Цена — доп. `GetPositionByID` только в окне старта (редкая ветка, не горячий путь).

Отклонённые альтернативы: **A** (буфер до готовности — нужен сигнал+drain+таймауты, дорого);
**C** (полностью полагаться на сверку — fill теряется до сверки, шум в логах остаётся);
**D** (очередь на restore — дублирует существующий `converge`, задержка та же).

### 2.5 Интеграция с кодом (баг №3)

- `internal/trading_robot/position/order_apply.go` — `ApplyOrderState` (`:176-183`), ветка `!known`:
  вместо голого `ignored: unknown robot` → `GetPositionByID(ctx, positionID)`; если позиция найдена
  и `p.RobotID != nil && *p.RobotID == robotID` → `Segment(robotID)` (вернёт существующий сегмент)
  и `applyOrderState`; иначе — прежний `ignored` (AC-EDGE-STREAM.1).
- `internal/trading_robot/position/book.go` — `Segment` без изменений (идемпотентен, `:79-88`).
- Ошибка чтения `GetPositionByID` — возвращается как ошибка приложения (не ignore): корректная
  атрибуция раннего события не тихо теряется при сбое БД.

### 2.6 Тесты (баг №3)

- `TestApplyOrderState_UnknownRobotCreatesSegmentForRealPosition` — метка парсится, сегмента нет,
  позиция в БД существует с `RobotID == robotID` → сегмент создан, событие применено монотонно.
- `TestApplyOrderState_UnknownRobotIgnoredForMissingPosition` — позиции в БД нет → прежний `ignored`,
  сегмент НЕ создан (защита от мусорных меток сохранена).
- `TestApplyOrderState_UnknownRobotIgnoredForForeignRobot` — позиция есть, но `RobotID != robotID`
  → `ignored`, чужому роботу сегмент не плодится.
- `TestApplyOrderState_RaceSegmentPrecreatedByFacade` — сегмент уже создан фасадом → повторное
  применение через тот же сегмент не дублируется.

---

## 3. Баг №4 — периодический reconcile-спам `restore: open position kept held`

### 3.1 Симптом

В логе `logs2.txt:74-355` (период всего прогона, каждые ~30 c) — уровень **info**:

```
restore: open position kept held (no broker evidence of close)
  position_id=68a5d2a7...  status=open   (book_recovery.go:484)
```

Фоновая сверка-held каждые 30 c (Runner.converge → ReconcileSymbol) бесконечно подтверждает
`open`-позицию без брокерского следа закрытия — спам в логах, выполн. сверка каждый тик.

### 3.2 Путь возникновения

`converge` (`runner.go:285-302`, `defaultConvergeInterval`=30 c) → `ReconcileSymbol` →
`reconcileOpenClosing` (`book_recovery.go`) → позиция `open`, близ-заявки нет видимой →
`restoreKeptHeld` (`book_recovery.go:475-489`) → `restore: open position kept held` (log `:484`).
После сходимости (гейт `reconciled` снят) сверка всё равно вызывается каждым тиком → повторный
`info`-спам + лишний GetOrders каждые 30 c на каждый held-символ. (После фиксов №1–3 спам
`kept held` в основном уходит — позиции подтверждаются через открывающую заявку
`restoreOpenConfirmed` — но сверка продолжает тикать, и шум может лишь сменить текст.)

### 3.3 Решение (ЗАФИКСИРОВАНО, B + C; A отклонён)

Столкновение двух целей: `converge` остаётся постоянной страховкой от тихой рассинхронизации
(вариант A «уважать гейт и пропускать сведённые» отклонён — полностью отключает живую сверку до
ре-арма гейта, а вендорный авто-реконнект тихую потерю события не сигналит). Выбраны щадящие меры:

**B — логировать подтверждение только при изменении состояния.**
В `restoreKeptHeld` (`book_recovery.go:475-489`) и, для единообразия, в `restoreOpenConfirmed`/
`restoreOpenActiveWarn` (проверить их info-лог при реализации) — `info`-сообщение только при первом
подтверждении сессии / изменении статуса; на повторных подтверждениях того же состояния — без
`info` (debug или без лога). Убирает спам, сохраняя видимость реальных изменений.

**C — увеличить интервал и добавить джиттер.**
- `defaultConvergeInterval`: 30 c → **1 минута** (`runner.go:109`).
- Пер-роботный джиттер, чтобы 11 роботов не запускали сверку синхронно на одной границе
  (разносит нагрузку GetOrders; событие-спайк от множества роботов снимается).

`converge` при этом продолжает сверять каждый тик (страховка от тихой потери сохраняется),
но реже (1 мин) и тише (B). Принятие не эскалируется — сверка остаётся не-фатальной.

### 3.4 Интеграция с кодом (баг №4)

- `internal/trading_robot/position/book_recovery.go` — `restoreKeptHeld` (`:484`): `info`-сообщение
  «kept held» только при первом подтверждении сессии / изменении статуса; повторное подтверждение
  того же состояния — без `info` (debug/без лога).
- `internal/trading_robot/position/book_recovery.go` — `restoreOpenConfirmed`/`restoreOpenActiveWarn`:
  то же правило (проверить их текущий info-лог при реализации, чтобы шум не сменил текст после
  фикса бага №2).
- `internal/trading_robot/supervisor/runner.go:109` — `defaultConvergeInterval`: 30 c → **1 мин**.
- `internal/trading_robot/supervisor/runner.go` — `converge` (`:285-302`): пер-роботный джиттер
  начального тика (offset по `robotID`/индексу), чтобы 11 роботов не сверяли на одной границе.

### 3.5 Тесты (баг №4)

- **book_recovery:** лог «kept held» не повторяется на том же состоянии (spy-logger: один info на
  сессию, при изменении — снова).
- **runner:** `defaultConvergeInterval` = 1 мин применяется при `<=0`-дефолте (`TestConverge_DefaultInterval`).
- **runner:** джиттер старта даёт роботам различимые первые тики (`TestConverge_JitterOffsetsStart`).

---

## 4. Связь с t-43

- **t-43 (`bugfix-fix-closing`)** — баг №1 (`closing→failed` в сверке), fallback-восстановление по
  `position_id`, retry размещения, терминальная близ → эскалация.
- Баги №2 (корень атрибуции), №3, №4 — этот документ; частично смыкаются с §4.2 t-43 (fallback).

---

## 5. Не-скоуп / ограничения

- Каждый баг — отдельная итерация; объём решается при его разборе.
- После устранения бага №2 подтвердить на реальном прогоне отсутствие `size=0` на закрытии
  (связка openFilled → closeSize).
- Механика подтверждения филла (закрытие через стрим/GetOrders) не меняется.
