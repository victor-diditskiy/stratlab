# Архитектурные ограничения: Отчётные метрики (t-67)

Статус: ГОТОВО К ИСПОЛНЕНИЮ
Ревизия: 5
Основано на requirements revision: 3
Основано на acceptance criteria revision: 4
Изменения ревизии: preflight/snapshot MultiStrategy и SCR-009; добавлено обязательное выполнение GenerateKey каждым поддерживаемым config и сохранение metadata только после его вызова по решению пользователя 2026-10-07.
Requirements SHA-256: 1e9fc9b5010db9e2ba0cb7487684b716c9e0bc4efba2c6b8f9c822e3975276ea
AC SHA-256: 3df2329edcd27e332a34969419760e4c1a2fb7335d07c4422b4d2eab4bf0983e

## 1. Базис и применимые skills

| Источник | Наследуется | Дельта/конфликт |
|---|---|---|
| core/code-style | Consumer interfaces, wrapping, context | Новые metric-context и publication boundaries |
| core/skeleton | Один Go-сервис, текущие DI/команды | Нового сервиса/worker нет |
| core/testing | Unit/contract/DB seams, testdb.URL(t) | Oracle только из AC r1; старые percent/risk ожидания заменяются |
| domain/reports | General/capital/deal/batch CSV | /365, negative SD для Sortino и обещание bars устарели; приоритет REQ r1 |
| domain/store | PostgreSQL, транзакции через WithTx | Новая nullable schema, provenance, identity и ordinal; account-robot schema вне scope |
| t-13/t-16 | Realised equity, stored execution/deals | Старые formulas/identity заменены явно в REQ-COMP-004 |
| Текущий checkout | Baseline HEAD указан в requirements | Нет импортируемых report-модалок, правило reports/ исключило их из Git |

Существующие skills на этапе 02 не обновляются; knowledge impact определён в CON-DOC-001.
Все пути inventory — от корня finam-downloader, не от frontend. Файлы spec задачи находятся
в `spec/t-67. report-metrics-correctness/`. Для будущего execution нужен workspace с записью во весь
корень микросервиса, включая backend, migrations, docs и skills.

## 2. Архитектурное резюме

Config adapter → validated metric context → execution/deals → immutable report inputs с ordinal →
statistic functions → report generator → единый publisher → transaction execution/context/deals/reports.
Для persisted lookup полный result fingerprint проверяется до повторного исполнения ТС.
API читает canonical projection; offline normalizer пишет её из доказанных фактов. Frontend и CSV
занимаются display conversion. Запрос API не вызывает normalizer и не читает календарь.

| Состояние/эффект | Единственный владелец |
|---|---|
| Effective context и запрос result identity | Адаптер execution context |
| Выбор сделок, экономический Profit | Существующие ТС, без изменения сигналов |
| Formulas/null reasons | statistic + report generator |
| Атомарная публикация | Report publisher, общий для executor и direct legacy paths |
| Canonical schema/read projections | store |
| Legacy evidence → пересчёт | Offline normalizer, вызываемый test/операторским кодом отдельно |
| Alias/HTTP error mapping | API DTO boundary |
| Display и preference alias | Frontend metric adapter / CSV formatter |

## 3. Архитектурные решения

### ADR-001 — Nullable значения вместо sentinel
Контекст: float64/NOT NULL в baseline не различают unknown и 0.
Выбрано: *float64 / *int / *time.Time в nullable report data и API; nil → JSON null без omitempty.
В SQL — NULL; причины недоступности в per-field provenance, не в числовом payload.
Альтернатива sentinel отвергнута по REQ-INV-002. Monetary sums/counts новых отчётов остаются определёнными.
Связи: REQ-INV-002, AC-EDGE-001…008, AC-OBS-001.

### ADR-002 — Отдельный fingerprint с сохранением пользовательского ключа
Выбрано: отдельная result_fingerprint и unique(ts_name,idempotency_key,result_fingerprint);
пользовательский idempotency_key/labels не переписываются. Fingerprint — SHA-256 детерминированного
представления effective config, включая R/version/start capital/from/to и identities входных executions,
а не только выбранные GenerateKey поля. Отсутствующие значения не эквивалентны нулю.
Calendar snapshot и исходные facts сохраняются как context результата; повтор identity возвращает
первый опубликованный snapshot. Для пересчёта по изменённым источникам используется новая версия контракта.
Альтернатива suffix в пользовательском key отвергнута: меняет labels и разбор существующими клиентами.
Связи: REQ-DATA-001/002, REQ-CONC-001, AC-CONC-001/002, AC-REC-001.

### ADR-003 — Единый publisher для существующих writers
Baseline имеет самостоятельные CreateExecution/SaveDeals/GenerateAndSave в Momentum,
Simple и DivFarmingMomentum; executor не единственный writer. Выбрано вынести только публикацию
в report/publisher.go, без изменения алгоритмов сделок. Direct paths и executor вызывают один publisher;
одинаковая identity публикуется один раз. Публикация внутри managed Execute подавляется явным
execution mode context, установленным wrapper до TS.Execute, а direct invocation использует publisher.
Это не global flag и не mutation shared config.
Альтернатива исправить только executor оставляет известный обход транзакции и rate validation.
Связи: REQ-DATA-003, REQ-FUNC-013, AC-DATA-002, AC-ERR-001/002, AC-HAPPY-010.

### ADR-004 — Legacy raw snapshot и canonical projection
Выбрано сохранить исходные значения (кроме удаляемого math_expectation), состояние/причину каждой
метрики и подтверждённый source. Исторические строки без per-row evidence стартуют unknown.
Store проецирует только подтверждённые canonical значения; normalize/recompute выполняется порциями
отдельно от HTTP. Один metrics_contract_version не служит blanket-доказательством всех полей.
Альтернатива blanket /100 или heuristics отвергнута по REQ-DATA-004.
Связи: REQ-STATE-001, REQ-DATA-004/005, REQ-NFR-001, AC-DATA-003/004.

### ADR-005 — Порядок OutDate + сохранённый ordinal
Ordinal присваивается результату execution до сортировок report presentation; сохраняется в deals.
Report sorting работает с копией ссылок/значений, не мутирует caller order. Ordinal нужен даже при
наличии UUID, так как случайный UUID не отражает исходную последовательность.
Legacy при ties и отсутствии исходного порядка получает unknown зависимых series-метрик.
Связи: REQ-CONC-002, REQ-FUNC-010/011, AC-CONC-003.

### ADR-006 — Восстановление frontend modules в Git
В основном checkout имеются GeneralReportModal, CapitalReportModal, DealsReportModal, index и tests;
они отсутствуют в worktree из-за неякорного reports/ в корневом .gitignore.
В execution восстановить семь точных paths из inventory, затем адаптировать к контракту;
frontend/.gitignore добавляет точное исключение !src/components/reports/ и его файлов.
Не использовать скрытые локальные файлы как обязательную зависимость CI.
Связи: REQ-COMP-004, AC-COMP-004/005.

## 4. Реестр ограничений

