# Требования: Метрики позиций/капитала + учёт accountID в существующих (t-39)

## Резюме задачи
Добавить дашборды по открытым позициям (по роботам/символам) и капиталу (equity, утилизация
по ГО и по позициям), привязанные к **счёту (`accountID`)**. Для этого ввести новые account-метрики
из account-stream редуктора (`trading_account_*`, `trading_position_notional`) и из PositionBook
(`trading_position_size`), а также добавить лейбл `account` в существующие робот-скоуп метрики,
т.к. сегодня процесс живёт на одном счёте и измерение `account` теряется. Обновить Grafana-дашборды.

## Уточнения

**[Q1] Формат лейбла `symbol` в новых метриках позиций.**
[A] **Нормализованный (без `@`-суффикса)** — `CRU6`, не `CRU6@RTSX`. Нормализация применяется при
эмиссии обеих новых метрик (`trading_position_notional`, `trading_position_size`), единый вид с
`securities.TradeCode` и отчётами.

**[Q2] Формула `trading_position_notional` и обработка отсутствующего `price_step`.**
[A] Зависит от типа инструмента:
- **Фьючерсы** (`security.supertype == 'Фьючерсы'`):
  `notional = |Σ(qtyᵢ × current_priceᵢ / price_stepᵢ × 1)|` по всем позициям одного нормализованного
  символа; `step_price=1` — принятое допущение текущей модели.
  Если `price_step` отсутствует → серию **пропускать**.
- **Не-фьючерсы** (акции и пр.): `price_step` **НЕ используется**,
  `notional = |Σ(qtyᵢ × current_priceᵢ)|` по всем позициям одного нормализованного символа
  (номинал в валюте напрямую).
`Quantity` участвует в сумме со знаком. Это сумма текущих стоимостей, а не вычисление агрегированной
`current_price`: абсолютное значение применяется только после суммирования всех знаковых вкладов символа.
Preload-мапа несёт `{supertype, price_step}`. Поле `step_price` в `securities` в рамках T-39 не добавляется;
поддержка значения, отличного от `1`, — последующая задача.

**[Q3] Reconcile-метрики (п.3.10 proposal).**
[A] **Включить в t-39**: `trading_reconcile_runs_total/errors_total/duration_seconds` → добавить `{account}`.

**[Q4] Account-gauge для MC/FORTS.**
[A] `available_cash` берётся из активной ветки. Единый `margin_used` означает фактически занятые брокером
средства под обеспечение: MC → `PortfolioMC.InitialMargin`, FORTS → `PortfolioFORTS.MoneyReserved`.
`maintenance_margin` эмитится только для MC. Для unset эмитятся только top-level equity/unrealized.

**[Q5] Символ, отсутствующий в preload-карте securities (супертип неизвестен).**
[A] **Пропускать серию** `trading_position_notional` для неизвестного инструмента (не трактовать как акцию),
с warn-логом **один раз на символ**.

**[Q6] Обновление preload-карты `trade_code → {supertype, price_step}`.**
[A] **Старт процесса + ленивый reload** при первом появлении неизвестного символа (единовременный reload
карты и повтор lookup; фоновый тикер не используется). Для каждого неизвестного `trade_code` reload выполняется
не более одного раза за жизнь процесса; отрицательный результат запоминается, warn — один раз.

**[Q7] Источник `unrealized` для индикаторов cash/unrealized дашборда «Капитал».**
[A] **Отдельный gauge `trading_account_unrealized{account}`** из `AccountState.UnrealizedProfit` (top-level поле,
уже в редукторе/снепшоте). Показатели выводятся рядом, но не объявляются строгой декомпозицией equity.
Эмитится всегда (как equity).

**[Q8] Политика instrument key.**
[A] Канонический ключ single-venue режима — нормализованный `trade_code`; он считается уникальным. Preload
валидирует дубликаты: неоднозначный ключ исключается с warn. Multi-venue потребует `(trade_code, board)`.

**[Q9] Account ID в Prometheus/Grafana.**
[A] Полный ID допустим как label. Account-aware dashboards используют переменную `$account` из
`label_values(trading_account_equity, account)` и matcher `{account=~"$account"}`.

**[Q10] Очистка условных MC/FORTS gauge при смене ветки.**
[A] Серии полей, отсутствующих в активной ветке, **удаляются** через `DeleteLabelValues(account)`, а не
обнуляются: MC ставит все три branch-gauge; FORTS ставит `available_cash`/`margin_used` и удаляет
`maintenance_margin`; unset удаляет все три. Так отсутствие значения остаётся `N/A`, а не ложным нулём.

**[Q11] Валидность `price_step`.**
[A] `price_step` валиден только если указатель не `nil`, значение finite (не NaN/±Inf) и строго `> 0`.
При любом ином значении futures notional для символа не эмитится.

