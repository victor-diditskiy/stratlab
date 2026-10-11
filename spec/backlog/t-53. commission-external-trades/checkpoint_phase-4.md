# Checkpoint phase-4: Observability + DI (t-53)

## Итог 2026-10-12

Фаза COMPLETE / APPROVED; tasks 4.1/4.2 COMPLETE. Основание: ранее разрешённое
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

Итог фазы: РЕАЛИЗОВАНО, НЕ ЗАКРЫТО — phase-validations VAL-OBS/VAL-E2E NOT_RUN (средовый blocker: Bash/E2BIG; см. status.md).

Завершённые работы: task-4.1 (6 метрик trading_raw_* с bounded labels — broker IDs/generation_id в labels отсутствуют, доказано тестом label-схемы; QuarantineReport с реестром source passes — правка F-008 SPEC-004; деградация чтения не маскируется — CON-009; apply_unknown исход — REQ-016), task-4.2 (DI: 3 store'а в factory/container, buildRawIntakeStack, wireBook/wireTradeStream — провязка до старта трафика; валидатор фатален при пропуске store'ов). Детали — status.md, запись «(phase-4)».

Попутные дефекты, исправленные при верификации чтением: задвоенный tail-блок в raw_intake_test.go; маппинг content_conflict→conflict для метрики intake.

Открытые вопросы: после восстановления shell — `go build ./...`, `go test ./internal/monitoring/... ./internal/trading_robot/... ./internal/store/... ./internal/di/...` на test-БД, миграции, затем VAL-OBS/VAL-E2E и фаза APPROVED; далее 06 (final verification).
