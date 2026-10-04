# Доработки t-39 после финальной верификации

Источник: `final-verification.md` от 2026-09-30.

## Задача: Исправить datasource account-переменной в существующих dashboard

Статус: `NOT_STARTED`

### Проблема

В файлах:

- `deploy/observability/grafana/dashboards/robots-overview.json`;
- `deploy/observability/grafana/dashboards/robots-health.json`

переменная `$account` использует datasource UID `${DS_PROMETHEUS}`, однако переменная
`DS_PROMETHEUS` в этих dashboard отсутствует. Панели используют существующий datasource UID
`finam-prom`, поэтому query `label_values(trading_account_equity, account)` может не выполниться,
а account-filter панелей останется без значения.

### Требуемое исправление

- Привязать переменную `$account` к реально существующему datasource `finam-prom` либо добавить
  корректно объявленную datasource-переменную и использовать её во всех связанных местах.
- Сохранить account matcher во всех затронутых PromQL.
- Проверить JSON и фактическую согласованность datasource UID переменных и панелей.

### Покрытие

- `AC-HAPPY.21`.
- Constraints: раздел «Grafana».

### Проверка

- `python3 -m json.tool` для обоих dashboard.
- Проверка `templating.list`: datasource переменной `$account` разрешается в существующий UID.
- Review всех PromQL: затронутые robot-scope series содержат `{account="$account"}`.

## Задача: Перевести robot-scope metric helpers на явный первый label account

Статус: `NOT_STARTED`

### Проблема

В `TradeLensMetrics`, `PriceStreamMetrics`, `HealthRegistry`, robot-части `PanicMetrics` и
`SupervisorMetrics` account добавлен через `ConstLabels`. Их фабрики не принимают `accountID`, а
emit/cleanup-пути продолжают использовать старые аргументы `WithLabelValues`/`DeleteLabelValues`.
`NewMetrics` при этом допускает отсутствие account через variadic-параметр.

Экспозиция Prometheus содержит account, но это не выполняет зафиксированный контракт: account должен
храниться в конкретном helper, быть первым динамическим label и первым аргументом полного label-set во
всех emit/delete путях. Текущие тесты проверяют только отсортованный текст экспозиции и не выявляют
такое отклонение.

### Требуемое исправление

- Сделать `accountID` обязательным аргументом фабрик `NewTradingRecorder`, `NewTradeLensMetrics`,
  `NewPriceStreamMetrics`, `NewHealthRegistry`, `NewPanicMetrics`, `NewSupervisorMetrics`.
- Хранить `accountID` внутри каждого helper.
- Задать Vec labels как `{"account", ...}` без `ConstLabels` для всей обязательной robot-scope матрицы.
- Передавать `accountID` первым аргументом во всех `WithLabelValues` и `DeleteLabelValues`.
- Reconcile errors перевести в account-scoped Vec, сохранив публичную сигнатуру emitter-метода.
- Сделать process account обязательным в `NewMetrics`, исключив пустой/variadic контракт.
- Обновить DI и все вызовы конструкторов.
- Добавить тесты, проверяющие полный набор labels и cleanup; тесты должны падать при отсутствии account
  в первом аргументе хотя бы у одной метрики обязательной матрицы.
- Не добавлять account к глобальным recovery/replay/shared/run/status/start-attempt/restart метрикам.

### Покрытие

- `AC-HAPPY.12`.
- `AC-HAPPY.14`.
- `AC-HAPPY.21`.
- `AC-EDGE.6`.
- Constraints: разделы «Добавление `{account}` в существующие» и «Тестирование».

### Проверка

- `go test -race ./internal/monitoring/...`.
- `go test -race ./internal/di/... ./cmd/trading_robot`.
- Проверка DI: один process account передаётся во все metric helpers.
- Проверка, что глобальные метрики сохранили прежние label-set.
