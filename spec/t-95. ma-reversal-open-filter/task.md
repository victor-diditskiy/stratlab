# T-95: Фильтр открытия ma_reversal
Flow: short-task-flow
Инструкция: .claude/prompts/short-task-flow.md
Статус: IMPLEMENTATION_COMPLETE / прежний lint baseline, не PASS.
Code checkout: основной master по поручению пользователя.
Baseline: b673c86 + WIP; снимки изменяемых файлов: /tmp/ma-open-filter-dir (before/).

## Результат и приёмка
- open_filter задаёт имя ma_hold, пустое имя отключает фильтрацию.
- filter_window — положительное окно в минутах, filter_ma — обязательный sma|ema активного фильтра.
- Направление — параметр Allow. История цен исключает текущую свечу. Для long Close каждой
  прошлой свечи >= собственной MA, для short <=; равенство разрешено, High/Low не используются.
- Интервал [T-window,T) требует полных последовательных минут с прогретой MA; иначе вход отклонён.
- Отдельная MA фильтра имеет тип filter_ma и период moving_average_period. Для каждой свечи
  используется значение до её Close (тот же временной контракт, что у сигнала стратегии).
- Интеграция только в ma_reversal, перед открытием. Закрытие старой позиции не блокируется.
- Стратегия и filter MA заново прогреваются на контракте; клоны/повторы не разделяют историю фильтра.
- Включённые параметры участвуют в identity независимо от выбранных частей непустого key.
  Отключённые поля не меняют прежние key/params/fingerprint. Пустой key сохраняет запрет persistence.
- Неверное имя/тип/окно, применение к другому варианту — ошибка валидации до расчёта сделки.

## Владельцы и риски
offline-trading/r01 — фильтрация решения об открытии; report-metrics/r01 — потребление прежних
формул и публикации, без изменения денег/схемы. filters не импортирует trading_system:
направление и цены — типы store, MA — входной snapshot. Filter не читает БД/будущие цены.
Чужой filters/t.go и пользовательский default YAML не изменяются.
История MA хранится только при активном фильтре и освобождается при переходе контракта.

## Работа
- [x] Stateless интерфейс/фабрика фильтра ma_hold и проверка временного окна.
- [x] Независимый filter MA, конфиг и интеграция ma_reversal, совместимость identity.
- [x] Unit-тесты и интеграционные тесты через настоящие cache/TS с fake store, YAML-пример.
- [x] Каталог вариантов и запись backlog.

## Проверки и ограничения
go test -mod=readonly -race на filters и simple (кроме двух прежних исключений): 77 PASS;
на trading_system -run '^Test(AdaptMetricsConfig|ComputeResultFingerprint|GetIdempotencyKey|NewConfigGenerateKey|MetricRate|ExecutionSummary)': 47 PASS;
на scenario -run '^TestFuturesSimple': 2 PASS. Итого 126 tests/subtests PASS, 0 SKIP в выполненных наборах.
Build CLI с -o /private/tmp/ma-open-filter-cli: exit 0; бинарник не запускался.
golangci-lint run --modules-download-mode=readonly --timeout=5m на filters/simple/trading_system:
FAIL, 109 прежних diagnostics, новых 0 по file/message. Обязательный ./... lint также выполнен:
FAIL на прежнем дубликате ConvertData в незакоммиченном data_converter.go, эти файлы не менялись.
Scoped diff --check PASS. Evidence: /tmp/ma-open-filter-tests.jsonl,
/tmp/ma-open-filter-config-tests.jsonl, /tmp/ma-open-filter-scenario.txt,
/tmp/ma-open-filter-lint.txt, /tmp/ma-open-filter-lint-all.txt.
Одно первоначальное замечание testifylint в новом тесте исправлено без изменения oracle.
Ключевые oracle: SMA/EMA фильтра меняют допуск на одной и той же сигнальной MA;
свеча на левой границе запрещает вход даже при подходящей текущей свече;
недостаточный прогрев/пропуск запрещают вход; закрытие старой позиции остаётся;
история контракта B не наследует A; изменённый clone не меняет повтор исходного TS.
Прежние VariantsPersistence/ConfigAndClone не запускаются: первый требует изолированной БД
(схема не меняется), второй привязан к пользовательскому default YAML. Не заявляются PASS.
MCP go_workspace запрошен с master, но ответил другим checkout futures-simple:
семантическая диагностика master NOT_RUN, используется Go toolchain по сохранённым файлам.
Рабочая БД не используется. Коммит не запрошен.
