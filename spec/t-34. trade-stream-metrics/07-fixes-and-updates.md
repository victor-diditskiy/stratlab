# fixes-and-updates — spec/t-34. trade-stream-metrics (шаг 7 task_flow)

Доработки по расхождениям/рискам финальной верификации (final-verification.md, ревью 2026-09-25,
запрос: «исправь найденные расхождения, риски»).

## 7.1 — Наблюдаемость (треб. 21): имена метрик → норматив constraints §7 (FIXED)
**Расхождение:** имплементация использовала `trading_trade_lens_*`-префикс; норматив §7 — без инфикса,
с лейблами {robot}/{robot,symbol}.
**Исправлено** (`internal/monitoring/trade_lens_metrics.go`, `metrics.go`; интерфейс
`tradeLensMetrics`/`tradeRecoveryMetrics` в `shared.go`):
- качество: `trading_slippage_entry`/`trading_slippage_exit`/`trading_profit` hist {robot,symbol};
  `trading_trade_lag_seconds` — histogram {robot} (был gauge; §7 требует «бакеты гистограммы» —
  dashboard p95 по `_bucket`).
- атрибуция: `trading_trades_attributed_total{robot,method}`,
  `trading_trades_rejected_external_total{robot}` (robot неизвестен → `unknown`),
  `trading_trades_unclassified{robot}` — gauge (был counter `_total`), `trading_trades_replayed_total`
  (без robot — по §7).
- персист: `trading_trade_persist_fail_total{robot}` (AC-ERR.1).
- сходимость: `trading_volume_mismatch_total{robot}`, `trading_partial_entry_total{robot}` (счётчик-скорость)
  + gauge `trading_positions_partial_entry{robot}`, gauge `trading_positions_unconverged{robot}`.
- восстановление: `trading_trade_recovery_total`/`errors_total`/`replayed_total` добавлены к
  `retried_total`/`duration_seconds` (TradingRecorder + запись в `reconcileFromTradesOnce`).
- глубина очереди: `trading_position_event_queue_depth{robot,symbol}` зарегистрирован (Ins-trumentируется
  на T-38/T-39/AC-ERR.5 — сейчас per-position FIFO-очереди нет, метод интерфейса есть).
- Grafana-дашборд `deploy/observability/.../t-34-trade-stream-metrics.json` уже был на §7-именах —
  имплементацию подогнали к нему (было наоборот). Сверено: expr дашборда совпадают с реализуемыми метриками.
- Разводка «gauge-состояние vs счётчик-скорость» (`positions_partial_entry`/`unconverged`/`unclassified`
  как gauge-уровень monotonic-счётчика) — stand-in до персистентного grace-состояния T-38/T-39
  (задокументировано в файле метрики и здесь).
- Тест `trade_lens_metrics_test.go` приведён к новым именам/типам.

## 7.2 — Readiness: TradeStreamOK/TradeLensOK реально деградируют (FIXED)
**Расхождение:** флаги устанавливались в true и нигде не сбрасывались в false (Доработка 4).
**Исправлено** (`internal/di/robot_process.go`):
- `TradeStreamOK=false` в onLost трейд-стрима (исчерпание reconnect прямо наблюдаемо уже сейчас) — respect
  /readyz при потере трейд-ленты; liveness/healthz не трогаем (робот не крашится, Доработка 4).
- `TradeLensOK=false` на критической эскалации книги (см. 7.3) + CRITICAL-лог.
- Граница grace (unconverged > grace) — за T-38/T-39; флаги/сеттеры и точки сброса заложены.

## 7.3 — Критическая эскалация трейд-ленты (AC-ERR.1/6) доведена до процесса (FIXED)
**Расхождение:** TradeStreamHandler/SendTrade только логировал ошибку ApplyTrade; AC-ERR.1 требует
критической эскалации на фатальном персисте.
**Исправлено:** `PositionBook.SetOnCriticalTrade(fn)` + `escalateCritical(err)` вызывается в двух точках:
`applyTrade` (персист-сбой, AC-ERR.1) и `recalcPosition` (рассинхрон объёмов после сходимости, AC-ERR.6).
DI провязывает колбэк на `healthReg.SetTradeLensOK(false)` + `CRITICAL`-лог. Форма эскалации по §7/Доработка 4 —
деградация readiness (не жёсткий stop/liveness): робот продолжает live-обработку, деградация видна в /readyz
и метриках (единый ранний индикатор). Жёсткая остановка процесса по границе grace — T-38/T-39.

