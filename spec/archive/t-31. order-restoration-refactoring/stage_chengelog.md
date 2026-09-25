# T-31: Фикс фантомного перевода open|closing позиции в failed на рестарте — ченджлог этапов

Статусы этапов ведём по `.claude/promts/task_flow.md`. Остановка после каждого этапа до явного
подтверждения пользователя.

## Текущий этап

| # | Этап | Файл (правила) | Статус |
|---|------|----------------|--------|
| 1 | Определение текущей задачи | task_flow.md (шаг 1) | done |
| 2а | Proposal → Requirements | prompts/00-proposal-to-requirements.md | done |
| 2б | Requirements → Acceptance criteria | prompts/01-requirements-to-acceptance-criteria.md | done |
| 2в | Architect constraints | prompts/02-architect-constraints.md | done |
| 3 | Верификация | prompts/03-verification.md | pending |
| 4 | Task list (план) | prompts/04-task-list.md | pending |
| 5 | Реализация | prompts/05-task-execution.md | pending |
| 6 | Доработки | prompts/06-fixes-and-updates.md | pending |

## Лог

### 2026-09-10 — Шаг 1 завершён
- Задача: **T-31, фикс фантомного `open|closing` → `failed` на рестарте** (`spec/t-31. order-restoration-refactoring/`).
- Создан `stage_chengelog.md`.

### 2026-09-10 — Этап 2а (Proposal → Requirements) завершён
- `spec/t-31. order-restoration-refactoring/requirements.md` создан.
- Уточнения заказчика:
  - Q1 `closing` без видимой закрывающей заявки → `failed` + эскалация (не реверт, не «в тупике»).
  - Q2 `closing` с видимой терминальной закрывающей заявкой → тоже `failed` + эскалация.
- Proposal обновлён: `restoreKeptHeld` — `open` → keep; `closing` → `MarkFailed` + критическая ошибка;
  терминальная закрывающая заявка для `closing` → единый `failInconsistentClosing` (+ эскалация). Идея реверта к open снята.
- Итоговая оценка: `open`-баг фиксится (open больше не падает в failed); `closing`-рассинхроны транспарантно
  останавливают робота.

### 2026-09-10 — Этап 2б (Requirements → Acceptance criteria) завершён
- `spec/t-31. order-restoration-refactoring/acceptance_criteria.md` создан: формат КОГДА/ТОГДА/ДОЛЖЕН.
- Покрыты happy (AC-HAPPY.1–5), edge (AC-EDGE.1–7), errors (AC-ERR.1–3).
- Тесты — unit в пакете `position` на существующих фейках (fakePositions/fakeOrders/fakeLocalOrders).

### 2026-09-10 — Этап 2в (Architect constraints) завершён
- `spec/t-31. order-restoration-refactoring/constraints.md` создан (дельта к skills).
- Изменяются: `book_recovery.go` (reconcileOpenClosing + `restoreKeptHeld`/`failInconsistentClosing`) и тесты
  `book_recovery_closing_test.go`/`book_test.go`/`helpers_test.go`.
- Не трогаются: `shared.go`, `book.go`, `facade.go`, DI, order_management, finam, store; Trades — вне.
- Тесты — unit на фейках, без БД-интеграции.

### 2026-09-10 — Шаг 5 (Реализация): task-1.1 выполнен
- `book_recovery.go`: `reconcileOpenClosing` — близ-default: closing → `failInconsistentClosing`; open → шаг (2).
  Финальный fall-through заменён на `restoreKeptHeld` (open → keep, held; closing → failed + эскалация).
- Добавлены `restoreKeptHeld`/`failInconsistentClosing` (MarkFailed `closing_inconsistent`); обновлены
  doc-комментарии. `go build ./internal/trading_robot/...` OK.
- Промежуточно красные ровно 2 recovery-теста (ожидают failed, стало open) — переписываются в task-2.1.
- `checkpoint_phase-1.yaml` создан.

### 2026-09-10 — Шаг 5 (Реализация): phase-2 (task-2.1/2.2/2.3) выполнена
- `book_recovery_closing_test.go`: `TestBook_RecoverOpen_PhantomWithoutOrders` → `TestBook_RecoverOpen_KeptHeldWhenNoTodayOrders`
  (open без дневных заявок → open, held); `TestBook_RecoverForeignRobotIgnored` — failed → open.
- Добавлены регрессы: yesterday-open (OpenOrderID + пустой срез → open), closing + терминальная закрывающая
  (CANCELED) → failed + ошибка, closing без свидетельств → failed + ошибка, closing-рассинхрон + failMarkFail →
  обёрнутая ошибка (AC-ERR.2).
- `book_test.go`: комментарий `TestBook_RestoreLoadsOpenIntoCanon` обновлён.
- `go test ./internal/trading_robot/position/...` — ok; `go build ./internal/trading_robot/...` OK.
- `checkpoint_phase-2.yaml` создан.

### 2026-09-10 — Шаг 5 финализация + Шаг 6 (Финалная верификация)
- Добавлены дотесты покрытия AC-EDGE.3 (`TestBook_RecoverOpen_TerminalCloseKeepsOpen`) и AC-EDGE.4
  (`TestBook_RecoverOpen_TerminalOpenPhantom`) — закрывают требования constraints.
- `go test ./internal/trading_robot/...` (все подпакеты, включая supervisor) — ok.
- `final-verification.md` создан: соответствие proposal/requirements/AC/constraints ПРОЙДЕНО, 0 проблем.
- Полный `go build ./...` имеет ошибки только в несвязанных пакетах (`cmd/app/*`, `cmd/strategy_comparison_tests/*`,
  `cmd/trading_robot_deprecated`, `internal/trading_system/*`, `internal/trengin/*`) — пред-существующие, вне t-31.

### 2026-09-10 — Шаг 7 (Доработки) пропущен
- `spec/t-31. order-restoration-refactoring/fixes-and-updates.md` отсутствует → по `07-fixes-and-updates.md`
  («Если файла нет, то ОСТАНОВИТЬСЯ») этап не запускается. Флоу завершён.
