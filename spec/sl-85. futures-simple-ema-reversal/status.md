# Прогресс sl-85

Статус: COMPLETE
Текущий этап: 06 завершён; ГОТОВО К ПРИЁМКЕ с согласованным прежним lint FAIL.
2026-11-04: пользователь поручил реализацию и подтвердил удержание/реверс, направление и МСК.
Постановка в proposal перенесена из треда без повторного approval исходных решений.
Предлагаемые пограничные правила явно помечены в requirements и ещё не согласованы.

## Baseline

HEAD b4496e28450c93f7949d3760ba2902d016b8f129, код/staged/unstaged чистые до начала задачи.
Основной checkout подтверждён git worktree list: /Users/victordiditskiy/go/src/github.com/victor-diditskiy/share_analyzer.
Путь finam-downloader/vdiditskiy из skill устарел; использован существующий основной checkout
того же common repository с тем же HEAD, в пределах указанного пользователем микросервиса.
Входящая дельта spec отсутствует, индексы не менялись.
Снимки вне repository:
- основной: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/spec-sync-oe6kdq9c/manifest.json
- рабочий baseline: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/spec-sync-0zco6mdr/manifest.json

## Проверки

- DOC-001: static inspection исходного потока CLI/DI/scenario/cache/DealFactory/executor на HEAD;
  выявлены каркас Execute и старый SMA-сценарий, учтены в REQ-008. Runtime NOT_RUN.
- В 00 подготовлены REQ r1; в 01 — AC r1; в 02 — CON r1. Код не изменён.

## Далее

Пауза по запросу пользователя. Для продолжения восстановить срез ниже и завершить
проверку AC/CON и этап 06. Коммит/push не разрешены.

- DOC-002: PASS — whitespace, ссылка backlog и независимый узел SL85; существующие рёбра/индексы не изменены.
- SPEC-001: PASS документарной проверки независимым reviewer context; runtime NOT_RUN.

- SYNC-001: PASS — собственные документы sl-85 и дельта upcoming_backlog перенесены из рабочего ворктрея
  в /Users/victordiditskiy/go/src/github.com/victor-diditskiy/share_analyzer; каждый файл проверен до/после записи, конфликтов нет, index обеих копий сохранён.
  Резервная копия переноса: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/t85-outgoing-aah9rzwx. Коммит не выполнялся.

## Уточнение методики до реализации

2026-11-04: пользователь заменил 5m EMA-150 на минутную среднюю с конфигурируемыми типом
(sma|ema, сейчас ema) и периодом (750); добавил независимые времена входа/выхода и правило
удержания при совпадении, закрепил переход за день до LastDayOfAppeal.
REQ/AC/CON повышены до r2, proposal дополнен историей, код не менялся.
Это изменение постановки до 04/05, вход в correction flow 07 не нужен.
SPEC-001 не подтверждает r2; требуется независимый 03 по изменившимся пунктам.
Входящая дельта после SYNC-001 отсутствует. Срез до r2:
- основной: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/spec-sync-9umkf3n2/manifest.json
- рабочий: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/spec-sync-l_z1wvig/manifest.json

- SPEC-002: PASS независимой документарной проверки дельты r2, существенных findings нет;
  runtime/unit/race/integration NOT_RUN. Подтверждено: тип/период, минутная итерация, времена и ролловер.
- 2026-11-04: по явному поручению пользователя префикс задачи изменён с `t` на `sl`, ID `sl-85`.
  Каталог, заголовки и ссылки переименованы; история SPEC-001/002 и содержание норм сохранены.
  Это редакционная смена ID, новой ревизии требований и повторной проверки 03 не требует.

- SYNC-002: PASS — r2 и переименование sl-85 перенесены в основной checkout; старая директория
  переименована по явному запросу пользователя, документы не потеряны, конфликтов нет.
  Backlog/ссылки/граф обновлены, index обеих копий сохранён, коммит не выполнялся.
  Исходные версии переноса и переименования: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl85-rename-sync-qq60pno4.

## Формирование и возврат сделок

2026-11-04: по дополнительному указанию пользователя явно раскрыты существующие
REQ-005/AC-HAPPY-004: формирование store.Deal через DealFactory на каждом закрытии
и возврат списка из публичного Execute. Само открытие/удержание завершённую сделку не создаёт;
новая сторона реверса становится самостоятельной сделкой после закрытия.
Это уточнение уже выбранного scope и существующего интерфейса, семантика REQ/AC r2 не меняется,
новая ревизия и повторный 03 не требуются. Текущий SPEC-002 сохранён. Код не менялся.
Переход к 04 по-прежнему ожидает approval; дополнительное требование не объявлено таким approval.

