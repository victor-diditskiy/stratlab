# Финальная верификация: T-31 — Фикс фантомного перевода open|closing позиции в failed на рестарте

Статус: **ПРОЙДЕНО**. Проблем: 0 блокеров, 0 важных, 0 минорных.

Затронутые файлы (реализация):
- `internal/trading_robot/position/book_recovery.go` — фикс семантики восстановления;
- `internal/trading_robot/position/book_recovery_closing_test.go` — обновлённые/новые recovery-тесты;
- `internal/trading_robot/position/book_test.go` — комментарий `TestBook_RestoreLoadsOpenIntoCanon`;
- `internal/trading_robot/position/helpers_test.go` — без изменений (OpenOrderID проставлен напрямую в тестах).

Спецификация: токены "близ" везде заменены на "закрывающая заявка"; `fixes-and-updates.md` отсутствует → задач доработок 0.

## 1. Соответствие proposal.md

| Пункт proposal | Реализация | Статус |
|---|---|---|
| `reconcileOpenClosing` близ-default: closing → `failInconsistentClosing`; open → сверка открывающей (шаг 2) | `book_recovery.go` близ-default + `if p.Status == closing` | ✅ |
| Финальный fall-through заменён на `restoreKeptHeld` (вместо phantom-open) | `book_recovery.go` финальный `return s.restoreKeptHeld(ctx, p)` | ✅ |
| `restoreKeptHeld`: open → keep held; closing → failed + ошибка (рассинхрон) | новый метод; closing делегирует `failInconsistentClosing` | ✅ |
| `failInconsistentClosing`: `MarkFailed("closing_inconsistent")` + `removeFromHeld` + ошибка | новый метод | ✅ |
| Doc-комментарии `reconcileOpenClosing`/`RestorePositions`/`restorePhantomOpen` обновлены | обновлены (phantom — только при видимой терминальной открывающей) | ✅ |
| Ветка «открывающая терминальная сегодня → phantom» остаётся | `restorePhantomOpen` сохранён | ✅ |

## 2. Соответствие requirements.md (требования 1–9)

| Треб. | Изложение | Статус |
|---|---|---|
| 1 | open без сегодняшних заявок → НЕ phantom, остаётся open (held), не failed | `restoreKeptHeld` | ✅ |
| 2 | closing без сегодняшних заявок → `MarkFailed` + возврат критической ошибки | `restoreKeptHeld`→`failInconsistentClosing` | ✅ |
| 3 | closing + видимый терминальный близ → `MarkFailed` + критическая ошибка | близ-default → `failInconsistentClosing` | ✅ |
| 4 | open + видимый терминальный близ → статус не меняется → сверка открывающей | близ-default, open → шаг (2) | ✅ |
| 5 | терминальная открывающая видима сегодня → phantom `failed` | `restorePhantomOpen` (сохранено) | ✅ |
| 6 | Сохраняются: близ FILLED→closed, близ NEW/PARTIALLY→closing, открывающая FILLED→open (`closing`→`RevertClosing`), открывающая NEW/PARTIALLY→held+Warn, draft-путь | без изменений | ✅ |
| 7 | Без Trades/новых зависимостей, без изменения API/интерфейсов/схемы | только `book_recovery.go` + тесты | ✅ |
| 8 | Сбой `GetOrders` при open\|closing → критическая ошибка | сохранено (AC-ERR.1, retry t-30) | ✅ |
| 9 | Повторный Restore идемпотентен (`addOpen` dedupe) | сохранено (`TestBook_RestoreTwice_Idempotent`) | ✅ |

## 3. Критерии приёмки (acceptance_criteria.md)

