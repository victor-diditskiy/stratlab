# Текущий execution T-62

Статус исходного исполнения: **COMPLETE**, 2026-10-12. Этап 06: [ГОТОВО К ПРИЁМКЕ](final-verification.md).
Correction cycle COR-001 CLOSED: переносимый выбор инструмента проверен 2026-11-05; см. раздел ниже.
Входы: REQ r7 / AC r6 / CON r5, source-contract.md; plan r2, SPEC-003.
Авторизация: «продолжай задачу», затем «выполняй без доп апрува».
Baseline реализации: b6cecce439f127894cab243e1c6f4942446ee539 и
/private/tmp/t62-before-implementation.zip. Итоговый снимок: /private/tmp/t62-complete-20261012.zip.
Master при завершении: f087a4ce3a92a7bc699ad47c8014dd3370bca7be; задача проверена в этом
checkout, включение в новый master не выполнялось и не заявляется.

## Correction COR-001 — устаревшие ID в manifest миграции

Baseline до correction сохранён в `/private/tmp/t62-correction-baseline-20261012/`.
Read-only сверка `shares_analyzer` подтвердила 160 уникальных trade_code и текущих id; у 140 строк
id отличался от manifest, включая GZH0 (manifest 30049, текущая строка 30386). У всех тикеров
совпали instrument_type, last_day_of_appeal и price_step; все целевые step_price были NULL или 1.
Manifest обновлён текущими id, миграционный SQL перегенерирован. Основная БД не изменялась.

Проверки интеграционной миграции пока не запускались. Следующий шаг — пройти VAL-MIGRATION только
на `shares_analyzer_test`, затем закрыть COR-001 и повторно сверить этап 06.

## Повторная проверка после восстановления — 2026-10-12

Этап 06 подтверждён на рабочем коде worktree 689f. Старый итоговый архив недоступен;
новое проверенное состояние: `/tmp/t62-reverified-source.zip`, контроль состава
`/tmp/t62-reverified-source-hashes.json`. Проверенные входы не изменились во время запусков.
Код не исправлялся. Исторические записи ниже сохраняются, текущие результаты:

- **EVD-RESUME-GO / VAL-CONTRACT, VAL-PROVIDER, VAL-WIRING, VAL-INTEGRATION, VAL-MIGRATION — PASS:**
  `go test -mod=readonly -race ./internal/instruments ./internal/config -count=1`
  с TEST_DATABASE_URL на локальную shares_analyzer_test: instruments 1.928s, config 1.603s.
  Миграционные сценарии реально выполнены, не SKIP; используют отдельные схемы.
- **EVD-RESUME-FINAL / VAL-FINAL — PASS:** `make lint`,
  `go build -mod=readonly ./internal/...`; код не менялся между проверками.
- **EVD-RESUME-GENERATOR / VAL-MIGRATION — PASS:**
  `PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts -p test_generate_instrument_step_price.py` — 3 теста.
- **EVD-RESUME-REPORT — PASS:** `go test -mod=readonly ./internal/store -run
  '^TestStore_(SaveGeneralReport|SaveCapitalReport|SaveDealListReport|SaveDivDispersionReport|GetReportsByExecutionID|GetReportNotFound|ReportFindBy|FindGeneralBy)' -count=1`
  на shares_analyzer_test. Полный store suite не запускался.
- Среда восстановлена: первоначально тестовая БД отсутствовала, затем report fixtures не имели
  базовых таблиц. Создана пустая shares_analyzer_test, существующие миграции применены только
  к ней до 20261003000103; повторные целевые проверки успешны. Рабочая БД не использовалась.
- Knowledge update уже выполнен в исходном worktree; новых правил по этой проверке нет.
- Спецификация перенесена в основной checkout. Реализация имеет коммиты в codex/t62-delivery,
  но включение в master не выполнено; перенос документов не подтверждает интеграцию кода.
  В этом продолжении commit/push не выполнялись.

## Выполнение плана

