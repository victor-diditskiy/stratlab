# t-39. Метрики позиций/капитала + учёт accountID в существующих

Статус: **PROPOSAL УТОЧНЁН** (решения verification применены; реализация НЕ начата).

## Контекст и цель

Нужны дашборды:
1. Открытые позиции по роботам/символам (ступенчатая диаграмма, учёт закрытий).
2. Утилизация капитала — **две отдельные, несмешиваемые** метрики:
   - по **ГО** (фактически занятые брокером средства): `margin_used / equity` (обычно ≤ 100%);
   - по **позициям** (денежный номинал): для фьючерсов
     `Σ_symbols |Σ_positions(qtyᵢ × current_priceᵢ / price_stepᵢ × 1)| / equity`, для акций
     `Σ_symbols |Σ_positions(qtyᵢ × current_priceᵢ)| / equity` (может быть > 100%).
3. Текущий капитал с учётом открытых позиций (= equity).
4. Изменение капитала в разрезе счетов (номинал и %), период сравнения выбирается отдельно от time range
   Grafana; дефолт `$capital_offset=7d`, варианты `1d/7d/30d`.

Всё привязывается к **счёту (`accountID`)**. В архитектуре робот-процесс живёт на одном счёте,
поэтому существующие робот-скоуп метрики теряют измерение `account` — это и дорабатывается.

---

## 1. Новые метрики

### 1.1. Источник — account-stream редуктор (по счёту, `{account}`)

Ставятся из `AccountState` на каждый входящий кадр (не только на сохранение события — gauge всегда актуален).

| Метрика | Тип | Лейблы | Смысл | Формула/источник |
|---|---|---|---|---|
| `trading_account_equity` | Gauge | `{account}` | текущий капитал (включает незакрытые позиции) | `AccountState.Equity` |
| `trading_account_unrealized` | Gauge | `{account}` | нереализованный PnL | `AccountState.UnrealizedProfit` |
| `trading_account_available_cash` | Gauge | `{account}` | свободные средства | MC: `PortfolioMC.AvailableCash`; FORTS: `PortfolioFORTS.AvailableCash` |
| `trading_account_margin_used` | Gauge | `{account}` | средства, фактически занятые брокером под обеспечение | MC: `PortfolioMC.InitialMargin`; FORTS: `PortfolioFORTS.MoneyReserved` |
| `trading_account_maintenance_margin` | Gauge | `{account}` | минимальная маржа (WARN-уровень) | `PortfolioMC.MaintenanceMargin` |
| `trading_account_state_timestamp_seconds` | Gauge | `{account}` | время последнего полученного account-state | live: единый `receivedAt`; hydration: `AccountSnapshot.CalculatedAt` |
| `trading_position_notional` | Gauge | `{account, symbol}` | принятый расчётный номинал позиции (нетто по символу) | futures: `|Σ(qtyᵢ × current_priceᵢ / price_stepᵢ × 1)|`; shares: `|Σ(qtyᵢ × current_priceᵢ)|` |

`price_step` берётся из `store.Security.PriceStep`. Для текущего single-market торгового подхода принято
допущение `step_price = 1`; отдельное поле в `securities` не добавляется. Это осознанное модельное допущение,
а не подтверждённая универсальная денежная стоимость шага: при подключении инструмента с иным step price
формула и metadata должны быть пересмотрены отдельной задачей.

`price_step` валиден только при non-nil, finite и `>0`; иначе futures notional не эмитится. При смене
portfolio-ветки отсутствующие branch-gauge удаляются (`FORTS` удаляет maintenance, `unset` — все три),
чтобы Prometheus не сохранял stale-значения. При self-heal `CalculatedAt` наследует `OccurredAt` события.

> ⚠️ **Нормализация символа обязательна.** `Position.Symbol` в потоке счёта — вида `CRU6@RTSX` (с `@`-суффиксом
> борда), а `securities` ключуется чистым `trade_code` (`CRU6`). Наивный `FindBy(TradeCode="CRU6@RTSX")` → пусто →
> `notional=0` молча для каждой позиции фьючерса. Применять стрип `@`-суффикса — тот же приём, что в
> `internal/di/last_day_gate.go:24` (`strings.IndexByte(symbol,'@')`). Это **зависимость реализации** (не open-решение):
> без него метрика не работает.

