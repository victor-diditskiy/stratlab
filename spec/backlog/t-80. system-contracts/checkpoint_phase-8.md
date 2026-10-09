# Checkpoint phase-8 — ST-EVENTS

COMPLETE / APPROVED по ранее разрешённому полному плану. Task-8.1 / MIG-007 завершены на B.
Кандидат [event-delivery/r01](../../contracts/event-delivery/r01.md) описывает AsyncBus routing/FIFO,
error/lifecycle/Close и отдельную синхронную доставку сравнительного harness.

Основание: [status](status.md#st-events), [EV-EVENTS-001](evidence/events-20261009/validation.md).
Авторская статическая проверка PASS; runtime/race/DB/network NOT_RUN. Четыре GAP остаются RECORDED.
Первоначальное исключение sync harness исправлено после поиска в Git B; текст входа сохранён.

Результат находится в migration-worktree, нормативно не опубликован и не перенесён в основной checkout.
Актуальность B..T и ST-TRANSFER впереди. Следующий этап ST-ORDERS / task-9.1 / MIG-008.