| Task | Итог | Validation / evidence |
|---|---|---|
| task-1.1 | COMPLETE | VAL-SOURCE / EVD-SOURCE |
| task-1.2 | COMPLETE | VAL-MIGRATION / EVD-MIGRATION |
| task-1.3 | COMPLETE | VAL-CONTRACT / EVD-GO |
| task-2.1 | COMPLETE | VAL-PROVIDER / EVD-GO |
| task-2.2 | COMPLETE | VAL-WIRING / EVD-GO |
| phase-2 | COMPLETE | VAL-INTEGRATION / EVD-MIGRATION, EVD-GO |
| final | PASS | VAL-FINAL / EVD-FINAL |

## Актуальные доказательства

Все результаты ниже получены 2026-10-12 на реализации итогового снимка. После последних запусков
изменялись только документы; старые ошибки и NOT_RUN ниже относятся к историческим входам.

- **EVD-SOURCE — PASS:** source-contract.md и реальные API field rules сопоставлены с fixtures
  future.json/share.json. Фьючерсы RTSX подтверждаются config/robot/futures_universal_*.yaml,
  акции MISX; иная площадка отвергается. min/step=1 и RUB — принятые правила пользователя,
  fixtures синтетические, не запись live RPC. Manifest содержит 160 реальных контрактов;
  добавлены instrument_type/last_day_of_appeal без изменения состава. AC-01–03/12/15.
- **EVD-MIGRATION — PASS:** реальный goose на изолированных схемах shares_analyzer_test:
  NULL до заполнения, точный decimal, 160 адресных UPDATE, ошибка на пропущенной строке и
  возобновление, повтор, mismatch/conflict, защищённый DOWN, неизменность price_step и
  посторонней акции. Покрыто TestInstrumentMigrationResumeAndStore,
  TestInstrumentMigrationWrongIdentityAndConflict и wiring с реальным store. AC-17/18.
  Офлайн генератор: `python3 -m unittest discover -s scripts -p test_generate_instrument_step_price.py`
  — 3 PASS; сортировка групп лексическая, внутри дата ASC NULLS LAST, id ASC.
- **EVD-GO — PASS:** `TEST_DATABASE_URL='postgresql://localhost/shares_analyzer_test?sslmode=disable' go test -mod=readonly -race ./internal/instruments ./internal/config -count=1`.
  Последний запуск: instruments 2.124s, config 1.902s. Включает миграционные и DI tests.
  Проверены immutable/version, net/sizing, TTL/составная freshness, cancellation/Stop/supersede,
  изоляция account/purpose, identity/class/venue, archive/expiration, конфигурация.
  AC-01–18 подтверждены совместно с EVD-SOURCE/EVD-MIGRATION; денежные/quantity fixtures
  проверяют контракт, а не ещё не реализованный runtime T-72/T-73.
- **EVD-REPORT — PASS:** по запросу пользователя из worktree e276 перенесены только
  internal/store/deal.go, internal/store/report_test.go, internal/testdb/report_schema.go.
  `go test -mod=readonly ./internal/store -run '^$'` — compile PASS.
  С TEST_DATABASE_URL указанной тестовой БД:
  `go test -mod=readonly ./internal/store -run '^TestStore_(SaveGeneralReport|SaveCapitalReport|SaveDealListReport|SaveDivDispersionReport|GetReportsByExecutionID|GetReportNotFound|ReportFindBy|FindGeneralBy)' -count=1`
  — PASS (0.737s). Полный store suite не заявляется пройденным.
- **EVD-FINAL — PASS:** `make lint` (gofmt + go vet instruments/config/store/di);
  `go build -mod=readonly ./internal/...`; `git diff --check` для файлов задачи.
  Сборка выполнена до добавления информационного Expiration; последующие race tests компилируют
  актуальные provider/DI/store. go.mod/go.sum не изменены. План покрывает AC-01–18,
  validation owners уникальны. Финальная проверка исполнителем — final-verification.md.

## Результат и границы

Nullable NUMERIC step_price; 160 отдельных атомарных UPDATE literal 1, группировка instrument_type,
даты ASC. Provider и DI доступны без active risk-manager; default instrument_spec_max_age=1h.
Справочник не пишет торговую историю и не масштабирует broker quantity.
ГО-сайзинг не добавлен; денежная формула price × step_price / price_step.
Lot size — T-83 P3, valuation/admission/net gates — T-72/T-36/T-73.
Основная БД не изменялась; live broker/robot не запускались. Commit/push не выполнялись.
Несвязанный импортированный spec WIP сохранён.

