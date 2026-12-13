# Upcoming backlog — приоритетный реестр задач

Актуализировано: 2026-10-14 (перенесены plan r1 и implementation WIP T-41;
остальные записи backlog сохранены) по текущим постановкам, архивным результатам и
[архитектурному ревью](../ARCHTECTURE_REVIEW.md).

Задачи расположены в едином порядке **P0 → P1 → P2 → P3**, независимо от размещения в `spec/`
или `spec/backlog/`. Внутри уровня сохранён согласованный порядок приоритетов. Номер строки обозначает
приоритет рассмотрения, а не строгую последовательность реализации: зависимости этапов приведены ниже.
Выполненные и поглощённые задачи вынесены в конец и не входят в очередь исполнения.

Статусы:

- `CURRENT` — актуальная постановка в `spec/`, но не обязательно начата по `plan.yaml`;
- `BACKLOG` — сформирован proposal, задача ещё не перенесена в `spec/`;
- `DONE` — исполнение и финальная проверка завершены; итоговый документ указан в ссылке, задача может оставаться в `spec/` для сохранения рабочей истории;
- `SUPERSEDED` — постановка заменена другой задачей и не должна реализовываться отдельно;
- `UNASSIGNED` — проблема подтверждена, но отдельный t-NN ещё не создан.

## P0 — безопасность торговли и риск

| Порядок | Задача | Статус | Содержание и зависимости |
|---:|---|---|---|
| 0 | [t-58 — точность исполненных quantities](backlog/t-58.%20decimal-filled-quantities/proposal.md) | DONE / INTEGRATED · phase-1/2/3 | Optional exact decimal fill для Place/live/GetOrders/store/recovery, optional presence и PostgreSQL NUMERIC; invalid quantity сохраняет typed failure до production receiver. Commit set перенесён в master: `55faf67`, `4d211b4`, `d7217a4`, `c36f3fe`; merge сохранил OrderID-only event identity T-74. Close sizing остаётся T-76; quantity units задаёт T-62. T-69 может позднее подключить durable resolver к typed result seam. См. T-58 requirements/AC/constraints и final verification. |
| 1 | [t-41 — восстановление потоков и транспорта Finam](t-41.%20price-stream-staleness-closing/proposal.md) | CURRENT / IMPLEMENTATION IN PROGRESS · plan r1 одобрен | Независимый SPEC-002 проверил REQ r16 / AC r17 / CON r16 на HEAD `8507347`: T41-R21 закрыт в AC-SEC-003, новых findings по delta нет; runtime NOT_RUN до исполнения. Реальный инцидент потери цен, auth/reconnect storm и дефекты lifecycle. Поглощает t-49: managed streams, ADR adapter/fork, auth coordinator, generations, bounded recovery, session-aware price idle и consumer-stall защита. Все deadline/close правила — t-48; coordinator/read evidence — DONE t-50. Scheduler, freshness consumer и apply barrier — t-41; поздний Trade идёт raw-only через T-53 с исходным pass; missing-order predicate — t-51, durable history — t-82, без новых блокирующих входов в t-41. |
| 2 | [t-76 — размер закрытия по Trades](backlog/t-76.%20trade-derived-close-sizing/proposal.md) | BACKLOG / P0 — PRIORITY PROPOSED · REQUIREMENTS NOT READY | Переводит close sizing с order cumulative на все направленные Trade facts позиции; fail-closed при ошибке/неполноте. Приёмка зависит от catch-up t-50, raw trade intake t-53A и decimal path t-58; результат требуется close-пути t-69. Контрактная интеграция с ordering t-65. |
| 3 | [t-69 — durable placement attempts и safe retry](backlog/t-69.%20durable-placement-attempts/proposal.md) | BACKLOG / P0 · REVISION 2 / READY FOR INDEPENDENT SPEC-03 | Durable intent/attempt, typed outcome, targeted resolver и safe retry open/close с account identity t-63. Requirements/AC/constraints r2 готовы к независимой SPEC-03-проверке; собственный blocker VER-001 и upstream gates T-41/T-65 остаются открытыми. T-76 блокирует только интегрированный close-size путь, не независимую проработку open-placement/retry. Полный результат нужен T-48/T-59. |
| 4 | [t-48 — обязательное закрытие по deadline](backlog/t-48.%20independent-close-deadline-guard/proposal.md) | BACKLOG / P0 | Persisted CloseDeadline, свечной и wall-clock триггеры, replay/stale-price аудит и overdue alerts. Safe retry — t-69, account identity — t-63. Полная t-41 не блокирует guard; совместный recovery → close проверяется при интеграции. |
| 5 | [t-84 — автономная robot-платформа на отдельной ноде](t-84.%20reliable-robot-node/proposal.md) | CURRENT / PROPOSAL + ANALYSIS · P0 предложен | Supervisor/live robots и их operational storage выносятся из локальной среды; цены и offline executions остаются локально. Охватывает изменения кода и схемы БД, изоляцию прав/DSN, CI, логи, автоматизируемое развёртывание, cutover/recovery и эксплуатационный runbook. [Анализ семи направлений](t-84.%20reliable-robot-node/proposal_analyze.md) подготовлен по коду; задана нода Ubuntu 24.04, 1 vCPU / 1 ГБ RAM / 15 ГБ диска с общей robot-БД; сбор/хранение логов и метрик и Grafana также на этой ноде; 20–50 роботов, логи — год, метрики — бессрочно, пока без оповещений; ёмкость для этих сроков и RPO/RTO уточняются. P0 предложен из-за инцидентов очистки/удаления БД и потери связи в локальном контуре; уточнить приоритет и инфраструктурные предпосылки на требованиях. Связи с T-41/T-63/T-69 требуют эксплуатационной координации, пока не являются доказанными блокерами старта. |
| — | [t-62 — instrument identity и quantity units](backlog/t-62.%20instrument-risk-specification/final-verification.md) | DONE / NOT INTEGRATED | Provider и DI, раздельные net/sizing, TTL 1h; nullable step_price и 160 поконтрактных UPDATE. Этап 06 исходной поставки подтверждён в worktree 689f; её прежний NOT INTEGRATED сохранён. Коррекция 2026-11-05: guard по trade_code/expiry вместо локального id, SQL/generator и интеграционные тесты PASS; текущая дельта без коммита. Потребители T-72/T-73 отдельно. |
| 6 | [t-72 — instrument valuation и margin evaluator](backlog/t-72.%20instrument-risk-valuation-evaluator/proposal.md) | BACKLOG / P0 | Основная часть бывшей t-62: risk-price, FX, notional/margin evaluation, freshness/versioning, decimal sizing и fail-closed refusal. Потребляет контракт t-62 и policy t-36; результат нужен t-36 admission. |
| 7 | [t-59 — store и бухгалтерия risk-reservations](backlog/t-59.%20partial-fill-reservation-accounting/proposal.md) | BACKLOG / P0 | Schema/store, account lock, идемпотентная первичная запись, partial-fill/release/recovery. Использует identity t-63, decimal quantities t-58, outcome t-69 и watermark t-73; сохраняет valuation evidence t-72. Поставляет механизм до t-36 и не ждёт готового admission; разрешение и формула размера остаются t-36. |
| 8 | [t-36 — риск-политика и атомарный допуск открытия](t-36.%20aggregate-risk-limits/proposal.md) | CURRENT / PROPOSAL | Policy, равные бюджеты, gross valuation, лимиты, настраиваемый запрет по дням недели (включая пятницу) и запрет открытия в последнюю торговую сессию перед неторговым периодом, плюс CheckAndReserve через механизм t-59. Календарные правила используют свежий timezone-aware session calendar и блокируют только open. После t-63, net/watermark t-73, placement safety t-69, accounting t-59, quantity contract t-62 и evaluator t-72; затем общий account lock, все writers и сквозная приёмка. |


