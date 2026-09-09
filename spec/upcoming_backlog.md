# Upcoming backlog — отложенные задачи

Регистрация осознанно отложенных задач из завершённых t-NN (чтобы не терялись). Формат: источник,
суть, объём, куда предлагается отнести. При взятии задачи в работу — создать `spec/t-NN.<slug>/`
по флоу и удалить пункт отсюда.

---

## Из t-24. multi-robot (завершена 2026-09-09, Шаг 7 — checkpoint_phase-6.md, final-verification.md)

### 1. In-flight состояние при критической ошибке воркера (рассинхрон БД↔брокер)
- **Источник:** fixes-and-updates.md, Задача 2 (статус: ОТЛОЖЕНО; final-verification Finding-5).
- **Суть:** критическая ошибка воркера AsyncBus даёт ReasonCrash + авто-рестарт по backoff, но
  потерянный in-flight (ордер выставлен у брокера, не персистнут) отсутствует в БД → книга
  рассинхронизирована → рестарт может дать дублирующую/пропущенную сделку.
- **Объём:** краткосрочно — трактовать критическую ошибку воркера как errored БЕЗ авто-рестарта +
  сверка книги с брокером перед рестартом (RestorePositions дострогать чтением broker-orders);
  залогировать/замерить переход явно. Стратегически — pgqueue / transactional outbox
  (частично пересекается с t-27. persistent-closing — сверить при взятии).
- **Предлагаемое место:** t-26 (краткосрочное смягчение) + t-27 (стратегическое).

### 2. Stuck-sweep — периодическая зачистка orphaned running-run'ов
- **Источник:** fixes-and-updates.md, Задача 4 (статус: ОТЛОЖЕНО; final-verification Finding-5).
- **Суть:** `CloseStuckRuns` вызывается только в `RunManager.StartRun` (run_manager.go:26); если
  процесс упал жёстко, а робот в errored — призрачный `running`-run висит в БД вечно.
- **Объём:** stuck-sweep в reconcile супервизора для неактивных роботов (running → crashed,
  exit_reason="stuck_sweep") или отдельный StuckSweeper на интервале реконсиляции.
- **Предлагаемое место:** t-28. instance-lease (проработан `spec/t-28. instance-lease/proposal.md`:
  lease/ttl в robot_runs решает и stuck-sweep — зачистка истёкших lease в AcquireRun, и защиту
  от двух рантаймов). Если t-28 не берётся, зачистку можно сделать отдельно в t-26.

### 3. MIC-сверка dispatchBar (AC-HAPPY.4)
- **Источник:** final-verification Finding-4; AC-HAPPY.4 (acceptance_criteria.md, помечен отложенным).
- **Суть:** `dispatchBar` сверяет только `Ticker` без `SecurityBoard`/MIC — одинаковые trade codes на
  разных площадках кросс-доставляются.
- **Блокер:** в `store.PriceCandle` нет board/MIC — честная сверка невозможна без изменения типа
  (слой t-25). Взять вместе с вопросом обогащения свечи площадкой.
- **Предлагаемое место:** t-25 (multi-symbol-price-provider) или t-26.

### 4. Хелс-наблюдаемость поверх HealthSnapshot (задел t-24)
- **Источник:** requirements R6.28/AC-HAPPY.12 (интерфейс `engine.Engine.HealthSnapshot()` реализован
  в phase-6; построение наблюдаемости — по плану t-26).
- **Суть:** HealthRegistry/`/healthz`/`/readyz`/`robot_ready` — отсутствуют; снимок движка готов как
  источник фактов.
- **Предлагаемое место:** t-26 (robot-metrics) — основной план.

### 5. Паники C-класса per-symbol провайдера + паник-счётчики
- **Источник:** proposal §4.4 (R5.24); final-verification §2 «открыто, t-26».
- **Суть:** recover не добавлен на per-symbol подчасти провайдера (`runReader`/`reconnect`);
  метрики `robot_panic_total`/`shared_panic_total` не введены (инкрементов в коде нет).
- **Предлагаемое место:** t-26.

### 6. robotID-лейблы сигнальных/исполнительных метрик, унификация `trading_*`
- **Источник:** proposal §4.3-7, Задача 6 fixes-and-updates (final-verification §2).
- **Суть:** `SignalRejected(_ /*robotID*/, …)` — robotID дропается; унификация префиксов `trading_*`.
- **Предлагаемое место:** t-26.

### 7. Отложенные задачи 1–4/6/7 proposal §7 (t-24)
- **Источник:** proposal §7, перенесены из t-24 без реализации (final-verification §2).
- **Суть:** fills-атрибуция (детализация исполнения), сверка DB↔broker позиции, риск-лимиты,
  order-interleaving (упорядочение заявок), очистка `Executor.seen`.
- **Предлагаемое место:** оценивать при планировании t-26/t-27.
