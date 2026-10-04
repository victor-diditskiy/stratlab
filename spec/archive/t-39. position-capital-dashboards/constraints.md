# Ограничения: Метрики позиций/капитала + учёт accountID в существующих (t-39)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Метрики/схема `trading_*` → .claude/skills/domain/robot-metrics.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

**account-stream (новые account-метрики):**
- ОБЯЗАН: `internal/account_stream/reducer.go` — эмиссия gauge ДО раннего выхода на дедупе (`process`),
  сид gauge при гидрации (`hydrate`), preload-карта `normalized trade_code → {supertype, price_step}` +
  lazy reload не более одного раза на неизвестный символ, negative set, duplicate detection, расчёт `notional`,
  нулевая ступенька и идемпотентный Stop cleanup → AC-HAPPY.1-9/15/20, AC-EDGE.1-5/7/9/10, AC-ERR.1-3/5/6.
- ОБЯЗАН: в `internal/account_stream/reducer.go` определить отдельный узкий `AccountStateMetrics` и
  `nopAccountStateMetrics`; транспортный `AccountStreamMetrics` в `account_stream_provider.go` НЕ расширять
  бизнес-gauge методами → AC-HAPPY.1-9/15.
- ОБЯЗАН: условные branch-gauge синхронизировать как полный срез: FORTS удаляет maintenance series,
  unset удаляет available_cash/margin_used/maintenance_margin через `DeleteLabelValues(account)` →
  AC-HAPPY.3, AC-EDGE.1.
- ОБЯЗАН: создать `internal/monitoring/account_state_metrics.go` — реализовать `GaugeVec` (equity/unrealized/
  available_cash/margin_used/maintenance_margin/state_timestamp_seconds {account}; position_notional {account,symbol}),
  регистрацию один раз через `Metrics.NewAccountStateMetrics(accountID)`, методы `Set*`, `SetPositionNotional`,
  `ClearPositionNotional` → AC-HAPPY.1-9/15, AC-EDGE.5/7/9.
- ОБЯЗАН: использовать `TradeCode`, `PriceStep`, `Supertype`; для futures принять `step_price=1`. При отсутствии
  `PriceStep` либо значении NaN/±Inf/`<=0` notional не эмитится. Поле `StepPrice` в T-39 не добавляется →
  AC-HAPPY.4/5/20, AC-EDGE.3/4.
- ОБЯЗАН: `internal/store/account_event_store.go` — при self-heal ставить `AccountSnapshot.CalculatedAt =
  AccountEvent.OccurredAt`, не `time.Now()`; live `process` использует один `receivedAt` и для freshness,
  и для event/snapshot → AC-HAPPY.15, AC-EDGE.12.

**PositionBook (`trading_position_size`):**
- ОБЯЗАН: `internal/trading_robot/position/book.go`, `facade.go`, `trade_apply.go`, `trade_recovery.go`,
  `book_recovery.go`, `order_apply.go` и новый `internal/monitoring/position_metrics.go` — метрик-хелпер
  для gauge `trading_position_size{account,
  robot, symbol}`; единственный автор `syncPositionSizeMetric` после мутации канонического held-state;
  закрытие обязательно эмитит `Set(0)`, `ApplyTrade` не становится вторым автором →
  AC-HAPPY.10/11, AC-EDGE.13.
- ОБЯЗАН: `account` зашить в инстанс метрик-хелпера книги при конструировании (единый приём треб. 17) →
  AC-HAPPY.12. Публичная очистка имеет контракт `ClearRobot(robot)`; полный
  `DeleteLabelValues(account, robot, ...)` собирается внутри из зашитого `account`.

**Добавление `{account}` в существующие:**
- ОБЯЗАН: `internal/monitoring/metrics.go` — `NewTradingRecorder(accountID)`; `trading_robots_open_positions/
  closed_positions` → `GaugeVec{account}` с константным лейблом текущего счёта в `Collect()` →
  AC-HAPPY.12/13, AC-EDGE.6.
- ОБЯЗАН: `internal/monitoring/trade_lens_metrics.go`, `price_stream_metrics.go`, `health_registry.go`,
  `panic_metrics.go`, `supervisor_metrics.go` — `account` первым лейблом; конструкторы принимают `accountID`
  (сигнатуры эмиттер-методов НЕ меняются) → AC-HAPPY.12, AC-HAPPY.14, AC-EDGE.6.
- ОБЯЗАН: для robot-scope матрицы не использовать `ConstLabels`; Vec labels начинаются с `account`,
  helper хранит `accountID`, а emit/delete вызываются с полным набором `accountID, ...`. `NewMetrics` и все
  перечисленные helper-фабрики принимают обязательный `accountID` → AC-HAPPY.12/14, AC-EDGE.6.
