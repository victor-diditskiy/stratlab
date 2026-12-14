# Changelog

История изменений микросервиса stratlab. Формат — по хронологии, самая свежая работа сверху.
Записи сгруппированы по задачам (Jira-префикс `t-<n>`), внутри — по фазам и задачам. Ссылки на AC —
критерии приёмки в `spec/`.

## Оглавление

- [Переименование микросервиса в Stratlab](#rename-stratlab)

- [Finam — удаление устаревших команд экспорта](#finam-remove-legacy-export-commands)

- [Удаление торгового робота из share_analyzer](#remove-trading-robot)

- [Finam — устранение дубликата ConvertData](#finam-daily-price-duplicate)

- [[docs] Синхронизировать каталог вариантов и реестр накопленных задач](#pending-20261213-23)

- [[finam] Сохранить исторический конвертер дневных цен](#pending-20261213-22)

- [[trading_system] Ограничить операции FilteredTrendV1 временем 15:00](#pending-20261213-21)

- [[infra] Использовать текущего пользователя PostgreSQL в make migrate](#pending-20261213-20)

- [[config] Обновить параметры исследовательских прогонов](#pending-20261213-19)

- [[cmd] Изменить подробный вывод сделок бектестов](#pending-20261213-18)

- [[frontend] Согласовать версии инструментов разработки](#pending-20261213-17)

- [[trading_system] Использовать сохранённые сделки MultiStrategy до повторного бектеста](#pending-20261213-16)

- [[trading_system] Распределять бюджет MultiStrategy между исходными прогонами](#pending-20261213-15)

- [[cmd][t-94. simple-trend-report-context] Формировать контекст метрик несохраняющего прогона](#pending-20261213-14)

- [[trading_system] Добавить side_hold относительно контрольной MA](#pending-20261213-13)

- [[trading_system][t-95. ma-reversal-open-filter] Добавить фильтр открытия ma_hold](#pending-20261213-12)

- [[trading_system][t-93. futures-simple-readable-variants] Разделить состояние и обработку вариантов FuturesSimple](#pending-20261213-11)

- [[trading_system][t-92. futures-simple-reverse-classic] Добавить реверс по противоположному сигналу MA](#pending-20261213-10)

- [[trading_system][t-91. futures-simple-ma-traversal] Добавить самостоятельный last_day_reverse](#pending-20261213-9)

- [[test] Покрыть EMA табличными сценариями и экспоненциальными весами](#pending-20261213-8)

- [[test] Покрыть SMA табличными сценариями для разных окон](#pending-20261213-7)

- [[trading_system] Исправить инициализацию EMA и сохранить расчёт SMA](#pending-20261213-6)

- [[sl-85] Исправить порядок минут и добавить CLI -config](#sl-85-cache-order-cli-config)

- [[docs][t-62. instrument-risk-specification][phase-1][checkpoint] Зафиксировать результаты исправлений миграций](#pending-20261213-4)

- [[t-62] Исправить CNY seed и восстановить отсутствующие строки](#t-62-cny-seed-repair)

- [[t-62] Переносимый ключ миграции step_price](#t-62-migration-stable-key)

- [[infra] Разрешить порученные штатные cmd с сохранением результатов в БД](#pending-20261213-1)

- [T-90 — метрики прогона в консоли](#t-90-summary)

- [T-89 — пакеты фьючерсных бэктестов](#t-89-packages)

- [frontend — публичный npm registry](#frontend-public-npm-registry)

- [sl-86 Matador — загрузка по instrument_type](#sl-86)
  - [Фаза 1 — Выбор группы и загрузка](#sl-86-1)
    - [task-1.1 · SQL reader](#sl-86-1-1)
    - [task-1.2 · TUI и DI](#sl-86-1-2)

- [console — устранение дублирования SecurityTypeScreen](#matador-security-type-duplicate)
- [sl-88 — переключаемые реализации FuturesSimple](#sl-88-variants)

- [sl-87 — перспектива композиции правил FuturesSimple](#sl-87-proposal)

- [infra — Go-проверки в sandbox с временными кэшами](#infra-go-sandbox-cache)

- [sl-85 — минутная SMA/EMA и суточный реверс FuturesSimple](#sl-85)
  - [Фаза 1 — Реализация и подключение](#sl-85-1)
    - [task-1.1 · потоковая скользящая](#sl-85-1-1)
    - [task-1.2 · минутный цикл и календарный rollover](#sl-85-1-2)
    - [task-1.3 · standalone/scenario и конфиги](#sl-85-1-3)

- [infra — использование MCP gopls](#infra-gopls-process)

- [infra — конфигурация golangci-lint v2](#infra-golangci-lint-config)

- [infra — обязательный golangci-lint для агентов](#infra-golangci-lint-agents)

- [Поставка накопленных изменений: T-41, Momentum и инфраструктура](#pending-work-delivery-20261104)

- [trading_system — каркас FuturesSimple](#futures-simple-skeleton-20261103)

- [trading_system — переименование FuturesUniversalClassic](#futures-universal-classic-rename-20261103)

- [trading_robot — обработка запоздавших сигналов](#trading-robot-signal-time-gates-20261013)

- [t-62 instrument-risk-specification](#t-62)
  - [Фаза 1 — Источники, хранение и контракт](#t-62-1)
    - [task-1.1 · закрепить источники и профили](#t-62-1-1)
    - [task-1.2 · добавить step_price и миграцию](#t-62-1-2)
    - [task-1.3 · добавить типизированный контракт и TTL](#t-62-1-3)
  - [Фаза 2 — Provider и автономная сборка](#t-62-2)
    - [task-2.1 · реализовать provider](#t-62-2-1)
    - [task-2.2 · подключить provider в DI](#t-62-2-2)

- [infra — spec-worktree-sync](#infra-spec-worktree-sync)

- [infra — explain-findings](#infra-explain-findings)

- [infra — refactor-task-spec](#infra-refactor-task-spec)

- [infra — настройки Codex репозитория](#infra-codex-config)

- [t-53 commission-external-trades](#t-53)
  - [Фаза 1](#t-53-1)
    - [task-1.1 · сохранить точные raw facts и source observations](#t-53-1-1)
    - [task-1.2 · добавить disposition audit и возраст quarantine](#t-53-1-2)
  - [Фаза 2](#t-53-2)
    - [task-2.1 · сохранить broker envelope до attribution и изолировать ошибки intake](#t-53-2-1)
    - [task-2.2 · зафиксировать provenance до очереди и реестр source passes](#t-53-2-2)
  - [Фаза 3](#t-53-3)
    - [task-3.1 · ввести attribution status и атомарные переходы](#t-53-3-1)
    - [task-3.2 · защитить apply и разрешать позднее evidence с CAS](#t-53-3-2)
    - [task-3.3 · валидировать external disposition и replay принятого решения](#t-53-3-3)
  - [Фаза 4](#t-53-4)
    - [task-4.1 · наблюдать quarantine overdue и partial apply outcomes](#t-53-4-1)
    - [task-4.2 · подключить raw intake resolver и recovery к процессу](#t-53-4-2)

- [t-80 system-contracts — ранний процесс](#t-80)
  - [Фаза 1 — Общая модель](#t-80-1)
    - [task-1.2 · Методика и карта доменов](#t-80-1-2)
  - [Фаза 2 — Применение процесса](#t-80-2)
    - [task-2.1 · Входы процесса](#t-80-2-1)

- [t-65 close-order-stream-race](#t-65)
  - [Фаза 1 — Persistence и transaction boundary](#t-65-1)
    - [task-1.1 · Сериализованный store core](#t-65-1-1)
    - [task-1.2 · Runtime committed API и guards](#t-65-1-2)
  - [Фаза 2 — Ordering result/order/trade/recovery](#t-65-2)
    - [task-2.1 · Result и order stream](#t-65-2-1)
    - [task-2.2 · Trade retry без position lock](#t-65-2-2)
    - [task-2.3 · Recovery revalidation](#t-65-2-3)
  - [Фаза 3 — Совместимость и документация](#t-65-3)
    - [task-3.1 · Compatibility и telemetry contracts](#t-65-3-1)
    - [task-3.2 · Position ordering docs](#t-65-3-2)
  - [Итоговая проверка](#t-65-final)

- [t-67 report-metrics-correctness](#t-67)
  - [Фаза 1 — Context, configs и schema](#t-67-1)
    - [task-1.1 · Nullable context и provenance](#t-67-1-1)
    - [task-1.2 · Metric config validation](#t-67-1-2)
    - [task-1.3 · Schema migrations](#t-67-1-3)
    - [task-1.4 · Result identity](#t-67-1-4)
  - [Фаза 2 — Формулы метрик](#t-67-2)
    - [task-2.1 · Risk и drawdown](#t-67-2-1)
    - [task-2.2 · Deal metrics](#t-67-2-2)
  - [Фаза 3 — Publication и persistence](#t-67-3)
    - [task-3.1 · Общий publisher](#t-67-3-1)
    - [task-3.2 · Nullable store mapping](#t-67-3-2)
    - [task-3.3 · Legacy normalizer](#t-67-3-3)
  - [Фаза 4 — API и CSV](#t-67-4)
    - [task-4.1 · Canonical API contract](#t-67-4-1)
    - [task-4.2 · Filtering и distributions](#t-67-4-2)
    - [task-4.3 · CSV formatting](#t-67-4-3)
  - [Фаза 5 — Frontend](#t-67-5)
    - [task-5.1 · Metric adapter](#t-67-5-1)
    - [task-5.2 · Consumers](#t-67-5-2)
    - [task-5.3 · Frontend contract regression](#t-67-5-3)
  - [Фаза 6 — Docs и итоговая проверка](#t-67-6)
    - [task-6.1 · Contract и rollout docs](#t-67-6-1)
    - [task-6.2 · Cross-surface verification](#t-67-6-2)
- [t-70 position-recovery-log-noise](#t-70)
  - [Фаза 1 — Дедупликация recovery WARN](#t-70-1)
    - [task-1.1 · Эпизоды WARN и точный fill](#t-70-1-1)
- [t-74 order-identity-diagnostics](#t-74)
- [t-58 decimal-filled-quantities](#t-58)
  - [Фаза 1 — optional decimal и миграция](#t-58-1)
    - [task-1.1 · Optional decimal contract](#t-58-1-1)
    - [task-1.2 · NUMERIC migration](#t-58-1-2)
  - [Фаза 2 — хранение и read models](#t-58-2)
    - [task-2.1 · Атомарная точность fill](#t-58-2-1)
  - [Фаза 3 — ingress и production handoff](#t-58-3)
    - [task-3.1 · Typed quantity failures](#t-58-3-1)
  - [Итоговая проверка](#t-58-final)
- [t-71 store-integration-test-isolation](#t-71)
- [Сборка: восстановить отсутствующие source packages](#build-source-packages-20261007)
- [t-69 durable-placement-attempts — требования](#t-69)
- [t-41 price-stream-staleness-closing — runtime contract](#t-41-runtime-contract)
- [t-50 net-position-reconciliation](#t-50)
  - [Фаза 1 — AccountState и coordinator](#t-50-1)
    - [task-1.1 · Account apply ack и typed read](#t-50-1-1)
    - [task-1.2 · Catch-up coordinator](#t-50-1-2)
  - [Фаза 2 — Source/application wiring](#t-50-2)
    - [task-2.1 · Интеграция catch-up](#t-50-2-1)
    - [task-2.2 · Trade coverage по заявкам](#t-50-2-2)
- [t-63 account-identity-scoping](#t-63)
  - [Фазы 1–2 — Account scope и bootstrap](#t-63-1)
    - [task-1.1 · Account validators и OrderRef](#t-63-1-1)
    - [task-1.2 · Проверенный snapshot robot YAML](#t-63-1-2)
    - [task-2.1 · Сквозной account API](#t-63-2-1)
    - [task-2.2 · Bootstrap и cleanup](#t-63-2-2)
    - [task-2.3 · Registry перед restart](#t-63-2-3)
    - [task-2.4 · Проверка live/recovery payload](#t-63-2-4)
  - [Фазы 3–5 — Broker identity, metrics и rollout](#t-63-3)
    - [task-3.1 · Durable identity и OrderRef](#t-63-3-1)
    - [task-3.2 · Content-aware trade replay](#t-63-3-2)
    - [task-3.3 · Offline assemblies двух accounts](#t-63-3-3)
    - [task-4.1 · Scoped metrics](#t-63-4-1)
    - [task-4.2 · Runtime и broker identity docs](#t-63-4-2)
    - [task-5.1 · Runbook и offline restore](#t-63-5-1)
  - [Фазы 6–8 — Identity и recovery corrections](#t-63-6)
    - [task-6.1 · D1/D3 conservation](#t-63-6-1)
    - [task-6.2 · Identity writers и replay](#t-63-6-2)
    - [task-6.4 · Attribution и recovery guards](#t-63-6-4)
    - [task-6.5 · Loader diagnostics](#t-63-6-5)
    - [task-7.1 · Guarded OrderRef adapter](#t-63-7-1)
    - [task-8.1 · D3 source guards](#t-63-8-1)
  - [Фазы 9–11 — Runtime corrections и process guard](#t-63-9)
    - [task-9.1 · Совместимый canonical replay](#t-63-9-1)
    - [task-9.2 · Run provenance](#t-63-9-2)
    - [task-9.3 · Completeness guards](#t-63-9-3)
    - [task-9.4 · Attribution и scope matrix](#t-63-9-4)
    - [task-9.5 · Persisted contracts и concurrency](#t-63-9-5)
    - [task-9.6 · Bootstrap и lifecycle](#t-63-9-6)
    - [task-9.7 · Retry, stop и restart](#t-63-9-7)
    - [task-10.1 · Canonical trade replay](#t-63-10-1)
    - [task-11.1 · Account guard до dedup](#t-63-11-1)
- [Синхронизация реестра backlog](#backlog-registry-20261004)
- [t-39 position-capital-dashboards](#t-39)
  - [Фаза 1 — Account metrics и freshness persistence](#t-39-1)
    - [task-1.1 · AccountStateMetrics и unit-тесты](#t-39-1-1)
    - [task-1.2 · Self-heal freshness и тест](#t-39-1-2)
  - [Фаза 2 — AccountReducer: эмиссия, notional и lifecycle](#t-39-2)
    - [task-2.1 · AccountReducer metrics и securities map](#t-39-2-1)
    - [task-2.2 · Unit-тесты AccountReducer](#t-39-2-2)
  - [Фаза 3 — PositionBook position_size](#t-39-3)
    - [task-3.1 · PositionMetrics helper и unit-тесты](#t-39-3-1)
    - [task-3.2 · PositionBook metric integration и тесты held-state](#t-39-3-2)
  - [Фаза 4 — Account label во всех robot-scope метриках](#t-39-4)
    - [task-4.1 · TradingRecorder и DB position gauges](#t-39-4-1)
    - [task-4.2 · TradeLens account labels](#t-39-4-2)
    - [task-4.3 · PriceStream, Health и Panic account labels](#t-39-4-3)
    - [task-4.4 · Supervisor и reconcile account labels](#t-39-4-4)
  - [Фаза 5 — DI и корректный shutdown](#t-39-5)
    - [task-5.1 · Проводка accountID/helpers и тест DI](#t-39-5-1)
    - [task-5.2 · Shutdown provider → reducer](#t-39-5-2)
  - [Фаза 6 — Grafana и retention](#t-39-6)
    - [task-6.1 · Обновление существующих dashboard](#t-39-6-1)
    - [task-6.2 · Dashboard Позиции и утилизация](#t-39-6-2)
    - [task-6.3 · Dashboard Капитал](#t-39-6-3)
    - [task-6.4 · Prometheus retention 365d](#t-39-6-4)
  - [Фаза 7 — Доработки финальной верификации](#t-39-7)
    - [task-7.1 · Явный account label contract в metric helpers](#t-39-7-1)
    - [task-7.2 · Datasource account-переменной dashboard](#t-39-7-2)
- [Методы исследования торговых неэффективностей](#research-inefficiencies)
- [Исследование десяти конфигураций FuturesSimple](#research-ten-robots)
- [Постановки будущих задач](#backlog-20261004)
- [Архивирование t-37](#archive-t37)
- [Архивирование t-34 и t-35](#archive-t34-t35)
- [Ревью спецификации против кода](#spec-code-review)
- [Диагностическое чтение основной БД](#production-db-readonly)
- [Процессы разработки: task-flow и short-task-flow](#task-flow-20261004)
- [t-66 deal-metadata](#t-66)
  - [Фаза 1 — Metadata factory и persistence](#t-66-1)
    - [task-1.1 · JSONB metadata в DealStore](#t-66-1-1)
    - [task-1.2 · DealFactory metadata и fixed slippage](#t-66-1-2)
    - [task-1.3 · SMA metadata сделок FuturesSimpleTS](#t-66-1-3)
- [Архитектурная документация торгового робота](#architecture-review)
- [t-37 robot-startup-retries](#t-37)
  - [Фаза 1 — Конфиг: RestartStableTTL](#t-37-1)
  - [Фаза 2 — Store/сервис: UpdateLastError + интерфейсы](#t-37-2)
  - [Фаза 3 — Метрики: in_retry / retry_budget_remaining](#t-37-3)
  - [Фаза 4 — Backoff: T-дозаправка (ResetConsecutive/Remaining)](#t-37-4)
  - [Фаза 5 — Супервизор: дефер MarkError + ядро ретраев](#t-37-5)
  - [Фаза 6 — Проводка RestartStableTTL + сборка/тесты](#t-37-6)
- [t-34 trade-stream-metrics](#t-34)
  - [Фаза 0 — Store и миграции](#t-34-0)
    - [task-0.1 · Миграции finam_trades/финпозиций](#t-34-0-1)
    - [task-0.2 · store/finam_trade.go — единый автор метрик](#t-34-0-2)
    - [task-0.3 · request_id → text](#t-34-0-3)
  - [Фаза 1 — Трейд-лента: провайдер сделок](#t-34-1)
    - [task-1.1 · TradeEvent](#t-34-1-1)
    - [task-1.2 · SubscribeTrades (OrdersService)](#t-34-1-2)
    - [task-1.3 · RealTradeStreaming + TradeStreamProvider](#t-34-1-3)
  - [Фаза 2 — Стрим сделок: события/провайдер](#t-34-2)
    - [task-2.1 · События/тип стрима](#t-34-2-1)
  - [Фаза 3 — Сигнал: цены/размеры](#t-34-3)
    - [task-3.1 · close-цена свечи в сигнале](#t-34-3-1)
    - [task-3.2 · signal_entry/exit_price + size](#t-34-3-2)
  - [Фаза 4 — ApplyTrade — ядро](#t-34-4)
    - [task-4.1 · Атрибуция order_id→метка](#t-34-4-1)
    - [task-4.2 · Идемпотентность по trade_id](#t-34-4-2)
    - [task-4.3 · Per-position пересчёт агрегатов](#t-34-4-3)
    - [task-4.5 · ClosePosition без метрик + эскалация](#t-34-4-5)
  - [Фаза 5 — Recovery: brokerretry + ReconcileFromTrades](#t-34-5)
    - [task-5.0 · brokerretry — общий ретрай](#t-34-5-0)
    - [task-5.1 · ReconcileFromTrades + восстановление](#t-34-5-1)
  - [Фаза 6 — DI + e2e + docs + метрики](#t-34-6)
    - [task-6.1 · Сборка TradeStreamProvider в DI](#t-34-6-1)
    - [task-6.2 · Сквозной e2e full-flow](#t-34-6-2)
    - [task-6.3 · Обновление docs](#t-34-6-3)
    - [task-6.4 · Метрики и хелсчеки трейд-ленты](#t-34-6-4)
  - [Фаза 7 — Last-day](#t-34-7)
    - [task-7.1 · Финализация трейда после Stop](#t-34-7-1)
    - [task-7.2 · Ленты живут после Stop](#t-34-7-2)
    - [task-7.3 · Параметры сверки кластера last-day](#t-34-7-3)
    - [task-7.4 · Форс-close пишет signal_exit_price](#t-34-7-4)
    - [task-7.5 · lastDayGate — no-op лент](#t-34-7-5)
    - [task-7.6 · Остаток open — норма](#t-34-7-6)
  - [Фаза 8 — Доработки gap-аудита](#t-34-8)
    - [task-8.1 · Гибридная эскалация AC-ERR.1/6](#t-34-8-1)
    - [task-8.2 · Re-arm readiness-флагов](#t-34-8-2)
    - [task-8.3 · Bounded-ретрай персиста](#t-34-8-3)
    - [task-8.4 · Gauge-семантика метрик](#t-34-8-4)
    - [task-8.5 · trade_lag на применяющем пути](#t-34-8-5)
    - [task-8.6 · Recovery-параметры в конфиг](#t-34-8-6)
    - [task-8.7 · Housekeeping](#t-34-8-7)
  - [Фаза 9 — Закрытие повторного аудита](#t-34-9)
    - [task-9.1 · unclassified → число](#t-34-9-1)
    - [task-9.2 · profit: кастомные бакеты](#t-34-9-2)
    - [task-9.3 · Тесты AC-EDGE](#t-34-9-3)
    - [task-9.4 · partial_entry по переходам](#t-34-9-4)
    - [task-9.5 · ctx.Done при ретрае персиста](#t-34-9-5)
    - [task-9.6 · Уточнение механизма ретрая](#t-34-9-6)
    - [task-9.7 · Ограничения задокументированы](#t-34-9-7)
- [t-47 supervisor-sync-ownership](#t-47)
  - [Фаза 1 — Фоновая сверка и владение run](#t-47-1)
    - [task-1.1 · Per-символ GetOrders-сверка + ShouldConverge](#t-47-1-1)
    - [task-1.2 · Владение run'ами, heartbeat/take-over](#t-47-1-2)
    - [task-1.3 · onLost-восстановление](#t-47-1-3)
    - [task-1.4 · Стандартная прод-проводка Runner](#t-47-1-4)
  - [Фаза 2 — Overnight-гейт фоновой сверки](#t-47-2)
    - [task-2.1 · convgate: 00:00–07:00 MSK](#t-47-2-1)
- [t-46 last-day-protection](#t-46)
  - [Фаза 1 — Защита движка и стратегии от прерывания](#t-46-1)
    - [task-1.1 · engine/universal_classic: last_day_of_appeal](#t-46-1-1)
- [t-26 robot-metrics](#t-26)
  - [Фаза 1 — health-конфиг](#t-26-1)
  - [Фаза 2 — M2: robotID-атрибуция + унификация trading_*](#t-26-2)
  - [Фаза 3 — Метрики control-plane супервизора](#t-26-3)
  - [Фаза 4 — Ценовые метрики price_stream_*](#t-26-4)
  - [Фаза 5 — Счётчики паник](#t-26-5)
  - [Фаза 6 — Метрики RunManager/БД](#t-26-6)
  - [Фаза 7 — HealthRegistry + staleness](#t-26-7)
  - [Фаза 8 — HTTP-хелсчеки /healthz /readyz /health/robots](#t-26-8)
  - [Фаза 9 — Наблюдаемость as-code](#t-26-9)
- [t-35 account-streaming (спецификация)](#t-35)
- [t-32 position-manager-refactoring (в разработке)](#t-32)
  - [Фаза 1 — RiskManager: сайз вынесен из стратегии](#t-32-1)
    - [task-1.1 · Пакет risk_management + FixedAllocationRisk](#t-32-1-1)
    - [task-1.2 · NewPositionBook + risk: сигнатура и все вызовы](#t-32-1-2)
    - [task-1.3 · onOpenSignal: риск-сайз + cleanup при отказе](#t-32-1-3)
    - [task-1.4 · onCloseSignal: размер закрытия из канона](#t-32-1-4)
    - [task-1.5 · Удалить StrategySignal.Size](#t-32-1-5)
  - [Фаза 2 — opening: инфраструктура переходов](#t-32-2)
    - [task-2.1 · Enum PositionStatusOpening + переходы position_store](#t-32-2-1)
    - [task-2.2 · Data-миграция pending→opening](#t-32-2-2)
    - [task-2.3 · Write-through filled_quantity + BrokerOrder.FilledQuantity](#t-32-2-3)
  - [Фаза 3 — opening: живой путь](#t-32-3)
    - [task-3.1 · onOpenSignal: MarkOpening до размещения + cleanup](#t-32-3-1)
    - [task-3.2 · applyOpenResult: success→opening, failure→MarkFailed](#t-32-3-2)
    - [task-3.3 · applyCloseResult: success→closing, failure→RevertClosing](#t-32-3-3)
    - [task-3.4 · held-гейт по opening + близ по opening](#t-32-3-4)
    - [task-3.5 · single-author: воркер не пишет fill-open/closed](#t-32-3-5)
  - [Фаза 4 — реальный стрим заявок счёта](#t-32-4)
    - [task-4.1 · OrderStreamProvider](#t-32-4-1)
    - [task-4.2 · OrderStateEvent + AccountOrderSubscriber](#t-32-4-2)
    - [task-4.3/4.4 · OrderStreamHandler: атрибуция, маршрут, ignore](#t-32-4-3)
    - [task-4.5 · Частичное закрытие: остаток в open](#t-32-4-5)
    - [task-4.6 · Fallback GetOrders + сверка](#t-32-4-6)
    - [task-4.7 · Метрики стрима заявок](#t-32-4-7)
  - [Фаза 5 — восстановление + гейт reconciled](#t-32-5)
    - [task-5.1 · Лёгкая загрузка held без GetOrders](#t-32-5-1)
    - [task-5.2 · Гейт reconciled per-(robotID,symbol)](#t-32-5-2)
    - [task-5.3 · Восстановление opening-ветки](#t-32-5-3)
    - [task-5.4 · Фоновая конвергенция](#t-32-5-4)
- [t-31 order-restoration-refactoring](#t-31)
  - [Фаза 1 — Семантика восстановления open|closing](#t-31-1)
    - [task-1.1 · refactor: reconcileOpenClosing — фикс open/close семантики](#t-31-1-1)
  - [Фаза 2 — Тесты восстановления под новую семантику](#t-31-2)
    - [task-2.1 · tests: переписать phantom/foreign под доверие open](#t-31-2-1)
    - [task-2.2 · tests: регресс-тесты бага и closing-рассинхрона](#t-31-2-2)
    - [task-2.3 · tests: правка комментария TestBook_RestoreLoadsOpenIntoCanon](#t-31-2-3)
- [t-28 instance-lease](#t-28)
  - [Фаза 1 — Схема данных + store-слой](#t-28-1)
    - [task-1.1 · Миграция add_robot_run_lease](#t-28-1-1)
    - [task-1.2 · Модель RobotRun: lease-поля](#t-28-1-2)
    - [task-1.3 · Store-методы lease-протокола](#t-28-1-3)
    - [task-1.4 · Интеграционные тесты store](#t-28-1-4)
  - [Фаза 2 — RunManager + supervisor: lease-протокол](#t-28-2)
    - [task-2.1 · RunManager: StartRun/MarkRunning/sentinel](#t-28-2-1)
    - [task-2.2 · ReasonLeaseLost + onTerm-ветка](#t-28-2-2)
    - [task-2.3 · Supervisor: heartbeat, sweep, ErrLeaseHeld-ветка](#t-28-2-3)
    - [task-2.4 · Unit-тесты supervisor/run_manager](#t-28-2-4)
  - [Фаза 3 — DI + конфиг: InstanceID и LeaseTTL](#t-28-3)
    - [task-3.1 · Config: LeaseTTL](#t-28-3-1)
    - [task-3.2 · DI: newInstanceID + проводка](#t-28-3-2)
    - [task-3.3 · Unit-тесты config/di](#t-28-3-3)
- [t-27 persistent-closing](#t-27)
  - [Фаза 1 — Store-слой: статус closing и пер-операционные переходы](#t-27-1)
    - [task-1.1 · Константа closing + рефактор transition](#t-27-1-1)
    - [task-1.2 · Операции перехода closing](#t-27-1-2)
    - [task-1.3 · Store unit-тесты новых переходов](#t-27-1-3)
  - [Фаза 2 — Интерфейс positionStore и книга](#t-27-2)
    - [task-2.1 · Расширение интерфейса positionStore](#t-27-2-1)
    - [task-2.2 · onCloseSignal: перевод в closing до размещения](#t-27-2-2)
    - [task-2.3 · applyCloseResult: успех→ClosePosition, неуспех→RevertClosing](#t-27-2-3)
    - [task-2.4 · GetPosition held-closing + open-гейт](#t-27-2-4)
    - [task-2.5 · Book unit-тесты (closing-флоу)](#t-27-2-5)
  - [Фаза 3 — Восстановление open|closing](#t-27-3)
    - [task-3.1 · RestorePositions: единый алгоритм сверки](#t-27-3-1)
    - [task-3.2 · Facade.Restore: без re-issue + логирование](#t-27-3-2)
    - [task-3.3 · Book_recovery/facade unit + e2e](#t-27-3-3)
  - [Фаза 4 — Движок: last-day при held-closing](#t-27-4)
    - [task-4.1 · last-day: closing как близ-идущая, stop](#t-27-4-1)
  - [Фаза 5 — Интеграционные БД-тесты](#t-27-5)
    - [task-5.1 · БД-интеграция статусов/аудита](#t-27-5-1)
- [t-24 multi-robot](#t-24)
  - [Фаза 1 — Интерфейсы и контракты ядра](#t-24-1)
    - [task-1.1 · BizStop — типизированный бизнес-стоп](#t-24-1-1)
    - [task-1.2 · Конфиг supervisor: блок с дефолтами](#t-24-1-2)
    - [task-1.3 · Движок: Engine-интерфейс, SendPrice, хелс](#t-24-1-3)
    - [task-1.4 · Backoff — in-memory рестарт](#t-24-1-4)
    - [task-1.5 · Фабрика стратегий — задел](#t-24-1-5)
  - [Фаза 2 — Доменные правки](#t-24-2)
    - [task-2.1 · RobotService: ListRunning, EnsureRunning](#t-24-2-1)
    - [task-2.2 · Провайдер: идентификация, Stop, zap](#t-24-2-2)
    - [task-2.3 · Книга: дедуп addOpen](#t-24-2-3)
    - [task-2.4 · AsyncBus: recover + defer unlock](#t-24-2-4)
    - [task-2.5 · Metrics: обратная совместимость](#t-24-2-5)
  - [Фаза 3 — Runner — per-робот компоновщик](#t-24-3)
    - [task-3.1 · Runner: композиция одного робота](#t-24-3-1)
  - [Фаза 4 — Supervisor — control-plane](#t-24-4)
    - [task-4.1 · Supervisor: реестр, реконсиляция, graceful](#t-24-4-1)
  - [Фаза 5 — Bootstrap и интеграция процесса](#t-24-5)
    - [task-5.1 · DI-контейнер: Supervisor, seed, логгер](#t-24-5-1)
    - [task-5.2 · main.go: Bootstrap процесса](#t-24-5-2)
    - [task-5.3 · Примеры seed-конфигов](#t-24-5-3)
  - [Фаза 6 — Доработки по final-verification](#t-24-6)
    - [task-6.1 · BizStop{last_day} в errCh (F1)](#t-24-6-1)
    - [task-6.2 · HealthSnapshot (F2)](#t-24-6-2)
    - [task-6.3 · Дедуп addOpen (F3)](#t-24-6-3)
    - [task-6.4 · Документация (F4/F5/F6)](#t-24-6-4)
- [t-25 multi-symbol-price-provider](#t-25)
  - [Фаза 1 — Мультисимвольная структура и рефакторинг](#t-25-1)
    - [task-1.1 · Типы + ReconnectConfig + конструктор](#t-25-1-1)
    - [task-1.2 · Мультисимвольный API жизненного цикла](#t-25-1-2)
    - [task-1.3 · Роутинг dispatchBar + per-symbol reconnect](#t-25-1-3)
    - [task-1.4 · Миграция существующих тестов](#t-25-1-4)
  - [Фаза 2 — Новые multi-symbol тесты](#t-25-2)
    - [task-2.1 · Роутинг, защита Ticker, fan-in](#t-25-2-1)
    - [task-2.2 · Per-symbol reconnect и изоляция](#t-25-2-2)
    - [task-2.3 · Жизненный цикл, гонки/утечки](#t-25-2-3)
  - [Фаза 3 — Обновление потребителей API](#t-25-3)
    - [task-3.1 · cmd/trading_robot/main.go → новый API](#t-25-3-1)
    - [task-3.2 · cmd/trading_robot_deprecated/main.go → новый API](#t-25-3-2)

- [t-22 async-bus](#t-22)
  - [Фаза 1 — Async-ядро: роутер, очередь, воркер, chain-gate](#t-22-1)
    - [task-1.1 · AsyncBus + Router по RobotID](#t-22-1-1)
    - [task-1.2 · Воркер робота: Start/Stop](#t-22-1-2)
    - [task-1.3 · Chain-gate (HOLD) + накопление](#t-22-1-3)
    - [task-1.4 · Close(ctx, timeout): drain](#t-22-1-4)
  - [Фаза 2 — Асинхронная цепочка исполнения робота](#t-22-2)
    - [task-2.1 · Сегмент отдаёт request/draft воркеру](#t-22-2-1)
    - [task-2.2 · Executor inline (исход с Critical)](#t-22-2-2)
    - [task-2.3 · Worker-цепочка в одной горутине](#t-22-2-3)
    - [task-2.4 · Фасад владеет воркером + эскалация](#t-22-2-4)
    - [task-2.5 · Движок публикует signal в AsyncBus](#t-22-2-5)
    - [task-2.6 · main.go: композиция + Close(drain)](#t-22-2-6)
  - [Фаза 3 — Метрики воркеров/очередей](#t-22-3)
    - [task-3.1 · Метрики AsyncBus с robotID](#t-22-3-1)
  - [Фаза 4 — Интеграционные тесты и regression](#t-22-4)
    - [task-4.1 · Интеграционные тесты open/close](#t-22-4-1)
    - [task-4.2 · Независимость роботов](#t-22-4-2)
  - [Фаза 5 — Доработки по финальной верификации](#t-22-5)
    - [task-5.1 · M1 — уточнить комментарий bus](#t-22-5-1)
    - [task-5.2 · M2 — gauge глубины очереди](#t-22-5-2)
- [t-23 position-manager-refactoring](#t-23)
  - [Фаза 1 — События шины: RobotID/PositionID/Critical](#t-23-1)
    - [task-1.1 · Расширить события events/types.go](#t-23-1-1)
    - [task-1.2 · Обновить конструкторы StrategySignal (M1)](#t-23-1-2)
  - [Фаза 2 — Метрики: robotID в SignalRejected](#t-23-2)
    - [task-2.1 · metricsRecorder и TradingRecorder](#t-23-2-1)
    - [task-2.2 · Тесты/использования SignalRejected](#t-23-2-2)
  - [Фаза 3 — Ядро PositionBook](#t-23-3)
    - [task-3.1 · book.go: PositionBook + bookSegment](#t-23-3-1)
    - [task-3.2 · book_recovery.go: восстановление (N3)+(N4)](#t-23-3-2)
    - [task-3.3 · book.go: обработка сигналов/результатов](#t-23-3-3)
  - [Фаза 4 — Фасад RobotPositionFacade](#t-23-4)
    - [task-4.1 · facade.go: ЖЦ, эскалация, метрики](#t-23-4-1)
    - [task-4.2 · facade.go: подписки + роутинг (Q5)](#t-23-4-2)
  - [Фаза 5 — Общий Executor + Critical (K1)](#t-23-5)
    - [task-5.1 · executor.go: без эскалации, с Critical](#t-23-5-1)
    - [task-5.2 · executor.go: процессная семантика (M4)](#t-23-5-2)
  - [Фаза 6 — Движок: error, fail-fast (M6)](#t-23-6)
    - [task-6.1 · engine.go: сигнатура New + fail-fast](#t-23-6-1)
    - [task-6.2 · engine_test.go: актуализировать](#t-23-6-2)
  - [Фаза 7 — Композиция main](#t-23-7)
    - [task-7.1 · main.go: PositionBook + фасад + движок](#t-23-7-1)
    - [task-7.2 · N1: robotID/runID в стратегию](#t-23-7-2)
    - [task-7.3 · Убрать устаревшие manager-конструкторы](#t-23-7-3)
- [t-21 robot-refactoring](#t-21)
  - [Фаза 0 — Перенос пакета робота](#t-21-0)
    - [task-0.1 · git mv файлов робота](#t-21-0-1)
    - [task-0.2 · Фикс импортов](#t-21-0-2)
  - [Фаза 1 — Инфраструктура Event Bus](#t-21-1)
    - [task-1.1 · Типы событий и топики](#t-21-1-1)
    - [task-1.2 · In-memory синхронный Event Bus](#t-21-1-2)
    - [task-1.3 · Unit-тесты events](#t-21-1-3)
  - [Фаза 2 — Данные и аудит](#t-21-2)
    - [task-2.1 · Миграция enum status](#t-21-2-1)
    - [task-2.2 · Миграция position_events](#t-21-2-2)
    - [task-2.3 · Поле status и методы PositionStore](#t-21-2-3)
    - [task-2.4 · Транзакционные unit-of-work](#t-21-2-4)
    - [task-2.5 · OrderPlaceTimeout 10s → 5s](#t-21-2-5)
    - [task-2.6 · Integration-тесты store](#t-21-2-6)
  - [Фаза 3 — PositionManager — источник истины](#t-21-3)
    - [task-3.1 · Manager: подписки, pending-гейт](#t-21-3-1)
    - [task-3.2 · Механика блокировок PM](#t-21-3-2)
    - [task-3.3 · Двухфазное создание позиции](#t-21-3-3)
    - [task-3.4 · Restore + откат draft](#t-21-3-4)
    - [task-3.5 · GetPosition](#t-21-3-5)
    - [task-3.6 · Эскалация AC-ERR](#t-21-3-6)
    - [task-3.7 · Unit + race-тесты position](#t-21-3-7)
    - [task-3.8 · Обязательный PositionID](#t-21-3-8)
  - [Фаза 4 — Executor — единый исполнитель](#t-21-4)
    - [task-4.1 · Executor: подписка и исполнение](#t-21-4-1)
    - [task-4.2 · Идемпотентность по RequestID](#t-21-4-2)
    - [task-4.3 · Персистентность ордера](#t-21-4-3)
    - [task-4.4 · Эскалация и критичность](#t-21-4-4)
    - [task-4.5 · Unit + race-тесты executor](#t-21-4-5)
  - [Фаза 5 — Стратегия universal_classic через Bus](#t-21-5)
    - [task-5.1 · Новые сигнатуры](#t-21-5-1)
    - [task-5.2 · Публикация StrategySignal](#t-21-5-2)
    - [task-5.3 · Zap-логирование](#t-21-5-3)
    - [task-5.4 · futures_simple потребление](#t-21-5-4)
    - [task-5.5 · Unit-тесты стратегии](#t-21-5-5)
  - [Фаза 6 — Упрощение Engine](#t-21-6)
    - [task-6.1 · Engine: pm, WireFatal](#t-21-6-1)
    - [task-6.2 · Dedupe обработки свечей](#t-21-6-2)
    - [task-6.3 · Позиция из PM в HandleCandle](#t-21-6-3)
    - [task-6.4 · Эскалация стратегии](#t-21-6-4)
    - [task-6.5 · Unit-тесты engine](#t-21-6-5)
  - [Фаза 7 — Интеграция main.go](#t-21-7)
    - [task-7.1 · Последовательность запуска](#t-21-7-1)
    - [task-7.2 · Активация подписок](#t-21-7-2)
    - [task-7.3 · Graceful shutdown](#t-21-7-3)
    - [task-7.4 · e2e тесты полного пути](#t-21-7-4)
  - [Фаза 8 — Удаление sink/restore/events](#t-21-8)
    - [task-8.1 · Удалить sink.go, restore.go, events.go](#t-21-8-1)
    - [task-8.2 · Удалить устаревшие тесты/моки](#t-21-8-2)
    - [task-8.3 · Перенести order_placer_mock](#t-21-8-3)
  - [Фаза 9 — Метрики и финальная верификация](#t-21-9)
    - [task-9.1 · Метрики торгового пути](#t-21-9-1)
    - [task-9.2 · Латентность по топикам](#t-21-9-2)
    - [task-9.3 · Проверка производительности](#t-21-9-3)
    - [task-9.4 · Финальная верификация](#t-21-9-4)
  - [Фаза 10 — Восстановление через заявку у брокера](#t-21-10)
    - [task-10.1 · OrderPlacer.GetOrders + comment](#t-21-10-1)
    - [task-10.2 · PositionStore.MarkPending](#t-21-10-2)
    - [task-10.3 · PM: восстановление draft](#t-21-10-3)
    - [task-10.4 · Стратегия: закрытие для open](#t-21-10-4)
    - [task-10.5 · Интеграция main](#t-21-10-5)
    - [task-10.6 · Тесты доработки](#t-21-10-6)

- [t-20 trading-robot](#t-20)
  - [Фаза 1 — Схема БД и хранилище](#t-20-1)
    - [task-1.1 · Миграции 5 таблиц](#t-20-1-1)
    - [task-1.2 · Сущности Robot/RobotRun/Position/Order](#t-20-1-2)
    - [task-1.3 · Репозитории + integration-тесты](#t-20-1-3)
  - [Фаза 2 — RobotConfig](#t-20-2)
    - [task-2.1 · RobotConfig, LoadRobotConfig, mapper](#t-20-2-1)
    - [task-2.2 · Обновить yaml под RobotConfig](#t-20-2-2)
  - [Фаза 3 — Логирование с ротацией](#t-20-3)
    - [task-3.1 · Логгер zap+lumberjack](#t-20-3-1)
  - [Фаза 4 — Мониторинг /metrics](#t-20-4)
    - [task-4.1 · Эндпоинт /metrics + состояние](#t-20-4-1)
  - [Фаза 5 — События позиции/ордера](#t-20-5)
    - [task-5.1 · Хук событий в стратегии](#t-20-5-1)
    - [task-5.2 · RobotEventSink](#t-20-5-2)
  - [Фаза 6 — Восстановление позиций](#t-20-6)
    - [task-6.1 · RestorePosition](#t-20-6-1)
    - [task-6.2 · Восстановление при старте](#t-20-6-2)
  - [Фаза 7 — Оркестрация ЖЦ робота](#t-20-7)
    - [task-7.1 · Сервис робота и менеджер запусков](#t-20-7-1)
    - [task-7.2 · Связывание main.go и DI](#t-20-7-2)
- [t-19 execution-labels](#t-19)
  - [Фаза 1 — Миграции БД](#t-19-1)
    - [task-1.1 · Миграция execution_labels](#t-19-1-1)
    - [task-1.2 · Миграция execution_label_values](#t-19-1-2)
    - [task-1.3 · Миграция execution_label_bindings](#t-19-1-3)
  - [Фаза 2 — Go-сущности](#t-19-2)
    - [task-2.1 · Go-сущности для меток](#t-19-2-1)
  - [Фаза 3 — Store-методы](#t-19-3)
    - [task-3.1 · ExecutionLabelStore базовые](#t-19-3-1)
    - [task-3.2 · Интеграционные тесты task-3.1](#t-19-3-2)
    - [task-3.3 · Методы поиска](#t-19-3-3)
    - [task-3.4 · Интеграционные тесты поиска](#t-19-3-4)
  - [Фаза 4 — Парсинг и интеграция](#t-19-4)
    - [task-4.1 · Парсер idempotencyKey](#t-19-4-1)
    - [task-4.2 · Интеграционные тесты парсера](#t-19-4-2)
    - [task-4.3 · Интеграция в ExecutionStore](#t-19-4-3)
  - [Фаза 5 — Финальное тестирование](#t-19-5)
    - [task-5.1 · Финальные интеграционные тесты](#t-19-5-1)
- [t-16 save-deals](#t-16)
  - [Фаза 1 — Миграции БД](#t-16-1)
    - [task-1.1 · Миграция trading_system_executions](#t-16-1-1)
    - [task-1.2 · Миграция deals](#t-16-1-2)
  - [Фаза 2 — Сущности и репозитории](#t-16-2)
    - [task-2.1 · Сущность Execution + тесты](#t-16-2-1)
    - [task-2.2 · Сущность Deal + тесты](#t-16-2-2)
  - [Фаза 3 — Интеграция с DealFactory](#t-16-3)
    - [task-3.1 · WithExecutionID](#t-16-3-1)
    - [task-3.2 · Тест WithExecutionID](#t-16-3-2)
  - [Фаза 4 — Интеграция с торговыми системами](#t-16-4)
    - [task-4.1 · MomentumTS сохранение](#t-16-4-1)
    - [task-4.1-test · MomentumTS тест](#t-16-4-1-test)
    - [task-4.2 · DivFarmingTS сохранение](#t-16-4-2)
    - [task-4.2-test · DivFarmingTS тест](#t-16-4-2-test)
    - [task-4.3 · SimpleTS сохранение](#t-16-4-3)
    - [task-4.3-test · SimpleTS тест](#t-16-4-3-test)
    - [task-4.4 · FuturesSimpleTS сохранение](#t-16-4-4)
    - [task-4.4-test · FuturesSimpleTS тест](#t-16-4-4-test)
- [t-15 scenarios](#t-15)
  - [Фаза 1 — Конфиги ТС с тегами scenario](#t-15-1)
    - [task-1.1 · Теги scenario к DivFarmingConfig](#t-15-1-1)
    - [task-1.2 · Поля from/to в YAML](#t-15-1-2)
  - [Фаза 2 — Пакет scenario](#t-15-2)
    - [task-2.1 · config.go — парсинг](#t-15-2-1)
    - [task-2.2 · variator.go — генерация](#t-15-2-2)
    - [task-2.3 · combinator.go — комбинации](#t-15-2-3)
    - [task-2.4 · modifier.go — применение](#t-15-2-4)
  - [Фаза 3 — executor и точки входа](#t-15-3)
    - [task-3.1 · executor.go](#t-15-3-1)
    - [task-3.2 · cmd/app/scenario/main.go](#t-15-3-2)
    - [task-3.3 · Интеграционный тест](#t-15-3-3)

- [t-13 trading-system-reports](#t-13)
  - [Фаза 1 — Базовые структуры](#t-13-1)
    - [task-1.1 · Директория и структуры](#t-13-1-1)
  - [Фаза 2 — Базовые показатели](#t-13-2)
    - [task-2.1 · stats.go](#t-13-2-1)
    - [task-2.2 · Тесты базовых показателей](#t-13-2-2)
  - [Фаза 3 — Equity curve и advanced метрики](#t-13-3)
    - [task-3.1 · Расчёт equity curve](#t-13-3-1)
    - [task-3.2 · Тесты equity curve](#t-13-3-2)
    - [task-3.3 · Коэффициенты Шарпа/Сортино](#t-13-3-3)
    - [task-3.4 · Тесты Шарпа/Сортино](#t-13-3-4)
  - [Фаза 4 — Генератор CSV](#t-13-4)
    - [task-4.1 · Генерация CSV](#t-13-4-1)
    - [task-4.2 · Граничные случаи](#t-13-4-2)
    - [task-4.3 · Тесты генератора](#t-13-4-3)
  - [Фаза 5 — Доменный скилл](#t-13-5)
    - [task-5.1 · reports.md](#t-13-5-1)
- [t-12 price-loader-optimization](#t-12)
  - [Фаза 1 — Изменения в Provider](#t-12-1)
    - [task-1.1 · Поля в ProviderProgress](#t-12-1-1)
    - [task-1.2 · PriceCandleStore в MoexProvider](#t-12-1-2)
    - [task-1.3 · Пропуск дат + счётчик запросов](#t-12-1-3)
  - [Фаза 2 — Изменения в Loader](#t-12-2)
    - [task-2.1 · Поля в LoaderProgress](#t-12-2-1)
    - [task-2.2 · Provider→Loader](#t-12-2-2)
  - [Фаза 3 — Обновление консоли](#t-12-3)
    - [task-3.1 · TickerState (progress.go)](#t-12-3-1)
    - [task-3.2 · renderTickerLine()](#t-12-3-2)
    - [task-3.3 · ResultScreen](#t-12-3-3)
    - [task-3.4 · ResultScreen в Model](#t-12-3-4)
  - [Фаза 4 — Тестирование](#t-12-4)
    - [task-4.1 · Unit RequestCount](#t-12-4-1)
    - [task-4.2 · Интеграционные тесты пропуска дат](#t-12-4-2)
- [t-11 trading-system](#t-11)
  - [Фаза 1 — Store: доработка Momentum](#t-11-1)
    - [task-1.1 · Enum MomentumRatio](#t-11-1-1)
    - [task-1.2 · MomentumFilter](#t-11-1-2)
    - [task-1.3 · GetBy()](#t-11-1-3)
    - [task-1.4 · Интеграционный тест GetBy](#t-11-1-4)
    - [task-1.5 · Unit-тесты MomentumFilter](#t-11-1-5)
  - [Фаза 2 — TS: исправление ядра](#t-11-2)
    - [task-2.1 · RebalanceDays](#t-11-2-1)
    - [task-2.2 · MomentumTS — интерфейсы](#t-11-2-2)
    - [task-2.3 · DealFactory — PriceCandle](#t-11-2-3)
    - [task-2.4 · Unit-тесты getRebalanceDates](#t-11-2-4)
  - [Фаза 3 — SimpleTS и Factory](#t-11-3)
    - [task-3.1 · SimpleTS](#t-11-3-1)
    - [task-3.2 · Юнит-тесты SimpleTS](#t-11-3-2)
    - [task-3.3 · Factory.WithDeps()](#t-11-3-3)
    - [task-3.4 · Юнит-тесты Factory](#t-11-3-4)
  - [Фаза 4 — Конфигурация](#t-11-4)
    - [task-4.1 · config/trading_systems/](#t-11-4-1)
    - [task-4.2 · momentum.yaml](#t-11-4-2)
    - [task-4.3 · simple.yaml](#t-11-4-3)
    - [task-4.4 · trading_systems.yaml](#t-11-4-4)
  - [Фаза 5 — Консоль — экраны TS](#t-11-5)
    - [task-5.1 · Типы экранов](#t-11-5-1)
    - [task-5.2 · Пункт меню](#t-11-5-2)
    - [task-5.3 · Экран выбора ТС](#t-11-5-3)
    - [task-5.4 · Экран подтверждения](#t-11-5-4)
    - [task-5.5 · Экраны в Model](#t-11-5-5)
    - [task-5.6 · Factory в main.go](#t-11-5-6)
    - [task-5.7 · Интеграционные тесты](#t-11-5-7)

- [t-9 momentum](#t-9)
  - [Фаза 1 — Подготовка (через рефакторинг)](#t-9-1)
    - [task-1.1 · Миграция momentum](#t-9-1-1)
    - [task-1.2 · Сущность Momentum](#t-9-1-2)
    - [task-1.3 · Мок для тестов](#t-9-1-3)
  - [Фаза 2 — Интеграция с БД](#t-9-2)
    - [task-2.1 · MomentumStore](#t-9-2-1)
    - [task-2.2 · Интеграционные тесты](#t-9-2-2)
  - [Фаза 3 — Компонент расчёта (Core)](#t-9-3)
    - [task-3.1 · Конфигурация](#t-9-3-1)
    - [task-3.2 · Калькулятор](#t-9-3-2)
    - [task-3.3 · Юнит тесты калькулятора](#t-9-3-3)
    - [task-3.4 · Интерфейс калькулятора](#t-9-3-4)
    - [task-3.5 · Мок gomock](#t-9-3-5)
  - [Фаза 4 — Консольное приложение](#t-9-4)
    - [task-4.1 · Экран Momentum](#t-9-4-1)
    - [task-4.2 · Интеграция в меню](#t-9-4-2)
    - [task-4.3 · Точка входа](#t-9-4-3)
  - [Фаза 5 — Документация](#t-9-5)
    - [task-5.1 · Доменный скилл](#t-9-5-1)
    - [task-5.2 · Консольная документация](#t-9-5-2)
- [t-7 sma](#t-7)
  - [Фаза 1 — Инфраструктура](#t-7-1)
    - [task-1.1 · Миграция sma](#t-7-1-1)
    - [task-1.2 · Period + Sma](#t-7-1-2)
  - [Фаза 2 — SMAStore](#t-7-2)
    - [task-2.1 · SMAStore](#t-7-2-1)
  - [Фаза 3 — SMACalculator](#t-7-3)
    - [task-3.1 · Компонент расчёта SMA](#t-7-3-1)
  - [Фаза 4 — Интеграция в консоль](#t-7-4)
    - [task-4.1 · SMAScreen](#t-7-4-1)
    - [task-4.2 · menu и model](#t-7-4-2)
  - [Фаза 5 — Скилл и финальные тесты](#t-7-5)
    - [task-5.1 · Доменный скилл SMA](#t-7-5-1)
    - [task-5.2 · Финальная валидация](#t-7-5-2)
- [t-6 console-refactoring](#t-6)
  - [Фаза 1 — Точка входа matador](#t-6-1)
    - [task-1.1 · cmd/app/matador/main.go](#t-6-1-1)
  - [Фаза 2 — Command enum и ScreenMainMenu](#t-6-2)
    - [task-2.1 · Command enum](#t-6-2-1)
    - [task-2.2 · ScreenMainMenu](#t-6-2-2)
  - [Фаза 3 — Экран главного меню](#t-6-3)
    - [task-3.1 · price_loader/menu.go](#t-6-3-1)
  - [Фаза 4 — Интеграция меню в модель](#t-6-4)
    - [task-4.1 · Model.Update](#t-6-4-1)
    - [task-4.2 · Model.View](#t-6-4-2)
    - [task-4.3 · Обработка Escape](#t-6-4-3)
  - [Фаза 5 — Финальная проверка](#t-6-5)
    - [task-5.1 · Сборка и проверка](#t-6-5-1)
- [t-10 dividend-parser](#t-10)
  - [Фаза 1 — Инфраструктура](#t-10-1)
    - [task-1.1 · Миграция planned_dividends](#t-10-1-1)
    - [task-1.2 · dividends.yaml](#t-10-1-2)
    - [task-1.3 · Структура Dividend](#t-10-1-3)
  - [Фаза 2 — Store слой](#t-10-2)
    - [task-2.1 · Интерфейс DividendStore](#t-10-2-1)
    - [task-2.2 · Мок gomock](#t-10-2-2)
    - [task-2.3 · Реализация DividendStore](#t-10-2-3)
    - [task-2.4 · Интеграционные тесты Store](#t-10-2-4)
  - [Фаза 3 — Парсер и загрузчик](#t-10-3)
    - [task-3.1 · HTTP loader](#t-10-3-1)
    - [task-3.2 · HTML parser](#t-10-3-2)
    - [task-3.2.1 · Мок парсера](#t-10-3-2-1)
    - [task-3.3 · Orchestrator planner](#t-10-3-3)
  - [Фаза 4 — Консольное приложение](#t-10-4)
    - [task-4.1 · Пункт меню Дивиденды](#t-10-4-1)
    - [task-4.2 · Экран загрузки](#t-10-4-2)
- [t-4 calculate-trading-dates](#t-4)
  - [Фаза 1 — Миграция string_date](#t-4-1)
    - [task-1.1 · Миграция string_date](#t-4-1-1)
  - [Фаза 2 — TradingDates и GetTradingDates](#t-4-2)
    - [task-2.1 · GetTradingDates](#t-4-2-1)
    - [task-2.2 · Тесты GetTradingDates](#t-4-2-2)
  - [Фаза 3 — AddTradingDates](#t-4-3)
    - [task-3.1 · AddTradingDates](#t-4-3-1)
    - [task-3.2 · Тесты AddTradingDates](#t-4-3-2)
  - [Фаза 4 — Компонент Calculator](#t-4-4)
    - [task-4.1 · Структура Calculator](#t-4-4-1)
    - [task-4.2 · Юнит тесты Calculator](#t-4-4-2)
  - [Фаза 5 — Интеграционные тесты Calculator](#t-4-5)
    - [task-5.1 · Интеграционные тесты Calculate()](#t-4-5-1)
  - [Фаза 6 — Подключение к консоли](#t-4-6)
    - [task-6.1 · Флаг CLI](#t-4-6-1)
    - [task-6.2 · TradingDatesScreen](#t-4-6-2)
- [t-5 console-price-loader](#t-5)
  - [Фаза 1 — Инфраструктура](#t-5-1)
    - [task-1.1 · Зависимости BubbleTea](#t-5-1-1)
    - [task-1.2 · Точка входа price_loader](#t-5-1-2)
  - [Фаза 2 — UI: Модель и базовые экраны](#t-5-2)
    - [task-2.1 · Модель состояния](#t-5-2-1)
    - [task-2.2 · Экран выбора тикеров](#t-5-2-2)
    - [task-2.3 · Экран выбора дат](#t-5-2-3)
  - [Фаза 3 — Loader: бизнес-логика](#t-5-3)
    - [task-3.1 · Store: методы для loader](#t-5-3-1)
    - [task-3.2 · Loader: интерфейс и реализация](#t-5-3-2)
    - [task-3.3 · Параллельная загрузка](#t-5-3-3)
  - [Фаза 4 — UI: Прогресс и результат](#t-5-4)
    - [task-4.1 · Экран прогресса](#t-5-4-1)
    - [task-4.2 · Экран результата](#t-5-4-2)
    - [task-4.3 · Интеграция UI и Loader](#t-5-4-3)
  - [Фаза 5 — UI: Экран подтверждения](#t-5-5)
    - [task-5.1 · Экран подтверждения](#t-5-5-1)



---

<a id="rename-stratlab"></a>
## Переименование микросервиса в Stratlab

- Путь Go-модуля и внутренние импорты переведены на `github.com/victor-diditskiy/stratlab`. Обновлены ссылки Swagger и настройки IDE.
- Основная БД по умолчанию называется `stratlab`, тестовая — `stratlab_test`. Цели Makefile для тестовой БД используют стандартные настройки роли PostgreSQL.

<a id="finam-remove-legacy-export-commands"></a>
## Finam — удаление устаревших команд экспорта

Удалены четыре команды `cmd/finam/export_*` для выгрузки и обработки файлов. Проверка кодов `check_shares_for_finam_code` сохранена.

<a id="remove-trading-robot"></a>
## Удаление торгового робота из share_analyzer

Удалены запуск робота, его DI, конфигурации, сравнения live-стратегий и мониторинг. Сохранены офлайн-бэктесты, загрузка цен, API, Matador и история миграций. Целевая сборка и выбранные тесты проходят. Полная сборка блокируется ошибками типов в feature_importance, целевой lint содержит прежние замечания.

Удалены оставшиеся шины событий, realtime-провайдер свечей и хранилища торгового робота вместе с их тестами. SQL-миграции сохранены. Тесты действующего справочника инструментов перенесены в пакет `store`.

<a id="finam-daily-price-duplicate"></a>
## Finam — устранение дубликата ConvertData

Удалена историческая копия конвертера. Команды экспорта используют реализацию из daily_prices.go и собираются.

<a id="pending-20261213-23"></a>
## [docs] Синхронизировать каталог вариантов и реестр накопленных задач

Сохранены общая документация вариантов T-91/T-92/T-93/T-95 и согласованный реестр backlog. Исторические результаты проверок не переобозначены как текущий PASS.

<a id="pending-20261213-22"></a>
## [finam] Сохранить исторический конвертер дневных цен

По поручению сохранить весь WIP включён исторический data_converter.go. Его ConvertData дублирует функцию tracked daily_prices.go: полный build/lint имеет известный конфликт. Конфликт не скрыт переименованием или отключением проверок.

<a id="pending-20261213-21"></a>
## [trading_system] Ограничить операции FilteredTrendV1 временем 15:00

Зафиксирована текущая экспериментальная фильтрация входа/выхода по времени 15:00 в Location свечи; отдельная приёмка торгового поведения не выполнена.

<a id="pending-20261213-20"></a>
## [infra] Использовать текущего пользователя PostgreSQL в make migrate

Из команд migrate-up/migrate-down удалён фиксированный user. Миграции при поставке не запускались.

<a id="pending-20261213-19"></a>
## [config] Обновить параметры исследовательских прогонов

Сохранены текущие периоды, параметры MA, allocation, флаги сохранения и ID исходных прогонов MultiStrategy. Коммит конфигурации не запускает бектесты.

<a id="pending-20261213-18"></a>
## [cmd] Изменить подробный вывод сделок бектестов

Сохранены пользовательские изменения подробного вывода и скрытия таблиц сделок. Изменения CLI не объявляются проверкой торговых результатов.

<a id="pending-20261213-17"></a>
## [frontend] Согласовать версии инструментов разработки

Обновлены версии Vite/Vitest и ESLint-зависимостей, сохранён соответствующий lockfile. Актуальный npm run lint не запускается из-за несовместимого импорта eslint/config; работоспособность lint не подтверждена.

<a id="pending-20261213-16"></a>
## [trading_system] Использовать сохранённые сделки MultiStrategy до повторного бектеста

При наличии сделок используется FindBy execution_id; пустая выборка запускает вложенную ТС. Ошибка чтения не подменяется пустым результатом. Предварительный прогрев кэша удалён. Исторический порядок обновления капитала не исправлялся.

<a id="pending-20261213-15"></a>
## [trading_system] Распределять бюджет MultiStrategy между исходными прогонами

Бюджет сделки = capital × allocation_per_position / число execution_ids. Диапазон кэша берётся из конфигурации.

<a id="pending-20261213-14"></a>
## [cmd][t-94. simple-trend-report-context] Формировать контекст метрик несохраняющего прогона

Сохранена соответствующая логическая группа накопленных изменений. Актуальные проверки всего среза содержат ошибки; исторический PASS не означает PASS текущей поставки.

<a id="pending-20261213-13"></a>
## [trading_system] Добавить side_hold относительно контрольной MA

Сохранена текущая интеграция side_hold. Тесты filters проходят, но тесты ma_reversal с ma_hold на текущем срезе падают: передаётся одна контрольная MA вместо исторического ряда. Это известное ограничение поставленного среза, не PASS.

<a id="pending-20261213-12"></a>
## [trading_system][t-95. ma-reversal-open-filter] Добавить фильтр открытия ma_hold

Добавлены независимая MA фильтра, окно предыдущих минут и совместимость identity при отключении фильтра.

<a id="pending-20261213-11"></a>
## [trading_system][t-93. futures-simple-readable-variants] Разделить состояние и обработку вариантов FuturesSimple

ma_reversal разделён на методы run/schedule/open/close; уточнены адаптер Classic и сценарная проверка неизменности исходного конфига.

<a id="pending-20261213-10"></a>
## [trading_system][t-92. futures-simple-reverse-classic] Добавить реверс по противоположному сигналу MA

reverse_classic/1 удерживает исходный вход до противоположного сигнала. Времена открытия/закрытия исключены из его нормализованной identity.

<a id="pending-20261213-9"></a>
## [trading_system][t-91. futures-simple-ma-traversal] Добавить самостоятельный last_day_reverse

Добавлен last_day_reverse/1; прежние ma_reversal и тесты перенесены в отдельные файлы. Registry и конфиг расширены только для этого варианта.

<a id="pending-20261213-8"></a>
## [test] Покрыть EMA табличными сценариями и экспоненциальными весами

Сохранена соответствующая логическая группа накопленных изменений. Актуальные проверки всего среза содержат ошибки; исторический PASS не означает PASS текущей поставки.

<a id="pending-20261213-7"></a>
## [test] Покрыть SMA табличными сценариями для разных окон

Сохранена соответствующая логическая группа накопленных изменений. Актуальные проверки всего среза содержат ошибки; исторический PASS не означает PASS текущей поставки.

<a id="pending-20261213-6"></a>
## [trading_system] Исправить инициализацию EMA и сохранить расчёт SMA

EMA инициализируется SMA первых N цен. Добавлены проверки прогрева, последовательностей и отказов без изменения состояния. Пакет indicators проходит актуальные тесты.

<a id="sl-85-cache-order-cli-config"></a>
## [sl-85] Исправить порядок минут и добавить CLI -config

- Календарный cache FuturesSimple явно запрашивает datetime ASC вместо default DESC store;
  устранён invalid minute order/ticker для CRH6. Дубликаты по-прежнему отвергаются.
- CLI поддерживает -config с прежним default; проверяет файл до БД и применяет к TS до создания cache.
- 75 targeted race test/subtest записей PASS. Самостоятельный бинарный прогон на синтетической
  *_test БД с EMA750, обоими saving=false и read-only дал ожидаемую сделку без persistence tables.
- Три прежних lint-замечания cache/gluer остаются в принятом исключении; CLI без замечаний.

<a id="pending-20261213-4"></a>
## [docs][t-62. instrument-risk-specification][phase-1][checkpoint] Зафиксировать результаты исправлений миграций

Сохранена соответствующая логическая группа накопленных изменений. Актуальные проверки всего среза содержат ошибки; исторический PASS не означает PASS текущей поставки.

<a id="t-62-cny-seed-repair"></a>
## [t-62] Исправить CNY seed и восстановить отсутствующие строки

- Добавлена ; после INSERT в 20251108205057: goose 3.10 больше не отбрасывает 20 CNY-контрактов.
- Отдельный SQL вне миграций добавляет 20 отсутствующих записей с database/absence/completeness guards;
  по прямому поручению пользователя исполнен в shares_analyzer одним commit транзакции, без Goose.
- Read-only проверка подтвердила CNY=20, futures=160; price_step=0.001, step_price=1.
- Четыре Python regression tests и проверка фактическим Goose parser — PASS; Go-код не менялся.

<a id="t-62-migration-stable-key"></a>
## [t-62] Переносимый ключ миграции step_price

- Перенесено исправление Robotarium dfa0d90: все 160 UPDATE выбирают контракт по
  trade_code + last_day_of_appeal + supertype, сохраняя проверку прежнего NULL/1 и ровно одной строки.
- Генератор воспроизводит SQL без WHERE id; сохранены сортировка и manifest исходного среза.
- Тесты проверяют другие id, занятый посторонней строкой старый id, resume/repeat и identity guards.
  Четыре generator tests и семь DB test/subtest записей с race — PASS; lint instruments — 0 issues.
- На рабочей БД миграция не запускалась; проверка выполнена на отдельном временном PostgreSQL.

<a id="pending-20261213-1"></a>
## [infra] Разрешить порученные штатные cmd с сохранением результатов в БД

Прямой диагностический SQL остаётся read-only. Порученные штатные cmd могут выполнять необходимые записи; запреты миграций и тестов на рабочей БД сохраняются.

<a id="t-90-summary"></a>
## [t-90] Метрики прогона в консоли

После итога сделок Simple/Classic построчно выводятся общая/годовая доходность,
avg_profit_percent, max_drawdown_percent, период просадки в днях и recovery_factor.
Используется сохранённый general report или общий calculator без записи; NULL выводится как н/д.
Целевые тесты с race и сборка PASS; 193 прежних lint diagnostics, новых нет.

<a id="t-89-packages"></a>
## [t-89] Пакеты фьючерсных бэктестов

Реализации и тесты Simple/Classic перенесены в backtests/futures/simple и universal_classic;
общий исполнитель сделки выделен в private internal/execution. Обновлены DI, CLI и consumers.
100 tests/subtests с race и сборка PASS; 249 прежних lint-замечаний, новых нет.
Общий lint блокируют прежние typecheck; исключение для T-89 принято 2026-11-15.

<a id="frontend-public-npm-registry"></a>
## [frontend] Публичный npm registry

- Убраны закреплённые URL Artifactory из package-lock.json; версии и integrity сохранены.
- Registry проекта явно задан в frontend/.npmrc как https://registry.npmjs.org/.
- Проверка: npm ci --ignore-scripts в чистом временном каталоге, PASS; обращений к Artifactory нет.

<a id="sl-86"></a>
## [sl-86] Matador — загрузка по instrument_type

Новый способ выбора группы внутри текущего supertype перед существующей загрузкой цен.
Постановка и evidence: [SL-86](spec/sl-86.%20matador-instrument-type-loading/status.md).

<a id="sl-86-1"></a>
### Фаза 1 — Выбор группы и загрузка

<a id="sl-86-1-1"></a>
#### task-1.1 · SQL reader

- Отдельные проекции типов и тикеров с точными фильтрами и обработкой NULL, без изменения FindBy.
- Реальный SQL-сценарий на изолированной тестовой БД (AC-EDGE-005).

<a id="sl-86-1-2"></a>
#### task-1.2 · TUI и DI

- Новый пункт загрузки цен, фоновое чтение, повтор/возврат, сброс выбора и отбрасывание поздних ответов.
- Выбранная группа и supertype на подтверждении; прежний loader, даты, прогресс и результаты.
- Component/race-проверки всех трёх supertype, навигации, отказов и реального confirm/loader.

<a id="matador-security-type-duplicate"></a>
## [console] Устранить дублирование SecurityTypeScreen

- Единственная реализация экрана находится в security_type_screen.go; дублирующий fallback
  security_type.go удалён. Сохранены локальная реализация выбора типа, сброс старого выбора
  и переход к датам после загрузки списка фьючерсов.
- Проверена сборка Matador без запуска приложения и подключения к БД.
  Полный lint двух пакетов сохраняет 22 прежних замечания; новых нет.
<a id="sl-88-variants"></a>
## [sl-88] Переключаемые реализации FuturesSimple

Добавлены ma_reversal/1 и daily_window/1 с общим исполнением сделок, изолированными
политиками/диапазонами cache и выбором в CLI/scenario. Старые конфиги v2 сохраняют MA-поведение;
пара варианта и полные расчётные параметры сохраняются в identity/parameters без изменения истории.
Дневной адаптер использует общую логику Classic и явно отказывает на неполном TP/SL-окне.
262 tests/subtests с race, изолированный publisher и оба CLI smoke PASS;
полный lint FAIL на 326 прежних замечаниях, новых нет. Исключение принято 2026-11-13, задача завершена.
Каталог: docs/trading_system/futures-simple-variants.md; задача spec/sl-88. futures-simple-logic-variants.

<a id="sl-87-proposal"></a>
## [sl-87] Композиция правил FuturesSimple — постановка

Сохранена [перспективная задача](spec/backlog/sl-87.%20futures-simple-rule-composition/proposal.md):
именованные варианты из правил сигнала, расписания, позиции и rollover. Приоритет P3 предложен;
предпосылка — выбранная сейчас миграция на самостоятельные реализации логики.
Реализация не начата, поведение торговой системы этим коммитом не меняется.

<a id="infra-go-sandbox-cache"></a>
## [infra] Запуск Go-проверок в sandbox

- В AGENTS.md закреплены доступные временные GOCACHE/GOLANGCI_LINT_CACHE и команды
  go test/golangci-lint. Пояснены ошибки записи стандартных кэшей и отдельные ограничения зависимостей/сети.


<a id="sl-85"></a>
## [sl-85] FuturesSimple — минутная скользящая и суточный реверс

Offline-каркас FuturesSimple заменён стратегией по SMA/EMA минутных Close.
Период и независимые времена входа/выхода задаются конфигом; значения образца — ema/750/900/900 МСК.
Постановка и итог: [spec/sl-85. futures-simple-ema-reversal](spec/sl-85.%20futures-simple-ema-reversal/task.md).

<a id="sl-85-1"></a>
### Фаза 1 — Реализация и подключение

<a id="sl-85-1-1"></a>
#### task-1.1 · потоковая скользящая
- Добавлены SMA/EMA с полным прогревом и числовыми oracle; прежняя CalculateSMA сохранена.

<a id="sl-85-1-2"></a>
#### task-1.2 · минутный цикл и календарный rollover
- Реализованы удержание/реверс, sizing по обновлённому капиталу и возврат закрытых сделок через DealFactory.
- Отдельная календарная склейка переводит контракт в 00:00 МСК за день до LastDayOfAppeal,
  сбрасывает прогрев и не смешивает цены контрактов; стандартная склейка других ТС сохранена.
- Конфиг v2 валидируется до identity lookup; Clone изолирует изменяемое состояние.

<a id="sl-85-1-3"></a>
#### task-1.3 · standalone/scenario и конфиги
- Обновлены YAML, параметры средней/времён и ключ идемпотентности;
  scenario применяет даты до ApplyConfig и использует изолированный futures cache.
- Целевые проверки пяти пакетов с race: PASS, 69 test/subtest записей, без SKIP.
  Прежний полный lint FAIL (173 замечания, новых нет) принят пользователем для SL-85;
  общая регрессия сохраняет baseline FAIL/SKIP. Подробности — в final-verification.md задачи.



<a id="infra-gopls-process"></a>
## [infra] Использование MCP gopls

- В AGENTS и core/code-style закреплены проверка workspace конкретного checkout,
  семантический анализ связей, переименование и актуальная диагностика Go-кода.
- Определены ограничения анализа вложенных модулей, evidence и fallback при недоступности MCP;
  обязательные тесты и golangci-lint сохраняются. Runtime-код и docs pin не изменены.

<a id="infra-golangci-lint-config"></a>
## [infra] Конфигурация golangci-lint v2

- Добавлен автоматически обнаруживаемый `.golangci.yml`: 14 проверок корректности,
  ресурсов, SQL/HTTP, ошибок и тестов; обязательное объяснение адресных `nolint`.
- Включены анализ тестов, readonly dependencies, timeout 5m и полный вывод замечаний.
  Generated-код исключается по стандартному маркеру; общих подавлений и автоисправлений нет.
- `config verify` — PASS; автоматическое обнаружение `.golangci.yml` подтверждено.
- Первый полный прогон: typecheck FAIL — повторное объявление ConvertData в daily_prices, включая существующий untracked data_converter.go; остальные проверки полного проекта не подтверждены.

<a id="infra-golangci-lint-agents"></a>
## [infra] Обязательный golangci-lint для агентов

- В AGENTS закреплены запуск на затронутых Go-пакетах, расширение области для общих изменений,
  отчёт команды/результата и запрет считать незавершённую проверку успешной.
- Описана отдельная настройка пользовательского разрешения Codex для `golangci-lint run`;
  конфигурация разрешений и CI этой правкой не изменяются.

<a id="pending-work-delivery-20261104"></a>
## Поставка накопленных изменений — 2026-11-04

- **T-41, постановка и checkpoint:** сохранены требования, критерии, ограничения, независимое review, план revision 1 и история исполнения. Задача остаётся `IN_PROGRESS`; полная приёмка не заявлена.
- **T-41, phase-1/task-1.1, промежуточная реализация:** добавлены selective fork Finam gRPC, one-attempt managed streams, auth manager и адаптеры потоков; обновлены импорты и зависимости. Автоповтор `PlaceOrder` после `Unauthenticated` убран. Transport/client-view boundary и последующие фазы остаются незавершёнными.
- **Инфраструктура:** `spec/go.mod` исключает архивные исходники спецификаций из корневой Go-сборки.
- **Momentum:** выборка данных расширена до `date + 24h`; конфиг запуска задаёт период 2026-08-06 — 2026-10-14 и отключает сохранение executions.
- **Swagger UI:** сохранена локальная YAML-спецификация во вложенном репозитории и обновлена его ссылка в основном checkout.
- Проверки при поставке: целевые тесты Finam client, account stream, price provider, order management/stream и Momentum — PASS; тесты вложенного fork — PASS; race-проверки AuthManager и fork — PASS; целевой `go vet` — PASS; DI — compile-only PASS. Полная приёмка T-41 и DB-интеграционные проверки не подтверждались этой поставкой.

<a id="futures-simple-skeleton-20261103"></a>
## [trading_system] Каркас FuturesSimple

- Добавлена отдельная ТС `FuturesSimple` на основе `FuturesUniversalClassic`; `Execute` пока возвращает `nil, "", nil`.
- Подключены собственный конфиг с независимым клонированием, DI, фабрика, метрики, сценарий и точка запуска `cmd/app/trading_system/futures/futures_simple/main.go`.
- Целевые тесты проверяют пустой результат, клонирование и применение параметров сценария; сборка обеих ТС и команд запуска проходит.

<a id="futures-universal-classic-rename-20261103"></a>
## [trading_system] Переименование FuturesUniversalClassic

- Переименована ТС `FuturesSimple` в `FuturesUniversalClassic`: типы, конфигурация, DI, сценарии и связанные потребители.
- Точка запуска перенесена в `cmd/app/trading_system/futures/futures_universal_classic/main.go`; YAML-файлы используют префикс `futures_universal_classic`.
- Торговая логика сохранена; исторические записи БД не мигрируются.

<a id="trading-robot-signal-time-gates-20261013"></a>
## [trading_robot] обрабатывать запоздавшие сигналы по времени

- Условия открытия и закрытия `FuturesUniversalClassic` срабатывают начиная с настроенного времени (`>=`); задержка сигнала свыше пяти минут фиксируется на уровне `Error` без эскалации ошибки стратегии.

<a id="t-62"></a>
## [t-62] instrument-risk-specification

Типизированные identity инструмента и broker quantity units, nullable `step_price` и provider
для локально поддержанных акций/фьючерсов. [Приёмка](spec/backlog/t-62.%20instrument-risk-specification/final-verification.md): ГОТОВО К ПРИЁМКЕ; код включён в master.

<a id="t-62-1"></a>
### Фаза 1 — Источники, хранение и контракт

<a id="t-62-1-1"></a>
#### task-1.1 · закрепить источники и профили

- Зафиксированы source mappings, synthetic fixtures и manifest 160 фьючерсных контрактов.

<a id="t-62-1-2"></a>
#### task-1.2 · добавить step_price и миграцию

- Добавлены nullable NUMERIC, точное чтение и возобновляемое заполнение отдельными транзакциями.

<a id="t-62-1-3"></a>
#### task-1.3 · добавить типизированный контракт и TTL

- Добавлены immutable snapshot, purpose-specific validation и конфигурация TTL с default 1h.

<a id="t-62-2"></a>
### Фаза 2 — Provider и автономная сборка

<a id="t-62-2-1"></a>
#### task-2.1 · реализовать provider

- Добавлены source freshness, identity/class guards и lifecycle/cancellation tests.

<a id="t-62-2-2"></a>
#### task-2.2 · подключить provider в DI

- Provider доступен без risk-manager; сохранены отдельные обязанности valuation/admission T-72/T-36 и net reconciliation T-73.
- Повторная проверка: migration/provider race tests, report fixtures, `make lint` и `go build ./internal/...` — PASS.

<a id="infra-spec-worktree-sync"></a>
## [infra] spec-worktree-sync

- Автоматическая входящая синхронизация незакоммиченного spec основного checkout и возврат
  собственных изменений без коммита/index mutations; сохранение параллельных правок и baseline.
- Помощник снимков сохраняет доступный spec вне repository и обнаруживает изменение среза.

<a id="infra-explain-findings"></a>
## [infra] explain-findings

- Добавлен скилл объяснения проблем: семь пунктов, последствия, простейшее и два полноценных
  решения с плюсами, минусами, рисками и рекомендацией.
- AGENTS.md требует автоматического применения; повторные обновления не дублируют полный разбор.
  Скилл не добавляет согласований и не расширяет разрешённую область работы.

<a id="infra-refactor-task-spec"></a>
## [infra] refactor-task-spec

- Добавлен скилл для перестройки спецификации задачи после изменения методологии и доменных контрактов: проверка владельцев, границ обязанностей, handoff и evidence.

<a id="infra-codex-config"></a>
## [infra] настройки Codex репозитория

- Добавлена repo-level конфигурация Codex с отключёнными плагинами.

<a id="t-53"></a>
## [t-53] commission-external-trades

Raw trade inbox до attribution, точные price/quantity/presence, late resolver и quarantine.
[Приёмка](spec/backlog/t-53.%20commission-external-trades/final-verification.md): 22 REQ / 18 AC / 12 CON.
Финансы B–C — T-77; crash-safe apply — T-79.

<a id="t-53-1"></a>
### Фаза 1

<a id="t-53-1-1"></a>
#### task-1.1 · сохранить точные raw facts и source observations

- Реализация и регрессионные проверки принятого scope.

<a id="t-53-1-2"></a>
#### task-1.2 · добавить disposition audit и возраст quarantine

- Реализация и регрессионные проверки принятого scope.

<a id="t-53-2"></a>
### Фаза 2

<a id="t-53-2-1"></a>
#### task-2.1 · сохранить broker envelope до attribution и изолировать ошибки intake

- Реализация и регрессионные проверки принятого scope.

<a id="t-53-2-2"></a>
#### task-2.2 · зафиксировать provenance до очереди и реестр source passes

- Реализация и регрессионные проверки принятого scope.

<a id="t-53-3"></a>
### Фаза 3

<a id="t-53-3-1"></a>
#### task-3.1 · ввести attribution status и атомарные переходы

- Реализация и регрессионные проверки принятого scope.

<a id="t-53-3-2"></a>
#### task-3.2 · защитить apply и разрешать позднее evidence с CAS

- Реализация и регрессионные проверки принятого scope.

<a id="t-53-3-3"></a>
#### task-3.3 · валидировать external disposition и replay принятого решения

- Реализация и регрессионные проверки принятого scope.

<a id="t-53-4"></a>
### Фаза 4

<a id="t-53-4-1"></a>
#### task-4.1 · наблюдать quarantine overdue и partial apply outcomes

- Реализация и регрессионные проверки принятого scope.

<a id="t-53-4-2"></a>
#### task-4.2 · подключить raw intake resolver и recovery к процессу

- Реализация и регрессионные проверки принятого scope.

Сопутствующая проверка: восстановлены Deal.ReportOrdinal и nullable report fixtures; тесты
изолированы в общей тестовой БД, исправлен формат quantity в recovery, описана фиксация
provenance до async queue. Race-прогоны и go vet: EXEC-026…028 PASS.

<a id="t-80"></a>
## [t-80] system-contracts — ранний процесс

Добавлены [карта доменов и методика контрактов](spec/contracts/README.md).
Это ранняя поставка процесса; доменные REQ/AC/CON ещё не перенесены, задача продолжается.
Runtime не изменён; прежние нормативные владельцы сохраняются до явной передачи.

<a id="t-80-1"></a>
### Фаза 1 — Общая модель
<a id="t-80-1-2"></a>
#### task-1.2 · Методика и карта доменов
- Описаны 18 доменов и common, отбор обязательств/ограничений/деталей, версии и двунаправленное покрытие.
- Сохранён переходный режим с task-local источниками при отсутствии/частичности контрактов.

<a id="t-80-2"></a>
### Фаза 2 — Применение процесса
<a id="t-80-2-1"></a>
#### task-2.1 · Входы процесса
- Методика применяется в full/short, этапах 00–07, прямом review, skill-builder, skills и memory.
- Сохраняемые AC/CON учитываются по ссылкам; актуальность проверяется перед итогом/поставкой.
- Согласования, независимость 03 и ограничения доступа сохранены; общий процесс не требует полного
  переноса домена для небольшой задачи. process_release_id: `t80-process-20261009-01`.

<a id="t-65"></a>
## [t-65] close-order-stream-race

Линеаризовать persistent и in-memory эффекты позиции при гонках execution result, broker order/trade stream и recovery.
Итоговая сверка: [spec/t-65. close-order-stream-race](spec/t-65.%20close-order-stream-race/); 58/58 AC PASS.

<a id="t-65-1"></a>
### Фаза 1 — Persistence и transaction boundary
<a id="t-65-1-1"></a>
#### task-1.1 · Сериализованный store core
- Добавить scoped row locks, evidence-aware committed transition и borrowed transaction contracts (AC-DATA, AC-CONC).
<a id="t-65-1-2"></a>
#### task-1.2 · Runtime committed API и guards
- Сделать committed transition обязательным в runtime и отвергать ambient transactions до side effects (AC-COMP, AC-DATA).

<a id="t-65-2"></a>
### Фаза 2 — Ordering result/order/trade/recovery
<a id="t-65-2-1"></a>
#### task-2.1 · Result и order stream
- Сериализовать применение result/order evidence по position и сохранять terminal outcome (AC-CONC, AC-ERR).
<a id="t-65-2-2"></a>
#### task-2.2 · Trade retry без position lock
- Освобождать lock на cancellable backoff и перечитывать позицию перед следующей trade attempt (AC-CONC, AC-COMP).
<a id="t-65-2-3"></a>
#### task-2.3 · Recovery revalidation
- Повторно валидировать recovery snapshots под общей сериализацией; ограничить pending cleanup точным owner (AC-REC, AC-LIFE).

<a id="t-65-3"></a>
### Фаза 3 — Совместимость и документация
<a id="t-65-3-1"></a>
#### task-3.1 · Compatibility и telemetry contracts
- Зафиксировать baseline/scoped identity и ограниченные labels метрик (AC-COMP, AC-OBS).
<a id="t-65-3-2"></a>
#### task-3.2 · Position ordering docs
- Описать state/evidence, transaction ownership, lock boundaries и residual owners.
<a id="t-65-final"></a>
### Итоговая проверка
- Финальная проверка 06 подтверждает все 58 AC; findings и обязательные SKIP отсутствуют.

<a id="t-67"></a>
## [t-67] report-metrics-correctness

Согласовать единицы, формулы, nullability и происхождение отчётных метрик TradingSystem от writer до UI.
Требования, реализация и итоговые evidence: [spec/t-67. report-metrics-correctness](spec/t-67.%20report-metrics-correctness/).

<a id="t-67-1"></a>
### Фаза 1 — Context, configs и schema

<a id="t-67-1-1"></a>
#### task-1.1 · Nullable context и provenance
- Добавить типизированный metrics context, provenance и nullable scalar contract для execution/report (AC-DATA-001, AC-OBS-001).

<a id="t-67-1-2"></a>
#### task-1.2 · Metric config validation
- Проверять явные rate/capital параметры всех execution configs и готовить result identity до cache/TS (AC-CONF-001…003).

<a id="t-67-1-3"></a>
#### task-1.3 · Schema migrations
- Добавить обратимые при отсутствии irreversible writes migrations для context, nullable report fields, ordinals и canonical views (AC-DATA-005/006).

<a id="t-67-1-4"></a>
#### task-1.4 · Result identity
- Сохранять fingerprint полного effective context и разрешать конфликтующие/повторные публикации по identity (AC-DATA-002/007, AC-CONC-001/002).

<a id="t-67-2"></a>
### Фаза 2 — Формулы метрик

<a id="t-67-2-1"></a>
#### task-2.1 · Risk и drawdown
- Рассчитывать canonical daily returns, annualized ratios, equity и независимые денежные/относительные drawdown (AC-HAPPY-002…005).

<a id="t-67-2-2"></a>
#### task-2.2 · Deal metrics
- Добавить payoff, break-even, календарные bars и воспроизводимое упорядочивание deal series (AC-HAPPY-006…009).

<a id="t-67-3"></a>
### Фаза 3 — Publication и persistence

<a id="t-67-3-1"></a>
#### task-3.1 · Общий publisher
- Публиковать execution, deals, general и capital reports атомарно из общего validated context; проверены rollback и replay (AC-ERR, AC-REC, AC-TIME).

<a id="t-67-3-2"></a>
#### task-3.2 · Nullable store mapping
- Сохранять NULL/zero, provenance, ordinals и точность в store и read projections (AC-DATA, AC-OBS).

<a id="t-67-3-3"></a>
#### task-3.3 · Legacy normalizer
- Выполнять bounded, evidence-based normalization с continuation/restart; неизвестные значения остаются NULL с причиной (AC-DATA-003/004, AC-REC-002).

<a id="t-67-4"></a>
### Фаза 4 — API и CSV

<a id="t-67-4-1"></a>
#### task-4.1 · Canonical API contract
- Выдавать nullable canonical values, version/context/provenance и совместимые aliases на report/execution surfaces (AC-COMP-001/004).

<a id="t-67-4-2"></a>
#### task-4.2 · Filtering и distributions
- Исключать unknown из числовых фильтров и распределений; свести payoff alias к одной canonical колонке (AC-COMP-003/004).

<a id="t-67-4-3"></a>
#### task-4.3 · CSV formatting
- Выполнять percent conversion один раз на display boundary и показывать unavailable значения как `N/A` (AC-COMP-005).

<a id="t-67-5"></a>
### Фаза 5 — Frontend

<a id="t-67-5-1"></a>
#### task-5.1 · Metric adapter
- Восстановить report modules и добавить presence-aware normalization/formatting с сохранением NULL и zero (AC-COMP-001/002/006).

<a id="t-67-5-2"></a>
#### task-5.2 · Consumers
- Перевести execution, report и analytics consumers на canonical nullable metrics и единый presentation contract (AC-COMP-002/003/006).

<a id="t-67-5-3"></a>
#### task-5.3 · Frontend contract regression
- Проверить реальные hooks, normalizers и report/execution components на synthetic API responses (AC-HAPPY-001, AC-COMP-001…006).

<a id="t-67-6"></a>
### Фаза 6 — Docs и итоговая проверка

<a id="t-67-6-1"></a>
#### task-6.1 · Contract и rollout docs
- Опубликовать field/unit contract, examples, rollout/restart/rollback runbook и синхронизировать domain knowledge (AC-DOC-001/002).

<a id="t-67-6-2"></a>
#### task-6.2 · Cross-surface verification
- Пройти shared fixture через publisher, disposable store, API и frontend; 15 frontend suites/146 tests, API/report/store checks и build прошли.
- Итоговый отчёт: [финальная проверка](spec/t-67.%20report-metrics-correctness/final-verification.md); COR-002/FIX-010 закрыты.

<a id="t-70"></a>
## [t-70] position-recovery-log-noise

Снизить шум повторных recovery WARN без изменения торгового поведения.
Спецификация и результаты: [t-70](spec/t-70.%20position-recovery-log-noise/final-verification.md).

<a id="t-70-1"></a>
### Фаза 1 — Дедупликация recovery WARN

<a id="t-70-1-1"></a>
#### task-1.1 · Эпизоды WARN и точный fill

- Хранить последнее неоднозначное состояние позиции в `bookSegment`; повторно выдавать WARN при изменении IDs, статусов, точного нормализованного fill или close resolution.
- Сохранять эпизод при смене run и ошибках recovery; сбрасывать после успешного выхода или подтверждённого отсутствия позиции. `ExecId` остаётся диагностическим значением.
- Проверить count/поля логов, дробную точность, ошибки persistence, restart и неизменность held/status/close/gate; offline-тесты с race и `go vet` пройдены. DB E2E не запускался по существу (SKIP).

<a id="build-source-packages-20261007"></a>
## Сборка: восстановить отсутствующие source packages

- Восстановить компиляцию пакетов ежедневных цен и Matador, исправить вызов сохранения feature importance после изменения API; добавить точечные `.gitignore` исключения для source directories.

<a id="t-69"></a>
## [t-69] durable-placement-attempts

- Уточнить acceptance, constraints, verification и интеграционный контракт targeted placement resolution с t-50; durable attempt evidence сохраняет отдельную identity и не выводится из bulk catch-up. Артефакты находятся в `spec/backlog/t-69. durable-placement-attempts/`.

<a id="t-41-runtime-contract"></a>
## [t-41] price-stream-staleness-closing — runtime contract

- Уточнить AC-REC-011 для production generation publisher, handle-bound identity, catch-up triggers и fail-closed readiness. Требования и интеграционные артефакты добавлены в `spec/t-41. price-stream-staleness-closing/`; runtime реализация остаётся отдельной работой t-41.

<a id="t-50"></a>
## [t-50] net-position-reconciliation

Добавить process-level AccountState read и единый account catch-up для Order/Trade через существующие application paths. Спецификация и evidence находятся в `spec/t-50. net-position-reconciliation/`; production lifecycle identity остаётся у t-41, targeted attempt resolution — у t-69.

<a id="t-50-1"></a>
### Фаза 1 — AccountState и coordinator

<a id="t-50-1-1"></a>
#### task-1.1 · Account apply ack и typed read
- Добавить metadata envelope для Account frames, reducer apply acknowledgement и typed state read.

<a id="t-50-1-2"></a>
#### task-1.2 · Catch-up coordinator
- Добавить process-level coordinator с singleflight, generation fencing, cancellation и bounded retry.

<a id="t-50-2"></a>
### Фаза 2 — Source/application wiring

<a id="t-50-2-1"></a>
#### task-2.1 · Интеграция catch-up
- Направлять recovered Order/Trade facts через существующие application paths; описать интеграционные границы для t-41 и t-69 в их spec artifacts.

<a id="t-50-2-2"></a>
#### task-2.2 · Trade coverage по заявкам
- Проверять сумму Trade.size отдельно по каждой известной заявке удерживаемых позиций относительно фактического filled quantity с допуском t-34; planned position.size не заменяет фактический fill.
- При отсутствии атрибуции или расхождении объёмов оставлять Trade source incomplete; readiness дополнительно требует live Account apply ack текущей generation identity.
- В COR-002 исправлены устаревшие требования и evidence, удалён тест, не проверявший production targeted resolver boundary.
- В COR-003 соблюдён t-74 OrderID/OrderIdentityID-only contract: ExecID не используется для Trade coverage; GetOrders snapshot валидируется целиком до первого применения.
- Catch-up теперь различает replay и неатрибутируемый Trade: replay остаётся no-op, неразрешённая атрибуция отклоняет источник как apply failure.

<a id="t-74"></a>
## [t-74] order-identity-diagnostics

В order-state и recovery `OrderId` используется как ключ заявки; source-scoped `ExecId` остаётся диагностическим контекстом. Добавлена диагностика identity-конфликтов и trade replay, а snapshot без `OrderId` не открывает reconcile gate. Watermark fallback без `OrderId` остаётся fail-closed и ведётся в T-75. Спецификация: `spec/t-74. order-identity-diagnostics/`.

<a id="t-58"></a>
## [t-58] decimal-filled-quantities

Сквозная точность исполненных quantities: optional decimal observation, exact NUMERIC storage, recovery и typed validation failures.

<a id="t-58-1"></a>
### Фаза 1 — optional decimal и миграция
<a id="t-58-1-1"></a>
#### task-1.1 · Optional decimal contract
- Добавить `OptionalDecimal`, typed `QuantityFailure` и проверку PostgreSQL NUMERIC domain без округления или опасного разворачивания exponent (AC-HAPPY-001, AC-EDGE-002, AC-ERR-001/003).

<a id="t-58-1-2"></a>
#### task-1.2 · NUMERIC migration
- Перевести только fill-столбцы на unconstrained `NUMERIC`; добавить migration oracle, проверяющий прежние значения, дробную точность и безопасный отказ rollback (AC-COMP-001, AC-ERR-003).

<a id="t-58-2"></a>
### Фаза 2 — хранение и read models
<a id="t-58-2-1"></a>
#### task-2.1 · Атомарная точность fill
- Сохранять presence и monotone max между identity evidence и materialized order, возвращать точные значения через readers/recovery и адаптировать consumers без изменения Trade ledger.

<a id="t-58-3"></a>
### Фаза 3 — ingress и production handoff
<a id="t-58-3-1"></a>
#### task-3.1 · Typed quantity failures
- Подключить Place/live/GetOrders к exact optional quantities; invalid Place не попадает в retry, live failure доходит до `RobotProcess.StopCancel`, GetOrders snapshot отвергается целиком.

<a id="t-58-final"></a>
#### Итоговая проверка
- VAL-NUMERIC/MIGRATION/STORE/INGRESS/ROUNDTRIP/RACE/REGRESSION/BUILD — PASS; `AvgBars` использует `avg_bars`, полный `go vet` проходит. T-58 завершена и перенесена в master.

<a id="t-71"></a>
## [t-71] store-integration-test-isolation

Изолированы runtime integration tests `internal/store` для повторного и конкурентного запуска на общей
подготовленной `*_test` БД. Уникализированы fixture keys и адресный cleanup, добавлены empty-state seam,
cleanup-failure oracle и opt-in двухпроцессный harness с независимой проверкой sentinel. Подробности и
границы проверок: `spec/t-71. store-integration-test-isolation/`.

<a id="t-63"></a>
## [t-63] account-identity-scoping

Изоляция торговых процессов и брокерских фактов по account: typed identity, атомарный bootstrap,
scoped persistence, replay/recovery guards и account-labeled наблюдаемость. Спецификация:
`spec/t-63. account-identity-scoping/`.

<a id="t-63-1"></a>
### Фаза 1 — Account validators и конфигурация

<a id="t-63-1-1"></a>
#### task-1.1 · Account validators и OrderRef
- Добавлены account validators, typed errors и типизированная ссылка заявки `OrderRef`.

<a id="t-63-1-2"></a>
#### task-1.2 · Проверенный snapshot robot YAML
- Введены проверка и immutable snapshot набора robot-конфигураций; обновлены поставляемые YAML и README.

<a id="t-63-2"></a>
### Фаза 2 — Сквозной account scope

<a id="t-63-2-1"></a>
#### task-2.1 · Сквозной account API
- Account scope проведён через store, runtime, SQL и order placement; добавлена account migration.

<a id="t-63-2-2"></a>
#### task-2.2 · Bootstrap и cleanup
- Bootstrap выполняет validate → apply → start и очищает частично созданные ресурсы при ошибке.

<a id="t-63-2-3"></a>
#### task-2.3 · Registry перед restart
- Restart сверяет актуальный scoped registry и отказывает при отсутствующем или несовместимом owner.

<a id="t-63-2-4"></a>
#### task-2.4 · Проверка live/recovery payload
- Live и recovery adapters проверяют account до преобразования и применения broker payload.

<a id="t-63-3"></a>
### Фаза 3 — Broker identity

<a id="t-63-3"></a>
### Фаза 3 — Broker identity
<a id="t-63-3-1"></a>
#### task-3.1 · Durable identity и OrderRef
- Добавлены durable O/E identity, D3 migration, typed references и отказ при неизвестном legacy identity.

<a id="t-63-3-2"></a>
#### task-3.2 · Content-aware trade replay
- Trade replay сравнивает содержимое факта и применяет fill однократно.

<a id="t-63-3-3"></a>
#### task-3.3 · Offline assemblies двух accounts
- Проверена изоляция независимых account assemblies и эффекты отказов на offline feeds.

<a id="t-63-4"></a>
### Фаза 4 — Метрики и документация
<a id="t-63-4-1"></a>
#### task-4.1 · Scoped metrics
- Scoped DB snapshot публикуется только после успешного сбора; диагностика сохраняет безопасный account scope.

<a id="t-63-4-2"></a>
#### task-4.2 · Runtime и broker identity docs
- Согласованы runtime, persistence и broker identity контракты в документации робота.

<a id="t-63-5"></a>
### Фаза 5 — Rollout rehearsal
<a id="t-63-5-1"></a>
#### task-5.1 · Runbook и offline restore
- Добавлены rollout runbook и offline backup/restore rehearsal с закрытым start gate при ошибках проверки.

<a id="t-63-6"></a>
### Фаза 6 — Identity и recovery corrections
<a id="t-63-6-1"></a>
#### task-6.1 · D1/D3 conservation
- Migration guards сохраняют исходные identity facts и отказывают при противоречивых owners.

<a id="t-63-6-2"></a>
#### task-6.2 · Identity writers и replay
- Writers сериализуют identity links; exact orphan replay остаётся идемпотентным.

<a id="t-63-6-4"></a>
#### task-6.4 · Attribution и recovery guards
- Recovery использует typed refs и scoped completeness guards; task-6.3 отменена и заменена task-7.1.

<a id="t-63-6-5"></a>
#### task-6.5 · Loader diagnostics
- Loader и bootstrap передают структурированную диагностику до решения о старте.

<a id="t-63-7"></a>
### Фаза 7 — Typed transitions
<a id="t-63-7-1"></a>
#### task-7.1 · Guarded OrderRef adapter
- Завершён переход consumers на typed transitions с guarded compatibility adapter.

<a id="t-63-8"></a>
### Фаза 8 — Source marker
<a id="t-63-8-1"></a>
#### task-8.1 · D3 source guards
- Добавлен per-source marker для неизвестной legacy identity и соответствующие read/write guards.

<a id="t-63-9"></a>
### Фаза 9 — Runtime corrections
<a id="t-63-9-1"></a>
#### task-9.1 · Совместимый canonical replay
- Согласованы canonical replay и source-exact orphan replay без переписывания legacy facts.

<a id="t-63-9-2"></a>
#### task-9.2 · Run provenance
- Run подтверждённого факта отделён от run открытия позиции.

<a id="t-63-9-3"></a>
#### task-9.3 · Completeness guards
- Completeness проверяется до derived effects, readiness и повторного расчёта.

<a id="t-63-9-4"></a>
#### task-9.4 · Attribution и scope matrix
- Расширены live/recovery attribution fixtures и account-scope матрица отказов.

<a id="t-63-9-5"></a>
#### task-9.5 · Persisted contracts и concurrency
- Проверены persisted owner/content contracts, rollback и конкурентные interleavings.

<a id="t-63-9-6"></a>
#### task-9.6 · Bootstrap и lifecycle
- Проверены bootstrap diagnostics, lifecycle cleanup и process-local run metrics.

<a id="t-63-9-7"></a>
#### task-9.7 · Retry, stop и restart
- Проверены bounded retry, shutdown/restart, scoped metrics и offline restore flow.

<a id="t-63-10"></a>
### Фаза 10 — Canonical replay correction
<a id="t-63-10-1"></a>
#### task-10.1 · Canonical trade replay
- Canonical повтор сделки сравнивает typed и persisted identity; unknown и изменённый content остаются отказом.

<a id="t-63-11"></a>
### Фаза 11 — Process account guard
<a id="t-63-11-1"></a>
#### task-11.1 · Account guard до dedup
- Process account проверяется до parent/legacy guards и dedup; исправлена граница MA последнего бара.

Примечание: по status tasks phase-9 завершены, но checkpoint phase-9 и независимая финальная верификация ещё не зафиксированы.

<a id="backlog-registry-20261004"></a>
## Синхронизация реестра backlog

- Реестр согласован с переименованными proposals и архивами завершённых задач.
- Отдельные решения и статус t-63, а также новая постановка t-65 остаются незакоммиченными.

<a id="t-39"></a>
## [t-39] position-capital-dashboards

Метрики состояния счёта и позиций, account labels, Grafana и retention.
Документы: `spec/archive/t-39. position-capital-dashboards/`.
Серия выделена из общего рабочего дерева отдельно от незавершённой t-63.

<a id="t-39-1"></a>
### Фаза 1 — Account metrics и freshness persistence

<a id="t-39-1-1"></a>
#### task-1.1 · AccountStateMetrics и unit-тесты

- AccountStateMetrics и unit-тесты.

<a id="t-39-1-2"></a>
#### task-1.2 · Self-heal freshness и тест

- Self-heal freshness и тест.

<a id="t-39-2"></a>
### Фаза 2 — AccountReducer: эмиссия, notional и lifecycle

<a id="t-39-2-1"></a>
#### task-2.1 · AccountReducer metrics и securities map

- AccountReducer metrics и securities map.

<a id="t-39-2-2"></a>
#### task-2.2 · Unit-тесты AccountReducer

- Unit-тесты AccountReducer.

<a id="t-39-3"></a>
### Фаза 3 — PositionBook position_size

<a id="t-39-3-1"></a>
#### task-3.1 · PositionMetrics helper и unit-тесты

- PositionMetrics helper и unit-тесты.

<a id="t-39-3-2"></a>
#### task-3.2 · PositionBook metric integration и тесты held-state

- PositionBook metric integration и тесты held-state.

<a id="t-39-4"></a>
### Фаза 4 — Account label во всех robot-scope метриках

<a id="t-39-4-1"></a>
#### task-4.1 · TradingRecorder и DB position gauges

- TradingRecorder и DB position gauges.

<a id="t-39-4-2"></a>
#### task-4.2 · TradeLens account labels

- TradeLens account labels.

<a id="t-39-4-3"></a>
#### task-4.3 · PriceStream, Health и Panic account labels

- PriceStream, Health и Panic account labels.

<a id="t-39-4-4"></a>
#### task-4.4 · Supervisor и reconcile account labels

- Supervisor и reconcile account labels.

<a id="t-39-5"></a>
### Фаза 5 — DI и корректный shutdown

<a id="t-39-5-1"></a>
#### task-5.1 · Проводка accountID/helpers и тест DI

- Проводка accountID/helpers и тест DI.

<a id="t-39-5-2"></a>
#### task-5.2 · Shutdown provider → reducer

- Shutdown provider → reducer.

<a id="t-39-6"></a>
### Фаза 6 — Grafana и retention

<a id="t-39-6-1"></a>
#### task-6.1 · Обновление существующих dashboard

- Обновление существующих dashboard.

<a id="t-39-6-2"></a>
#### task-6.2 · Dashboard Позиции и утилизация

- Dashboard Позиции и утилизация.

<a id="t-39-6-3"></a>
#### task-6.3 · Dashboard Капитал

- Dashboard Капитал.

<a id="t-39-6-4"></a>
#### task-6.4 · Prometheus retention 365d

- Prometheus retention 365d.

<a id="t-39-7"></a>
### Фаза 7 — Доработки финальной верификации

<a id="t-39-7-1"></a>
#### task-7.1 · Явный account label contract в metric helpers

- Явный account label contract в metric helpers.

<a id="t-39-7-2"></a>
#### task-7.2 · Datasource account-переменной dashboard

- Datasource account-переменной dashboard.

Документы фиксируют историческую приёмку задачи; при выделении коммитов тесты повторно не запускались.


<a id="research-inefficiencies"></a>
## Методы исследования торговых неэффективностей

- Сохранены подходы декомпозиции торговой системы, анализа прибыльных и убыточных сигналов.

<a id="research-ten-robots"></a>
## Исследование десяти конфигураций FuturesSimple

- Сохранён анализ десяти прогонов, сигналов и возможных источников неэффективности.

<a id="backlog-20261004"></a>
## Постановки будущих задач

- Упорядочены proposals t-36, t-41, t-48–59, t-61–62 и t-64.
- Переименованы прежние backlog-каталоги; реализации этих постановок не объявлены завершёнными.
- Смешанный реестр upcoming_backlog остаётся в рабочем дереве до выделения изменений других задач.

<a id="archive-t37"></a>
## Архивирование t-37

- Документы robot-startup-retries перенесены в spec/archive; status фиксирует закрытие задачи.

<a id="archive-t34-t35"></a>
## Архивирование t-34 и t-35

- Документы завершённых задач перенесены в spec/archive; реализация уже присутствовала в истории Git.

<a id="spec-code-review"></a>
## Ревью спецификации против кода

- Добавлен skill анализа постановки, связей и реализованности; подключён к этапу 03.

<a id="production-db-readonly"></a>
## Диагностическое чтение основной БД

- Разрешение на чтение ограничено тредом и порученной диагностикой; обязательный read-only режим.
- Запись, изменение схемы и тесты на рабочей БД запрещены.

<a id="task-flow-20261004"></a>
## Процессы разработки: task-flow и short-task-flow

- Единые владельцы правил, отметка Flow, scoped evidence и стабильный ID ревью.
- Независимый этап 03, итоговая проверка исполнителем, один approval correction cycle.
- Коммиты выполняются по отдельному запросу; короткий flow сохраняет проверку связей, границ и угловых случаев.

<a id="t-66"></a>
## [t-66] deal-metadata

Добавлены произвольные JSON-метаданные сделок, воспроизводимый SMA-контекст сигналов `FuturesSimpleTS`
и фиксированное проскальзывание на контракт. Спецификация: `spec/t-66. deal-metadata/`.

<a id="t-66-1"></a>
### Фаза 1 — Metadata factory и persistence

<a id="t-66-1-1"></a>
#### task-1.1 · JSONB metadata в DealStore

- Добавлена миграция `deals.metadata JSONB NOT NULL DEFAULT '{}'::jsonb` с обратимым Down.
- `DealStore` сохраняет metadata в batch INSERT, нормализует пустое значение в `{}` и читает JSONB обратно.
- Integration-тесты покрывают nested JSON, независимость batch rows и rollback borrowed transaction.

<a id="t-66-1-2"></a>
#### task-1.2 · DealFactory metadata и fixed slippage

- Добавлен `WithMetadata` с JSON-валидацией и defensive copies для input/result/clone.
- Добавлен `WithFixedSlippagePerContract`: стоимость применяется отдельно ко входу и выходу,
  масштабируется на size и не преобразуется через `PriceStep`.
- Volume-based и fixed slippage взаимоисключающие; проверены P&L, commission, Reset/Clone и ошибки конфигурации.

<a id="t-66-1-3"></a>
#### task-1.3 · SMA metadata сделок FuturesSimpleTS

- Сделка получает `signal_at`, start/end SMA, `koef`, thresholds, SMA period/sample counts и strategy version.
- Контекст сигнала переносится snapshot-ом из EndWindow через OpenDeal до закрытия позиции; skipped signal не течёт
  в следующую сделку.
- SMA metadata соответствует exclude-current диапазону `[currentIdx-period,currentIdx)`.

<a id="architecture-review"></a>
## Архитектурная документация торгового робота

README оформлен как точка входа в документацию; добавлены высокоуровневое описание архитектуры,
архитектурное ревью `internal/trading_robot` и перекрёстные ссылки между обзорными документами.

<a id="t-37"></a>
## [t-37] robot-startup-retries

N ретраев автоматического запуска робота с отложенным `MarkError` и единым bounded-бюджетом. Корень бага
(logs-28.09.26): `MarkError` на стартовом крахе отравлял желаемое состояние (`status=error`) → reconcile-STOP
на следующем тике гасил уже поднявшийся рабочий рестарт. Полный артефакт: `spec/t-37. robot-startup-retries/`.

<a id="t-37-1"></a>
### Фаза 1 — Конфиг: RestartStableTTL
- `restart_stable_ttl` (дефолт 60м, Validate >0) — период стабильной работы для дозаправки бюджета; backward-compat
  конфига (`restart_backoff_limit` остаётся единым N) (R4/R11, AC-HAPPY.4). `config/supervisor.go` + unit.

<a id="t-37-2"></a>
### Фаза 2 — Store/сервис: UpdateLastError + интерфейсы
- `RobotStore.UpdateLastError` — точечная запись `last_error` без смены `status` (отличие от `MarkError`);
  интеграционный тест (R6, AC-HAPPY.6/AC-ERR.2). `RobotService.UpdateLastError` + `RobotState.UpdateLastError`
  и фейки (R2/R6).

<a id="t-37-3"></a>
### Фаза 3 — Метрики: in_retry / retry_budget_remaining
- Gauge `trading_robot_in_retry` и `trading_robot_retry_budget_remaining` (1..N в окне, 0 вне) + `SetInRetry`/
  `SetRetryBudget`/`ResetRetryGauges` (J.30: per-тик Reset как у `ResetActiveDesired`, очистка в `ClearRobot`).
  Компенсирующая наблюдаемость флапа при желаемом running (R7, AC-HAPPY.7/AC-EDGE.7).

<a id="t-37-4"></a>
### Фаза 4 — Backoff: T-дозаправка (ResetConsecutive/Remaining)
- `ResetConsecutive` — восстановление бюджета до N без сброса шага; `Remaining` — остаток для gauge. Bounded-
  семантика `Next()` сохранена (R4/R5, AC-HAPPY.5/EDGE.8).

<a id="t-37-5"></a>
### Фаза 5 — Супервизор: дефер MarkError + ядро ретраев
- Общий хелпер `finalizeAborted` (onTerm crash/lost + failStart) + `scheduleRestart(ctx, robot, emsg)`: `MarkError`
  перенесён в исчерпанную ветку (реальная причина), при остатке — только `UpdateLastError`; `lastCrash`/`RestartStableTTL`
  для T-дозаправки (guard TTL>0); `errored`-парковка и reconcile-A/B сохранены (R1–R6, AC-HAPPY.1–9/EDGE.1–8/ERR.1–4).
- Лог причины последнего краха (`zap.Stringp("last_error")`) в reconcile и seed (R10, AC-HAPPY.9/AC-ERR.4).
- `trading_robot_in_retry`/`retry_budget_remaining` пересчитываются per-тик (R7/AC-EDGE.7).
- Unit: дефер/reconcile-STOP, парковка после N, T-дозаправка, N=0, lost=тот же бюджет, AC-ERR.1/2, метрики per-тик.

<a id="t-37-6"></a>
### Фаза 6 — Проводка RestartStableTTL + сборка/тесты
- Проводка `RestartStableTTL` через `SupervisorDeps` (wiring/di); сквозная сборка и сверка AC; `status.md`
  первично → `final-verification.md` (УСПЕХ: R1–R11, AC, constraints).

<a id="t-34"></a>
## [t-34] trade-stream-metrics

Трейд-лента исполнений (`finam_trades`) как **единый автор** агрегатных метрик позиции (profit/проскальзывание/
цены филлов): приём сделок с брокера, ленивая производная классификация вход/выход по `order_id`↔метке, пер-позиционный
пересчёт агрегатов на двух точках, восстановление из `AccountsService.Trades`, метрики §7 и readiness по трейд-ленте.
Документация/план — `spec/t-34. trade-stream-metrics/` (Ревизия 3).

<a id="t-34-0"></a>
### Фаза 0 — Store и миграции

<a id="t-34-0-1"></a>
#### task-0.1 · Миграции finam_trades и расширение finam_positions
- `migrations/20260917000001_t34_trades_positions.sql`: таблица `finam_trades` (trade_id UNIQUE, индексы по order_id/position_id),
  расширение `finam_positions` (size, signal_entry/exit_price, entry/exit_fill_price, profit, slippage_entry/exit),
  `finam_orders.quantity/filled_quantity` → NUMERIC(20,6) (дробный контракт); старые `close_price/pnl/commission` аддитивно не удалены.
- Интеграционные/инвариантные тесты схемы (AC-EDGE.12: position_id NOT NULL + индекс).

<a id="t-34-0-2"></a>
#### task-0.2 · store/finam_trade.go — персистентность единого автора
- `TradeStore.Insert` (ON CONFLICT (trade_id) DO NOTHING → `(inserted bool)`), `FindByPositionID`;
  `FinamTrade.Price float64` / `Size decimal.Decimal` (цена float, объём decimal — R4.1). Без FK/без price в позиции.
- Тест персистентности и идемпотентности по trade_id.

<a id="t-34-0-3"></a>
#### task-0.3 · request_id → text
- Миграция `20260925_position_events_request_id_text`: `request_id` в `position_events` переведён в text.

<a id="t-34-1"></a>
### Фаза 1 — Трейд-лента: провайдер сделок

<a id="t-34-1-1"></a>
#### task-1.1 · TradeEvent
- Тип `TradeEvent` (events): OrderID/Comment/TransactAt/Price/Size/Side — источник для ленты.

<a id="t-34-1-2"></a>
#### task-1.2 · SubscribeTrades (OrdersService)
- Стрим-точка брокера подтверждена по proto — `SubscribeTrades` в **OrdersService** (не AccountsService, как в плане).

<a id="t-34-1-3"></a>
#### task-1.3 · RealTradeStreaming + TradeStreamProvider
- Реальный стрим сделок + провайдер с reconnect-логикой, метриками потока (lost/reconnected/reconnect_exhausted).

<a id="t-34-2"></a>
### Фаза 2 — Стрим сделок: события/провайдер

<a id="t-34-2-1"></a>
#### task-2.1 · События и типы стрима
- Собирательная приёмка стрима (TradeEvent, TradeStreamProvider, RealTradeStreaming, SubscribeTrades) с unit-покрытием.

<a id="t-34-3"></a>
### Фаза 3 — Сигнал: цены и размеры

<a id="t-34-3-1"></a>
#### task-3.1 · close-цена свечи в сигнале
- `universal_classic`: цена сигнала = **close-цена свечи**, на которой стратегия отправила сигнал (вход/выход);
  рыночные заявки — цена сигнала в заявку не передаётся, `finam_orders.price` не заполняется.

<a id="t-34-3-2"></a>
#### task-3.2 · signal_entry/exit_price + size
- `signal_entry_price`+`size` при создании позиции; `signal_exit_price` на принятом close-сигнале после гейтов;
  `size` — положительная магнитуда по `Side` (единственный вход при size>0, `ComputePositionSize`).

<a id="t-34-4"></a>
### Фаза 4 — ApplyTrade — ядро

<a id="t-34-4-1"></a>
#### task-4.1 · Атрибуция order_id → метка
- `attributeTrade`: приоритет `localOrders.GetOrderByID(order_id)`, фолбэк — метка `Comment` (`parseOrderLabel`);
  нерезолвимое обоими отбрасывается с логом. `Side` в атрибуции/классификации не участвует.

<a id="t-34-4-2"></a>
#### task-4.2 · Идемпотентность по trade_id
- Вставка идемпотентна по `trade_id` — финал не зависит от порядка «трейд→заявка» / «заявка→трейд».

<a id="t-34-4-3"></a>
#### task-4.3 · Per-position пересчёт агрегатов
- Две точки recalc: (а) сохранение трейда при уже закрытой позиции (догон), (б) переход в `closed` (`ClosePosition`);
  ленивая производная классификация вычисляется на пересчёте, не хранится; per-position сериализация двух лент.
- NULL-семантика: пока позиция не закрыта / нет сходимости — агрегаты NULL (норма, без фабрикации).

<a id="t-34-4-5"></a>
#### task-4.5 · ClosePosition без метрик + эскалация
- Единый автор метрик: `ClosePosition` НЕ пишет close_price/pnl/commission; агрегаты — только `UpdatePositionMetrics`
  (recalc-путь). Рассинхрон объёмов при терминальном закрытии → ERROR + критическая эскалация (не тихий реверт).

<a id="t-34-5"></a>
### Фаза 5 — Recovery: brokerretry + ReconcileFromTrades

<a id="t-34-5-0"></a>
#### task-5.0 · brokerretry — общий ретрай
- Вынос `internal/trading_robot/brokerretry` (IsTransient — gRPC-only / Retry с bounds и ctx.Done);
  `engine/startup_retry.go` сведён к константам; `isRetryableOrderErr` заменён на `brokerretry.IsTransient`.

<a id="t-34-5-1"></a>
#### task-5.1 · ReconcileFromTrades + восстановление
- `ReconcileFromTrades`: `sync.Once`, bounded-ретрай `GetTrades` через `brokerretry.Retry`, применение тем же `ApplyTrade`-путём,
  дедуп по trade_id; нефатальная деградация AC-ERR.2; метрики `trading_trade_recovery_{retried_total,duration_seconds}`.

<a id="t-34-6"></a>
### Фаза 6 — DI + e2e + docs + метрики

<a id="t-34-6-1"></a>
#### task-6.1 · Сборка TradeStreamProvider в DI
- `robot_process.go`: SetTradeStore/SetTradesReader (окно ~24ч)/TradeStreamProvider+Handler Start(onLost)/стартовый
  ReconcileFromTrades; `main.go` — Stop на жизнь процесса.

<a id="t-34-6-2"></a>
#### task-6.2 · Сквозной e2e full-flow
- `TestE2E_TradeLens_FullFlow` на реальной БД: open→opening→стрим→open→ApplyTrade вход→close→closing→стрим→closed→
  ApplyTrade выход 3/4→догон 1/4; финальные profit/slippage и NULL-семантика; единый автор метрик.

<a id="t-34-6-3"></a>
#### task-6.3 · Обновление docs
- `docs/robot/**` приведены под трейд-ленту (finam_trades, TradeStreamProvider, ApplyTrade, per-position сериализация,
  единый автор метрик, метрики потока).

<a id="t-34-6-4"></a>
#### task-6.4 · Метрики и хелсчеки трейд-ленты
- `trading_trade_lens_*` (slippage/profit/lag, attributed{method}/rejected/unclassified/unconverged, persist_fail,
  volume_mismatch, partial_entry, replayed); readiness `ProcessHealth.{TradeStreamOK,TradeLensOK}` в `/readyz`.

<a id="t-34-7"></a>
### Фаза 7 — Last-day

<a id="t-34-7-1"></a>
#### task-7.1 · Финализация трейда после Stop
- `TestDB_LastDay_TradeFinalizedAfterRobotStop`: open→closing→Facade.Stop→процессный order-стрим→closed→ApplyTrade
  выхода→агрегаты profit/slippage финализируются после Stop воркера (AC-LD.1).

<a id="t-34-7-2"></a>
#### task-7.2 · Ленты живут после Stop
- Гарантия «ленты живут после Stop робота» зафиксирована (охват closing→BizStop 15:00 / nil→BizStop, AC-LD.1).

<a id="t-34-7-3"></a>
#### task-7.3 · Параметры сверки под кластер last-day
- Проверка bounded-окна recovery и окна 24h GetTrades; readiness-наблюдаемость. Grace-граница — T-38/T-39.

<a id="t-34-7-4"></a>
#### task-7.4 · Форс-close пишет signal_exit_price
- `TestDB_ForceClose_WritesSignalExitPrice`: signal_exit_price = close-цена 15:00-свечи (не 0/nil, AC-LD.2).

<a id="t-34-7-5"></a>
#### task-7.5 · lastDayGate — no-op лент
- `TestDB_LastDayGate_NoOpOnLents`: отказ gate до draft → ноль строк в finam_positions/orders/trades (AC-LD.3).

<a id="t-34-7-6"></a>
#### task-7.6 · Остаток open — норма
- AC-LD.4 зафиксирован: сверка НЕ авто-закрывает остаток open после частичного форс-close (не-фабрикование).

<a id="t-34-8"></a>
### Фаза 8 — Доработки gap-аудита

<a id="t-34-8-1"></a>
#### task-8.1 · Гибридная эскалация AC-ERR.1/6
- `escalateFatalPersist` (AC-ERR.1 — реальный стоп процесса через StopCancel/корневой cancel) разделён от
  `escalateCritical` (AC-ERR.6 — readiness + CRITICAL). DI: SetOnFatalPersist → SetTradeLensOK(false) + StopCancel; main — StopCancel=cancel.

<a id="t-34-8-2"></a>
#### task-8.2 · Re-arm readiness-флагов
- tradeStream.onReconnected + SetOnReconnected (→ SetTradeStreamOK(true)); book.SetOnTradeLensHealthy (→ SetTradeLensOK(true))
  на успешном recalc + TradeUnconvergedSet(false).

<a id="t-34-8-3"></a>
#### task-8.3 · Bounded-ретрай персиста
- `insertTradeWithRetry` (bounded, бюджет из конфига recovery); после исчерпания — TradePersistFail + escalateCritical +
  escalateFatalPersist. Идемпотентность по trade_id сохраняется.

<a id="t-34-8-4"></a>
#### task-8.4 · Gauge-семантика метрик
- `TradeUnclassified(robotID,bool)`, `TradePartialEntrySet`, `TradeUnconvergedSet` (0/1); counter-скорость только на переход
  true; recalcPosition на Set-состояние. Тест TestTradeLensMetrics_GaugeSetState.

<a id="t-34-8-5"></a>
#### task-8.5 · trade_lag на применяющем пути
- `TradeLagObserve(robotID, time.Since(ev.TransactAt))` на `applyTrade` (не на закрытии); recalc в lag не участвует.

<a id="t-34-8-6"></a>
#### task-8.6 · Recovery-параметры в конфиг
- `config.RecoveryConfig` {MaxAttempts,BackoffBase,BackoffCap,Window,Limit} + Default/Validate; DI/книга/ридер читают из конфига.

<a id="t-34-8-7"></a>
#### task-8.7 · Housekeeping
- Удалён мёртвый `TradeStore.FindByOrderID` (+тест); flaky `TestLoadHeld_NoGetOrders` зафиксирован кандидатом T-38/T-39.

<a id="t-34-9"></a>
### Фаза 9 — Закрытие повторного аудита (полный пакет)

<a id="t-34-9-1"></a>
#### task-9.1 · unclassified → число
- `TradeUnclassified(robotID, count int)` Set(float64(count)); recalcPosition передаёт lens.unclassifiedN. Gauge-состояние, не bool.

<a id="t-34-9-2"></a>
#### task-9.2 · profit: кастомные бакеты
- `profitBuckets` [-1e6..1e6] симметричный; `trading_profit` на них (знакопеременные/крупные значения; DefBuckets терял знак/верх).

<a id="t-34-9-3"></a>
#### task-9.3 · Тесты недостающих AC-семантик
- AC-EDGE.7 (store RevertClosingKeepsSignalExitPrice), AC-EDGE.1 (DB EntryBeforeOpenOrderID), AC-EDGE.2/.4 (unit),
  AC-EDGE.12 (store schema TradesSchema_Invariants).

<a id="t-34-9-4"></a>
#### task-9.4 · partial_entry_total только по переходам
- `partialPrev`+mutex per-робот; инкремент только на false→true. Тест TestTradeLensMetrics_PartialTransition.

<a id="t-34-9-5"></a>
#### task-9.5 · ctx.Done при ретрае персиста
- При `ctx.Err() != nil` — ошибка отмены БЕЗ escalateCritical/escalateFatalPersist (штатная остановка, не ложный стоп).

<a id="t-34-9-6"></a>
#### task-9.6 · Уточнение механизма ретрая персиста
- Собственный bounded-цикл `insertTradeWithRetry` вместо буквы «общий brokerretry.Retry» (IsTransient — gRPC-only);
  DB-транзиентность — задел T-38/T-39.

<a id="t-34-9-7"></a>
#### task-9.7 · Ограничения задокументированы
- lag-часы, coarse re-arm `TradeLensOK`, /health/robots, recovery_pending, multi-close — зафиксированы как вне T-34/T-38-T39.

<a id="t-47"></a>
## [t-47] supervisor-sync-ownership

Supervisor/Runner: фоновая сверка книг с брокером per-символ, владение run'ами (heartbeat/take-over по t-28, статус
`closing` по t-27), восстановление потери связи и overnight-гейт фоновой сверки, чтобы не бить брокера ночью.

<a id="t-47-1"></a>
### Фаза 1 — Фоновая сверка и владение run

<a id="t-47-1-1"></a>
#### task-1.1 · Per-символ GetOrders-сверка + ShouldConverge
- Runner: фоновая per-символ GetOrders-сверка с предикатом `ShouldConverge` (когда сходимость уместна); сводка удержания
  хелдов и близ.

<a id="t-47-1-2"></a>
#### task-1.2 · Владение run'ами, heartbeat/take-over
- Supervisor: владение run'ами через lease-протокол (t-28): heartbeat, sweep, take-over (ErrLeaseHeld-ветка), статус closing (t-27).

<a id="t-47-1-3"></a>
#### task-1.3 · onLost-восстановление
- Runner: восстановление потери связи (onLost) — повторная сверка/подписка без участия оператора.

<a id="t-47-1-4"></a>
#### task-1.4 · Стандартная прод-проводка Runner
- Wiring: стандартная прод-проводка Runner (BuildFacade/BuildEngine/стратегия) + тесты (включая lease/supervisor).

<a id="t-47-2"></a>
### Фаза 2 — Overnight-гейт фоновой сверки

<a id="t-47-2-1"></a>
#### task-2.1 · convgate: 00:00–07:00 MSK
- `convgate.go` (+тест): пропуск фоновой сверки вне торгового окна 00:00–07:00 MSK (не бить брокера ночью);
  инъектируемый предикат — задел на реальное расписание сессий (sessionizer.InSession).

<a id="t-46"></a>
## [t-46] last-day-protection

Защита движка и стратегии от прерывания торговли при наступлении `last_day_of_appeal` (последний день торговли контракта).

<a id="t-46-1"></a>
### Фаза 1 — Защита движка и стратегии от прерывания

<a id="t-46-1-1"></a>
#### task-1.1 · engine + universal_classic: last_day_of_appeal
- `engine.go` + `universal_classic.go`: прерывание торговой логики при достижении last_day_of_appeal с корректным выходом
  и близом позиций; unit-покрытие движка и стратегии.

<a id="t-26"></a>
## [t-26] robot-metrics

Наблюдаемость роботов: метрики торгового пути с атрибуцией `robotID`, dedup async-bus, счётчики потоков
(order/trade/price/run/supervisor/panic), health-registry/readiness (`/healthz`, `/readyz`, `/health/robots`),
staleness по торговому календарю и observability-as-code (алерты/дашборды/METRICS.md).
Выделено из t-24. Документация/план — `spec/archive/t-26. robot-metrics/`.

<a id="t-26-1"></a>
### Фаза 1 — health-конфиг
- `config/health.go`: пороги staleness/ready/TTL расписания + тест; база для хелсчеков.

<a id="t-26-2"></a>
### Фаза 2 — M2: robotID-атрибуция + унификация trading_*
- Досборка `robotID`-атрибуции в сигнальных/исполнительных метриках (долг M2 из t-23); унификация имён метрик под
  префикс `trading_*` (signals_*/execution_*/async_robot_*/trading_robot_runs_* → trading_*; gauge без _total).
- Dedup async-bus (f57be75): дедупликация событий + unit-тесты.

<a id="t-26-3"></a>
### Фаза 3 — Метрики control-plane супервизора
- `internal/monitoring/supervisor_metrics.go`: метрики реестра/реконсиляции/циклов супервизора (`trading_*`), {robot}-лейблы.

<a id="t-26-4"></a>
### Фаза 4 — Ценовые метрики price_stream_*
- `internal/monitoring/price_stream_metrics.go`: метрики потока цен реального времени (лаги/потери/ready).

<a id="t-26-5"></a>
### Фаза 5 — Счётчики паник
- `internal/monitoring/panic_metrics.go`: `trading_robot_panic_total{robot}` + `trading_shared_panic_total{component}`;
  лог со стеком через `zap.Bool('panic',true)`.

<a id="t-26-6"></a>
### Фаза 6 — Метрики RunManager/БД
- `internal/monitoring/run_metrics.go`: `trading_runs_active` / `finished_total` у RunManager; `trading_db_up` /
  `collect_errors` в Collect.

<a id="t-26-7"></a>
### Фаза 7 — HealthRegistry + staleness
- `internal/monitoring/health_registry.go`: per-процесс хелсчеки, readiness-флаги, включая nil-safe атомарное обновление SupervisorAlive без затирания соседних флагов + тест;
  `supervisor/health.go`: sessionizer — staleness по расписанию сессий + тесты.

<a id="t-26-8"></a>
### Фаза 8 — HTTP-хелсчеки /healthz /readyz /health/robots
- HTTP-хелсчеки в том же mux, что и `/metrics`; liveness `/healthz` = жив ли процесс, readiness `/readyz` = способен ли
  выполнять работу; httptest-покрытие.

<a id="t-26-9"></a>
### Фаза 9 — Наблюдаемость as-code
- `deploy/observability/*`: alerts.yml (по K.31), полный каталог METRICS.md (двусторонняя сверка с кодом), дашборды Grafana,
  docker-compose review; гистограммы slippage/profit на кастомных бакетах.

<a id="t-35"></a>
## [t-35] account-streaming (спецификация)

Трекинг размера счёта через `SubscribeAccount`: нормализованные события, журнал и snapshots в PostgreSQL,
single-author reducer с гидрацией, reconnect провайдера и интеграция в lifecycle торгового процесса.
Добавлены readiness `AccountStreamOK`, Prometheus-метрики и Grafana dashboard; торговые store зарегистрированы
в DI самостоятельно, без расширения deprecated `store.Store`. Спецификация, проверки и фазовые checkpoint-файлы —
в `spec/t-35. account-streaming/`.

<a id="t-32"></a>
## [t-32] position-manager-refactoring (в разработке)

Независимый position manager: риск-слой, персистентный транзиент `opening`, write-through размера
закрытия. Документация/план — `spec/t-32. position-manager-refactoring/`.

<a id="t-32-obsv"></a>
### Наблюдаемость — robot_name во всех логах торгового пути

Атрибуция робота в логах по человеко-читаемому имени: каждый лог-вызов с `robot_id` теперь несёт и
`robot_name` (порядок полей `robot_id, robot_name, run_id` — `priorityLogKeys` уже содержит `robot_name`).
`robot_name` прокинут сквозь структуры данных, где ранее был только `robotID`: `StrategySignal`/
`ExecutionRequest`/`PositionEvent` (events), `bookSegment`+`SetRobotName` (книга позиций), фасад
(`NewRobotPositionFacade`), `RegisterRobot` (async_bus), конструктор `FuturesUniversalClassic`, движок
(через per-run логгер Runner). Общие синглтоны (Executor, AsyncBus, книга) берут имя per-call, per-роботные
компоненты — через derived-логгер. Исключения (имя в принципе недоступно): событие от неизвестного
робота (`async_bus.go`) и сегмент из брокерской метки (`order_apply.go`).

<a id="t-32-1"></a>
### Фаза 1 — RiskManager: сайз вынесен из стратегии

<a id="t-32-1-1"></a>
#### task-1.1 · Пакет risk_management + FixedAllocationRisk
- `ComputePositionSize` возвращает `Size` «как есть», БЕЗ подмены нуля дефолтом (size≤0 → детерминированный отказ открытия, AC-EDGE-RISK.1).
- Unit-тесты: дефолтный сайз (AC-HAPPY-RISK.1), настройка `Size`, `0` доходит до ядра.

<a id="t-32-1-2"></a>
#### task-1.2 · NewPositionBook + risk: сигнатура и все вызовы
- `PositionBook` получил поле `risk RiskManager`; сигнатура `NewPositionBook` дополнена аргументом risk.
- Обновлены все ~11 вызовов (DI + тесты/бенчи/хелперы); DI — реальный `NewFixedAllocationRisk()`.
- Артефакты очистки: пере-матч perl-замены в `NewAsyncBus`/`NewRobotPositionFacade`/`NewExecutor` вычищен.
- Тест-хелперы `testRisk()`/`failingRisk{}` + импорт pkg/errors (AC-EDGE-RISK.4).

<a id="t-32-1-3"></a>
#### task-1.3 · onOpenSignal: риск-сайз + cleanup при отказе
- В `onOpenSignal` после гейтов + `CreatePosition(draft)` вызывается `risk.ComputePositionSize`.
- При `err || size<=0` — детерминированный отказ: `MarkFailed(draft, "risk_size_rejected")`, pending снят, заявка НЕ размещена, эскалации нет (AC-HAPPY-RISK.2, AC-EDGE-RISK.1, AC-ERR-RISK.1).
- `req.Size = int(size)` (int64→int, явное приведение).
- Новые тесты: `RiskSizeInRequest`, `RiskSizeZeroRejected`, `RiskErrorRejected`.

<a id="t-32-1-4"></a>
#### task-1.4 · onCloseSignal: размер закрытия из канона (closeSizeOfLocked)
- Единый метод `closeSizeOfLocked` — `filled_quantity` открывающей заявки позиции (по side), риск НЕ пересчитывает (AC-EDGE-RISK.3).
- Размер читается строго по подтверждённой `open` (`openOfLocked`); сбой чтения → критическая ошибка без перевода статуса; `req.Size = int(filled)` (AC-EDGE-CLOSE.1, порядок — AC-EDGE-CLOSE.2).
- Тест `CloseSizeFromCanon` + хелпер `fakeLocalOrders.addOrderFilled` (AC-EDGE-CLOSE.1).
- Write-through `UpdateOrderFilledQuantity` — задача 2.3 фазы 2 (чтение работает на уже существующем `FinamOrder.FilledQuantity`).

<a id="t-32-1-5"></a>
#### task-1.5 · Удалить StrategySignal.Size
- Поле `Size` убрано из `events.StrategySignal`; `ExecutionRequest.Size` остаётся (заполняется ядром).
- Убраны простановки в `universal_classic.publishSignal` и все литералы тестов (AC-EDGE-RISK.2).

<a id="t-32-2"></a>
### Фаза 2 — opening: инфраструктура переходов (store/миграция/заявки)

<a id="t-32-2-1"></a>
#### task-2.1 · Enum PositionStatusOpening + переходы position_store
- PositionStatusPending → PositionStatusOpening ("opening"), обновлён doc.
- MarkOpen: from `draft` → `draft|opening` (подтверждение `open` из транзиента).
- MarkFailed: from `draft|open` → `draft|opening|open`.
- MarkPending → MarkOpening (draft→opening, идемпотентен).
- GetClosingOrOpenPositionsByRobot → GetHeldPositionsByRobot (`open|closing|opening`).
- ClosePosition не трогал — `opening` в fromStatuses НЕ добавлено (AC-EDGE-OPEN.3).
- Интерфейс `positionStore`, `book_recovery.go` (механическая замена), фейки/тесты/бенчи обновлены.
- Новые БД-тесты `position_store_opening_test.go`: идемпотентность/недопустимый from, MarkOpen-from-opening, MarkFailed-from-opening, ClosePosition-from-opening→ошибка.

<a id="t-32-2-2"></a>
#### task-2.2 · Data-миграция pending→opening
- `migrations/20260912000001_position_pending_to_opening.sql`: `UPDATE finam_positions SET status='opening' WHERE status='pending'` (Up) + обратный Down. Без DDL-изменений колонки (VARCHAR(20) без CHECK). goуse-up применён (AC-EDGE-OPEN.2).

<a id="t-32-2-3"></a>
#### task-2.3 · Write-through filled_quantity + BrokerOrder.FilledQuantity
- `UpdateOrderFilledQuantity(ctx, orderID, filled)` — монотонное обновление `filled_quantity` (пишет только при росте), идемпотентно; несуществующий order_id — no-op (AC-EDGE-STREAM.2, AC-EDGE-CLOSE.1).
- `BrokerOrder` + поле `FilledQuantity int64` (авторитет для размера закрытия).
- Тест `order_store_filled_test.go` (монотонность, идемпотентность, неоткат, missing-ордер).

### Дополнительно в фазе 2
- Исправлены два некорректных предсуществующих t-27 store-теста (вскрылись при реальном БД-прогоне):
  `MarkClosingAndRevert` (было 3 события при создании сразу-Open, факт 2) и
  `InvalidTransitionsClosing` (ждал ошибку от `RevertClosing` из `open` — корректно идемпотентный no-op).
- Известное вне-скоупа падение: `TestAmIOwner` (t-28 lease) — не затрагивалось.

<a id="t-32-3"></a>
### Фаза 3 — opening: живой путь (book.go, single-author)

<a id="t-32-3-1"></a>
#### task-3.1 · onOpenSignal: MarkOpening до размещения + cleanup
- `MarkOpening(draft.ID, "")` сразу после `CreatePosition` и ДО размещения: позиция в БД открывающая (draft→opening).
- Сбой MarkOpening → `MarkFailed`-откат (БД осталась draft → failed), in-memory pending снят, критическая ошибка, заявка НЕ размещается (AC-ERR-OPEN.1).
- Риск-сайз после MarkOpening; `err||size<=0` → `MarkFailed(draft.ID, "risk_size_rejected")` + reject (cleanup из opening).
- Связка opening/positionID с pending (корреляция requestID) — до `ExecutionRequest` (AC-HAPPY-OPEN.1).

<a id="t-32-3-2"></a>
#### task-3.2 · applyOpenResult: success→остаётся opening, failure→MarkFailed
- success («принято», fill partial/0) → позиция ОСТАЁТСЯ opening, held кладётся в канон (byPos/bySymbol), `MarkOpen` НЕ вызывается; pending снят (символ разблокирован) (AC-HAPPY-OPEN.2/4).
- failure (отказ) → `MarkFailed` (opening→failed), pending снят, open не ставится.
- персист-ошибка чтения после success → критическая эскалация, pending не снимается до успешного персиста (AC-ERR-OPEN.3).

<a id="t-32-3-3"></a>
#### task-3.3 · applyCloseResult: success→остаётся closing, failure→RevertClosing
- success («принято») → closed НЕ ставится (fill-подтверждение в зоне стрима, single-author), позиция остаётся closing, pending снят (AC-HAPPY-OPEN.5, AC-EDGE-STREAM.3).
- failure (отказ без сделок) → `RevertClosing` (closing→open), `close_order_id` очищен, позиция остаётся open в каноне и БД.

<a id="t-32-3-4"></a>
#### task-3.4 · held-гейт по opening + близ по opening → no_position
- `heldOfLocked` += `Status==Opening`: opening видится held (GetPosition), блокирует повторный open (`duplicate_open`) (AC-EDGE-OPEN.4).
- Близ по opening отсекается `no_position` (AC-EDGE-CLOSE.2) ДО чтения `closeSizeOfLocked` — структурная гарантия: closeSizeOfLocked вызывается строго после `openOfLocked` (Status==Open), объём по opening не читается (AC-EDGE-OPEN.6).

<a id="t-32-3-5"></a>
#### task-3.5 · single-author: воркер не пишет fill-open/closed
- Воркерский путь (apply) НЕ вызывает `MarkOpen`/`ClosePosition` по `ExecutionResult.Success` — только команды/rejection (`MarkOpening`/`MarkFailed`/`RevertClosing`); `open`/`closed` пишет только подтверждающий путь (стрим/GetOrders/restore, фазы 4-5) (AC-ERR-OPEN.2).
- Тест-ассерт через счётчики fakePositions `countMarkOpen`/`countCountClose` (`TestBook_SingleAuthorWorkerNoFill`).

#### Тесты под single-author (переведены на новую семантику)
- Воркер-путь оставляет held-`opening`/`closing` (не `open`/`closed`): `TestBook_OpenAcceptedLeavesOpening`, `TestBook_CloseHappyPathAcceptedStaysClosing`, фасадные тесты ждут `Opening`, async-worker интеграция — `Opening`/`Closing`.
- `openHeldPosition` стал сидером подтверждённой open (вместо воркер-пути) для близ-и-восстановления тестов без стрима.
- `TestAsyncWorker_OpenCloseThroughWorker` разбит на независимые rig-и для open (→opening) и close (→closing), чтобы held-opening первой части не загрязнял символ.
- Верификация фазы 3: `go vet` + `go test -race ./internal/trading_robot/...` — PASS. Вне-скоуп предсуществующие падения `filtered_trend_v1`/`trengin`/deprecated-cmd — не фаза 3, не изменялись.

<a id="t-32-4"></a>
### Фаза 4 — реальный стрим заявок счёта (OrderStreamHandler)

<a id="t-32-4-1"></a>
#### task-4.1 · OrderStreamProvider (по образцу RealtimePriceCandleProvider)
- Новый пакет `internal/trading_robot/order_stream/order_stream_provider.go`: shared-stream заявок по счёту
  (один поток, N роботов-владельцев, refcount — AC-HAPPY-STREAM.1), per-счёт ctx/cancel,
  reconnect/backoff ≤ MaxAttempts, потеря → `onLost` ВСЕМ владельцам (AC-ERR-STREAM.1),
  `Release`/`Stop`/`IsRunning`, Subscribe/Unsubscribe с очередью/воркером на подписчика (треб. 25).
- Транспорт `real_order_streaming.go`: `RealOrderStreaming` над `finam.Client.NewOrderStreamWithCallback`
  (Ruvad39) — callback вендорного стрима → канал `OrderStateEvent` (по образцу RealClientAdapter баров);
  конвертация `OrderState` → событие (метка comment, статус, `ExecutedQuantity` → `FilledQuantity`,
  TransactAt/AcceptAt). Граница reconnect — у провайдера.
- Unit-тесты: refcount/одна-стрим-на-счёт, reconnect-без-исчерпания, исчерпание → onLost + гашение,
  подписка/очередь/повторная-подписка-идемпотентна (fix: «подписчик уже подписан» при старте 2-го робота счёта).

<a id="t-32-4-2"></a>
#### task-4.2 · OrderStateEvent + AccountOrderSubscriber + очередь/воркер
- `internal/events/types.go`: `OrderStateEvent` (AccountID/OrderID/Comment/Status/FilledQuantity/TransactAt/
  AcceptAt) и интерфейс `events.AccountOrderSubscriber{ SendOrderState(ctx, ev) }` (аналог
  RealtimePriceSubscriber, треб. 25). Событие несёт источник истины брокера; метка — для атрибуции.

<a id="t-32-4-3"></a>
#### task-4.3/4.4 · OrderStreamHandler: атрибуция, маршрут, ignore, монотонность, single-author
- `order_stream/order_stream_handler.go` (`OrderApplier`-интерфейс → `position.PositionBook.ApplyOrderState`;
  реализует `AccountOrderSubscriber`; nil/ошибки ядра логируются без падения потока).
- Ядро `position/order_apply.go`: `PositionBook.ApplyOrderState` разбирает метку `robotID:positionID:side`
  (reuse `parseOrderLabel`), маршрутизирует в сегмент известного робота; неизвестная/чужой/непарсящаяся
  метка или позиция → log + ignore без создания (AC-EDGE-STREAM.1). Применение монотонное/идемпотентное:
  `opening→open` при settled fill>0 (MarkOpen), `opening→failed` при terminal-0-fill (phantom),
  `closing→closed` при полном fill закрытия; stale/реплей НЕ регрессируют подтверждённый статус
  (треб. 29), терминальные позиции (closed/failed) — no-op, вторая позиция не создаётся (AC-HAPPY-STREAM.6/7);
  **single-author**: стрим — владелец `open`/`closed`, воркер их не пишет (ADR).
- `upsertHeld` (обновление канона по месту через byPos/bySymbol-общий-объект при opening→open).

<a id="t-32-4-5"></a>
#### task-4.5 · Частичное закрытие: остаток в open; полное → closed; RevertClosing
- `applyCloseFilled`: полное закрытие (`Σfilled(закрывающих) ≥ filled(открывающей)`) → ClosePosition + удаление
  из held (AC-HAPPY-STREAM.5); частичное → `RevertClosing` (closing→open) с остатком = filled(открывающей) −
  Σfilled(закрывающих) (AC-EDGE-STREAM.2), вновь закрываем. Терминальная закрывающая без сделок →
  `RevertClosing` (AC-EDGE-STREAM.3).
- Единый источник объёма `closeSizeOfLocked`/`remainingOfLocked`/`fillBreakdown` (write-through filled,
  треб. 15); `localOrders` + `UpdateOrderFilledQuantity` (монотонный write-through fill со стрима);
  фейк `fakeLocalOrders` и бенч-сток дополнены.
- Открывающий fill со стрима персистится write-through (`UpdateOrderFilledQuantity`) — остаток вычислим
  из заявок при рестарте (треб. 15).

<a id="t-32-4-6"></a>
#### task-4.6 · Fallback GetOrders + сверка независимо от даты
- `PositionBook.ReconcileFromOrders(ctx, accountID)` — fallback-сверка GetOrders (треб. 20/28, AC-HAPPY-STREAM.8):
  читает брокерские заявки с ограниченным retry (как restore) и применяет каждую ТОЙ ЖЕ монотонной логикой
  (`brokerOrderToEvent` → ApplyOrderState); восстанавливает события, пропущенные между реконнектами.
- Классификация только по фактическому статусу заявки; дата (в т.ч. вчерашние) не участвует (треб. 29,
  AC-HAPPY-STREAM.7). `brokerOrderReader` (di) заполняет `FilledQuantity` из `OrderState.ExecutedQuantity`.

<a id="t-32-4-7"></a>
#### task-4.7 · Метрики стрима заявок
- `internal/monitoring/order_stream_metrics.go`: `trading_order_stream_lost/reconnected/
  reconnect_exhausted_total{robot}` (атрибуция robotID, образец PriceStreamMetrics — AC-HAPPY-STREAM.9) +
  тест. Провайдер: `SetOrderStreamMetrics`.

#### Проводка (DI)
- `factory.go`: `orderStreamProvider` (RealOrderStreaming) регистрируется в контейнере;
  `container.go`: `OrderStreamProvider()` getter.
- `robot_process.go`: `NewOrderStreamMetrics()`, провязка провайдера (логгер/метрики), построение
  `OrderStreamHandler(book, logger)`; поля `OrderStream`/`OrderHandler` в `RobotProcess`. Владельцы
  (Run/onLost per-робот) и подписка стрима — фаза 5 (Runner).

#### Верификация фазы 4
- `go vet` — чисто; `go test -race ./internal/trading_robot/... ./internal/events/ ./internal/monitoring/`
  — PASS (включая order_stream, order_apply, handler, метрики). Ди: сборка OK. Гейт reconciled — фаза 5.

<a id="t-32-5"></a>
### Фаза 5 — восстановление не при развёртывании + гейт reconciled + фоновая конвергенция (Раздел 3)

<a id="t-32-5-1"></a>
#### task-5.1 · Лёгкая загрузка held без GetOrders (AC-HAPPY-RESTORE.1)
- `bookSegment.LoadHeld(ctx, symbol)` — лёгкая неблокирующая загрузка held (open|closing|opening) в канон
  (addOpen/addClosing/addOpening) + draft в pendingPos (блок открытия): на пути `Runner.Start` НЕТ `GetOrders`.
- `facade.LoadHeld` (+ метрика длительности, критическая эскалация при сбое) и `facade.ResetGate`.
- `Runner.Start` вызывает `LoadHeld` вместо тяжёлого `Restore`; тяжёлое GetOrders-восстановление ушло в
  фоновую сверку (task-5.4). `runnerFacade += LoadHeld/ResetGate`.
- Тест `TestRunner_Start_Order` переведён на `load_held` (без `restore`); `TestLoadHeld_NoGetOrders` —
  calls==0.

<a id="t-32-5-2"></a>
#### task-5.2 · Гейт reconciled per-(robotID,symbol) в onOpenSignal и onCloseSignal
- `bookSegment.reconciled map[string]bool` (in-memory, НЕ персистится): рестарт процесса → новый сегмент,
  гейт перевооружается (AC-EDGE-RESTORE.2); рестарт робота в переживающем сегменте → флаг сохраняется
  (AC-EDGE-RESTORE.3).
- Единый защитный `reconciledGateLocked(symbol)` ПЕРВЫМ в обоих путях размещения (`not_reconciled`):
  блокирует и open, и close, пока есть активный инвентарь (held open|closing|opening ИЛИ pendingPos)
  и символ не сведён (AC-EDGE-RESTORE.9); частные гейты (`in_flight`/`duplicate_open`/`no_position`) — после.
  Пустой активный инвентарь → сведён сразу (AC-HAPPY-RESTORE.2).
- Снимает гейт: событие стрима по метке робота (`applyOrderState → markReconciled(p.Symbol)`) — снимает
  только у конкретного робота; успешная полная GetOrders-сверка (`markAllReconciled` в ReconcileFromOrders /
  markReconciled в ReconcileSymbol). Потеря стрима → `resetReconciled` (ре-арм).

<a id="t-32-5-3"></a>
#### task-5.3 · Восстановление opening-ветки
- `reconcileOpenClosing` диспатчит `p.Status==opening` → `reconcileOpening` по ОТКРЫВАЮЩЕЙ заявке:
  - FILLED/EXECUTED → `opening→open`, объём = полный fill (AC-HAPPY-RESTORE.4);
  - PARTIALLY_FILLED fill>0 (settled-partial) → `opening→open` с факт. fill (AC-HAPPY-RESTORE.6);
  - NEW (fill=0) → остаётся `opening`, held-блок, без повторного размещения (AC-HAPPY-RESTORE.5);
  - терминальная fill=0 / нет вовсе → `opening→failed` + критическая ошибка (AC-EDGE-RESTORE.7);
    контраст: open → keep, closing → closing→failed.
- `restoreOpeningToOpen` (write-through filled открывающей + MarkOpen + addOpen), `restoreOpening` (addOpening),
  `failOpeningUnconfirmed`; `addOpening` кладёт opening в held-канон.
- Stream-путь: `applyOrderState` brokerActive-ветка — opening + PARTIALLY_FILLED fill>0 → `applyOpenFilled`
  (opening→open с факт. fill). Решение: «в-процессе» vs «settled-partial» по статусу заявки неразличимы,
  поэтому открывающий fill>0 трактуется как реально (частично) открытый.

<a id="t-32-5-4"></a>
#### task-5.4 · Фоновая конвергенция (стрим primary / GetOrders fallback)
- `PositionBook.ReconcileSymbol(ctx, robotID, accountID, symbol)` — тяжёлое GetOrders-восстановление
  (RestorePositions с opening-веткой) БЕЗ эскалации (конвергенция не фатальна); успех снимает гейт.
- `PositionBook.ResetGate(robotID)` — ре-арм гейта при потере стрима (AC-EDGE-RESTORE.3).
- `Runner.Start`: (8) `OrderStream.Run + Subscribe(OrderHandler)` — PRIMARY конвергенции; (9) `go converge`
  — периодический fallback `ReconcileSymbol` (default 30s), не фатален. `onLostOrder` ре-армит гейт + запускает
  немедленную сверку (робот НЕ останавливается, в отличие от ценового onLost).
- `RunnerDeps += OrderStream/OrderSubscriber/Reconcile/ResetGate/ConvergeInterval`; прод-проводка — из
  `orderStreamProvider`/`orderStreamHandler`/`book` в `robot_process.go` (ConvergeInterval=30s).
- Тесты: wiring стрима + onLost → ResetGate+Reconcile + run-error rollback (supervisor); гейт/загрузка/
  opening-ветка/сходимость (position).

#### Верификация фазы 5
- `go vet` — clean; `go test -race ./internal/trading_robot/... ./internal/events/ ./internal/monitoring/
  ./internal/di/` — PASS (включая reconcilied-гейт, LoadHeld, opening-ветку, converge, wiring).
- `go build ./internal/trading_robot/... ./internal/events/ ./internal/monitoring/ ./internal/di/` — OK.
- Предсуществующие вне-скоупа падения `./...` (filtered_trend_v1/trengin/deprecated cmd/fund_index/
  feature_importance) — не фаза 5, не изменялись.

### Фикс (после фазы 5): подписка OrderStreamHandler на уровне процесса, а не per-робот
- **Симптом на проде:** при старте 2-го робота того же счёта — `subscribe order stream for account N: подписчик
  уже подписан на N` → `robot start failed` (Supervisor.reconcile → startRobot).
- **Корень (дизайн):** `OrderStreamHandler` — **account-wide** (процесс-синглтон: слушает заявки ВСЕХ роботов
  счёта и маршрутизирует по метке `comment` в сегменты книг), поэтому НЕ принадлежит конкретному роботу.
  Первоначальная проводка вызывала `OrderStream.Subscribe(handler, account)` из per-робот `Runner.Start` — для
  каждого робота, что и порождало дубль подписки (2-й робот) и в принципе неверную семантику «подписка у
  робота», а не у счёта.
- **Фикс (дизайн-корректный):** подписка процессного хендлера вынесена из Runner и выполняется **один раз на
  процесс** при установлении стрима счёта:
  - `OrderStreamProvider.SetOrderHandler(h)` — регистрирует account-wide хендлер и подхватывает его: на
    активные стримы сразу (идемпотентно) и на каждый вновь создаваемый `Run` (ветка создания стрима).
  - `subscribeToStream(s, subscriber)` — общий идемпотентный путь (по identity subscriber) для `SetOrderHandler`
    и `Subscribe`; `Subscribe` сохранён для остальных подписчиков/тестов.
  - `Runner.Start` больше **не** подписывает хендлер: шаг (8) — только `OrderStream.Run(account, robotID, onLost)`
    (владелец-робот + ре-арм гейта); `OrderSubscriber`/`OrderHandler` убраны из `RunnerDeps`/`RunnerProcessDeps`
    и проводки (`robot_process.go` вызывает `orderStreamProvider.SetOrderHandler(handler)` один раз).
  - `OrderStreamer` (Runner-вид провайдера) упрощён до `Run`/`Release`.
- **Тесты:** `TestProvider_SetOrderHandlerSubscribesOnce` (хендлер подписан один раз при создании стрима;
  второй робот-владелец не дублирует доставку), `TestProvider_SetOrderHandlerWiresExistingStream` (регистрация
  на уже активный стрим, идемпотентно); `TestRunner_Start_WiresOrderStream` больше не ждёт `Subscribe` from
  Runner; `TestProvider_SubscribeQueueDelivers` сохранён (повторная подписка того же подписчика → no-op).
- Верификация: `go vet` clean; `go test -race ./internal/trading_robot/... ./internal/di/... ./internal/events/
  ./internal/monitoring/` — PASS.

### Фикс (уровень 2): владение OrderStream на уровне position manager, без owner/refcount по роботам
- **Корень (следующий уровень той же проблемы):** потребитель заявок счёта — **PositionBook (position
  manager)**, процесс-синглтон, а не робот (роботу события напрямую не приходят). Прежняя проводка оставила
  в `Runner.Start` per-робот `OrderStream.Run(account, robotID, onLost)` — владение/refcount стрима
  скопировано с ценового провайдера, где оно осмысленно (робот подписывает свой движок на цены своего
  символа). Для заявок овнеры — артефакт: стрим жил/гас «по числу роботов», а `onLost` ре-армил гейт
  ОДНОГО робота, хотя потеря стрима account-wide бьёт по всем.
- **Фикс:** владение/жизнь стрима = жизнь процесса (position manager'а):
  - `OrderStreamProvider.Start(accountID, onLost)` (идемпотентно) вместо `Run`+owners/refcount; методы
    `attachOwner/spawnOwnerObserver/dropOwner/Release` и тип `orderStreamOwner` удалены; стрим гасится
    `Stop()` при остановке процесса (`main` после `runSupervisor`).
  - `onLost` — единый **process-wide**: `PositionBook.ResetAllGates()` (ре-арм гейтов reconciled ВСЕХ
    сегментов) + фоновая `ReconcileFromOrders(accountID)` (GetOrders-fallback, снимает гейты на успех).
    Проводка — в `BuildRobotProcess` (closure на `book`).
  - `Runner`: удалены `OrderStreamer`, `deps.OrderStream`, `onLostOrder`, `deps.ResetGate`, `runnerFacade`.
    ResetGate`, `facade.ResetGate`; остаётся фоновая символьная `converge` (ReconcileSymbol, независима от
    стрима). `RunnerProcessDeps`/`NewRunnerWithProcessDeps` — без OrderStream.
  - Метрики стрима: лейбл `{robot}` → `{account}` (потеря account-wide) — `monitoring.OrderStreamMetrics`.
- **Тесты:** `TestProvider_StartIdempotentSubscribesHandlerOnce` (Start один раз, повторный — no-op без
  дубля), `TestProvider_StartBeforeHandlerSubscribed`, `TestProvider_ReconnectExhaustsCallsOnLost`
  (единый process-wide onLost), `TestRunner`-тесты OrderStream удалены (сценарии — провайдер/книга);
  `TestBook_ResetAllGatesRearmsAllSegments`; `order_stream_metrics_test` — лейбл account.
- Верификация: `go vet` clean; `go test -race ./internal/trading_robot/... ./internal/di/... ./internal/events/
  ./internal/monitoring/` — PASS.

<a id="t-31"></a>
## [t-31] order-restoration-refactoring

Фикс фантомного перевода open|closing позиции в failed на рестарте: доверие персист-состоянию для open без
дневных заявок, рассинхрон closing → failed + эскалация. Документация/план — `spec/t-31. order-restoration-refactoring/`.

<a id="t-31-1"></a>
### Фаза 1 — Семантика восстановления open|closing

<a id="t-31-1-1"></a>
#### task-1.1 · refactor: reconcileOpenClosing — фикс open/close семантики
- Финальный fall-through «открывающей нет → phantom-open» заменён на restoreKeptHeld — open без дневных заявок остаётся open (held), НЕ failed; в близ-ветке default: для closing → failInconsistentClosing, для open → сверка открывающей.
- Новый метод failInconsistentClosing = MarkFailed("closing_inconsistent") + removeFromHeld + errors.Errorf; обновлены doc-комментарии reconcileOpenClosing/RestorePositions/restorePhantomOpen.

<a id="t-31-2"></a>
### Фаза 2 — Тесты восстановления под новую семантику

<a id="t-31-2-1"></a>
#### task-2.1 · tests: переписать phantom/foreign под доверие open
- `TestBook_RecoverOpen_PhantomWithoutOrders` переписан в «open без дневных заявок → остаётся open (held), НЕ failed»; `TestBook_RecoverForeignRobotIgnored` — ожидание failed → open.

<a id="t-31-2-2"></a>
#### task-2.2 · tests: регресс-тесты бага и closing-рассинхрона
- Регресс бага: open + OpenOrderID + пустой дневной срез → остаётся open, нет MarkFailed.
- Closing-рассинхрон: терминальный близ REJECTED / отсутствие близ- и открывающих → MarkFailed + RestorePositions возвращает ошибку; контраст — open при том же срезе остаётся open; failMarkFail → обёрнутая ошибка наверх.

<a id="t-31-2-3"></a>
#### task-2.3 · tests: правка комментария TestBook_RestoreLoadsOpenIntoCanon
- Обновлён устаревший комментарий теста («без подтверждения была бы откачена как phantom-open» — неверно: там открывающая FILLED → restoreOpenConfirmed); только комментарий, семантика не меняется.

<a id="t-28"></a>
## [t-28] instance-lease

instance-lease — защита от двух рантаймов на одних роботов: lease/ttl на robot_runs (owner_instance + lease_until), take-over истёкших lease, heartbeat и graceful release. Документация/план — `spec/t-28. instance-lease/`.

<a id="t-28-1"></a>
### Фаза 1 — Схема данных + store-слой

<a id="t-28-1-1"></a>
#### task-1.1 · Миграция add_robot_run_lease
- `20260910000001_add_robot_run_lease.sql`: nullable owner_instance + lease_until; pre-clean живых run'ов ДО `CREATE UNIQUE INDEX robot_runs_one_live_per_robot` (status IN started/running); Down — drop в обратном порядке.

<a id="t-28-1-2"></a>
#### task-1.2 · Модель RobotRun: lease-поля
- Поля `OwnerInstance *string`, `LeaseUntil *time.Time` в RobotRun; колонки добавлены в robot_run_columns/robotRunScan.

<a id="t-28-1-3"></a>
#### task-1.3 · Store-методы lease-протокола
- `AcquireRun` — транзакция: per-robot зачистка NULL/истёкших lease → INSERT с TTL (или NULL, NULL при lease-off) → RETURNING; unique_violation 23505 → sentinel `ErrLeaseHeld`; `RenewLeases`, `SweepExpiredLeases`, `MarkRunRunningGuarded`; FinishRun сбрасывает lease_until, owner сохраняется.
- CreateRun и CloseStuckRuns удалены.

<a id="t-28-1-4"></a>
#### task-1.4 · Интеграционные тесты store
- Реальная БД: захват свободного, ErrLeaseHeld, take-over истёкшего, legacy NULL-lease, lease-off, конкурентная гонка двух горутин (ровно один успех), RenewLeases extend/partial, sweep, MarkRunRunningGuarded, FinishRun, тест миграции down/up.

<a id="t-28-2"></a>
### Фаза 2 — RunManager + supervisor: lease-протокол

<a id="t-28-2-1"></a>
#### task-2.1 · RunManager: StartRun/MarkRunning/sentinel
- `StartRun(ctx, robotID, ownerInstance, leaseTTL, startedAt)` → AcquireRun; ErrLeaseHeld пробрасывается БЕЗ pkg/errors.Wrap (errors.As по 23505 достаёт); `MarkRunning` → MarkRunRunningGuarded, 0 строк → sentinel `ErrLeaseLost`.

<a id="t-28-2-2"></a>
#### task-2.2 · ReasonLeaseLost + onTerm-ветка
- Новый TerminationReason `ReasonLeaseLost` в runner (teardown не трогается); onTerm — отдельная ветка: Finish(crashed, exit_reason=lease_lost) + возврат, БЕЗ MarkError и БЕЗ scheduleRestart.

<a id="t-28-2-3"></a>
#### task-2.3 · Supervisor: heartbeat, sweep, ErrLeaseHeld-ветка
- SupervisorDeps += InstanceID/LeaseTTL; reconcile в начале тика: RenewLeases по всем active (ошибка — Warn, непродлённые → Stop(ReasonLeaseLost)), затем SweepExpiredLeases (только lease-on).
- startRobot: ветка ErrLeaseHeld ПЕРЕД общим Error-логом → rate-limited Warn (30s, часы deps.Now), без failStart; MarkRunning → ErrLeaseLost → не регистрировать в active + Stop(ReasonLeaseLost).

<a id="t-28-2-4"></a>
#### task-2.4 · Unit-тесты supervisor/run_manager
- На фейках: ErrLeaseHeld → робот не в active, без MarkError/backoff, rate-limited Warn; lease-lost → Stop только для потерянных; ошибка RenewLeases — non-fatal; sweep только при lease-on; take-over и «оживший владелец» на двух Supervisor с разными InstanceID; errors.Is через RunManager.

<a id="t-28-3"></a>
### Фаза 3 — DI + конфиг: InstanceID и LeaseTTL

<a id="t-28-3-1"></a>
#### task-3.1 · Config: LeaseTTL
- Поле LeaseTTL в supervisor-конфиге, дефолт 120s; валидация `LeaseTTL >= 3*IntervalReconcile`; парсинг lease_ttl (rawDuration) из YAML/env.

<a id="t-28-3-2"></a>
#### task-3.2 · DI: newInstanceID + проводка
- `newInstanceID()` = `<uuid>@<host>:<pid>`; env ROBOT_LEASE_TTL; ОБЯЗАТЕЛЬНО проводка instanceID через supervisor_wiring.go в SupervisorDeps.InstanceID (пустая строка = lease-off).

<a id="t-28-3-3"></a>
#### task-3.3 · Unit-тесты config/di
- config: дефолт, YAML, env, валидация (граница ровно 3x — ок, меньше — ошибка); di: формат newInstanceID, проводка InstanceID/LeaseTTL в SupervisorDeps, lease-off при пустом InstanceID.

<a id="t-27"></a>
## [t-27] persistent-closing

Персистентное закрытие: статус `closing` в БД до размещения близ-ордера, восстановление open|closing позиций по брокеру без повторного размещения. Документация/план — `spec/t-27. persistent-closing/`.

<a id="t-27-1"></a>
### Фаза 1 — Store-слой: статус closing и пер-операционные переходы

<a id="t-27-1-1"></a>
#### task-1.1 · Константа closing + рефактор transition на пер-операционные from-статусы
- `PositionStatusClosing="closing"` в finam_position.go; допустимые from-статусы общего transition вынесены в параметр (был хардкод draft|open) — инвариант «недопустимый переход — ошибка» и идемпотентность не ослабляются.

<a id="t-27-1-2"></a>
#### task-1.2 · Операции перехода closing: MarkClosing/RevertClosing/SetCloseOrderID/ClosePosition-from-closing/MarkFailed-from-open + выборка
- `MarkClosing(id, closeOrderID, requestedAt)` — open→closing + аудит; `RevertClosing` — closing→open + очистка close_order_id; `SetCloseOrderID` — проставление/сверка у уже-closing без новой аудит-записи, идемпотентно, обновление на более поздний активный близ-ордер по TransactAt.
- ClosePosition допускает from closing; MarkFailed — from open (phantom-open open_not_confirmed); выборка `GetClosingOrOpenPositionsByRobot` (open|closing).

<a id="t-27-1-3"></a>
#### task-1.3 · Store unit-тесты новых переходов
- Тесты MarkClosing/RevertClosing (корректные и недопустимые переходы), SetCloseOrderID (идемпотентность, обновление на поздний активный), ClosePosition из closing, MarkFailed из open, выборка open+closing, аудит position_events.

<a id="t-27-2"></a>
### Фаза 2 — Интерфейс positionStore и книга (book)

<a id="t-27-2-1"></a>
#### task-2.1 · Расширение интерфейса positionStore в shared.go
- В интерфейс добавлены MarkClosing, RevertClosing, SetCloseOrderID, GetClosingOrOpenPositionsByRobot; фейки (fakePositions, benchPositionStore) обновлены.

<a id="t-27-2-2"></a>
#### task-2.2 · onCloseSignal: перевод в closing до размещения
- После гейтов в коротком гейт-локе резервируется pending, вне лока вызывается MarkClosing; при сбое — снятие pending (rollback) и критическая ошибка, close НЕ размещается; in-memory снапшоты byPos/bySymbol обновляются на closing (held-closing в GetPosition).

<a id="t-27-2-3"></a>
#### task-2.3 · applyCloseResult: успех→ClosePosition, неуспех→RevertClosing
- success → ClosePosition (closing→closed) + удаление из канона + снятие pending; failure → RevertClosing (closing→open) + снятие pending; сбой персиста — критическая эскалация, pending не снимается до успешного персиста.

<a id="t-27-2-4"></a>
#### task-2.4 · GetPosition held-closing + open-гейт onOpenSignal
- GetPosition возвращает held open|closing|pending (heldOfLocked); openOfLocked остаётся строго open; onOpenSignal гейтится held-проверкой (включая closing) — блокировка второго open.

<a id="t-27-2-5"></a>
#### task-2.5 · Book unit-тесты (closing-флоу)
- Тесты: happy close через closing, failure → revert в open, сбой MarkClosing → крит без pending, GetPosition возвращает closing, onOpen блокируется при closing, повторный близ-сигнал отклоняется; AC-EDGE.14 (restored-holding closing не даёт open и close).

<a id="t-27-3"></a>
### Фаза 3 — Восстановление open|closing (book_recovery + facade)

<a id="t-27-3-1"></a>
#### task-3.1 · RestorePositions: единый алгоритм сверки open|closing по брокеру
- Загрузка open+closing+draft по символу; ранний выход без GetOrders, если сверять нечего; иначе один GetOrders с индексацией заявок по parseOrderLabel и фильтром robotID.
- Классификация: близ-ордер FILLED→closed, ACTIVE→closing + SetCloseOrderID БЕЗ размещения; сверка открывающего: FILLED→open, отсутствует/терминальный→MarkFailed(open_not_confirmed), ACTIVE→open + Warn; восстановленная closing кладётся в held идемпотентно (дедуп по positionID); сбои — критическая ошибка наверх.

<a id="t-27-3-2"></a>
#### task-3.2 · Facade.Restore: без re-issue, логирование восстановленных closing
- Restore НЕ публикует близ-сигнал и не пере-размещает близ (Q1); восстановленные closing логируются с robot_id/run_id/symbol/position_id/order_id и причиной классификации (filled/active/trusted).

<a id="t-27-3-3"></a>
#### task-3.3 · Book_recovery/facade unit + e2e тесты (recordingOrderPlacer)
- Табличные unit-тесты: open|closing × {FILLED/ACTIVE/no-order/terminal} × {side совпадает/отличается}, «последняя по TransactAt», идемпотентность Restore, ранний выход GetOrders, критические сбои.
- e2e: крэш после размещения close + рестарт → FILLED→closed, ACTIVE→closing, к брокеру повторно ордер НЕ уходит (Q1).

<a id="t-27-4"></a>
### Фаза 4 — Движок: last-day при held-closing

<a id="t-27-4-1"></a>
#### task-4.1 · last-day: closing как близ-идущая, корректный stop
- В last-day ветке позиция со статусом closing трактуется как близ-идущая (НЕ «has open position»), без ложного CRITICAL; корректное завершение через BizStop (last_day → stopped); тест в engine_test.

<a id="t-27-5"></a>
### Фаза 5 — Интеграционные БД-тесты и финальная сборка

<a id="t-27-5-1"></a>
#### task-5.1 · БД-интеграция статусов/аудита
- БД-тесты (TEST_DATABASE_URL): переходы open→closing→closed и closing→open, аудит position_events (from/to/order_id), выборка open+closing, SetCloseOrderID без дублирующего аудита.

<a id="t-24"></a>
## [t-24] multi-robot

Multi-robot через супервизор/контроллер ЖЦ (Вариант C): Runner как per-robot компоновщик, Supervisor — control-plane жизненного цикла N роботов, Bootstrap процесса с seed из config/robot/*.yaml. Документация/план — `spec/t-24. multi-robot/`.

<a id="t-24-1"></a>
### Фаза 1 — Интерфейсы и контракты ядра (инфраструктура)

<a id="t-24-1-1"></a>
#### task-1.1 · BizStop — типизированный бизнес-стоп движения
- Тип `BizStop` (единственный вид last_day, без поля Kind), errors.As-совместимый; контракт классификации (errors.As первым шагом) зафиксирован тестом; потеря цен — не бизнес-стоп (onLost/reason lost).

<a id="t-24-1-2"></a>
#### task-1.2 · Конфиг supervisor: блок с дефолтами
- Блок `supervisor:` (interval_reconcile, restart_backoff_step/max/limit) с дефолтами, парсинг yaml/env, валидация (NaN/отрицательные/max<step — ошибка старта); health:-часть — вне (t-26).

<a id="t-24-1-3"></a>
#### task-1.3 · Движок: Engine-интерфейс, SendPrice, хелс-снимок, типизированный стоп last_day, recover
- `engine.New` возвращает Engine с интерфейсом `Run + SendPrice(ctx,*store.PriceCandle)`; экспонирован хелс-снимок (задел t-26); выход last_day — как BizStop-ошибка (не краш, не самозакрытие канала).
- recover на границе run() + defer unlock (паника-политика A).

<a id="t-24-1-4"></a>
#### task-1.4 · Backoff — in-memory экспоненциальный рестарт
- Экспоненциальный backoff с step/max/счётчиком последовательных рестартов; исчерпание лимита → error без авто-рестарта; состояние in-memory (сбрасывается при рестарте процесса).

<a id="t-24-1-5"></a>
#### task-1.5 · Фабрика стратегий — задел
- Дешёвый map StrategyType → constructor (один тип FuturesSimpleConfig); контракт `Strategy.HandleCandle` не меняется.

<a id="t-24-2"></a>
### Фаза 2 — Доменные правки (поддержка Runner/Supervisor)

<a id="t-24-2-1"></a>
#### task-2.1 · RobotService: ListRunning + mapper + EnsureRunning не-перезапись
- Добавлены `ListRunning()` (чтение желаемого состояния) + mapper store.Robot→RobotConfig.
- `EnsureRunning` НЕ перезаписывает stopped/error/pending_stop существующего робота на running (вопреки upsert CreateOrGetByName).

<a id="t-24-2-2"></a>
#### task-2.2 · Провайдер: полная идентификация, детерминированный Stop(symbol), reason lost, zap
- dispatchBar сверяет полную идентификацию (Ticker + SecurityBoard/MIC); Stop(symbol) дожидается отвязанного ctx-наблюдателя — закрыта гонка stop→start на том же symbol.
- Передача onLost-причины (reason lost); перевод stdlib log.Printf на процессный zap-логгер.

<a id="t-24-2-3"></a>
#### task-2.3 · Книга: дедуп addOpen по positionID
- `addOpen` дедуп по positionID — идемпотентный повторный Restore в переживающий сегмент (было append без дедупа).

<a id="t-24-2-4"></a>
#### task-2.4 · AsyncBus: recover на границе воркера + defer unlock
- recover на границе воркера робота: паника per-робот → локальная эскалация владельца (onFatal), не смерть процесса; мутексы снимаются через defer (нет дедлока сегмента/шины).

<a id="t-24-2-5"></a>
#### task-2.5 · Metrics: обратная совместимость существующего /metrics
- Существующий /metrics (promhttp), recorder-метрики и БД-gauge'ы не переименовываются; регистрация в reg остаётся уникальной; новые коллекторы/хелсчеки не добавляются (t-26).

<a id="t-24-3"></a>
### Фаза 3 — Runner — per-робот компоновщик (без своей горутины)

<a id="t-24-3-1"></a>
#### task-3.1 · Runner: композиция одного робота
- `Start(ctx, robot, runID)` придерживается упорядоченного контракта (SetRunID/SetExchange → Restore → facade.Start → engine.Run → наблюдатель Errors() немедленно → provider.Run+Subscribe); один и тот же ctx в engine.Run и provider.Run.
- `Stop(reason,err)` = cancel() + facade.Stop() — локальный teardown без Finish/статусов (их делает супервизор); атрибуты RobotID/Symbol/RunID, производный logger; сборка стратегии через фабрику.

<a id="t-24-4"></a>
### Фаза 4 — Supervisor — control-plane ЖЦ

<a id="t-24-4-1"></a>
#### task-4.1 · Supervisor: реестр, реконсиляция, классификация, C4, graceful
- Реестр map[robotID]*runnerHandle (starting/running/stopping/backoff/error); цикл по тику interval_reconcile: чтение желаемого `RobotService.ListRunning`, startRobot/stopRobot, обработка pending_stop.
- Классификация терминаций (BizStop→краш→штатный), backoff (task-1.4), C4-валидация (account,symbol), graceful shutdown (cancel → ждать errCh → asyncBus.Close(timeout) → Stop → Finish+MarkStopped); наблюдатель Errors() навешивается сразу после engine.Run; паника B — fail-fast.

<a id="t-24-5"></a>
### Фаза 5 — Bootstrap и интеграция процесса

<a id="t-24-5-1"></a>
#### task-5.1 · DI-контейнер: сборка Supervisor, seed-ридер, логгер процесса
- Контейнер собирает Supervisor, seed-ридер желаемого состояния и единый логгер процесса (LOG_DIR/флаг, один файл с ротацией, лейблы robot_id/run_id/symbol); провайдер переведён на zap; HealthRegistry — вне (t-26).

<a id="t-24-5-2"></a>
#### task-5.2 · main.go: Bootstrap процесса
- Bootstrap: общий слой из DI → Supervisor.Run(ctx); seed config/robot/*.yaml (glob) через EnsureRunning; SIGINT/SIGTERM → graceful через супервизор; сохранён существующий /metrics; убран односимвольный hardcode шагов 1-7; хелс-эндпоинты не добавляются (t-26).

<a id="t-24-5-3"></a>
#### task-5.3 · Примеры seed-конфигов config/robot/*.yaml
- Примеры валидных seed-конфигов (FuturesSimpleConfig) + документация формата; невалидный seed не роняет процесс.

<a id="t-24-6"></a>
### Фаза 6 — Доработки по final-verification (Findings 1–6)

<a id="t-24-6-1"></a>
#### task-6.1 · Движок эмиттит BizStop{last_day} в errCh (F1)
- Обе last-day ветки engine.run отправляют в errCh `*engine.BizStop{Symbol}` вместо голого return, через тот же sync.Once (escalateOnce) — без конфликта с параллельным escalate-крашем; тесты LastDayOfAppeal обновлены + errors.As(&BizStop).

<a id="t-24-6-2"></a>
#### task-6.2 · engine.Engine.HealthSnapshot — интерфейс-задел (F2)
- `HealthSnapshot() HealthInfo {LastProcessedAt, PricesFlowing/LoopAlive, ContextDone, ErrChOpen}` на атомиках; построение наблюдаемости поверх — t-26; unit-тест снимка.

<a id="t-24-6-3"></a>
#### task-6.3 · Дедуп addOpen по positionID (F3)
- Гейт «позиция уже в каноне (byPos)» → no-op до append/bySymbol; повторный Restore идемпотентен; unit-тест «два addOpen одного снимка → одна позиция».

<a id="t-24-6-4"></a>
#### task-6.4 · Синхронизация документации (F4/F5/F6)
- requirements/acceptance_criteria: BizStop/дедуп отмечены реализованными; AC-HAPPY.4 MIC-часть отложена (board отсутствует в store.PriceCandle); proposal актуализирован (путь runner/ → supervisor/, Errors()/Done(), опечатки).

<a id="t-25"></a>
## [t-25] multi-symbol-price-provider

RealtimePriceCandleProvider переведён на поддержку нескольких символов: per-symbol стримы/подписки, роутинг свечей, per-symbol reconnect и изоляция эскалации. Документация/план — `spec/t-25. multi-symbol-price-provider/`.

<a id="t-25-1"></a>
### Фаза 1 — Мультисимвольная структура и полный рефакторинг провайдера

<a id="t-25-1-1"></a>
#### task-1.1 · Типы symbolStream/subscriberQueue + ReconnectConfig/опции + конструктор
- Per-symbol `symbolStream` (ticker/timeframe, stream/barChan, дочерний ctx/cancel, backoff-состояние) и `subscriberQueue` (очередь + дочерний sq.ctx) вместо одиночных полей.
- `ReconnectConfig{InitialBackoff,MaxBackoff,MaxAttempts}` (default 1s/30s/5), опции `WithReconnect(cfg)`/`WithClock(after)`; конструктор `NewRealtimePriceCandleProvider(client, opts ...Option)`.

<a id="t-25-1-2"></a>
#### task-1.2 · Мультисимвольный API жизненного цикла (Run/Subscribe/Unsubscribe/Stop/Stop()/IsRunning)
- `Run(ctx, symbol, timeframe, onLost)` — создание symbolStream, валидация формата, повторный Run на открытый символ / Run после глобального Stop() — error; отмена внешнего ctx → Stop(symbol), не глобальный.
- Subscribe/Unsubscribe по (sub, symbol) с очередью/воркером на подписчика; идемпотентный `Stop(symbol)` в порядке stream.cancel() → закрыть стрим → sq.cancel() ДО stream.wg.Wait(); `Stop()` итерирует все стримы.

<a id="t-25-1-3"></a>
#### task-1.3 · Роутинг dispatchBar + per-symbol reconnect с cfg/after/Ticker
- `dispatchBar` рассылает свечу только подписчикам своего стрима с обязательной сверкой `candle.Ticker == stream.ticker`.
- Per-stream reconnect с backoff по cfg и отменяемым ожиданием через `after(d)`; исчерпание → onReconnectExhausted + отмена стрима и подписчиков + отцепление, стрим не «воскрешается».

<a id="t-25-1-4"></a>
#### task-1.4 · Миграция существующих тестов под новые сигнатуры/поля
- 9 существующих тестов переведены на Run+Subscribe(sub,symbol), IsRunning(symbol); reconnect-тайминг — через `WithReconnect(cfg)`+`WithClock(after)` без хака initialBackoff и реальных time.Sleep.

<a id="t-25-2"></a>
### Фаза 2 — Новые multi-symbol тесты (роутинг, изоляция, гонки/утечки)

<a id="t-25-2-1"></a>
#### task-2.1 · Multi-symbol роутинг, защита Ticker, fan-in
- Два символа в одном провайдере — каждый подписчик получает свои свечи; свеча символа A не доставляется подписчику B; несколько разных подписчиков на один стрим (fan-in) получают свечи символа.

<a id="t-25-2-2"></a>
#### task-2.2 · Per-symbol reconnect/эскалация и изоляция; детерминированный тайминг
- Reconnect/исчерпание одного символа зовёт его onLost, другие живут; конфигурируемый backoff и детерминированный тайминг через WithReconnect+WithClock.
- Отмена внешнего ctx Run останавливает только свой символ; остановка одного не влияет на другой.

<a id="t-25-2-3"></a>
#### task-2.3 · Жизненный цикл подписчиков/стопов и гонки/утечки под -race
- Отписка последнего подписчика: стрим живёт, повторная подписка работает; повторные Run/Subscribe, Subscribe без Run, Stop отсутствующего — ошибки/no-op по AC; исчерпанный символ отцеплен без утечки.
- Конкурентные Stop(symbol)+Stop() без двойного close; конкурентный dispatchBar с Stop/Unsubscribe без паник/гонок — всё под -race и goroutine-leak check.

<a id="t-25-3"></a>
### Фаза 3 — Обновление потребителей API (2 main.go)

<a id="t-25-3-1"></a>
#### task-3.1 · cmd/trading_robot/main.go → новый API
- `SetOnReconnectExhausted(...)+Run(ctx,symbol,timeframe)` заменены на единый `Run(ctx, rc.Symbol, timeframe, onLost)`, где onLost отменяет контекст робота; `Subscribe(eng)` → `Subscribe(eng, rc.Symbol)`.

<a id="t-25-3-2"></a>
#### task-3.2 · cmd/trading_robot_deprecated/main.go → новый API
- Вызовы Run/Subscribe обновлены под новые сигнатуры; SetOnReconnectExhausted убран.

<a id="t-22"></a>
## [t-22] async-bus

async-bus: перенос доставки торгового пути робота на асинхронную шину — per-робот воркер/очередь, пер-символьный chain-gate без потерь, inline Executor без публичных хопов execution.request/result, метрики async-слоя. Документация/план — `spec/t-22. async-bus/`.

<a id="t-22-1"></a>
### Фаза 1 — Async-ядро: роутер, очередь на робота, воркер, chain-gate, Close/drain

<a id="t-22-1-1"></a>
#### task-1.1 · AsyncBus + Router по RobotID + ротация роботов
- AsyncBus.Publish(sig) по sig.RobotID в очередь робота (издатель не блокируется); игнор пустого/чужого/неизвестного/неактивного робота; RegisterRobot/UnregisterRobot; per-робот очередь/воркер (мульти-роботы с самого начала, B1).

<a id="t-22-1-2"></a>
#### task-1.2 · Воркер робота и жизненный цикл Start/Stop
- Воркер-горутина на робота; повторный Register без двойной доставки; валидация аргументов.

<a id="t-22-1-3"></a>
#### task-1.3 · Chain-gate (HOLD) + накопление без потерь + эскалация ошибки
- Последовательный воркер: S(n) не диспатчится до ack in-flight; накопление без дропов, издатель не блокируется.
- Ошибка цепочки эскалируется критически (onFatal) и останавливает воркера (AC-ERR.8, треб. 23).

<a id="t-22-1-4"></a>
#### task-1.4 · Close(ctx, timeout): стоп приёма + drain всех воркеров
- Закрытие роутера, drain всех очередей, ожидание воркеров; таймаут через context.WithTimeout; воркер завязан на корневой ctx шины — при таймауте отменяется (in-flight видит ctx.Done), graceful shutdown без утечки горутины.

<a id="t-22-2"></a>
### Фаза 2 — Асинхронная цепочка исполнения робота (сегмент + executor + фасад + движок + main)

<a id="t-22-2-1"></a>
#### task-2.1 · Сегмент отдаёт request/draft воркеру (без Publish execution.request)
- bookSegment: onOpenSignal/onCloseSignal возвращают готовый ExecutionRequest (+signalOutcome), а НЕ публикуют execution.request; HandleStrategySignal отдаёт request воркеру.
- Гейты pending/duplicate_open/open_pending и валидация PositionID (N5) сохранены; CreatePosition(draft) — как есть (AC-ERR.2); applyOpenResult/applyCloseResult вызываются воркером (игнор неизвестного RequestID, AC-EDGE.3); факты книги не менялись.

<a id="t-22-2-2"></a>
#### task-2.2 · Executor inline (не подписчик execution.request): возврат исхода с Critical
- Публичный метод размещения вызывается воркером inline; сохранены seen-идемпотентность по RequestID (AC-RACE.1/HAPPY.8), персист заявки finam_orders и метки robotID:positionID:side.
- Исход возвращается воркеру: success, сбой размещения (≠критич., draft→failed, AC-ERR.1), критический персист размещённого ордера (Success:false, Critical:true, AC-ERR.3/7) — без публикации ExecutionResult.

<a id="t-22-2-3"></a>
#### task-2.3 · Worker-цепочка исполнения в одной горутине (сегмент→executor→apply)
- Воркер робота исполняет всю цепочку в своей горутине: сигнал → сегмент (гейт+draft/request) → Executor inline → применение результата; порядок S1→e1→S2→e2 гарантируется горутиной (AC-HAPPY.5/6); PlaceOrder блокирует только свой воркер (AC-HAPPY.4).
- Ошибка на любом этапе (сегмент/apply) → error → AsyncBus эскалирует критически (AC-ERR.8); бизнес-исходы (AC-ERR.1) — НЕ ошибки (робот жив).

<a id="t-22-2-4"></a>
#### task-2.4 · Фасад владеет воркером/очередью + эскалация per-робот
- RobotPositionFacade владеет воркером/очередью: Start создаёт очередь+воркера и регистрирует robotID в Router (chain-хендлер, onFatal), Stop дренирует/удаляет; GetPosition работает после Stop (AC-EDGE.5); порядок Restore→Start при рестарте (AC-EDGE.12).
- Ошибка цепочки эскалируется критически (треб. 23), порог некритичных сбоев, Critical от Executor → стоп ТОЛЬКО своего робота (AC-ERR.4/5/7).

<a id="t-22-2-5"></a>
#### task-2.5 · Движок публикует signal в AsyncBus (без барьера) + decision-freshness
- Публикация strategy.signal асинхронна (движок не ждёт результата, нет барьера); свежесть решения — доменное правило стратегии: закрытие только при position != nil && Open; инвалидный close на фактическом nil-снапшоте НЕ эмитится, оценка повторяется на следующих свечах (AC-EDGE.10/11).

<a id="t-22-2-6"></a>
#### task-2.6 · main.go: композиция async-шины + Close(drain) до RunManager.Finish
- Композиция AsyncBus + робота(-ов) через фасад (Start/Stop вместо подписок); разделяемый Executor.
- Остановка встраивает AsyncBus.Close(ctx, timeout) — drain воркеров и доигрывание in-flight — ДО RunManager.Finish/MarkStopped (errCh больше не гарантирует доигранную in-flight, треб. 12/п.2); по timeout — восстановимый выход (AC-ERR.6).

<a id="t-22-3"></a>
### Фаза 3 — Метрики воркеров/очередей

<a id="t-22-3-1"></a>
#### task-3.1 · Метрики AsyncBus/воркера с robotID-лейблом в /metrics
- Метрики async-слоя в общий /metrics с robotID-лейблом: размер очереди gauge, латентность обработки воркера, in-flight, HOLD, применённые. Drop-счётчиков нет (дропы отменены, треб. 13/15); cap/эскалация по размеру не вводятся.

<a id="t-22-4"></a>
### Фаза 4 — Интеграционные тесты и regression-проверка

<a id="t-22-4-1"></a>
#### task-4.1 · Интеграционные тесты open/close через воркер + сбои + shutdown
- Интеграционные тесты (реальная БД) прохода open/close через воркер с персистом позиций/заявок, сбоев размещения/персиста, graceful shutdown; фейки — только для orderPlacer/брокера.

<a id="t-22-4-2"></a>
#### task-4.2 · Независимость роботов и regression (position.updated no-op)
- Независимость двух роботов при конкурентном исполнении; regression: position.updated остаётся no-op.

<a id="t-22-5"></a>
### Фаза 5 — Доработки по финальной верификации (M1 комментарий, M2 gauge очереди)

<a id="t-22-5-1"></a>
#### task-5.1 · M1 — уточнить комментарий bus в universal_classic.go
- Комментарий узкого интерфейса bus обновлён: реализуется *events.AsyncBus (живой робот, T-22) и *events.InMemoryBus (бектест/сравнение стратегий). Поведение не меняется.

<a id="t-22-5-2"></a>
#### task-5.2 · M2 — gauge глубины очереди декрементируется на dequeue
- RobotQueueDepth (async_robot_queue_depth, AC-HAPPY.13) отчитывается при извлечении сигнала (len(queue) после удаления) и при отбрасывании остатка/завершении drain — 0; gauge, не counter, дропы не вводятся.
- M3 (удаление легаси InMemoryBus) — отклонено: шина нужна бектест-харнессу cmd/strategy_comparison_tests.

<a id="t-23"></a>
## [t-23] position-manager-refactoring

Общий PositionManager: ядро PositionBook (факты по позициям, гейты, восстановление) + per-robot фасады RobotPositionFacade, вынос эскалации из Executor, fail-fast движка. Документация/план — `spec/t-23. position-manager-refactoring/`.

<a id="t-23-1"></a>
### Фаза 1 — События шины: RobotID/PositionID/Critical (инфраструктура)

<a id="t-23-1-1"></a>
#### task-1.1 · Расширить события в events/types.go
- В `StrategySignal` добавлены обязательные `RobotID` (заполняет стратегия) и `PositionID` (только на IntentClose); в `ExecutionResult` — признак `Critical`.
- Базовое изменение контрактов событий, от которого зависят все дальнейшие фазы (M1/N1/N5/K1).

<a id="t-23-1-2"></a>
#### task-1.2 · Обновить конструкторы StrategySignal в тестах/издателе (M1)
- Приведены к новым полям места создания `StrategySignal`: bus_test, bench, strategy_comparison_tests (RobotID; PositionID при IntentClose), литералы — с явными именами полей.

<a id="t-23-2"></a>
### Фаза 2 — Метрики: robotID в SignalRejected (C2/M5/M2)

<a id="t-23-2-1"></a>
#### task-2.1 · Обновить metricsRecorder и TradingRecorder
- Сигнатура `SignalRejected(symbol, reason)` → `SignalRejected(robotID, symbol, reason)`; prometheus-лейблы НЕ расширены (M2 отложено).

<a id="t-23-2-2"></a>
#### task-2.2 · Обновить тесты/использования SignalRejected
- Все вызовы `SignalRejected` переведены на robotID-аргумент; fake metricsRecorder проверяет robotID-лейбл (AC-HAPPY.8).

<a id="t-23-3"></a>
### Фаза 3 — Ядро PositionBook (факты, гейты, восстановление в канон)

<a id="t-23-3-1"></a>
#### task-3.1 · book.go: PositionBook + bookSegment + интерфейс ядра
- PositionBook (робот-агностичное) с сегментами по robotID: канон `byPos`/`bySymbol`, pending/pendingPos, doors, segMu per-сегмент.
- Методы без явного robotID (сегмент держит фасад); инвариант v1 (≤1 открытая на (robotID,symbol)) + комментарий-задел (doors/срез).

<a id="t-23-3-2"></a>
#### task-3.2 · book_recovery.go: восстановление в канон (N3) + side-сверка (N4)
- Логика восстановления «как факт» перенесена из Manager: parseComment извлекает side из метки `robotID:positionID:side`, restoreOpen/Pending/Rollback пишут в канон byPos/bySymbol, а не в symbol-ключевые карты (N3).
- Side метки — доп. сверка с d.Side (AC-EDGE.12); локальная заявка противоположной стороны не считается открывающей (AC-EDGE.10).

<a id="t-23-3-3"></a>
#### task-3.3 · book.go: обработка сигналов/результатов в каноне книги
- onOpenSignal/onCloseSignal/applyOpenResult/applyCloseResult/findPending в ядре: draft→ExecutionRequest, применение результата (draft→open / open→closed) в канон, снятие pending, валидация PositionID на close (N5), гейты pending/doors.
- SQL/Publish ВНЕ segMu (V-20); escalate-решения возвращаются наружу (ядро не эскалирует само).

<a id="t-23-4"></a>
### Фаза 4 — Фасад RobotPositionFacade (жизненный цикл, подписки, эскалация)

<a id="t-23-4-1"></a>
#### task-4.1 · facade.go: RobotPositionFacade + жизненный цикл
- Per-робот фасад владеет robotID/runID/exchange/accountID: started/Start/Stop (GetPosition работает и после Stop, AC-EDGE.5), onFatal/escalate/fatalOnce (эскалация per-робот), metrics с robotID-лейблом.
- GetPosition/Restore делегируют своему сегменту книги; compile-time: `var _ positionManager` / `var _ fatalHandlerSetter`.

<a id="t-23-4-2"></a>
#### task-4.2 · facade.go: подписки на шину + роутинг по robotID (Q5) + Unsubscribe (B2)
- Фасад подписывается на strategy.signal и execution.result и фильтрует «свои» события: сигнал по `sig.RobotID` (пустой/чужой игнорируется всеми фасадами, AC-EDGE.11), результат по принадлежности requestID к своему pending (AC-EDGE.2).
- Игнор критичности из результата → escalate (K1, AC-ERR.6); Unsubscribe при Stop/рестарте (B2).

<a id="t-23-5"></a>
### Фаза 5 — Общий Executor: вынос эскалации + признак Critical (K1)

<a id="t-23-5-1"></a>
#### task-5.1 · executor.go: убрать эскалацию, добавить Critical в результат
- Из Executor удалены onFatal/fatalOnce/SetFatalHandler/escalate (K1).
- Сбой персиста размещённого ордера (ордер у брокера, не в БД) → `ExecutionResult{Success:false, Critical:true}` (AC-ERR.6/7); обычный сбой размещения → Success:false → draft→failed.

<a id="t-23-5-2"></a>
#### task-5.2 · executor.go: пометить процессную семантику started/метрик (M4)
- started/UseStart/Stop и метрики помечены комментариями как процессные (M4 — задел, поведение в T-23 не менять).

<a id="t-23-6"></a>
### Фаза 6 — Движок: New возвращает error, fail-fast (M6)

<a id="t-23-6-1"></a>
#### task-6.1 · engine.go: сигнатура New (*engine, error) + fail-fast
- `engine.New` → `(*engine, error)` с fail-fast при нереализованном `fatalHandlerSetter` (M6/AC-ERR.3) вместо молчаливого игнорирования.
- `WireFatal(ex)` удалён (K1): эскалация фасада провязывается в конструкторе.

<a id="t-23-6-2"></a>
#### task-6.2 · engine_test.go: актуализировать под новую сигнатуру
- Тесты переведены на error-возврат New; WireFatal-тест удалён; добавлен тест fail-fast для не-фасада (AC-ERR.3).

<a id="t-23-7"></a>
### Фаза 7 — Композиция main: общий PositionBook/Executor, per-robot фасад/стратегия

<a id="t-23-7-1"></a>
#### task-7.1 · main.go: композиция PositionBook + фасад + движок + общий Executor
- Один PositionBook и общий Executor на процесс; per-робот фасад + движок (M3 — движку фасад, ядро движку не видно); `eng.WireFatal(ex)` убран; Restore через фасад до engine.Run.
- Комментарии-заделы B1 (один робот хардкодом), C4 (дублирующий символ не валидируем), B2, M4.

<a id="t-23-7-2"></a>
#### task-7.2 · N1: robotID/runID в конструктор стратегии, PositionID на close
- `NewFuturesUniversalClassic` получает robotID/runID; publishSignal заполняет `Signal.RobotID`, на IntentClose — `Signal.PositionID` из снапшота GetPosition (N5).

<a id="t-23-7-3"></a>
#### task-7.3 · Убрать устаревшие manager_test/manager-конструкторы (переход на book+facade)
- manager.go редуцирован до book.go/facade.go; manager_test заменён покрытием book_test/facade_test; не осталось `position.NewManager` и старых карт open[symbol].

<a id="t-21"></a>
## [t-21] robot-refactoring

Рефакторинг торгового робота в event-driven (eventual) архитектуру: event bus, двухфазное создание позиции (draft→open/failed), PositionManager и Executor как единые точки ответственности, упрощение Engine и удаление устаревшего, восстановление позиции через брокерскую заявку. Документация/план — `spec/t-21. robot-refactoring/`.

<a id="t-21-0"></a>
### Фаза 0 — Перенос пакета робота в internal/trading_robot

<a id="t-21-0-1"></a>
#### task-0.1 · git mv файлов робота
- Механический перенос engine, strategies, order_management, robot_service.go, run_manager.go, robot_config.go, helper в `internal/trading_robot` — чистое перемещение без правки логики.

<a id="t-21-0-2"></a>
#### task-0.2 · Фикс импортов после переноса
- Обновлены импорты internal/trading_system → internal/trading_robot в cmd/trading_robot/main.go, internal/di/container.go и внутри перенесённых пакетов; `go build ./...` зелёный, исследовательский стек не затронут (AC-EDGE.7).

<a id="t-21-1"></a>
### Фаза 1 — Инфраструктура Event Bus (internal/events)

<a id="t-21-1-1"></a>
#### task-1.1 · Типы событий и топики
- `internal/events/types.go`: базовый Event{Topic(), Timestamp()}; StrategySignal (IntentOpen/IntentClose, RequestID uuid), ExecutionRequest (RobotID/RunID/Exchange/PositionID), ExecutionResult, PositionEvent.
- Топики strategy.signal / execution.request / execution.result / position.updated.

<a id="t-21-1-2"></a>
#### task-1.2 · In-memory синхронный Event Bus
- `internal/events/bus.go`: NewInMemoryBus, Publish/Subscribe — синхронная (та же горутина) детерминированная доставка (V-21); неподписанные топики — no-op; debug-логи публикации/латентности.
- TODO-комментарий про async-перевод (tech debt, V-21).

<a id="t-21-1-3"></a>
#### task-1.3 · Unit-тесты events (вкл. race)
- Publish/subscribe, no-op топики, отписка, конкурентная доставка; `go test -race` (AC-RACE.3), покрытие 80% (треб. 31).

<a id="t-21-2"></a>
### Фаза 2 — Данные и аудит: enum-status позиции + position_events

<a id="t-21-2-1"></a>
#### task-2.1 · Миграция enum status в finam_positions
- Goose-миграция: колонка status (draft/open/closed/failed) вместо is_open; opened_at nullable, проставляется на open, не на draft ([C]); индекс (robot_id,is_open) → (robot_id,status) частичный по открытым ([B]).

<a id="t-21-2-2"></a>
#### task-2.2 · Миграция таблицы position_events
- Append-only журнал переходов (position_id/robot_id/run_id/symbol, from_status→to_status, ts, request_id/order_id) без UPDATE/DELETE; finam_positions остаётся источником истины.

<a id="t-21-2-3"></a>
#### task-2.3 · Поле status и методы двухфазного создания в PositionStore
- FinamPosition: IsOpen→Status; PositionStore: CreatePosition(status=draft, без open_order_id), MarkOpen(+opened_at), MarkFailed, ClosePosition→closed, GetOpenPositionsByRobot (status=open), GetDraftPositionsByRobot; CountByIsOpen заменён ([B]).

<a id="t-21-2-4"></a>
#### task-2.4 · Транзакционные методы unit-of-work (переход + аудит)
- MarkOpen/MarkFailed/ClosePosition/откат draft — переход в finam_positions и запись position_events в одной sql.Tx ([F], AC-RACE.5); одиночные методы переписаны на *Tx-варианты.

<a id="t-21-2-5"></a>
#### task-2.5 · OrderPlaceTimeout 10s → 5s
- `internal/config/timeout.go`: OrderPlaceTimeout = 5s (V-22, треб. 39); GracefulShutdownTimeout остаётся 5s.

<a id="t-21-2-6"></a>
#### task-2.6 · Integration-тесты store против реальной БД
- TEST_DATABASE_URL: миграции статуса и position_events, двухфазное создание (draft→open/failed), транзакционность перехода+аудита, идемпотентность create order.

<a id="t-21-3"></a>
### Фаза 3 — PositionManager — единственный источник истины позиции

<a id="t-21-3-1"></a>
#### task-3.1 · Manager: подписки, pending-гейт, риск-валидация
- `position.NewManager(bus, store, robotID, runID, exchange, logger)` — подписки на strategy.signal и execution.result; валидация интента (in_flight / duplicate_open / no_position) с метрикой и отклонением.
- pending[symbol]=RequestID+positionID (решение [D]) ставится до Publish и снимается по ExecutionResult.

<a id="t-21-3-2"></a>
#### task-3.2 · Механика блокировок PM (V-20)
- sync.Mutex закрывает только память (pending, открытые позиции), никогда поверх сети/SQL/Publish; гейты+pending под коротким Lock, CreatePosition(draft) и Publish вне лока (AC-RACE.7/8).

<a id="t-21-3-3"></a>
#### task-3.3 · Двухфазное создание позиции
- CreatePosition(status=draft) до Publish(execution.request); ExecutionRequest несёт обязательный PositionID (draft.ID); по success — MarkOpen(positionID, OrderID) (12c, [D]), по failure — MarkFailed + снятие pending; позиция существует в БД до исполнения (AC-HAPPY.2).

<a id="t-21-3-4"></a>
#### task-3.4 · Restore + откат «зависших» draft
- pm.Restore(ctx, symbol) поднимает status=open в память (AC-HAPPY.1); остаточные drafts до engine.Run переводятся в failed с причиной restart_aborted, атомарно с position_events (26a).

<a id="t-21-3-5"></a>
#### task-3.5 · GetPosition — короткая секция чтения, nil для draft
- PM.GetPosition(symbol) для HandleCandle — консистентный снапшот; для draft возвращает nil ([E]); никогда не блокируется на сети/БД (AC-RACE.4/8).

<a id="t-21-3-6"></a>
#### task-3.6 · Эскалация AC-ERR через SetFatalHandler
- SetFatalHandler(func(error)) провязывается в движок→errChan; критическая ошибка персистентности — немедленно CRITICAL, некритичные — по порогу N, fatalOnce защищает errChan (AC-ERR.3/4/8).

<a id="t-21-3-7"></a>
#### task-3.7 · Unit + race-тесты position
- Гейты (open/close/in_flight), дедлок V-20 на синхронной шине, восстановление без повторного OPEN, эскалация; `go test -race` (AC-RACE.3/7), покрытие 85% (треб. 31).

<a id="t-21-3-8"></a>
#### task-3.8 · Обязательный PositionID заявки (string + NOT NULL)
- FinamOrder.PositionID: *string → string; миграция: снять FK, position_id UUID→VARCHAR(100), backfill '' вместо NULL, SET NOT NULL (12f).
- ExecutionRequest.PositionID обязателен (draft.ID/openPos.ID от PM); legacy-sink передаёт "" и связывает SetPositionID до своего удаления — разрыв обратной совместимости намеренный.

<a id="t-21-4"></a>
### Фаза 4 — Executor — единственный исполнитель заявок

<a id="t-21-4-1"></a>
#### task-4.1 · Executor: подписка и исполнение
- `NewExecutor(bus, orderPlacer, orders, logger)` — подписка на execution.request; onExecutionRequest: читает RobotID/RunID/Exchange/PositionID из события, OrderPlacer.PlaceOrder (OrderPlaceTimeout), персист заявки, публикация ExecutionResult{success}.

<a id="t-21-4-2"></a>
#### task-4.2 · Идемпотентность исполнения по RequestID
- Дедуп ExecutionRequest на стороне Executor: один RequestID → ровно один PlaceOrder (AC-RACE.1, треб. 12e); повторная доставка (at-least-once) не даёт двойной ордер.

<a id="t-21-4-3"></a>
#### task-4.3 · Персистентность ордера в finam_orders
- После PlaceOrder — OrderStore.CreateOrder с RobotID/RunID из события и обязательным position_id из ExecutionRequest.PositionID (12b/12f); связывание заявки с позицией — при CreateOrder, пост-хок SetPositionID не выполняется.

<a id="t-21-4-4"></a>
#### task-4.4 · Эскалация и критичность сбоя персиста
- SetFatalHandler; сбой CreateOrder ПОСЛЕ размещения ордера — КРИТИЧЕН (AC-ERR.7): немедленный стоп (CRITICAL + fatalOnce), success НЕ публикуется, публикуется failure (PM → draft→failed).
- Пороговой ветки у Executor нет (порог — только в PM); учтён OrderPlaceTimeout.

<a id="t-21-4-5"></a>
#### task-4.5 · Unit + race-тесты executor
- Дедуп, критичная эскалация персиста, персист, мок OrderPlacer; `go test -race` (AC-RACE.1/3), покрытие 80% (треб. 31).

<a id="t-21-5"></a>
### Фаза 5 — Стратегия universal_classic через Bus

<a id="t-21-5-1"></a>
#### task-5.1 · Новая сигнатура конструктора и HandleCandle
- NewFuturesUniversalClassic(bus, config, logger) (вместо orderPlacer/config); HandleCandle(ctx, history, latestCandle, position) (13, 14) — стратегия не хранит позицию.

<a id="t-21-5-2"></a>
#### task-5.2 · Публикация StrategySignal, закрытие через IntentClose
- Публикуется StrategySignal{IntentOpen/IntentClose, RequestID} вместо вызова OrderPlacer/emit (16, gap_1); сторона закрытия — по position.Side (маппинг BUY/SELL→v1.Side, getOpponentSide, AC-EDGE.12).

<a id="t-21-5-3"></a>
#### task-5.3 · Zap-логирование стратегии
- Перенос логов ТС/стратегии в zap (29a/29b/29i): окна SMA, koef, пропуск открытия, публикация сигнала с request_id; stdlib log удалён.

<a id="t-21-5-4"></a>
#### task-5.4 · Обновить futures_simple потребление (24a)
- cmd/strategy_comparison_tests/futures_simple/main.go: подписка на strategy.signal вместо мока OrderPlacer, запись интентов (open/close), пары сделок в buildTrades (AC-EDGE.8).

<a id="t-21-5-5"></a>
#### task-5.5 · Unit-тесты стратегии с mock bus
- Публикация OPEN/CLOSE, сторона закрытия, отсутствие позиции (AC-EDGE.12), покрытие 75% (треб. 31); universal_classic_events_test переписан под bus.

<a id="t-21-6"></a>
### Фаза 6 — Упрощение Engine (WireFatal, pm, dedupe)

<a id="t-21-6-1"></a>
#### task-6.1 · Engine: pm в конструкторе, WireFatal(ex)
- engine.New(assetService, latestCandlesProvider, strategy, positionManager, logger) (V-10); WireFatal(ex) связывает эскалацию Executor в errChan; эскалация PM — из конструктора (17, 18, 21).

<a id="t-21-6-2"></a>
#### task-6.2 · Dedupe обработки свечей минуты
- HandleCandle не чаще раза в минуту (handledMinute + brokerTime-фильтр, треб. 19); повторные свечи минуты — dedupe-пропуск на debug (AC-HAPPY.6/16); агрегация fill-свечей — вне скоупа.

<a id="t-21-6-3"></a>
#### task-6.3 · Позиция из PM в HandleCandle
- Движок берёт позицию через positionManager.GetPosition(symbol) и передаёт в HandleCandle (V-10, треб. 18, ребро engine→PM).

<a id="t-21-6-4"></a>
#### task-6.4 · Эскалация стратегии (пороги + CRITICAL)
- Пороговая эскалация (AC-ERR.2, треб. 20): после N ошибок HandleCandle подряд — escalate→errChan; лог с zap.Bool("critical", true) и текстом CRITICAL.

<a id="t-21-6-5"></a>
#### task-6.5 · Unit-тесты engine
- Dedupe, поток свечей, эскалация, SendPrice edge cases, context cancel; покрытие 70% (треб. 31); engine_test переписан под новую сигнатуру (без эмиттера).

<a id="t-21-7"></a>
### Фаза 7 — Интеграция cmd/trading_robot/main.go

<a id="t-21-7-1"></a>
#### task-7.1 · Последовательность запуска робота
- main.go: корневой ctx → env → di → config → логгер → EnsureRunning (R1) → StartRun/MarkRunning (R2) → bus → NewManager → pm.Restore → NewExecutor → NewFuturesUniversalClassic → engine.New(..., pm, logger) → eng.WireFatal(ex) (треб. 24 п.1–6).

<a id="t-21-7-2"></a>
#### task-7.2 · Активация подписок pm.Start()/ex.Start()
- Явные pm.Start()/ex.Start() ДО engine.Run (V-13, треб. 24 п.7): гарантирует подписку до первых сигналов; первый StrategySignal не теряется (AC-HAPPY.10, AC-RACE.6).

<a id="t-21-7-3"></a>
#### task-7.3 · Graceful shutdown с дрейном PM/Executor
- Остановка: engine (закрытие errCh), pm.Stop()/ex.Stop() (дождаться in-flight) до финализации статусов; повторный сигнал/таймаут — принудительный выход; статусы R4–R6 — без изменений.

<a id="t-21-7-4"></a>
#### task-7.4 · e2e интеграционные тесты полного пути
- e2e: Signal(Open)→PM→Executor→OrderPlacer→Result→PM (персист ордера + связка order↔position), закрытие, восстановление без повторного OPEN, эскалация, graceful shutdown с дрейном, partial fill (AC-EDGE.9/13).

<a id="t-21-8"></a>
### Фаза 8 — Удаление sink/restore/events и устаревших тестов/моков

<a id="t-21-8-1"></a>
#### task-8.1 · Удалить sink.go, restore.go, events.go
- Из internal/trading_robot/engine удалены sink.go, restore.go, events.go и упоминания PositionEventEmitter/RobotEventSink — логика теперь в PM/Executor (треб. 27).

<a id="t-21-8-2"></a>
#### task-8.2 · Удалить/переписать устаревшие тесты и моки
- Удалены engine/sinktest/, mock/position_event_emitter_mock.go, restore_open_positions_test.go, universal_classic_restore_test.go; engine_test.go и universal_classic_events_test.go переписаны под bus (треб. 28).

<a id="t-21-8-3"></a>
#### task-8.3 · Перенести order_placer_mock под executor
- По факту отклонено: gomock-мок реально потребляет filtered_trend_v1 (привязан к order_management.OrderPlacer, а не к узкому executor.orderPlacer); Executor тестируется узким fakePlacer. Отклонение зафиксировано в checkpoint.

<a id="t-21-9"></a>
### Фаза 9 — Метрики и финальная верификация (SP, V-22/V-23)

<a id="t-21-9-1"></a>
#### task-9.1 · Метрики событий торгового пути
- signals_published_total, signals_rejected_total{reason}, execution_requests_total, execution_success_total, execution_failure_total, position_restore_duration (hist), order_place_duration (hist) — регистрация в metrics.go и инкременты в местах событий (треб. 30).

<a id="t-21-9-2"></a>
#### task-9.2 · Латентность по топикам + event_bus_latency как задел
- Debug-логи латентности обработки по топикам (29j); метрика event_bus_latency НЕ регистрируется на синхронной шине — future-задел под async (V-23), TODO в bus.go.

<a id="t-21-9-3"></a>
#### task-9.3 · Проверка производительности (V-22)
- Полный торговый путь + отдельно брокер (order_place_duration); накладные шины-и-PM p95<1ms; OrderPlaceTimeout=5s подтверждён (треб. 39); порог 50ms ко всему пути не предъявляется.

<a id="t-21-9-4"></a>
#### task-9.4 · Финальная верификация и зелёная сборка
- Проверка критериев успеха 33–40: контракты R1–R6, стратегия без OrderPlacer, PM — источник истины (gap_2), эскалация gap_3, удалённые файлы удалены, бэктесты не затронуты, тесты зелёные.

<a id="t-21-10"></a>
### Фаза 10 — Восстановление позиции через поиск заявки у брокера (comment)

<a id="t-21-10-1"></a>
#### task-10.1 · OrderPlacer.GetOrders + comment на открывающей заявке
- OrderPlacer дополнен GetOrders(ctx, accountId) (сигнатура PlaceOrder не меняется); Executor формирует comment `robotID:positionID:side` из ExecutionRequest и применяет его к orders.Order.Comment до PlaceOrder (треб. 12g).
- Mock order_placer_mock.go регенерирован; в filtered_trend_v1/recordingOrderPlacer добавлен GetOrders-стаб (узкий скоуп-риппл).

<a id="t-21-10-2"></a>
#### task-10.2 · PositionStore.MarkPending (draft → pending) + аудит
- Новый статус pending в enum (draft/pending/open/closed/failed; VARCHAR без CHECK — миграция не требуется, 25a). PositionStore.MarkPending(id): транзакционный переход draft→pending атомарно с записью position_events (AC-RACE.5); семантика — заявка размещена, но не исполнена.

<a id="t-21-10-3"></a>
#### task-10.3 · PM: восстановление draft через брокерский comment
- pm.Restore: поиск связанной заявки через OrderPlacer.GetOrders(accountId) и парсинг comment (26a i–vi): FILLED/EXECUTED → MarkOpen (opened_at из TransactAt/AcceptAt, иначе now); NEW/PARTIALLY_FILLED → MarkPending (26g); терминальный неисполненный / нет совпадения → MarkFailed(restart_aborted).
- Сбой GetOrders на старте — критическая эскалация (SetFatalHandler CRITICAL, стоп, AC-EDGE.19); PM.GetPosition для pending возвращает не-nil (блокирует новое открытие); GetOrders вне критических секций (AC-RACE.8).

<a id="t-21-10-4"></a>
#### task-10.4 · Стратегия: закрытие только для status = open
- universal_classic.HandleCandle: ветка IntentClose выполняется при position != nil && position.Status == PositionStatusOpen (треб. 14/26g); по pending/draft не публикуется ни IntentOpen, ни IntentClose; равнозначность FILLED/EXECUTED помечена комментарием (МИНОР-3).

<a id="t-21-10-5"></a>
#### task-10.5 · Интеграция cmd/trading_robot/main.go (инъекция accountID/placer)
- Инъецированы accountID и placer с GetOrders в PositionManager (Restore через OrderPlacer.GetOrders, 26a-ii); провязка — до pm.Restore в последовательности запуска (треб. 24).

<a id="t-21-10-6"></a>
#### task-10.6 · Тесты доработки (unit/integration/race)
- Executor/placer: order.Comment == robotID:positionID:side (AC-HAPPY.17); unit парсера comment (валидный/невалидный/чужие id); integration Manager.Restore с фейком GetOrders: FILLED→MarkOpen, NEW/PARTIALLY→MarkPending, терминальный/нет совпадения→MarkFailed, ошибка GetOrders→эскалация/стоп (AC-EDGE.15–19); стратегия no open/close по pending (AC-EDGE.20); MarkPending транзакционен (AC-RACE.5); `go test -race` по position/executor.

<a id="t-20"></a>
## [t-20] trading-robot

Инфраструктура вокруг торгового робота: схема БД и хранилище, конфигурация `RobotConfig`, логирование с ротацией, `/metrics`, персистентность событий позиции/ордера, восстановление позиций и точка входа `cmd/trading_robot`. Документация/план — `spec/t-20. trading-robot/`.

<a id="t-20-1"></a>
### Фаза 1 — Схема БД и хранилище

<a id="t-20-1-1"></a>
#### task-1.1 · Миграции robots/robot_runs/finam_positions/finam_orders/strategy_snapshots
- Goose-миграции 5 таблиц: CHECK статусов (robots: stopped/running/error/pending_stop; robot_runs: started/running/stopped/crashed/completed), уникальный индекс `robots.name`, уникальный ключ `finam_orders.order_id` (идемпотентность), денежные поля NUMERIC.
- `strategy_snapshots` — только схема, не заполняется; открытые позиции различимы флагом opened/closed.

<a id="t-20-1-2"></a>
#### task-1.2 · Сущности Robot, RobotRun, FinamPosition, FinamOrder
- Структуры в `internal/store` по паттерну проекта; денежные/ценовые поля — github.com/shopspring/decimal; JSONB-конфиг, связи robot_id/run_id/order_id.

<a id="t-20-1-3"></a>
#### task-1.3 · Репозитории Robot/RobotRun/Position/Order + integration-тесты
- RobotRepository (Create/GetByID/GetByName/Update/UpdateStatus/List/Delete, find-or-create по name), RobotRunRepository, PositionRepository, OrderRepository; идемпотентная вставка ордера по order_id.
- Integration-тесты против реальной БД (TEST_DATABASE_URL): саморегистрация, идемпотентность name, запуски, позиции/ордера, открытые позиции, восстановление.

<a id="t-20-2"></a>
### Фаза 2 — Конфигурация робота RobotConfig

<a id="t-20-2-1"></a>
#### task-2.1 · RobotConfig, LoadRobotConfig, mapper, json-теги FuturesSimpleConfig
- `internal/trading_system/robot_config.go`: RobotConfig (name/strategy_type/symbol/exchange + вложенный Config *FuturesSimpleConfig), `LoadRobotConfig(path)`, mapper RobotConfig↔JSON↔FuturesSimpleConfig.
- Json-теги добавлены в FuturesSimpleConfig (в дополнение к yaml); unit-тесты mapper и валидации (пустой name/strategy_type/symbol → ошибка); robot-метаданные НЕ внесены в FuturesSimpleConfig.

<a id="t-20-2-2"></a>
#### task-2.2 · Обновить config/robot/futures_universal_classic_v1.yaml под формат RobotConfig
- Конфиг приведён к структуре RobotConfig: имя робота, strategy_type, symbol, exchange + вложенный strategy-config.

<a id="t-20-3"></a>
### Фаза 3 — Логирование с ротацией

<a id="t-20-3-1"></a>
#### task-3.1 · Логгер zap+lumberjack (мультивывод, ротация, per-robot)
- Zap JSON-энкодер + zapcore.NewMultiWriteSyncer (stdout+файл); ротация через gopkg.in/natefinch/lumberjack.v2 (MaxSize/MaxBackups/MaxAge/Compress); отдельный логгер на робота.
- Зависимость lumberjack добавлена в go.mod + vendor; unit-тест ротации и мультивывода.

<a id="t-20-4"></a>
### Фаза 4 — Мониторинг Prometheus /metrics

<a id="t-20-4-1"></a>
#### task-4.1 · Эндпоинт /metrics + метрики состояния роботов
- prometheus/client_golang + promhttp: статусный гейдж по роботам (из БД), счётчики запусков/ошибок, счётчик открытых/закрытых позиций, PnL (по данным БД при наличии).
- Integration HTTP-тест `/metrics`, в том числе пустой реестр — нулевые метрики без паники.

<a id="t-20-5"></a>
### Фаза 5 — События позиции/ордера и их персистентность

<a id="t-20-5-1"></a>
#### task-5.1 · Опциональный хук событий в стратегии + реализация universal_classic
- Опциональный интерфейс PositionEventEmitter (OnPositionOpened/OnPositionClosed/OnOrderPlaced), реализуемый FuturesUniversalClassic; вызовы в точках открытия/закрытия по фактическому состоянию позиции; движок получает события через опциональный интерфейс. Unit-тесты на gomock.

<a id="t-20-5-2"></a>
#### task-5.2 · RobotEventSink и персистентность событий (идемпотентно)
- Интерфейс RobotEventSink на store: движок перенаправляет события стратегии в sink для записи finam_positions/finam_orders со связью на робот/запуск.
- Идемпотентность at-least-once (unique order_id, повторы без дубликатов); ошибка персистентности логируется и не ломает согласованность.

<a id="t-20-6"></a>
### Фаза 6 — Восстановление позиций и подавление повторного открытия

<a id="t-20-6-1"></a>
#### task-6.1 · Опциональный интерфейс RestorePosition + реализация universal_classic
- Инжекция восстановленного открытого состояния (сторона, Order/OrderState) в universal_classic — заполняет f.state.openOrder/openState. Тесты на gomock: после инжекции сигнал на открытие не размещает новый ордер.

<a id="t-20-6-2"></a>
#### task-6.2 · Восстановление открытых позиций из finam_positions при старте
- Движок при старте загружает открытые позиции из finam_positions (источник истины; сверки с биржей НЕТ) и передаёт в стратегию через RestorePosition до запуска Run.
- Чистый старт без позиций → пропуск; ошибка восстановления → robots.error + robot_runs.crashed; закрытие «зависших» running-запусков при старте. Integration-тесты engine.

<a id="t-20-7"></a>
### Фаза 7 — Оркестрация жизненного цикла робота

<a id="t-20-7-1"></a>
#### task-7.1 · Сервис робота и менеджер запусков (жизненный цикл)
- Сервис робота: find-or-create по name при первом запуске (status running), update status (с error_message), сверка/обновление robots.config при перезапуске (невалидный → не применять, робот в error).
- Менеджер запусков: robot_runs (started/running), завершение при stop/crash (stopped/crashed/completed); робот в error при сбоях саморегистрации/запуска. Unit + integration-тесты.

<a id="t-20-7-2"></a>
#### task-7.2 · Связывание в cmd/trading_robot/main.go и DI
- Точка входа: саморегистрация, менеджер запусков, события (sink), восстановление, логгер и /metrics; запуск движка робота поверх реального пути. Регистрация компонентов в internal/di (container/factory).
- Сериализация e2e-запуска (integration engine, реальная БД).

<a id="t-19"></a>
## [t-19] execution-labels

Метки прогонов (execution labels): хранение меток и их значений в БД, парсинг `idempotencyKey` и автоматическое связывание меток с прогоном при его создании. Документация/план — `spec/t-19. execution-labels/`.

<a id="t-19-1"></a>
### Фаза 1 — Миграции БД

<a id="t-19-1-1"></a>
#### task-1.1 · Миграция execution_labels
- Таблица `execution_labels` с уникальным индексом на `name` (migrations/20260608000001_create_execution_labels.sql).

<a id="t-19-1-2"></a>
#### task-1.2 · Миграция execution_label_values
- Таблица `execution_label_values` с внешним ключом на `execution_labels` (migrations/20260608000002).

<a id="t-19-1-3"></a>
#### task-1.3 · Миграция execution_label_bindings
- Таблица `execution_label_bindings` с внешними ключами (migrations/20260608000003).

<a id="t-19-2"></a>
### Фаза 2 — Go-сущности

<a id="t-19-2-1"></a>
#### task-2.1 · Go-сущности для меток
- Типы `ExecutionLabel`, `ExecutionLabelValue`, `ExecutionLabelBinding` в `internal/store/execution_label.go`.

<a id="t-19-3"></a>
### Фаза 3 — Store-методы

<a id="t-19-3-1"></a>
#### task-3.1 · ExecutionLabelStore базовые методы
- Отдельная структура `ExecutionLabelStore` (`internal/store/execution_label_store.go`): `GetOrCreateLabel`, `GetOrCreateLabelsBatch`, `GetLabelByName`, `GetOrCreateLabelValue`, `GetOrCreateLabelValuesBatch`, `BindLabelValuesBatch`.

<a id="t-19-3-2"></a>
#### task-3.2 · Интеграционные тесты для task-3.1
- Интеграционные тесты в `execution_label_store_test.go` по аналогии с существующими тестами store (реальная БД).

<a id="t-19-3-3"></a>
#### task-3.3 · Методы поиска
- Реализованы `GetExecutionsByLabel`, `GetExecutionsByLabelWithValue`, `GetExecutionsByLabels`.

<a id="t-19-3-4"></a>
#### task-3.4 · Интеграционные тесты для методов поиска
- Интеграционные тесты для трёх методов поиска прогона по меткам.

<a id="t-19-4"></a>
### Фаза 4 — Парсинг и интеграция

<a id="t-19-4-1"></a>
#### task-4.1 · Парсер idempotencyKey
- Парсинг `key=value;key2=value2` (`internal/store/execution_label_parser.go`) с поддержкой вложенных параметров `key.subkey` и пропуском пустых значений.

<a id="t-19-4-2"></a>
#### task-4.2 · Интеграционные тесты для парсера
- Интеграционные тесты парсера idempotencyKey.

<a id="t-19-4-3"></a>
#### task-4.3 · Интеграция в ExecutionStore
- Алгоритм связывания меток вызывается при создании прогона (`internal/store/execution.go`): двухэтапный `GetOrCreateLabelsBatch` → `GetOrCreateLabelValuesBatch`.

<a id="t-19-5"></a>
### Фаза 5 — Финальное тестирование

<a id="t-19-5-1"></a>
#### task-5.1 · Финальные интеграционные тесты
- Интеграционные тесты всего флоу: создание прогона с метками, поиск по меткам.

<a id="t-16"></a>
## [t-16] save-deals

Персистентное сохранение сделок: миграции таблиц `trading_system_executions` и `deals`, сущности и Store-методы, поддержка execution_id в DealFactory и сохранение сделок во всех торговых системах. Документация/план — `spec/t-16. save-deals/`.

<a id="t-16-1"></a>
### Фаза 1 — Миграции БД

<a id="t-16-1-1"></a>
#### task-1.1 · Миграция trading_system_executions
- SQL-миграция таблицы `trading_system_executions` с индексом на `idempotency_key`.

<a id="t-16-1-2"></a>
#### task-1.2 · Миграция deals
- SQL-миграция таблицы `deals` с индексами на `execution_id` и `ticker`.

<a id="t-16-2"></a>
### Фаза 2 — Сущности и репозитории

<a id="t-16-2-1"></a>
#### task-2.1 · Сущность Execution + тесты
- Структура `TradingSystemExecution` и методы на Store: `CreateExecution`, `GetExecutionByKey`, `UpdateExecution`.
- Интеграционные тесты execution.

<a id="t-16-2-2"></a>
#### task-2.2 · Сущность Deal + тесты
- Структура `Deal` и методы на Store: `SaveDeals`, `FindBy` с фильтрацией.
- Интеграционные тесты deal.

<a id="t-16-3"></a>
### Фаза 3 — Интеграция с DealFactory

<a id="t-16-3-1"></a>
#### task-3.1 · Добавить WithExecutionID
- Метод `WithExecutionID(id string)` в DealFactory и структуру deal.

<a id="t-16-3-2"></a>
#### task-3.2 · Тест WithExecutionID
- Unit-тест на `WithExecutionID`.

<a id="t-16-4"></a>
### Фаза 4 — Интеграция с торговыми системами

<a id="t-16-4-1"></a>
#### task-4.1 · MomentumTS сохранение сделок
- Вызов сохранения сделок добавлен в `MomentumTS.Execute()`.

<a id="t-16-4-1-test"></a>
#### task-4.1-test · MomentumTS тест сохранения
- Unit-тест на сохранение сделок в MomentumTS.

<a id="t-16-4-2"></a>
#### task-4.2 · DivFarmingTS сохранение сделок
- Вызов сохранения сделок добавлен в `DivFarmingTS.Execute()`.

<a id="t-16-4-2-test"></a>
#### task-4.2-test · DivFarmingTS тест сохранения
- Unit-тест на сохранение сделок в DivFarmingTS.

<a id="t-16-4-3"></a>
#### task-4.3 · SimpleTS сохранение сделок
- Вызов сохранения сделок добавлен в `SimpleTS.Execute()`.

<a id="t-16-4-3-test"></a>
#### task-4.3-test · SimpleTS тест сохранения
- Unit-тест на сохранение сделок в SimpleTS.

<a id="t-16-4-4"></a>
#### task-4.4 · FuturesSimpleTS сохранение сделок
- Вызов сохранения сделок добавлен в `FuturesSimpleTS.Execute()`.

<a id="t-16-4-4-test"></a>
#### task-4.4-test · FuturesSimpleTS тест сохранения
- Unit-тест на сохранение сделок в FuturesSimpleTS.

### Дополнительно
- Все ТС поддерживают сохранение сделок через метод `saveDealsToStore`; по требованию `enable_saving_deals` сохранение включается флагом, `status` убран из Execution.
- Известное вне-скоупа падение: тесты DivFarmingTS падают из-за существующего бага в DividendFilter (не связано с t-16).

<a id="t-15"></a>
## [t-15] scenarios

Сценарии прохождения TS: теги scenario в конфигах ТС для параметризации, пакет scenario (парсинг YAML, вариация и комбинация параметров, применение к конфигу) и executor с точкой входа для прогонов с CSV-отчётами по каждой комбинации. Документация/план — `spec/t-15. scenarios/`.

<a id="t-15-1"></a>
### Фаза 1 — Подготовка конфигов ТС с тегами scenario

<a id="t-15-1-1"></a>
#### task-1.1 · Добавить теги scenario к DivFarmingConfig
- Теги scenario добавлены к полям `allocation_per_position`, `keep_period`, `open_after_cut_off_days`.

<a id="t-15-1-2"></a>
#### task-1.2 · Добавить поля from и to в YAML сценария
- Обязательные поля `from` и `to` в конфиге сценария `config/scenario/div_farming_01.25_06.26.yaml`.

<a id="t-15-2"></a>
### Фаза 2 — Создание пакета scenario

<a id="t-15-2-1"></a>
#### task-2.1 · Создать config.go - парсинг конфига сценария
- Структуры `ScenarioConfig`, `Scenario`, `Parameter` и парсинг YAML (`from`, `to`, `scenarios`).

<a id="t-15-2-2"></a>
#### task-2.2 · Создать variator.go - генерация значений параметров
- Генерация значений для `progression: addition` и `progression: multiplicative`.

<a id="t-15-2-3"></a>
#### task-2.3 · Создать combinator.go - генерация комбинаций
- Декартово произведение значений параметров, код комбинации в формате `name=val`.

<a id="t-15-2-4"></a>
#### task-2.4 · Создать modifier.go - применение параметров к конфигу
- Применение значений к полям с тегом scenario.
- Неизвестные параметры логируются как warning.

<a id="t-15-3"></a>
### Фаза 3 — Реализация executor и точки входа

<a id="t-15-3-1"></a>
#### task-3.1 · Создать executor.go - выполнение сценария
- Выполнение ТС для каждой комбинации параметров; disabled-сценарии пропускаются.
- CSV-отчёты создаются для каждой комбинации, ошибки не прерывают выполнение.

<a id="t-15-3-2"></a>
#### task-3.2 · Реализовать cmd/app/scenario/main.go
- Точка входа для запуска сценариев: загрузка конфига и выполнение сценария.

<a id="t-15-3-3"></a>
#### task-3.3 · Интеграционный тест для cmd/app/scenario/main.go
- Интеграционный тест: запуск ТС div_farming с конфигом из `config/scenario/div_farming_01.25_06.26.yaml`, генерация отчёта.

<a id="t-13"></a>
## [t-13] trading-system-reports

Компонент формирования отчётов по сделкам: расчёт базовых и advanced-показателей (equity curve, просадки, коэффициенты Шарпа и Сортино) и генерация CSV-отчётов general и capital. Документация/план — `spec/t-13. trading-system-reports/`.

<a id="t-13-1"></a>
### Фаза 1 — Базовые структуры и типы

<a id="t-13-1-1"></a>
#### task-1.1 · Создать директорию и базовые структуры
- Создана `internal/trading_system/report/`, структуры `ReportConfig`, `ReportGenerator` с методом `Generate`.

<a id="t-13-2"></a>
### Фаза 2 — Расчёт базовых показателей

<a id="t-13-2-1"></a>
#### task-2.1 · Создать stats.go с базовыми функциями
- Суммы, средние, count, простые метрики (без equity curve).

<a id="t-13-2-2"></a>
#### task-2.2 · Написать тесты базовых показателей
- Тесты для сумм, средних, count, выиграно/убыточно.

<a id="t-13-3"></a>
### Фаза 3 — Equity curve и advanced метрики

<a id="t-13-3-1"></a>
#### task-3.1 · Реализовать расчёт equity curve
- Equity curve строится по OutDate, рассчитываются просадки.
- В TradingConfig добавлен RiskFreeRate.

<a id="t-13-3-2"></a>
#### task-3.2 · Тесты equity curve
- Тесты на построение equity curve и расчёт просадок.

<a id="t-13-3-3"></a>
#### task-3.3 · Реализовать коэффициенты Шарпа и Сортино
- Расчёт дневных доходностей, stdDev, коэффициентов Шарпа и Сортино.

<a id="t-13-3-4"></a>
#### task-3.4 · Тесты Шарпа и Сортино
- Тесты на коэффициенты, граничные случаи.

<a id="t-13-4"></a>
### Фаза 4 — Генератор CSV

<a id="t-13-4-1"></a>
#### task-4.1 · Реализовать генерацию CSV
- Запись `general_*.csv` и `capital_*.csv` с правильными колонками (имя файла в формате RFC3339).

<a id="t-13-4-2"></a>
#### task-4.2 · Обработка граничных случаев
- Пустой массив сделок, 1 сделка, все прибыльные/убыточные.

<a id="t-13-4-3"></a>
#### task-4.3 · Тесты генератора и граничных случаев
- Интеграционные тесты генератора, тесты на ошибки. Все тесты проходят (40 тестов).

<a id="t-13-5"></a>
### Фаза 5 — Доменный скилл

<a id="t-13-5-1"></a>
#### task-5.1 · Создать reports.md
- `.claude/skills/domain/reports.md` — документация компонента отчётов для будущих разработок.

<a id="t-12"></a>
## [t-12] price-loader-optimization

Оптимизация загрузчика цен: пропуск уже загруженных дат и счётчик HTTP-запросов в MoexProvider, прокидка этих метрик через Loader в консольный UI (progress- и result-экраны). Документация/план — `spec/t-12. price-loader-optimization/`.

<a id="t-12-1"></a>
### Фаза 1 — Изменения в Provider

<a id="t-12-1-1"></a>
#### task-1.1 · Добавить поля в ProviderProgress
- В структуру `ProviderProgress` добавлены `RequestsMade` и `SkippedDays`.

<a id="t-12-1-2"></a>
#### task-1.2 · Интегрировать PriceCandleStore в MoexProvider
- `PriceCandleStore` добавлен в структуру `moexProvider`.
- Загруженные даты получаются в `Get1MPricesWithProgress()`.

<a id="t-12-1-3"></a>
#### task-1.3 · Реализовать пропуск дат и счетчик запросов
- В `requestPricesWithRetry()` инкрементируется счётчик запросов.
- При итерации по дням загруженные даты проверяются и пропускаются.

<a id="t-12-2"></a>
### Фаза 2 — Изменения в Loader

<a id="t-12-2-1"></a>
#### task-2.1 · Добавить поля в LoaderProgress
- В структуру `LoaderProgress` добавлены `RequestCount` и `SkippedDays`.

<a id="t-12-2-2"></a>
#### task-2.2 · Передать значения из Provider в Loader
- `loadTicker()` передаёт `RequestCount` и `SkippedDays` через `LoaderProgress`.

<a id="t-12-3"></a>
### Фаза 3 — Обновление консольного приложения

<a id="t-12-3-1"></a>
#### task-3.1 · Обновить TickerState в ProgressScreen
- `RequestCount` и `SkippedDays` добавлены в `TickerState` (progress.go).

<a id="t-12-3-2"></a>
#### task-3.2 · Обновить renderTickerLine()
- Отображение выводит `SkippedDays` и `RequestCount` (с сокращением чисел).

<a id="t-12-3-3"></a>
#### task-3.3 · Обновить ResultScreen
- В ResultScreen добавлены `totalRequestCount` и `totalSkippedDays`.
- Обновлены `renderStats()` и `renderTickerDetails()`.

<a id="t-12-3-4"></a>
#### task-3.4 · Обновить создание ResultScreen в Model
- `totalRequestCount` и `totalSkippedDays` передаются при создании ResultScreen.

<a id="t-12-4"></a>
### Фаза 4 — Тестирование

<a id="t-12-4-1"></a>
#### task-4.1 · Unit-тест для счетчика RequestCount
- Тест инкремента счётчика в `requestPricesWithRetry()`.

<a id="t-12-4-2"></a>
#### task-4.2 · Интеграционные тесты для пропуска дат
- Тесты логики пропуска загруженных дат (AC-EDGE.1, AC-EDGE.2, AC-EDGE.4).

<a id="t-11"></a>
## [t-11] trading-system

Доработка ядра торговых систем и Momentum TS: enum-фильтр моментума в store, исправление ядра ТС (RebalanceDays, переход на PriceCandle), SimpleTS, YAML-конфиги ТС и экраны выбора/запуска ТС в консоли. Документация/план — `spec/t-11. trading-system/`.

<a id="t-11-1"></a>
### Фаза 1 — Store — доработка Momentum

<a id="t-11-1-1"></a>
#### task-1.1 · Добавить enum MomentumRatio и переименовать Code→Ratio в Momentum
- В `store/momentum.go` добавлен тип `MomentumRatio` с константами 5/50, 10/100, 20/200.
- Поле `Code` переименовано в `Ratio`.

<a id="t-11-1-2"></a>
#### task-1.2 · Создать MomentumFilter
- `internal/store/momentum_filter.go`: тип `MomentumFilter` с методами-билдерами.
- Фильтр создаётся и используется в `GetBy()`.

<a id="t-11-1-3"></a>
#### task-1.3 · Добавить метод GetBy() в MomentumStoreInterface
- В `store/momentum_store.go` добавлен метод `GetBy(ctx, filter *MomentumFilter) ([]*Momentum, error)`.

<a id="t-11-1-4"></a>
#### task-1.4 · Интеграционный тест для GetBy
- Интеграционный тест метода `GetBy` с реальной БД.

<a id="t-11-1-5"></a>
#### task-1.5 · Unit-тесты для MomentumFilter
- Unit-тесты для фильтра `MomentumFilter`.

<a id="t-11-2"></a>
### Фаза 2 — Trading System — исправление ядра

<a id="t-11-2-1"></a>
#### task-2.1 · Исправить TradingConfig — RebalanceDays вместо RebalanceInterval
- В `trading_system.go` `RebalanceInterval time.Duration` заменён на `RebalanceDays int` (количество дней).
- Удалён `CrossoverTradingSystemName`.

<a id="t-11-2-2"></a>
#### task-2.2 · Исправить MomentumTS — использовать интерфейсы
- `MomentumRepository` → `MomentumStoreInterface`, `RawPrice1MStore` → `PriceCandleStore`.
- Данные моментума получаются через `GetBy()` с фильтром по `Ratio` (enum из конфига), берётся поле `Value`.

<a id="t-11-2-3"></a>
#### task-2.3 · Исправить DealFactory — PriceCandle вместо Price1m
- В `deals/deal_factory.go` `*store.Price1m` заменён на `store.PriceCandle`.
- Исправлены существующие юнит-тесты DealFactory.

<a id="t-11-2-4"></a>
#### task-2.4 · Unit-тесты для getRebalanceDates
- Unit-тесты метода вычисления дат ребалансировки по дням.

<a id="t-11-3"></a>
### Фаза 3 — SimpleTS и Factory

<a id="t-11-3-1"></a>
#### task-3.1 · Реализовать SimpleTS
- `internal/trading_system/simple_ts.go` — простая ТС с выбором тикеров из конфига, реализует `TradingSystem` interface.

<a id="t-11-3-2"></a>
#### task-3.2 · Юнит-тесты для SimpleTS
- Юнит-тесты для SimpleTS.

<a id="t-11-3-3"></a>
#### task-3.3 · Добавить Factory.WithDeps()
- В `factory/factory.go` добавлен метод создания TS с зависимостями (`MomentumStoreInterface`, `PriceCandleStore`).

<a id="t-11-3-4"></a>
#### task-3.4 · Юнит-тесты для Factory
- Юнит-тесты Factory (регистрация, выбор TS).

<a id="t-11-4"></a>
### Фаза 4 — Конфигурация

<a id="t-11-4-1"></a>
#### task-4.1 · Создать директорию config/trading_systems/
- Создана директория `config/trading_systems/` для хранения конфигов ТС.

<a id="t-11-4-2"></a>
#### task-4.2 · Создать config/trading_systems/momentum.yaml
- Конфиг MomentumTS: MomentumRatio, MinMomentumValue, MaxMomentumValue, RebalanceDays, TopN, UseVolatilityFilter, MinVolume.

<a id="t-11-4-3"></a>
#### task-4.3 · Создать config/trading_systems/simple.yaml
- Конфиг SimpleTS: Tickers, Size, DealType, CommissionRate.

<a id="t-11-4-4"></a>
#### task-4.4 · Создать config/trading_systems.yaml
- Главный конфиг, который включает все ТС из директории `config/trading_systems/`.

<a id="t-11-5"></a>
### Фаза 5 — Консоль — экраны TS

<a id="t-11-5-1"></a>
#### task-5.1 · Добавить типы экранов в common/types.go
- Добавлены `ScreenTradingSystems` и `CommandTradingSystems`.

<a id="t-11-5-2"></a>
#### task-5.2 · Добавить пункт меню Торговые системы
- В `menu/menu.go` добавлен пункт перехода к экрану ТС.

<a id="t-11-5-3"></a>
#### task-5.3 · Создать экран выбора ТС
- `internal/console/trading_systems/screen.go` — экран выбора зарегистрированных ТС.

<a id="t-11-5-4"></a>
#### task-5.4 · Создать экран подтверждения
- `internal/console/trading_systems/confirm_screen.go` — настройки ТС из конфига и кнопки Запустить/Назад.

<a id="t-11-5-5"></a>
#### task-5.5 · Добавить экраны TS в Model
- В `model.go` добавлены `TradingSystemsScreen` и `TradingSystemsConfirmScreen`, экраны реагируют на навигацию.

<a id="t-11-5-6"></a>
#### task-5.6 · Инициализировать Factory в main.go
- В `cmd/app/matador/main.go` создаётся Factory с зарегистрированными TS и передаётся в Model.

<a id="t-11-5-7"></a>
#### task-5.7 · Интеграционные тесты для полного цикла TS
- Интеграционные тесты: запуск TS, проверка сделок, CSV-вывод.

<a id="t-9"></a>
## [t-9] momentum

Расчёт и сохранение momentum как отношения пары SMA (short/long) по тикерам и датам, с store-слоем, калькулятором и экраном Momentum в консоли. Фаза 1 (инфраструктура) выполнена в рамках отдельного рефакторинга. Документация/план — `spec/t-9. momentum/`.

<a id="t-9-1"></a>
### Фаза 1 — Подготовка (инфраструктура) (выполнено через рефакторинг)

<a id="t-9-1-1"></a>
#### task-1.1 · Миграция таблицы momentum
- `20260428103000_momentums_table.sql`: таблица momentums (id, ticker, datetime, date, key, value), unique-индекс (ticker, datetime, key), FK на securities(trade_code) (AC-ERR.2).

<a id="t-9-1-2"></a>
#### task-1.2 · Сущность Momentum
- Структура `Momentum` в `internal/store/struct.go` и интерфейс `MomentumStoreInterface` в `internal/store/momentum.go` (AC-HAPPY.2).

<a id="t-9-1-3"></a>
#### task-1.3 · Мок для тестов
- `MockMomentumStoreInterface` в `internal/store/mocks/momentum.go`.

<a id="t-9-2"></a>
### Фаза 2 — Интеграция с БД

<a id="t-9-2-1"></a>
#### task-2.1 · Реализация MomentumStore
- `internal/store/momentum_store.go`: методы `SaveMomentumBatch`, `GetExistingKeys`; список тикеров — через `SMAStore` (AC-HAPPY.2, AC-HAPPY.3).

<a id="t-9-2-2"></a>
#### task-2.2 · Интеграционные тесты MomentumStore
- Интеграционные тесты: сохранение, идемпотентность, получение ключей (AC-HAPPY.2, AC-HAPPY.3, AC-EDGE.1, AC-EDGE.2).

<a id="t-9-3"></a>
### Фаза 3 — Компонент расчёта (Core)

<a id="t-9-3-1"></a>
#### task-3.1 · Конфигурация
- `internal/momentum/config.go`: хардкод `SMAPeriods = [5, 10, 20, 50, 100, 200]`, пары momentum `{5,50}, {10,100}, {20,200}`.

<a id="t-9-3-2"></a>
#### task-3.2 · Калькулятор momentum
- `CalculateMomentum(ticker, smaData)`: группировка SMA по датам, для каждой даты проверка наличия обоих SMA пары, momentum = short / long (AC-HAPPY.1, AC-HAPPY.5).

<a id="t-9-3-3"></a>
#### task-3.3 · Юнит тесты калькулятора
- Покрытие: группировка SMA по датам, расчёт для всех трёх пар, edge cases — недостаточно данных, деление на ноль (AC-HAPPY.1, AC-HAPPY.5, AC-EDGE.1, AC-EDGE.2).

<a id="t-9-3-4"></a>
#### task-3.4 · Интерфейс калькулятора
- `MomentumCalculatorInterface` в `internal/momentum/calculator.go` для мокирования.

<a id="t-9-3-5"></a>
#### task-3.5 · Мок gomock для калькулятора
- `internal/momentum/mocks/momentum_calculator_mock.go`, сгенерирован gomock-ом.

<a id="t-9-4"></a>
### Фаза 4 — Консольное приложение

<a id="t-9-4-1"></a>
#### task-4.1 · Экран Momentum
- `internal/console/momentum/screen.go`: реализация интерфейса Screen с `Render()`/`HandleInput()` (AC-HAPPY.4).

<a id="t-9-4-2"></a>
#### task-4.2 · Интеграция в меню
- Пункт «Momentum» в меню: вывод «Запущен расчёт momentum…» и затем статистика.

<a id="t-9-4-3"></a>
#### task-4.3 · Точка входа
- Экран Momentum подключён в `cmd/app/matador/main.go`.

<a id="t-9-5"></a>
### Фаза 5 — Документация

<a id="t-9-5-1"></a>
#### task-5.1 · Доменный скилл
- `.claude/skills/domain/momentum.md`: описание домена, сущности, формулы, use-cases (AC-DOC.1).

<a id="t-9-5-2"></a>
#### task-5.2 · Консольная документация
- `CONSOLE.md` дополнен описанием экрана Momentum (AC-DOC.2).

<a id="t-7"></a>
## [t-7] sma

Расчёт и сохранение простых скользящих средних (SMA): таблица и store в БД, компонент `SMACalculator` с идемпотентным параллельным пересчётом по тикерам/таймфреймам/периодам и экран в консоли. Документация/план — `spec/t-7. sma/`.

<a id="t-7-1"></a>
### Фаза 1 — Инфраструктура

<a id="t-7-1-1"></a>
#### task-1.1 · Миграция таблицы sma
- Таблица `sma` (id, ticker_id, timeframe_id, period, value, created_at, updated_at) с уникальным индексом (ticker_id, timeframe_id, period) (AC-HAPPY.1).

<a id="t-7-1-2"></a>
#### task-1.2 · Тип Period и структура Sma
- В `internal/store/struct.go`: тип `Period string` и структура `Sma{Ticker, Timeframe, Period, Value, Date}` (AC-ARCH.1, AC-EDGE.3).

<a id="t-7-2"></a>
### Фаза 2 — SMAStore

<a id="t-7-2-1"></a>
#### task-2.1 · SMAStore интерфейс и реализация
- `internal/store/sma_store.go`: `SaveBatch` (батчами по 10000), `GetPricesByTicker`, `GetLastDate` для инкрементального расчёта (AC-HAPPY.1, AC-HAPPY.6, AC-ERR.1).

<a id="t-7-3"></a>
### Фаза 3 — SMACalculator

<a id="t-7-3-1"></a>
#### task-3.1 · Компонент расчёта SMA
- `internal/sma/calculator.go`: `SMACalculator.Calculate(tickers, tfs, periods)` — мапа идемпотентности, параллельная обработка тикеров, UPSERT (AC-HAPPY.1, AC-HAPPY.2, AC-HAPPY.3, AC-HAPPY.5, AC-EDGE.1, AC-EDGE.2, AC-ERR.1, AC-ERR.2).

<a id="t-7-4"></a>
### Фаза 4 — Интеграция в консоль

<a id="t-7-4-1"></a>
#### task-4.1 · SMAScreen
- `internal/console/matador/sma_screen.go`: экран с подтверждением расчёта, вызов `SMACalculator`, отображение статистики (AC-HAPPY.4, AC-ERR.3).

<a id="t-7-4-2"></a>
#### task-4.2 · Интеграция в menu и model
- В `menu.go`/`model.go` добавлен `ScreenSMACalculate` и переход на `SMAScreen` (AC-HAPPY.4).

<a id="t-7-5"></a>
### Фаза 5 — Доменный скилл и финальные тесты

<a id="t-7-5-1"></a>
#### task-5.1 · Доменный скилл SMA
- `.claude/skills/domain/sma.md` — документация по домену SMA (AC-ARCH.2).

<a id="t-7-5-2"></a>
#### task-5.2 · Финальная валидация
- E2E-проверка: выбор SMA в меню → расчёт → результат (AC-HAPPY.4).

<a id="t-6"></a>
## [t-6] console-refactoring

Рефакторинг консоли: новая точка входа `matador`, главное меню с выбором действия (загрузка цен / SMA / торговые даты) и навигация Escape; затем — декомпозиция Model на State-структуры и вынос экранов в пакеты. Документация/план — `spec/t-6. console-refactoring/`.

<a id="t-6-1"></a>
### Фаза 1 — Создание точки входа matador

<a id="t-6-1-1"></a>
#### task-1.1 · Создать cmd/app/matador/main.go
- `price_loader/main.go` скопирован в `cmd/app/matador/main.go`, убран флаг `calc-trading-dates` (AC-HAPPY.1, AC-HAPPY.7); бинарник `matador` собирается.

<a id="t-6-2"></a>
### Фаза 2 — Добавление Command enum и ScreenMainMenu

<a id="t-6-2-1"></a>
#### task-2.1 · Добавить Command enum в model.go
- Тип `Command` с константами `CommandNone`, `CommandPriceLoad`, `CommandSMA`, `CommandTradingDates` (AC-HAPPY.5).

<a id="t-6-2-2"></a>
#### task-2.2 · Добавить ScreenMainMenu в model.go
- `ScreenMainMenu` в enum `Screen` и поле `Command` в `Model` (AC-HAPPY.2, AC-HAPPY.3, AC-HAPPY.4).

<a id="t-6-3"></a>
### Фаза 3 — Создание экрана главного меню

<a id="t-6-3-1"></a>
#### task-3.1 · Создать internal/console/price_loader/menu.go
- `MainMenuScreen` с методами Update/View: три пункта меню, навигация стрелками вверх/вниз, Enter — подтверждение и переход (AC-HAPPY.2, AC-HAPPY.3, AC-HAPPY.4, AC-EDGE.2).

<a id="t-6-4"></a>
### Фаза 4 — Интеграция меню в модель

<a id="t-6-4-1"></a>
#### task-4.1 · Обновить Model.Update для ScreenMainMenu
- Case для `ScreenMainMenu` в `Update` с вызовом `MainMenuScreen.Update` (AC-HAPPY.2, AC-HAPPY.3, AC-HAPPY.4).

<a id="t-6-4-2"></a>
#### task-4.2 · Обновить Model.View для ScreenMainMenu
- Case для `ScreenMainMenu` в `View` с вызовом `MainMenuScreen.View` (AC-HAPPY.2, AC-HAPPY.3, AC-HAPPY.4).

<a id="t-6-4-3"></a>
#### task-4.3 · Добавить обработку Escape для возврата в меню
- Escape на любом экране (кроме главного меню) — переход в `ScreenMainMenu` (AC-HAPPY.6).

<a id="t-6-5"></a>
### Фаза 5 — Финальная проверка

<a id="t-6-5-1"></a>
#### task-5.1 · Финальная сборка и проверка
- Сборка бинарника + `go vet ./...`; ручная проверка всех AC (AC-HAPPY.1–7, AC-EDGE.1–3, AC-ERR.1–2) — все пройдены.

### Дополнительно (последующие доработки)
- t-6.2 «Разделение Model на части»: State-структуры (`PriceState`, `TradingDatesState`), интерфейс `StateAccessor`, экраны (tickers, manual_tickers, dates, manual_dates, trading_dates, confirm) переведены на accessor, циклических зависимостей нет.
- t-6.3 «Вынос экранов в отдельные пакеты»: созданы пакеты `internal/console/price_loader/` (экраны загрузки цен) и `internal/console/trading_dates/` (screen.go + state.go); паттерн — зависимости экранов через интерфейсы `Deps`.
- t-6.4 «Вынос экранов» — откачен: экраны остались в пакете matador.

<a id="t-10"></a>
## [t-10] dividend-parser

Загрузка запланированных дивидендов с smart-lab.ru: HTTP-загрузка HTML с retry, парсинг таблицы дивидендов, сохранение в БД и интеграция в консольное приложение. Документация/план — `spec/t-10. dividend-parser/`.

<a id="t-10-1"></a>
### Фаза 1 — Инфраструктура

<a id="t-10-1-1"></a>
#### task-1.1 · Миграция planned_dividends
- Таблица `planned_dividends`: ticker, company_name, amount, currency, cut_off_date, payment_date, last_trading_date, quarter (AC-HAPPY.2, AC-HAPPY.3).

<a id="t-10-1-2"></a>
#### task-1.2 · Конфиг dividends.yaml
- `config/dividends.yaml` с полями url, timeout_seconds, retry_count (AC-HAPPY.1, AC-ERR.1).

<a id="t-10-1-3"></a>
#### task-1.3 · Структура Dividend в store
- Структура `Dividend` в `internal/store/struct.go`, поля соответствуют миграции.

<a id="t-10-2"></a>
### Фаза 2 — Store слой

<a id="t-10-2-1"></a>
#### task-2.1 · Интерфейс DividendStore
- Интерфейс с методами `SaveDividends`, `GetDividendsByTicker`, `GetUpcomingDividends` в `internal/store/dividend.go` (AC-HAPPY.2, AC-HAPPY.3).

<a id="t-10-2-2"></a>
#### task-2.2 · Мок через gomock
- Сгенерирован мок `DividendStore` в `internal/store/mocks/dividend_store_mock.go`.

<a id="t-10-2-3"></a>
#### task-2.3 · Реализация DividendStore
- Реализация `SaveDividends`, `GetDividendsByTicker`, `GetUpcomingDividends` в `dividend_store.go` (AC-HAPPY.2, AC-HAPPY.3, AC-ERR.3).

<a id="t-10-2-4"></a>
#### task-2.4 · Интеграционные тесты Store
- Интеграционные тесты `DividendStore` с реальной БД (AC-HAPPY.2, AC-HAPPY.3, AC-ERR.3).

<a id="t-10-3"></a>
### Фаза 3 — Парсер и загрузчик

<a id="t-10-3-1"></a>
#### task-3.1 · HTTP loader + интеграционный тест
- `internal/dividend/planner/loader.go`: загрузка HTML страницы с retry и timeout (AC-HAPPY.1, AC-ERR.1).
- Интеграционный тест с тестовым HTTP-сервером и testdata-HTML.

<a id="t-10-3-2"></a>
#### task-3.2 · HTML parser + интерфейс + unit тест
- Интерфейс `DividendParser` в `parser.go`; парсинг таблицы дивидендов по CSS-селектору `table.simple-little-table.trades-table`, извлечение тикера из href, преобразование дат и чисел (AC-HAPPY.1, AC-EDGE.1, AC-EDGE.2, AC-EDGE.3, AC-EDGE.4, AC-ERR.2, AC-ERR.2.1).
- Unit-тест на `testdata/dividends.html`.

<a id="t-10-3-2-1"></a>
#### task-3.2.1 · Мок парсера через gomock
- Мок `DividendParser` в `internal/dividend/planner/mocks/parser_mock.go` для тестов planner-а.

<a id="t-10-3-3"></a>
#### task-3.3 · Orchestrator planner + unit тест
- `planner.go`: оркестрация загрузка → парсинг → валидация тикера в securities → upsert в БД (AC-HAPPY.1, AC-HAPPY.2, AC-HAPPY.3, AC-EDGE.5, AC-EDGE.6).
- Unit-тест с моком парсера (task-3.2.1).

<a id="t-10-4"></a>
### Фаза 4 — Консольное приложение

<a id="t-10-4-1"></a>
#### task-4.1 · Пункт меню Дивиденды
- Пункт «Загрузка дивидендов» в главном меню и `CommandLoadPlannedDividends` в `internal/console/common/types.go` (AC-HAPPY.4).

<a id="t-10-4-2"></a>
#### task-4.2 · Экран загрузки дивидендов
- Экран в `internal/console/dividends/` для запуска загрузки дивидендов (AC-HAPPY.4).

<a id="t-4"></a>
## [t-4] calculate-trading-dates

Расчёт таблицы торговых дней из сохранённых свечей: уникальные даты `price_candles` (timeframe=1d) сворачиваются в справочник `trading_dates` с быстрой проверкой принадлежности. Документация/план — `spec/t-4. calculate-trading-dates/`.

<a id="t-4-1"></a>
### Фаза 1 — Миграция для string_date

<a id="t-4-1-1"></a>
#### task-1.1 · Создать миграцию string_date
- Миграция добавляет колонку `string_date VARCHAR(10)` и индекс в `trading_dates` (AC-HAPPY.4); миграция применена.

<a id="t-4-2"></a>
### Фаза 2 — Структура TradingDates и GetTradingDates

<a id="t-4-2-1"></a>
#### task-2.1 · Реализовать GetTradingDates
- `TradingDatesContainer` переименован в `TradingDates` с полями `DatesList ([]time.Time)` (отсортирован по возрастанию) и `DatesMap (map[time.Time]struct{})` для O(1)-поиска; реализован `GetTradingDates` (AC-HAPPY.2).

<a id="t-4-2-2"></a>
#### task-2.2 · Написать тесты GetTradingDates
- Интеграционные тесты `GetTradingDates`: сортировка, map-поиск, ошибки (AC-HAPPY.2, AC-ERR.2).

<a id="t-4-3"></a>
### Фаза 3 — Реализация AddTradingDates

<a id="t-4-3-1"></a>
#### task-3.1 · Реализовать AddTradingDates
- `AddTradingDates` — batch insert (множество VALUES в одном INSERT) с `ON CONFLICT DO NOTHING` для идемпотентности; сохраняются и `date`, и `string_date` (AC-HAPPY.1, AC-HAPPY.3, AC-HAPPY.4).

<a id="t-4-3-2"></a>
#### task-3.2 · Написать тесты AddTradingDates
- Интеграционные тесты: отсутствие дубликатов при повторном вызове, batch-вставка, ошибки (AC-HAPPY.1, AC-HAPPY.3, AC-HAPPY.4, AC-ERR.1).

<a id="t-4-4"></a>
### Фаза 4 — Компонент Calculator

<a id="t-4-4-1"></a>
#### task-4.1 · Создать структуру Calculator
- Пакет `internal/trading_dates` с компонентом `Calculator` и публичным методом `Calculate()`: уникальные даты из `price_candles` (DISTINCT, фильтр `timeframe=1d`) → сверка с `GetTradingDates` → новые даты через `AddTradingDates` (AC-HAPPY.1, AC-HAPPY.3).

<a id="t-4-4-2"></a>
#### task-4.2 · Написать юнит тесты Calculator
- Юнит-тесты с моками store (AC-HAPPY.1, AC-HAPPY.3, AC-EDGE.1, AC-EDGE.2, AC-EDGE.3).

<a id="t-4-5"></a>
### Фаза 5 — Интеграционные тесты Calculator

<a id="t-4-5-1"></a>
#### task-5.1 · Написать интеграционные тесты Calculator
- Интеграционные тесты `Calculate()` на реальной БД, покрытие всех AC (AC-HAPPY.1, AC-HAPPY.3, AC-EDGE.1, AC-EDGE.2, AC-EDGE.3); всего 8 юнит- и 5 интеграционных тестов.

<a id="t-4-6"></a>
### Фаза 6 — Подключение к консольному приложению

<a id="t-4-6-1"></a>
#### task-6.1 · Добавить флаг CLI для расчёта торговых дат
- Флаг `--calc-trading-dates` в `cmd/app/price_loader/main.go`: запуск расчёта и завершение приложения.

<a id="t-4-6-2"></a>
#### task-6.2 · Создать экран TradingDatesScreen
- Экран расчёта торговых дат в `internal/console/price_loader` + пункт в главном меню.

<a id="t-5"></a>
## [t-5] console-price-loader

Интерактивное консольное приложение (BubbleTea) для загрузки цен с Finam: выбор тикеров и диапазона дат, параллельная загрузка свечей с прогресс-баром и экраном итогов. Документация/план — `spec/t-5.console-price-loader/`.

<a id="t-5-1"></a>
### Фаза 1 — Инфраструктура

<a id="t-5-1-1"></a>
#### task-1.1 · Добавить зависимости BubbleTea
- В `go.mod` добавлены `github.com/charmbracelet/bubbletea` и `github.com/charmbracelet/bubbles`, `go mod tidy` успешен.

<a id="t-5-1-2"></a>
#### task-1.2 · Точка входа price_loader
- Новый `cmd/app/price_loader/main.go` с инициализацией BubbleTea; приложение запускается и показывает экран тикеров (AC-HAPPY.1).

<a id="t-5-2"></a>
### Фаза 2 — UI: Модель и базовые экраны

<a id="t-5-2-1"></a>
#### task-2.1 · Модель состояния + тесты
- `internal/console/price_loader/model.go`: типы `State`, `Screen`, `TickerProgress` + unit-тесты.

<a id="t-5-2-2"></a>
#### task-2.2 · Экран выбора тикеров + тесты
- Экран с двумя опциями: «все тикеры» / «выбрать вручную»; переход на экран дат, валидация выбора (AC-HAPPY.1, AC-HAPPY.2, AC-HAPPY.6, AC-EDGE.1, AC-EDGE.2).

<a id="t-5-2-3"></a>
#### task-2.3 · Экран выбора дат + тесты
- Экран с опциями «по умолчанию» / «ручной диапазон» + валидация дат (AC-HAPPY.3, AC-HAPPY.7, AC-HAPPY.8, AC-EDGE.3, AC-EDGE.4, AC-EDGE.5, AC-EDGE.6).

<a id="t-5-3"></a>
### Фаза 3 — Loader: бизнес-логика

<a id="t-5-3-1"></a>
#### task-3.1 · Store: методы для loader
- В `PriceCandleStore` добавлены `GetPriceMaxDate` и `AddBatchIgnoreDuplicates`; определён `SecuritiesStoreInterface` в `securities.go`.

<a id="t-5-3-2"></a>
#### task-3.2 · Loader: интерфейс и базовая реализация
- `internal/price/loader/loader.go`: интерфейс `Loader` и метод `Load`; загрузка работает для одного тикера (AC-HAPPY.4).

<a id="t-5-3-3"></a>
#### task-3.3 · Параллельная загрузка тикеров
- Все тикеры загружаются параллельно с отслеживанием прогресса; ошибки тикера не блокируют остальные (AC-HAPPY.3, AC-ERR.1, AC-ERR.2).

<a id="t-5-4"></a>
### Фаза 4 — UI: Экраны прогресса и результата

<a id="t-5-4-1"></a>
#### task-4.1 · Экран прогресса
- Прогресс-бар по каждому тикеру + общий прогресс в реальном времени (AC-HAPPY.4, AC-EDGE.7, AC-ERR.3).

<a id="t-5-4-2"></a>
#### task-4.2 · Экран результата
- Экран с итогами загрузки: сколько загружено/пропущено, ошибки (AC-HAPPY.5, AC-EDGE.8).

<a id="t-5-4-3"></a>
#### task-4.3 · Интеграция UI и Loader
- Экраны связаны с loader через каналы прогресса; полный флоу от запуска до результата.

<a id="t-5-5"></a>
### Фаза 5 — UI: Экран подтверждения

<a id="t-5-5-1"></a>
#### task-5.1 · Экран подтверждения запуска + тесты
- Экран «Запустить загрузку?» с вариантами Да/Нет: Да → переход к загрузке, Нет → возврат к выбору дат.
