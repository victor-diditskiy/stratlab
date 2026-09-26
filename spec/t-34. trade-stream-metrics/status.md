# status — spec/t-34. trade-stream-metrics (фаза 9)

Трекинг задач по AGENTS.md.

## Фаза 9 — Закрытие результатов повторного gap-аудита (IMPORTANT/MINOR, ВСЕ COMPLETE)
Решение владельца: «полный пакет». Подробности — checkpoint_phase-9.yaml и fixes-and-updates.md §9.

## task-9.7 — Ограничения задокументированы (COMPLETE)
- lag-часы (§7), coarse re-arm TradeLensOK, /health/robots обогащение, recovery_pending, multi-close — зафиксированы в
  fixes-and-updates §9.7 как вне T-34/T-38-T39 (без правок).

## task-9.6 — Уточнение механизма ретрая персиста (COMPLETE)
- fixes-and-updates §8.3/9.6: собственный bounded-цикл insertTradeWithRetry вместо буквы «общий brokerretry.Retry»
  (IsTransient — gRPC-only → DB-insert не ретраялся бы). DB-транзиентность — задел T-38/T-39.

## task-9.5 — ctx.Done при ретрае персиста (COMPLETE)
- trade_apply.go: при ctx.Err() != nil — ошибка отмены БЕЗ escalateCritical/escalateFatalPersist (штатная остановка,
  не ложный AC-ERR.1-стоп).

## task-9.4 — partial_entry_total: только ПЕРЕХОД в true (COMPLETE)
- monitoring: partialPrev+mutex per-робот; инкремент только на false→true. Тест TestTradeLensMetrics_PartialTransition.

## task-9.3 — Тесты недостающих AC-семантик (COMPLETE)
- AC-EDGE.7 TestPositionStore_RevertClosingKeepsSignalExitPrice (store, реал. БД).
- AC-EDGE.1 TestDB_ApplyTrade_EntryBeforeOpenOrderID (position, реал. БД) — трейд раньше open_order_id.
- AC-EDGE.2 TestRecalc_PerTradeDataRetained_AggregateOnly (unit) — агрегат vs per-trade.
- AC-EDGE.4 TestRecalc_ClosedNoTrades_NullMetrics (unit) — пустой набор.
- AC-EDGE.12 TestTradeStore_TradesSchema_Invariants (store) — NOT NULL + индекс по схеме.

## task-9.2 — profit: кастомные бакеты (COMPLETE)
- profitBuckets [-1e6..1e6] симметричный; trading_profit на них (знакопеременные/крупные значения). Тест le="1000".

## task-9.1 — unclassified → ЧИСЛО (COMPLETE)
- TradeUnclassified(robotID, count int); Set(float64(count)); trade_apply передаёт lens.unclassifiedN. Тест GaugeSetState.

## Фаза 8 — Доработки по gap-аудиту (task-8.1..8.7, ВСЕ COMPLETE)
Подробности и критерии — в checkpoint_phase-8.yaml; отклонения/решения владельца — в fixes-and-updates.md §8.

## task-8.7 — Housekeeping (мёртвый код, документация) (COMPLETE)
- depends_on: []
- Реализовано: удалён мёртвый `TradeStore.FindByOrderID` (+ test); `stage_changelog.md` обновлён
  (фаза 8 в шаге 5); flaky `TestLoadHeld_NoGetOrders` зафиксирован кандидатом T-38/T-39.

## task-8.6 — Recovery-параметры в конфиг (Доработка 3) (COMPLETE)
- depends_on: []
- AC: AC-HAPPY.10, AC-ERR.2
- Реализовано: `config.RecoveryConfig` {MaxAttempts,BackoffBase,BackoffCap,Window,Limit} + Default/Validate;
  DI: RobotProcessConfig.Recovery, ApplyProcessConfig-валидация, book.SetTradeRecoveryBudget,
  brokerTradesReader.limit + tradesRecoveryWindow(Window); `tradeRecoveryBudgetOrDef()` в trade_recovery.
  Связь `recovery_retry_budget ≤ grace` — T-38/T-39.

## task-8.5 — trade_lag при обработке, а не на закрытии (COMPLETE)
- depends_on: []
- Реализовано: `TradeLagObserve(robotID, time.Since(ev.TransactAt).Seconds())` на `applyTrade`;
  `TradeQualityObserve` без параметра lag; recalc в lag не участвует.

## task-8.4 — Gauge-семантика метрик (COMPLETE)
- depends_on: []
- Реализовано: `TradeUnclassified(robotID,bool)`, `TradePartialEntrySet`, `TradeUnconvergedSet` (0/1);
  `setGauge`/`boolFloat`; counter-скорость только на переход true; recalcPosition на Set-состояние.