- ОБЯЗАН: `internal/monitoring/supervisor_metrics.go` — включить `account` в reconcile-метрики
  (`trading_reconcile_runs_total`, `trading_reconcile_duration_seconds`, и `trading_reconcile_errors_total`
  — он был плоским Counter, станет account-скоуп) → AC-HAPPY.14, AC-EDGE.6.

**DI:**
- ОБЯЗАН: `internal/di/robot_process.go` (+ при необходимости `factory.go`/`container.go`) — прокидка
  `accountID` в конструкторы метрик-инстансов; создание/провязка preload-карты и account-stream метрик →
  AC-HAPPY.1-15.
- ОБЯЗАН: `cmd/trading_robot/main.go` — на shutdown сначала остановить `AccountStreamProvider` (прекратить
  новые кадры), затем `AccountReducer.Stop()` (дренирование + cleanup); обратный порядок создаёт send после Stop →
  AC-EDGE.9, AC-ERR.6.

**Grafana:**
- ОБЯЗАН: `overview.json`, `robots-overview.json`, `robots-health.json` и обе копии T-34 dashboard проверить и
  синхронно обновить под `{account}`; новые дашборды «Позиции и утилизация» и
  «Капитал» — новыми файлами в `deploy/observability/grafana/dashboards/` (источники equity/unrealized/available_cash,
  `$capital_offset=1d/7d/30d` (default 7d), instant Stat через `last_over_time(...[1h] offset ...)`, freshness,
  `$account`, защита деления на equity=0) → AC-HAPPY.16/18/19/21, AC-EDGE.8/11, AC-ERR.4.
- ОБЯЗАН: datasource переменной `$account` должен разрешаться в фиксированный UID из того же dashboard
  либо в объявленную datasource-переменную; ссылка на отсутствующую `${DS_PROMETHEUS}` запрещена → AC-HAPPY.21.
- ОБЯЗАН: `deploy/observability/docker-compose.yml` — Prometheus retention `365d`; volume `prometheus_data`
  персистентный, ёмкость контролируется эксплуатационно. Time range Grafana и `$capital_offset` независимы;
  rolling query требует истории `range + offset` → AC-HAPPY.17, AC-EDGE.11.

### Компоненты
- ОБЯЗАН: аккумуляция `notional` — для каждой позиции рассчитать знаковый денежный вклад с её собственным
  `current_price`, просуммировать вклады по нормализованному символу и только затем взять модуль:
  `|Σ(qtyᵢ×current_priceᵢ/price_stepᵢ×1)|` для фьючерса,
  `|Σ(qtyᵢ×current_priceᵢ)|` для акции. Агрегированную `current_price` не вычислять → AC-HAPPY.4/5/9.
- ОБЯЗАН: нормализация символа — стрип `@`-суффикса приёмом `internal/di/last_day_gate.go`
  (`strings.IndexByte(symbol, '@')`) в обоих новых metric-путях → AC-HAPPY.8.
- ОБЯЗАН: `trading_position_notional` — при уходе символа сначала `Set(0)`; delete только при поздней cleanup.
- ОБЯЗАН: поздняя cleanup — `AccountReducer.Stop()` после остановки приёма/дренирования вызывает
  `ClearPositionNotional(account)`; это не заменяет нулевую ступеньку закрытия.
- ОБЯЗАН: unrealized эмитится для любой ветки; available_cash — из активной MC/FORTS-ветки; margin_used —
  `MC.InitialMargin` либо `FORTS.MoneyReserved`; maintenance_margin только MC → AC-HAPPY.2/3, AC-EDGE.1.
- ОБЯЗАН: `trading_position_size` — это held (подтверждённый открытый объём), БЕЗ in-flight `pending` →
  AC-HAPPY.10/11.
- ОБЯЗАН: регистрация НОВЫХ коллекторов — ровно один раз на процесс в общий реестр `m.reg.MustRegister`
  (дубли → panic), по образцу существующих `New...` в `internal/monitoring` → AC-HAPPY.1-5 (сбор без дублей).
- НЕ ДОЛЖЕН: добавлять фоновый ticker reload securities или DB lookup на каждую позицию каждого кадра;
  допустимы preload и один lazy reload на нормализованный неизвестный символ → AC-EDGE.4, AC-ERR.5.
- НЕ ДОЛЖЕН: добавлять `account_id` в `finam_positions`, `StepPrice` в store либо multi-venue key в T-39 —
  single-account, `step_price=1` и single-venue приняты требованиями 16/26.