Детальные нормативные формулировки ниже; каждый ID сохраняется для будущего plan.
| ID | Ограничение | Основание |
|---|---|---|
| CON-OWN-001 | Owner расчёта | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-OWN-002 | Owner публикации | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-ARCH-001 | Nullable model и полный mapper | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-DATA-001 | Context и schema | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-DATA-002 | Precision и optional scan | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-DATA-003 | Полный result lookup | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-DATA-004 | Publication transaction | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-DATA-005 | Canonical projection и normalization | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-DATA-006 | Три forward migrations и DOWN | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-CONC-001 | Cross-process гарантия | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-CONC-002 | Ordinal и сортировка | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-LIFE-001 | Wiring и result context | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-ERR-001 | Ошибка до внешнего успеха | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-CONF-001 | Typed config adapters | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-TIME-001 | Calendar snapshot | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-OBS-001 | Public provenance | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-COMP-001 | Alias boundary | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-COMP-002 | Полный frontend consumer surface | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-COMP-003 | CSV adapter | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-COMP-004 | Deployment boundary | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-SEC-001 | Offline seams | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-PERF-001 | Ограниченный normalizer | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-TEST-001 | Узкие проверочные seams | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-DOC-001 | Сопровождение | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |
| CON-SCOPE-001 | Граница задачи | Связи REQ/AC и причина в одноимённом разделе; покрытие §19 |

## 5. Components, ownership и dependencies

### CON-OWN-001 — Owner расчёта
statistic ОБЯЗАН владеть чистыми математическими функциями; report/general_report.go собирает
GeneralReportData и reasons. Формулы не дублируются в SQL/frontend/normalizer. report не импортирует
parent trading_system; store не импортирует report/statistic (deals — alias store.Deal, обратный import создаёт цикл).
Legacy normalizer живёт в report, использует те же формулы и интерфейсы store.
Связи: REQ-FUNC-001…014, AC-HAPPY-001…010, ADR-001.

### CON-OWN-002 — Owner публикации
report/publisher.go ОБЯЗАН выполнять publication после расчёта и валидации facts/context.
Все активные direct writers из ADR-003 переводятся на него. Managed-mode execution в ctx отключает
только внутреннюю публикацию/дублирующий report side effect; сигналы, комиссию и сборку сделок не меняет.
Standalone paths валидируют rate до TS computation и сохраняют прежние флаги enable_saving_*.
Generated reports в memory/CSV без сохранения тоже получают тот же validated context.
Неиспользуемый save helper DivFarmingLong удаляется либо делегирует publisher, не остаётся альтернативным writer.
Связи: REQ-INV-004, REQ-FUNC-013, REQ-DATA-003, AC-DATA-002, AC-HAPPY-010.

### CON-ARCH-001 — Nullable model и полный mapper
store/report.go ОБЯЗАН содержать nullable scalar types для всех unavailable по §7.1 полей,
break_even_count/percent и шесть уникальных bars JSON keys. Avg/median bars — *float64, min/max — *int.
Risk/deviation/ratio/means/percent nullable; counters/sums новых результатов задаются явно.
Серии/даты legacy допускают NULL. Mapping SQL↔struct↔API↔CSV проверяется по всему field catalog.
Core statistic helpers, используемые вне report, не получают ломающую сигнатуру без caller inventory:
новые canonical result helpers разрешены в statistic/metric_results.go.
Связи: REQ-INV-002, REQ-FUNC-007…014, AC-HAPPY-006/007/009, AC-COMP-004/005.

## 6. Data, store и migrations

### CON-DATA-001 — Context и schema
Новая схема ОБЯЗАНА добавить:
- execution.metrics_contract_version (text, legacy NULL, новый "t67-v1"), result_fingerprint (text);
- execution.metrics_context (JSONB): effective rate, capital, точные from/to, calendar snapshot/source,
  наличие полного набора facts и их порядок; parameters дополнительно содержит rate/version для consumers;
- execution.metrics_provenance (JSONB): keys вида general.field / capital.field / execution.field,
  state canonical/unknown, source computed/converted/recomputed, reason/source evidence;
- execution.metrics_legacy_raw (JSONB): неизменяемый исходный execution/general/capital snapshot;
- deals.report_ordinal (nullable integer ≥0), unique(execution_id,report_ordinal) для NOT NULL;
- new general bars/neutral и nullable поля; win_rate колонка переименовывается в payoff_ratio.
NULL legacy fields без evidence не заполняются fabricated defaults. Keys metadata типизируются в
store/metrics_contract.go; нет свободной интерпретации maps разными callers.
Связи: REQ-DATA-001/004, REQ-CONC-002, AC-DATA-001/004, AC-CONC-003.

### CON-DATA-002 — Precision и optional scan
Execution profit_rel и относительные/ratio/bar-average columns ОБЯЗАНЫ использовать NUMERIC без
искусственного scale=2 ограничения; monetary columns сохраняют не меньшую прежнюю точность.
Снятие NOT NULL/default=0 производится только для полей, допускающих unavailable по контракту.
SQL optional scan → nil pointer; SQL COALESCE(NULL,0), JSON omitempty для canonical nullable запрещены.
У distribution min/max/percentiles nullable; counts целые; проверить порядок MAX/MIN в SELECT/Scan:
baseline выбирает max перед min, но сканирует в Min перед Max.
Связи: REQ-DATA-005, REQ-COMP-003, AC-DATA-006, AC-COMP-003.

### CON-DATA-003 — Полный result lookup
ExecutionStore ОБЯЗАН предоставить lookup по (ts_name,key,fingerprint). Unique constraints старого
(ts_name,key) и возможный inline UNIQUE(idempotency_key) не должны препятствовать новой identity;
миграция проверяет pg_constraint/pg_index и заменяет точные старые ограничения.
Старым строкам назначается отдельная legacy identity, не fingerprint нового конфига.
Старый GetExecutionByIdempotencyKey не используется для current cache hit; при нескольких совпадениях
он возвращает явную ambiguity, не случайную строку. Public list key filter может вернуть все версии.
Связи: REQ-DATA-002, REQ-ERR-004, REQ-REC-001, AC-CONC-001/002, AC-REC-001, AC-ERR-004, AC-DATA-007.

### CON-DATA-004 — Publication transaction
Publisher ОБЯЗАН держать execution/context/deals/reports в одной BeginTx(ctx)/WithTx транзакции,
с единым commit и rollback на каждый error/cancellation. Compute/calendar/CSV I/O происходит до/вне transaction.
При unique conflict losing transaction откатывается и читает committed winner по полному fingerprint;
не перезаписывает winner. Если commit outcome неизвестен — lookup до повторного исполнения.
No-save flags сохраняют смысл; fingerprint/validation не превращают no-save запуск в DB write.
Связи: REQ-DATA-003, REQ-CONC-001, REQ-REC-001, AC-DATA-002, AC-ERR-001/002.

### CON-DATA-005 — Canonical projection и normalization
Store ОБЯЗАН использовать единый canonical projection для SQL general/execution lists, filters и distributions;
поля unknown проецируются как typed NULL до numeric filtering/aggregation.
Допустима SQL view reports_general_canonical, join provenance по execution_id.
Report detail/JSONB capital/deal surfaces проходят тот же field status adapter; raw snapshot наружу как
canonical data не выдаётся. Alias win_rate разрешается allowlist-отображением имени на payoff_ratio.
Offline report/normalizer.go принимает явный evidence manifest/полные факты, вызывает общие расчёты,
пишет value+per-field state в одной транзакции. Current values не нормализуются повторно.
Отсутствующее evidence оставляет unknown; writer fingerprint подтверждается manifest на конкретные IDs,
не timestamp/мagnitude. Никакой автоматически работающей production migration-команды не добавляется.
Связи: REQ-STATE-001, REQ-DATA-004/005, REQ-REC-002, REQ-COMP-003/004, AC-DATA-003/004, AC-REC-002.