> ⚠️ **Серии `{account,symbol}` надо чистить при закрытии.** Когда символ уходит из `AccountState.Positions`
> (позиция закрыта), stale-серия `trading_position_notional{account,symbol}` с последним ненулевым значением
> остаётся в GaugeVec навсегда → на дашборде «открытая позиция» и неограниченный рост кардинальности. На каждом
> кадре пересобирать набор живых `(account,symbol)`: сначала ставить ушедшим символам `0`, чтобы закрытие было
> видно точной ступенькой, а удалять серии позднее при очистке счёта/процесса.

Живые данные подтверждают `price_step`, но не денежную размерность. Пример `12.766 / 0.001 = 12766`
даёт число шагов, а не рубли; совпадение порядка величины недостаточно. Поэтому для фьючерса формула
считается принятой для текущего набора инструментов после умножения на константу `step_price=1`.

**Утилизации (вычисляются в Grafana из gauge, не отдельными метриками):**
- `utilization_go{account} = trading_account_margin_used / trading_account_equity`;
- `utilization_pos{account} = sum by (account)(trading_position_notional) / trading_account_equity`.

> Формула по нормализованному символу: futures — `|Σ(qtyᵢ × current_priceᵢ / price_stepᵢ × 1)|`,
> shares — `|Σ(qtyᵢ × current_priceᵢ)|`; `qtyᵢ` знаковый, модуль берётся после суммирования.
> `step_price=1` — принятое ограничение T-39; универсализация вынесена в последующую задачу.

### 1.2. Источник — PositionBook (по счёту+роботу, `{account, robot, symbol}`)

| Метрика | Тип | Лейблы | Смысл | Источник |
|---|---|---|---|---|
| `trading_position_size` | Gauge | `{account, robot, symbol}` | знаковый размер открытой позиции | `+Size (BUY) / −Size (SELL)` из PositionBook |

Закрытие обязательно эмитит `Set(0)` в момент канонического перехода held-size к нулю. Удаление серии выполняется
позже при `ClearRobot`/остановке процесса и не заменяет нулевую ступеньку.

---

## 2. Доработка существующих метрик — добавить `{account}`

Разбивка по компонентам (см. п.3). Общий принцип: `account` ставится первичным лейблом —
`{account, robot, ...}` (группировка по счёту, затем по роботу).

| Метрика | Сейчас | Станет |
|---|---|---|
| `trading_signal_published_total` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_signal_rejected_total` | `{robot, symbol, reason}` | `{account, robot, symbol, reason}` |
| `trading_execution_requests_total` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_execution_success_total` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_execution_failure_total` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_robot_up` | `{robot}` | `{account, robot}` |
| `trading_robot_ready` | `{robot}` | `{account, robot}` |
| `trading_robot_price_staleness_seconds` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_robot_active` | `{robot}` | `{account, robot}` |
| `trading_robot_desired_running` | `{robot}` | `{account, robot}` |
| `trading_robot_in_retry` | `{robot}` | `{account, robot}` |
| `trading_robot_retry_budget_remaining` | `{robot}` | `{account, robot}` |
| `trading_robot_restart_backoff_seconds` | `{robot}` | `{account, robot}` |
| `trading_robot_start_errors_total` | `{robot, reason}` | `{account, robot, reason}` |
| `trading_robot_stop_total` | `{robot, reason}` | `{account, robot, reason}` |
| `trading_robot_crash_total` | `{robot, reason}` | `{account, robot, reason}` |
| `trading_robot_c4_rejected_total` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_trades_attributed_total` | `{robot, method}` | `{account, robot, method}` |
| `trading_trades_rejected_external_total` | `{robot}` | `{account, robot}` |
| `trading_trades_unclassified` | `{robot}` | `{account, robot}` |
| `trading_volume_mismatch_total` | `{robot}` | `{account, robot}` |
| `trading_partial_entry_total` | `{robot}` | `{account, robot}` |
| `trading_positions_partial_entry` | `{robot}` | `{account, robot}` |
| `trading_positions_unconverged` | `{robot}` | `{account, robot}` |
| `trading_trade_lag_seconds` | `{robot}` | `{account, robot}` |
| `trading_trade_persist_fail_total` | `{robot}` | `{account, robot}` |
| `trading_position_event_queue_depth` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_profit` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_slippage_entry` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_slippage_exit` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_async_queue_depth` / `_in_flight` / `_hold` | `{robot}` | `{account, robot}` |
| `trading_async_applied_total` | `{robot}` | `{account, robot}` |
| `trading_async_worker_duration_seconds` | `{robot}` | `{account, robot}` |
| `trading_position_restore_duration_seconds` | `{robot}` | `{account, robot}` |
| `trading_order_place_duration_seconds` | `{robot}` | `{account, robot}` |
| `trading_robot_errored_total` | `{robot}` | `{account, robot}` |
| `trading_robot_panic_total` | `{robot}` | `{account, robot}` |
| `trading_price_stream_lost/reconnected/reconnect_exhausted_total` | `{robot, symbol}` | `{account, robot, symbol}` |
| `trading_robots_open_positions` | — | `{account}` |
| `trading_robots_closed_positions` | — | `{account}` |
| `trading_reconcile_runs_total` / `_errors_total` / `duration_seconds` | — | `{account}` |