## Исполнение после обновления master

2026-11-04: master влит fast-forward до 1e9417994e3c0060c257763bae5912327da89035; код стратегии не изменился. AGENTS перечитан. SPEC-002 и статическая сверка подтверждают возможность реализации r2. Пользователь поручил приступить к реализации при отсутствии блокеров; это разрешение 04/05 и проверки 06 в прежнем scope, без коммита/push. План из трёх связных работ показан в commentary.
Baseline code archive: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl85-implementation-mdhb3u19/baseline.tar. Исходные spec обеих сторон сохранены в spec-sync-j0l4ljsf и spec-sync-_uyefeqr.

## Точка остановки 05 — 2026-11-04

Пользователь: «дойди до некоторой точки и остановись». 06 и окончательная приёмка не выполнены.
Реализованы потоковая SMA/EMA, конфиг v2 и validation, минутный цикл удержания/реверса,
формирование и возврат сделок через DealFactory, отдельная календарная склейка D−1/cache,
standalone/scenario YAML и применение дат scenario перед ApplyConfig.
Стандартная склейка и FuturesUniversalClassic не менялись.

План plan.yaml r1. Task-1.1 / VAL-INDICATORS PASS. Task-1.2/1.3 реализованы;
целевые проверки пройдены, сквозная сверка остаётся на 06.

- VAL-TARGET-RACE: PASS, все пять пакетов:
  `go test -mod=readonly -race ./internal/trading_system ./internal/trading_system/indicators
  ./internal/scenario ./internal/price/gluer ./internal/price/cache
  -run 'TestMovingAverage|TestFuturesSimple|TestGlued|TestGluer' -count=1`.
  Проверены фабрика/executor, rollover, причинность, комиссия, Clone и стандартная склейка.
- VAL-CLI: compile PASS:
  `go test -mod=readonly ./cmd/app/trading_system/futures/futures_simple -run '^$'`.
  В CLI нет тестов; main не запускался.
- VAL-LINT: общий FAIL:
  `golangci-lint run ./internal/trading_system ./internal/trading_system/indicators
  ./internal/scenario ./internal/price/gluer ./internal/price/cache`.
  173 замечания против 174 в чистом baseline; сравнение (путь, сообщение) не выявило новых.
  Полный lint PASS не заявлен.
- VAL-REGRESSION: общий прогон trading_system/scenario FAIL — те же пять failing test/subtests
  и четыре SKIP на текущем коде и baseline. Новых падений нет; это не общий regression PASS.
  Пройдены suites indicators, deals, factory, gluer, cache.
- VAL-GOPLS: локальный gopls v0.24.0, `env GOFLAGS=-mod=readonly gopls check` по изменённым
  production-файлам. Ошибок новой логики нет; прежнее предупреждение time.Now().Sub
  в scenario/executor.go. MCP gopls отсутствовал в инструментах сессии, его использование не заявлено.
- VAL-DIFF: gofmt/diff whitespace PASS. go.mod/go.sum не изменены.

БД и брокер не использовались. Четыре DB-case пропущены helper из-за отсутствующего
TEST_DATABASE_URL. Отдельная работа с основной БД не разрешалась.
Baseline: 1e9417994e3c0060c257763bae5912327da89035; /tmp/sl85-baseline — чистый архив ref.
Baseline failures: scenario/TestOrLoadFromYAML; trading_system/TestDivFarmingConfig_GenerateKey
(два subtests и родитель), TestGetConfig_PointerConfig.

Остаток: завершить содержательную сверку AC/CON, оформить финальный verdict,
knowledge/backlog и checkpoint фазы. При новых правках повторить затронутые проверки.
Не считать эту точку COMPLETE или приёмкой. Код остаётся в futures-simple без коммита.

Срез кода, untracked-файлы и полные логи: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl85-paused-4e3cvtlm

## Возобновление

Пользователь поручил продолжить. HEAD остаётся 1e94179; входящая spec-дельта совпадает с рабочей копией.
Снимки восстановления: spec-sync-m0iiw9oa (main), spec-sync-11ptfb9_ (worktree).
Добавлены целевые AC-проверки UTC/МСК/секунд, DateFrom, различия SMA/EMA и ошибок source metadata/cache.


## Завершающая проверка — 2026-11-05

