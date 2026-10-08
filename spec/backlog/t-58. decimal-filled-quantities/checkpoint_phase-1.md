# Checkpoint phase-1 — numeric contract и SQL precision

Статус: COMPLETE

Tasks `task-1.1` и `task-1.2` завершены. Task validations E58-010 / VAL-NUMERIC и E58-011 / VAL-MIGRATION
зафиксированы в [status.md](status.md); назначенных phase validations у этой фазы нет.

Результат: общий optional decimal contract различает отсутствие и явный ноль; typed validation failure
содержит безопасный account/source/response context. Numeric domain согласован с PostgreSQL 14 NUMERIC
без typmod и проверен на крайних значениях. Forward migration переводит оба order-fill поля на unconstrained
NUMERIC, сохраняет старые факты/NULL/identity/Trade и отказывает при DOWN без изменения состояния.

Тестовая среда — выделенный временный PostgreSQL 14.23 cluster и отдельные `*_test` базы. Migration test
подтвердил cleanup своей временной базы; cluster остаётся для следующих фаз.

Существенная дельта: PRE-PLACE-RECEIVER от T-69 удалён по решению пользователя; production caller реализуется
в T-58. Независимая проверка SPEC-003 обязательна до task-3.1, но не блокирует phase-1/phase-2. Открытых
blocker-ов для phase-1 нет.
