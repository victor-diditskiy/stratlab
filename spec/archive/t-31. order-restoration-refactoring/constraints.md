# Ограничения: Фикс фантомного перевода open|closing позиции в failed на рестарте (T-31)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/trading_robot/position/book_recovery.go` — переработать `reconcileOpenClosing`:
  - `open` без закрывающей/открывающей заявки сегодня → keep (`restoreKeptHeld`), НЕ phantom → AC-HAPPY.1;
  - `closing` без закрывающей/открывающей заявки сегодня → `failInconsistentClosing` (failed + ошибка) → AC-EDGE.1;
  - терминальная закрывающая заявка для `closing` → `failInconsistentClosing` (failed + ошибка) → AC-EDGE.2;
  - терминальная закрывающая заявка для `open` → сверка открывающей (шаг 2), статус не меняется → AC-EDGE.3;
  - сохранить закрывающая заявка `FILLED`→closed, закрывающая заявка `NEW/PARTIALLY`→closing, открывающую `FILLED`→open,
    открывающую `NEW/PARTIALLY`→held+Warn, открывающую терминальную сегодня→phantom → AC-HAPPY.2-5, AC-EDGE.4.
- ОБЯЗАН: `internal/trading_robot/position/*_test.go` (`book_recovery_closing_test.go`, при необходимости
  `book_test.go`, `helpers_test.go`) — новые/изменённые unit-тесты под новую семантику → AC-… (см. Тестирование).
- НЕ ДОЛЖЕН: менять подписи `ordersReader`, `positionStore`, `NewPositionBook`, `OrderPlacer`, DI-адаптер —
  фикс чисто в семантике восстановления, новые зависимости не вводятся.

### Компоненты
- ОБЯЗАН: `restoreKeptHeld(ctx, p)` — `open` → `addOpen` (keep, held); `closing` → `MarkFailed("closing_inconsistent")`
  + `removeFromHeld` + возврат ошибки (эскалация) → AC-HAPPY.1, AC-EDGE.1.
- ОБЯЗАН: `failInconsistentClosing(ctx, p)` — общий хелпер: `MarkFailed("closing_inconsistent")`,
  `removeFromHeld`, возврат обёрнутой ошибки (`errors.Wrapf`/`errors.Errorf`, по code-style) →
  AC-EDGE.1, AC-EDGE.2, AC-ERR.2.
- ОБЯЗАН: читать актуальную позицию после перехода через существующий `readPosition` (источник истины из
  БД) — консистентно с `restoreOpenConfirmed`/`restoreCloseActive`.
- НЕ ДОЛЖЕН: инструментовать `applyCloseResult`/draft-путь (`remaining`, `tryRestoreFromLocalOrder`) —
  вне задачи.

### Тестирование
- ОБЯЗАН: unit на фейках пакета `position` (`fakePositions`/`fakeLocalOrders`/`fakeOrders`,
  `newTestBookFull`, `brokerOrderSide`/`brokerOrder`):
  - open + пустой дневной срез → остаётся open (held), не failed → AC-HAPPY.1;
  - closing + пустой дневной срез → MarkFailed + `RestorePositions` возвращает ошибку (контраст с open)
    → AC-EDGE.1;
  - closing + закрывающая заявка `REJECTED` сегодня → MarkFailed + ошибка → AC-EDGE.2;
  - open + закрывающая заявка `REJECTED` сегодня → остаётся open → AC-EDGE.3;
  - closing-рассинхрон + сбой `MarkFailed` (`fakePositions.failMarkFail`) → обёрнутая ошибка наверх
    → AC-ERR.2;
  - переписать `TestBook_RecoverOpen_PhantomWithoutOrders` (open без заявок теперь keep),
    `TestBook_RecoverForeignRobotIgnored` (ожидание с `failed` → `open`); поправить комментарий
    `TestBook_RestoreLoadsOpenIntoCanon` (`book_test.go:262-263`).
- ОБЯЗАН: сохранить/поддержать идемпотентность повторного `Restore` (addOpen dedupe) → AC-EDGE.5, AC-HAPPY.1.
- НЕ ДОЛЖЕН: добавлять БД-интеграционные тесты (`TEST_DATABASE_URL`) — схема/слой store не меняются;
  фейков достаточно.

## Область изменений
Создать: `internal/trading_robot/position/book_recovery_test.go`/новые тесты в
`book_recovery_closing_test.go` (единый файл тестов восстановления).
Изменить:
- `internal/trading_robot/position/book_recovery.go` — `reconcileOpenClosing`, новые `restoreKeptHeld`,
  `failInconsistentClosing`, обновление doc-комментариев `reconcileOpenClosing`/`RestorePositions`/
  `restorePhantomOpen`.
- `internal/trading_robot/position/book_recovery_closing_test.go` — обновление/добавление тестов.
- `internal/trading_robot/position/book_test.go` — комментарий `TestBook_RestoreLoadsOpenIntoCanon`.
- (при необходимости) `internal/trading_robot/position/helpers_test.go` — хелпер для позиции с `OpenOrderID`.
Не трогать:
- `shared.go`, `book.go`, `facade.go` — интерфейсы/жизненный цикл фасада вне изменения, семантика только в
  recovery-сегменте;
- `internal/di/*`, `order_management/*`, finam-клиент, `store/*` — никаких новых брокерских вызовов/API;
  Trades-интеграция отклонена.