## История до реализации

Следующие записи сохраняются как история; их статусы, approvals и ревизии не являются текущими.

# Прогресс T-62

Текущий этап: **дельта REQ-014/AC-18 внесена в план; требуется независимая delta-проверка порядка миграции**.
Независимая проверка [SPEC-002](verification.md) — ГОТОВО К ПЛАНИРОВАНИЮ;
актуальные входы REQ r6 / AC r5 / CON r5 + source-contract.md. T62-R04/R10 закрыты.
План: [plan.yaml](plan.yaml), revision 1, based_on verification.md#SPEC-002.
Переход к планированию разрешён пользователем 2026-10-12; одобрение конкретного полного плана ещё не получено.

## Актуальные результаты 2026-10-12

- Рублёвый scope, Equity, futures min/step=1; step_price=1 RUB для 160 контрактов manifest.
- Миграции, store/provider, typed validators/config/DI и их проверки включены в 5 задач плана.
- Миграция выполняется отдельными транзакциями на контракт; guards id+trade_code+supertype.
- Источники/свежесть заданы в source-contract.md. Local class/trade_code обязательны и для net;
  successful DB read подтверждает локальную конфигурацию, cache/restart не обновляет freshness.
- План проверен Ruby YAML: AC-01–18 покрыты; у каждой validation один владелец, зависимости направлены
  от источников/хранения/контракта к provider и DI. Local links/manifest/whitespace проверены.
- Снимок подготовленного плана и документов: /private/tmp/t62-plan-ready-20261012.zip.
- Runtime/build/tests/migrations: NOT_RUN, запланированы внутри task/phase/final. Код не изменялся.
- Поле и SQL ещё не реализованы; рабочая БД не изменялась. Исторический read-only апрув ниже сохраняется.
- Перед новой дельтой сохранены /private/tmp/t62-before-rub-review.zip и
  /private/tmp/t62-before-spec001-correction.zip. SPEC-001 findings сохранены в истории verification.

Ниже — история предыдущих входов и evidence; старые revisions/открытые вопросы не являются текущим статусом.

## Авторизация и решения

2026-10-11 пользователь принял DEC-62-001–003, поручил выставить default и продолжить task-flow:
- рабочий provider для акций/фьючерсов;
- явный TTL, настраиваемый default instrument_spec_max_age=1h;
- раздельные проверки полноты net/sizing.

Владелец актуального поведения — requirements.md r4; исходные варианты сохранены в review как история.
Повторный approval этих решений не нужен. Реализация/план не начаты; разрешений на БД/миграции,
commit/push нет. Последнее поручение продолжает T-62, работа над T-53 не начиналась.

## Baseline и сохранённый WIP

- HEAD/local master: `b6cecce439f127894cab243e1c6f4942446ee539`.
- Код internal/, go.mod/go.sum и migrations/ чист относительно HEAD при предыдущем цикле ревью;
  основной checkout содержал дополнительный WIP spec, ранее скопированный сюда по запросу пользователя.
- До входа в flow сохранены актуальные T-62 proposal/review, T-72/T-73 proposal и backlog:
  `/private/tmp/t62-review-20261011/before-task-flow.zip`. Это исходные тексты, не только hashes.
- Перенесённый WIP других задач сохраняется; task/requirements/status T-62 — новая дельта этого входа.
  Каталог остаётся в backlog; перемещение/удаление spec artifacts не выполняется.

- Перед применением принятых решений сохранён весь T-62 и связанные T-36/T-72/T-73/backlog:
  `/private/tmp/t62-review-20261011/before-accepted-decisions.zip`.

## Evidence

- EVD-T62-REVIEW-02: статические источники и пределы — proposal_review.md, цикл 2;
  `/private/tmp/t62-review-20261011/validation-cycle2.json`. Runtime NOT_RUN.
