# Миграция T-58: точность order fill

Миграция `20261001000003_t58_decimal_filled.sql` меняет только `finam_orders.filled_quantity` и
`finam_order_identities.observed_filled_quantity` с `NUMERIC(20,6)` на unconstrained `NUMERIC`.
Значения, `NULL`, identity keys и Trade ledger не переписываются; новый runtime выполняется после schema update.

Миграция проверяется на отдельной disposable PostgreSQL 14 `*_test` базе до подключения нового runtime.
Рабочую БД для этой проверки не использовать.

Down намеренно завершается ошибкой до изменений. После записи дробных фактов возврат к scale 6 может
округлить или изменить данные; откат версии приложения сам по себе не является безопасным откатом схемы.
Для восстановления требуется forward-fix с проверкой сохранности фактов.
