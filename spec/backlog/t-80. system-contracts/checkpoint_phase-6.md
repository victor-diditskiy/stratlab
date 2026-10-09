# Checkpoint phase-6 — ST-MARKET-DATA

Результат: COMPLETE / APPROVED на основании разрешённого полного плана. Task-6.1 и MIG-005 завершены
на B. Кандидат [market-data/r01](../../contracts/market-data/r01.md) охватывает MOEX/Finam historical
paths, преобразование и хранение свечей, aggregation/numbering, loader, futures cache/gluer и consumers.
Четыре ограничения остаются RECORDED в GAP-MARKET-DATA-001…004; код документарной миграцией не исправлен.
Evidence: [EV-MARKET-DATA-001](status.md#ev-market-data-001--val-domain-market-data).

Проверка — статическая по SHA B. Сетевые запросы, runtime, тесты, DB, broker и robot не запускались.
Не установлены полнота/доступность внешних исторических данных и конкурентные последствия saver/cache
в рабочих режимах. Результат не является behavioral PASS, публикацией контракта или актуальностью на T.
Следующий этап — ST-TRANSPORT / task-7.1 / MIG-006.

По уточнению пользователя full/short flow и migration_flow дополнены правилом этапной передачи:
изменения копятся в worktree до checkpoint, после чего весь этап переносится в основной checkout,
сохраняя пользовательский WIP и повторяя затронутые проверки. Этот checkpoint разрешает перенос
фаз 5–6 вместе как целого готового пакета, поскольку reference-data является использованной зависимостью
market-data и ещё не передан в основной checkout. Коммит и нормативная интеграция не выполняются.