**[Q12] Источник freshness timestamp.**
[A] Для live-кадра редуктор один раз фиксирует `receivedAt=time.Now().UTC()` в начале `process` и этим же
значением обновляет gauge и, при персисте, `AccountEvent.OccurredAt`/`AccountSnapshot.CalculatedAt`.
При гидрации используется `AccountSnapshot.CalculatedAt`, не время рестарта. Self-heal снепшота обязан
переносить `AccountEvent.OccurredAt` в `CalculatedAt`, а не ставить время восстановления.

## Финальные требования

### Новые метрики из account-stream редуктора (по счёту, `{account}`)
1. `trading_account_equity` (Gauge, `{account}`) — ставить на каждый кадр из `AccountState.Equity`.
2. `trading_account_unrealized` (Gauge, `{account}`) — из `AccountState.UnrealizedProfit` (top-level поле);
   эмитить **всегда**, как equity (валидно для любой ветки). Источник отдельного индикатора unrealized.
3. `trading_account_available_cash` (Gauge, `{account}`) — из `AvailableCash` активной MC/FORTS-ветки.
4. `trading_account_margin_used` (Gauge, `{account}`) — фактически занятые под обеспечение средства:
   MC → `PortfolioMC.InitialMargin`, FORTS → `PortfolioFORTS.MoneyReserved`.
5. `trading_account_maintenance_margin` (Gauge, `{account}`) — из `PortfolioMC.MaintenanceMargin`; только при MC-ветке.
   При отсутствии поля в активной ветке условные серии удаляются по [Q10].
6. `trading_account_state_timestamp_seconds` (Gauge, `{account}`) — Unix timestamp `receivedAt` последнего
   live-кадра либо `AccountSnapshot.CalculatedAt` при гидрации по [Q12]; источник freshness-индикатора.
7. `trading_position_notional` (Gauge, `{account, symbol}`) — нетто (по нормализованному символу) денежный
   номинал. Для каждой записи позиции сначала рассчитать **знаковый** вклад по [Q2], затем просуммировать
   вклады одного символа и взять абсолютное значение: для фьючерса
   `|Σ(qtyᵢ×current_priceᵢ/price_stepᵢ×1)|` со скипом серии при отсутствии `price_step`, иначе
   `|Σ(qtyᵢ×current_priceᵢ)|`. Отдельная агрегированная `current_price` не вычисляется.

### Правила эмиссии новых account-метрик (важные, влияют на корректность)
8. **Gauge ставить ДО раннего выхода на дедупе** в `reducer.process`: идентичный кадр не должен
   отбрасываться раньше эмиссии метрик (иначе «gauge всегда актуален» не выполняется на повторяющихся кадрах).
   Касается всех 5 value-gauge, freshness timestamp и notional.
9. **Сидить gauge при гидрейшне/рестарте**: после восстановления `lastState` из снапшота пере-эмитить все
   5 value-gauge (вкл. unrealized), freshness timestamp из `AccountSnapshot.CalculatedAt` + notional из
   гидрированного состояния — иначе после рестарта газы
   висят в 0 до первого изменённого кадра.
10. При уходе символа из `AccountState.Positions` сначала **ставить серию в `0`** для точной ступеньки;
   удалять её позднее при очистке процесса.
11. **Preload карты `normalized trade_code → {supertype, price_step}`** в редукторе, источник —
    `securities` (оба супертипа `'Фьючерсы'` и `'Акции'`). Загрузка: один раз при старте процесса +
    **ленивый reload карты при первом появлении каждого неизвестного символа** (не более одного раза на символ;
    negative set; фоновый ticker отсутствует). Неоднозначные дубликаты `trade_code` исключаются с warn.
    Для фьючерса `price_step` считается валидным только по предикату [Q11].
12. Символ сначала нормализовать (стрип `@`-суффикса, приём `internal/di/last_day_gate.go`), затем искать в
    preload-карте. Лейбл `symbol` в метрике — нормализованный (`CRU6`). Если нормализованный символ **не найден
    в карте** (супертип неизвестен) → серию `trading_position_notional` **не ставить**, warn-лог один раз на символ.

### Новая метрика из PositionBook (по счёту+роботу)
13. `trading_position_size` (Gauge, `{account, robot, symbol}`) — знаковый размер **открытого (held)** объёма
    позиции (`+Size` BUY / `−Size` SELL), без in-flight `pending` (только подтверждённый открытый объём сегмента).
    из PositionBook. `account` зашивается в инстанс метрики при конструировании;
    лейбл `symbol` — нормализованный (без `@`). Единственный автор — `syncPositionSizeMetric` внутри
    `bookSegment`, вызываемый после успешной мутации канонического held-state (open/close/order-state,
    restore/reconcile/rollback). `ApplyTrade` напрямую не пишет gauge, если не меняет held-state.
    Закрытие → обязательный `Set(0)`; `DeleteLabelValues` только позднее в `ClearRobot`.
