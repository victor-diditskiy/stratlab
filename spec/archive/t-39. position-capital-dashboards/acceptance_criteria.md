# Критерии приёмки: Метрики позиций/капитала + учёт accountID в существующих (t-39)

## Happy path

### AC-HAPPY.1 [Account-equity gauge]
КОГДА редуктор счёта получает кадр `AccountState` любой ветки
ТОГДА он обрабатывает кадр до проверки дедупликации
ДОЛЖЕН обновить gauge `trading_account_equity{account}` значением `AccountState.Equity`
Тест: unit (reducer_test) / integration (reducer_integration_test)

### AC-HAPPY.2 [Unrealized gauge]
КОГДА редуктор счёта получает кадр с валидным `AccountState.UnrealizedProfit`
ТОГДА он эмитит unrealized-метрику
ДОЛЖЕН установить `trading_account_unrealized{account}` = `UnrealizedProfit` для ЛЮБОЙ ветки портфеля (MC/FORTS/unset)
Тест: unit

### AC-HAPPY.3 [Cash/margin gauge активной ветки]
КОГДА кадр имеет `Portfolio == PortfolioMC` или `PortfolioFORTS`
ТОГДА редуктор эмитит cash и фактически использованное обеспечение
ДОЛЖЕН установить `trading_account_available_cash{account}` из `AvailableCash` активной ветки и
`trading_account_margin_used{account}` из `MC.InitialMargin` либо `FORTS.MoneyReserved`; для MC дополнительно
установить `trading_account_maintenance_margin{account}`; серии отсутствующих в активной ветке полей удалить
Тест: unit

### AC-HAPPY.4 [Notional фьючерса]
КОГДА в кадре есть позиция фьючерса (символ найден, `supertype=='Фьючерсы'`, есть `price_step`)
ТОГДА редуктор считает номинал позиции
ДОЛЖЕН установить `trading_position_notional{account, symbol}` =
`|Σ(qtyᵢ × current_priceᵢ / price_stepᵢ × 1)|` по всем позициям одного нормализованного символа;
каждый `qtyᵢ` участвует со своим знаком, абсолютное значение применяется после суммирования
Тест: unit (с preload-map фикстурами)

### AC-HAPPY.5 [Notional акции (без price_step)]
КОГДА в кадре есть позиция НЕ-фьючерса (акция; `supertype != 'Фьючерсы'`)
ТОГДА редуктор считает номинал без `price_step`
ДОЛЖЕН установить `trading_position_notional{account, symbol}` =
`|Σ(qtyᵢ × current_priceᵢ)|`; каждый `qtyᵢ` участвует со своим знаком, `price_step` не используется
Тест: unit

### AC-HAPPY.6 [Эмиссия до дедупа — gauge актуален на повторяющихся кадрах]
КОГДА приходит кадр, идентичный последнему сохранённому (дедуп)
ТОГДА редуктор НЕ персистит событие, но эмитит метрики до этого
ДОЛЖЕН всё равно пере-установить account-gauge и notional с актуальными значениями кадра (метка EventDeduped инкрементится)
Тест: unit

### AC-HAPPY.7 [Гидрейция — сид gauge после рестарта]
КОГДА редуктор стартует и восстанавливает `lastState` из снепшота
ТОГДА он эмитит метрики из гидрированного состояния
ДОЛЖЕН установить equity/unrealized/freshness, условные gauges активной ветки и notional до первого изменённого кадра
Тест: unit (reducer_test с гидрированным snapshot) / integration (рестарт)

### AC-HAPPY.8 [Нормализация символа в лейбле]
КОГДА позиция имеет символ вида `CRU6@RTSX`
ТОГДА редуктор/книга нормализуют символ (стрип `@`-суффикса)
ДОЛЖЕН использовать лейбл `symbol` = `CRU6` (нормализованный) в `trading_position_notional` и `trading_position_size`
Тест: unit

### AC-HAPPY.9 [Notional по всему счёту, сумма знаковых стоимостей по символу]
КОГДА в срезе несколько записей позиций одного нормализованного символа
ТОГДА редуктор рассчитывает знаковый денежный вклад каждой записи с её собственным `current_price`
ДОЛЖЕН поставить один gauge `trading_position_notional{account, symbol}` равным абсолютному значению суммы
этих вкладов; результат не зависит от порядка записей, агрегированная `current_price` не вычисляется
Тест: unit

