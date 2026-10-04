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

## 8 — Доработки по детальному аудиту (gap-analysis, ревью 2026-09-25)

Детальный аудит фактической реализации против proposal/requirements/acceptance/constraints показал: ядро
трейд-ленты (единый автор метрик, две точки пересчёта, NULL-семантика, инвариант полноты tol=0.01% Decimal,
атрибуция каскадом, идемпотентность, recovery без стопа) соответствует нормативу. Расхождения сосредоточены
в наблюдаемости/readiness/ретраях и задокументированы ниже по пунктам 8.1–8.10.

### 8.1 — Критическая эскалация AC-ERR.1/6: форма «остановка» vs «readiness-деградация» (ВЫПОЛНЕНО — решение владельца: гибрид)
**Расхождение:** норматив (треб. 15/19, AC-ERR.1 «робот останавливается», AC-ERR.6 «остановка робота») требует
**критической остановки** при фатальном персисте трейда (AC-ERR.1) и невосстановимом рассинхроне объёмов после
сходимости (AC-ERR.6). Реализация (Доработка 4, п. 7.3) свела эскалацию к **readiness-деградации**
(`SetTradeLensOK(false)` + CRITICAL-лог + возврат ошибки) без реальной остановки процесса; жёсткий стоп отложен
на границу grace (T-38/T-39).
**Решение (варианты, требуется выбор владельца):**
- (а) **привести норматив к readiness-дизайну** — переформулировать AC-ERR.1/AC-ERR.6 и треб. 15/19 с «остановки»
  на «деградацию readiness» (+ метрики/лог), чтобы документ соответствовал принятой Доработке 4; тогда правок кода
  по этому пункту нет;
- (б) **реализовать реальную остановку** по критическому колбэку (проводка от `SetOnCriticalTrade` к остановке
  процесса/супервизору, аналог Supervisor stop), если требуется жёсткое «факт не теряется молча».
Пока open; в текущем коде — форма (а). Верификация после выбора.

### 8.2 — Re-arm readiness-флагов (`TradeStreamOK`/`TradeLensOK` возврат в true) (ВЫПОЛНЕНО)
**Расхождение:** флаги сбрасываются в false (`onLost` стрима → `SetTradeStreamOK(false)`, критическая эскалация →
`SetTradeLensOK(false)`), но вызовов `SetTradeStreamOK(true)`/`SetTradeLensOK(true)` **нигде нет**. Единожды
деградировавший `/readyz` остаётся KO навсегда — даже после успешного reconnect стрима и последующих успешных
персистов/пересчётов.
**Доработка:**
- `onLost` → `SetTradeStreamOK(false)`; при **успешном reconnect** стрима (провайдер вернулся в рабочее состояние)
  — `SetTradeStreamOK(true)`.
- Критическая эскалация → `SetTradeLensOK(false)`; возврат в true — при последующем **успешном recalc-пересчёте**
  позиции (зафиксирована сходимость/персист) после восстановления.
- Верификация: интеграционный сценарий reconnect/восстановление — `/readyz` возвращается в OK (против текущего
  перманентного KO).

### 8.3 — Bounded-ретрай фатального персиста трейда (AC-ERR.1, «факт не теряется молча») (ВЫПОЛНЕНО)
**Расхождение:** при сбое `trades.Insert` трейд не помещается в устойчивый retry-буфер — ошибка эскалируется,
возвращается в `SendTrade` и только логируется; факт исполнения живёт лишь в брокере до следующего
`ReconcileFromTrades` (окно ~24 ч).
**Доработка:** обернуть `Insert` на горячем пути `ApplyTrade` в **ограниченный ретрай** через общий
`brokerretry.Retry` (bounded ~3–4 попытки, base 300ms→×2, cap 8s, параметры — конфиг recovery), чтобы единичный
транзиентный флап БД не терял факт; ретраи персиста отдельно от recovery-ретраев (`GetTrades`). После исчерпания —
текущая критическая эскалация. Верификация: инъекция флапа БД на N попыток → трейд в итоге вставлен, эскалации нет.

