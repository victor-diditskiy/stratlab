# Финальная верификация — t-34 «trade-stream-metrics»

Дата: 2026-09-25. Автор: Specification Reviewer.
Метод: чтение 4 документов спеки (proposal/requirements/AC/constraints), статуса, checkpoint фаз 6–7,
`t46-impact.md`, `stage_changelog.md` + исходников ядра трейд-ленты, store, мониторинга, DI, main.
Прогон юнит-тестов intra-пакетов (position/brokerretry/monitoring) — зелёные (DB-гейт по TEST_DATABASE_URL).

> ⚠️ **Актуальность (2026-09-26).** Этот документ — исторический артефакт ФИНАЛЬНОЙ ВЕРИФИКАЦИИ на момент фаз 6–7.
> Часть «расхождений», отмеченных здесь как открытые, ЗАКРЫТА последующими фазами 8–9 (см. `fixes-and-updates.md`
> §8–§9 и `checkpoint_phase-8.yaml`/`checkpoint_phase-9.yaml`):
> - реальный стоп AC-ERR.1 — внедрён (task-8.1: `SetOnFatalPersist` → `StopCancel`, `main.go:64`);
> - re-arm readiness-флагов `TradeStreamOK`/`TradeLensOK` — внедрён (task-8.2);
> - bounded-ретрай персиста — внедрён (task-8.3, 9.5/9.6);
> - `TestDB_ApplyTrade_RecalcPersist` — исправлен (VWAP 100.6, доставка close_order_id).
> Свежий статус — в `checkpoint_phase-8.yaml`/`checkpoint_phase-9.yaml` и `fixes-and-updates.md` §8–§9.

Итоговый вердикт по доменам и развёрнутый список расхождений/рисков — ниже.

---

## 1. Модель данных и миграции (реq 3/5/9, AC-EDGE.12, constraints §2)

**Статус: СООТВЕТСТВУЕТ** (с минорным замечанием по nullability `robot_id`).

- `migrations/20260917000001_t34_trades_positions.sql`:
  - `finam_trades` — `trade_id` UNIQUE (идемпотентность), `order_id` индекс, `position_id UUID NOT NULL` + индекс,
    `comment`, `robot_id`, `run_id`, `symbol`, `side` (хранение), `price DOUBLE PRECISION` (float, R4.1),
    `size NUMERIC(20,6)` (decimal, дробный), `transact_at`, `created_at`; без FK. ✓
  - `finam_positions` += `size NUMERIC`, `signal_entry_price/exit` double, `entry/exit_fill_price` double,
    `profit` double, `slippage_entry/exit` double. ✓
  - `finam_orders.quantity/filled_quantity` → `NUMERIC(20,6)` (дробный контракт). ✓
  - `close_price`/`pnl`/`commission` **не удалены** (аддитивно), Down — обратим. ✓ (реq 9, constraints §2)
- `internal/store/finam_trade.go` — `TradeStore.Insert` (ON CONFLICT (trade_id) DO NOTHING → `(inserted bool)`),
  `FindByPositionID`, `FindByOrderID`; `FinamTrade.Price float64` / `Size decimal.Decimal`. ✓

Замечание (минор): сущность `FinamTrade.RobotID`/`RunID` — `*string` (nullable), но в миграции
`robot_id UUID NOT NULL` (бриф задачи упоминал «robot_id/run_id nullable»). Функционально не ломает:
`applyTrade` всегда заполняет `robot_id` из позиции (`p.RobotID`), поэтому NOT NULL достижим всегда.

## 2. Единый автор метрик, ClosePosition без метрик (реq 8, AC-HAPPY.7, constraints §3)

**Статус: СООТВЕТСТВУЕТ.**

- `position_store.go: ClosePosition` (271–287) — пишет только `status/closed_at/close_order_id/updated_at`;
  сигнатура `ClosePosition(ctx, id, closeOrderID, closedAt)` — без `closePrice/commission/pnl`. ✓
- Агрегаты (`profit`/цены/slippage) пишет только `UpdatePositionMetrics` (311–324), вызываемый из
  `recalcPosition` (трейд-лента). Статусные переходы метрик не трогают. ✓