Не трогаем (глобальные, не account-скоуп): `trading_robots`, `trading_robots_status`,
`trading_runs_status/finished_total`, `trading_db_up`, `trading_collect_errors_total`.
По решению D4 сюда же относятся (не account-скоуп): `trading_trade_recovery_*`,
`trading_trades_replayed_total`, `trading_robot_start_attempts_total`/`trading_robot_restart_total`,
shared-паника по компоненту. Все три reconcile-метрики, включая `trading_reconcile_errors_total`,
напротив, входят в account-scope.

---

## 3. Изменения по компонентам

### 3.1. account-stream (редуктор + метрики + DI)
**Файлы:** `internal/account_stream/reducer.go` (интерфейс `AccountStateMetrics`),
новый `internal/monitoring/account_state_metrics.go`,
`internal/di/robot_process.go`, `internal/store/securities.go` (чтение `price_step`; `step_price=1` — константа).

**Изменения:**
- Добавить отдельный от transport counters интерфейс `AccountStateMetrics` с методами:
  `SetEquity(account, e)`, `SetUnrealized(account, v)`, `SetAvailableCash(account, v)`,
  `SetMarginUsed(account, v)`, `SetMaintenanceMargin(account, v)`, `SetStateTimestamp(account, ts)`,
  `SetPositionNotional(account, symbol, v)` (+ no-op).
- В `monitoring.AccountStateMetrics` добавить GaugeVec, методы, регистрацию и
  `ClearPositionNotional(account)`. `AccountStreamMetrics` оставить транспортным интерфейсом.
- **Preload мапы `tradeCode → {supertype, price_step}` в редукторе** один раз при старте вместо
  `FindBy` в горячем цикле на каждый кадр на каждый символ — иначе DB-запросы на каждую позицию каждого кадра.
  Ключ мапы — по **снятому `@`-суффиксу** (см. §1.1, нормализация по образцу `last_day_gate.go`).
- Редуктор: на каждый кадр из `AccountState` ставить 6 account-gauge (пять значений + freshness timestamp);
  отдельно пройти по `AccountState.Positions`, для каждой позиции вычислить денежный notional
  (по preload-мапе по символу) и поставить `trading_position_notional{account,symbol}`.
  Нетто по символу: агрегировать по одинаковым символам позиций в срезе.
- Lazy reload: для каждого ранее неизвестного нормализованного `trade_code` выполнить не более одного reload
  всей карты за жизнь процесса и повторить lookup. Неуспешный lookup занести в bounded-by-symbol negative set,
  warn писать один раз; фонового ticker нет.
- Политика идентичности инструмента: сейчас канонический ключ — нормализованный `trade_code`, потому что источник
  содержит одну площадку и `trade_code` уникален. Preload обязан обнаруживать дубликаты: неоднозначный ключ
  исключается из карты с warn. При поддержке нескольких площадок ключ расширяется до `(trade_code, board)`;
  до этого board нельзя отбрасывать раньше разрешения инструмента.
- **Gauge ставить ДО раннего выхода на дедупе** (`reducer.process` сейчас возвращается на идентичном кадре
  `reducer.go:173-176` до метрик): эмиссия метрик должна идти до этого return, иначе «gauge всегда актуален»
  (proposal §1.1) не выполняется на повторяющихся кадрах.