### CON-DATA-006 — Три forward migrations и DOWN
Использовать новые goose files из inventory, не править прежние:
1. metric_context_identity: context/provenance/raw snapshot без math_expectation, fingerprint/ordinals/indexes.
2. report_fields: nullable/precision, bars/neutral, payoff rename, DROP math_expectation.
3. canonical_views: защищённые canonical projection views, учитывающие unknown.
Initial provenance исторических полей unknown; отсутствие доказательств не препятствует schema deployment.
DOWN views удаляет только views; DOWN fields/context выполняет preflight и отказывает до изменений,
если есть current/recomputed/converted записи или потеряется provenance/новая identity.
До таких записей reverse schema возвращает snapshot данных и прежние constraints;
math_expectation восстанавливается DEFAULT 0 без потерянных values. После current writes — forward-fix
или отдельное операторское восстановление backup, не lossy DOWN. Runbook фиксирует это ограничение.
Связи: REQ-DATA-006, REQ-DOC-002, AC-DATA-005, AC-DOC-002.

## 7. Concurrency, ordering и external I/O

### CON-CONC-001 — Cross-process гарантия
Unique result identity и publication transaction ОБЯЗАНЫ обеспечивать cross-process arbitration;
process mutex не является единственной гарантией. Для normalization берётся row lock конкретного
execution; если несколько executions — ascending ID. Порядок записи execution → deals → reports.
Нормализация и publisher не делят глобальный lock/map. Внутри DB transaction нет broker/network I/O.
Связи: REQ-CONC-001, REQ-REC-001/002, AC-CONC-001/002, AC-REC-002.

### CON-CONC-002 — Ordinal и сортировка
Capture ordinal ОБЯЗАН происходить на границе итогового массива execution до report sorting.
Текущий sortedDeals сортирует in-place — заменить сортировкой копии.
Сохранение/чтение report_ordinal не зависит от CreatedAt/случайного UUID; comparator series — OutDate,ordinal.
Legacy без ties допускает однозначный OutDate порядок; при ties без ordinal series/drag unknown.
Связи: REQ-CONC-002, REQ-FUNC-010/011, REQ-INV-004, AC-CONC-003, AC-HAPPY-008.

## 8. Lifecycle, DI и background work

### CON-LIFE-001 — Wiring и result context
Существующий DI factory ОБЯЗАН передавать publisher/calendar/context adapter через текущие service owners;
нового singleton worker/таймера нет. Scenario ResultItem переносит context конкретной комбинации,
а batch item не заимствует первый/global context. Cache hit использует сохранённый context/results;
при отключённом сохранении сделок нельзя выдумывать deals для batch — используются сохранённые метрики.
Нужные зависимости fail-fast; nil report generator допустим только в ветке без отчёта, не как успешный skipped AC.
Связи: REQ-FUNC-013, REQ-DATA-001, REQ-REC-001, AC-HAPPY-010, AC-DATA-001.

## 9. Error propagation, retry и recovery

### CON-ERR-001 — Ошибка до внешнего успеха
InvalidMetricContext, UnsupportedMetric и UnavailableCalendar ОБЯЗАНЫ иметь классифицируемую причину.
Executor/direct calls возвращают их caller; scenario batch возвращает error вместо log-and-drop.
В затронутых report calls log.Fatalf/Printf-and-success заменяются error propagation.
HTTP unsupported math_expectation → 400 с именем неподдерживаемой метрики; DB/internal failure → 5xx.
Mathematical undefined идёт в per-field reason, не в failure всего отчёта.
Publisher соблюдает cancellation и не вводит retries для domain/config errors.
Связи: REQ-ERR-001…004, REQ-COMP-003, AC-ERR-001…004, AC-CONF-001/002.

Дополнение rev 3 по REQ-ERR-004: MultiStrategy preflight ОБЯЗАН разрешить все `ExecutionIDs`
до idempotency cache lookup и до вызова любого вложенного TS. Разрешённые записи сохраняются для
использования текущей попыткой, чтобы исключить поэлементный lookup после начала исполнения.
Отсутствующий ID завершает операцию с ошибкой до пересчёта сделок,
сохранения deals либо создания/publishing результата. Запрещён loop вида lookup→execute→следующий lookup,
так как он допускает частичный эффект до обнаружения отсутствующего последующего input.
Связи: REQ-ERR-004, REQ-DATA-002/003, AC-ERR-004, AC-DATA-007.

## 10. Configuration и time

### CON-CONF-001 — Typed config adapters
Все 12 concrete config types ОБЯЗАНЫ участвовать в общем adapter/validation:
SimpleConfig, MomentumConfig, DivFarmingConfig, DivFarmingLongConfig, DivFarmingMomentumConfig,
FuturesSimpleConfig, FuturesRTCConfig, FundIndexConfig, TrendCheckConfig, SimpleTrendConfig,
FilteredTrendV1Config, multi_strategy.MultiStrategyConfig.
RiskFreeRate — *float64 с yaml/scenario tags, отсутствие отличается от 0. Getter/adapter возвращает
validated common context; typed aliases и Clone явно копируют поле. Existing Momentum pointer сохраняется.
Каждый тип также реализует общий `GenerateKey`; executor обязан вызвать его до cache lookup/TS и отвергнуть
отсутствующий метод или ошибку. Rate/version добавляются к params лишь после вызова, nil map допустим;
пользовательский key и выбранные им поля не меняются.
MultiStrategy получает собственные rate/from/to и полный список input execution IDs в fingerprint;
не наследует rate случайного дочернего execution. Child replay config получает явно выбранную ставку
через общий контекст, а не скрытый default.
AntiMomentum — незарегистрированный stub с Execute без фактического отчёта, вне supported report types;
не добавлять новую реализацию стратегии ради metric context.
Config examples показывают явно заданную демонстрационную ставку; это не runtime default.
Связи: REQ-CONF-001…003, REQ-DATA-001/002, AC-CONF-001…003.

### CON-TIME-001 — Calendar snapshot
Общий context builder ОБЯЗАН получать календарь через существующий TradingDateStoreInterface,
нормализовать UTC дни, deduplicate/sort и сохранять конкретный snapshot/source.
Daily calendar ограничен report from/to включительно; holding calendar расширяется до раннего InDate,
если нужны bars. Ошибка/неполнота источника не заменяется fallback OutDate calendar.
Real-time clock нужен только metadata timestamp/имени CSV; он не влияет на формулы/identity.
Pure functions принимают startCapital и from явно, чтобы initial drawdown/первый return не терялись.
Связи: REQ-TIME-001/002, REQ-FUNC-001/005/009/012, AC-TIME-001/002, AC-EDGE-002.

## 11. Observability

### CON-OBS-001 — Public provenance
API DTO ОБЯЗАНЫ выдавать metrics_contract_version, effective risk_free_rate и per-field unavailable reasons
в metadata; frontend отображает их в контексте отчёта/execution.
Причины: insufficient_samples, zero_denominator, invalid_equity, missing_rate, missing_calendar,
missing_order, unknown_units/formula; внутренние stack traces/DSN не выдаются.
Новые Prometheus collectors и logger cardinality не вводятся.
Связи: REQ-OBS-001, REQ-INV-002, AC-OBS-001.

## 12. Compatibility, rollout и rollback

### CON-COMP-001 — Alias boundary
API ОБЯЗАН выводить profit_fraction и вычисляемый points alias profit_rel;
payoff_ratio и win_rate — одно optional значение. Aliases отсутствуют как независимые хранимые числа.
Frontend normalization в utils/metricContract.ts проверяет наличие свойства через own-property check;
canonical NULL/0 не заменяет alias. Legacy capital points распознаётся по версии/историческому shape
из адаптера, не по величине. Форматирование выполняется после normalization.
Связи: REQ-COMP-001/002, REQ-INV-001/002, AC-COMP-001/002.

