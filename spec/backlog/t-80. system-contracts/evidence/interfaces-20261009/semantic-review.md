# ST-INTERFACES — смысловой разбор B

206 источников сохранено, runtime/HTTP/DB/browser NOT_RUN.
Прочитаны все зарегистрированные handlers, существенные store paths,frontend hooks/routes/cube/metric
normalization и TUI commands/selection/progress/calculators; источники T-5/6/7/9/10/11/18/67.

## 1. HTTP маршруты и ответы

Server регистрирует GET health/executions/reports/deals/execution_labels/label_values/scenario-filters/available-trading-systems/metric-distribution под /api/v1 и GET /api/v2/reports/general; DELETE /api/v1/executions. JSON успех, http.Error для failure; OPTIONS204 и CORS*. cmd/api слушает :8081. Источник internal/api/server.go,cmd/api/main.go; T-18 proposal. L-001.
Проверенный результат/граница: Неизвестный route404, несовместимый method405. OPTIONS не выполняет domain operation. API не предоставляет endpoint запуска TS/scenario; T-18 это предложение, не реализованная гарантия.

## 2. фильтры executions/reports/deals

Executions принимает повторяемые execution_id/id, ts_name,idempotencyKey, JSON parameters scalar→array, limit default500; без содержательного фильтра400, requested IDs без найденных404. General v2 принимает execution_id(single), ids(JSON/CSV),parameters arrays,dates RFC3339,limit/cursor. Reports v1 возвращает data строкой JSON; label names AND, values OR внутри имени/AND между именами. Deals использует execution_id и positive limit. Источники api handlers/store; L-002.
Проверенный результат/граница: Пустой execution filter400; ts_name без совпадений →200 executions[]. Total reports — число строк страницы, не полный count. Malformed optional JSON/date может быть проигнорирован; invalid filter_by_metrics имеет предел L-002. Deals без execution_id не запрещает широкую выборку.

## 3. удаление executions

DELETE требует непустой ids JSON array; пустое тело/невалидный JSON/пустой массив400. Store последовательно удаляет deals,bindings,reports_general,reports,executions; возвращает RowsAffected последней операции. Заимствует tx из ctx, HTTP его не создаёт. Источники delete_executions.go,ExecutionStore.DeleteBatch; L-003.
Проверенный результат/граница: Несуществующие IDs дают deleted_count0; SQL failure500. Частично выполненные операции без внешней transaction не откатываются. Frontend подтверждает число выбранных перед DELETE, очищает selection при успехе; не обещает атомарность сервера.

## 4. метрики, справочники и scenario filters

