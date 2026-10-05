# Core skill: Testing

_Для AI-агента. Обновлено: 2026-10-02 (t-63: async oracle и offline restore)._

## Назначение

Проектировать и выполнять минимальную безопасную validation, которая доказывает конкретные AC/CON, а не только
успешный exit code.

## Инструменты и уровни

- Go `testing`, `stretchr/testify`, `gomock`.
- `unit` — основной уровень для trading robot: fakes/mocks, без БД и внешней сети.
- `store-integration` — реальный PostgreSQL, только test DB и только test code.
- `contract/component` — несколько production-компонентов через контролируемые seams.
- `race` — дополнительная проверка гонок; не заменяет deterministic concurrency test.
- `static/manual` — только когда oracle нельзя получить более сильным автоматическим уровнем.

Выбирай самый дешёвый уровень, который действительно доказывает AC. Не назначай integration/e2e по привычке.

## Targeted validation

- Запускай команды из current task `validation` отдельно и в заданном порядке.
- Не расширяй package scope до `go test ./...`, если plan/риск этого не требует.
- Сравнивай результат с `expected` oracle, а не только с exit code.
- После изменений Go-файлов выполняй `gofmt` только для task artifacts.
- Выполняй `git diff --check` по task artifacts.
- Результаты: `PASS`, `FAIL`, `SKIP`, `NOT_RUN`; последние два не считаются успехом.

```bash
# Unit/contract tests без БД
go test ./internal/trading_robot/... ./internal/events/... ./internal/price/provider/...
# Дополнительный race evidence для заявленного package scope
go test -race ./internal/trading_robot/position/... -run 'TestSpecificBehavior'
# Store integration; локальная выделенная БД проекта
TEST_DATABASE_URL="postgresql://localhost:5432/shares_analyzer_test?sslmode=disable" \
  go test ./internal/store/... -run 'TestDB_|TestPositionStore_'
```

Для локальной validation используй только указанный test-only DSN либо явно предоставленный безопасной средой
эквивалент с суффиксом `_test`. Пустой `TEST_DATABASE_URL` приводит к `t.Skip`; если integration validation
обязательна, это остаётся незакрытым `SKIP`, а не `PASS`.

## Критическая безопасность БД

**Никогда не запускай integration tests на `shares_analyzer` или другой рабочей/data DB.**

Integration helper обязан получать DSN только через `internal/testdb.URL(t)`:

- пустая переменная → `t.Skip`;
- `shares_analyzer` → `t.Fatal` до подключения;
- имя без суффикса `_test` → `t.Fatal` до подключения.

Не используй в новых тестах прямой `os.Getenv("TEST_DATABASE_URL")`, hardcoded DSN или fallback на локальную
БД. Не выводи DSN/credentials в test output, status или checkpoint.

Подключение: `sql.Open("postgres", testdb.URL(t))`; проверяй error, закрывай DB через `t.Cleanup`
с проверкой ошибки `Close`; test helper отмечай `t.Helper()`.

Cleanup:

- ограничивай тестовыми rows/IDs и соблюдай FK order;
- не выполняй broad delete вне изолированной test DB;
- регистрируй через `t.Cleanup`, чтобы cleanup выполнялся при failure;
- тест не должен зависеть от порядка запуска или данных предыдущего теста.

Для общей переиспользуемой `*_test` БД:

- выдавай каждому запуску/тесту уникальный fixture scope и используй реальные уникальные ключи таблиц;
- удаляй только созданные этим тестом строки, в FK-порядке; ошибки каждого cleanup шага и закрытия
  соединения должны быть видимы через `t.Errorf`/`t.Error`, а не игнорироваться или логироваться как warning;
- запрещены `TRUNCATE`, неограниченные `DELETE` и глобальные `UPDATE`, даже если сейчас тестовая БД
  кажется чистой; immutable legacy history и параллельные тесты должны сохраняться;
- глобальные чтения проверяй относительно своих уникальных fixtures, не через абсолютный count или
  предположение о пустой таблице; поведение для действительно пустого набора проверяй unit seam;
- повторный и параллельный запуск должен быть безопасен, включая уникальные ограничения и cleanup;
- schema/migration lifecycle tests не смешивай с обычной shared-DB runtime командой.

## Качество теста

Для каждого теста проверь:

1. Fixture действительно создаёт заявленные preconditions.
2. Достигается целевая production branch, нет раннего vacuous return.
3. Assertions проверяют positive и negative oracle AC.
4. Mock expectations подтверждают требуемые вызовы и запрет лишних effects.
5. Error test проверяет system effect: rollback/retry/stop/state/metric, а не только `error != nil`.
6. Persistence/recovery проверяются до и после transaction/restart/replay boundary.
7. Concurrency/time используют barrier/channel/controlled clock/hook, а не только `sleep` или stress.
8. Cleanup и shared state не делают тест flaky.
9. `-race` используется как дополнительный evidence после deterministic scenario.

Грабли t-63: async `opening` ещё не доказывает завершение materialization; жди конкретный DB oracle
с ограниченным timeout (или barrier), затем проверяй refs. Для общей test DB создавай уникальные broker IDs,
а совпадающие IDs разных account задавай намеренно в isolation cases. Backup rehearsal использует реальный
dump/restore в чистую `*_test` БД и независимый reader; выбирай установленный PostgreSQL client совместимой
major-версии сервера (старый `pg_dump` может отказать). Без запуска нужного case exit 0 не является PASS.

## Test doubles и генерация mocks

- Предпочитай существующие узкие interfaces и уже сгенерированные mocks/fakes.
- Production behavior не получает test-only branches.
- Ручной fake допустим, если он проще и явно моделирует нужное состояние/ordering.
- `make generate` **запрещено выполнять**.
- `make mock` допускается только если current task:
  - содержит structured artifact с action `generate`;
  - перечисляет source interface и ожидаемые generated paths;
  - загрузил актуальный skill/workflow генерации;
  - после запуска изменились только объявленные artifacts.
- Если эти условия не выполнены, остановись и запроси replan; не генерируй mocks «заодно».

## Fixtures и данные

- Делай fixtures минимальными и локальными тесту либо package.
- Явно задавай boundary values и ожидаемую математику.
- `ON CONFLICT DO NOTHING` не должен маскировать ошибочный setup.
- Random/time values фиксируй seed/clock или проверяй инвариант, а не случайное точное значение.
- Secrets, реальные account IDs и production dumps запрещены.

## Pre-existing failures

Failure можно считать pre-existing только с evidence baseline/current, отсутствием dependency path к task и
доказанным отсутствием влияния на AC. Не исправляй его попутно. Обязательная current-task validation всё равно
должна иметь `PASS`; иначе task получает blocker.

## Антипаттерны

- Прямой `os.Getenv`/hardcoded DSN в helper; store test на `shares_analyzer`.
- `SKIP`, непроверенный manual scenario или одна компиляция вместо доказательства поведения.
- `-race` вместо deterministic oracle; `time.Sleep` как единственная синхронизация.
- Пустая fixture или непроверенные mock expectations; broad `go test ./...` при узком scope.
- `make generate` или незаявленная генерация mocks.
