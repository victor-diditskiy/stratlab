# Stage Changelog — t-43. bugfix-fix-closing

Лог этапов по flow `.claude/promts/task_flow.md`. Обновляется в начале/конце каждого этапа.

| Этап | Статус | Дата | Примечание |
|------|--------|------|-----------|
| Шаг 1. Определение этапа | COMPLETE | 2026-09-15 | Задача выбрана (t-43, перенос из t-42); текущий этап — документация |
| Шаг 2. Формирование документации | COMPLETE | 2026-09-15 | 2.1 requirements, 2.2 acceptance_criteria, 2.3 constraints — DONE |
| Шаг 3. Верификация | COMPLETE | 2026-09-15 | verification.md: ТРЕБУЕТ ДОРАБОТКИ → доработка докум. → ГОТОВО К РЕАЛИЗАЦИИ (0 блокеров/важных, 2 минорных в план) |
| Шаг 4. Построение плана | COMPLETE | 2026-09-15 | plan.yaml: 6 фаз, 14 задач (T-1…T-5 + сверка тестов) |
| Шаг 5. Реализация | COMPLETE | 2026-09-15 | 05-task-execution.md; 6 фаз × checkpoints_phase-*.yaml; тесты t-43 зелёные |
| Шаг 6. Финальная верификация | COMPLETE | 2026-09-15 | final-verification.md: все AC t-43 выполнены; 2 минорных замечания → Шаг 7 |
| Шаг 7. Правки и обновления | COMPLETE | 2026-09-15 | fixes-and-updates.md F.1 (backoff) + F.2 (снятие pending) DONE; checkpoint_phase-7 |

---
## Шаг 3 — верификация: итог
1-я верификация (вердикт: ТРЕБУЕТ ДОРАБОТКИ) нашла: 1 блокер (retry vs дедуп Executor по RequestID), 2 важных
(fail-ветка `applyCloseResult` → RevertClosing из open; гонка close-fill vs новый MarkClosing), 2 минорных.
**Доработано (2026-09-15)**: requirements/AC/constraints, verification.md → итог **ГОТОВО К РЕАЛИЗАЦИИ**.
Решения (зафиксированы в документации):
- **Блокер**: `Executor.PlaceRetry(ctx,req)` — размещение БЕЗ RequestID-дедупа; 1-я попытка `Place` (с дедупом), 2-я..N `PlaceRetry`;
  обычный `Place`/его дедуп не меняются; ripple на `supervisor.Executor` (провод) отмечен. AC-EDGE.6, ERR.1/7, тест `TestPlaceRetry_BypassesDedup`.
- **Важная-1**: `applyCloseResult` — только успех; fail-ветка (`RevertClosing`) удалена (после T-1 на отказе позиция `open`, RevertClosing из open invalid);
  терминальный отказ обрабатывает фасад (снять pending + эскалация + stay open). AC-ERR.7.
- **Важная-2**: гард в `applyCloseResult`(success) — `MarkClosing` только пока позиция `open`, иначе (уже `closed` стримом) снять pending + no-op. AC-EDGE-STREAM-CLOSE.
- **Минорные** (в план): склейка `byPos` (брокер+локальные заявки, единое представление/приоритет); карта правок тестов «closing до заявки».

---
## Примечания / открытые вопросы
- **t-43 — перенос задачи** из t-42 (подтверждено пользователем); proposal поправлен с t-42 на t-43.
- **Нестыковки requirements ↔ код (решены, согласовано)**:
  - retry-петля `Place` близ-ордера живёт в фасаде `onStrategySignal`, НЕ в `applyCloseResult`
    (книга не имеет `Place`; уточняет proposal §5). → T-1.3, T-3, Область изменений.
  - критерий «заявка не создана» для retry = `err != nil` ИЛИ `!Success && !Critical`;
    `!Success && Critical` — критическая эскалация (не retry). → T-3.3.
- **Параллельные правки proposal.md (2026-09-15 15:09) сверены с документацией:**
  - §4.2/§5: fallback-атрибуция — **приоритетно `GetOrdersByPositionID(p.ID)`** (по `position_id`,
    устойчив к расхождению OrderId/ExecId, t-42 баг №2); `GetOrderByID(order_id)` — только доп.
    признак. → синхронизировано: requirements T-2, AC-HAPPY.4/AC-EDGE.3, constraints.
  - §4.3/§5: retry в `applyCloseResult` и критерий «Place вернул ошибку» остались в proposal как есть —
    но по согласованию документация уточняет их (retry в фасаде; критерий через `Critical`).
    Документация остаётся авторитетной (артефакты же описывают итог).
- Зафиксировано на этап AC/плана (не блокеры requirements): защита от пустого `res.OrderID` при
  успехе `MarkClosing`; метрика/лог числа retry-попыток.