## P1 — согласованность счёта и управление жизненным циклом

| Порядок | Задача | Статус | Содержание и зависимости |
|---:|---|---|---|

| 8 | [t-73 — net-position reconciliation и watermark](backlog/t-73.%20net-position-reconciliation/proposal.md) | BACKLOG / P1 | Основной этап: сверка Σ account-scoped локальных позиций с broker net, state machine/gate и доказательство broker/local coverage. Потребляет catch-up/read API t-50, identity t-63, exact quantities t-58 и units t-62; результат нужен t-51/t-52/t-59/t-36. |
| 9 | [t-51 — reconciliation protections](backlog/t-51.%20reconciliation-protections/proposal.md) | BACKLOG / P1 | Causal/grace barrier, targeted query, resolver `opening/closing/placement_unknown`, per-symbol isolation и корректный DB retry. Включает перенесённую из t-41 проверку отсутствующих local pending orders и targeted GetOrder (R2/R3); t-41 не ждёт её завершения. Не создаёт второй placement resolver: владельцем unknown остаётся t-69. |
| 10 | [t-68 — согласованность PositionBook с БД](backlog/t-68.%20position-book-persistence-coherence/proposal.md) | BACKLOG / P1 | Синхронизация persisted-статуса с живым PositionBook, fail-closed close guard и eviction подтверждённых terminal-позиций. Использует account-scoped read contract t-63; deployment основной БД — отдельный rollout gate. Контрактно согласуется с t-51/t-65 и in-flight placement outcome t-69; D1 по in-flight SQL update остаётся открытым. От t-50 не зависит. |
| 11 | [t-78 — account order ledger и поздняя атрибуция](backlog/t-78.%20account-order-ledger/proposal.md) | BACKLOG / P1 | Durable intake broker order observations до attribution, затем audit/replay attribution. Блокирующие входы: DONE t-63 account identity и DONE t-50 catch-up; координация с t-69/t-74/t-75, потребители t-53/t-73. Приоритет обоснован риском потери account facts/recovery; задача не меняет retry или торговый gate. |
| 12 | [t-77 — фактические комиссии и финансовый net PnL](backlog/t-77.%20broker-commissions-net-pnl/proposal.md) | BACKLOG / P1 | Единый владелец фаз B–C t-53; реализация не начата: подтверждённый источник комиссий, replay-safe allocation и gross/net completeness. Требует стабилизированного raw ledger Фазы A t-53; не зависит от lifecycle t-52 и не подменяет net-position reconciliation t-73. |
| 13 | [t-61 — terminal config_missing](backlog/t-61.%20missing-config-terminal-state/proposal.md) | BACKLOG / P1 | Удалённый конфиг не позволяет запуск из старого robots.config. По полному набору старого счёта останавливает и прежнюю identity после смены account/name в t-63; сохраняет торговую историю. Проверка на bootstrap/поддержанном apply, без watcher. Terminal block имеет приоритет над desired state t-57; по D4 межсчётный перенос выполняется оператором в порядке stop/check/start. |
| 14 | [t-57 — desired/observed state Supervisor](backlog/t-57.%20supervisor-desired-state/proposal.md) | BACKLOG / P1 | Заменяет небезопасное «воскрешать stopped/error» постоянным desired state и отдельным observed state. Потребляет bounded startup retry t-37, account scope t-63 и обязана уважать t-61. |
| 15 | [t-54 — order scheduling policy](backlog/t-54.%20order-scheduling-policy/proposal.md) | BACKLOG / P1 / ADR | Сначала решить, нужен ли scheduler. Порядок вызовов RPC не гарантирует порядок fills. Если очередь нужна, она должна быть durable, учитывать intent/attempt t-69, close priority и accounting t-59. |

## Новая задача — приоритет предложен

| Задача | Статус | Содержание и зависимости |
|---|---|---|
| [sl-86 — Matador: загрузка по instrument_type](sl-86.%20matador-instrument-type-loading/final-verification.md) | DONE / INTEGRATED | Отдельный SQL reader с обработкой NULL, фоновый выбор одной группы внутри supertype, сброс и защита от поздних ответов; прежний loader и пути сохранены. SQL integration и component/race PASS, build/vet PASS; lint delta PASS, полный lint содержит 100 подтверждённых прежних замечаний. Реализация включена в локальный master; межзадачных блокеров нет. |
| [T-82 — устойчивое восстановление истории](backlog/t-82.%20durable-trade-history-recovery/proposal.md) | PROPOSAL / P1 предложен | По решению пользователя выделена из T-41. Durable progress, bounded pagination, restart и доказательство source coverage. Приёмка зависит от DONE T-50 и raw intake T-53; контрактная связь с ограниченным recovery T-41 (окно 168ч, без durable progress). Не блокирует T-41. |
| [sl-85 — суточный реверс FuturesSimple по скользящей](sl-85.%20futures-simple-ema-reversal/task.md) | DONE | SMA/EMA по минуткам, тип и период в конфиге (ema/750), независимые времена входа/выхода (15:00 МСК), удержание при совпадении и реверс; смена контракта за день до LastDayOfAppeal. Реализация и целевые race-проверки готовы; пользователь принял прежний lint FAIL. COR-001 от 2026-11-08: явный ASC календарного cache и CLI -config; 75 targeted race test/subtest и отдельный CLI smoke PASS с saving=false/false, новых lint-замечаний нет. Межзадачные блокирующие зависимости не подтверждены. Приоритет предложен как развитие бектестов, порядок P0/P1 не меняется. |

## P2 — развитие и технические улучшения

[T-95 — фильтр открытия MA](t-95.%20ma-reversal-open-filter/task.md) — IMPLEMENTATION_COMPLETE / прежний lint baseline; ma_hold с окном минут и независимым filter_ma, P2 предложен.

[T-94 — контекст метрик SimpleTrend](t-94.%20simple-trend-report-context/task.md) — IMPLEMENTATION_COMPLETE / прежний lint baseline; WithReportOutput для несохраняющего запуска, P2 предложен.

[T-93 — читаемые варианты FuturesSimple](t-93.%20futures-simple-readable-variants/task.md) — IMPLEMENTATION_COMPLETE / прежний lint scenario; разбиение методов и комментарии без изменения торговли, lint вариантов PASS.

[T-92 — reverse_classic](t-92.%20futures-simple-reverse-classic/task.md) — IMPLEMENTATION_COMPLETE / прежний lint baseline; самостоятельная стратегия с фиксированным первым входом, P2 предложен.

[T-91 — last_day_reverse](t-91.%20futures-simple-ma-traversal/task.md) — IMPLEMENTATION_COMPLETE / прежний lint baseline; дневная сделка с заменой входа на пересечениях Close/MA. P2 предложен. Использует поставленный реестр SL-88.

[T-90 — основные метрики прогона в консоли](t-90.%20execution-console-summary/task.md) — DONE; построчный вывод обеих фьючерсных CLI, прежний lint baseline принят при поставке.

