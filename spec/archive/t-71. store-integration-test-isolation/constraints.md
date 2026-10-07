# Ограничения: Изоляция store-интеграционных тестов (t-71)
Статус: ГОТОВО К ВЕРИФИКАЦИИ
Ревизия: 1
Входы: requirements.md r1; acceptance_criteria.md r2

## CON-001 — Fixture ownership определяется таблицей

У каждой fixture есть уникальный test-owned scope по реальным ключам схемы. Account ID не универсален:
account-scoped торговые сущности используют уникальный account, global сущности — уникальный primary или
natural key. Код fixture явно сохраняет идентификаторы созданных строк для cleanup. При конфликте ключа
тест не принимает существующую строку за свою и не удаляет её. `ON CONFLICT DO NOTHING` не служит
доказательством владения fixture.

Причина: схема содержит как account-scoped таблицы T-63, так и глобальные таблицы без account owner.
Связи: REQ-001/002/004; AC-ISO-001/002/004.

## CON-002 — Cleanup удаляет только owned rows

Cleanup выбирает только rows, созданные текущим тестом, и выполняет операции в FK-safe порядке. Broad
`TRUNCATE`, неограниченные `DELETE` и глобальный UPDATE для отвязки ссылок запрещены на общей тестовой
БД. Все ошибки cleanup/close приводят к видимому test failure; ошибка не маскируется логом или успешным
основным assertion.

Причина: суффикс `_test` не делает существующие данные disposable. Связи: REQ-001/003/006;
AC-ISO-001/003.

## CON-003 — Общий read oracle не превращается в scoped API

Production API и domain semantics не меняются ради изоляции тестов. Runtime test читает/проверяет
собственную область там, где запрос API допускает filter/key. Если публичный метод по контракту читает
глобальную таблицу, integration test может проверять факт и корректность собственных строк, но не
ожидает полный состав/пустоту общей таблицы. Empty-state oracle выполняется unit seam без cleanup общей
БД и явно обозначается как unit evidence.

Причина: тестовая изоляция не должна подменять продуктовую область запроса или удалять чужое состояние.
Связи: REQ-004/005; AC-ISO-004/005.

## CON-004 — Общая test DB и schema/migration lifecycle разделены

Обычные runtime/store integration validations используют `internal/testdb.URL(t)` и только заранее
подготовленную `*_test` схему. T-71 не создаёт/удаляет БД, не запускает миграции/DDL и не использует
production/data DB. Отдельные schema/migration tests, создающие собственные временные БД, остаются вне
команд shared-DB validation T-71 и подчиняются отдельным ограничениям проекта.

Причина: миграционный lifecycle требует иных прав и меняет схему; он не является fixture cleanup.
Связи: REQ-006; AC-ISO-003/006.

## CON-005 — Документированный fixture контракт

Изменения `.claude/skills/core/testing.md` должны закрепить конкретные правила REQ-007 без расширения
разрешений на production DB, migrations, broad cleanup или генерацию. Skill описывает общий контракт;
подробности выбора ключей остаются рядом с конкретными fixtures/tests.

Причина: новые правила должны предотвращать возвращение глобальной очистки в будущих tests, не создавать
универсальный скрытый fixture framework. Связи: REQ-007; AC-ISO-006.

## Совместимость и зависимости

- Изменяются только тестовая инфраструктура `internal/store` и инструкции `core/testing.md`; runtime
  packages/schema/production behavior не входят в scope.
- Store integration нужна для T-65 row lock/transaction/audit guarantees; T-71 делает её безопасной на
  текущей общей test DB. T-65 остаётся владельцем своих behavior assertions.
- Проверки миграций и schema lifecycle не входят в shared-DB запуск T-71.