### 8.4 — Gauge-семантика метрик (ВЫПОЛНЕНО): `unclassified`/`unconverged`/`partial_entry` как состояние
**Расхождение:** constraints §7 требует **gauge-«состояние»** для `trading_trades_unclassified`, `trading_positions_unconverged`,
`trading_positions_partial_entry` (в противовес счётчикам-скорости `trading_partial_entry_total` и пр.). Реализация
объявила эти векторы Gauge, но зовёт `.Inc()` монотонно (никогда не убывает/не сбрасывается) → уровень на дашборде
не отражает текущее число, а растёт кумулятивно.
**Доработка:** перевести на реальное состояние (Set на новое значение по факту пересчёта позиции):
- `trading_trades_unclassified` — при recalc позиции выставлять текущее число неклассифицированных трейдов (Set,
  не Inc);
- `trading_positions_unconverged` / `trading_positions_partial_entry` — устанавливать по факту сходимости/частичности
  при recalc (`Set` 1/0), а не монотонным Inc;
- счётчики-скорости (`trading_partial_entry_total`, `trading_volume_mismatch_total`) оставить monotonic-счётчиками.
До персистентного grace-состояния T-38/T-39 — gauge-уровень по recalc (stand-in, но корректно отражающий состояние).
Верификация: панели дашборда показывают падающий уровень после сходимости.

### 8.5 — `trading_position_event_queue_depth` зарегистрирована, но НЕ питается (НЕ СДЕЛАНО)
**Расхождение:** §7/треб. 21 «ОБЯЗАН (опциональность снята)»; коллектор и метод интерфейса
`tradeLensMetrics.TradeQueueDepth` есть, но производственных вызовов нет → метрика всегда 0.
**Доработка:** инструментировать в момент постановки события в per-position FIFO-очередь (AC-ERR.5, п. 8.6)
`Observe(depth)`. Зависимость от реализации FIFO-очереди: в текущей реализации (per-position mutex без очереди)
глубины нет — метрика осознанно остаётся 0 до T-38/T-39; после ввода очереди (8.6) питается реальными значениями.

### 8.6 — Per-position FIFO-очередь и протокол re-check (AC-ERR.5/§4) (ОТЛОЖЕНО, задокументировано)
**Расхождение:** §4 описывает сериализацию двух лент как per-position **мутекс + FIFO-очередь** + протокол
«prepare → release → call → re-acquire → re-check» для broker-RPC. Реализован per-position `sync.Mutex`
(`lockPosition`); FIFO-очереди и явного re-check-протокола нет; внешние RPC под локом **отсутствуют** (✔, AC-ERR.5 по
части lost-update выполняется за счёт идемпотентности `ON CONFLICT`/статус-переходов).
**Доработать (в связке с 8.5 и T-38/T-39):** при появлении контеншных broker-RPC вне лока — добавить протокол
re-acquire/re-check и FIFO-очередь позиции; инструментировать глубину (8.5). Текущая идемпотентность исключает
потерянное обновление, поэтому не блокируется.

### 8.7 — `trading_trade_lag_seconds`: наблюдать при обработке, а не на закрытии (ВЫПОЛНЕНО)
**Расхождение:** §7 — «transact_at → обработка»; реализация наблюдает `lag = time.Since(last.TransactAt)` внутри
`recalcPosition` (на точке пересчёта/закрытии) → histogram отражает латентность **финализации**, а не **обработки**
события трейда.
**Доработка:** перенести наблюдение lag на `ApplyTrade` (момент приёма события: `time.Since(ev.TransactAt)`);
recalc участия в lag не принимает. Верификация: гистограмма соответствует рекламируемой семантике «обработка».

### 8.8 — Recovery-параметры в конфиг + бюджет `recovery_retry_budget ≤ grace` (Доработка 3) (ВЫПОЛНЕНО — вынос в конфиг; связь grace — T-38/T-39)
**Расхождение:** треб. 15/19 и §4 (Доработка 3) требуют заложить бюджет recovery в конфиг «уже сейчас» в T-34;
recovery-параметры константные (`tradeRecoveryMaxAttempts=4`, base 300ms→×2, cap 8s, window 24ч, limit 1000), в конфиг
не вынесены; действующей границы grace нет.
**Доработка:** вынести bounded-окно recovery (attempts/base/cap/window/limit) в конфиг `recovery` как единственный
источник параметров; связать `recovery_retry_budget ≤ grace`. Связь/реализация grace-границы — T-38/T-39; вынос
параметров в конфиг — в рамках t-34. Верификация: параметры переопределяются конфигом без пересборки кода.