14. Обновить пути очистки лейблов `DeleteLabelValues(...)` под первый лейбл `account` (иначе очистка
    при удалении робота перестаёт попадать в серии).
15. `AccountReducer.Stop()` после прекращения приёма и дренирования очереди вызывает
    `ClearPositionNotional(account)` для оставшихся account-level series. Эта финальная очистка не заменяет
    `Set(0)` при штатном закрытии позиции.

### Добавление `{account}` в существующие робот-скоуп метрики
16. Добавить лейбл `account` первым лейблом в следующие метрики (полный перечень — §2 proposal):
    сигналы/исполнение, async-слой, позиции (restore_duration), order_place, robot_errored/panic/up/ready/
    active/desired_running/in_retry/retry_budget/restart_backoff/price_staleness/start_errors/stop/crash/
    c4_rejected, price_stream_lost/reconnected/reconnect_exhausted, trade-lens (attributed/rejected_external/
    unclassified/volume_mismatch/partial_entry/positions_partial_entry/unconverged/trade_lag/trade_persist_fail/
    position_event_queue_depth/profit/slippage_*), `trading_robots_open_positions`/`closed_positions` → `{account}`.
    Для open/closed_positions: сейчас plain-Gauge (`metrics.go:60-66`); становятся `GaugeVec{account}`, в `Collect()`
    все позиции помечаются **константным** лейблом `account` текущего процесса (D2, временно; `account_id` в
    `positions` на этапе t-39 НЕ вводится — при поддержке переведут на `GROUP BY account`).

    Обязательная матрица покрытия (каждая строка проверяется точным label-set в указанном тесте):

    | Компонент | Метрики | Test/cleanup |
    |---|---|---|
    | `TradingRecorder` | `signal_published/rejected`, `execution_requests/success/failure`, `position_restore_duration_seconds`, `order_place_duration_seconds`, `async_queue_depth/in_flight/hold/applied_total/worker_duration_seconds`, `robot_errored_total` | `metrics_test.go`; async gauge очищаются с полным `{account,robot}` |
    | `PositionMetrics` | `position_size` | `position_metrics_test.go`; `ClearRobot(robot)`, внутри cleanup использует зашитый `account` |
    | `TradeLensMetrics` | `trades_attributed/rejected_external`, `trades_unclassified`, `volume_mismatch`, `partial_entry`, `positions_partial_entry`, `positions_unconverged`, `trade_lag_seconds`, `trade_persist_fail`, `position_event_queue_depth`, `profit`, `slippage_entry/exit` | `trade_lens_metrics_test.go`; все delete/reset учитывают account |
    | `PriceStreamMetrics` | `price_stream_lost/reconnected/reconnect_exhausted` | `price_stream_metrics_test.go` |
    | `HealthRegistry` | `robot_up/ready/price_staleness_seconds` | `health_registry_test.go`; `ClearRobot` |
    | `PanicMetrics` | `robot_panic_total` (shared panic остаётся глобальной) | `panic_metrics_test.go` |
    | `SupervisorMetrics` | `robot_active/desired_running/start_errors/stop/crash/restart_backoff/in_retry/retry_budget_remaining/c4_rejected` | `supervisor_metrics_test.go`; reset и `ClearRobot` |
    | `SupervisorMetrics` reconcile | `reconcile_runs_total/errors_total/duration_seconds` | `supervisor_metrics_test.go` |
    | DB `Metrics` | `robots_open_positions/closed_positions` | `metrics_test.go` |
17. **Единый приём прокидки**: счёт — константа процесса, поэтому `account` зашивать в инстанс метрик
    при конструировании; сигнатуры публичных методов НЕ меняются, `account` подставляется первым лейблом
    (`WithLabelValues(r.account, ...)`). Приём для `TradingRecorder`, `TradeLensMetrics`, `PriceStreamMetrics`,
    `HealthRegistry` (`SetUp/SetReady/SetStaleness`), `PanicMetrics`. Фабрика каждого helper обязана принимать
    `accountID`; `account` задаётся первым динамическим Vec-label. `ConstLabels` для этой robot-scope
    матрицы не используются.
18. Для супервизора (`SupervisorMetrics`) и reconcile-метрик `accountID` также зашивается в инстанс;
    публичные методы не меняются. Reconcile: `trading_reconcile_runs_total/errors_total/
    duration_seconds` → `{account}` (п.3.10, включено по [Q3]).