Разрешение пользователя «продолжай задачу» возобновляет прежние 05/06; коммит/push не разрешены.
Сохраняемый входящий WIP: `/var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl85-resume-7_ynkcxl/initial-wip.tar`.
Свежие снимки spec: main `spec-sync-shf7bqo7`, worktree `spec-sync-4353vgvd` в системном TMPDIR.
Сверены актуальные master b1ebc1c и его инструкции/контракты: доменная карта и методика совпадают;
новое указание MCP gopls учтено, его ограничения ниже. Входящая незакоммиченная spec-дельта не
добавляет новых требований: различаются только прежние локальные отметки возобновления status/plan.
Изменения AGENTS о sandbox выполнены отдельным поручением, не являются реализацией SL-85.

Кодовый baseline: `1e9417994e3c0060c257763bae5912327da89035`.
Проверенный WIP и полные логи: `/var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl85-final-arpmdpms/`:
`checked-wip.tar` содержит текст изменённых/untracked файлов и REQ/AC/CON r2;
`state.json` — base HEAD и хеши. Отчётные status/checkpoint/final меняются после среза и не
влияют на проверенный код; новых production-правок в этом продолжении нет.
Дополнен `futures_simple_execution_test.go`: два реверса, реальные крайние времена суток,
исключение DateTo, неполный прогрев на точных минутах входа, календарный D−1 через выходной,
выбор ближайшего следующего срока, отсутствие его контракта/цен.

Для команд ниже: `GOCACHE=/tmp/sl85-sandbox-cache/go-build`;
для lint также `GOLANGCI_LINT_CACHE=/tmp/sl85-sandbox-cache/golangci-lint`.
Все итоговые Go-проверки выполнены внутри sandbox без эскалации. Доступ к основной БД/брокеру не использовался.

- **E85-TARGET-03 / VAL-INDICATORS, VAL-STRATEGY, VAL-WIRING: PASS.**
  `go test -mod=readonly -race -json ./internal/trading_system ./internal/trading_system/indicators
  ./internal/scenario ./internal/price/gluer ./internal/price/cache
  -run 'TestMovingAverage|TestFuturesSimple|TestGlued|TestGluer' -count=1`.
  Все пять пакетов PASS; 69 записей успешных tests/subtests, ноль FAIL/SKIP.
  Лог `sl85-final-target.jsonl`. Runtime: реальные MovingAverage/cache/склейка/DealFactory,
  TS через публичный Execute и executor, scenario YAML и клоны; stores — фейки.
  Сохраняемая CalculateSMA не изменена (static inspection), стандартная склейка проверена regression tests.
- **E85-CLI-03 / VAL-WIRING: compile PASS.**
  `go test -mod=readonly ./cmd/app/trading_system/futures/futures_simple -run '^$'`.
  Тестов в CLI нет; main не запускался. Связь DI → FuturesSimple → отдельный cache → executor
  проверена по коду и component tests; реальная persistence не запускалась и задачей не требуется.
- **E85-LINT-03 / VAL-FINAL: FAIL, exit 1.**
  `golangci-lint run --modules-download-mode=readonly --timeout=5m ./internal/trading_system
  ./internal/trading_system/indicators ./internal/scenario ./internal/price/gluer ./internal/price/cache`.
  173 замечания. Та же команда на чистом `/tmp/sl85-baseline` — FAIL, 174 замечания.
  Сравнение multiset (путь, сообщение), без номеров строк: новых замечаний нет;
  удалён прежний testifylint float-compare из futures_simple_test.go.
  Логи `sl85-final-lint.log`, `sl85-baseline-lint.log`. Это блокирует VAL-FINAL;
  отсутствие новых замечаний не является полным lint PASS.
- **E85-REGRESSION-03 / расширенная регрессия: FAIL.**
  `TEST_DATABASE_URL= go test -mod=readonly -json ./internal/trading_system
  ./internal/trading_system/indicators ./internal/scenario ./internal/price/gluer
  ./internal/price/cache ./internal/trading_system/deals ./internal/trading_system/factory`.
  Те же семь failing test/subtest записей, включая родителей, воспроизведены на baseline:
  DivFarmingConfig_GenerateKey (два subtests и родитель), GetConfig_PointerConfig,
  scenario/OrLoadFromYAML, factory/Factory_Execute (subtest и родитель).
  Причины: прежние ожидания ключа DivFarming, отсутствующий risk_free_rate в fixture,
  абсолютный отсутствующий YAML-путь, mock callback с двумя return вместо трёх.
  Эти функции/fixtures не менялись SL-85; фабричная регистрация новой TS отдельно покрыта E85-TARGET-03.
  Логи `sl85-final-regression.jsonl`, `sl85-baseline-regression-final.jsonl`.
  Четыре SKIP: два DB-case без TEST_DATABASE_URL и два ConfigPath из-за отсутствующих файлов.
  Уточнение прежней записи: не все четыре SKIP относятся к БД. Общий regression PASS не заявлен.