- `applyCloseFilled` (order_apply.go:391) — `ClosePosition(...)` без метрик, затем recalc точки (б). ✓

## 3. Дробный size (decimal) сквозь конвейер, цена float (реq 5/§10, R4.1)

**Статус: СООТВЕТСТВУЕТ.**

- `RiskManager.ComputePositionSize → decimal.Decimal` (risk.go:59), `FixedAllocationRisk.Size decimal`. ✓
- `ExecutionRequest.Size decimal.Decimal` (events/types.go:99). ✓
- `PlaceOrderWithComment(..., size decimal.Decimal, ...)` (order_placer.go:68); сборка `orders.Order.Quantity`
  из decimal — единственная точка конверсии; `gdecToDecimal` (executor.go:296) не теряет дробь. ✓
- `localOrders.UpdateOrderFilledQuantity(..., filled decimal.Decimal)` (shared.go:59). ✓
- Цены/slippage/profit — float (R4.1), десятки только для объёмов. ✓

Замечание (минор, вне скоупа): в `order_placer.go:61` остался int-оверлоад `PlaceOrder(int)` — используется
только `internal/trading_system/strategies/filtered_trend_v1` (offline-бектест, вне роботов `universal_classic`),
поэтому не нарушает constraint «охват — только universal_classic».

## 4. Атрибуция order_id → метка, side не участвует (реq 10, AC-HAPPY.3/4, AC-EDGE.8/11, constraints §1)

**Статус: СООТВЕТСТВУЕТ.**

- `attributeTrade` (trade_apply.go:83): приоритет `localOrders.GetOrderByID(order_id)` → фолбэк по `comment`
  (`parseOrderLabel`); нерезолвимое обоими — отбрасывается с логом, строка не создаётся (AC-EDGE.8). ✓
- `Side` в атрибуции не участвует (AC-EDGE.11). ✓
- `position_id` всегда NOT NULL, инвариант AC-EDGE.12. ✓
- `TradeEvent` несёт `OrderID`/`Comment` (events/trade_event.go). ✓

## 5. Ленивая производная классификация (реq 11, AC-EDGE.1, вариант «а»)

**Статус: СООТВЕТСТВУЕТ** (через recalc-only; см. замечание).

- `computeTradeLens` (trade_apply.go:240) классифицирует вход/выход строго по `order_id == open/close_order_id`;
  классификация не хранится, вычисляется на каждом пересчёте. Неклассифицированные — только сохраняются,
  в метрики/сверку не входят. ✓
- Идемпотентность по `trade_id` → финал не зависит от порядка «трейд → заявка» / «заявка → трейд». ✓

Замечание: явного отдельного «классификационного прохода без записи агрегатов» при `MarkOpen`/`MarkClosing`/
`SetCloseOrderID` (вариант «а», constraints §4) в коде нет — классификация происходит только внутри `recalc`
на точках пересчёта. Поведенчески эквивалентно (агрегаты всё равно NULL до закрытия; финал детерминирован),
поэтому отклонением признаётся минорным.

## 6. Две точки пересчёта + NULL-семантика (реq 12/13, AC-HAPPY.6/8, AC-EDGE.3/4/13)

**Статус: СООТВЕТСТВУЕТ.**

- Точка (а) — `applyTrade` при `p.Status == closed` → `recalcPosition(positionID, escalate=true)` (догон). ✓
- Точка (б) — `applyCloseFilled` → `ClosePosition` + `recalcPosition(positionID, escalate=false)` (финализация). ✓
- `recalcPosition` пишет агрегаты только для `closed`; пустой набор трейдов — корректный вход (без деления на 0). ✓
- NULL-семантика: `entryOK/exitOK` false → `fill/profit/slippage` остаются NULL (AC-EDGE.13). ✓

## 7. Полнота/баланс, tol = 0.01%, partial_entry WARN vs volume_mismatch ERROR (реq 15/19, AC-EDGE.5, AC-ERR.6)

**Статус: ЧАСТИЧНО.**

