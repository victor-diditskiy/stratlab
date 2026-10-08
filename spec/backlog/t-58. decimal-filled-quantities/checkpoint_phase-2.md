# Checkpoint phase-2 — persistence presence и max consistency

Статус: COMPLETE

Task `task-2.1` завершена; результаты VAL-STORE и VAL-STORE-COMPAT, команды и исправленные oracle записаны в
[status.md](status.md). Целевые package tests position также прошли.

Результат: optional fill presence проходит через canonical identity, payload DTO/readers и локальную recovery
projection; NULL и explicit zero различимы. `RecordEvidence`, `CreateOrderRef` и fill update сохраняют
неубывающий max и синхронизируют payload в одной transaction/lock границе. Ошибка payload update откатывает
evidence; account/source/legacy guards, caller-owned tx и Trade ledger сохранены.

Фаза 1 перенесена из основного checkout и фазовые кодовые файлы сверены с источником; исходный checkout не
изменялся. Незакоммиченный WIP worktree сохранён. Для phase-3/task-3.1 требуется независимый SPEC-003;
этот gate не блокировал phase-1/2 и не связан с T-69 prerequisite.