### 8.9 — Классификационный проход «вариант а» (AC-EDGE.1) — зафиксировать как осознанное отклонение
**Расхождение:** норматив (§4/AC-EDGE.1) требует отдельного классификационного прохода **без записи агрегатов** на
простановке связи (`MarkOpen`/`MarkClosing`/`SetCloseOrderID`); в коде классификация производная и выполняется только
внутри `recalc`. Поведенчески эквивалентно (AC-EDGE.1 удовлетворён — финал не зависит от порядка прихода лент),
отклонение признано минорным в final-verification.
**Доработка:** зафиксировать здесь как осознанное отклонение (классификация не хранится → «проход без записи»
сводится к рекласс-ции при пересчёте, что и делается). Отдельный проход не требуется для корректности.

### 8.10 — Housekeeping (гигиена, не закрывает норматив) (ВЫПОЛНЕНО)
- `TradeStore.FindByOrderID` реализован в сторе, но **не используется** прод-кодом position-пакета (мёртвый код) —
  либо применить для явного дедупа трейдов в `ReconcileFromTrades`, либо удалить.
- `stage_changelog.md`: шаг 6 (финальная верификация) в таблице помечен «pending», хотя `final-verification.md`
  готов — обновить статус на done.
- Flaky `TestLoadHeld_NoGetOrders` — кандидат на стабилизацию (T-38/T-39); зафиксирован ранее, к 8.x отношения не имеет.

## 9 — Итоги повторного gap-аудита (2026-09-26) и закрытие IMPORTANT/MINOR

Повторный детальный аудит реализации t-34 против всей документации (4 среза: ядро позиции, поток сделок/recovery/DI,
наблюдаемость, стратегия/стор/миграции + покрытие AC) после завершения фазы 8. BLOCKER-ов нет; функциональное ядро
соответствует спецификации. Ниже — найденные расхождения и их закрытие (решение владельца: «полный пакет»).

### 9.1 — `trading_trades_unclassified` Set'ит ЧИСЛО, а не bool (ИСПРАВЛЕНО)
**Расхождение:** правка 8.4 требовала «текущее число неклассифицированных трейдов (Set, не Inc)», а фаза 8 реализовала
0/1-bool `unclassifiedN > 0` — счёт терялся (расхождение, внесённое самой фазой 8).
**Исправление:** интерфейс `TradeUnclassified(robotID, count int)`; `trade_apply.go` передаёт `lens.unclassifiedN`;
мониторинг `Set(float64(count))`; тест `TestTradeLensMetrics_GaugeSetState` (3→0).
**Известный stand-in:** gauge локализован по `{robot}`, выставляется per-position на пересчёте — при нескольких
закрытых/неклассифицированных позициях чистый recalc одной может затереть значение другой. Принято до T-38/T-39.

### 9.2 — `trading_profit` — кастомные бакеты (ИСПРАВЛЕНО)
**Расхождение (IMPORTANT):** `prometheus.DefBuckets` ([0.005..10]) непрезентабелен для profit — знакопеременного
(short: `(entry−exit)·qty`) и крупного по модулю; отрицательные/>10 утекали в `_sum`/`+Inf`.
**Исправление:** `trading_profit` переведён на `profitBuckets` — симметричный лог-набор вокруг 0 до ±1e6
(`trade_lens_metrics.go`). Slippage/lag (малые положительные) остаются на `DefBuckets`.

### 9.3 — Тесты ядровых семантик, которых не хватало (ДОБАВЛЕНЫ)
- **AC-EDGE.7** — `TestPositionStore_RevertClosingKeepsSignalExitPrice` (store, реал. БД): closing + signal_exit_price →
  RevertClosing → цена СХРАНЕНА (не сброс).