[T-89 — пакеты фьючерсных бэктестов](t-89.%20futures-backtest-packages/task.md) — DONE / принято исключение lint baseline; перенос Simple/Classic без изменения торговой логики, 100 tests/subtests PASS, P2 предложен. Независимая структурная задача.

[sl-88 — переключаемые реализации FuturesSimple](sl-88.%20futures-simple-logic-variants/proposal.md) — DONE; 262 tests/subtests PASS, прежний lint принят 2026-11-13, новых замечаний нет. Поставляет реестр вариантов и контракт исполнения для sl-87.

| Порядок | Задача | Статус | Содержание и зависимости |
|---:|---|---|---|
| 16 | [t-52 — account position lifecycle](backlog/t-52.%20account-position-lifecycle/proposal.md) | BACKLOG / P2 | Derived lifecycle и cross-zero из полного raw trade ledger. После t-53 и t-73; synthetic opening balance допускается только как marker, не как fake trade. |
| 17 | [t-55 — robot control API](backlog/t-55.%20robot-api/proposal.md) | BACKLOG / P2 | Account-scoped start/stop/restart через desired state, без прямого доступа к Runner/Executor/PositionBook. После t-63, t-57 и terminal semantics t-61. |
| 18 | [t-56 — account robot config packages](backlog/t-56.%20account-robot-config-packages/proposal.md) | BACKLOG / P2 | Manifests/templates, составной ключ (account_id, name) по t-63, локальное name одинаково в YAML и БД, strict typed merge и plan/apply. Не является командой запуска и не меняет desired state. После account identity t-63; lifecycle согласовать с t-57/t-61. |
| 19 | [t-75 — корреляция order-state с попыткой](backlog/t-75.%20order-state-attempt-correlation/proposal.md) | BACKLOG / P2 | Безопасное применение live order-state без OrderId по уже существующим durable attempt/client token и attempt→OrderRef mapping t-69. Поздние события старой попытки не меняют новую заявку; зависит от t-69, координируется с t-65/t-74 и пунктирно согласуется с сохранением observations T-78. |
| 20 | [Устранение дублирования trading system/backtest](t-xx.%20trading-system-deduplication/proposal.md) | CURRENT / DRAFT | Отдельный поток работ вне P0/P1 надёжности `trading_robot`. Сначала присвоить свободный t-NN и повторно проверить import-cycle против текущего кода. |
| 21 | [t-79 — crash-safe применение брокерских сделок](backlog/t-79.%20crash-safe-trade-application/proposal.md) | BACKLOG / P2 / PROPOSAL | Durable apply intent/receipt и recovery между attribution и T-34 PositionBook после простого resolver arbitration T-53. Требует проверки текущего T-34 idempotency/recovery контракта; не блокирует lossless intake T-53. |
| — | [t-80 — постоянная спецификация системы](backlog/t-80.%20system-contracts/final-verification.md) | DONE подготовки / READY_FOR_INTEGRATION | 22/22 этапа, 18 доменных r01, 299 REQ/AC/CON; 102 [GAP](backlog/t-80.%20system-contracts/requirements_discrepancies.md) RECORDED. Полный пакет в основном checkout проверен на T `c13fd5e`; ранний процесс PROCESS_ACTIVE. Доменные нормы не включены в master; отдельная интеграция — [процедура](backlog/t-80.%20system-contracts/integration.md). Runtime NOT_RUN; [status](backlog/t-80.%20system-contracts/status.md). |

Задачи без присвоенного t-NN:

### Политика напоминаний о длительном неоднозначном recovery

- **Статус:** отложенное продуктовое решение T70-R2, вне завершённого COR-001.
- **Источник:** [t-70, итоговая проверка](t-70.%20position-recovery-log-noise/final-verification.md).
- **Текущее поведение:** WARN при первом наблюдении и существенном изменении; неизменное состояние не повторяется.
- **До реализации:** выбрать необходимость и интервал напоминания либо метрику/alert с конкретным потребителем. Новая политика не входит в текущую дедупликацию.


### Ограничение очереди сигналов и freshness торгового решения

- **Статус:** UNASSIGNED.
- **Источник:** [ARCHTECTURE_REVIEW.md, риски 4–5](../ARCHTECTURE_REVIEW.md).
- **Суть:** per-robot FIFO не ограничена; старый open-сигнал может исполниться после длительной задержки.
- **Объём:** максимальный возраст непосредственно перед draft/placement, bounded depth и явная overflow
  policy; stale open можно отклонить, защитный close нельзя безусловно удалить.
- **Не смешивать:** durable placement intent относится к t-69; общий scheduler — t-54.

### Исправление race в тесте AccountStreamProvider

- **Статус:** UNASSIGNED / SMALL.
- **Источник:** [статус t-39](archive/t-39.%20position-capital-dashboards/status.md).
- **Суть:** `onLostCalled` в `account_stream_provider_test.go` читается/изменяется без синхронизации.
- **Объём:** синхронизировать callback counter и подтвердить `go test -race ./internal/account_stream/...`.

### Multi-account и multi-board identity в persistence/метриках

- **Статус:** UNASSIGNED.
- **Источник:** отложенные D2/D5 t-39.
- **Суть:** неоднозначный trade code разных площадок требует canonical `(trade_code, board)`/instrument ID;
  multi-account runtime одного процесса остаётся отдельным вопросом.
- **Объём:** после t-63/t-62 определить необходимость такого runtime и сквозную instrument identity.
  Исправление существующих DB gauges (SQL scope счёта для robots/runs/positions) передано t-63:
  оно нужно уже разным одноаккаунтным процессам с общей БД. Не откладывать его под видом future runtime.

### Синхронизация документации и domain skills

- **Статус:** UNASSIGNED.
- **Источник:** [ARCHTECTURE_REVIEW.md, риск 10](../ARCHTECTURE_REVIEW.md).
- **Суть:** часть `docs/robot` и risk-manager skills описывает прежние сигнатуры, in-memory гарантии и
  observability до t-34/t-35/t-39.
- **Объём:** после фиксации t-41 и t-36 обновить архитектурные схемы, contracts и эксплуатационные runbooks;
  не заявлять, что значимого in-memory состояния нет.
- **Связь с t-80:** [постоянная спецификация](backlog/t-80.%20system-contracts/proposal.md) задаёт владельцев
  нормативных REQ/AC/CON и их перенос из docs/skills; этот пункт сохраняет актуализацию эксплуатационных
  схем/runbooks после функциональных изменений и не считается автоматически закрытым миграцией.

## P3 — рефакторинг

| Задача | Статус | Содержание и зависимости |
|---|---|---|
| [sl-87 — композиция правил FuturesSimple](backlog/sl-87.%20futures-simple-rule-composition/proposal.md) | BACKLOG / P3 предложен | Отложенный вариант 3: именованные профили из правил сигнала, расписания, позиции и rollover. Для приёмки нужен реестр самостоятельных вариантов (выбранный сейчас вариант 2); реестр поставлен в sl-88, композиция ещё не реализована. |

### Декомпозиция PositionBook и Supervisor по политикам

- **Статус:** UNASSIGNED / REFACTORING.
- **Источник:** [ARCHTECTURE_REVIEW.md, риск 9](../ARCHTECTURE_REVIEW.md).
- **Суть:** выделять `PlacementRecovery`, reconcilers, restart policy и health evaluator по мере реализации
  t-50/t-51/t-57, сохраняя `PositionBook`/Supervisor фасадами и владельцами синхронизации.