19. Обновить пути очистки/сброса серий под первый лейбл `account` во всех затрагиваемых метрик-хелперах
    (`RegisterRobot`/`UpdateRobot`/`ClearRobot`, `ResetActiveDesired`/`ResetRetryGauges`, и пр.), иначе GaugeVec-`Reset()`/
    `DeleteLabelValues` перестают чистить серии (кардинальность). Emit/delete-пути собирают полный набор
    `WithLabelValues(accountID, ...)` / `DeleteLabelValues(accountID, ...)`. `NewMetrics` принимает ровно один
    обязательный непустой process account, без variadic/пустого режима.

### Не-account метрики (не трогать)
20. Остаются глобальными без `{account}`: `trading_robots`, `trading_robots_status`,
    `trading_runs_status/finished_total`, `trading_db_up`, `trading_collect_errors_total`,
    `trading_trade_recovery_*`, `trading_trades_replayed_total`, `trading_robot_start_attempts_total`/
    `trading_robot_restart_total`, shared-паника по компоненту.
    (Исключено из «не трогаем»: `trading_reconcile_errors_total` — включена в `{account}` по [Q3].)

### Граничные случаи
21. **FORTS/unset**: для FORTS эмитятся equity/unrealized, available_cash и margin_used; ранее созданная
    maintenance_margin удаляется. Для unset эмитятся только equity/unrealized/freshness, а все ранее созданные
    branch-gauge удаляются по [Q10].
22. **Широта источников**: `trading_position_notional` покрывает **весь счёт** (все позиции потока счёта,
    включая «ручные», вне роботов); `trading_position_size` — **только роботов** (подтверждённый held по
    книгам). Поэтому `Σ_{robots} size ≠ notional` при наличии ручных позиций — на дашборде не ждать равенства;
    `utilization_pos` (nominall, весь счёт) может учитывать позиции, не показанные на ступенчатой диаграмме size.
23. **Частота notional привязана к кадрам стрима**: `CurrentPrice` не является триггером дедупа (Changed
    игнорирует CurrentPrice), цена в notional берётся из последнего доставленного кадра. Эмиссия на каждый
    кадр до дедупа (треб. 8) минимизирует отставание. Поведенческое примечание, не дефект.
24. **`utilization_go`/`utilization_pos`** — вычисляются в Grafana из gauge, НЕ отдельными метриками;
    две утилизации не смешиваются (ГО ≤100% vs позиции, может быть >100%). Деление на `equity=0` —
    защита на стороне дашборда.
25. **Breaking label-set**: смена лейблов существующих метрик — breaking для Prometheus (новые серии, сброс
    counters); делать разом, до массового заведения запросов на дашбордах.
26. **Модельные допущения**: `step_price=1`; `notional` и `equity` суммируются/делятся без учёта валюты
    позиции (позиции и капитал счёта считаются в одной валюте счёта, обычно RUB). Фиксируется как принятое
    допущение для MC-счёта; мульти-валютный разрез — вне скоупа t-39.

### Grafana-дашборды
27. Обновить существующий `overview`/`robots-overview` под новые лейблы (`{account}` первым).
    Также проверить `robots-health.json` и синхронно обновить обе копии T-34 dashboard. Datasource query-переменной
    `$account` обязан ссылаться либо на реальный фиксированный UID dashboard, либо на datasource-переменную,
    объявленную в том же `templating.list`; datasource account-переменной и панелей должен быть согласован.
28. Новый дашборд «Позиции и утилизация»: `trading_position_size{account,robot,symbol}` (ступенчатый, стек по
    роботу, лонг>0/шорт<0) + панели «Утилизация по ГО» (≤100%) и «Утилизация по позициям» (может быть >100%)
    — раздельно.
29. Новый дашборд «Капитал»: `trading_account_equity{account}` + отдельные индикаторы
    `trading_account_unrealized{account}` (треб. 2) и `trading_account_available_cash{account}` (треб. 3),
    изменение номинала и % через отдельную переменную `$capital_offset` (`1d/7d/30d`, default `7d`), freshness
    `time() - trading_account_state_timestamp_seconds{account}`. Все dashboard используют `$account`.
30. Stat изменения капитала — instant query; историческая точка берётся через
    `last_over_time(trading_account_equity{account=~"$account"}[1h] offset $capital_offset)`. Обычный график
    equity следует time range Grafana без offset. Rolling-график с offset, если добавлен, требует истории
    `time range + capital_offset`.
31. Prometheus retention — `365d`. Deployment обязан запускать Prometheus с
    `--storage.tsdb.retention.time=365d`; volume должен иметь достаточную ёмкость. Dashboard не должен обещать
    сравнение старше имеющейся истории нового счёта/серии.

## Область изменений
- Домены этого сервиса: robot-metrics (наблюдаемость), order-management (поток счёта/account-stream),
  trading-position (PositionBook), robot-supervisor/reconcile, price-provider, store (securities, позиции).
- Зависимости от других сервисов: нет (внешних нет; данные брокера приходят через уже существующие потоки Finam gRPC).
