# Checkpoint phase-1 — SL-85

Дата: 2026-11-05. Итог фазы: COMPLETE / APPROVED.
Основание approval — ранее одобренный план и поручение продолжить; нового согласования фазы нет.

Task-1.1, task-1.2 и task-1.3 завершены: task/phase validations подтверждены
[E85-TARGET-03, E85-CLI-03, E85-DIFF-03](status.md#завершающая-проверка--2026-11-05).
Минутная SMA/EMA, суточный цикл и сделки подключены к standalone/scenario.
Фейки исключают БД/брокера; реальные persistence/CLI main не запускались.

Финальная VAL-FINAL назначена после фазы: полный lint остаётся FAIL (E85-LINT-03).
Пользователь позднее принял прежний lint FAIL для SL-85; задача COMPLETE по [итогу 06](final-verification.md).


## COR-001, task-1.4/1.5 — 2026-11-08

COMPLETE / APPROVED в пределах текущего поручения: ASC календарного cache и CLI -config.
E85-ORDER-01, E85-CLI-CONFIG-01, E85-TARGET-04 и E85-CLI-SMOKE-01 — PASS;
фактический lint FAIL только по прежнему принятому F85-LINT-001. См. status.md и итог 06.
Самостоятельный CLI запуск использовал только изолированную *_test БД, оба saving=false и read-only.