- EVD-T62-DOC-02: авторская проверка полноты REQ-001–012 → AC-01–16, CON-001–007,
  ссылок/ID/whitespace и согласованности TTL/purpose между T-36/T-62/T-72/T-73; результат и snapshot
  `/private/tmp/t62-review-20261011/accepted-documents-validation.json`,
  `/private/tmp/t62-review-20261011/accepted-documents.zip`. Не независимый 03; runtime NOT_RUN.

## Handoff на независимый 03

Задача: `spec/backlog/t-62. instrument-risk-specification/`, Flow task-flow.
В новой сессии прочитать `.claude/promts/03-verification.md`, skill spec-code-review и актуальные
requirements r4 / acceptance_criteria r3 / constraints r3. Proposal/review — источники мотивации и
истории, не второй набор действующих норм. Кодовый baseline и WIP указаны выше.

Особое внимание:
- T62-R04: достаточность API evidence step/minimum/class mappings/endpoint units для REQ-012/AC-15;
  статический пример, где qty в штуках, не доказывает все торговые ограничения.
- Provider/freshness/cancellation/restart, account isolation и purpose-sensitive validation/cache.
- Неподключённые production consumers и существующее nil/malformed→zero ограничение не объявлены исправленными.
- 1h применяется только к missing configuration; invalid не превращается в default, на границе TTL stale.

Выход: verification.md с независимым SPEC-001 и findings/verdict. Если есть содержательные пробелы,
вернуть автору нужную дельту, не ослаблять oracle. После первичного успешного 03 нужен approval
планирования по task_flow §4; одобрения плана ещё нет.

Причина остановки: `.claude/promts/03-verification.md` требует «Обязателен новый независимый reviewer
context» и «Если контекст авторский, подготовь handoff; официальную проверку не имитируй».
Текущий контекст написал REQ/AC/CON и не может выдать их независимый verdict.

## Новая дельта: step_price и T-83
REQ r3 / AC r2 / CON r2 заменяют прежние входы handoff. Добавлены REQ-013/014, AC-17/18, CON-008.
Снимок до правок: /private/tmp/t62-before-step-price.zip. Предыдущее EVD-T62-DOC-02 относится только
к r2/r1/r1, не подтверждает новую дельту. Нужен независимый 03 новых входов.
Подготовлены требования к миграции, не SQL/исполнение; основная БД не читалась и не изменялась.
Открыты source/mapping step_price, quantity step/minimum и полнота manifest контрактов.
Lot size вынесен в T-83 (P3), не блокирует фьючерсную поставку. Runtime NOT_RUN.

Дополнительное решение пользователя: размер по номинальному бюджету funds × leverage / robot_qty,
без ГО-сайзинга. T-36/T-72 синхронизированы; 50000/12521 округляется до 3, не 4.
Точное соответствие «доступных средств» полю Equity остаётся вопросом mapping T-36.

## Актуальные уточнения r4
Входы следующего 03: REQ r4 / AC r3 / CON r3. Фьючерсные minimum_quantity=1 и quantity_step=1
заданы пользователем; база бюджета — AccountState.Equity. Прежние открытые вопросы об этих значениях
закрыты. Остаются фактический mapping price_step/step_price, источник/валюта данных и полнота manifest.
Проверка дельты: ссылки и git diff --check; runtime NOT_RUN. Основная БД не читалась.

## Read-only evidence основной БД — 2026-10-11
Пользователь явно разрешил чтение securities WHERE supertype='Фьючерсы' для подготовки миграции.
psql: shares_analyzer, transaction_read_only=on, BEGIN READ ONLY/ROLLBACK, bounded SELECT.
Получено 160 строк, уникальные id; [manifest](futures-step-price-manifest.csv) содержит все 160.
CRU6 id=30018, price_step=0.001. Формула price × step_price / price_step; целевой step_price=1
для каждой строки задан пользователем, внешние тарифы не проверялись. Предыдущий вопрос mapping закрыт.
Разрешение только на чтение в этой области; записи/DDL/миграции на основной БД не выполнялись.
Миграционный SQL ещё не реализован; manifest — вход для него. Runtime NOT_RUN.

## Текущий запуск 2026-10-12
REQ r5 / AC r4 / CON r4: рублёвый scope принят пользователем. Независимый 03 поручен агенту;
планирование явно разрешено текущим сообщением после проверки. Реализация плана ещё не разрешена.
Baseline документов: /private/tmp/t62-before-rub-review.zip. Проверки реализации выполняются в задачах плана.