- **Ограничение:** не делать отдельный big-bang refactoring до закрытия P0/P1 рисков.

## Зависимости и рекомендуемый порядок исполнения

Предпосылка SL-87 выполнена: самостоятельные варианты FuturesSimple поставлены в sl-88.
Композиция SL-87 остаётся отложенной по решению пользователя. Узел FSVariants обозначает завершённую задачу sl-88. Контракт реестра и контрольные сценарии нужны для приёмки композиции;
планирование можно вести раньше. Приоритеты существующих задач не меняются.

Приоритет задачи и готовность её предпосылок учитываются раздельно. Ранний catch-up этап t-50
выполняется для production recovery t-41, хотя основной net-контур t-73 имеет приоритет P1.

### Разделение t-36

Добавление `account_id` в `robots` и `finam_positions` **перенесено в самостоятельную
[t-63 — account identity/scoping](backlog/t-63.%20account-identity-scoping/proposal.md)**. Там находятся
миграции/backfill, ограничения БД, явная передача account ID, scoping runtime и CountByAccount.
По решению пользователя все legacy robots/positions получают `1993176`; историческая принадлежность
не исследуется. Ключ регистрации — `UNIQUE(account_id, name)`; локальные `robots.name` и UUID
при миграции сохраняются. Строка `account_id:name` используется только для отображения.
Смена account создаёт нового робота и не переносит историю. Остановка прежнего по отсутствию конфига
реализуется t-61 после достоверной сверки его счёта. Полный сценарий требует t-63 + t-61; регистрации
нового робота недостаточно для подтверждения остановки старого.
Риски и статус решений — [ревью t-63](backlog/t-63.%20account-identity-scoping/proposal_review.md#decisions):
D1 — внедрение с общей остановкой; D2 — блокировка bootstrap счёта при недостоверном наборе;
D4 — независимые robots и ручной stop/check/start. D3 принят в полноценном варианте: в t-63 добавлен
отдельный этап account-scoped хранения известных orders/trades с миграцией, dual-ID корреляцией и
live/recovery приёмкой. Оценка расширения — +25–40% относительно объёма до D3; приоритет не меняется.
Raw inbox и external/unresolved attribution остаются t-53; комиссии/net PnL вынесены в t-77. T-53 потребляет этот этап t-63.
Открытых решений D1–D4 нет; реализация ещё не выполнена.
[Повторное ревью t-63](backlog/t-63.%20account-identity-scoping/proposal_review.md#review-cycle-2) уточнило
полную dual-ID корреляцию, атомарные linking/upsert, проверку identity до fallback и конвертации,
nullable legacy и полноту валидации файлового набора. Развилка legacy account закрыта пользователем:
всем историческим finam_orders/finam_trades, включая строки без связей, назначается 1993176.
Это разовая миграция без runtime fallback/default; история и ссылки сохраняются, противоречия
существующих связей проверяются. Рабочая БД ещё не менялась.
[Третий цикл ревью t-63](backlog/t-63.%20account-identity-scoping/proposal_review.md#review-cycle-3) закрепил
проверку контракта ID до утверждения схемы D3, сохранение ранней доказанной пары order IDs,
проверку содержимого дублирующейся сделки и чтение/точный повтор legacy-сирот без изменения атрибуции.
Raw trade-before-order остаётся в Фазе A t-53; status ordering и terminal cleanup — t-65.
Продуктовые решения закрыты; подтверждение свойств брокерских IDs остаётся технической работой D3.
Прежнее обозначение t-36A больше не используется для исполнения. Его read API часть передана t-50.
Оставшееся active admission (бывшее t-36B) выполняется как t-36 без отдельной второй подзадачи.

| Обязанность | Единственный владелец |
|---|---|
| Account identity, UNIQUE(account_id, name), robots/finam_positions и изоляция операций/DB gauges | t-63 |
| Отсутствие старой identity после смены account/name, terminal block и остановка | t-61, после проверки полного набора старого счёта |
| Точность исполненных quantities | T-58 · DONE (phase-1/2/3) |
| Исход размещения и безопасный повтор | Основной этап t-69 |
| Account catch-up, typed reader и freshness evidence | t-50 |
| Net/watermark, сопоставимость broker/local | t-73 |
| Reservation schema/store, account lock, accounting и recovery | t-59 |
| Instrument identity and quantity units | t-62 |
| Instrument price/FX/margin evaluation | t-72 |
| Policy, бюджеты, CheckAndReserve и сквозная гарантия лимита | t-36 |
| Transport/auth recovery, managed streams и price delivery | t-41; t-49 поглощена |
| Persisted deadline, свечной/wall-clock close и overdue alerts | t-48 |

### Порядок поставки с учётом зависимостей

#### Граф последовательности выполнения

Сплошная стрелка `A --> B` означает блокирующую зависимость: результат A нужен до завершения
и приёмки B. Пока A не завершена, стрелка красная; после перехода A в `DONE` она зелёная —
предпосылка выполнена. Цвет определяется статусом задачи-источника A. Она сама по себе не запрещает параллельно начать работу над B; если блокируется именно
старт, это указано отдельно. Синяя пунктирная линия `A -.- B` без стрелки означает контрактную
координацию или совместную интеграцию; завершение A само по себе не является условием завершения B.
На каждой связи приведена короткая аннотация результата или причины зависимости. Независимые ветви
можно разрабатывать параллельно; порядок расположения узлов не задаёт очередь. Приоритет указан в каждом
узле и дополнительно выделен цветом; цвет и тип рёбер обозначают вид связи и готовность предпосылки.

T-41, T-50, T-53, T-58, T-59, T-62, T-69, T-72, T-73, T-76 и T-78 разделены на отдельно поставляемые результаты;
финансовые фазы B–C t-53 вынесены в T-77. T-78 разносит durable order intake/attribution и robot placement attempts T-69;
raw trade intake T-53 остаётся самостоятельным. Иначе граф ошибочно заставлял бы ждать целую задачу или
создавал цикл между transport recovery и account catch-up.
Узлы интеграционной проверки обозначают совместную приёмку, а не новые задачи. Карта включает также
независимые инфраструктурные задачи микросервиса: T-67 относится к метрикам отчётов TradingSystem и
показана отдельным узлом, поскольку проверенные постановки не задают для неё межзадачных зависимостей.
T-84 добавлена как независимая ветка проектирования, поставки и автономной эксплуатации robot-платформы;
эксплуатационная координация с T-41/T-63/T-69 уточняется в требованиях и пока не задаёт блокирующих рёбер.

```mermaid
flowchart TD
    T95["T-95 · P2 предложен<br/>Фильтр открытия MA"]
    class T95 p2
    T94["T-94 · P2 предложен<br/>Контекст метрик SimpleTrend"]
    class T94 p2
    T93["T-93 · P2 предложен<br/>Читаемые варианты · lint scenario"]
    class T93 p2
    T92["T-92 · P2 предложен<br/>reverse_classic · lint baseline"]
    class T92 p2
    T91["T-91 · P2 предложен<br/>last_day_reverse · lint baseline"]
    class T91 p2
    T90["T-90 · DONE<br/>Метрики прогона в консоли"]
    class T90 done
    T89["T-89 · DONE<br/>Пакеты фьючерсных бэктестов"]
    class T89 done
    SL86["sl-86 · DONE<br/>Matador · загрузка по instrument_type"]
    FSVariants["sl-88 · DONE<br/>Реестр вариантов"]
    SL87["sl-87 · P3 предложен<br/>Композиция торговых правил"]
    SL85["sl-85 · DONE<br/>FuturesSimple · SMA/EMA реверс"]
    T84["T-84 · P0 предложен<br/>Автономная robot-платформа"]
    T82["T-82 · P1 предложен<br/>Durable history recovery"]
    T70["T-70 · DONE<br/>Position recovery log-noise reduction"]
    T67["T-67 · DONE<br/>TradingSystem report metrics correctness"]
    T80["T-80 · DONE подготовки<br/>Контракты · интеграция отдельно"]
    T79["T-79 · P2<br/>Crash-safe применение брокерских сделок"]
    T74["T-74 · DONE<br/>Order/trade identity and recovery diagnostics"]
    T75["T-75 · P2<br/>Order-state attempt correlation"]
    T76["T-76 · P0<br/>Trade-derived close sizing"]
    T71["T-71 · DONE<br/>Изоляция store integration tests"]
    T50C["T-50 · P1 · DONE<br/>Account catch-up"]
    T62U["T-62 · DONE · ранний контракт<br/>Instrument identity и quantity units"]
    T58D["T-58 · DONE<br/>Exact decimal quantities live/recovery"]
    T65["T-65 · DONE<br/>Ordering закрытия и terminal cleanup"]
    T63["T-63 · P0 · DONE<br/>Account identity и scoped orders/trades"]
    T72["T-72 · P0<br/>Evaluator notional / price / FX / margin"]
    T41["T-41 · P0<br/>Транспорт, managed streams и recovery"]
    T69["T-69 · P0 · основной этап<br/>Durable attempts и safe retry"]
    T73["T-73 · P1<br/>Net reconciliation и watermark"]
    T59S["T-59 · P0 · основа<br/>Reservation store и account lock"]
    T59A["T-59 · P0<br/>Accounting / partial fill / recovery"]
    T48["T-48 · P0<br/>Обязательное закрытие по deadline"]
    CLOSE["T-41 + T-48 · P0<br/>Интеграционная проверка recovery → close"]
    T51["T-51 · P1<br/>Reconciliation protections"]
    T68["T-68 · P1<br/>PositionBook persistence coherence"]
    T78["T-78 · P1<br/>Account order ledger и late attribution"]
    T53A["T-53 · DONE · фаза A<br/>Raw trade inbox и late attribution"]
    T77["T-77 · P1<br/>Фактические комиссии → financial net PnL"]
    T61["T-61 · P1<br/>Terminal config_missing"]
    T57["T-57 · P1<br/>Desired / observed state"]
    T54["T-54 · P1<br/>Scheduler, только если одобрен ADR"]
    T52["T-52 · P2<br/>Account position lifecycle"]
    T55["T-55 · P2<br/>Robot control API"]
    T56["T-56 · P2<br/>Account config packages"]
    T36["T-36 · P0<br/>Policy и атомарный admission"]

    T50C -->|"account catch-up"| T41
    T63 -->|"account scope"| T41
    T65 -->|"ordering safety"| T41

    T58D -->|"exact fill quantities"| T69
    T58D -->|"decimal close quantity"| T76
    T53A -->|"complete trade facts"| T76
    T76 -->|"trade-derived close size"| T69
    T50C -->|"current-generation trade catch-up"| T76
    T63 -->|"account-scoped identity"| T69
    T50C -->|"typed account snapshot / freshness"| T73
    T63 -->|"scoped broker inventory"| T73
    T58D -->|"exact quantities"| T73
    T62U -->|"quantity units"| T73
    T62U -->|"identity / quantity units"| T72

    T63 -->|"account keys"| T59S
    T59S -->|"reservation store"| T59A
    T69 -->|"placement outcome"| T59A
    T73 -->|"net watermark"| T59A
    T59A -->|"reservation accounting"| T36
    T72 -->|"risk valuation"| T36

    T69 -->|"safe close placement"| T48
    T69 -->|"durable attempt/token → OrderRef"| T75
    T41 -->|"recovery result"| CLOSE
    T48 -->|"deadline close guard"| CLOSE
    T73 -->|"freshness evidence"| T51
    T69 -->|"placement outcome"| T51

    T63 -->|"scoped keys / evidence"| T53A
    T53A -->|"stabilized raw ledger"| T77
    T53A -->|"полный raw ledger"| T52
    T73 -->|"net position result"| T52

    T63 -->|"account identity"| T61
    T61 -->|"terminal config block"| T57
    T57 -->|"desired/observed state"| T55
    T63 -->|"account-scoped config key"| T56
    T63 -->|"account-scoped position reads"| T68

    T69 -->|"durable placement attempts"| T54
    T59A -->|"reservation accounting"| T54
    T36 -->|"admission policy"| T54
    T50C -->|"account catch-up source"| T78
    T63 -->|"account-scoped canonical identity"| T78
    T53A -->|"simple resolver / raw ledger"| T79

    %% Контрактные зависимости: не задают порядок завершения задач.
    T65 -.-|"ordering и scoped identity"| T63
    T41 -.-|"placement outcome и отсутствие скрытого retry"| T69
    T41 -.-|"подключение источников price / FX"| T72
    T36 -.-|"policy: freshness и valuation buffer"| T72
    T36 -.-|"единая транзакция admission / reserve"| T59S
    T69 -.-|"attempt evidence для late attribution"| T53A
    T61 -.-|"полнота config set и terminal block"| T56
    T57 -.-|"plan/apply и desired state"| T56
    T51 -.-|"serialization и fail-closed при общей сверке"| T68
    T65 -.-|"монотонность terminal/order evidence"| T68
    T69 -.-|"исход уже переданного close placement"| T68
    T71 -.-|"shared-DB validation для store integration tests"| T65
    T70 -.-|"общие поля recovery WARN"| T74
    T74 -.-|"O-only OrderId-first path; fallback owned by T-75"| T75
    T65 -.-|"position ordering and monotone transitions"| T75
    T65 -.-|"согласованный event snapshot для close sizing"| T76

    T58D -.-|"typed Place failure receiver"| T69
    T58D -.-|"live/GetOrders validation handoff"| T50C
    T69 -.-|"attempt evidence for order attribution"| T78
    T74 -.-|"OrderId-first identity and ExecId scope"| T78
    T75 -.-|"unkeyed live-event boundary"| T78
    T78 -.-|"order evidence for late trade attribution"| T53A
    T78 -.-|"order inventory is not fill/net proof"| T73


    %% Индексы 0–40 — блокирующие зависимости, 41–63 — контрактные связи.
    %% Исходящие блокирующие связи завершённых задач, включая T-62, зелёные; остальные красные.

    T50C -->|"coordinator/source contract"| T82
    T53A -->|"durable idempotent raw intake"| T82
    T41 -.-|"generation и pass provenance"| T82
    T41 -.-|"source verdict; missing orders в T-51"| T51
    T41 -.-|"raw envelope и handle-bound pass"| T53A
    T41 -.-|"generation-bound Asset facade"| T62U
    T41 -.-|"Account freshness evidence и policy"| T36

    FSVariants -->|"реестр, контракт исполнения и контрольные сценарии"| SL87
    FSVariants -->|"реестр вариантов и изолированный MA executor"| T91
    FSVariants -->|"реестр самостоятельных вариантов"| T92
    FSVariants -->|"варианты и каноническая identity"| T95
    %% Ребро 71 — выполненная предпосылка композиции; прежние индексы сохранены.
    linkStyle 71 stroke:#15803d,stroke-width:2px,color:#ffffff
    classDef p3 fill:#f3e8ff,stroke:#7e22ce,color:#111827
    class FSVariants done
    class SL87 p3
    %% Ребро 72 — поставленный реестр SL-88 для T-91.
    linkStyle 72 stroke:#15803d,stroke-width:2px,color:#ffffff
    %% Ребро 73 — поставленный реестр SL-88 для T-92.
    linkStyle 73 stroke:#15803d,stroke-width:2px,color:#ffffff
    %% Ребро 74 — поставленный реестр SL-88 для T-95.
    linkStyle 74 stroke:#15803d,stroke-width:2px,color:#ffffff

    %% Рёбра 64–65 — блокирующие из DONE; 66–70 — контрактная координация.
    linkStyle 64 stroke:#15803d,stroke-width:2px,color:#ffffff
    linkStyle 65 stroke:#15803d,stroke-width:2px,color:#ffffff
    linkStyle 67,68,69,70 stroke:#2563eb,stroke-width:2px,stroke-dasharray:6 4,color:#2563eb
    linkStyle 66 stroke:#e6ecfa,stroke-width:2px,stroke-dasharray:6 4,color:#e6ecfa
    class T82 p1
    linkStyle default stroke:#64748b,stroke-width:1.5px
    linkStyle 6,15,16,17,18,19,20,21,22,23,24,25,29,31,32,35,36,37 stroke:#dc2626,stroke-width:2px,color:#ffffff
    linkStyle 0,1,2,3,4,5,7,8,9,10,11,12,13,14,26,27,28,30,33,34,38,39,40 stroke:#15803d,stroke-width:2px,color:#ffffff
    linkStyle 41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63 stroke:#e6ecfa,stroke-width:2px,stroke-dasharray:6 4,color:#e6ecfa

    classDef p0 fill:#fee2e2,stroke:#b91c1c,color:#111827
    classDef p1 fill:#fef3c7,stroke:#b45309,color:#111827
    classDef p2 fill:#dbeafe,stroke:#1d4ed8,color:#111827
    classDef done fill:#dcfce7,stroke:#15803d,color:#14532d,stroke-width:3px
    class T63,T41,T69,T72,T59S,T59A,T36,T48,T76,CLOSE,T84 p0
    class T73,T51,T68,T78,T77,T61,T57,T54 p1
    class T52,T55,T56,T75,T79 p2
    class T50C,T63,T70,T74,T71,T67,T58D,T65,T80,T53A,T62U,SL85,SL86 done
```

Пояснения к последовательности:

- sl-86 — DONE / INTEGRATED: выбор группы по `instrument_type` и отдельный SQL reader включены
  в локальный master; runtime-проверки повторены на целевом checkout. Межзадачные блокирующие
  зависимости не установлены; порядок существующих P0/P1 не меняется.

- sl-85 — DONE: самостоятельная offline-задача FuturesSimple; SMA/EMA, период и времена задаются конфигом. Прежний lint FAIL принят пользователем; новых зависимостей нет.
  Использует существующие cache/DealFactory/executor; блокирующие связи с live-задачами не установлены.

- T-51 сохраняет P1 и текущий порядок: отсутствующие local pending orders/targeted GetOrder переданы
  ей из T-41 r16. Связь T-41—T-51 контрактная; блокирующего ребра T-51 → T-41 нет.
- T-41 сохраняет T-53 raw envelope/исходный pass и T-62 Asset boundary; не создаёт их store/provider.
  Общий account epoch, scheduler, age-check и apply barrier принадлежат T-41; policy admission — T-36.
  Эти контрактные связи не переоткрывают завершённые T-50/T-53/T-62/T-63.
- T-82 зависит от T-50/T-53; T-41 согласует generation/pass boundary и завершается без T-82.
  P1 для T-82 предложен, порядок остальных задач сохранён.

- T-77 — единая финансовая задача фаз B–C.
  T-53 → T-77: предпосылка raw ledger/attribution интегрирована в локальный master; исследование источника
  комиссий можно начать раньше. Фаза B предшествует C. SCR-T53-018 закрыт решением пользователя.
  Точность raw данных T-53 реализована и проверена целевыми live/GetTrades SQL-сценариями в основном checkout; приёмка завершена (18 AC, EXEC-026…028), код интегрирован в локальный master.

- T-80 — DONE подготовки на T `c13fd5e`, без блокирующих рёбер к функциональному
  backlog. T-63/T-74/T-75 и T-67 — источники этапов identity/report-metrics, а не зависимости поставки.
  Процесс P активирован, 18 доменов исследованы, B..T сверён, 22/22 этапа и итоговая проверка
  завершены. Пакет находится в основном checkout; временный worktree сохраняет B.
  Доменные нормы не включены в master; отдельная интеграция требуется для передачи владельцев.
  DONE не означает устранение GAP или runtime PASS.

- T-58 передаёт typed quantity failure существующему production receiver и exact decimal observations
  во все ingress/store/recovery пути. T-69 не является prerequisite; её durable resolver может позже
  подключиться к typed result seam. Retry policy остаётся владельцем T-69, catch-up/readiness — T-50/T-73.

- Единый узел T-41 принимает ранний catch-up coordinator/read contract t-50; эта зависимость не требует
  готового net/watermark этапа t-73. DONE T-65 поставляет ordering safety для recovery integration t-41.
- T-65 завершена до полного T-63; пунктирная связь фиксирует совместимость ordering и scoped identity.
  T-65 сохраняет исторические контрактные связи с T-63/T-68/T-76 и блокирующий вход T-41, теперь выполненный.
- T-62 завершена в worktree 689f; включение кода в master остаётся отдельным шагом. Evaluator t-72 подключает price/FX
  источники в координации с t-41; граф не означает отсутствие общих файлов.
- T-59 store/lock можно принять до net/watermark; полная бухгалтерия требует decimal quantities T-58,
  outcome T-69 и net/watermark T-73.
  Policy-параметры T-36 согласуются заранее; evaluator t-72 и готовый admission не являются предпосылкой для начала store/lock основы t-59.
- T-78 сохраняет broker order observations и attribution отдельно от attempt/outcome T-69. T-50 и T-63
  являются завершёнными блокирующими входами; T-69/T-74/T-75 координируются по evidence и identity.
  T-53 может использовать ledger T-78 для позднего trade attribution, но её raw trade intake от него не зависит.
- T-53 A поставляется поверх scoped storage T-63, не ожидая комиссий. Для T-52 необходим полный raw trade
  ledger этой фазы и net-сверка T-73; T-77 потребляет его для commissions/net PnL. Ни order observations
  T-78, ни order status сами по себе не доказывают исполнение или net position.
- T-76 переключает размер close request на Trade facts. Его приёмка требует current-generation catch-up
  T-50, полного raw intake T-53A и готового decimal path T-58; рассчитанный размер сохраняет durable
  placement T-69. Успешный catch-up или локальный SELECT отдельно не доказывает полноту. Это блокирует
  интегрированную приёмку close-size пути T-69, но не независимые open-placement/retry работы. T-65 связан
  контрактно по согласованному срезу position/order/trade событий, но не блокирует T-76. T-48 использует
  этот результат транзитивно через штатный close путь T-69.
- T-54 начинается с ADR по согласованным инвариантам T-36/T-69/T-59. Его можно подготовить заранее;
  стрелки к T-54 показывают предпосылки приёмки реализации scheduler, если ADR подтвердит необходимость.
- T-57 также потребляет уже завершённую T-37; выполненные задачи не загромождают граф.
  Для T-56 нужна совместимость с lifecycle T-57/T-61, но их полная реализация не указана как блокер.
- Транзитивные зависимости не дублируются: например, T-48 получает зависимость от T-63 через T-69,
  а T-36 — от T-50/T-58/T-63/T-69 через T-59. P2 показан как продолжение P0/P1; T-49 поглощена T-41.
  T-64, ненумерованные и UNASSIGNED-пункты не включены: для них здесь не закреплены приоритет
  и проверенная последовательность реализации.

Текстовая сводка тех же основных зависимостей:

```text
t-41 transport + ранний catch-up t-50 → приёмка recovery

t-65 DONE → t-41 (ordering safety); T-65 -.- t-63/t-68/t-76 (контрактная совместимость)

t-50 catch-up + t-63 + DONE decimal quantities t-58 + identity/units t-62 → t-73 net/watermark
t-58 + t-63 + t-41/t-65 contracts → t-69 (durable attempts / placement safety)
t-50 + t-53A + t-58 → t-76 (trade-derived close sizing); t-65 -.- t-76 (согласованный event snapshot)
T-84 — самостоятельная ветка автономной эксплуатации robot-платформы; подтверждённых блокирующих зависимостей пока нет.
t-76 → t-69 (durable close attempt с рассчитанным размером)
t-63 + decimal quantities t-58 + outcome t-69 + watermark t-73 → t-59 store/accounting
t-62 contract + t-72 evaluator + t-50 freshness + t-63/t-59/t-73 → t-36 active admission

t-63 + safe retry t-69 → t-48 обязательное закрытие
t-41 + t-48 → интеграционная проверка recovery / отсутствие цен → overdue close
t-73 + t-69 → t-51 protections

t-63 → t-68 (persisted status → live PositionBook)
t-51 / t-65 / t-69 ⇢ t-68 (reconcile serialization / terminal ordering / in-flight placement)
t-71 ⇢ t-65 (безопасная shared-DB верификация store integration tests)
t-70 -.- t-74 — координация полей recovery WARN; завершение одной задачи не блокирует другую.
t-50 + t-63 → t-78 durable account-order ledger; t-69/t-74/t-75 -.- t-78 по attempt evidence и identity.
t-78 -.- t-53 (order evidence для trade late attribution; trade intake независим) и t-73 (order inventory не доказывает fill/net).
t-69 → t-75 — t-69 поставляет durable attempt/client token и связь с canonical OrderRef; t-75 безопасно применяет live event без OrderId.
t-65 -.- t-75 — T-65 задаёт ordering и монотонность переходов; t-74 -.- t-75 — T-75 подключает attempt-correlated fallback к готовому O-only OrderId-first пути T-74; завершение T-74 от этой работы не зависит. До результата T-75 live fallback остаётся fail-closed.

t-63 → t-61 → t-57 → t-55
t-63 + t-61 → новая account identity и остановка исчезнувшей старой (ручной stop/check/start по D4)
t-63 → t-56
t-53 phase A + t-73 → t-52 lifecycle
t-53 phase A → t-77 commissions / financial net PnL
t-53 simple resolver arbitration → t-79 crash-safe attribution/apply recovery

t-80 — DONE подготовки REQ/AC/CON на T c13fd5e; блокирующих зависимостей нет, интеграция отдельно.
```

Стрелки описывают необходимые результаты, а не запрещают раннюю разработку независимых этапов.
Store/lock основу t-59 можно принять до watermark; привязка accounting к покрытию выполняется после
net-этапа t-73. T-36 потребляет готовый t-59 и не является его реализационной предпосылкой.
Решение t-36 и запись t-59 выполняются в одной транзакции без отпускания account lock.

## План ближайшей проработки (2026-10-12)

Под проработкой здесь понимаются proposal/requirements/SPEC-03 этапы; этот порядок не меняет приоритеты
и не разрешает начинать реализацию до прохождения task-flow gates.

1. **T-41 — продолжить уже идущую сессию**, не создавать параллельную копию. Внешние блокирующие
   предпосылки T-50 и T-65 завершены; закрыть собственное противоречие T41-R21 и повторно проверить
   затронутую дельту.
2. **T-76 — начать requirements.** T-50, T-53A и T-58 готовы; T-65 — контрактная координация.
   Закрыть SCR-76-001..003: evidence полноты Trades, учёт нескольких close attempts и согласованный
   момент снимка размера. До этого реализацию не начинать.
3. **T-69 — продолжить независимую SPEC-03-проверку и проработку open-placement/retry.** T-76 блокирует
   только интегрированный close-size путь. Собственные условия T-69 сохраняются: VER-001 требует решения
   trust model, а upstream-контракты T-41/T-65 должны пройти свои gates до интегрированной приёмки.
4. **T-78 — начать полный этап требований.** Блокирующие входы T-50 и T-63 завершены; T-69/T-74/T-75,
   T-53 и T-73 являются контрактной координацией/потребителями, а не блокерами старта.
5. **T-73 — начать requirements.** T-50/T-63/T-58 готовы, результат T-73 нужен нескольким P0/P1.
   T-62 завершена, но её код ещё не включён в master: учитывать это как gate реализации/интеграции.
6. **T-59 — прорабатывать только основу store/lock.** Её можно принять до T-73; полная бухгалтерия и
   recovery ждут outcome T-69 и watermark T-73.

Следующей параллельной волной можно уточнять T-68 и T-61 на базе завершённой T-63. T-77 можно начать с
исследования источника комиссий; приёмка финансового слоя ждёт стабилизированного raw ledger T-53.
Полный admission T-36, reconciliation protections T-51, supervisor T-57, correlation T-75 и lifecycle
T-52 остаются за своими указанными upstream-результатами. Для T-48 допускается отдельная проработка
deadline guard, но интегрированный путь защитного close зависит от safe placement T-69.

Исполнение и финальная приёмка продолжают следовать графу: T-76 → close-size интеграция T-69;
T-69 + T-73 → полная T-59; готовые T-59/T-62/T-69/T-72/T-73 вместе с T-50/T-58/T-63 → полный admission T-36.

Полная t-41 не блокирует wall-clock guard t-48 при доступном orders API и выполненных order/placement
guards. Transport probe не открывает risk gate. T-49 отдельной веткой не исполняется.
T-51 пока сохраняется самостоятельной задачей; её обсуждавшееся поглощение здесь не выполнялось.

## Не выполнять как самостоятельные задачи

| Путь | Статус | Причина |
|---|---|---|
| `spec/t-38. active-risk-manager/` | SUPERSEDED | `proposal.md` пуст. Решение active sizing/CheckAndReserve — t-36; reservation store/accounting — t-59; account identity — t-63. |
| [price-provider-improvement](t-xx.%20price-provider-improvement/proposal.md) | SUPERSEDED | Scope поглощён t-41, включая managed transport бывшей t-49. После принятия t-41 каталог можно архивировать как исторический draft. |
| [t-49 — единое владение reconnect](backlog/t-49.%20finam-grpc-reconnect-ownership/proposal.md) | SUPERSEDED | Полностью поглощена t-41: ADR, managed stream/terminal outcome, lifecycle, retry/auth coordination, stability и migration всех streams. Исторический proposal и карта переноса сохранены; отдельного plan/реализации нет. |
| `spec/t-40. risk-management/` | SUPERSEDED / EMPTY | Каталог не содержит постановки. Risk scope закреплён за t-36/t-59/t-62/t-72; account identity — t-63. |
| [архитектурный анализ](t-xx1.%20archtecture-analyze/analyze-v1.md) | DONE / REFERENCE | Аналитический артефакт, не исполняемая задача. Актуальные риски сведены в `ARCHTECTURE_REVIEW.md` и этот реестр. |

## Выполненные задачи и закрытые пункты прежнего backlog

| Задача / прежний пункт | Статус | Что закрыто | Что осталось отдельно |
|---|---|---|---|
| [t-25 — multi-symbol price provider](archive/t-25.%20multi-symbol-price-provider/final-verification.md) | DONE | Per-symbol streams, routing через конкретный stream, reconnect и изоляция символов; старый пункт t-24 о cross-delivery закрыт в принятой модели `symbol=TICKER@MIC`. | Полная canonical instrument identity для persistence/metrics остаётся P2 совместно с t-62. |
| [t-26 — robot metrics](archive/t-26.%20robot-metrics/final-verification.md) | DONE | `HealthRegistry`, `/healthz`, `/readyz`, per-robot health, panic metrics, robot/account labels и dashboards. | TradingGate как синхронный запрет open относится к t-36/t-50, а не readiness. |
| [t-28 — instance lease](archive/t-28.%20instance-lease/final-verification.md) | DONE | Lease/takeover и stuck-sweep истёкших runs. Старый пункт t-24 о perpetual running-run закрыт. | В архивной верификации не выполнялись DB/goose integration tests без `TEST_DATABASE_URL`; это ограничение проверки, не новая feature-задача. |
| [t-34 — trade stream и метрики](archive/t-34.%20trade-stream-metrics/status.md) | DONE | Trade stream, `finam_trades`, известная attribution, decimal trades, VWAP, gross PnL, slippage, live/recovery. | External/unresolved trades — t-53; комиссии и финансовый net PnL — t-77; net reconciliation — t-73. |
| [t-35 — account streaming](archive/t-35.%20account-streaming/final-verification.md) | DONE | Нормализованный `AccountState`, reducer, snapshots/events, equity/cash/portfolio/broker positions. | Typed freshness/version read contract — DONE в t-50; net comparison — t-73; второй broker-position reader не нужен. |
| [t-37 — bounded startup retries](archive/t-37.%20robot-startup-retries/status.md) | DONE | Единый bounded budget, backoff, stable TTL, last error и метрики. | Persistent desired/observed и manual operations — t-57/t-55; общие stream failures — t-41 (включая поглощённую t-49). |
| [t-39 — position/capital dashboards](archive/t-39.%20position-capital-dashboards/status.md) | DONE | Account-first metrics, position/capital dashboards, freshness и Prometheus persistence. | Test race и future multi-account/board вопросы зарегистрированы выше. |
| [t-42 — stream/closing/reconcile fixes](archive/t-42.%20bugfix-stream-closing-reconcile/final-verification.md) | DONE | Dual broker IDs, восстановление сегмента по валидной метке, снижение reconcile spam. | Не заменяет account-level t-50 и placement outcome t-69. |
| [t-43 — closing fixes](archive/t-43.%20bugfix-fix-closing/final-verification.md) | DONE | Исправлены переходы close/recovery и восстановление по локальным order facts. | Реализованный retry после ошибки placement небезопасен при потерянном ответе; системное исправление — P0 t-69. |
| [t-71 — изоляция store-интеграционных тестов](archive/t-71.%20store-integration-test-isolation/task.md) | DONE | Адресные fixtures и cleanup для shared `*_test` БД, устойчивые assertions, unit seams и opt-in process/barrier/sentinel harness; short-task-flow завершён. | Полный runtime suite имеет известные FAIL по execution-label contract, immutable identity refusal и position-transition expectations; они зафиксированы в task.md и не заявляются как PASS. |
| [t-74 — диагностические логи identity-конфликтов и recovery заявок](t-74.%20order-identity-diagnostics/task.md) | DONE | O-only attribution/recovery, source-scoped `ExecId` diagnostics, recovery context и trade replay mismatch details; проверки завершены, short-task-flow закрыт. | Live fallback без `OrderId` по watermark + attempt token → canonical `OrderRef` принадлежит T-75; пока T-75 на паузе, fallback остаётся fail-closed. |
| [t-70 — снижение шума повторных WARN](t-70.%20position-recovery-log-noise/final-verification.md) | DONE | Дедупликация по эпизоду, точный fill, сохранение ошибок recovery и торгового поведения; COR-001 закрыт. | T70-R2: политика периодических напоминаний отложена. |
| [t-50 — account catch-up и typed read API](t-50.%20net-position-reconciliation/final-verification.md) | DONE | Единый Order/Trade catch-up, typed AccountState freshness/read API, source outcomes и canonical order identity; COR-003 закрыт. | Runtime generation publisher — t-41; targeted resolver — t-69; net reconciliation/watermark — t-73. Два падения дополнительного полного monitoring suite зафиксированы в final-verification; обязательные T-50 проверки прошли. |
| [t-63 — account identity/scoping](backlog/t-63.%20account-identity-scoping/final-verification.md) | DONE | Account identity и account-scoped persistence известных orders/trades, process isolation и execution identity; финальная верификация revision 5 — ГОТОВО К ПРИЁМКЕ. | Полный account-wide raw order ledger неизвестных broker observations — T-78. |
| [t-67 — корректность метрик отчётов ТС](t-67.%20report-metrics-correctness/final-verification.md) | DONE | Канонический расчёт и provenance метрик, атомарная публикация, nullable API/store контракт, CSV/UI единицы и shared fixture от publisher до frontend; все 50 AC отображены на evidence, COR-002/FIX-010 закрыты. | Race-вариант нового cross-surface fixture теста отдельно не запускался; прежнее publisher/API/store race evidence сохранено в status. |
| [t-65 — race закрытия позиции и broker stream](t-65.%20close-order-stream-race/final-verification.md) | DONE / INTEGRATED | Единый per-position ordering для result/order/trade/recovery, монотонные persistent transitions, committed API и terminal cleanup; финальная проверка 06 — 58/58 AC PASS. Код и spec перенесены в основной checkout отдельными task/checkpoint-коммитами. | Raw trade-before-order остаётся t-53A; durable placement outcome — t-69; account net reconciliation — t-51/t-73. |
| [t-53 — raw trade inbox и late attribution](backlog/t-53.%20commission-external-trades/final-verification.md) | DONE / INTEGRATED | Exact raw price/quantity/presence, durable provenance, guarded attribution/resolver, external disposition и quarantine; 22 REQ / 18 AC / 12 CON, EXEC-026…028. | Код и spec включены в master (пакет `32f547d..019c5d4`); финансы B–C — T-77, crash-safe apply — T-79. |
