# Checkpoint phase-1: Durable raw ledger (t-53)

## Итог 2026-10-12

Фаза COMPLETE / APPROVED; tasks 1.1/1.2 COMPLETE. Основание: ранее разрешённое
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

Итог фазы: РЕАЛИЗОВАНО, НЕ ЗАКРЫТО — validations NOT_RUN (средовый blocker: Bash/E2BIG недоступен с 2026-10-10; см. status.md «BLOCKER этапа 05»).

Завершённые работы: task-1.1 (миграции finam_raw_trades + finam_raw_source_passes + guard-триггер immutable first_received_at; RawTradeStore с арбитражем IDENTITY-REQ-009 и CAS-переходами), task-1.2 (disposition/audit store, идемпотентность по (account, trade, disposition_key)). Список файлов и интерпретации исполнителя — status.md, запись «(phase-1)».

Проверки: VAL-STORE — NOT_RUN (требует go test на test-БД). Tasks 1.1/1.2 не COMPLETE до прогона.

Открытые вопросы: нет новых (средовый blocker описан в status.md). После восстановления shell: `make migrate-up` на test-БД + `go test ./internal/store/...`, затем задача COMPLETE и фаза APPROVED.