### AC-HAPPY.10 [position_size открытия/закрытия робота]
КОГДА PositionBook подтверждает открытие (BUY) или закрытие позиции робота
ТОГДА мутирующий путь bookSegment обновляет метрику
ДОЛЖЕН установить `trading_position_size{account, robot, symbol}` равным знаковому held-объёму
(`+Size` BUY / `−Size` SELL); при полном закрытии серия обязательно получает `0`
Тест: unit (book_test / trade_apply_test)

### AC-HAPPY.11 [position_size при восстановлении]
КОГДА книга восстанавливается (`RestorePositions`/`Reconcile*`) и восстанавливает held-позицию робота
ТОГДА размер вычитывается в gauge
ДОЛЖЕН установить `trading_position_size{account, robot, symbol}` по восстановленному объёму (без pending)
Тест: unit (book_recovery_test)

### AC-HAPPY.12 [account первым лейблом в существующих метриках]
КОГДА `account` зашит в инстанс метрик (TradingRecorder/TradeLens/PriceStream/HealthRegistry/Panic)
ТОГДА эмиттеры вызываются без изменения публичных сигнатур
ДОЛЖЕН включить `account` первым лейблом в каждом `WithLabelValues`/`With`/`DeleteLabelValues` всех серий
обязательной матрицы требования 16, включая TradingRecorder, PositionMetrics, TradeLensMetrics,
PriceStreamMetrics, HealthRegistry, robot PanicMetrics, SupervisorMetrics, reconcile и DB position gauges
И фабрика каждого robot-scope helper принимает `accountID`, хранит его в экземпляре и задаёт
`account` первым динамическим Vec-label; `ConstLabels` для этой матрицы не используются
Тест: unit (metrics_test, мониторинг; descriptor variable-labels + emit/cleanup)

### AC-HAPPY.13 [Агрегатные счётчики позиций с константным account]
КОГДА `Collect()` считывает `CountByStatus` позиций
ТОГДА результат помечается лейблом счёта процесса
ДОЛЖЕН выдать `trading_robots_open_positions{account}`/`closed_positions{account}` с константным `account` (коллектор-ветка)
Тест: unit (metrics_test)

### AC-HAPPY.14 [Reconcile-метрики с account]
КОГДА reconcile-проход завершается (успех/ошибка)
ТОГДА SupervisorMetrics эмитит reconcile-метрики с учётом счёта
ДОЛЖЕН включить `{account}` в `trading_reconcile_runs_total`, `trading_reconcile_duration_seconds`,
и `trading_reconcile_errors_total` (включено в t-39)
Тест: unit (supervisor_metrics_test)

### AC-HAPPY.15 [Freshness account state]
КОГДА редуктор получает кадр или гидрирует snapshot
ТОГДА он обновляет timestamp актуальности состояния
ДОЛЖЕН для live-кадра установить `trading_account_state_timestamp_seconds{account}` из единого `receivedAt`,
использованного также в event/snapshot, а при гидрации — из `AccountSnapshot.CalculatedAt` без подмены временем
рестарта; dashboard должен показать его возраст
Тест: unit + dashboard query

### AC-HAPPY.16 [Период сравнения капитала независим от time range]
КОГДА пользователь выбирает `$capital_offset` (`1d`, `7d`, `30d`; default `7d`)
ТОГДА Stat номинального/% изменения выполняет instant query к текущему значению и исторической точке через
`last_over_time(...[1h] offset $capital_offset)`, а обычный график equity следует time range без offset
ДОЛЖЕН не подменять time range периодом сравнения
Тест: dashboard JSON/query review

### AC-HAPPY.17 [Retention Prometheus]
КОГДА поднимается observability stack
ТОГДА Prometheus использует persistent volume и retention `365d`
ДОЛЖЕН запускаться с `--storage.tsdb.retention.time=365d`
Тест: compose config review

### AC-HAPPY.18 [Dashboard позиций и двух утилизаций]
КОГДА Grafana загружает dashboard «Позиции и утилизация» для выбранного `$account`
ТОГДА он строит ступенчатый `trading_position_size` по robot/symbol и две отдельные панели
ДОЛЖЕН показывать `margin_used/equity` отдельно от `sum(position_notional)/equity`, не суммируя показатели
Тест: dashboard JSON/PromQL review

### AC-HAPPY.19 [Dashboard капитала]
КОГДА Grafana загружает dashboard «Капитал» для выбранного `$account`
ТОГДА он показывает equity, отдельные cash/unrealized, freshness и изменение за `$capital_offset`
ДОЛЖЕН не представлять cash+unrealized как бухгалтерское равенство equity
Тест: dashboard JSON/PromQL review

