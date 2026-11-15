# T-90: Основные метрики прогона в консоли
Flow: short-task-flow
Инструкция: .claude/prompts/short-task-flow.md
Статус: COMPLETE с принятым прежним lint baseline при поручении немедленной поставки.
Baseline: 0886fa1; исходные файлы и снимки WIP: /tmp/run-summary-dir.

## Результат и приёмка
После строки «Всего сделок» оба фьючерсных CLI выводят построчно общую и годовую доходность,
avg_profit_percent, max_drawdown_percent, max_drawdown_period (дни), recovery_factor.
Доли умножаются на 100 только для вывода; NULL → н/д, известный ноль сохраняется.
Сохранённый/повторный прогон читает свой general report; несохраняющий использует общий
канонический calculator. WithReportOutput обеспечивает снимок календаря и не пишет CSV.
Домены: offline-trading, report-metrics, user-interfaces; формулы и граница публикации сохранены.

## Работа и проверка
- [x] Общий formatter/reader и канонический расчёт без записи; подключение обоих CLI.
- [x] go test -mod=readonly -race ./internal/trading_system -run '^TestExecutionSummary' -count=1: PASS (2 теста).
- [x] go test -mod=readonly -race ./internal/trading_system/report -run '^TestT67(CanonicalReport|EmptyReportAndInvalidEquity|CSVFractionAndNullablePresentation)$' -count=1: PASS.
- [x] go build -mod=readonly на обоих CLI: exit 0; приложения и рабочая БД не запускались.
- [x] golangci-lint run --modules-download-mode=readonly --timeout=5m на trading_system,
  report и обоих CLI: FAIL, 193 прежних замечания; сравнение с исходным снимком: новых 0.
- [x] go_workspace подтвердил выбранный checkout. go_file_context executor прочитан.
  go_diagnostics изменённых calculator/helper/test: ERROR no package metadata; не PASS.
  MCP не используется как доказательство корректности; сохранённые файлы проверены Go toolchain.
- [x] Итоговый diff и whitespace просмотрены. Коммит и локальный master разрешены пользователем.

## Ограничения
Прежний lint остаётся красным, исправление чужих замечаний выходит за scope.
193 baseline diagnostics приняты только для этой поставки поручением «залей изменения сразу в мастер».
Рабочая БД не изменяется; тесты с фейком report reader и локальным calculator.
Пустой календарь обрабатывается по существующему контракту calculator; эта задача не чинит его.
