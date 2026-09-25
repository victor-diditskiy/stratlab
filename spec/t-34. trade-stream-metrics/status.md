# status — spec/t-34. trade-stream-metrics (фаза 7)

Трекинг задач по AGENTS.md.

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
