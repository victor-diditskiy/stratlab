# T-93: Читаемые реализации вариантов FuturesSimple
Flow: short-task-flow
Инструкция: .claude/prompts/short-task-flow.md
Статус: IMPLEMENTATION_COMPLETE / прежние замечания lint в scenario
Code checkout: основной master по поручению пользователя.
Baseline: b673c86 + WIP T-91/T-92; исходные файлы до рефакторинга: /tmp/format-futures-dir (before/).

## Результат и границы
ma_reversal и last_day_reverse приведены к стилю reverse_classic: состояние на запуск,
короткий execute, небольшие самостоятельные методы сигнала/расписания/открытия/закрытия.
У daily_window уточнены комментарии к адаптации Classic-конфига, изоляции factory и strict.
У reverse_classic дополнительно разбиты длинная сигнатура и инициализация состояния, торговые операции не менялись. Общего торгового алгоритма не вводится.
Торговые решения, данные metadata, ключи, цены входов/выходов, комиссии и публикация сохраняются.
Код самого UniversalClassic, пользовательские конфиги, схема, БД и робот вне области изменения.

## Обязанности и приёмка
Домены offline-trading/r01 и report-metrics/r01 потребляются без изменения норм.
- [x] Порядок terminal → расписание → обновление MA сохранён. Контракт сбрасывает MA.
- [x] ma_reversal: отсутствие позднего входа; equal open/close удерживает до противоположного
  сигнала; раздельные времена закрывают безусловно, в прежнем порядке до открытия.
- [x] last_day_reverse: закрытие приоритетнее пересечения, потом новый цикл; equality/та же
  сторона не меняют вход, replacements не реализуют капитал и считают intraday_reversals.
- [x] Прежний factory.Clone/Reset, sizing, границы History/Bars и ошибки не меняются.
- [x] Комментарии объясняют ответственность методов и существенный порядок, алгоритмы независимы.

## Проверки
`go test -mod=readonly -race ./internal/trading_system/backtests/futures/simple
-skip '^TestFuturesSimple(VariantsPersistence|ConfigAndClone)$' -count=1 -json`: 61 PASS,
0 SKIP в выполненном наборе. Существующие oracle не менялись и новые зеркальные тесты не создавались.
Два прежних исключения: VariantsPersistence требует отдельной БД (публикация не менялась);
ConfigAndClone зависит от пользовательского default YAML. Они не заявляются PASS.
`golangci-lint run --modules-download-mode=readonly --timeout=5m
./internal/trading_system/backtests/futures/simple`: PASS, 0 issues (включая тесты).
Scenario: go test -mod=readonly -race ./internal/scenario -run '^TestFuturesSimple'
-count=1 — 2 PASS. Итого 63 tests/subtests в выполненных наборах.
Build: go build -mod=readonly -o /private/tmp/formatted-futures-simple-cli
./cmd/app/trading_system/futures/futures_simple — exit 0.
Evidence: /tmp/format-futures-tests.jsonl, /tmp/format-futures-lint.txt,
/tmp/format-futures-scenario.txt. Основная БД не используется; приложение не запускается.
MCP-сессия в этом треде возвращает другой checkout futures-simple при запросе master:
семантическая диагностика текущего master NOT_RUN; фактические проверки — Go toolchain.
Индекс не меняется; коммит не запрошен.

Сценарная регрессия сначала выявила прежнюю привязку oracle к пользовательскому default YAML:
период в файле изменён на 360, исходный объект корректно сохраняет 360, а последняя проверка
immutability ожидала константу 750. Oracle уточнён: сравнение с исходным периодом до Execute;
сценарный период 750, число сделок и прочие ожидаемые результаты не меняются. Это усиливает
проверку неизменности исходного объекта независимо от пользовательского периода.
Изменён только последний expected и сохранён originalPeriod; повторный scenario обязателен.

Повторный scenario после исправления expected: 2 PASS; итог 63 tests/subtests с race PASS.
Обязательный lint всех затронутых пакетов (simple и scenario): FAIL, 45 прежних diagnostics
только в scenario (errcheck/govet/nolintlint/staticcheck/unused). Сравнение с предыдущим
исходным lint evidence по file/message: новых 0. Сам simple: PASS, 0 issues.
Расширение области lint вызвано точечной правкой ошибочного oracle, не скрывается как PASS.
Evidence: /tmp/format-futures-lint-with-scenario.txt. Коммит не выполнялся.