- **E85-GOPLS-03 / вспомогательный анализ: ERROR.**
  MCP go_workspace подтвердил этот checkout; go_file_context определил пакет теста и связи.
  go_diagnostics по всем десяти изменённым Go-файлам, включая tests, вернул ошибки загрузки
  зависимостей (`import lookup disabled by -mod=vendor`) и широкие workspace diagnostics.
  Эти сообщения не объявлены дефектами новой стратегии или успешной диагностикой.
  Fallback `GOFLAGS=-mod=readonly gopls check <те же 10 файлов>` с временным GOCACHE
  также не завершился: запись persistent index `~/Library/Caches/gopls/...` запрещена sandbox,
  exit 1 (`sl85-final-gopls.log`). Настройки MCP и глобальное окружение не менялись.
  Тесты/компиляция и lint выполнены независимо; gopls PASS не заявлен.
- **E85-DIFF-03: PASS.** gofmt изменённого теста, `git diff --check`, статическая сверка
  owners/consumers и REQ/AC/CON r2. go.mod/go.sum, стандартный gluer, FuturesUniversalClassic,
  CalculateSMA и публикационный executor не изменены.

Task-1.1/1.2/1.3 COMPLETE по task/phase validations. Фаза phase-1 COMPLETE/APPROVED;
см. checkpoint_phase-1.md. Этап 05 завершён, выполнен 06 исполнителем.
Итог **ЗАБЛОКИРОВАНО**, finding **F85-LINT-001** в final-verification.md:
обязательная VAL-FINAL не прошла из-за прежних замечаний. COMPLETE и ГОТОВО К ПРИЁМКЕ не заявлены.
Следующий шаг — отдельное согласованное устранение lint-долга затронутых пакетов и повтор VAL-FINAL;
расширенная регрессия сохраняет свои FAIL/SKIP и не маскируется.
Knowledge update после успешного 06 не выполнялся: успешного verdict нет;
правило sandbox уже сохранено в AGENTS отдельным поручением пользователя.


## Принятие результата с исключением lint — 2026-11-05

Пользователь: «lint fail - сейчас ок». Это явное исключение для приёмки SL-85:
прежние 173 замечания E85-LINT-03 не блокируют завершение; новых замечаний нет.
F85-LINT-001 переведён в ACCEPTED / NON_BLOCKING, без заявления об исправлении.
Фактический lint остаётся FAIL; общее правило линтера, REQ/AC/CON и oracle не менялись.
Условие чистого полного lint в VAL-FINAL для этого результата снято пользователем;
сама проверка выполнена, её результат и ограничения сохранены.

E85-TARGET-03, E85-CLI-03, E85-LINT-03 и остальные evidence актуальны:
хеши всех проверенных Go-файлов, go.mod/go.sum и конфигов совпали со state.json среза
`sl85-final-arpmdpms`; меняются только документы принятия результата. Повтор запусков не требуется.
Общий regression FAIL/SKIP и gopls ERROR сохраняются как ранее объявленные ограничения,
не становятся PASS. Других блокирующих findings новой стратегии не выявлено.

Итог 06: **ГОТОВО К ПРИЁМКЕ** с согласованным lint FAIL. Статус задачи **COMPLETE**.
Knowledge update: новых знаний для skills нет; правило доступных sandbox cache уже записано
в AGENTS отдельным поручением, task-local SMA/EMA/rollover не дублируются в skills.
Backlog и граф переведены в DONE; новых задач и зависимостей не создано.
Коммит/push не выполняются.


## COR-001 — сортировка и CLI -config, 2026-11-08

Task-1.4/1.5 COMPLETE; FIX-001/002 VERIFIED; scope/решение пользователя — fixes-and-updates.md.
Наблюдавшийся сбой CRH6 объясняется контрактом: PriceCandleStore.buildFindQuery без OrderBy
выдаёт datetime DESC, CalendarRollover.ValidateGroups принимает только строго возрастающие минуты.
Изменён только OrderBy календарной политики: datetime ASC; прочие gluer и общий default store сохранены.
Затем по отдельному поручению пользователя добавлен -config; без него используется прежний путь
config/trading_systems/futures_simple.yaml. Файл проверяется до BuildContainer/подключения к БД,
применяется к выбранной TS до чтения её дат и создания cache; сохранения берутся из этого файла.

Code baseline: futures-simple HEAD 114093e; целевой master при начале — 9831748.
Проверенный код/логи/fixture: `/var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl85-ascending-ng5m8wi1/`.
`glued_cache-before.go`, `main-before.go` — исходники; `checked-code.tar`/`checked-code.json` —
точный WIP четырёх Go-файлов с хешами. Перед исходящим переносом проверена неизменность кода.
Spec baseline: spec-sync-ht7ya71c / spec-sync-dur6wl8u; входящая spec-дельта отсутствует.