- Тесты: TestTradeLensMetrics_GaugeSetState (уровень падает при сходимости, не растёт).

## task-8.3 — Bounded-ретрай персиста трейда (AC-ERR.1) (COMPLETE)
- depends_on: [task-8.1]
- AC: AC-ERR.1
- Реализовано: `insertTradeWithRetry` (bounded, бюджет из конфига recovery); после исчерпания —
  TradePersistFail + escalateCritical (readiness) + escalateFatalPersist (стоп). Идемпотентность по trade_id
  сохраняется. Классификация DB-транзиентности для brokerretry — задел T-38/T-39.

## task-8.2 — Re-arm readiness-флагов (TradeStreamOK/TradeLensOK) (COMPLETE)
- depends_on: [task-8.1]
- AC: AC-ERR.1
- Реализовано: tradeStream.onReconnected + TradeStreamProvider.SetOnReconnected (→ SetTradeStreamOK(true));
  book.SetOnTradeLensHealthy (→ SetTradeLensOK(true)) на успешном recalc + TradeUnconvergedSet(false).

## task-8.1 — Гибридная эскалация AC-ERR.1/6 (COMPLETE)
- depends_on: []
- AC: AC-ERR.1, AC-ERR.6
- Реализовано: `escalateFatalPersist` (AC-ERR.1 — реальный стоп процесса через StopCancel/корневой cancel)
  разделён от `escalateCritical` (AC-ERR.6 — readiness + CRITICAL). DI: SetOnFatalPersist → SetTradeLensOK(false)
  + proc.StopCancel(); main.go — proc.StopCancel = cancel.

## task-7.6 — Остаток open после частичного форс-close — норма (D6) (COMPLETE)
- depends_on: [task-7.2]
- AC: AC-LD.4
- Реализовано: AC-LD.4 зафиксирован (не-фабрикование: сверка НЕ авто-закрывает остаток open). Кода нет.

## task-7.5 — lastDayGate — полный no-op лент (D5) (COMPLETE)
- depends_on: [task-3.2]
- AC: AC-LD.3
- Реализовано: TestDB_LastDayGate_NoOpOnLents (отказ gate до draft → ноль строк в finam_positions/orders/trades);
  unit-gate уже есть в book_test.go.

## task-7.4 — Форс-закрытие пишет signal_exit_price (D4) (COMPLETE)
- depends_on: [task-3.2]
- AC: AC-LD.2
- Реализовано: TestDB_ForceClose_WritesSignalExitPrice (signal_exit_price = close-цена 15:00-свечи, не 0/nil).

## task-7.3 — Проверка параметров сверки под кластер last-day (D3) (COMPLETE)
- depends_on: [task-5.1, task-6.4]
- AC: AC-LD.5
- Реализовано: проверка bounded-окна recovery (≈4/300ms→×2/8s) и окна 24h GetTrades; readiness-наблюдаемость
  (trade_stream/unconverged, ProcessHealth.TradeStreamOK/TradeLensOK). Grace-граница — T-38/T-39. Логику не меняем.

## task-7.2 — Гарантия «ленты живут после Stop робота» (D2) (COMPLETE)
- depends_on: [task-7.1]
- AC: AC-LD.1
- Реализовано: треб. 22 и AC-LD.1 уже зафиксированы в спеке (охват closing→BizStop 15:00 / nil→BizStop).

## task-7.1 — Регресс: финализация трейда после остановки робота (D1) (COMPLETE)
- depends_on: [task-4.3]
- AC: AC-LD.1
- Реализовано: TestDB_LastDay_TradeFinalizedAfterRobotStop (open→closing→Facade.Stop→процессный order-стрим
  closing→closed→ApplyTrade выхода→агрегаты profit/slippage финализируются после Stop воркера).

## task-6.4 — Метрики и хелсчеки трейд-ленты (COMPLETE)
- depends_on: [task-6.2]
- AC: AC-HAPPY.9, AC-ERR.1, AC-ERR.2, AC-ERR.6; треб. 21
- Реализовано: monitoring/trade_lens_metrics.go (Trading lens: quality slippage/profit/lag, атрибуция
  attributed{method}/rejected/unclassified_total+volume/replayed, персист persist_fail AC-ERR.1, сходимость
  volume_mismatch AC-ERR.6/partial_entry/unconverged); интерфейс tradeLensMetrics + nopTradeLens + сеттер
  (shared.go/book.go); запись из trade_apply.go (атрибуция/персист/реплей/неклассиф/качество/рассинхрон);
  readiness ProcessHealth.{TradeStreamOK,TradeLensOK} + Ready() + SetTradeStreamOK/SetTradeLensOK (health_registry.go);
  DI: канал метрик трейд-ленты + стартовый ReconcileFromTrades.
