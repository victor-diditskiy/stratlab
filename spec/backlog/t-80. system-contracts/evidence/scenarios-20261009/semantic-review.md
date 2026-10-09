# ST-SCENARIOS — смысловой разбор B

81 текст сохранён в sources-B.zip, полный SHA в manifest. Runtime/БД/network NOT_RUN.
Прочитаны config/variator/combinator/modifier/executor, CLI/DI и тестовые oracle,
T-15 REQ/AC/CON/fixes, T-67 CON-ERR-001/status. Caller search фиксирует отсутствие production
вызовов ValidateParams/generateBatchReport/generateIndividualReport/RegisterTradingSystem.
Ошибки теперь fail-fast по T-67, исторический T-15 continue сохранён как заменённый пункт.
Новые обязательства и края:

## 1. конфигурация и значения

Load читает YAML и Validate; исполняются только status=enabled. Description/scenario name/TS обязательны. Progression addition=start+i*factor, multiplicative=start*(1+i*factor); list копирует values; пустые parameters дают один base. Top-level progression iterations>0. Источник internal/scenario/config.go,variator.go; T-15 req1/2,HAPPY1–3/6,EDGE1–3.
Проверенный вывод: Addition0.5/0.25/4 →[0.5,0.75,1,1.25]; multiplicative1/0.1/3 →[1,1.1,1.2]. Factor0 сохраняет повторы. Нет enabled →error. Невалидный YAML →error. Валидация вложенных групп ограничена L-001.

## 2. комбинации и группы

Обычные параметры образуют декартово произведение; both связывает значения одинакового индекса. Or перечисляет отдельные альтернативы, его порядок зависит от map. Code перечисляет установленные параметры в порядке описания через newline. Материализуются все комбинации до запуска. Источник combinator.go; T-15 req3/HAPPY4, configs test_both/test_or, L-001/002.
Проверенный вывод: Два и три значения дают6 комбинаций; both длины2 и2 даёт2. Пустые параметры дают Code=base. Or двух простых списков2/3 даёт5 альтернатив, не6. Вложенный both внутри or имеет предел L-001.

## 3. применение и изоляция конфигурации

Modifier применяет только поля с scenario name/type, skip игнорирует. Числовые типы преобразуются через float64, pointer nil сохраняет nil; bool допускает true/1 строки, date — Unix seconds UTC. CloneConfig создаёт shallow copy struct. Источник modifier.go; T-15 req4/5,HAPPY5/ERR3. Unknown field молча игнорируется; L-003.
Проверенный вывод: Изменяемый скаляр новой копии не меняет исходный; вложенный pointer/slice остаётся общим до замены поля. Строка "3.5" для float становится0, не3.5. Неизвестный tag type возвращает error, неизвестный parameter не warning. Non-pointer CloneConfig →error; nil pointer может panic.

## 4. исполнение, ошибки и отмена

Executor проверяет доступность всех enabled TS до прогревов; выбирает базовый config из DI TS. DateFrom/To сценария либо UTC2024-01-01/2024-12-31 переопределяются date_from/date_to комбинации. Sequential возвращает первую ошибку; parallel workers получают TS.Clone, cancel останавливает новые задания, выполняющиеся завершаются, затем error. ExecuteCombination recover превращает panic в error. Источник executor.go; T-67 CON-ERR-001 заменяет T-15 req7/ERR4. L-004.
Проверенный вывод: Ошибка TS executor возвращается caller, дальнейшие комбинации не планируются после cancellation. Уже опубликованные результаты не откатываются пакетом. Result.Execution=nil →error. Nil TS/config в executeCombination даёт warning+успешный skip, поэтому nil Clone DivFarming не доказывает выполненный прогон.

## 5. прогрев и результат комбинации

PriceCache nil — без прогрева; default прогревает tickers через provider, futures прогревает instrument types и Si/SBRF/GAZR/Gold/SILV. Ошибки прогрева логируются и запуск продолжается. Комбинация вызывает TSExecutor и учитывает IsSkipped; публикация/context принадлежат report-metrics. Источник executor.go, cmd/app/scenario/main.go; L-005.
Проверенный вывод: Unsupported cache provider пропускается. Execution сохраняется per-combination, сценарий не общая транзакция. Существование generateBatchReport не обещает вызов: production callers отсутствуют; T-15 обязательный aggregate CSV не выполнен (L-005).

## 6. feature importance