### Тестирование
- ОБЯЗАН (unit, без БД): `reducer_test.go` — формулы notional (фьючерс с step_price=1/акция/неизвестный/nil price_step),
  несколько записей одного символа с различными `current_price`, встречными знаковыми `quantity` и перестановкой порядка,
  эмиссия до дедупа, сид при гидрации, stale-чистка, net-агрегация, нормализация символа, MC/FORTS mapping
  cash/margin_used, duplicate trade_code, lazy reload/negative set и Stop cleanup →
  AC-HAPPY.1-9/15/20, AC-EDGE.1-5/7/9/10, AC-ERR.1-3/5/6.
- ОБЯЗАН (unit, без БД): `book_test.go`/`order_apply_test.go`/`book_recovery*_test.go`/
  `trade_recovery_test.go`/`trade_apply_test.go` — `trading_position_size` знак/значение при
  open/close/order-state/restore/reconcile/rollback, единственный автор и отсутствие записи при изменении
  только pending без мутации held-state → AC-HAPPY.10/11, AC-EDGE.13.
- ОБЯЗАН (unit): `metrics_test.go`/`health_registry_test.go`/`supervisor_metrics_test.go`/`price_stream_metrics_test.go`/
  `trade_lens_metrics_test.go`/`panic_metrics_test.go` — `account` первым лейблом; очистка серий под `{account,...}`;
  open/closed с константным account; reconcile `{account}` → AC-HAPPY.12-14, AC-EDGE.6.
- ОБЯЗАН: каждый ряд матрицы требования 16 проверить точным набором и порядком labels; тесты должны падать
  при пропуске `account` хотя бы у одной перечисленной метрики или cleanup/reset-пути → AC-HAPPY.12/14/21.
- ОБЯЗАН (unit): новый `account_state_metrics_test.go` — набор GaugeVec/лейблы, Set(0),
  `ClearPositionNotional`/идемпотентность → AC-HAPPY.1-5/15, AC-EDGE.5/7/9, AC-ERR.6.
- ОБЯЗАН: валидировать JSON/PromQL новых и затронутых dashboard, `$account`, `$capital_offset`, N/A без history,
  деление на zero и compose retention → AC-HAPPY.16-19/21, AC-EDGE.8/11, AC-ERR.4.
- НЕ ОБЯЗАН: интеграционных store-тестов на новые account-метрики (метрики не пишут в БД); AC-HAPPY.7 можно
  покрыть на reducer-интерфейсах unit-тестом с гидрированным snapshot либо
  `reducer_integration_test.go` за `TEST_DATABASE_URL` (только тестовая БД).

## Область изменений
Создать:
- `internal/monitoring/account_state_metrics.go`, `internal/monitoring/account_state_metrics_test.go`
- `internal/monitoring/position_metrics.go`, `internal/monitoring/position_metrics_test.go`
- `deploy/observability/grafana/dashboards/positions-utilization.json`
- `deploy/observability/grafana/dashboards/capital.json`

Изменить:
- `internal/account_stream/reducer.go`
- `internal/monitoring/metrics.go`, `trade_lens_metrics.go`,
  `price_stream_metrics.go`, `health_registry.go`, `panic_metrics.go`, `supervisor_metrics.go`
- `internal/trading_robot/position/book.go`, `facade.go`, `book_recovery.go`, `trade_apply.go`,
  `trade_recovery.go`, `order_apply.go`
- `internal/di/robot_process.go`, `internal/di/factory.go`/`container.go` (прокидка accountID, preload)
- `internal/store/account_event_store.go`, `internal/store/account_event_store_test.go` (freshness self-heal)
- `cmd/trading_robot/main.go`, `deploy/observability/docker-compose.yml`
- `deploy/observability/grafana/dashboards/{overview,robots-overview,robots-health}.json`
- обе копии `t-34-trade-stream-metrics.json` в `deploy/grafana/dashboards/` и
  `deploy/observability/grafana/dashboards/`
- соответствующие `*_test.go` перечисленных Go-компонентов

Не трогать (причина):
- `trading_robots`, `trading_robots_status`, `trading_runs_status/finished_total`, `trading_db_up`,
  `trading_collect_errors_total`, `trading_trade_recovery_*`, `trading_trades_replayed_total`,
  `trading_robot_start_attempts_total`/`trading_robot_restart_total`, shared-паника — глобальные → требование 20.
- `order_stream_metrics.go`/`trade_stream_metrics.go` — уже атрибутируются по `{account}` → требование 20.
- `store.positions` и миграции — `account_id` не вводится; open/closed получают account процесса → требование 16.
- `internal/store/securities.go` и миграции — `StepPrice` не добавляется; используется константа 1 → требование 26.
- Публичные сигнатуры эмиттеров не менять; account зашит в инстанс → требования 17–18.