- Тесты: trade_lens_metrics_test.go (registration+counters), health_registry_test.go (readiness деградация).

## task-6.3 — Обновление документации и диаграмм docs/ (COMPLETE, агент)
- depends_on: [task-6.2]
- Реализовано: docs/** (architecture, order-management, position-book, observability, store, event-bus, README)
  приведены под трейд-ленту: finam_trades, TradeStreamProvider/TradeStreaming/RealTradeStreaming, ApplyTrade,
  per-position сериализация двух лент, метрики потока, единый автор метрик (треб. 20).

## task-6.2 — Сквозной e2e: сигнал→заявка→трейд→закрытие→догон (COMPLETE)
- depends_on: [task-6.1]
- AC: AC-HAPPY.1/2/5/6/7/8 (ед. автор метрик треб. 8/20)
- Реализовано: trade_apply_e2e_test.go (TestE2E_TradeLens_FullFlow на реальной БД: open→opening→стрим→open→
  ApplyTrade вход→close→closing→стрим→closed→ApplyTrade выход 3/4→догон 1/4; финальные profit/slippage и
  NULL-семантика); db_integration_test.go TestDB_AsyncWorker_OpenClosePersist приведён к single-author
  (open/close через ApplyOrderState + SetTradeStore).

## task-6.1 — Сборка/подписка TradeStreamProvider в DI (COMPLETE)
- depends_on: [task-2.3]
- AC: AC-HAPPY.9
- Реализовано: DI TradeStreamProvider/TradeStreamHandler (SetTradeStreamMetrics, SetTradeHandler, Start на жизнь
  процесса, TradeStream/TradeHandler в RobotProcess, Stop в main); провязка трейд-сторов книги (SetTradeStore,
  SetTradesReader+brokerTradesReader 24h окно, SetTradeRecoveryMetrics, стартовый ReconcileFromTrades).

## task-5.0 — Вынос общего brokerretry (COMPLETE)
- depends_on: []
- AC: AC-HAPPY.10, AC-ERR.2 (контракт категоризации/backoff)
- Реализовано: internal/trading_robot/brokerretry (IsTransient + Retry); engine/startup_retry.go сведён к константам;
  book_recovery.go/order_apply.go — isRetryableOrderErr заменён на brokerretry.IsTransient.
- Тесты: brokerretry_test.go (-race IsTransient/Retry, backoff/bounds/ctx.Done); engine интеграция зелёная.

## task-5.1 — ReconcileFromTrades (recovery) (COMPLETE)
- depends_on: [task-4.3, task-2.3, task-5.0]
- AC: AC-HAPPY.9, AC-HAPPY.10, AC-ERR.2
- Реализовано: internal/trading_robot/position/trade_recovery.go (ReconcileFromTrades: bounded-ретрай GetTrades
  через brokerretry.Retry, применение тем же ApplyTrade путём, нефатальная деградация AC-ERR.2, метрики
  trading_trade_recovery_{retried_total,duration_seconds}); интерфейс tradesReader + tradeRecoveryMetrics
  (shared.go), поля/сеттеры (book.go), метрики (monitoring/metrics.go), ToTradeEvent (order_stream).
- Тесты: trade_recovery_test.go (AC-HAPPY.9/10, AC-ERR.2, dedup, once, no-source), trade_recovery_db_test.go
  (integration с реальной БД — AC-HAPPY.9).

## Открытые/известные (вне фазы 6)
- Pre-existing красный DB-тест TestDB_ApplyTrade_RecalcPersist (артефакт фазы 4): математическая ошибка
  ожидания VWAP (данные 2@100+3@101 дают 100.6, ждёт 100.8) и сетуп без close_order_id (CreatePosition его
  не пишет) — не регрессия фазы 6. Кандидат на правку артефакта фазы 4.
- Pre-existing флак TestLoadHeld_NoGetOrders (зафиксирован в checkpoint_phase-4) — не регрессия.
- Grace-граница сходимости трейд-ленты (unconverged>grace, readiness) и позиционная сверка — зависимость
  T-38/T-39; в фазе 6 заложены метрики (trade_stream_exhausted/unconverged) и readiness-флаги (TradeStreamOK/
  TradeLensOK), реальная граница grace — T-38/T-39.