- **AC-EDGE.1** — `TestDB_ApplyTrade_EntryBeforeOpenOrderID` (position, реал. БД): трейд входа пришёл ДО простановки
  `open_order_id`; после MarkOpen + закрытия финальный recalc классифицирует его во вход — порядок прихода не влияет
  на финал.
- **AC-EDGE.2** — `TestRecalc_PerTradeDataRetained_AggregateOnly` (unit): per-trade данные сохраняются в
  `finam_trades`; единственный показатель проскальзывания — агрегат |VWAP−signal| (0.6), а не сумма per-trade (3.0).
- **AC-EDGE.4** — `TestRecalc_ClosedNoTrades_NullMetrics` (unit): пересчёт на полностью пустом наборе трейдов —
  NULL, без ошибок/деления-на-ноль.
- **AC-EDGE.12** — `TestTradeStore_TradesSchema_Invariants` (store, реал. БД, сборка миграции): `position_id NOT NULL`
  + индекс `idx_finam_trades_position_id` подтверждён по схеме.

### 9.4 — `partial_entry_total`: только ПЕРЕХОД в true (ИСПРАВЛЕНО)
**Расхождение (MINOR):** счётчик-скорость инкрементился на КАЖДЫЙ `partial==true` (повторные догоны одной частичной
позиции завышали частоту), а не на переход false→true.
**Исправление:** `TradeLensMetrics` хранит prev-состояние per-робот (`partialPrev`+mutex); инкремент только при
переходе в true. Тест `TestTradeLensMetrics_PartialTransition`.

### 9.5 — ctx.Done во время ретрая персиста (ИСПРАВЛЕНО)
**Расхождение (MINOR):** отмена контекста во время `insertTradeWithRetry` трактовалась как фатальный сбой персиста → 
эскалация + StopCancel («фальшивый» стоп уже останавливающегося процесса).
**Исправление:** в `applyTrade` при `ctx.Err() != nil` возвращается ошибка отмены БЕЗ `escalateCritical`/`escalateFatalPersist`
(штатная остановка, не AC-ERR.1); AC-ERR.1 остаётся для реального исчерпания окна на живом процессе.

### 9.6 — Уточнение механизма ретрая персиста vs §8.3 (ЗАДОКУМЕНТИРОВАНО)
**Расхождение (документ):** §8.3 формулировка «через общий `brokerretry.Retry`»; фактически — собственный bounded-цикл
`insertTradeWithRetry` (т.к. `brokerretry.IsTransient` понимает только gRPC-коды и DB-INSERT не ретраяется). Функционально
эквивалентно (параметры из конфига recovery, после исчерпания — фатальная эскалация).
**Решение:** механизм оставлен; классификация транзиентности DB-INSERT для переиспользования `brokerretry.Retry` —
задел T-38/T-39 (уже зафиксировано в комментарии кода). Текст §8.3 здесь актуализирован описанием фактического поведения.

### 9.7 — Ограничения, задокументированные (НЕ трогаем, вне T-34/полный-пакет осознанно)
- **lag на брокерских часах:** `time.Since(ev.TransactAt)` смешивает брокерские распределённые и локальные часы
  (снос, предупреждение §7). Идеал — разница двух локальных меток (плюмбинг received_at). Оставлено: семантика 8.7
  выбрана, ложная точность не добавляется; кандидат на улучшение вместе с T-38/T-39.
- **`TradeLensOK` coarse-grained re-arm:** ре-армится на любом успешном recalc любой позиции любого робота, не
  привязан к сэскалировавшей позиции → возможен «дребезг» true/false. Осознанная process-wide готовность до
  T-38/T-39 (per-робот `trading_positions_unconverged` живёт точнее по позиции).
- **`/health/robots` не обогащён unclassified/unconverged** (constraints §7 «обязан») и **нет `recovery_pending`**
  readiness-входа. Оба зависят от grace-состояния/T-38-T39 персистентной позиционной сверки — отложено с закреплением
  в этом пункте.
- **Опыт тестов-типов:** AC-HAPPY.10/AC-ERR.5 заявлены integration в AC, реализованы unit(-race) — функционально
  покрыто, продолжает жить как unit; конверсия в integration не даёт нового покрытия (заглушки флапа БД в юнитах).
