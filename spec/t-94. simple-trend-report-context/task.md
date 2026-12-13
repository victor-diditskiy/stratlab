# T-94: Контекст консольных метрик SimpleTrend
Flow: short-task-flow
Инструкция: .claude/prompts/short-task-flow.md
Статус: IMPLEMENTATION_COMPLETE / прежний lint baseline, не PASS.
Code checkout: основной master. Baseline: b673c86 + пользовательский WIP.
Исходный main: /tmp/simple-trend-summary-dir/main.go.before.

## Причина и результат
В simple_trend пользователь добавил WriteExecutionSummary, но запуск оставался через
обычный TSExecutor.Execute. При saving=false/false нет Execution и не формируется ReportConfig,
поэтому summary корректно отказывает: report context is required for execution summary.
CLI теперь использует TSExecutor().WithReportOutput(): календарь и контекст рассчитываются
также для несохраняющего прогона. Торговая стратегия и флаги сохранения не меняются.
FuturesSimple CLI уже использовал этот режим; его менять не требовалось.
Домены offline-trading/report-metrics: прежние канонические calculator и calendar snapshot.

## Приёмка и проверки
- [x] Включена подготовка контекста для simple_trend; прежние правки вывода сохранены.
- [x] TestExecutionSummaryContextThroughExecutor воспроизводит исходную ошибку без режима
  отчёта и проверяет успешную сводку с WithReportOutput при пустых persistence stores.
- [x] go test -mod=readonly -race ./internal/trading_system -run '^TestExecutionSummary'
  -count=1: PASS (3 теста: несохраняющий, сохранённый/повторный и фактический executor context).
- [x] go build -mod=readonly -o /private/tmp/simple-trend-summary-cli
  ./cmd/app/trading_system/futures/simple_trend: exit 0. Бинарник не запускался.
- [x] golangci-lint run --modules-download-mode=readonly --timeout=5m на simple_trend CLI
  и trading_system: FAIL, 110 прежних diagnostics; в новом тесте и изменённой строке новых нет.
  109 совпадают с предыдущим baseline; ещё один — прежний unchecked DB.Close в CLI.
- [x] Scoped diff --check PASS. Тесты используют фейки, рабочая БД не используется.
MCP в этом треде возвращает другой checkout futures-simple вместо master:
семантическая диагностика master NOT_RUN, код проверен Go toolchain.
Evidence: /tmp/simple-trend-summary-tests.txt, /tmp/simple-trend-summary-lint.txt.
Коммит не запрошен и не выполнялся.