## 7.4 — Красный DB-тест TestDB_ApplyTrade_RecalcPersist (артефакт фазы 4) (FIXED)
**Расхождение:** VWAP-ожидание ошибочно (2@100 + 3@101 → 100.6, ждали 100.8) и сетуп не доставлял
`close_order_id`/`signal_exit_price` в БД — `CreatePosition` пишет только subset колонок
(position_store.go), выходной трейд не классифицировался → метрики NULL.
**Исправлено** (`trade_apply_db_test.go`): корректные ожидания (entry_fill=100.6, slippage_entry=0.6,
profit=(200-100.6)*5, slippage_exit=0) + явный `UPDATE finam_positions SET close_order_id, signal_exit_price`
после `CreatePosition`. Зелёный на реальной БД.

## 7.5 — Ниловая защита recalcPosition (logs_panic_research.md, главный инцидент) (DONE)
**Проверка** против текущего кода (запрос: «возможны ли проблемы из logs_panic_research.md»):
- Корневая причина продакшен-паники на закрытии (nil `trades`) в текущем коде уже закрыта — `SetTradeStore`
  провязывается в `robot_process.go:269` ДО старта стримов (research писал «не вызывается» — верно для старого
  деплоя, до фазы 6 t-34). Живой робот из текущего source не падает на закрытии.
- Остаточная дыра: `recalcPosition` обращался к `s.book.trades` напрямую БЕЗ nil-guard (в отличие от
  `ApplyTrade`, использующего `tradeStore()`). Применён guard по п.1 research: `recalcPosition` теперь
  берёт стор через защищённый `s.book.tradeStore()` (возвращает ошибку при nil), а не прямым полем →
  отсутствие провязки возвращает ошибку, а не роняет процесс nil-паникой (AC-ERR.1, `trade_apply.go`).
- Прочее research закрыто: quantity-scan (уже decimal), JWT-фиксы (`WithJwtRefreshInterval`+`RetryUnauthenticated`)
  применены, lease `ErrLeaseHeld` — операционный шум, не дефект.

## 7.6 — Пропуск фоновой сверки вне торгового окна 00:00–07:00 MSK (DONE)
**Мотивация** (из logs_panic_research / разбора фона `background convergence reconcile failed`): периодическая
per-символ сверка (`Runner.converge`, ~30с) бьёт брокера GetOrders и ночью, когда FORTS закрыт
(гэп 00:00–07:00 MSK) → фоновый бесполезный шум/нагрузка при сетевых сбоях.
**Решение** (`internal/trading_robot/supervisor/`):
- `convgate.go` (new): `OvernightConvergeGate()` — инъектируемый предикат «сверка уместна сейчас»
  (`now.In(mskTZ).Hour() >= 7`), MSK-зона `time.FixedZone` (без tzdata-зависимости).
- `runner.go`: `RunnerDeps.ShouldConverge func(now) bool` (nil → всегда, поведение по умолчанию
  не меняется) + helper `shouldConverge` + гейт в цикле `converge` (вне окна — skip, GetOrders не зовём,
  гейт reconciled не трогаем).
- `runner_wiring.go`: `ShouldConverge: OvernightConvergeGate()` в `NewRunnerWithProcessDeps` (прод).
- Тесты `convgate_test.go`: окно [0,7)→skip / 7+→сверка, независимость от таймзоны хоста (UTC), nil-предикат.
**Границы:** гейтится ТОЛЬКО периодическая фоновая `Runner.converge`. Стартовая `RestorePositions`,
событийная `ReconcileFromOrders` (onLost) и стартовый `ReconcileFromTrades` НЕ гейтятся (одноразовые/событийные,
не спамят). Гейт reconciled не сбрасывается при паузе — первый тик после 07:00 ре-армит его до первого
сигнала дневной сессии. Задел: предикат можно заменить на обёртку над `sessionizer.InSession`.
**Проверка:** сборка ok; supervisor `-race` зелёный (gate-тесты + все runner/сверки).

## Статус
- Все 4 пункта + п.7.5 (nil-guard) + п.7.6 (overnight-гейт) закрыты. `TestLoadHeld_NoGetOrders` —
  задокументированный pre-existing флак фазы 4, отношения к данным правкам не имеет (не регрессия).
- Сборка/тесты: `go build ./internal/{monitoring,trading_robot,di}` + `cmd/trading_robot` — ok;
  monitoring (-race), position (реал. БД), order_stream — зелёные (кроме флака LoadHeld). Красные сборки
  вне t-34 (backtests/fund_index_outsiders, trengin/filtered_trend_v1, deprecated и др.) — чужой
  незакоммиченный WIP, не трогал.
