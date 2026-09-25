# T-31: Фикс фантомного перевода open|closing позиции в failed на рестарте

## Контекст

`RestorePositions` (`internal/trading_robot/position/book_recovery.go:87`) восстанавливает на старте
позиции робота, сверяясь с брокером через `ordersReader.GetOrders(accountID)` → `OrdersService.GetOrders`,
который брокер отдаёт **только за текущий день**.

Для `open|closing` позиции `reconcileOpenClosing` (`book_recovery.go:189`) при отсутствии сегодняшних
заявок делает `restorePhantomOpen` → `MarkFailed("open_not_confirmed")`.

**Наблюдаемый баг:** позиция открыта вчера (`OpenOrderID` сохранён в БД), во время вчерашней сессии всё
было нормально. На рестарте её заявка старше сегодня и легитимно отсутствует в дневном `GetOrders` →
`reconcileOpenClosing` не находит ни закрывающей, ни открывающей заявки → фантомно переводит позицию в `failed`.

**Корень:** логика трактует «в дневном срезе заявки нет» как признак phantom-open. Но `open` — это уже
подтверждённая истина в БД (выполнен `MarkOpen`, сохранён `OpenOrderID`); на рестарте брокер не обязан
«заново подтверждать» открытие. Отсутствие сегодняшней заявки ≠ доказательство того, что позиции не было.

**Правильная семантика:** для сохранённой `open|closing` позиции брокерская сверка нужна только чтобы
поймать закрытие или явный отказ, а не чтобы заново подтвердить открытие:

- есть сегодняшняя закрывающая заявка `FILLED` → закрыть (`closed`);
- есть сегодняшняя закрывающая заявка `NEW/PARTIALLY` → довериться активной закрывающей заявке (`closing`);
- есть сегодняшняя закрывающая заявка **терминальная** (REJECTED/CANCELED):
  - для `open` → не несёт изменений (позиция открыта; это неудачная попытка закрытия, рантайм уже
    перевёл бы её обратно в open) → сверка открывающей (шаг 2);
  - для `closing` → закрывающая заявка не довела до `closed`/`active-trusted` → **MarkFailed + критическая эскалация**
    (решение заказчика; не ревертим и не оставляем робота в тупике по символу);
- есть сегодняшняя открывающая `FILLED` → подтверждена (`open`), для `closing` → `RevertClosing`;
- есть сегодняшняя открывающая `NEW/PARTIALLY` → консервативно остаться held + Warn;
- есть сегодняшняя открывающая **терминальная** (REJECTED/CANCELED) → повод для phantom (позиция
  создана сегодня и её заявка видна) → `failed`;
- **нет** открывающей заявки в сегодняшнем срезе для **`open`** позиции (заявка просто старше дня) →
  не признак phantom → довериться персист-состоянию → позиция остаётся `open` (held). НЕ доводится до
  `failed`. **Это и есть фикс.** Это ключевое отличие от старого поведения (см. AC-изменение ниже).
- **нет** ни закрывающей, ни открывающей заявки для **`closing`** позиции → это НЕ «доверие»: `closing` —
  transient, требующий размещённой закрывающей заявки; его отсутствие при невидимой открывающей = рассинхрон
  состояния (крэш-окно между `MarkClosing` и размещением закрывающей заявки, либо закрывающая заявка вчера, который мы не
  проверить). Решение заказчика: **отметить позицию `failed` и экскалировать** (критично, робот
  останавливается) — не ревертить и не оставлять в тупике.

Старый случай «нет заявок → phantom» (`book_recovery.go:213-215`) убирается.

**Решение принято:** фикс без Trades-интеграции и без новых брокерских зависимостей. Она решала
проблему, которой после фикса не существует: внешнее закрытие за сегодня по-прежнему ловится дневным
`GetOrders`, а долгоживущая позиция больше не доводится до `failed`.

## Сравнение с t-27

T-31 — это смысловая поправка к алгоритму восстановления, введённому t-27 (персистентное закрытие).
Она исправляет ошибочную трактовку t-27 «открывающей заявки в дневном срезе нет вовсе → phantom-open»
(для `open`, открытой в прошлые дни, заявка легитимно старше текущего дня и не видна дневному `GetOrders`)
и ужесточает линию `closing` (незавершённая закрывающая заявка → не revert, а `failed` + критическая эскалация).