### CON-COMP-002 — Полный frontend consumer surface
Types/catalog/formatters, execution/report tables, comparison, cubes, scatter и capital charts ОБЯЗАНЫ
принимать nullable values. Unknown пропускается из numeric aggregation, остаётся видимым как unavailable;
Number(null), truthy zero checks и денежная DD как percent запрещены.
Stored win_rate preference/URL переходит в payoff_ratio без очистки остальных данных.
Exact report module restore из ADR-006 включён в артефакты, не заменяется test mock отсутствующего production.
Связи: REQ-COMP-002…005, AC-COMP-002…006.

### CON-COMP-003 — CSV adapter
generator formatter ОБЯЗАН принимать fractions и optional scalars; '%' конверсия ровно одна.
formatDailyPercentSlice перестаёт умножать на 100 до общего formatter; InPrice=0 → N/A.
General/batch rows используют единый catalog/mapping всех required полей, включая Calmar/bars/neutral/drag.
DivDispersion готовые percentage strings не прогоняются через numeric converter.
Связи: REQ-FUNC-014, REQ-COMP-005, AC-COMP-005, AC-HAPPY-010.

### CON-COMP-004 — Deployment boundary
Runbook ОБЯЗАН требовать остановку старых writers перед схемой и запуском нового runtime:
snapshot/maintenance → три migrations → новый writer и canonical API → normalization по evidence →
frontend rollout → отключение maintenance. Unknown до/после normalization уже корректно читается как NULL.
Aliases сохраняются до будущего согласованного removal. Mixed old/new writers под current schema запрещены.
Production rollout в этой задаче не исполняется; все rehearsal — *_test.
Связи: REQ-COMP-001/004, REQ-DOC-002, AC-DATA-005, AC-DOC-002.

## 13. Security, trust boundaries и account isolation

### CON-SEC-001 — Offline seams
Tests/migration rehearsal ОБЯЗАНЫ использовать testdb.URL(t) без fallback.
Normalizer в этой задаче подключается только из test code/fakes; production CLI/daemon не добавляется.
Новые HTTP/schema fields сохраняют текущую auth boundary; реальные credentials и broker constructors
не нужны для math/store/API/UI acceptance. Секреты и production data вне artifacts.
Связи: REQ-SEC-001, AC-SEC-001; core/testing без изменений.

## 14. Performance, backpressure и resources

### CON-PERF-001 — Ограниченный normalizer
Normalizer ОБЯЗАН принимать положительный batch limit и cursor, обрабатывать ≤B executions,
проверять ctx между items и фиксировать отдельный атомарный результат каждого execution.
API использует materialized columns/projection + индексы existing pagination, не запускает recompute.
Calendar/bars lookup использует sorted unique dates и binary range counts, не перебор всех календарных
дней каждой сделки. Память ограничена данными текущего execution/batch, без global cache.
Связи: REQ-NFR-001, REQ-REC-002, AC-NFR-001.

## 15. Test architecture

### CON-TEST-001 — Узкие проверочные seams
Math unit fixtures ОБЯЗАНЫ вызывать canonical functions с независимыми constants AC.
Context/publisher тесты используют fake TS/calendar и настоящую test DB там, где требуется commit/unique.
Barrier управляет moment-before-commit/insert; test-only production branches и sleep запрещены.
API contract через httptest, frontend Vitest/RTL с production adapters. Новый ручной fake разрешён локально
в точных test artifacts; текущие generated interfaces не меняются, mock regeneration не требуется.
Точные команды выбирает plan, допустимые package scopes: statistic/report/trading_system/scenario/store/api;
go test ./... и live commands не нужны. Проверка frontend включает целевые tests и npm run build.
Связи: все AC, REQ-SEC-001; core/testing.

## 16. Документация и эксплуатация

### CON-DOC-001 — Сопровождение
Report-metrics contract и rollout docs ОБЯЗАНЫ отражать все поля, причины NULL, формулы и tradeoffs ADR.
Frontend README и API schema examples синхронизируются с DTO; generated Swagger artifacts обновляются
адресно без make generate. .claude/skills/domain/reports.md устарел и требует knowledge update;
store skill требует provenance/identity дополнения. Выполнение skill update — только post-checkpoint flow,
не текущий этап. Новый domain skill не нужен.
Связи: REQ-DOC-001/002, AC-DOC-001/002.

## 17. Change surface