- **Известная граница multi-close (stacked close-заявки):** классификация выхода строго по `order_id == close_order_id`;
  трейды прежней (заменённой) закрывающей остаются неклассифицированными, баланс может дать рассинхрон — корректно
  диагностируется, не авто-закрывается (AC-LD.4). Правок не требуется.

## Статус
- Все 4 пункта финальной верификации + п.7.5 (nil-guard) + п.7.6 (overnight-гейт) закрыты; `TestLoadHeld_NoGetOrders` —
  задокументированный pre-existing флак фазы 4, отношения к данным правкам не имеет (не регрессия).
- **Раздел 8 (gap-analysis 2026-09-25) — реализация фазы 8 ВЫПОЛНЕНА (task-8.1..8.7, план.yaml)**:
  - 8.1 — гибридная эскалация: AC-ERR.1 → РЕАЛЬНЫЙ стоп (StopCancel/корневой cancel → graceful),
    AC-ERR.6 → readiness + CRITICAL (решение владельца «Гибрид (рекоменд.)»);
  - 8.2 — re-arm `TradeStreamOK`/`TradeLensOK` (SetOnReconnected / SetOnTradeLensHealthy);
  - 8.3 — bounded-ретрай персиста `insertTradeWithRetry` (бюджет из конфига recovery) → escalateFatalPersist;
  - 8.4 — gauge-Set-семантика `unclassified`/`unconverged`/`partial_entry` (0/1, не монотонный Inc);
  - 8.7 — `trade_lag` наблюдается на `ApplyTrade` (применяющий путь), не на закрытии;
  - 8.8 — `config.RecoveryConfig` (attempts/base/cap/window/limit) как единый источник параметров;
    связь `recovery_retry_budget ≤ grace` — T-38/T-39;
  - 8.10 — housekeeping: удалён мёртвый `TradeStore.FindByOrderID` (+ его тест); `stage_changelog.md` обновлён.
  Отложено/задокументировано на T-38/T-39 — п. 8.5/8.6 (FIFO-очередь позиции и `event_queue_depth`), п. 8.9
  (классификационный проход — осознанное отклонение). Подробности и критерии — в `checkpoint_phase-8.yaml`.
- **Раздел 9 (повторный gap-аудит 2026-09-26) — закрытие IMPORTANT/MINOR (решение «полный пакет»)**:
  - 9.1 — `trading_trades_unclassified` → Set ЧИСЛА (не bool); 9.2 — `trading_profit` → кастомные симметричные бакеты;
  - 9.4 — `partial_entry_total` только на ПЕРЕХОД в true; 9.5 — ctx.Done при ретрае персиста НЕ эскалирует стоп;
  - 9.3 — добавлены тесты AC-EDGE.7, AC-EDGE.1, AC-EDGE.2, AC-EDGE.4, AC-EDGE.12 (реал. БД/юнит);
  - 9.6 — уточнён механизм ретрая персиста (собственный bounded-цикл вместо буквы §8.3, задел DB-IsTransient — T-38/T-39);
  - 9.7 — задокументированы ограничения (lag-часы §7, coarse re-arm `TradeLensOK`, `/health/robots` обогащение,
    `recovery_pending`, multi-close) — вне T-34/T-38-T39.
  Подробности — в разделе 9; статус чекпойнта — в `checkpoint_phase-9.yaml`.
- Сборка/тесты: `go build ./internal/{trading_robot,monitoring,di,config,store}` + `cmd/trading_robot` — ok;
  monitoring (вкл. `TestTradeLensMetrics_GaugeSetState`), position (реал. БД; trade-lens/recovery/recalc зелёные,
  вкл. `TestRecalc_VolumeMismatchEscalates` AC-ERR.6), store (Trade-тесты зелёные) — ок. Красные ТОЛЬКО pre-existing:
  флак `TestLoadHeld_NoGetOrders` (кандидат T-38/T-39) и испытания лизов `robot_run_store` (constraint
  `robot_runs_one_live_per_robot` — не связано с фазой 8). Красные сборки вне t-34 (backtests/fund_index_outsiders,
  trengin/filtered_trend_v1, deprecated и др.) — чужой незакоммиченный WIP, не трогал.
