# T-91: Вариант FuturesSimple last_day_reverse
Flow: short-task-flow
Инструкция: .claude/prompts/short-task-flow.md
Статус: IMPLEMENTATION_COMPLETE; обязательный lint FAIL на прежнем baseline, новых замечаний нет.
Baseline: b673c86 + WIP; снимки изменяемых файлов: /tmp/ma-traversal-dir (before/).
Code checkout: основной master, по явному указанию пользователя.

## Результат и границы
last_day_reverse/1 использует Close вместо shortma и существующую MA вместо longma.
При смене стороны MA заменяет вход единственной дневной сделки, без фиксации промежуточного
P/L. Первый вход не считается переворотом; metadata.intraday_reversals считает замены.
Окно задают open_deal_time/close_deal_time, через полночь разрешено. Равенство не меняет вход.
Close сравнивается с MA предыдущих завершённых свечей (как у ma_reversal).
Прежние ma_reversal/1 и daily_window/1 сохранены; публикация, cache policies, формулы отчётов,
БД, реальный робот и основной YAML сохраняет пользовательские параметры; прежнее имя варианта в нём переименовывается. Коммит не запрошен.

## Приёмка и риски
- Первый сигнал после начала цикла, long/short и повторные пересечения выбирают последний вход.
- Только итоговая сделка меняет капитал/комиссию; размер и MFE/MAE/Bars относятся к последнему входу.
- На свече закрытия сначала закрытие; конец контракта/ряда закрывает позицию без новой точки входа.
- Счётчик обнуляется на следующую сделку, равенство и одинаковая сторона его не увеличивают.
- Вариант получает отдельную identity, неподдерживаемая ревизия/невалидная MA отвергаются.
Домены offline-trading и report-metrics: сохранены экономика deals и граница publisher.
Ретроспективный выбор входа явно подтверждён пользователем; не имитировать сделки за отброшенные входы.
Для замены с недоступным размером возвращается ошибка без частичного результата.

## Работа
- [x] Независимые MA-алгоритмы, отдельный registry adapter last_day_reverse/1, конфиг/валидация.
- [x] Тесты выбора последнего входа, equality, short, комиссии, размеров, счётчика,
  переноса через полночь, совпадения времён, закрытия, identity и cancel.
- [x] Пример несохраняющего конфига и каталог вариантов.

## Проверено и осталось
`go test -mod=readonly -race ./internal/trading_system/backtests/futures/simple
-skip '^TestFuturesSimple(VariantsPersistence|ConfigAndClone)$' -count=1 -json`: 51 PASS,
0 SKIP в выполненном наборе. Persistence не запускался (схема/публикация не менялись);
старый ConfigAndClone исключён: привязан к значениям пользовательского default YAML.
Первичный oracle комиссии исправлен по factory: absolute_commission начисляется один раз на контракт.
`golangci-lint run --modules-download-mode=readonly --timeout=5m ./internal/trading_system
./internal/trading_system/backtests/futures/simple`: FAIL, 109 прежних diagnostics;
сравнение с исходным кодом по file/message: новых 0. Отключения проверок не добавлены.
MCP go_workspace(master) вернул другой checkout futures-simple, контекст не подтверждён:
семантическая диагностика master через эту MCP-сессию NOT_RUN; изменения проверены Go toolchain.
Evidence: /tmp/ma-traversal-tests.jsonl, /tmp/ma-traversal-lint-{before,after}.txt.
Рабочая БД не использовалась, несвязанный WIP сохраняется.

`go test -mod=readonly -race ./internal/scenario -run '^TestFuturesSimple' -count=1`: 2 PASS.
Итого 53 tests/subtests PASS в выполненных наборах. `go build -mod=readonly -o
/private/tmp/ma-traversal-cli ./cmd/app/trading_system/futures/futures_simple`: exit 0.
Binary не запускался. Scoped diff --check PASS; общий diff --check содержит прежнюю пустую
строку EOF в пользовательском default YAML, пустая строка сохранена; актуализировано только имя варианта и его комментарий.

## Уточнение: самостоятельные стратегии и переименование
По указанию пользователя ma_traversal заменён на last_day_reverse, без runtime-алиаса.
Общий executeMovingAverage и флаг режима удалены. maReversalV1.execute восстановлен
из HEAD: тело метода побайтно совпадает с прежней реализацией; отдельный файл
futures_simple_ma_reversal_v1.go. Уточнение пользователя: при совпадении open/close
reversal сохраняет позицию до смены сигнала. Новый алгоритм lastDayReverseV1.execute
полностью самостоятельный, со своим position/state. Общими остаются индикатор и deals execution.
Исходные файлы перед разделением: /tmp/split-ma-dir.
Тесты reversal перенесены в futures_simple_ma_reversal_v1_test.go;
last_day_reverse — в futures_simple_last_day_reverse_v1_test.go. Парные тесты на одинаковом
ряде доказывают сохранение первоначального long-входа у reversal и замену на short у второго.
Актуальные проверки: 53 tests/subtests PASS в simple, 2 scenario PASS, все с race.
Те же два старых теста ConfigAndClone/VariantsPersistence не запускались по указанным выше причинам.
Lint на trading_system и simple: 109 прежних diagnostics; после нормализации переименованных
путей новых 0. Evidence: /tmp/split-ma-tests.jsonl, /tmp/split-ma-scenario.txt,
/tmp/split-ma-lint.txt. Рабочая БД не использовалась; коммит не выполнялся.