- `syncTolerance = "0.0001"`, `syncMismatch` (trade_apply.go:317): требует `entryOK && exitOK`, сходимость полноты
  выходной заявки по инварианту §9 (`Σexit ≈ filled закрывающей ≤ tol`), затем баланс `|Σвх − Σвых| > tol·max` →
  рассинхрон. Пока полнота не сходится — эскалацию откладывает (AC-EDGE.13). ✓
- `|Σ входа − size| > 0.0001·size` → `TradePartialEntry()` (WARN, **не** эскалация). ✓
- Рассинхрон после сходимости → `TradeVolumeMismatch()` + `TradeUnconverged()` + возврат error. ✓
- **Отклонение:** «критическая эскалация (остановка робота)» реq 19/AC-ERR.6 (а также фатальность персиста
  AC-ERR.1) реализована только на уровне возврата error + метрика + ERROR-лог. Потребитель в live-пути —
  `TradeStreamHandler.SendTrade` (trade_stream_handler.go:51) — ошибку лишь логирует; робот реально **не
  останавливается**. Стоп-проводка от трейд-ленты к фасаду не реализована (тот же паттерн, что у order-хэндлера).
  Т.е. «остановка робота» по AC-ERR.1/AC-ERR.6 не подключена — эскалация уровневая (логи+метрики), без стопа.

## 8. Восстановление AccountsService.Trades + brokerretry + нефатальность (реq 16, AC-HAPPY.9/10, AC-ERR.2, constraints §6)

**Статус: СООТВЕТСТВУЕТ.**

- `ReconcileFromTrades` (trade_recovery.go) — `sync.Once`, обёртка `GetTrades` в `brokerretry.Retry`
  (bounded-окно 4/300ms→×2/cap 8s), применение тем же `ApplyTrade`-путём, дедуп по `trade_id`. ✓
- Нефатальность (AC-ERR.2): персистентный флап → ERROR-лог, деградация, live-путь продолжается. ✓
- `brokerretry.IsTransient/Retry` (brokerretry.go) — коды Unavailable/DeadlineExceeded/Canceled/ResourceExhausted,
  `ctx.Err()` → false, backoff с bounds/ctx.Done, Warn-лог. ✓ (вынос из engine/book_recovery выполнен)
- DI: `brokerTradesReader` c окном ~24ч (robot_process.go:272, tradesRecoveryWindow). ✓

## 9. Метрики трейд-ленты и readiness (реq 21, constraints §7, AC-HAPPY.9 / AC-ERR.1/2/6)

**Статус: ЧАСТИЧНО / НЕ СООТВЕТСТВУЕТ по полноте.**

Что есть:
- `TradeStreamMetrics` (trade_stream_metrics.go): `trading_trade_stream_{lost,reconnected,reconnect_exhausted}_total{account}`. ✓
- `TradeLensMetrics` (trade_lens_metrics.go): `trading_trade_lens_{slippage_entry,slippage_exit,profit}` histograms,
  `..._lag_seconds` gauge, `attributed_total{method}`, `rejected_external_total`, `unclassified_total`+`_volume`,
  `replayed_total`, `persist_fail_total`, `volume_mismatch_total`, `partial_entry_total`, `unconverged_total`. ✓
- Recovery: `trading_trade_recovery_retried_total`, `..._duration_seconds`. ✓
- Readiness-флаги `ProcessHealth.TradeStreamOK/TradeLensOK` включены в `Ready()` и `/readyz` (health_registry.go). ✓
- Дашборд `deploy/observability/grafana/dashboards/t-34-trade-stream-metrics.json` существует и монтируется
  compose'ом (docker-compose.yml:50, dashboards.yml). ✓

Отклонения по полноте (реq 21 — «все метрики ОБЯЗАН», «опциональность снята»):
1. **`trading_position_event_queue_depth`** (обязан — глубина FIFO-очереди позиции сериализации двух лент,
   AC-ERR.5) — **не реализован нигде** в коде (нет коллектора вообще). Отсутствует, как и `trading_positions_partial_entry`
   gauge с лейблом `{robot}` (вместо него — counter `trading_trade_lens_partial_entry_total` без robot-лейбла).
2. **Recovery-метрики неполны**: есть только `retried_total` + `duration_seconds`; отсутствуют
   `trading_trade_recovery_total`, `..._errors_total`, `..._replayed_total` (полный набор по constraints §7).