- **Сидить gauge при гидрейшне/рестарте**: `hydrate` восстанавливает `lastState` из снапшота
  (`reducer.go:136-151`), но не выставляет метрики → после рестарта все account-gauge висят в 0 до первого
  изменённого кадра. На старте пере-эмитить 5 value-gauge + freshness timestamp + notional из `lastState`.
- При уходе символа из `Positions` пересобрать набор живых `(account,symbol)` и поставить ушедшим `0`, чтобы
  закрытие было видно точной ступенькой. Физическое удаление оставшихся series выполняет lifecycle cleanup.
- Lifecycle cleanup: `AccountReducer.Stop()` после остановки приёма/дренирования очереди вызывает
  `ClearPositionNotional(account)` и удаляет оставшиеся `{account,symbol}` из GaugeVec. Это финальная очистка;
  штатное закрытие позиции до Stop обязательно отражается отдельным `Set(0)`.
- Прокинуть `SecuritiesStore` в редуктор (новый dependency) — либо вычислять notional в коллекторе.

### 3.2. PositionBook (позиции по роботам)
**Файлы:** `internal/trading_robot/position/book.go`, `facade.go`, `trade_apply.go`, `trade_recovery.go`,
`order_apply.go`; новый метрик-хелпер (по образцу trade-lens).

**Изменения:**
- `accountID` у `Facade` **уже есть** (`facade.go:70,103`) — реальная работа не «прокинуть в фасад», а довести
  его (или метрик-хелпер) до **мутирующих путей самого `bookSegment`**, у которых accountID сейчас нет
  (`applyOpenResult`/`applyCloseResult`/`markOpen` и восстановление `RestorePositions`/`Reconcile*`).
- Добавить gauge `trading_position_size{account,robot,symbol}` с **единственным автором**: общий метод
  `syncPositionSizeMetric` внутри `bookSegment`, вызываемый только после успешной мутации канонического held-state
  (`ApplyOrderState`/open/close, restore/reconcile/rollback). `ApplyTrade` не пишет size, если не меняет held-state.
- При полном закрытии обязательно `Set(0)`; удаление — позднее в `ClearRobot`.
- Обновить **очистку лейблов** `DeleteLabelValues(...)` под новый первый лейбл `account` (иначе очистка метрик
  при удалении робота перестаёт попадать в серии — см. §3.4/§3.5).

### 3.3. TradingRecorder (мост брокер + async + сигналы/исполнение)
**Файлы:** `internal/monitoring/metrics.go`, `internal/di/factory.go`/`robot_process.go` (прокидка accountID).

**Изменения:** добавить `account` в лейблы: `signalsPublished/Rejected`, `execRequests/Success/Failure`,
`asyncQueueDepth/InFlight/Hold/Applied/WorkerDur`, `posRestoreDur`, `orderPlaceDur`, `robotErrored`.
Прокинуть `accountID` в инстанс TradingRecorder.

> **Единый подход прокидки (принято):** так как счёт — константа процесса, `account` **зашивается в инстанс**
> метрик при конструировании, а методы хранят account в поле и подставляют его первым лейблом
> (`WithLabelValues(r.account, robotID, symbol)`). Сигнатуры публичных методов НЕ меняются — десятки call-site
> не трогаются. Тот же приём для `TradeLensMetrics` (§3.6) и `PriceStreamMetrics` (§3.7) вместо «прокидки в
> хендлеры/провайдер» (тот вариант затронул бы больше кода без выгоды).

### 3.4. HealthRegistry
**Файлы:** `internal/monitoring/health_registry.go`.

**Изменения:** `trading_robot_up/ready{account,robot}`, `trading_robot_price_staleness_seconds{account,robot,symbol}`;
`account` зашит в инстанс регистра на процесс (§3.3) — `SetUp/SetReady/SetStaleness` сигнатуры не меняются.
Обязательно обновить пути очистки: `RegisterRobot`/`UpdateRobot`/`ClearRobot` (`health_registry.go:86-137`)
подставляют `account` первым лейблом в `WithLabelValues`/`DeleteLabelValues` — иначе stale-серии и
кардинальность (J.30) ломаются.

### 3.5. SupervisorMetrics
**Файлы:** `internal/monitoring/supervisor_metrics.go`, `internal/di/robot_process.go`,
`internal/trading_robot/supervisor/*`.