M — изменить; C — создать; R — восстановить из основного checkout, включить в Git и адаптировать.
Каждая строка — точный path, не разрешение менять весь каталог. Planner обязан перенести owners,
consumers и зависимости по CON в structured artifacts. Test adaptations, нужные из-за nullable/контекста,
перечислены вместе с основными сценариями; лишние refactorings запрещены.
| Путь | Действие | Ответственность | Связи |
|---|---|---|---|
| `internal/trading_system/ts_config.go` | M | Typed risk_free_rate, context fields, aliases/Clone/validation | CON-CONF-001 |
| `internal/trading_system/backtests/multi_strategy/multi_strategy_config.go` | M | Typed risk_free_rate, context fields, aliases/Clone/validation | CON-CONF-001 |
| `internal/trading_system/metrics_config.go` | C | Общий adapter/validation, canonical config fingerprint и calendar context | CON-CONF-001, CON-TIME-001 |
| `internal/trading_system/report_context.go` | C | Общий adapter/validation, canonical config fingerprint и calendar context | CON-CONF-001, CON-TIME-001 |
| `internal/trading_system/executor.go` | M | Preflight до TS, full identity lookup, managed publication, no hardcoded rate | CON-DATA-003, CON-OWN-002 |
| `internal/trading_system/report/publisher.go` | C | Единый publication owner, managed mode и transaction outcome | CON-OWN-002, CON-DATA-004 |
| `internal/trading_system/report/managed_context.go` | C | Единый publication owner, managed mode и transaction outcome | CON-OWN-002, CON-DATA-004 |
| `internal/trading_system/momentum.go` | M | Direct report/store paths: общий context/publisher; ошибки возвращаются; без изменения торговых циклов | CON-OWN-002, CON-ERR-001 |
| `internal/trading_system/simple_ts.go` | M | Direct report/store paths: общий context/publisher; ошибки возвращаются; без изменения торговых циклов | CON-OWN-002, CON-ERR-001 |
| `internal/trading_system/div_farming_momentum.go` | M | Direct report/store paths: общий context/publisher; ошибки возвращаются; без изменения торговых циклов | CON-OWN-002, CON-ERR-001 |
| `internal/trading_system/div_farming_v2.go` | M | Direct report/store paths: общий context/publisher; ошибки возвращаются; без изменения торговых циклов | CON-OWN-002, CON-ERR-001 |
| `internal/trading_system/div_farming_long.go` | M | Direct report/store paths: общий context/publisher; ошибки возвращаются; без изменения торговых циклов | CON-OWN-002, CON-ERR-001 |
| `internal/trading_system/backtests/multi_strategy/multi_strategy.go` | M | Явный report context replay, dates/rate input, сохранение исходной identity; экономический пересчёт не меняется | CON-CONF-001, CON-LIFE-001 |
| `internal/scenario/executor.go` | M | Wiring, context конкретной комбинации в batch, error propagation direct CSV | CON-LIFE-001, CON-ERR-001 |
| `internal/di/factory.go` | M | Wiring, context конкретной комбинации в batch, error propagation direct CSV | CON-LIFE-001, CON-ERR-001 |
| `cmd/app/trading_system/momentum/main.go` | M | Wiring, context конкретной комбинации в batch, error propagation direct CSV | CON-LIFE-001, CON-ERR-001 |
| `internal/trading_system/statistic/returns.go` | M | Canonical math, sample boundaries, initial equity, full bars/streak; общие прежние сигнатуры сохранять где есть внешние callers | CON-OWN-001, CON-TIME-001 |
| `internal/trading_system/statistic/risk_ratios.go` | M | Canonical math, sample boundaries, initial equity, full bars/streak; общие прежние сигнатуры сохранять где есть внешние callers | CON-OWN-001, CON-TIME-001 |
| `internal/trading_system/statistic/semivariance.go` | M | Canonical math, sample boundaries, initial equity, full bars/streak; общие прежние сигнатуры сохранять где есть внешние callers | CON-OWN-001, CON-TIME-001 |
| `internal/trading_system/statistic/drawdown.go` | M | Canonical math, sample boundaries, initial equity, full bars/streak; общие прежние сигнатуры сохранять где есть внешние callers | CON-OWN-001, CON-TIME-001 |
| `internal/trading_system/statistic/capital_curve.go` | M | Canonical math, sample boundaries, initial equity, full bars/streak; общие прежние сигнатуры сохранять где есть внешние callers | CON-OWN-001, CON-TIME-001 |
| `internal/trading_system/statistic/bars.go` | M | Canonical math, sample boundaries, initial equity, full bars/streak; общие прежние сигнатуры сохранять где есть внешние callers | CON-OWN-001, CON-TIME-001 |
| `internal/trading_system/statistic/consecutive.go` | M | Canonical math, sample boundaries, initial equity, full bars/streak; общие прежние сигнатуры сохранять где есть внешние callers | CON-OWN-001, CON-TIME-001 |
| `internal/trading_system/statistic/metric_results.go` | C | Nullable results/definedness guards для существующих math helpers | CON-ARCH-001 |
| `internal/trading_system/report/general_report.go` | M | Полевая матрица, shared context, fractions/NULL, CSV catalog и sorting copy | CON-ARCH-001, CON-COMP-003 |
| `internal/trading_system/report/capital_report.go` | M | Полевая матрица, shared context, fractions/NULL, CSV catalog и sorting copy | CON-ARCH-001, CON-COMP-003 |
| `internal/trading_system/report/general_batch_report.go` | M | Полевая матрица, shared context, fractions/NULL, CSV catalog и sorting copy | CON-ARCH-001, CON-COMP-003 |
| `internal/trading_system/report/generator.go` | M | Полевая матрица, shared context, fractions/NULL, CSV catalog и sorting copy | CON-ARCH-001, CON-COMP-003 |
| `internal/trading_system/report/deal_list_report.go` | M | Полевая матрица, shared context, fractions/NULL, CSV catalog и sorting copy | CON-ARCH-001, CON-COMP-003 |
| `internal/trading_system/report/normalizer.go` | C | Offline evidence-based batches, общая математика, atomic value+provenance | CON-DATA-005, CON-PERF-001 |
| `internal/store/metrics_contract.go` | C | Typed provenance/raw snapshot/context; lock/commit normalization и canonical projection helpers | CON-DATA-001, CON-DATA-005 |
| `internal/store/metrics_normalization_store.go` | C | Typed provenance/raw snapshot/context; lock/commit normalization и canonical projection helpers | CON-DATA-001, CON-DATA-005 |
| `internal/store/report.go` | M | Nullable fields, bars/neutral/payoff, guarded views, distribution NULL/min/max, field allowlist | CON-ARCH-001, CON-DATA-002, CON-DATA-005 |
| `internal/store/report_store.go` | M | Nullable fields, bars/neutral/payoff, guarded views, distribution NULL/min/max, field allowlist | CON-ARCH-001, CON-DATA-002, CON-DATA-005 |
| `internal/store/execution.go` | M | Context/fingerprint lookup/metadata, fractional precision, transaction/cancellation | CON-DATA-001, CON-DATA-003, CON-DATA-004 |
| `internal/store/execution_store.go` | M | Context/fingerprint lookup/metadata, fractional precision, transaction/cancellation | CON-DATA-001, CON-DATA-003, CON-DATA-004 |
| `internal/store/deal.go` | M | Persistent report ordinal без изменения экономических фактов | CON-CONC-002 |
| `internal/store/deal_store.go` | M | Persistent report ordinal без изменения экономических фактов | CON-CONC-002 |
| `migrations/20261003000101_t67_metric_context_identity.sql` | C | Forward schema по CON-DATA-006; preflight DOWN и сохранение evidence | CON-DATA-006 |
| `migrations/20261003000102_t67_report_fields.sql` | C | Forward schema по CON-DATA-006; preflight DOWN и сохранение evidence | CON-DATA-006 |
| `migrations/20261003000103_t67_canonical_views.sql` | C | Forward schema по CON-DATA-006; preflight DOWN и сохранение evidence | CON-DATA-006 |
| `internal/api/metrics_contract.go` | C | Общий metadata/nullable/alias DTO mapper, unsupported metric errors | CON-COMP-001, CON-OBS-001 |
| `internal/api/get_general_reports_v2.go` | M | Все read surfaces canonical, aliases и reason metadata; без обхода нормализации raw JSON | CON-DATA-005, CON-COMP-001, CON-ERR-001 |
| `internal/api/get_general_reports.go` | M | Все read surfaces canonical, aliases и reason metadata; без обхода нормализации raw JSON | CON-DATA-005, CON-COMP-001, CON-ERR-001 |
| `internal/api/get_reports.go` | M | Все read surfaces canonical, aliases и reason metadata; без обхода нормализации raw JSON | CON-DATA-005, CON-COMP-001, CON-ERR-001 |
| `internal/api/get_executions.go` | M | Все read surfaces canonical, aliases и reason metadata; без обхода нормализации raw JSON | CON-DATA-005, CON-COMP-001, CON-ERR-001 |
| `internal/api/get_deals.go` | M | Все read surfaces canonical, aliases и reason metadata; без обхода нормализации raw JSON | CON-DATA-005, CON-COMP-001, CON-ERR-001 |
| `internal/api/get_metric_distribution.go` | M | Все read surfaces canonical, aliases и reason metadata; без обхода нормализации raw JSON | CON-DATA-005, CON-COMP-001, CON-ERR-001 |
| `frontend/.gitignore` | M | Точное reinclude src/components/reports/ из inherited reports/ exclusion | CON-COMP-002 |
| `frontend/src/types.ts` | M | Nullable DTO, units, labels, preference alias, единый read adapter | CON-COMP-001, CON-COMP-002 |
| `frontend/src/utils/metrics.ts` | M | Nullable DTO, units, labels, preference alias, единый read adapter | CON-COMP-001, CON-COMP-002 |
| `frontend/src/utils/formatting.ts` | M | Nullable DTO, units, labels, preference alias, единый read adapter | CON-COMP-001, CON-COMP-002 |
| `frontend/src/utils/savedFilters.ts` | M | Nullable DTO, units, labels, preference alias, единый read adapter | CON-COMP-001, CON-COMP-002 |
| `frontend/src/utils/api.ts` | M | Nullable DTO, units, labels, preference alias, единый read adapter | CON-COMP-001, CON-COMP-002 |
| `frontend/src/api/hooks.ts` | M | Nullable DTO, units, labels, preference alias, единый read adapter | CON-COMP-001, CON-COMP-002 |
| `frontend/src/utils/metricContract.ts` | C | Presence-aware canonical/alias normalization и metadata без magnitude heuristics | CON-COMP-001 |
| `frontend/src/pages/ExecutionsPage.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/pages/ReportsPage.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/pages/ComparisonPage.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/pages/CubePage.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/pages/Scatter3DPage.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/utils/heatmap.ts` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/components/DealsModal.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/components/ConfigModal.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/components/charts/CapitalChart.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/components/charts/ScatterChart3D.tsx` | M | Nullable numeric consumers, display/profile metadata, пропуск unknown из агрегатов, денежная/relative DD | CON-COMP-002, CON-OBS-001 |
| `frontend/src/components/reports/GeneralReportModal.tsx` | R | Восстановить семь исходных modules/tests из основного checkout, затем новый field catalog/NULL contract | CON-COMP-002, CON-TEST-001 |
| `frontend/src/components/reports/CapitalReportModal.tsx` | R | Восстановить семь исходных modules/tests из основного checkout, затем новый field catalog/NULL contract | CON-COMP-002, CON-TEST-001 |
| `frontend/src/components/reports/DealsReportModal.tsx` | R | Восстановить семь исходных modules/tests из основного checkout, затем новый field catalog/NULL contract | CON-COMP-002, CON-TEST-001 |
| `frontend/src/components/reports/index.ts` | R | Восстановить семь исходных modules/tests из основного checkout, затем новый field catalog/NULL contract | CON-COMP-002, CON-TEST-001 |
| `frontend/src/components/reports/GeneralReportModal.test.tsx` | R | Восстановить семь исходных modules/tests из основного checkout, затем новый field catalog/NULL contract | CON-COMP-002, CON-TEST-001 |
| `frontend/src/components/reports/CapitalReportModal.test.tsx` | R | Восстановить семь исходных modules/tests из основного checkout, затем новый field catalog/NULL contract | CON-COMP-002, CON-TEST-001 |
| `frontend/src/components/reports/DealsReportModal.test.tsx` | R | Восстановить семь исходных modules/tests из основного checkout, затем новый field catalog/NULL contract | CON-COMP-002, CON-TEST-001 |
| `internal/trading_system/metrics_config_test.go` | C | Независимые math/context/migration/provenance/transaction/analytics сценарии AC, локальные fakes | CON-TEST-001 |
| `internal/trading_system/report_context_test.go` | C | Независимые math/context/migration/provenance/transaction/analytics сценарии AC, локальные fakes | CON-TEST-001 |
| `internal/trading_system/report/general_report_test.go` | C | Независимые math/context/migration/provenance/transaction/analytics сценарии AC, локальные fakes | CON-TEST-001 |
| `internal/trading_system/report/publisher_test.go` | C | Независимые math/context/migration/provenance/transaction/analytics сценарии AC, локальные fakes | CON-TEST-001 |
| `internal/trading_system/report/normalizer_test.go` | C | Независимые math/context/migration/provenance/transaction/analytics сценарии AC, локальные fakes | CON-TEST-001 |
| `internal/store/metrics_contract_test.go` | C | Независимые math/context/migration/provenance/transaction/analytics сценарии AC, локальные fakes | CON-TEST-001 |
| `internal/store/metrics_migration_test.go` | C | Независимые math/context/migration/provenance/transaction/analytics сценарии AC, локальные fakes | CON-TEST-001 |
| `internal/api/get_metric_distribution_test.go` | C | Независимые math/context/migration/provenance/transaction/analytics сценарии AC, локальные fakes | CON-TEST-001 |
| `internal/trading_system/executor_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/trading_system/momentum_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/trading_system/simple_ts_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/trading_system/div_farming_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/trading_system/futures_simple_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/trading_system/factory/factory_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/trading_system/backtests/multi_strategy/multi_strategy_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/scenario/executor_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/scenario/executor_race_test.go` | M | Explicit rate fixtures, context/result fields, direct/managed публикация и ошибки | CON-TEST-001, CON-CONF-001, CON-OWN-002 |
| `internal/trading_system/statistic/returns_test.go` | M | Заменить неверные legacy oracles; проверять формулы и edge случаи r1 | CON-TEST-001 |
| `internal/trading_system/statistic/semivariance_test.go` | M | Заменить неверные legacy oracles; проверять формулы и edge случаи r1 | CON-TEST-001 |
| `internal/trading_system/statistic/drawdown_test.go` | M | Заменить неверные legacy oracles; проверять формулы и edge случаи r1 | CON-TEST-001 |
| `internal/trading_system/statistic/capital_curve_test.go` | M | Заменить неверные legacy oracles; проверять формулы и edge случаи r1 | CON-TEST-001 |
| `internal/trading_system/statistic/bars_test.go` | M | Заменить неверные legacy oracles; проверять формулы и edge случаи r1 | CON-TEST-001 |
| `internal/trading_system/statistic/consecutive_test.go` | M | Заменить неверные legacy oracles; проверять формулы и edge случаи r1 | CON-TEST-001 |
| `internal/trading_system/report/generator_test.go` | M | Заменить неверные legacy oracles; проверять формулы и edge случаи r1 | CON-TEST-001 |
| `internal/trading_system/report/general_batch_report_test.go` | M | Заменить неверные legacy oracles; проверять формулы и edge случаи r1 | CON-TEST-001 |
| `internal/store/report_test.go` | M | Nullable fixtures, единицы, cross-process/restart, aliases и DB guard; не ослаблять assertions | CON-TEST-001, CON-DATA-004 |
| `internal/store/execution_test.go` | M | Nullable fixtures, единицы, cross-process/restart, aliases и DB guard; не ослаблять assertions | CON-TEST-001, CON-DATA-004 |
| `internal/store/deal_test.go` | M | Nullable fixtures, единицы, cross-process/restart, aliases и DB guard; не ослаблять assertions | CON-TEST-001, CON-DATA-004 |
| `internal/store/metrics_filter_test.go` | M | Nullable fixtures, единицы, cross-process/restart, aliases и DB guard; не ослаблять assertions | CON-TEST-001, CON-DATA-004 |
| `internal/api/get_general_reports_v2_test.go` | M | Nullable fixtures, единицы, cross-process/restart, aliases и DB guard; не ослаблять assertions | CON-TEST-001, CON-DATA-004 |
| `internal/api/get_reports_test.go` | M | Nullable fixtures, единицы, cross-process/restart, aliases и DB guard; не ослаблять assertions | CON-TEST-001, CON-DATA-004 |
| `internal/api/get_executions_test.go` | M | Nullable fixtures, единицы, cross-process/restart, aliases и DB guard; не ослаблять assertions | CON-TEST-001, CON-DATA-004 |
| `frontend/src/utils/metricContract.test.ts` | C | Canonical NULL/0/absent fallback и preference migration | CON-TEST-001, CON-COMP-002 |
| `frontend/src/utils/savedFilters.test.ts` | C | Canonical NULL/0/absent fallback и preference migration | CON-TEST-001, CON-COMP-002 |
| `frontend/src/pages/ComparisonPage.test.tsx` | C | Canonical NULL/0/absent fallback и preference migration | CON-TEST-001, CON-COMP-002 |
| `frontend/src/utils/formatting.test.ts` | M | Новый field contract/NULL fixtures и реальные frontend consumers | CON-TEST-001, CON-COMP-002 |
| `frontend/src/utils/api.test.ts` | M | Новый field contract/NULL fixtures и реальные frontend consumers | CON-TEST-001, CON-COMP-002 |
| `frontend/src/utils/heatmap.test.ts` | M | Новый field contract/NULL fixtures и реальные frontend consumers | CON-TEST-001, CON-COMP-002 |
| `frontend/src/api/hooks.test.tsx` | M | Новый field contract/NULL fixtures и реальные frontend consumers | CON-TEST-001, CON-COMP-002 |
| `frontend/src/pages/ReportsPage.test.tsx` | M | Новый field contract/NULL fixtures и реальные frontend consumers | CON-TEST-001, CON-COMP-002 |
| `frontend/src/pages/ExecutionsPage.test.tsx` | M | Новый field contract/NULL fixtures и реальные frontend consumers | CON-TEST-001, CON-COMP-002 |
| `frontend/src/pages/CubePage.test.tsx` | M | Новый field contract/NULL fixtures и реальные frontend consumers | CON-TEST-001, CON-COMP-002 |
| `frontend/src/pages/Scatter3DPage.test.tsx` | M | Новый field contract/NULL fixtures и реальные frontend consumers | CON-TEST-001, CON-COMP-002 |
| `config/trading_systems/momentum.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/simple.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/div_farming.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/div_farming_long.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/div_farming_momentum.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/futures_simple.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/futures_rtc.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/trend_check.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/simple_trend.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/filtered_trend_v1.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `config/trading_systems/multi_strategy.yaml` | M | Явный rate в examples (сохранить уже заданный); demonstrative value помечен, не runtime default; Multi даты явные | CON-CONF-001, CON-DOC-001 |
| `docs/trading_system/report-metrics-contract.md` | C | Field contract, безопасный rollout, 12 typed config examples включая FundIndex без готового config-файла | CON-DOC-001 |
| `docs/trading_system/report-metrics-rollout.md` | C | Field contract, безопасный rollout, 12 typed config examples включая FundIndex без готового config-файла | CON-DOC-001 |
| `docs/trading_system/report-metrics-config-examples.yaml` | C | Field contract, безопасный rollout, 12 typed config examples включая FundIndex без готового config-файла | CON-DOC-001 |
| `frontend/docs/README.md` | M | Публичные schema/examples/nullable/provenance и UI-термины | CON-DOC-001 |
| `docs/swagger.yaml` | M | Публичные schema/examples/nullable/provenance и UI-термины | CON-DOC-001 |
| `docs/swagger.json` | M | Публичные schema/examples/nullable/provenance и UI-термины | CON-DOC-001 |
| `docs/docs.go` | M | Публичные schema/examples/nullable/provenance и UI-термины | CON-DOC-001 |
| `.claude/skills/domain/reports.md` | M (knowledge flow) | После реализации/последнего checkpoint: актуальные формулы/provenance; на этапе 02 не редактировать | CON-DOC-001 |
| `.claude/skills/domain/store.md` | M (knowledge flow) | После реализации/последнего checkpoint: актуальные формулы/provenance; на этапе 02 не редактировать | CON-DOC-001 |

