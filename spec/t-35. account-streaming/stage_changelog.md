# Stage changelog: account-streaming — трекинг размера счёта (t-35)

Отслеживание прогресса по этапам флоу (`.claude/promts/task_flow.md`).

## Шаг 1. Определение текущего этапа
Статус: **В РАБОТЕ** (задача выбрана — t-35; работаем в главном чекауте).

## Шаг 2. Формирование документации
- [x] 00-proposal-to-requirements → `requirements.md`
- [x] 01-requirements-to-acceptance-criteria → `acceptance_criteria.md`
- [x] 02-architect-constraints → `constraints.md`

## Шаг 3. Верификация → `verification.md`
- [x] `verification.md` — ГОТОВО К РЕАЛИЗАЦИИ (0 блокеров; 3 важных: readiness-скоуп, единая сериализация payload,
  коллизия номеров миграций; 3 минорных)
- [x] Повторная независимая верификация (новая сессия) — пересобран verification.md; добавлены
  ВАЖНАЯ №1 (миграции 20260916 заняты: `add_finam_orders_exec_id` + более новые применены) и
  МИНОР №3 (гидрация lastState при потерянном снепшоте → риск дубль-события; использовать GetLatestSnapshot)

## Шаг 4. Построение плана → `plan.yaml`
- [x] `plan.yaml` — 7 фаз / 13 задач (миграции+сторы → домен/детектор → интерфейс/адаптер → провайдер → reducer → наблюдаемость → DI/жизненный цикл)

## Шаг 5. Реализация
Статус: ✅ ВЫПОЛНЕНО (7 фаз / 13 задач; чекпоинты checkpoint_phase-{1..7}.yaml)
- [x] phase-1 (Хранилище): ✅ task-1.1/1.2/1.3 + интеграционные тесты PASS (checkpoint_phase-1.yaml)
- [x] phase-2 (Домен: AccountState/детектор/AccountEvent): ✅ task-2.1/2.2 + юнит-тесты PASS (checkpoint_phase-2.yaml)
- [x] phase-3 (AccountStreaming + адаптер): ✅ task-3.1 + mock (checkpoint_phase-3.yaml)
- [x] phase-4 (AccountStreamProvider): ✅ task-4.1 + юнит-тесты PASS (checkpoint_phase-4.yaml)
- [x] phase-5 (Reducer): ✅ task-5.1 + юнит(fake store) + интеграция(reducer+store) PASS (checkpoint_phase-5.yaml)
- [x] phase-6 (метрики + readiness): ✅ task-6.1/6.2 + тесты PASS (checkpoint_phase-6.yaml)
- [x] phase-7 (DI + жизненный цикл): ✅ task-7.1/7.2 + build/tests PASS (checkpoint_phase-7.yaml)

## Шаг 6. Финальная верификация → `final-verification.md`
- [x] `final-verification.md` — ✅ ПРОЙДЕНА: все требования (17), AC (HAPPY 1-9/EDGE 1-7/ERR 1-5) и constraints
  покрыты кодом и тестами; все релевантные пакеты зелёные; предсуществующие падения store/events исправлены.
- [x] Повторная финальная верификация после доработок A/B/C: подтверждена по коду + тестами (-count=1) —
  все пакеты PASS, замечаний, требующих правок, нет.

## Шаг 7. Доработки → `fixes-and-updates.md`
- [x] `fixes-and-updates.md` — по итогам независимой сверки: A (поля активной ветки portfolio: трекинг по
  PriceTolerance) ✅, B (`ListEvents` применяет limit — пагинация) ✅, C (NUMERIC vs DECIMAL(20,6) —
  согласованное отклонение, задокументировано). Все пакеты t-35 — PASS.
