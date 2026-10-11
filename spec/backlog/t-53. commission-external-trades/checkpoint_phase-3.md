# Checkpoint phase-3: Attribution, late resolver, external disposition (t-53)

## Итог 2026-10-12

Фаза COMPLETE / APPROVED; tasks 3.1/3.2/3.3 COMPLETE. Основание: ранее разрешённое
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

Итог фазы: РЕАЛИЗОВАНО, НЕ ЗАКРЫТО — phase-validations VAL-RESOLVER/VAL-EXT NOT_RUN (средовый blocker: Bash/E2BIG; см. status.md).

Завершённые работы: task-3.1 (статус-машина ValidateRawAttributionTransition + история переходов, миграция 20261010000003, CAS+INSERT атомарно), task-3.2 (LateResolver: переиспользование evidence-lookup через PositionBook.ResolveAttributionEvidence, CAS-гейт — только победитель запускает T-34 apply, проигравший сверяет CompatKey истории; REQ-015; placement_unknown без T-69 остаётся unresolved), task-3.3 (ExternalDispositionService: идемпотентность, конфликт без замены, external поверх attributed → conflict). Детали — status.md, запись «(phase-3)».

Осознанные границы: окно «победитель упал до apply» — REQ-007/CON-002 (T-79); разрешение conflict — терминально до отдельного решения (вне scope T-53).

Открытые вопросы: после восстановления shell — `go test ./internal/trading_robot/... ./internal/store/...`, затем VAL-RESOLVER/VAL-EXT и фаза APPROVED.