Generated/mocks: N/A — сигнатуры существующих generated interfaces сохраняются; локальные fakes в tests.
Swagger metadata — адресная синхронизация перечисленных файлов, make generate не используется.
Удаляемых файлов нет; math_expectation удаляется как поле/колонка новой миграцией, не удалением history.

## 18. Явно запрещённые изменения

### CON-SCOPE-001 — Граница задачи
ОБЯЗАН реализовать изменения, необходимые для активных REQ/AC, только в change surface §17 и
соблюдая связанные CON-*; task_flow §3.4 разрешает локальные минорные поправки, но не ограничивает
основной scope реализации этой задачи.
НЕ ДОЛЖЕН менять trading signals, commission/position sizing, robot broker/account state,
исторические migrations, внешние сервисы, production данные, user-local settings и unrelated dirty files.
Не создавать worker/live-команду только для backfill; операторский production запуск вне t-67.
Связи: REQ-INV-004, REQ-SEC-001, AC-SEC-001.

## 19. Трассировка REQ/AC → constraints
| Requirement | Acceptance criteria | Constraints / seam |
|---|---|---|
| REQ-COMP-001 | AC-DATA-005, AC-COMP-001 | CON-COMP-001, CON-COMP-004; CON-TEST-001 для безопасного evidence |
| REQ-COMP-002 | AC-COMP-002, AC-COMP-006 | CON-COMP-001, CON-COMP-002; CON-TEST-001 для безопасного evidence |
| REQ-COMP-003 | AC-COMP-003 | CON-DATA-005, CON-DATA-002, CON-COMP-002; CON-TEST-001 для безопасного evidence |
| REQ-COMP-004 | AC-COMP-004, AC-DOC-001 | CON-COMP-002, CON-DATA-005, CON-OWN-002; CON-TEST-001 для безопасного evidence |
| REQ-COMP-005 | AC-COMP-002, AC-COMP-005, AC-COMP-006 | CON-COMP-002, CON-COMP-003; CON-TEST-001 для безопасного evidence |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002 | CON-CONC-001, CON-DATA-003, CON-DATA-004; CON-TEST-001 для безопасного evidence |
| REQ-CONC-002 | AC-DATA-004, AC-CONC-003 | CON-CONC-002, CON-DATA-001; CON-TEST-001 для безопасного evidence |
| REQ-CONF-001 | AC-HAPPY-003, AC-CONF-001, AC-CONF-002 | CON-CONF-001; CON-TEST-001 для безопасного evidence |
| REQ-CONF-002 | AC-CONF-002 | CON-CONF-001; CON-TEST-001 для безопасного evidence |
| REQ-CONF-003 | AC-CONF-003 | CON-CONF-001, CON-ERR-001; CON-TEST-001 для безопасного evidence |
| REQ-DATA-001 | AC-DATA-001, AC-OBS-001 | CON-DATA-001, CON-CONF-001, CON-OBS-001; CON-TEST-001 для безопасного evidence |
| REQ-DATA-002 | AC-DATA-001, AC-DATA-007, AC-CONC-001, AC-CONC-002, AC-REC-001, AC-CONF-001, AC-ERR-004 | CON-DATA-003, CON-CONF-001, CON-ERR-001; CON-TEST-001 для безопасного evidence |
| REQ-DATA-003 | AC-DATA-002, AC-CONC-001, AC-REC-001, AC-ERR-001, AC-ERR-002 | CON-DATA-004, CON-OWN-002; CON-TEST-001 для безопасного evidence |
| REQ-DATA-004 | AC-DATA-003, AC-DATA-004 | CON-DATA-005, CON-DATA-006; CON-TEST-001 для безопасного evidence |
| REQ-DATA-005 | AC-HAPPY-001, AC-DATA-003, AC-DATA-006, AC-REC-002 | CON-DATA-002, CON-DATA-005; CON-TEST-001 для безопасного evidence |
| REQ-DATA-006 | AC-DATA-005, AC-COMP-001, AC-DOC-002 | CON-DATA-006; CON-TEST-001 для безопасного evidence |
| REQ-DOC-001 | AC-DOC-001 | CON-DOC-001; CON-TEST-001 для безопасного evidence |
| REQ-DOC-002 | AC-DOC-002 | CON-DOC-001, CON-COMP-004, CON-DATA-006; CON-TEST-001 для безопасного evidence |
| REQ-ERR-001 | AC-ERR-003, AC-CONF-001, AC-CONF-002 | CON-ERR-001, CON-CONF-001, CON-TIME-001; CON-TEST-001 для безопасного evidence |
| REQ-ERR-002 | AC-ERR-001, AC-ERR-002 | CON-ERR-001, CON-DATA-004; CON-TEST-001 для безопасного evidence |
| REQ-ERR-003 | AC-DATA-004, AC-EDGE-005 | CON-ARCH-001, CON-OBS-001; CON-TEST-001 для безопасного evidence |
| REQ-ERR-004 | AC-ERR-004, AC-DATA-007 | CON-ERR-001, CON-DATA-003; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-001 | AC-HAPPY-002, AC-EDGE-005, AC-TIME-001 | CON-OWN-001, CON-TIME-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-002 | AC-HAPPY-002, AC-HAPPY-003, AC-EDGE-001, AC-EDGE-002, AC-EDGE-003, AC-EDGE-004 | CON-OWN-001, CON-ARCH-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-003 | AC-HAPPY-002, AC-HAPPY-003, AC-EDGE-001, AC-EDGE-002, AC-EDGE-003, AC-EDGE-004 | CON-OWN-001, CON-ARCH-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-004 | AC-HAPPY-002, AC-EDGE-001 | CON-OWN-001, CON-ARCH-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-005 | AC-HAPPY-004 | CON-OWN-001, CON-TIME-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-006 | AC-HAPPY-004, AC-HAPPY-005, AC-EDGE-005, AC-TIME-002 | CON-OWN-001, CON-TIME-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-007 | AC-HAPPY-006, AC-EDGE-006 | CON-ARCH-001, CON-COMP-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-008 | AC-HAPPY-006, AC-EDGE-001, AC-EDGE-006 | CON-ARCH-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-009 | AC-HAPPY-007, AC-EDGE-001, AC-EDGE-002, AC-EDGE-006, AC-EDGE-008, AC-ERR-003, AC-TIME-001 | CON-OWN-001, CON-TIME-001, CON-ARCH-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-010 | AC-HAPPY-008, AC-EDGE-007, AC-CONC-003 | CON-CONC-002, CON-OWN-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-011 | AC-HAPPY-008, AC-EDGE-007 | CON-CONC-002, CON-OWN-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-012 | AC-HAPPY-006, AC-HAPPY-009, AC-EDGE-006, AC-TIME-002 | CON-OWN-001, CON-ARCH-001, CON-TIME-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-013 | AC-HAPPY-010, AC-EDGE-001, AC-ERR-003 | CON-OWN-002, CON-LIFE-001; CON-TEST-001 для безопасного evidence |
| REQ-FUNC-014 | AC-HAPPY-001, AC-HAPPY-007, AC-COMP-004, AC-COMP-005 | CON-ARCH-001, CON-COMP-002, CON-COMP-003; CON-TEST-001 для безопасного evidence |
| REQ-INV-001 | AC-HAPPY-001, AC-HAPPY-009, AC-COMP-004, AC-COMP-005 | CON-ARCH-001, CON-COMP-001, CON-COMP-002, CON-COMP-003; CON-TEST-001 для безопасного evidence |
| REQ-INV-002 | AC-HAPPY-002, AC-EDGE-001, AC-EDGE-003, AC-EDGE-004, AC-EDGE-005, AC-EDGE-006, AC-EDGE-007, AC-OBS-001 | CON-ARCH-001, CON-DATA-002, CON-OBS-001; CON-TEST-001 для безопасного evidence |
| REQ-INV-003 | AC-HAPPY-001, AC-HAPPY-010, AC-CONC-002 | CON-DATA-001, CON-DATA-003, CON-LIFE-001; CON-TEST-001 для безопасного evidence |
| REQ-INV-004 | AC-HAPPY-008, AC-DATA-002, AC-CONC-003 | CON-OWN-002, CON-CONC-002, CON-SCOPE-001; CON-TEST-001 для безопасного evidence |
| REQ-NFR-001 | AC-NFR-001 | CON-PERF-001; CON-TEST-001 для безопасного evidence |
| REQ-OBS-001 | AC-DATA-001, AC-OBS-001 | CON-OBS-001; CON-TEST-001 для безопасного evidence |
| REQ-REC-001 | AC-REC-001 | CON-DATA-003, CON-DATA-004, CON-CONC-001; CON-TEST-001 для безопасного evidence |
| REQ-REC-002 | AC-DATA-003, AC-REC-002, AC-NFR-001 | CON-DATA-005, CON-PERF-001; CON-TEST-001 для безопасного evidence |
| REQ-SEC-001 | AC-SEC-001 | CON-SEC-001, CON-TEST-001, CON-SCOPE-001; CON-TEST-001 для безопасного evidence |
| REQ-STATE-001 | AC-DATA-003, AC-DATA-004, AC-REC-002 | CON-DATA-005, CON-DATA-006; CON-TEST-001 для безопасного evidence |
| REQ-TIME-001 | AC-ERR-003, AC-TIME-001 | CON-TIME-001; CON-TEST-001 для безопасного evidence |
| REQ-TIME-002 | AC-HAPPY-005, AC-EDGE-001, AC-EDGE-002, AC-TIME-002 | CON-TIME-001, CON-OWN-001; CON-TEST-001 для безопасного evidence |

