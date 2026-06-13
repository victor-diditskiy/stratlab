# Stage Changelog: t-16 Save Deals

## Этапы

| # | Этап | Статус |
|---|------|--------|
| 1 | Proposal | completed |
| 2 | Requirements | completed |
| 3 | Acceptance Criteria | completed |
| 4 | Architect Constraints | completed |
| 5 | Verification | completed |
| 6 | Task List | completed (обновлён с enable_saving_deals и тестами) |
| 7 | Implementation | completed |
| 8 | Fixes & Updates | not_started |

## История

* 2026-05-20: Начат этап Proposal
* 2026-05-29: Завершён этап документации (Proposal, Requirements, Acceptance Criteria, Architect Constraints)
* 2026-05-29: Добавлено требование enable_saving_deals, убран status из Execution, упрощена логика сохранения
* 2026-05-29: Завершена реализация phase-4 (сохранение сделок во всех ТС)

## Реализация (Task List)

| Phase | Task | Статус |
|-------|------|--------|
| phase-1 | task-1.1 Миграция trading_system_executions | completed |
| phase-1 | task-1.2 Миграция deals | completed |
| phase-2 | task-2.1 Сущность Execution + тесты | completed |
| phase-2 | task-2.2 Сущность Deal + тесты (с FindBy) | completed |
| phase-3 | task-3.1 Добавить WithExecutionID | completed |
| phase-3 | task-3.2 Тест WithExecutionID | completed |
| phase-4 | task-4.1 MomentumTS сохранение сделок | completed |
| phase-4 | task-4.1-test MomentumTS тест сохранения | completed |
| phase-4 | task-4.2 DivFarmingTS сохранение сделок | completed |
| phase-4 | task-4.2-test DivFarmingTS тест сохранения | completed |
| phase-4 | task-4.3 SimpleTS сохранение сделок | completed |
| phase-4 | task-4.3-test SimpleTS тест сохранения | completed |
| phase-4 | task-4.4 FuturesSimpleTS сохранение сделок | completed |
| phase-4 | task-4.4-test FuturesSimpleTS тест сохранения | completed |

**Примечание:** Реализация phase-4 завершена. Все торговые системы (MomentumTS, DivFarmingTS, SimpleTS, FuturesSimpleTS) поддерживают сохранение сделок через saveDealsToStore метод. Тесты MomentumTS, SimpleTS, FuturesSimpleTS проходят. DivFarmingTS тесты падают из-за существующего бага в DividendFilter (не связано с t-16).

## Следующие шаги

* Phase 8: Fixes & Updates - исправить существующие баги в тестах (не обязательно для t-16)