**Изменения:** `{account}` в `robot_active/desired_running/in_retry/retry_budget/restart_backoff`,
`start_errors/stop/crash/c4_rejected` и reconcile. `account` зашивается в `SupervisorMetrics`, как в остальных
process-scoped helpers; публичные методы не получают новый параметр.
Обновить очистку/сброс лейблов под первый `account`: `ResetActiveDesired`/`ResetRetryGauges`/`ClearRobot`
(`supervisor_metrics.go:117-127,185-191`) — иначе GaugeVec-`Reset()`/`DeleteLabelValues` перестают чистить серии.

### 3.6. TradeLensMetrics
**Файлы:** `internal/monitoring/trade_lens_metrics.go`, `internal/trading_robot/order_stream/*`,
`internal/trading_robot/position/*`.

**Изменения:** `{account}` в `attributed/rejected_external/unclassified/volume_mismatch/partial_entry/
positions_partial_entry/unconverged/trade_lag/trade_persist_fail/position_event_queue_depth/profit/slippage_*`.
`account` зашит в инстанс `TradeLensMetrics` (§3.3) — методы-секции сигнатуры не меняют, `account` подставляется
первым лейблом. (Отход от изначального «прокидки в хендлеры» — единый приём §3.3.)

### 3.7. PriceStreamMetrics
**Файлы:** `internal/monitoring/price_stream_metrics.go`, `internal/price/provider/*`.

**Изменения:** `{account}` в `price_stream_lost/reconnected/reconnect_exhausted_total`; `account` зашит в инстанс
`PriceStreamMetrics` (§3.3) — сигнатуры эмиттеров не меняются, прошивка в provider НЕ требуется (отход от
изначальной «прокидки в provider» — единый приём §3.3).

### 3.8. PanicMetrics
**Файлы:** `internal/monitoring/panic_metrics.go`.

**Изменения:** `trading_robot_panic_total{account,robot}` (shared-панику по компоненту не трогаем).

### 3.9. store — агрегатные счётчики позиций
**Файлы:** `internal/monitoring/metrics.go` (Collect), `internal/store/position_store.go` (или PositionStore).

**Изменения:** `trading_robots_open_positions`/`closed_positions` → `{account}`: `openPositions`/`closedPosit`
становятся `GaugeVec{account}`; в `Collect` каждый `CountByStatus` результат помечается константным лейблом
`account` = актуальный `accountID` процесса (решение D2: один счёт на процесс). `account_id` в `positions` пока
НЕ вводим; когда добавим поддержку `account_id` в position — перевести на `GROUP BY account` (тогда метрика станет
честной при мульти-счёт-БД).

### 3.10. Supervisor reconcile-метрики
`trading_reconcile_runs_total/errors_total/duration_seconds` → `{account}` (reconcile идёт по счёту).

### 3.11. Grafana-дашборды
**Файлы:** `deploy/observability/grafana/dashboards/*.json`.

**Изменения:**
- `overview.json`/`robots-overview.json` — запросы обновить под новые лейблы (`{account}` первый) +
  замена `{robot}`-запросов на корректные label-matchers (обратная совместимость через regex при необходимости).
- Все account-aware dashboards получают переменную `$account` через
  `label_values(trading_account_equity, account)` и используют matcher `{account=~"$account"}`. Полный account ID
  разрешён как label; параметризация нужна для выбора счёта и корректной истории после смены `FINAM_ACCOUNT_ID`.
- Проверить и синхронно обновить `robots-health.json` и обе копии T-34 dashboard в `deploy/grafana/` и
  `deploy/observability/grafana/`; каноническим источником новых dashboard считается `deploy/observability/`.
- Новые борды:
  - **Позиции и утилизация:** `trading_position_size{account,robot,symbol}` (ступенчатый bar по символу,
    стек по роботу, лонг>0/шорт<0) + временны́е steps; панели **«Утилизация по ГО»** (≤100%) и
    **«Утилизация по позициям»** (может быть >100%) — раздельно, не смешивать.
  - **Капитал:** `trading_account_equity{account}`, cash и unrealized как отдельные индикаторы (не строгая
    бухгалтерская декомпозиция), изменение капитала номинал и %
    (instant Stat с `offset $capital_offset`, дефолт 7d), обычный график equity без offset и freshness
    `time() - trading_account_state_timestamp_seconds{account}`. Для точки сравнения используется
    `last_over_time(...[1h] offset $capital_offset)`, чтобы переживать короткие scrape gaps.