## 20. Реализуемость и зависимости

| Проверка | Evidence / результат | Влияние |
|---|---|---|
| Все 47 REQ / 49 AC имеют owner/seam | §19 и CON-TEST-001 | Статическая coverage, не runtime PASS |
| Direct writers и batch | Momentum/Simple/DivFarmingMomentum + scenario caller прочитаны | Общий publisher/context, не локальный patch executor |
| Registry config types | ts_config.go и multi_strategy_config.go; AntiMomentum stub исследован | 12 типов включены |
| Schema uniqueness | Исходный inline UNIQUE и поздний index видны в migrations | Удалить оба obsolete constraints перед новым triple key |
| NULL analytics | ReportStore SELECT max/min и Scan обратного порядка подтверждены | Исправление маппинга необходимо AC-COMP-003 |
| Missing report modules | Основной checkout содержит 7 файлов; .gitignore reports/ совпадает | Восстановление входит в scope; source tree не переносится целиком |
| Тестовая среда | testdb guard существует; DB/build/tests не запускались на этапе 02 | Реальные checks остаются этапу 05/06 |
| Sandbox текущей сессии | writable root только frontend | Implementation session открыть в корне микросервиса |
| Legacy provenance неизвестен | No production access | Unknown — предусмотренный outcome, не blocker |
| Downstream draft | plan.yml создан до REQ/AC/CON | Заменяется новым plan.yaml только на этапе 04 после независимой 03 |

## 21. Профиль полноты архитектуры

| Аспект | Покрытие |
|---|---|
| Components/ownership | CON-OWN-001/002, CON-ARCH-001 |
| Data/migrations | CON-DATA-001…006 |
| Concurrency/I/O | CON-CONC-001/002 |
| Lifecycle/DI | CON-LIFE-001; новых background loops нет |
| Errors/recovery | CON-ERR-001, CON-DATA-004/005; REQ-ERR-004 MultiStrategy preflight |
| Config/time | CON-CONF-001, CON-TIME-001 |
| Observability | CON-OBS-001; collector lifecycle N/A |
| Security/account | CON-SEC-001; robot/account модель N/A |
| Performance/resources | CON-PERF-001 |
| Tests | CON-TEST-001 |
| Compatibility/docs | CON-COMP-001…004, CON-DOC-001 |

## 22. Открытые вопросы и блокеры

Архитектурных/product блокеров authoring нет. Production provenance остаётся неизвестным там,
где нет evidence; соответствующий read/recompute outcome определён.
Следующий этап — новая независимая сессия 03 по task_flow §4.2/§5.1. В этой сессии verification.md
не создаётся, план и реализация не запускаются. Авторская статическая проверка не является этапом 03.