## Порядок миграции — уточнение пользователя
REQ r7 / AC r6: группировка по instrument_type, внутри last_day_of_appeal ASC.
Plan revision 2 включает дополнение manifest и проверку порядка. SPEC-002 относится к предыдущим
входам; по новой дельте PASS не заявлен. CON без изменений. Baseline: /private/tmp/t62-before-migration-order.zip.


## Коррекция устойчивого ключа миграции — 2026-11-05

Исправление: task-1.2.2 / FIX-002, разрешение и закрытие COR-001 — в fixes-and-updates.md.
Исходное исполнение T-62 и его evidence не переоцениваются целиком: текущая дельта касается
только выбора строк data migration, его генератора, тестов и документации.
REQ-014 уже требует устойчивый уникальный ключ, AC-18 — те же контракты/отказы/транзакции;
CON-008 и пояснение AC-18 уточнены под согласованный механизм, без изменения нормативного oracle.

Baseline code checkout: `futures-simple`, HEAD `114093e`; в начале текущего исправления чистый.
Источник: Robotarium commit `dfa0d9057d9a36624c18dd040b2386cae7de5e02`;
перенесены пять файлов его дельты, без чужого source-scope отчёта и без иных изменений Robotarium.
Исходники/срез и логи:
`/var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/t62-identity-fix-_o9ik_35/`.
`baseline/` хранит исходные версии; `checked-files.tar`/`checked-state.json` — проверенный код
и manifest с base HEAD. Spec baseline: spec-sync-sz9o8hdl (main), spec-sync-8_f0shs3 (worktree).
Manifest и schema migration не менялись. История id исходного среза сохранена;
SQL больше не использует эти id как ключ строки целевой БД.

- **T62-ID-PY-01 / VAL-MIGRATION-IDENTITY: PASS.**
  `PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts -p test_generate_instrument_step_price.py -v`:
  четыре теста. Проверены точный SQL всех 160 UPDATE, группировка/ties/NULL,
  экранирование, timezone-aware expiration, дубликаты пары с эквивалентными instant,
  отсутствие WHERE id, сохранность class/value/cardinality guards.
- **T62-ID-DB-01 / VAL-MIGRATION-IDENTITY: PASS.**
  `go test -mod=readonly -race -json ./internal/instruments -run '^TestInstrumentMigration' -count=1`:
  семь успешных test/subtest записей, без FAIL/SKIP. Лог `integration.jsonl`.
  Отдельный временный PostgreSQL 13.10 и БД `t62_instrument_migration_test` с trust только
  на выделенном временном сервере 127.0.0.1:56362; изоляция каждого теста — своя schema.
  URL проходит internal/testdb.URL; рабочая БД не использовалась и не читалась.
  Проверены все 160 строк при id=1000000+i, посторонний контракт со старым manifest id,
  сбой на K, сохранность K прежних commit, resume, повтор data SQL, неизменность price_step,
  decimal-чтение step_price, отказ Down, неверные ticker/expiration/NULL/class/value и duplicate pair.
  Временный кластер остановлен после тестов. Первая попытка внутри sandbox не подключилась;
  успешный запуск потребовал только разрешения доступа к отдельному тестовому серверу.
- **T62-ID-LINT-01: PASS.**
  `GOCACHE=/tmp/sl85-sandbox-cache/go-build GOLANGCI_LINT_CACHE=/tmp/sl85-sandbox-cache/golangci-lint
  golangci-lint run --modules-download-mode=readonly --timeout=5m ./internal/instruments`:
  0 issues, exit 0 (`lint.log`), включая изменённый Go-тест.
  В этом файле устранены три прежних замечания errcheck/testifylint; oracle не ослаблен.
- **T62-ID-GOPLS-01: ERROR, не PASS.** go_file_context подтвердил пакет и связи;
  go_diagnostics по изменённому Go-тесту вернул прежнюю ошибку workspace dependency load
  `import lookup disabled by -mod=vendor`. Тесты и lint выполнены отдельно с readonly modules.
