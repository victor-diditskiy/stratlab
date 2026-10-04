# Финальная верификация t-39

Дата: 2026-09-30

Итог: **НЕ ГОТОВО К ЗАКРЫТИЮ — требуются доработки**.

Проверены `proposal.md`, `requirements.md`, `acceptance_criteria.md`, `constraints.md`, план и checkpoint-файлы,
весь затронутый production-код, тесты и dashboard/compose-артефакты. Файл `fixes-and-updates.md` отсутствует,
поэтому дополнительных задач из него нет.

## Замечания

### 1. MAJOR — account template сломан в двух существующих dashboard

Файлы:
- `deploy/observability/grafana/dashboards/robots-overview.json`
- `deploy/observability/grafana/dashboards/robots-health.json`

В обоих dashboard переменная `account` объявлена с datasource UID `${DS_PROMETHEUS}`, но переменная
`DS_PROMETHEUS` в их `templating.list` отсутствует. Сами панели этих dashboard используют фиксированный UID
`finam-prom`. В результате Grafana не может гарантированно выполнить `label_values(...)`, `$account` остаётся
неразрешённым и все добавленные account-filter запросы становятся пустыми/нерабочими.

Нарушены: **AC-HAPPY.21**, constraints «Grafana».

Исправление: использовать для `account` существующий datasource `finam-prom` либо добавить и корректно
провязать `DS_PROMETHEUS` в оба dashboard. Затем проверить загрузку переменной и все PromQL.

### 2. MAJOR — обязательный контракт первого динамического label и конструкторов не реализован

Файлы:
- `internal/monitoring/trade_lens_metrics.go`
- `internal/monitoring/price_stream_metrics.go`
- `internal/monitoring/health_registry.go`
- `internal/monitoring/panic_metrics.go`
- `internal/monitoring/supervisor_metrics.go`
- `internal/monitoring/metrics.go`

Для большей части матрицы `account` добавлен через `prometheus.*Opts.ConstLabels`, а публичные фабрики остались
без `accountID`: `NewTradeLensMetrics()`, `NewPriceStreamMetrics()`, `NewHealthRegistry()`, `NewPanicMetrics()`,
`NewSupervisorMetrics()`, `NewTradingRecorder()`. Очистка продолжает вызывать старые формы
`DeleteLabelValues(robot, ...)`; account в них не является первым аргументом. Кроме того, `NewMetrics` сделан
variadic и допускает пустой account, что ослабляет обязательный process-account контракт.

Экспозиция Prometheus функционально содержит `account`, но реализация не соответствует явно зафиксированному
приёму: account должен храниться в конкретном helper, конструктор helper принимает `accountID`, а каждый
`WithLabelValues`/`DeleteLabelValues` собирает полный набор с `account` первым.

Текущие тесты проверяют отсортованный текст экспозиции Prometheus и потому не падают при использовании
`ConstLabels`; обязательный порядок аргументов и полный cleanup label-set фактически не проверены.

Нарушены: **AC-HAPPY.12**, **AC-HAPPY.14**, **AC-EDGE.6**, **AC-HAPPY.21**; constraints
«Добавление `{account}` в существующие» и «Тестирование».

Исправление: перевести перечисленные helpers на явный `accountID` в экземпляре и динамические Vec labels
`{"account", ...}`; передавать account первым во всех emit/delete путях; сделать account обязательным в
конструкторах и добавить тест матрицы дескрипторов/cleanup, который выявляет отсутствие первого label.

## Подтверждённое соответствие

- AccountReducer эмитит gauge до дедупа, гидрирует их из snapshot timestamp, поддерживает MC/FORTS/unset,
  preload/lazy reload/negative set и notional с netting по символу.
- Futures `price_step` валидируется; `step_price=1`; неизвестные/неоднозначные инструменты пропускаются.
- Уход notional-серии даёт `Set(0)`, Stop очищает series; provider останавливается до reducer.
- PositionBook имеет единый `syncPositionSizeMetric`; held BUY/SELL, close zero, restore/reconcile/rollback
  покрыты тестами, pending-only путь не пишет gauge.
- Self-heal переносит `AccountEvent.OccurredAt` в `AccountSnapshot.CalculatedAt`.
- DI создаёт account/position helpers один раз и подключает их к reducer/book.
- Dashboard «Позиции и утилизация» разделяет margin/equity и notional/equity и защищает equity=0.
- Dashboard «Капитал» разделяет equity/cash/unrealized, показывает freshness и использует instant
  `last_over_time(...[1h] offset $capital_offset)`; default offset — 7d.
- Обе копии T-34 идентичны; JSON синтаксически валиден.
- Prometheus retention — 365d, `prometheus_data` — persistent volume.
- Глобальные recovery/replay/shared/run/status метрики не получили account.

## Валидация

- `go test -race ./internal/monitoring/... ./internal/account_stream/... ./internal/trading_robot/position/... ./internal/di/... ./cmd/trading_robot` — **PASS**.
- `python3 -m json.tool` для 7 dashboard-файлов — **PASS**.
- Идентичность копий T-34 (`cmp`) — **PASS**.
- `docker-compose -f deploy/observability/docker-compose.yml config` — **PASS**.
- `git diff --check` — **PASS**.
- `go build ./cmd/trading_robot` — **PASS**.
- `go build ./...` — **FAIL** на ранее существовавших несвязанных пакетах (`wlattner`, `fund_index`,
  `filtered_trend_v1`, `trading_robot_deprecated`, `trengin`); это не регрессия t-39, но общий build остаётся красным.

## Решение

Перейти к Шагу 7 «Доработки» и закрыть два замечания выше. После исправлений повторить финальную
верификацию затронутых AC и только затем считать t-39 готовой к закрытию.
