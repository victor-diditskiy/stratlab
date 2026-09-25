# Верификация: Персистентное закрытие и восстановление закрываемых позиций (t-27)

Дата: 2026-09-09
Статус: **ГОТОВО К РЕАЛИЗАЦИИ** (после устранения всех проблем доработок)

Проблемы, найденные при первой итерации, устранены в requirements/acceptance_criteria/constraints.
Ниже — хроника и как закрыты. Реализуемость подтверждена по фактическому коду.

## Хроника проблем и их устранение

### (был БЛОКЕР) AC-EDGE.2 противоречил требованию 12 / AC-EDGE.11 — УСТРАНЕНО
- Проблема: AC-EDGE.2 утверждал «open без близ-ордера → остаётся open», что противоречило требованию 12
  (сверка открывающего ордера, phantom-open → `MarkFailed(open_not_confirmed)`).
- Решение (приоритет — постановке/требованию 12): AC-EDGE.2 переписан — open-позиция без эффективного
  близ-ордера проходит сверку ОТКРЫВАЮЩЕГО ордера; статус определяется им (FILLED→open,
  ACTIVE→open+Warn, отсутствует/терминальный→failed phantom-open). Инвариант «без близ-ордера не
  ClosePosition» сохранён. Согласовано с AC-EDGE.11/12/13 и требованием 12.

### (была ВАЖНАЯ) Проставление close_order_id у уже-closing позиции — УТОЧНЕНО
- Проблема: `MarkClosing` на уже-в-целевом `closing` — идемпотентный no-op, `close_order_id` не проставит
  (position_store.go:275-277); механизм не был специфицирован.
- Решение: требование 11 п.2 дополнено явной операцией `SetCloseOrderID(ctx, id, closeOrderID)` —
  проставляет/сверяет `close_order_id` у уже-`closing` без новой аудит-записи, идемпотентно по
  уже-проставленному id, обновляет на более поздний активный близ-ордер по `TransactAt`.
  Добавлено в интерфейс `positionStore` (shared.go) и store-раздел constraints.

### (был МИНОР) AC-EDGE.6 onOpen-гейт не учитывал closing — УСТРАНЕНО
- Проблема: текущий гейт `onOpenSignal` проверяет `openOfLocked` (строго open) и `pendingPos`.
- Решение: constraints уточнены — гейт использует held-проверку (`open | closing | pending`), а не только
  `openOfLocked`; явно связан с требованием 9.

### (был МИНОР) AC-EDGE.16 last-day не имел точки правки — УСТРАНЕНО
- Проблема: неизвестно, где живёт last-day CRITICAL-стоп и как учитывать `closing`.
- Решение: найдено в коде (engine.go:267-287, `position != nil && hour > 10` → CRITICAL «HAS OPEN
  POSITION»); constraints добавлен engine-раздел — held-`closing` в last day трактуется как близ-идущая
  (корректный `sendBizStop`/stopped, без CRITICAL), стратегия не трогается; тест в engine_test.go.

## Чеклист

- ✓ Полнота: каждый AC имеет стратегию теста; ERR описаны (AC-ERR.1-4), EDGE явны (15 шт).
- ✓ Согласованность requirements↔AC: противоречие AC-EDGE.2 ↔ треб.12/AC-EDGE.11 устранено переписыванием
  AC-EDGE.2 под постановку; остальные HAPPY/EDGE/ERR согласованы.
- ✓ Согласованность AC↔constraints: constraints отражают все требования (MarkClosing/RevertClosing/
  SetCloseOrderID/ClosePosition-from-closing/выборка open+closing/MarkFailed-from-open; held-гейт
  onOpenSignal; engine last-day).
- ✓ Согласованность constraints↔skills: code-style (Go, pkg/errors, ctx-first, интерфейсы по месту —
  shared.go) и skeleton (store-паттерн `Store{db}`) соблюдаются.
- ✓ Реализуемость: ограничения конкретны и привязаны к коду (position_store.go:278 transition,
  onCloseSignal/applyCloseResult/GetPosition/onOpenSignal; book_recovery restore-шаблон + classifyOrder;
  engine.go:267-287). Нет циклических зависимостей; изменение не выходит за сервис (метрика held-closing
  отложена в t-26).
- ✓ Тестируемость: каждый AC → min-один тест; условия успеха/провала однозначны.