3. **Дашборд не согласован с реализацией**: дашборд ссылается на имена из constraints §7
   (`trading_slippage_entry_bucket`, `trading_positions_unconverged`, `trading_volume_mismatch_total`,
   `trading_trades_attributed_total`, `trading_trade_lag_seconds_bucket`, `trading_trade_recovery_total/errors/replayed_total`,
   `trading_position_event_queue_depth`, `trading_partial_entry_total` и т.д.), а реализация зарегистрировала
   **другой набор** `trading_trade_lens_*`. Совпали по имени только торговые `trading_trade_stream_*` и
   `trading_trade_recovery_{retried,duration}`. → Панели дашборда по трейд-ленте в основном **не найдут
   серий** (почти пустые). Это рассинхрон двух артефактов одной задачи (реq 21 deliverable).
4. **Readiness не доведён**: `SetTradeStreamOK/SetTradeLensOK` определены, по умолчанию `true`
   (robot_process.go:246), но **нигде в проде не вызываются** для установки `false` при деградации
   (торговый `onLost` трейд-стрима в DI только логирует; unconverged-grace отложен). → `/readyz` фактически
   **никогда не вернёт KO** по трейд-ленте (Доработка 4 «readiness = KO при trade_stream_exhausted/unconverged>grace»
   сведена к определению флага без реального управления). Liveness `/healthz` при живом процессе — зелёная (верно).

## 10. Проводка DI / main (AC-HAPPY.9, фрагтор задачи)

**Статус: СООТВЕТСТВУЕТ.**

- `robot_process.go`: `SetTradeStore`, `SetTradesReader(brokerTradesReader, 24h)`, `SetTradeRecoveryMetrics`,
  `SetTradeLensMetrics`, `TradeStreamProvider/Handler` Start (onLost), стартовый `ReconcileFromTrades`. ✓
- `container.go:199` / `factory.go:246` — `TradeStreamProvider()` / `NewRealTradeStreaming`. ✓
- `main.go:104` — `proc.TradeStream.Stop()`; `/metrics /healthz /readyz /health/robots`. ✓

## 11. Last-day (реq 22–26, AC-LD.1–5, t46-impact)

**Статус: СООТВЕТСТВУЕТ** (с зависимостью grace → T-38/T-39).

- AC-LD.1 (реq 22): финализация трейда после Stop воркера процессным стримом — `TestDB_LastDay_TradeFinalizedAfterRobotStop`. ✓
- AC-LD.2 (реq 24): форс-close пишет не-zero `signal_exit_price` — `TestDB_ForceClose_WritesSignalExitPrice`; ✓
  в коде `lastDayGate` в `onOpenSignal` отклоняет IntentOpen ДО `CreatePosition` (нет строк в лентах, AC-LD.3/реq 25). ✓
- AC-LD.4 (реq 23): остаток open после частичного форс-close — норма (зафиксировано; сверка не фабрикует). ✓
- AC-LD.5 (реq 26): кластер закрытий — параметрическая проверка (D3); **grace-граница и real-связка
  recovery_retry_budget ≤ grace — T-38/T-39** (документировано, вне T-34).

## 12. Документация (реq 20)

**Статус: СООТВЕТСТВУЕТ.** `docs/robot/{architecture,order-management,event-bus,position-book,store,observability,
README}.md` приведены под трейд-ленту (finam_trades/TradeStreamProvider/ApplyTrade/per-position сериализация/
единый автор метрик).

## 13. Тесты

**Статус: ЧАСТИЧНО** (документированные красные/флаки).

- Пройдены: юнит `trade_apply`, `brokerretry` (-race), мониторинг trade-lens; position-пакет целиком (unit). ✓
- Документированные красные/флаки (не регрессии более поздних фаз, но открыты):
  - `TestDB_ApplyTrade_RecalcPersist` (trade_apply_db_test.go:23) — красный: (а) мат. ожидание VWAP неверно
    `(100·2+101·3)/5 = 100.6`, тест ждёт `100.8`; (б) `CreatePosition` не персистит `close_order_id`
    (в миграции/INSERT нет close_order_id), поэтому в БД позиция без `close_order_id` → выходные трейды
    `o-close-db` не классифицируются → `exit_fill/profit/slippage_exit` остаются NULL и последующие
    `require.NotNil` падают.
  - `TestLoadHeld_NoGetOrders` (book_reconciled_test.go:135) — flaky (зафиксирован в checkpoint_phase-4).

