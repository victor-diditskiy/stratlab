# Checkpoint phase-2: Raw intake + generation/provenance (t-53)

## Итог 2026-10-12

Фаза COMPLETE / APPROVED; tasks 2.1/2.2 COMPLETE. Основание: ранее разрешённое
выполнение и итоговые EXEC-026…028, матрица AC/CON/validation в [status](status.md).
[Финальная проверка](final-verification.md): ГОТОВО К ПРИЁМКЕ, открытых findings нет.
Код и spec интегрированы в локальный master (`32f547d..019c5d4`), без rollout.

## История checkpoint (заменена итогом выше)

Актуально 2026-10-11: фаза ещё **не COMPLETE**. Целевые runtime проверки выполнены;
текущее evidence и недостающие oracle — [status.md](status.md), разделы «Проверки текущей
реализации» и «Матрица плана». E2BIG/NOT_RUN ниже — исторический срез перенесённого WIP.


> Исторический checkpoint WIP основного checkout. Код перенесён 2026-10-11;
> findings и новая raw-дельта — proposal_review.md и актуальная шапка status.md.
> Проверки не запускались; checkpoint не подтверждает новые REQ r7 / AC r5 / CON r7.

Итог фазы: РЕАЛИЗОВАНО, НЕ ЗАКРЫТО — phase-validations VAL-INTAKE/VAL-PROV NOT_RUN (средовый blocker: Bash/E2BIG; см. status.md).

Завершённые работы: task-2.1 (пакет internal/trading_robot/raw_intake: durable intake до атрибуции в live handler и catch-up, per-fact error isolation только для raw-пути; CON-003/CON-006 сохранены — точки завершения T-34 дословно), task-2.2 (Coordinator: per-pass generation uuid, durable реестр passes, идемпотентный Finish, деградация при отказе записи, LivePassKeeper, legacy policy REQ-020). Врезки и интерпретации — status.md, запись «(phase-2)».

Спот-проверка чтением reconcileFromTrades выполнена (врезка корректна). Тесты (raw_intake, order_stream, trade_recovery) написаны, не запускались.

Открытые вопросы: при непровязанном DI live-intake работает через ленивый CurrentOrBegin (durable intake не теряется, ротация live-pass подключится в task-4.2 — провязана). После восстановления shell: `go test ./internal/trading_robot/... ./internal/store/...` на test-БД, затем VAL-INTAKE/VAL-PROV и фаза APPROVED.
