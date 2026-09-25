# Верификация: bugfix-fix-closing (t-43)

Статус: **ГОТОВО К РЕАЛИЗАЦИИ** (после доработки документации по итогам 1-й верификации)
Проблем: открытых — 0 блокеров, 0 важных, 2 минорных (закреплены в плане)

> Пересмотр 2026-09-15: блокер и 2 важных закрыты правками requirements/AC/constraints (см. «Закрытые проблемы» ниже).
> Минорные (склейка byPos, карта правок тестов) вынесены в этап плана, не блокируют реализацию.

Проверяющий: свежая сессия (в создании документации не участвовал).
Прочитано: requirements.md, acceptance_criteria.md, constraints.md, skills core/code-style, core/skeleton, а также фактический код
(position/*.go, store/order_store.go, store/position_store.go, executor/executor.go) для подтверждения реализуемости.

---

## Снятье (1-я верификация, доработано 2026-09-15)
Ниже — проблемы из 1-й верификации и как они закрыты в актуальной документации.

### БЛОКЕР (снят): retry подавлен дедупом Executor → решено через `PlaceRetry`
Docs: requirements T-3 (пп.1-6), AC-EDGE.6, AC-ERR.1/7, constraints (facade/executor/провод), tests (executor_test.go, facade_test.go).
Решение: добавить `Executor.PlaceRetry(ctx,req)` (размещение без RequestID-дедупа), 1-я попытка — `Place`, 2-я..N — `PlaceRetry`;
обычный `Place` и его дедуп сохранены (at-least-once-защита). Зафиксирован ripple на `supervisor.Executor` (runner_wiring.go).
Проверка: необходимость реального повторного вызова брокера покрыта `TestPlaceRetry_BypassesDedup` + `facade_test.go`.

### ВАЖНАЯ-1 (снята): fail-ветка `applyCloseResult` → удалена
Docs: requirements T-1.3/T-3.6, AC-ERR.7, constraints `applyCloseResult`.
Решение: `applyCloseResult` вызывается ТОЛЬКО на успехе; терминальный отказ обрабатывает фасад (снять pending + эскалация + stay open);
ветка `!res.Success` → `RevertClosing` удалена (после T-1 позиция на отказе `open`, `RevertClosing` допускает только `closing`);
`TestBook_ApplyCloseRevertsToOpenOnFailure` пересматривается.

### ВАЖНАЯ-2 (снята): гонка стрим-close-fill vs `MarkClosing` → гард
Docs: requirements T-1.3 + NOTE-гонка, AC-EDGE-STREAM-CLOSE, constraints `applyCloseResult`.
Решение: `MarkClosing` только пока позиция `open`; если стрим уже закрыл (`closed`) — снять pending, вернуть nil (no-op).
Покрытие: `TestClose_StreamClosedBeforeApply_MarkClosingSkipped`.

---

## Проблемы (открытые → в план, не блокируют реализацию)

### МИНОР: T-2 требует склейку двух «вселенных» заявок в `byPos`
Где: requirements T-2 / book_recovery.go RestorePositions step (e), byPos map[string][]BrokerOrder
Проблема: сейчас `byPos` строится ТОЛЬКО из брокерского `GetOrders` (`[]BrokerOrder`, ключ — comment-метка). T-2 добавляет локальный источник
(`GetOrdersByPositionID` → `[]*store.FinamOrder`). Это разные типы с разными полями (статус/объём/ключ). План должен задать, как локальные
заявки нормализуются/склеиваются в единый срез для `reconcileOpenClosing`/`reconcileOpening` (сторона из локальной записи; статус локальной
записи отстоит — сверка всё равно по брокерскому статусу? приоритет источников per-позиции). Реализуемо, но решение нужно зафиксировать.
Решение: определить представление единого «order view» и приоритет слияния (напр., локальные — как доп. кандидаты только при пустой
брокерской метке), с сохранением current поведения, когда comment корректен.

### МИНОР: порядок правок существующих тестов, завязанных на «closing до заявки»
Где: constraints «Тестирование» (последний пункт); book_closing_test.go, book_reconciled_test.go, order_apply_test.go
Проблема: уже отмечено в constraints (хорошо), но стоит явно перечислить, что именно ломается смена порядка: тесты, ожидающие `MarkClosing`
на сигнале, снапшот closing до размещения, и `TestBook_ApplyCloseRevertsToOpenOnFailure`. Это не блокер, но без явной карты правок
рискует растянуться на этапе реализации.
Решение: в плане (04-task-list) занести обновление затронутых тестов как отдельную задачу с явным списком.

---

## Чеклист

Полнота:
- ✓ Каждый AC (HAPPY 1-5, EDGE 1-6 + EDGE-STREAM-CLOSE, ERR 1-7) имеет хотя бы одну стратегию/имя теста.
- ✓ Все ERR описаны, EDGE явны (условия КОГДА/ТОГДА однозначны).
- ✓ Судьба fail-пути покрыта — AC-ERR.7 (fail-ветка `applyCloseResult` удалена, отказ обрабатывает фасад). [было ВАЖНАЯ-1]
- ✓ Гонка close-fill vs MarkClosing покрыта — AC-EDGE-STREAM-CLOSE. [было ВАЖНАЯ-2]
- ✓ Реальное повторное размещение покрыто — AC-EDGE.6 (`PlaceRetry` без дедупа). [было БЛОКЕР-1]

Согласованность:
- ✓ requirements ↔ AC (T-1↔HAPPY.1/2/EDGE-STREAM-CLOSE, T-2↔HAPPY.4/5+EDGE.3, T-3↔EDGE.4/6+ERR.1/2/6/7, T-4↔ERR.3/4, T-5↔ERR.5) согласованы.
- ✓ AC ↔ constraints (файлы/методы/константы `closePlaceMaxAttempts/Backoff`, `PlaceRetry`, запрет `MarkFailed` из closing, N=3) согласованы.
- ✓ constraints ↔ skills (code-style: sentinel+wrap, ctx первым; skeleton: файлы позиций; testing: фейки/моки/`-race`, store-интеграция) совместимы.
- ✓ Инвариант «выход из closing — только через RevertClosing», `closing→failed` запрещён — согласовано с position_store.go и AC-ERR.4/5.
- ✓ `applyCloseResult`: fail-ветка удалена (AC-ERR.7); гард от закрытой-стримом позиции (AC-EDGE-STREAM-CLOSE) — код↔документация сведены. [было ВАЖНАЯ-1/2]
- ✓ retry через `PlaceRetry` — сведено с дедупом Executor (AC-EDGE.6). [было БЛОКЕР-1]

Реализуемость:
- ✓ Все целевые функции/константы существуют и находятся в заявленных файлах (`onCloseSignal`, `applyCloseResult`, `onStrategySignal`,
  `applyCloseRejected`, `RestorePositions`/`reconcileOpenClosing`/`reconcileOpening`/`byPos`, `restoreOrdersBackoff`, `GetOrdersByPositionID`,
  `GetOrderByID`, `MarkClosing`, `RevertClosing`, `MarkFailed`, `ClosePosition`, `failInconsistentClosing`).
- ✓ Область изменений внутри сервиса; зависимости от других сервисов нет; циклических зависимостей между файлами нет.
- ✓ Ограничения конкретны (константы, критерий «заявка не создана», backoff, уважение `ctx.Done()`).
- ✓ `PlaceRetry` + ripple на `supervisor.Executor` зафиксирован в constraints (провод). [было БЛОКЕР-1]
- ✓ Store-логика position_store.go не трогается; executor.go — только +`PlaceRetry` (source fallback сохранён).

Тестируемость:
- ✓ Каждый AC → названный тест (юнит на фейках/моках; store-интеграция за TEST_DATABASE_URL; `-race` для async — по skill testing).
- ✓ Условия успеха/провала однозначны (статусы open/closing/closed, N попыток, критерий отката).
- ✓ Недостающие ранее тесты добавлены: `TestPlaceRetry_BypassesDedup`, `TestClose_StreamClosedBeforeApply_MarkClosingSkipped`,
  затронутые тесты «closing до заявки» — отдельная задача правок (см. МИНОР ниже, уходит в план).

---

## Рекомендация
После доработки documentation (решения по блокеру и 2 важным зафиксированы в requirements/AC/constraints и проверены
против кода) — статус **ГОТОВО К РЕАЛИЗАЦИИ**. Оставшиеся 2 минорных (склейка byPos, карта правок тестов) вынести в этап
плана 04-task-list как отдельные задачи, не блокирующие переход к планированию.