---

## Расхождения и риски (приоритизировано)

1. **[Высокое] Метрики реq 21 неполны и несогласованы.**
   - `trading_position_event_queue_depth` (ОБЯЗАН) полностью отсутствует; `trading_positions_partial_entry{robot}`
     gauge отсутствует (заменён counter без robot-лейбла); recovery-набор неполон (нет total/errors_total/replayed_total).
   - Дашборд Grafana именует метрики по constraints §7, реализация — по `trading_trade_lens_*`; панели дашборда
     почти не совпадают с реальными сериями → дашборд-артефакт реq 21 фактически не работает.
2. **[Высокое] Readiness по трейд-ленте не доведён до конца (Доработка 4).** Флаги `TradeStreamOK/TradeLensOK`
   включены в `/readyz`, но ничто их не переводит в `false` при `trade_stream_exhausted`/`unconverged`; `/readyz`
   не отражает деградацию трейд-ленты (единственный ранний индикатор по спеке). Частично относится к T-38/T-39
   (grace), но событие `trade_stream_exhausted` детектится провайдером уже сейчас и не связано с readiness.
3. **[Среднее] Критическая эскалация AC-ERR.1/AC-ERR.6 не стопает робота.** Error из `ApplyTrade` доходит до
   `TradeStreamHandler.SendTrade` и только логируется; «остановка робота» при фатальном персисте/невосстановимом
   рассинхроне по трейд-ленте не подключена к фасаду.
4. **[Среднее] Красный DB-тест AC-HAPPY.5/6/7** `TestDB_ApplyTrade_RecalcPersist` (мат. ошибка VWAP 100.6≠100.8 +
   `CreatePosition` не пишет `close_order_id` → выход не классифицируется). Покрытие закрыто e2e/unit, но сам
   тест красный (документирован).
5. **[Низкое] Миноры:** (a) `robot_id NOT NULL` в миграции vs «nullable» в брифе; (б) int-оверлоад
   `PlaceOrder(int)` (вне скоупа робота); (в) flaky `TestLoadHeld_NoGetOrders`.
6. **[Зависимость] Grace-граница сходимости (unconverged>grace, readiness-by-grace), реальная связка
   `recovery_retry_budget ≤ grace` и позиционная сверка за сбойные/ночные окна — T-38/T-39** (документировано
   в спеке, вне скоупа T-34). В T-34 заложены метрики/флаги, но не действующая граница.

## Резюме вердикта

Большая часть реализации соответствует спеке: единый автор метрик, две точки пересчёта, NULL-семантика,
десятичный size сквозь конвейер, атрибуция order_id→метка, ленивая классификация, per-position сериализация,
bounded-ретрай recovery с нефатальностью, last-day гарантии, docs. Основные несоответствия сосредоточены в
**области наблюдаемости (реq 21 / constraints §7)**: обязательные метрики (`position_event_queue_depth`, часть
recovery-набора) отсутствуют, дашборд Grafana согласован с фантомными именами, а readiness `/readyz` по трейд-ленте
фактически не управляется. Дополнительно — критическая эскалация трейд-ленты (AC-ERR.1/6) сведена к логу/метрике
без реального стопа робота. Grace-часть readiness осознанно отложена в T-38/T-39.

Области: соответствие по разделам 1–6, 8, 10, 11, 12; ЧАСТИЧНО по разделам 7, 9, 13.

**Итог для релиза:** реализация функциональна, но перед закрытием требуют решения (приоритетно): (1) довести
наблюдаемость реq 21 до заявленного состава и согласовать имена дашборда с реализацией; (2) подключить
readiness-флаги/`trade_stream_exhausted`; (3) решить судьбу красного `TestDB_ApplyTrade_RecalcPersist`
(кандидат на правку артефакта фазы 4); (4) при необходимости — подключить реальный стоп робота по
AC-ERR.1/AC-ERR.6.