API сохраняет canonical nullable metrics/context/provenance, execution profit_fraction в долях и deprecated profit_rel*100; win_rate alias payoff_ratio. Metric distribution требует поддержанное имя, иначе400; formulas/NULL semantics принадлежат report-metrics. TS names из Factory, labels/values из dictionaries. Scenario filters читает все config/scenario/*.yaml и flatten both/or, включая disabled. Источники handlers, T-67/MIG003, T-19/MIG016. L-004.
Проверенный результат/граница: Явный canonical null не заменяется alias/нулём. Unsupported math_expectation400; ошибка SQL500. Ошибка любого scenario YAML приводит500 всего списка; отсутствие factory503. Неявный progression type имеет предел L-004.

## 5. frontend фильтры и локальное состояние

React Query hooks передают AbortSignal и выбрасывают ApiError на non-2xx. Initial filters: URL→localStorage page key→empty; query parameters сериализуют dates с UTC suffix, повторяют execution_id. Saved filters/comparison IDs и theme локальны. Routes executions/reports/comparison/cube/scatter; metric aliases нормализуются по наличию canonical property. Источник frontend/src/api/hooks.ts,hooks/useFilterState.ts,utils,App.tsx; T-67, CODE_ONLY state; L-005.
Проверенный результат/граница: Canonical profit_fraction:null вместе с profit_rel:10 остаётся null; canonical0 остаётся0. При отсутствии canonical alias10 points →0.1. Delete success инвалидирует executions; reports/deals/comparison могут оставаться stale (L-005).

## 6. куб, графики и отчёты

Cube строит3 оси по idempotency_key и finite numeric metric; одинаковая координата перезаписывается последним report. Heatmap исключает null/nonfinite, percentile=count(<=value)/n, max100; global либо per-layer шкала. Reports/Deals/Capital модальные окна используют сохранённые данные, formatting и canonical null правила report-metrics. Источник CubePage,Scatter3DPage,report modals,heatmap; docs 3D-4D Кубы/T-18/T-67. L-006.
Проверенный результат/граница: Null не становится нулевой точкой/цветом; равный максимум зелёный. Cube запрашивает limit5000, hook не следует next_cursor. Empty fetch не очищает старый cubeData. На B нет отдельной4D route, docs не доказательство реализации.

## 7. TUI выбор цен и прогресс

Matador: menu→тип инструмента→tickers→dates→confirm→progress/result. Manual tickers sorted, требуется хотя бы один фактически выбранный. Manual dates YYYY-MM-DD/from<=to/not future, to23:59:59. Loader стартует после подтверждения и channel updates отображают per-ticker states; Done0 отмечает отсутствие данных. Источники console/matador,common/menu; T-5 APP и T-6; L-007.
Проверенный результат/граница: Невалидный диапазон не запускает manual load. При отсутствии LastLoadDate preset выбирает последние30 дней. Общий progress completed/total, не среднее ticker процентов T-5. Отмена через Escape во время загрузки не реализована; background load не получает ctx UI.

## 8. TUI аналитика и TS

SMA запускает выбранный supertype,1d/default periods, показывает статистику и сохраняет errors в logs/sma. Momentum показывает Statistic.Errors. Dividends читает config/dividends.yaml и ctx timeout=3*TimeoutSeconds (default10 при0). TS выбор использует Factory.WithTradingSystem.Execute. Источники console/sma,momentum,dividends,trading_systems,matador/model; T-7/9/10/11. L-008.
Проверенный результат/граница: Частичные ticker errors видны отдельно от успешного возврата calculator. Ошибка записи SMA error log не откатывает calculation. Выбранные UI даты/tickers не применяются в TS config (L-008); RunTradingSystem helper stub не альтернативная реализация.

## 9. экспорт CLI и границы UI

Finam target/list/daily CLI вызывают exporters и Saver: SaveToFile reverse batch order, SaveToFileV2 forward lines/CRLF, файл перезаписывается. Ошибка записи panic, каталоги автоматически не создаются. MOEX concatenated history CLI имеет свой экспортный путь; смысл цен у market-data. Источники cmd/finam,cmd/moex,internal/saver. L-009.
Проверенный результат/граница: SaveToFileV2 сохраняет title и каждую строку+CRLF; существующий файл заменяется, не append. Ошибка FS не успешный nil. CLI запускают отдельные операции, API read route не запускает loader/backtest.

## Исторический oracle и исключения

- GAP-INTERFACES-001: T-18 не задаёт полный auth/lifecycle; проверены Server и cmd/api. В приложении нет auth middleware и server timeouts/graceful shutdown; CORS* не access control. Несколько handlers используют Background вместо request context. Внешняя защита не исследована и не предполагается.

- GAP-INTERFACES-002: API handlers+store+frontend consumers; полноценный фильтрационный spec кроме T-67 отсутствует. Malformed parameters/dates молча игнорируются, v2 filter_by_metrics пишет500 без return и продолжает SQL/JSON. v1 label lookup error превращается в no-match. limit не везде валидируется; invalid UUID может дать500. CreatedAt форматирует literal Z без UTC conversion; deals делает UTC.

- GAP-INTERFACES-003: ExecutionStore.DeleteBatch/caller HTTP, frontend confirmation; транзакционное обещание в spec не найдено. HTTP не создаёт transaction, ошибка после удаления deals оставляет частичный результат. Args SQL параметризованы; это не гарантия общей атомарности. Фактическое удаление не выполнялось.

- GAP-INTERFACES-004: Scenario config default progression сравнен с API classifier; T-67/MIG003 metric oracle сохранён. classifyParameter распознаёт только explicit progression; empty type становится label_value без values. Все YAML валидируются каждый запрос, CWD-dependent. Labels dictionary не доказывает наличие bindings новых executions (GAP-OFFLINE-003).

- GAP-INTERFACES-005: hooks/state/fixtures, T-67 canonical compatibility учтено. Delete invalidates executions only, deals staleTime Infinity. useFilterState читает URL только при initial/mount, дальнейшая URL navigation не отдельный subscription. JSON storage местами cast без schema check, write failures не перехватываются.

- GAP-INTERFACES-006: docs/3D-4D Кубы описывает отдельные3D/4D views и полный визуальный анализ; actual App/Cube/API hooks. Один3D cube route; limit5000 без cursor continuation, duplicate coordinates last wins, empty fetch сохраняет старый cube, смена осей при неизменной fetch identity может не rebuild. Heatmap всегда high=green, не учитывает lower-is-better metric direction.

- GAP-INTERFACES-007: T-5 APP требования/AC: DD.MM.YYYY, Escape cancel/back, empty-history manual, average progress; T-6 StateAccessor. Фактически YYYY-MM-DD, empty-history30days, Escape часто сбрасывает главное меню; progress не обрабатывает key cancellation. completed/total и final render все tickers во всех колонках. Manual selectedCount считает false map keys; empty Down→cursor-1, Toggle может index panic. T-6 PriceState/StateAccessor отсутствуют, screens держат *Model.

- GAP-INTERFACES-008: T-11 UI configuration/запуск и выбранный период/tickers; model/confirm/Factory прослежены. Model получает UI dates/tickers, но не ApplyConfig; Factory.Execute использует исходную TS. Выполнение синхронно в Update, может блокировать UI. SMA/Momentum background commands меняют поля screen из worker; no dedicated cancellation.

- GAP-INTERFACES-009: Saver/cmd callers и market-data responsibility; отдельного полного export error oracle нет. os.WriteFile0777, panic на error несмотря на error signature, SaveToFile joins batches без дополнительного separator, reverse batches; не atomic temp+rename. CLI реальные exporters/DB не запускались.

T-6 file inventory подтверждает отсутствие StateAccessor/state split; dependency direction сохраняется
как устойчивое CON, точный layout не превращён в вечное обязательство. T-18 proposal без доказательства
реализации запуска TS через SPA: route отсутствует; будущая возможность не объявлена текущей нормой.
Canonical reports nullable/units уже MIG003, проверены consumer mapping/hook/formatting, не повторены
формулы. HTTP cancellation/readiness переданы OBS; FS/network operations не выполнялись.