- **E85-ORDER-01 / VAL-CACHE-ORDER: PASS после воспроизведения FAIL.**
  Новый TestGluedCalendarCacheRequestsAscendingMinutes на исходном cache воспроизводил
  `invalid minute order/ticker for CRH6`; после явного ASC обе ветки PASS.
  Fake моделирует настоящий default DESC и учитывает явный ASC, не сортирует результат за production code.
  Правильный порядок и cache hit проверены; duplicate-minute остаётся ошибкой без partial result.
  Полные suites cache/gluer: `go test -mod=readonly -race ./internal/price/cache ./internal/price/gluer -count=1` — PASS.
- **E85-CLI-CONFIG-01 / VAL-CLI-CONFIG: PASS.**
  `go test -mod=readonly -race ./cmd/app/trading_system/futures/futures_simple -count=1`.
  Custom/default, значения MA/капитала/времён/false flags; missing/bad YAML/неизвестные/лишние
  аргументы и -h. CLI binary -h также exit 0 без подключения к БД.
- **E85-TARGET-04 / фазовая и итоговая регрессия: PASS.**
  `go test -mod=readonly -race -json ./internal/trading_system ./internal/trading_system/indicators
  ./internal/scenario ./internal/price/gluer ./internal/price/cache
  ./cmd/app/trading_system/futures/futures_simple
  -run 'TestMovingAverage|TestFuturesSimple|TestGlued|TestGluer|TestLoadConfig' -count=1`.
  Шесть пакетов, 75 successful test/subtest записей, 0 FAIL/SKIP; sl85-ascending-target.jsonl.
  Это актуальная замена E85-TARGET-03 по изменившемуся cache/CLI, прежние алгоритмические AC сохраняются.
- **E85-CLI-SMOKE-01 / реальный standalone CLI: PASS на отдельной тестовой БД.**
  `go build -mod=readonly -o /tmp/sl85-ascending-ng5m8wi1-futures-simple ./cmd/app/trading_system/futures/futures_simple`.
  Binary запущен с `-config <fixture>/cli-no-save.yaml` и DATABASE_URL исключительно
  `futures_simple_cli_test` на новом временном PostgreSQL 127.0.0.1:56385.
  Две таблицы securities/price_candles, 752 синтетические минуты CRH6, MA ema/750,
  open/close=900, allocation=2. Оба enable_saving_execution/deals=false, FINAM_API_KEY пустой;
  PGOPTIONS default_transaction_read_only=on для всех соединений приложения.
  Получена одна ожидаемая сделка, итоговый капитал 117991.90; таблиц публикации в БД нет.
  cli-smoke.log и cli-smoke-result.json; runner run-cli-smoke.py. Временный сервер остановлен.
  Основная shares_analyzer, её данные и broker при этой проверке не использовались.
- **E85-LINT-04: CLI PASS; общий scope FAIL по прежним замечаниям.**
  `golangci-lint run --modules-download-mode=readonly --timeout=5m ./internal/price/cache
  ./internal/price/gluer ./cmd/app/trading_system/futures/futures_simple`.
  Три замечания: cache/cache_test.go errorlint, cache/glued_cache_test.go S1009,
  gluer/gluer.go unused overlapDays. Все три входят в принятый старый E85-LINT-03, новых нет;
  исключение F85-LINT-001 сохраняется. До правки CLI было ещё три замечания в его main.go:
  Close error, вложенный Sprintf и лишний Sprintf; они исправлены, CLI теперь чистый.
  sl85-cli-final-lint.log / sl85-cli-baseline-lint.log.
  Все go test/build/lint используют GOCACHE=/tmp/sl85-sandbox-cache/go-build;
  lint дополнительно GOLANGCI_LINT_CACHE=/tmp/sl85-sandbox-cache/golangci-lint.
- **E85-GOPLS-04: ERROR.** go_file_context использован до edits; go_diagnostics по четырём
  изменённым файлам не получил metadata для нового glued_cache_order_test.go.
  Это не PASS; актуальные тесты, компиляция и линтер выполнены независимо.
- **E85-DIFF-04: PASS.** gofmt, git diff --check по собственной дельте; go.mod/go.sum/vendor не менялись.

COR-001 CLOSED, итог 06 ГОТОВО К ПРИЁМКЕ с прежним согласованным lint FAIL, новых blockers нет.
Коммит в текущем поручении не запрашивался и не выполняется. Пользовательский основной YAML не меняется.
