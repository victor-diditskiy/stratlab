# T-89: Разнести реализации фьючерсных бэктестов по пакетам
Flow: short-task-flow
Инструкция: .claude/prompts/short-task-flow.md
Статус: COMPLETE — с принятым исключением по прежнему lint/typecheck baseline.
Baseline: b4cf339; исходные Go-файлы и spec WIP: /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/futures-move-jzimgjg1.

## Результат и границы
Перенести реализации FuturesSimple и FuturesUniversalClassic в backtests/futures/simple
и backtests/futures/universal_classic. Общие конфиги и интерфейсы остаются в trading_system
по образцу остальных backtests. Конфиги, ключи, сделки, ошибки и публикация сохраняют поведение.
Ошибка пустого календаря, БД, миграции, коммиты и merge в эту задачу не входят.

## Приёмка
- Реализации и их тесты находятся в новых пакетах; прежних реализаций в корне нет.
- CLI, DI, scenario, multi_strategy и сравнения компилируются с новыми импортами.
- MA/daily_window, Classic, клонирование, идентичность и отказные сценарии сохраняются.
- Общий алгоритм Classic/daily_window и исполнитель сделки не дублируются; циклов импортов нет.

## Связи и риски
Домены offline-trading/r01: OFFLINE-REQ-001/002/003/004/005; scenario-research/r01;
report-metrics — потребление прежнего publisher, без изменения формул и транзакций.
Постоянные обязанности прочитаны по contracts/README.md и maintenance.md; нормы не меняются.
Общая дневная логика принадлежит universal_classic; private execution разделяется через
backtests/futures/internal/execution. Риски: приватные зависимости тестов, относительные YAML
пути, identity normalization и совпадение MA/Classic factory semantics.

## Работа
- [x] Перенести реализации и общий исполнитель, обновить callers.
- [x] Проверить целевые тесты, сборку consumers, lint и итоговый diff; ограничения ниже.
- [x] Обновить каталог вариантов; задача и собственная дельта backlog синхронизированы в основной checkout без изменения index.

## Проверено и осталось
- `go test -mod=readonly -race ./internal/trading_system/backtests/futures/{simple,universal_classic} -skip '^TestFuturesSimpleVariantsPersistence$' -count=1 -json`: 51 PASS.
- Перенесённый `TestFuturesSimpleVariantsPersistence`: отдельно собранный `go test -race -c` бинарник,
  PostgreSQL UTF-8 на 127.0.0.1:56389, отдельная *_test БД: 3 PASS (тест + 2 подтеста).
  Первый запуск SQL_ASCII не прошёл seed из-за байтовой длины кириллицы; исправлена только среда.
  Тестовый сервер остановлен. Основная БД не использовалась.
- `go test -mod=readonly -race ./internal/scenario -run '^TestFuturesSimple' -count=1 -json`: 2 PASS.
- `go test -mod=readonly -race ./internal/trading_system -run '^Test(AdaptMetricsConfig|ComputeResultFingerprint|GetIdempotencyKey|NewConfigGenerateKey|MetricRate)' -count=1 -json`: 44 PASS.
- Итого 100 tests/subtests PASS, 0 SKIP в выполненных наборах.
- `go build -mod=readonly ./internal/di ./internal/scenario ./internal/trading_system/... ./cmd/app/trading_system/futures/futures_simple ./cmd/app/trading_system/futures/futures_universal_classic ./cmd/strategy_comparison_tests/futures_universal_classic`: exit 0.
- `golangci-lint run --modules-download-mode=readonly --timeout=5m ./...`: FAIL (старые typecheck в feature_importance).
- Та же команда на trading_system, новых пакетах, multi_strategy, scenario, di и обоих CLI:
  249 прежних замечаний; сравнение file/message с исходным снимком с учётом переноса: новых 0.
- Включение comparison-пакета с тестами выявляет прежний `unknown field Size` в main_test.go:32.
  Обе проблемы компиляции воспроизведены на исходном снимке. Рабочий comparison-код собирается.
- Проверены diff, whitespace, отсутствие старых imports; конфиги YAML и торговые алгоритмы не изменены.
- Evidence: /tmp/futures-move-{unit-final,scenario-final,config-final}.jsonl;
  /tmp/futures-move-persistence.txt; /tmp/futures-move-build-result.txt;
  /tmp/futures-move-lint-{baseline,valid-final,all-final}.txt.

## Ограничение приёмки: прежние lint/typecheck ошибки
Общий lint не доказывает чистоту всего репозитория: feature_importance использует nullable метрики
как значения, comparison-тест использует удалённое поле Size. Это подтверждено до переноса.
Последствие — общий зелёный lint недоступен, хотя изменённая производственная область собирается,
новых замечаний в компилируемой области нет и целевые проверки проходят.
Минимальный вариант — отдельное принятие baseline для T-89: плюс узкая поставка, минус красный
общий lint, риск сохранения старых дефектов. Исключение SL-88 автоматически не переносится.
Полное исправление — отдельная задача по nullable consumers, тесту сигнала и lint baseline:
плюс восстановление общей проверки, минус расширение объёма; риск изменения иных потребителей
требует их регрессии. Второй вариант — самостоятельная последовательная очистка этих владельцев
с временной приёмкой только подтверждённой области T-89; сохраняет границы, но общий gate остаётся красным.
Рекомендация: вынести прежние дефекты отдельно; не отключать линтер и не объявлять его PASS.
Коммит и локальный merge разрешены пользователем 2026-11-15. Исключение по описанному baseline принято поручением «закомит ьи влей в мастер»; lint остаётся FAIL, новых замечаний нет. Push не разрешён.

## MCP gopls при финальной сверке инструкций master
`go_workspace(dir=/Users/victordiditskiy/orca/workspaces/share_analyzer/futures-simple)` подтвердил
корень и module github.com/victor-diditskiy/finam-downloader; HEAD b4cf339 + WIP этой задачи.
`go_file_context` нового simple/futures_simple.go подтвердил связи с общими конфигами,
интерфейсами, cache и deals. `go_diagnostics(files=изменённые Go-файлы, включая тесты)` — ERROR,
не PASS: зависимости pq/testify/yaml не загружены, часть диагностик ссылается на старые
trading_system.FuturesSimpleTS/FuturesUniversalClassicTS, которых в текущих callers на диске нет.
Точная причина рассинхронизации серверного состояния не установлена; результат не используется
как доказательство ошибки нового кода или успешной проверки. Сборка и тесты проверили сохранённые файлы.
Настройки MCP и зависимости ради проверки не менялись.