| Ситуация в дневном срезе `GetOrders` | T-27 | T-31 |
|---|---|---|
| закрывающая заявка `FILLED` | → `closed` | → `closed` (без изменений) |
| закрывающая заявка `NEW/PARTIALLY` | → `closing`, доверие, без повторного размещения | → `closing` (без изменений) |
| закрывающая заявка терминальная + `open` | → сверка открывающей (статус не меняется) | → сверка открывающей / keep (без изменений) |
| закрывающая заявка терминальная + `closing` | → сверка открывающей (подразумевался revert/keep) | **`failed` + критическая эскалация** (новое, ужесточение) |
| открывающая `FILLED`, без эффективной закрывающей заявки | → `open` (`closing` → `RevertClosing`) | без изменений |
| открывающая `NEW/PARTIALLY` | → held + Warn | без изменений |
| открывающая терминальная (видна сегодня) | → phantom `failed` | phantom `failed` (сохранено) |
| **открывающей нет вовсе + `open`** | → **phantom `failed`** (БАГ) | **keep, остаётся `open`** (фикс) |
| **открывающей нет вовсе + `closing`** | → phantom `failed` | **`failed` + эскалация** (`closing_inconsistent`) |

От t-27 без изменений наследуются: структура `reconcileOpenClosing` (шаг 1 — закрывающая заявка, шаг 2 — открывающая),
хелперы `restoreCloseClosed`/`restoreCloseActive`/`restoreOpenConfirmed`/`restoreOpenActiveWarn`,
draft-путь (`remaining`, `tryRestoreFromLocalOrder`), границы «без Trades / без CancelOrder / без поллера /
без повторного размещения», идемпотентность `addOpen` по `positionID`, набор фейков для тестов.

## Изменения

### 1. `internal/trading_robot/position/book_recovery.go`

В `reconcileOpenClosing` (`:189-216`) два изменения:

**(a) Финальный fall-through** («открывающей заявки нет вовсе → phantom-open», `:213-215`) заменить на
вызов нового `s.restoreKeptHeld(ctx, p)`.

Ветка «открывающая найдена и терминальная → `restorePhantomOpen`» (`:210-211`) **остаётся** (это
легитимный дневной явный отказ для same-day позиции).

**(b) Терминальная закрывающая заявка** (шаг 1, `default` на `:198-199`), решение заказчика: для `closing`-статуса
**close не довёл до `closed`/`active-trusted` → MarkFailed + критическая эскалация** (робот
останавливается, состояние транспарантно для оператора; на следующем авторестарте позиция уже `failed` и
не блокирует восстановление остальных). Для `open`-статуса отказ закрывающей заявки не меняет сути: позиция открыта, а
терминальная закрывающая заявка — это просто неудачная попытка закрытия (рантайм уже сделал `RevertClosing`) → переходим
к шагу (2) / keep. Единый хелпер `failInconsistentClosing` используется и здесь, и в `restoreKeptHeld`:

```go
if closeOrder, ok := lastMatchingOrder(byPos[p.ID], opposite(p.Side)); ok {
    switch classifyOrder(closeOrder.Status) {
    case brokerFilled:
        return s.restoreCloseClosed(ctx, p, closeOrder)
    case brokerActive:
        return s.restoreCloseActive(ctx, p, closeOrder)
    default:
        // терминальная-неисполненная закрывающая заявка.
        if p.Status == store.PositionStatusClosing {
            return s.failInconsistentClosing(ctx, p) // closing: failed + критическая эскалация
        }
        // open: терминальная закрывающая заявка — отказ закрытия, позиция остаётся open → шаг (2).
    }
}
```

Новый `failInconsistentClosing(ctx, p)`: `MarkFailed(id, "closing_inconsistent")`, удаляет из held
(`removeFromHeld`), возвращает **ошибку** → `RestorePositions` вернёт её, фасад `escalate(true)` —
критическая остановка робота (AC-ERR.3). Не ревертим и не оставляем в тупике.

Добавить новый метод `restoreKeptHeld` (по образцу `restoreOpenActiveWarn`/`restoreCloseActive`
`:293,250`):

```go
// restoreKeptHeld — открывающей заявки в сегодняшнем срезе НЕТ (заявка старше текущего дня и не видна
// дневному GetOrders), закрывающей заявки тоже нет (к этому моменту ветка закрывающей заявки уже отработана на шаге 1:
// терминальная закрывающая заявка для closing → failInconsistentClosing, для open → сверка открывающей/keep).
// Поведение зависит от статуса:
//   - open   → доверяем персист-состоянию (позиция открыта), остаёмся held; НЕ переводим в failed
//     (это и есть фикс бага «вчерашняя open → failed»);
//   - closing → рассинхрон (closing требует размещённой закрывающей заявки, а его и открывающей не видно):
//     MarkFailed + возврат критической ошибки → выше по цепочке RestorePositions вернёт её, фасад
//     эскалирует критически (AC-ERR.3) и робот останавливается. Не ревертим и не оставляем в тупике.
func (s *bookSegment) restoreKeptHeld(ctx context.Context, p *store.FinamPosition) error {
    restored, err := s.readPosition(ctx, p.ID)
    if err != nil {
        return err
    }
    if restored.Status == store.PositionStatusClosing {
        if err := s.book.positions.MarkFailed(ctx, p.ID, "closing_without_evidence"); err != nil {
            return errors.Wrapf(err, "failed to mark inconsistent closing position %s failed", p.ID)
        }
        s.removeFromHeld(p.ID)
        return errors.Errorf("inconsistent closing position %s: no close order today", p.ID)
    }
    s.addOpen(restored)
    s.book.logger.Info("restore: open position kept held (no broker evidence of close)",
        zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
        zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
        zap.String("status", restored.Status))
    return nil
}
```