| AC | Формулировка | Тест | Статус |
|---|---|---|---|
| HAPPY.1 | open без дневных заявок → остаётся open (held), не failed (фикс) | `TestBook_RecoverOpen_KeptHeldWhenNoTodayOrders`, `TestBook_RecoverOpen_YesterdayOpenKeptHeld` | ✅ |
| HAPPY.2 | близ FILLED → closed | `TestBook_RecoverClosing_FilledCloseToClosed` | ✅ |
| HAPPY.3 | активный близ → closing (trust), без повторного размещения | `TestBook_RecoverClosing_ActiveCloseTrusted`, `TestBook_RecoverOpen_ActiveCloseBringsToClosing` | ✅ |
| HAPPY.4 | открывающая FILLED → open (`closing`→`RevertClosing`), CloseOrderID очищен | `TestBook_RecoverClosing_NoCloseOpenFilled_RevertToOpen`, `TestBook_RestoreLoadsOpenIntoCanon` | ✅ |
| HAPPY.5 | активная открывающая → held + Warn | `TestBook_RecoverOpen_ActiveOpenOrderKeptWarn` | ✅ |
| EDGE.1 | closing без свидетельств → failed + эскалация (контраст с open) | `TestBook_RecoverClosing_NoEvidenceFails` | ✅ |
| EDGE.2 | closing + терминальный близ → failed + эскалация | `TestBook_RecoverClosing_TerminalCloseFails` | ✅ |
| EDGE.3 | open + терминальный близ → статус не меняется | `TestBook_RecoverOpen_TerminalCloseKeepsOpen` | ✅ |
| EDGE.4 | терминальная открывающая сегодня → phantom failed | `TestBook_RecoverOpen_TerminalOpenPhantom` | ✅ |
| EDGE.5 | повторный Restore идемпотентен | `TestBook_RestoreTwice_Idempotent` | ✅ |
| EDGE.6 | side-сверка и фильтр робота | `TestBook_RecoverCloseDirectionMismatch`, `TestBook_RecoverForeignRobotIgnored` | ✅ |
| EDGE.7 | draft без подтверждения → rollback (сохраняется) | draft-путь не изменялся | ✅ |
| ERR.1 | сбой GetOrders при open\|closing → критическая ошибка | `TestBook_RecoverGetOrdersErrorCritical` | ✅ |
| ERR.2 | сбой MarkFailed при closing-рассинхроне → ошибка наверх | `TestBook_RecoverClosing_InconsistentFailMarkedError` | ✅ |
| ERR.3 | сбой персиста draft → ошибка наверх | draft-путь не изменялся | ✅ |

## 4. Соответствие constraints.md

| Ограничение | Статус |
|---|---|
| `reconcileOpenClosing`: open пустой срез → keep (`restoreKeptHeld`); closing пустой/терминальный близ → `failInconsistentClosing`; open терминальный близ → шаг 2 | ✅ |
| `restoreKeptHeld`/`failInconsistentClosing` — `MarkFailed("closing_inconsistent")` + `removeFromHeld` + обёрнутая ошибка | ✅ |
| Читать актуальную позицию через `readPosition` | ✅ (`restoreKeptHeld`) |
| НЕ инструментировать `applyCloseResult`/draft-путь | ✅ вне изменений |
| Unit на фейках (`fakePositions`/`fakeLocalOrders`/`fakeOrders`, `newTestBookFull`, `brokerOrderSide`) без БД | ✅ |
| Не менять подписи `ordersReader`/`positionStore`/`NewPositionBook`/DI | ✅ |
| Не добавлять БД-интеграционные тесты | ✅ |

## 5. Сборка и тесты

- `go build ./internal/trading_robot/...` — OK (exit=0).
- `go test ./internal/trading_robot/position/...` — ok.
- `go test ./internal/trading_robot/...` — ok (все подпакеты, включая `supervisor`).
- `go build ./...` — ошибки ТОЛЬКО в несвязанных пакетах (`cmd/app/feature_importance`, `cmd/app/trading_system/fund_index`, `cmd/strategy_comparison_tests`, `cmd/trading_robot_deprecated`, `internal/trading_system`, `internal/trengin`) — пред-существующие поломки ветки, вне области t-31.

## 6. Связанные файлы

- `proposal.md` — добавлена «Таблица сравнения с t-27»; термин "близ" → "закрывающая заявка".
- `book_recovery_closing_test.go` — переписаны 2 теста + добавлены 6 новых регресс/edge (HAPPY.1, EDGE.1-4, ERR.2).
- `book_test.go` — комментарий `TestBook_RestoreLoadsOpenIntoCanon` приведён в соответствие.
- `checkpoint_phase-1.yaml` / `checkpoint_phase-2.yaml` — созданы.