### AC-HAPPY.20 [Принятое значение step_price]
КОГДА рассчитывается futures notional в рамках T-39
ТОГДА реализация использует константу `step_price=1` без поля в `securities`
ДОЛЖЕН вычислить `|Σ(qtyᵢ × current_priceᵢ / price_stepᵢ × 1)|`
Тест: unit

### AC-HAPPY.21 [Атомарная миграция label-set и dashboards]
КОГДА существующие метрики получают первый label `account`
ТОГДА в той же поставке обновляются overview, robots-overview, robots-health и обе копии T-34 dashboard
ДОЛЖЕН каждый затронутый PromQL использовать `$account`, а тесты точного label-set — новый порядок labels
И datasource query-переменной `$account` в каждом dashboard разрешается в реальный фиксированный UID либо
в datasource-переменную из того же `templating.list`; `robots-overview` и `robots-health` не ссылаются на необъявленный
`${DS_PROMETHEUS}`
Тест: unit monitoring + dashboard JSON/PromQL review

## Edge cases

### AC-EDGE.1 [FORTS/unset — различие набора gauges]
КОГДА кадр имеет `PortfolioFORTS`
ТОГДА редуктор эмитит `available_cash` и `margin_used=MoneyReserved`, а ранее созданную maintenance margin удаляет
ДОЛЖЕН для unset удалить ранее созданные cash/margin/maintenance series; equity, unrealized и freshness
продолжают эмититься. Переходы MC→FORTS, FORTS→unset и MC→unset не оставляют stale series
Тест: unit (все три перехода)

### AC-EDGE.2 [Неизвестный символ → пропуск notional]
КОГДА нормализованный символ позиции НЕ найден в preload-карте (супертип неизвестен)
ТОГДА редуктор логирует warn (один раз на символ)
ДОЛЖЕН НЕ ставить/не обновлять `trading_position_notional{account, symbol}` (серия отсутствует)
Тест: unit

### AC-EDGE.3 [Фьючерс без price_step → пропуск notional]
КОГДА символ фьючерса найден, но `price_step == nil`, не finite (NaN/±Inf) либо `price_step <= 0`
ТОГДА редуктор НЕ считает номинал
ДОЛЖЕН НЕ ставить `trading_position_notional{account, symbol}` (в отличие от акции — fallback на qty×price не применяется)
Тест: unit

### AC-EDGE.4 [Ленивый reload карты при новом символе]
КОГДА появляется символ, отсутствующий в карте (неизвестен при старте)
ТОГДА редуктор единовременно reload-ит карту securities и повторяет lookup
ДОЛЖЕН после reload поставить notional, если символ теперь найден; для каждого неизвестного нормализованного
`trade_code` reload выполняется не более одного раза за жизнь процесса
Тест: unit/integration

### AC-EDGE.5 [Stale-серии notional при закрытии позиции]
КОГДА символ уходит из `AccountState.Positions` (позиция закрыта) на текущем кадре
ТОГДА редуктор пересобирает набор живых `(account,symbol)`
ДОЛЖЕН сначала установить `trading_position_notional{account, symbol}=0`; удалить серию можно позднее при cleanup
Тест: unit

### AC-EDGE.6 [Очистка лейблов под первый account]
КОГДА робот удаляется/сбрасывается (ClearRobot / ResetActiveDesired / ResetRetryGauges)
ТОГДА очистка учитывает первый лейбл `account`
ДОЛЖЕН вызвать `DeleteLabelValues(accountID, robot, ...)`, удалить только целевой ряд `{account, robot, ...}`
и не искать по старому набору лейблов
Тест: unit (health_registry_test / supervisor_metrics_test)

### AC-EDGE.7 [Неттинга/пустого среза]
КОГДА у счёта нет позиций (пустой `Positions`)
ТОГДА редуктор не находит живых `(account,symbol)`
ДОЛЖЕН установить все ранее живые серии `trading_position_notional` счёта в `0`
Тест: unit

### AC-EDGE.8 [Широта источников — size не суммируется в notional]
КОГДА есть «ручные» позиции счёта вне книг роботов
ТОГДА `trading_position_size` (по роботам) и `trading_position_notional` (весь счёт) отражают разные множества
ДОЛЖЕН дашборд НЕ предполагать `Σ size == notional`; метрики остаются раздельными
Тест: на уровне дашборда (документарно), unit не требуется