---

## 4. Дашборды (сводно)

1. **Overview** (существующий) — обновить label-matchers и добавить gauge активных роботов (уже есть).
2. **Позиции и утилизация** (новый): size по роботам/символам + utilization_go + utilization_pos.
3. **Капитал** (новый): equity по счетам, отдельные cash/unrealized, изменение номинала и %.

---

## 5. Открытые решения/допущения

- **D0 — единицы notional — РЕШЕНО ДОПУЩЕНИЕМ.** По нормализованному символу futures:
  `|Σ(qtyᵢ × current_priceᵢ / price_stepᵢ × 1)|`; shares: `|Σ(qtyᵢ × current_priceᵢ)|`.
  `step_price=1` захардкожен для
  текущего набора инструментов; поддержка иного step price потребует отдельной задачи и metadata.
- **D1 — ветка портфеля — РЕШЕНО.** Метрика описывает фактически занятые брокером средства под обеспечение,
  поэтому единый `margin_used` берётся из `PortfolioMC.InitialMargin` для MC и
  `PortfolioFORTS.MoneyReserved` для FORTS. `available_cash` также берётся из активной ветки. Только
  `maintenance_margin` остаётся MC-only, потому что аналога в текущей FORTS-модели нет.
- **D2 — глобальные счётчики позиций `trading_robots_open_positions/closed_positions` → `{account}` — РЕШЕНО
  (временное).** На этом этапе считаются **по одному счёту процесса**: gauge-коллектор (`metrics.go` Collect)
  помечает ВСЕ позиции из `CountByStatus` константным лейблом `account` текущего счёта процесса. `account_id`
  в `positions` НЕ вводим — поддержку добавим позже, тогда переведём на `GROUP BY account`.
- **D3 — утилизация по ГО только на уровне счёта** (по отдельным позициям НЕ делается).
- **D4 — полнота таблицы §2 — РЕШЕНО.** Метрики, не относящиеся к счетам, НЕ трогаем (остаются глобальными, без
  `{account}`, в таблицу §2 не добавляются): `trading_trade_recovery_*`, `trading_trades_replayed_total`,
  `trading_robot_start_attempts_total`/`trading_robot_restart_total`, shared-паника. Reconcile-метрики,
  включая `trading_reconcile_errors_total`, получают `{account}`.
- **D5 — symbol policy — РЕШЕНО.** В Prometheus используется нормализованный `trade_code`; при текущей одной
  площадке он уникален. Неоднозначные дубликаты исключаются с warn. Multi-venue потребует ключ
  `(trade_code, board)` и отдельной последующей задачи.
- **D6 — account label — РЕШЕНО.** Полный account ID допустим. Grafana всегда параметризуется `$account`,
  поэтому смена счёта создаёт новую историческую серию, а не смешивает её со старой.
- Две утилизации не смешиваются и не суммируются (ГО ≤100% vs позиции ≥0%, иногда >100%).
- `$capital_offset` — отдельная Grafana-переменная `1d/7d/30d`, default `7d`; она не заменяет общий time range.
- Prometheus хранит данные **365d** (`--storage.tsdb.retention.time=365d`). Для range-query необходимая история
  равна `dashboard range + capital_offset`; UI не должен запрашивать период старше доступной retention.
- Stat «изменение капитала» выполняется instant query; график equity следует общему time range и не использует offset.
- Retention 365d требует контроля размера volume `prometheus_data`; удаление старых блоков выполняет Prometheus.
- Смена label-set существующих метрик — **breaking для Prometheus** (новые серии, сброс counters);
  делать разом, до массового заведения запросов.

## 6. Порядок реализации (предлагаемый)

- **Фаза 1 — account-капитал:** gauge редуктора (equity/unrealized/cash/margins/freshness/notional) + securities.
- **Фаза 2 — позиции по роботам:** `trading_position_size{account,robot,symbol}` из PositionBook.
- **Фаза 3 — accountID в существующих:** 3.3–3.10 одним махом (account внутри helpers).
- **Фаза 4 — дашборды:** обновление существующих и новые «Позиции и утилизация», «Капитал».