- **T62-ID-DIFF-01: PASS.** gofmt, git diff --check; состав 160 контрактов, step_price=1,
  NO TRANSACTION и guard ровно одной строки сохранены; ID не используется для UPDATE.

Task-1.2.2 и correction delta COMPLETE. FIX-002 VERIFIED; прежний FIX-001 заменён, не объявлен VERIFIED.
Итог проверки исполнителем — ГОТОВО К ПРИЁМКЕ для этого исправления.
Новых правил для skills нет: причина и выбор устойчивого ключа описаны у владельца instrument-spec/CON-008.
Коммит и применение к рабочей БД не разрешались текущим поручением и не выполнялись.


## COR-002 — восстановление CNY, 2026-11-05

Task-1.2.3 COMPLETE, FIX-003 VERIFIED. Новый scope явно поручен пользователем после диагностики:
исправить seed-миграцию и добавить строки отдельными запросами вне миграций.
Обычная read-only диагностика не расширялась на запись автоматически: отдельно подготовлены
ровно 20 INSERT, и их выполнение в shares_analyzer подтверждено инструментом по прямому поручению.
Все остальные действия с основной БД остались read-only; migration runner не запускался.

Причина подтверждена данными и кодом: 20251108205057 отмечена applied, но CNY/CRM2 отсутствуют,
остальных futures 140. В goose v3.10.0 cleanupStatement отбрасывает SQL после последней ;:
seed INSERT без завершающей ; был удалён после CREATE INDEX. Исправлена только граница Up INSERT.
Down в этом поручении не менялся и не запускался.

- **CNY-SEED-PY-01 / VAL-CNY-SEED: PASS.**
  `PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts -p test_cny_futures_seed.py -v`:
  четыре теста. Семиколон до StatementEnd, тот же перечень 20 контрактов,
  отдельные INSERT без иных write-команд и явные database/absence/completeness guards.
- **CNY-SEED-PARSER-01: PASS.** Офлайн запуск точного parser.go из установленного goose v3.10.0:
  исходник до правки возвращает только 4 DDL, contains_insert=false/CNY_values=0;
  исправленный файл — contains_insert=true/CNY_values=20, transaction=true.
  БД при этой проверке не используется; probe вне repository: `cny-goose-parser-pa1bdjv2`.
- **CNY-REPAIR-01: выполненное разовое действие, не тест.**
  `scripts/sql/add_missing_cny_futures.sql`: 20 отдельных INSERT в одном BEGIN READ WRITE/COMMIT,
  отказ до вставок при существующих CNY/совпадении ticker, таймауты 15s/2s, новые id через
  существующую public.securities_id_seq. Значения price_step=0.001 и step_price=1 соответствуют
  уже принятым правилам CNY/step_price. Другие строки не обновляются; goose_db_version не меняется.
  Подключение psql -X -w, localhost:5432, shares_analyzer, без --username, как поручил пользователь.
  Добавлены 20 строк с id 30143..30162; фактический COMMIT подтверждён.
  Независимая последующая BEGIN READ ONLY проверка: database=shares_analyzer,
  transaction_read_only=on, CNY=20, futures=160, expected_values=true.
  Goose 20261012000002 по-прежнему отсутствует среди applied — миграции не запускались.
- **CNY-SEED-DIFF-01: PASS.** diff --check по собственной дельте; migration/sql/test перенесены
  в основной master без Git-коммита; пользовательские Makefile/config и посторонние файлы сохранены.

Срезы и receipt: `/var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/cny-seed-repair-zwjov8mf/`:
`work-before.sql`/`main-before.sql`, `prepared/`, `production-repair.log`,
`production-repair-success.json` (20 INSERT, SQL hash), `verify.sql`.
Spec baseline: spec-sync-z634b_tn / spec-sync-i36z7u6b; текущий repair не меняет Go-код,
поэтому новый запуск Go lint не требуется. Предыдущее T62-ID-LINT-01 остаётся отдельным PASS.
Исправление COMPLETE; COR-002 CLOSED. Новых знаний для skills нет: дефект версии Goose и его
локальная защита описаны в instrument-spec и regression test, общая политика не меняется.