### AC-EDGE.9 [Финальная cleanup notional]
КОГДА `AccountReducer.Stop()` завершает приём и дренирование очереди
ТОГДА он вызывает `ClearPositionNotional(account)`
ДОЛЖЕН удалить оставшиеся account-level series; закрытия до Stop уже должны быть отражены через `Set(0)`
Тест: unit

### AC-EDGE.10 [Дубликат trade_code]
КОГДА preload обнаруживает несколько securities с одним нормализованным `trade_code`
ТОГДА ключ считается неоднозначным
ДОЛЖЕН исключить его из карты, записать warn один раз и не эмитить notional для символа
Тест: unit

### AC-EDGE.11 [Нет исторической точки сравнения]
КОГДА серия счёта моложе `$capital_offset` либо имеет gap больше окна `[1h]`
ТОГДА историческая часть instant query отсутствует
ДОЛЖЕН dashboard показать N/A, а не нулевое изменение
Тест: dashboard JSON/PromQL review

### AC-EDGE.12 [Self-heal сохраняет возраст account-state]
КОГДА `GetLatestSnapshot` восстанавливает потерянный snapshot из последнего `AccountEvent`
ТОГДА `AccountSnapshot.CalculatedAt` получает `AccountEvent.OccurredAt`
ДОЛЖЕН freshness после гидрации отражать возраст исходного кадра, а не время self-heal/рестарта
Тест: unit/integration (`account_event_store_test`, `reducer_test`)

### AC-EDGE.13 [Единственный автор position_size на всех путях held-state]
КОГДА held-state меняется через order-state, restore/reconcile либо rollback
ТОГДА `syncPositionSizeMetric` вызывается после успешной мутации канонического held-state
ДОЛЖЕН установить gauge в новое знаковое значение ровно из одного места; если `ApplyTrade` не меняет
held-state (в том числе меняет только pending), запись в gauge не выполняется
Тест: unit (`order_apply_test`, `book_recovery*_test`, `trade_recovery_test`, `trade_apply_test`)

## Ошибки

### AC-ERR.1 [Ошибка гидрации не роняет gauge-эмиссию]
КОГДА `GetLatestSnapshot` возвращает ошибку при гидрации
ТОГДА редуктор логирует и продолжает
ДОЛЖЕН продолжить работу (дедуп неактивен), новые кадры по приходу корректно эмитят метрики
Тест: integration

### AC-ERR.2 [Ошибка персиста не роняет стрим]
КОГДА `SaveEventAndSnapshot` возвращает ошибку на изменённом кадре
ТОГДА редуктор логирует и НЕ продвигает состояние
ДОЛЖЕН снова эмитить актуальные gauges на следующем кадре (состояние не потеряно), seq не рвётся по монотонности
Тест: integration

### AC-ERR.3 [Ошибка preload-карты securities на старте]
КОГДА загрузка карты securities при старте падает
ТОГДА редуктор работает без карты (fail-open)
ДОЛЖЕН не ронять процесс; notional для символов с неизвестным supertype пропускается (по AC-EDGE.2/3); повторный reload по факту нового символа
Тест: unit

### AC-ERR.4 [Деление на equity=0 в утилизациях — защита дашборда]
КОГДА `equity == 0`
ТОГДА Grafana считает utilization_go/utilization_pos
ДОЛЖЕН дашборд защищаться от деления на ноль (N/A, а не NaN/∞)
Тест: на уровне дашборда (документарно)

### AC-ERR.5 [Ошибка lazy reload securities]
КОГДА lazy reload для неизвестного `trade_code` завершается ошибкой
ТОГДА редуктор логирует warn и сохраняет символ в negative set
ДОЛЖЕН продолжить account stream, не эмитить notional и не повторять reload для этого символа
Тест: unit

### AC-ERR.6 [Ошибка/повтор Stop cleanup]
КОГДА `AccountReducer.Stop()` вызван повторно либо очистка серии не находит label
ТОГДА cleanup остаётся идемпотентной
ДОЛЖЕН завершиться без panic и не препятствовать остановке процесса
Тест: unit

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда
- domain/robot-metrics — метрики/лейблы account, редуктор-эмиссия (§1)
- domain/order-management — account-stream (редуктор, AccountState, PortfolioMC)
- domain/price-provider — PriceStreamMetrics (account первым)
- domain/trading-position — PositionBook `trading_position_size`, held/восстановление
- domain/robot-supervisor — SupervisorMetrics, reconcile-метрики
- domain/observability — Grafana-дашборды
- domain/store — securities (PriceStep/TradeCode/supertype), positions (CountByStatus)