Две research CLI читают canonical report batches, строят9 признаков из idempotency key, классифицируют метрики по распределению и запускают BorutaDefault либо wlattner RF100 trees. Missing feature →error, malformed numeric →0. Результат сохраняется по каждой метрике. Это анализ уже полученных отчётов, не trading decision. Источник cmd/app/feature_importance/*/main.go,plan.md; L-006.
Проверенный вывод: Пустая матрица завершает команду без обучения. Malaschitz recovery_factor ошибочно берёт AvgLossPercent; wlattner avg_win_percent берёт AvgWinProfit. Эти подмены не изменяют определения канонических метрик report-metrics. Seed/holdout/causal correctness не установлены.

## 7. хранение исследовательских результатов

FeatureImportanceStore сохраняет JSON parameters/data и execution_count; Save выполняет INSERT. Get ищет ts_name/metric_name/parameters/distribution; sql.ErrNoRows →nil,nil. Тип библиотеки в ключ не входит. Источник store/feature_importance*, DDL20260713/14; L-007. Labels dictionaries/bindings и JSONB execution parameters различаются по offline-trading REQ003.
Проверенный вывод: Две библиотеки с одинаковыми ключевыми фильтрами не изолированы Type. Повтор Save не upsert, может unique violation. Distribution не возвращается SELECT; wlattner передаёт пустую строку в JSONB и может получить SQL error. Не выдумывается успешное сохранение.

## 8. предел исследовательского сравнения

Futures comparison вызывает HandleCandle напрямую через synchronous InMemoryBus, записывает сигналы и самостоятельно меняет position. FilteredTrend comparison использует standalone strategy.Run/SendPrice и recordingOrderPlacer. Эти входы не проверяют managed WarmUp/Engine/lease/broker execution. Momentum classic считает close-open на горизонтах7/14/30/90/180 дней; execution_statistic_research печатает цепочки одного заданного execution. Источники cmd/strategy_comparison_tests,cmd/momentum/classic,cmd/execution_statistic_research; L-008.
Проверенный вывод: Futures compare проверяет наличие пары дат (с допуском выхода1min) для каждой baseline сделки, не PnL/side/биекцию. Пустой baseline даёт true. Filtered compare проверяет только exit>entry/opposite side своего файла. Late momentum horizon обрезается последней датой; это не полный forward return.

## Проверка ограничений и полноты

- GAP-SCENARIOS-001: T-15 не определяет nested both/or; config/combinator/tests и YAML проверены. Validate не рекурсивен: GenerateValues negative nested iterations может panic; both одинаковой нулевой длины проходит. Or→both генерирует parent indices, а не дочерние поля; buildCode может быть пустым. TestOrParamWithBoth закрепляет parent key, не экономический смысл.

- GAP-SCENARIOS-002: T-15 req3/HAPPY4 требует comma code; full nested/size oracle отсутствует. Code newline вместо запятых T-15; duplicate names перезаписываются в map, or order нестабилен, дедупликации/ограничения размера нет. Materialization может исчерпать память.

- GAP-SCENARIOS-003: T-15 ERR3 обещает warning; req5 clone не устанавливает deep изоляцию, проверены modifier/test/caller search. CloneConfig копирует pointer/slice aliases; число в строке превращается0, integer проходит float64 с потерей больших значений. ValidateParams не вызывается production; unknown params без warning.

- GAP-SCENARIOS-004: T-15 req1/5,ERR2/base-config periods; T-67 CON-ERR-001 разрешает fail-fast вместо continue, это согласованная замена, не дефект. base_config отсутствует, используется DI config; date defaults2024 вместо base dates. Clone вне recover может panic; nil clone внутри combination skip. skipped счётчик пишется atomically, но log читает напрямую. Context-aware scheduling не отменяет уже опубликованные записи.

- GAP-SCENARIOS-005: T-15 req6/HAPPY7: индивидуальный и агрегированный CSV с combination filename. TSExecutor может писать собственный CSV, это не scenario pivot. generateIndividualReport stub, generateBatchReport не вызывается production. Prewarm использует base config до combination date override, pools сохраняют старый диапазон при reuse; default worker5. cmd регистрирует signal handler после Execute и ждёт signal после успеха.

- GAP-SCENARIOS-006: Feature plan и report-metrics oracle сопоставлены с обеими loadData; отдельного полного spec для ML нет. Malaschitz recovery_factor←AvgLossPercent; wlattner avg_win_percent←AvgWinProfit. Legacy scalar report fields могут не отличать NULL от0 (canonical projection MIG003), нет независимой проверки соответствия learning labels.

- GAP-SCENARIOS-007: Feature store/interface/DDL+два consumers; полноценный spec для identity/retry не найден. Get/unique без Type, Save INSERT вместо comment upsert; SELECT не возвращает distribution. Wlattner distribution empty string передаётся JSONB, недопустимый JSON. Concurrent check-then-insert не atomic get-or-create.

- GAP-SCENARIOS-008: Comparison main/tests, momentum classic/Store и execution_statistic_research; полного spec для этих ограничений нет, docs cubes относятся UI. Futures игнорирует HandleCandle error, не вызывает WarmUp; сравнение не биективно и без economics. Filtered global now может сдвинуть timestamp: unbuffered send подтверждает получение, не завершение предыдущего бара; warmup slice без clamp. Momentum profits absolute, late horizons укорочены; chain statistic считает Profit0 win, continuation строго>0, последний исход включён в denominator, empty total делит0.

T-15 aggregate CSV SPEC_ONLY проверен caller search, альтернативный TSExecutor CSV не pivot.
TestOrParamWithBoth принимает parent index, поэтому зелёный historical test не доказывает вложенное
раскрытие. Shallow config копия не исправлена worker TS.Clone. Общие GAP-OFFLINE-007 применимы.
Feature store рассмотрен с DDL и обоими consumers, не по имени Save. Hypothetical training quality
не объявлена PASS. Compare harness не runtime engine validation. UI cubes переданы ST-INTERFACES.