`addOpen` уже идемпотентен по `positionID` (AC-EDGE.4) — повторный `Restore` не задваивает.

Обновить doc-комментарий `reconcileOpenClosing` (`:180-188`) и `RestorePositions` (`:82-86`): снять
формулировку «отсутствует/терминальный → phantom-open» — теперь phantom только при видимой терминальной
открывающей; отсутствие заявки → доверие персист-состоянию; терминальная закрывающая заявка → revert к open.

Дочистить устаревшие комментарии (консистентность): `restorePhantomOpen` (`:310-313`) — заменить
«открывающего подтверждения нет (отсутствует или терминальный-неисполненный)» на «открывающая заявка
видна и терминальна»; в `book_test.go:262-263` заголовок/комментарий `TestBook_RestoreLoadsOpenIntoCanon`
(«без подтверждения была бы откачена как phantom-open» — уже неверно, там открывающая FILLED →
`restoreOpenConfirmed`).

### 2. Тесты `internal/trading_robot/position/`

Семантика тестов меняется под фикс. Затронуты:

- **`book_recovery_closing_test.go`**:
  - `TestBook_RecoverOpen_PhantomWithoutOrders` (`:97`) — переименовать/переписать в «open без дневных
    заявок → остаётся open (held), НЕ failed» (фикс бага). Ожидание: `stored.Status == open`,
    `GetPosition != nil`.
  - `TestBook_RecoverForeignRobotIgnored` (`:142`) — ожидание меняется с `failed` на `open` (чужая закрывающая заявка
    игнорируется, нашей открывающей нет → доверие, held). Уточнить комментарий (AC-EDGE.8 остаётся:
    чужой робот не влияет).
  - Добавить регресс-тест на сам баг: `open`-позиция с заполненным `OpenOrderID` (например
    `newPositionsWith("pos-c", open, "BUY")` + выставленный `OpenOrderID`), у фейка `fakeOrders` пусто
    (заявки вчерашние, не в дневном срезе) → ожидание: позиция остаётся `open`, held, никакого
    `MarkFailed`.
  - Добавить регресс на терминальная закрывающая заявка для `closing`: закрывающая заявка сегодня `REJECTED` (видим) → ожидание:
    `MarkFailed` + `RestorePositions` возвращает ошибку (эскалация). Открывающая при этом не важна — для
    `closing` терминальная закрывающая заявка сразу трактуется как рассинхрон.
  - Добавить регресс на «нет закрывающей заявки» для `closing`: закрывающая заявка и открывающая сегодня не видны →
    `MarkFailed` + ошибка (эскалация). А для `open` тот же пустой дневной срез → `open` остаётся open
    (соответствует фиксу).
  - Существующий `TestBook_RecoverClosing_NoCloseOpenFilled_RevertToOpen` (closing без эффективной закрывающей заявки,
    открывающая FILLED → revert) остаётся как есть — затрагивается косвенно, но ветка не меняется.
- **`helpers_test.go`**: при необходимости — хелпер, ставящий `OpenOrderID` у позиции (сейчас
  `newPositionsWith` не заполняет его). Минимально: в регресс-тесте заполнить поле напрямую.

## Вне изменений (сознательно)

- Логика восстановления `draft` (`remaining`, `:152-176` и `tryRestoreFromLocalOrder`) — не трогаем:
  draft = неподтверждённое намерение, «нет подтверждения → rollback» там корректно.
- Интерфейсы/DI/моки (`ordersReader`, `brokerOrderReader`, `NewPositionBook`, finam-client) — не меняем:
  фикс чисто в семантике `reconcileOpenClosing`, новых источников данных не добавляем.

## Верификация

- `go test ./internal/trading_robot/position/...` — зелёные, включая обновлённые/новые recovery-тесты.
- Прогнать весь пакет `position` и смежные (`go build ./...`) — компиляция без изменений API.
- (Логика) Сценарий бага: `open`-позиция с `OpenOrderID` от вчера, `GetOrders` сегодня пуст → на
  рестарте позиция остаётся `open`, а не `failed`.
