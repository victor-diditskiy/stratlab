# stage_changelog — t-42. bugfix-stream-closing-reconcile

Отслеживание прогресса по этапам (task_flow.md).

| Этап | Файл/шаг | Статус |
|---|---|---|
| 1. Определение этапа | выбрать задачу из spec/ | ✅ выбрана t-42 |
| 2.1 Формирование документации | `00-proposal-to-requirements.md` → requirements.md | ✅ готово |
| 2.2 | `01-requirements-to-acceptance-criteria.md` → acceptance_criteria.md | ✅ готово |
| 2.3 | `02-architect-constraints.md` → constraints.md | ✅ готово |
| 3. Верификация | `03-verification.md` | ✅ готово (REVIEW CLEAN) |
| 4. План | `04-task-list.md` → plan.yaml | ✅ готово (7 задач, 3 фазы) |
| 5. Реализация | `05-task-execution.md` | ✅ завершена (3 фазы, 7 задач) |
| 6. Финальная верификация | `06-final-verification.md` | ✅ готово (final-verification.md) |
| 7. Доработки | `07-fixes-and-updates.md` | ⏸️ остановлен: нет `fixes-and-updates.md` (по протоколу) |

## Закрытие задачи
**СТАТУС: ✅ ЗАКРЫТА (COMPLETE)** — баги №2 (атрибуция по двум ключам), №3 (сегмент по валидной метке),
№4 (подавление reconcile-спама + интервал/джиттер сверки) устранены; требования 1–12 и AC выполнены;
финальная верификация — чистая (`final-verification.md`). Баг №1 (`closing→failed`) ведётся отдельно в t-43.

Примечание: proposal.md заполнен — баги №2 (расхождение ключа OrderId/ExecId),
№3 (гонка старта unknown robot), №4 (reconcile-спам), решения зафиксированы (B+C для №4).

## Прогресс реализации (phase-1, баг №2) — ФАЗА ЗАВЕРШЕНА
- [x] **task-1.1** store: колонка `exec_id` + домен `FinamOrder.ExecID` + scan/insert.
- [x] **task-1.2** order_store: dual-key-матч + write-through + связка.
- [x] **task-1.3** события несут оба id (events.ExecID + convertOrderState + GetOrders-путь).
- [x] **task-1.4** executor.persistOrder: непустой order_id + exec_id.
Подробности и критерии фазы — `checkpoint_phase-1.yaml`.

## Прогресс реализации (phase-2, баг №3) — ФАЗА ЗАВЕРШЕНА
- [x] **task-2.1** order_apply.ApplyOrderState: ветка !known → подтверждение позиции по БД (сегмент по
  валидной метке, прежний ignored для чужой/отсутствующей, сбой БД → ошибка).
Подробности — `checkpoint_phase-2.yaml`.

## Прогресс реализации (phase-3, баг №4) — ФАЗА ЗАВЕРШЕНА
- [x] **task-3.1** book_recovery: info-подтверждение held только при изменении status/filled (confirmLast + fillBreakdown).
- [x] **task-3.2** runner: defaultConvergeInterval = 1 мин + детерминированный пер-роботный стартовый джиттер (fnv).
Подробности — `checkpoint_phase-3.yaml`.

## Итог реализации
Все 3 фазы (баги №2, №3, №4) решены: 3 checkpoint-файла созданы. Реализация завершена — переходим к этапу 6 (финальная верификация).
