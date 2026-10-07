# Статус t-70

Общий статус: COMPLETE. [COR-001](fixes-and-updates.md) CLOSED.
Итог: [ГОТОВО К ПРИЁМКЕ](final-verification.md). REQ/AC/CON r1; SPEC-001; plan r1.
Task-1.1 и phase-1 COMPLETE; checkpoint APPROVED по разрешению COR-001.

## Baseline и восстановление

- Кодовый baseline: HEAD `8980ccf`. Незакоммиченные изменения t-70 ранее восстановлены из stash с сообщением `t-70 paused; overlapping pre-redo t-72 changes included` (порядковый номер stash нестабилен).
- До первой правки исходники и документы сохранены в `/private/tmp/t70-review-baseline-20261007/`.
- В session3 документы t-70 и четыре Go-файла перенесены из worktree c0a7 в текущий 71d0 на том же HEAD; исходный worktree и другой WIP не изменены. Чистые исходники сохранены в `/private/tmp/t70-session3-baseline-20261007/`.
- Проверенное состояние всех Go-изменений: HEAD `8980ccf` + `/private/tmp/t70-session3-evidence-20261007/code.patch`; там же полные версии четырёх файлов и JSON regression evidence. Остальной код, зависимости и test oracle соответствуют HEAD. После проверок Go-файлы не менялись.

## Результат

Дедупликация WARN принадлежит segment и учитывает IDs/status, нормализованный точный fill и close resolution. Run/ExecId не задают новый эпизод; успешный выход/отсутствие позиции очищает память эпизода. Ошибка чтения или записи не подавляется и не имитирует выход. Торговые переходы, identity lookup/evidence, scheduler, live path и gate остаются прежними.
Дополнены тесты полей WARN, дробной точности и нормализации, ошибок persistence, статуса позиции и неизменности held/close/gate. Удалено избыточное присваивание локального флага.

## Актуальные проверки

Все команды выполнялись 2026-10-07 с `GOCACHE=/private/tmp/t70-go-cache GOFLAGS=-mod=readonly`; для тестов дополнительно `TEST_DATABASE_URL=`. Брокер и БД не подключались.

| Evidence | Validation | Команда / способ | Результат |
|---|---|---|---|
| E70-001 | VAL-LOCAL | `go test ./internal/trading_robot/position -run 'TestBook_RecoverOpen_ActiveOpenOrder\|TestRestoreKeptHeld_Info' -count=1` | PASS; все AC имеют unit evidence, AC-INV-001 дополнен E70-003 |
| E70-002 | VAL-REGRESSION | `go test -race ./internal/trading_robot/position -skip '^TestDB_\|^TestT63R11' -count=1 -json` | PASS для offline scope: 176 top-level тестов, 203 с subtests; race findings нет |
| E70-003 | VAL-FINAL | `go vet ./internal/trading_robot/position`; `gofmt -l` четырёх Go-файлов; `git diff --check`; ручная сверка diff и путей REQ/AC/CON | PASS |

В E70-002 `TestE2E_TradeLens_FullFlow` получил **SKIP** из-за пустого test DSN. Остальные DB-сценарии исключены regex. Интеграция с БД не входит в обязательную validation этой memory/logging задачи; SKIP не засчитан как PASS. JSON: `/private/tmp/t70-session3-evidence-20261007/regression.json`.

Исторически до session3 целевые тесты и форматирование проходили; vendor-mode запуск не дошёл до тестов из-за неполного vendor. Актуальное evidence получено заново в readonly module mode без изменения go.mod/go.sum.

## Приёмка и отложенное

Все шесть AC подтверждены E70-001/E70-002, границы CON и отсутствие новых reminders/metrics — E70-003. Открытых findings текущего scope нет.
T70-R2 (будущая политика периодических напоминаний) остаётся вне COR-001 и зарегистрирован в `spec/upcoming_backlog.md`; периодические WARN и новая метрика не добавлены.
Knowledge review выполнен: новых общих правил для skills нет; memory lock, lifetime segment и подавление повторного recovery logging уже описаны в trading-position. Контракт конкретного WARN сохранён в документах t-70.
Реализация закоммичена в master: `de330745fcbeee963dac33b725c1223f8749ab1c`. Спецификация и CHANGELOG фиксируются соседним checkpoint-коммитом. Push не выполнялся.

## Перенос и проверка master

- 2026-10-07: master и исходный worktree имели общую базу 8980ccf; `git apply --check` дельты t-70 — PASS. Конфликтов Go-файлов нет. Backlog объединён адресно, другой WIP не включён в коммиты.
- E70-004: на основном checkout после переноса кода `GOCACHE=/private/tmp/t70-go-cache GOFLAGS=-mod=readonly TEST_DATABASE_URL= go test -race ./internal/trading_robot/position -skip '^TestDB_|^TestT63R11' -count=1 -json` — PASS (176 top-level тестов); `go vet ./internal/trading_robot/position` с теми же GOCACHE/GOFLAGS — PASS; gofmt без изменений. `TestE2E_TradeLens_FullFlow` — SKIP, не засчитан как PASS. JSON: `/private/tmp/t70-commit-prepared/master-tests.json`. Проверенный код зафиксирован коммитом `de330745fcbeee963dac33b725c1223f8749ab1c`; текущий внешний WIP основного checkout в коммит не включён.
