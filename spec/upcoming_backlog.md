# Upcoming backlog — приоритетный реестр задач

Актуализировано: 2026-10-08 по текущим постановкам, архивным результатам и
[архитектурному ревью](../ARCHTECTURE_REVIEW.md).

Задачи расположены в едином порядке **P0 → P1 → P2 → P3**, независимо от размещения в `spec/`
или `spec/backlog/`. Внутри уровня сохранён согласованный порядок приоритетов. Номер строки обозначает
приоритет рассмотрения, а не строгую последовательность реализации: зависимости этапов приведены ниже.
Выполненные и поглощённые задачи вынесены в конец и не входят в очередь исполнения.

Статусы:

- `CURRENT` — актуальная постановка в `spec/`, но не обязательно начата по `plan.yaml`;
- `BACKLOG` — сформирован proposal, задача ещё не перенесена в `spec/`;
- `DONE` — реализация завершена и находится в `spec/archive/`;
- `SUPERSEDED` — постановка заменена другой задачей и не должна реализовываться отдельно;
- `UNASSIGNED` — проблема подтверждена, но отдельный t-NN ещё не создан.

## P0 — безопасность торговли и риск

| Порядок | Задача | Статус | Содержание и зависимости |
|---:|---|---|---|
| 1 | [t-58 — точность исполненных quantities](backlog/t-58.%20decimal-filled-quantities/proposal.md) | DONE / INTEGRATED · phase-1/2/3 | Optional exact decimal fill для Place/live/GetOrders/store/recovery, optional presence и PostgreSQL NUMERIC; typed quantity failure проходит до production receiver. Перенесена в master коммитами `55faf67`, `4d211b4`, `d7217a4`, `c36f3fe`; T-74 OrderID-only event identity сохранена. Close sizing остаётся T-76; quantity units задаёт T-62. T-69 позднее подключит durable resolver к typed result seam. Итог: [T-58 final verification](backlog/t-58.%20decimal-filled-quantities/final-verification.md). |
| 2 | [t-41 — восстановление потоков и транспорта Finam](t-41.%20price-stream-staleness-closing/proposal.md) | CURRENT / PROPOSAL | Реальный инцидент потери цен, auth/reconnect storm и дефекты lifecycle. Поглощает t-49: managed streams, ADR adapter/fork, auth coordinator, generations, bounded recovery, session-aware price idle и consumer-stall защита. Все deadline/close правила — t-48; production catch-up — ранний этап t-50. |
| 4 | [t-48 — обязательное закрытие по deadline](backlog/t-48.%20independent-close-deadline-guard/proposal.md) | BACKLOG / P0 | Persisted CloseDeadline, свечной и wall-clock триггеры, replay/stale-price аудит и overdue alerts. Safe retry — t-69, account identity — t-63. Полная t-41 не блокирует guard; совместный recovery → close проверяется при интеграции. |
| 5 | [t-62 — instrument risk specification](backlog/t-62.%20instrument-risk-specification/proposal.md) | BACKLOG / P0 | Ранний контракт instrument identity/quantity units нужен net-сверке t-50. Полный evaluator unit notional, price/FX и margin — предпосылка t-36. Policy параметры предоставляет t-36, provider не реализует собственный admission/gate. |
| 6 | [t-59 — store и бухгалтерия risk-reservations](backlog/t-59.%20partial-fill-reservation-accounting/proposal.md) | BACKLOG / P0 | Schema/store, account lock, идемпотентная первичная запись, partial-fill/release/recovery. Использует identity t-63, decimal quantities t-58, placement outcome t-69 и watermark t-50. Поставляет механизм до t-36 и не ждёт готового admission; разрешение и формула размера остаются t-36. |
| 7 | [t-36 — риск-политика и атомарный допуск открытия](t-36.%20aggregate-risk-limits/proposal.md) | CURRENT / PROPOSAL | Policy, равные бюджеты, gross valuation, лимиты и CheckAndReserve через готовый механизм t-59. После t-63, net/watermark t-50, placement safety t-69, accounting t-59 и evaluator t-62. Подключает всех writers к общему account lock и выполняет сквозную приёмку; прежние t-36A/t-36B больше не обозначают исполняемые этапы. |

## P1 — согласованность счёта и управление жизненным циклом

| Порядок | Задача | Статус | Содержание и зависимости |
|---:|---|---|---|
| 8 | [t-50 — account catch-up и net-position reconciliation](backlog/t-50.%20net-position-reconciliation/proposal.md) | BACKLOG / P1 | Ранний account catch-up нужен production recovery t-41 и не ждёт net-сверки. Typed read/freshness — единственная реализация здесь. Net/watermark использует t-63, decimal-фазу t-58 и единицы t-62; не зависит от готового t-59 или active risk. Его результат затем потребляют t-59/t-36. |
| 9 | [t-51 — reconciliation protections](backlog/t-51.%20reconciliation-protections/proposal.md) | BACKLOG / P1 | Causal/grace barrier, targeted query, resolver `opening/closing/placement_unknown`, per-symbol isolation и корректный DB retry. Не создаёт второй placement resolver: владельцем unknown остаётся t-69. |
| 10 | [t-53 — комиссии, external trades и поздняя атрибуция](backlog/t-53.%20commission-external-trades/proposal.md) | BACKLOG / P1 | По инциденту t-65 первой отдельно принимается Фаза A: raw account trade inbox до attribution, quarantine external/unresolved и replay-safe late attribution. Она зависит от account-scoped хранения известных orders/trades t-63, но не ждёт комиссий/net PnL; комиссии и net остаются следующими фазами t-53. |
| 11 | [t-61 — terminal config_missing](backlog/t-61.%20missing-config-terminal-state/proposal.md) | BACKLOG / P1 | Удалённый конфиг не позволяет запуск из старого robots.config. По полному набору старого счёта останавливает и прежнюю identity после смены account/name в t-63; сохраняет торговую историю. Проверка на bootstrap/поддержанном apply, без watcher. Terminal block имеет приоритет над desired state t-57; по D4 межсчётный перенос выполняется оператором в порядке stop/check/start. |
| 12 | [t-57 — desired/observed state Supervisor](backlog/t-57.%20supervisor-desired-state/proposal.md) | BACKLOG / P1 | Заменяет небезопасное «воскрешать stopped/error» постоянным desired state и отдельным observed state. Потребляет bounded startup retry t-37, account scope t-63 и обязана уважать t-61. |
| 13 | [t-54 — order scheduling policy](backlog/t-54.%20order-scheduling-policy/proposal.md) | BACKLOG / P1 / ADR | Сначала решить, нужен ли scheduler. Порядок вызовов RPC не гарантирует порядок fills. Если очередь нужна, она должна быть durable, учитывать intent/attempt t-69, close priority и accounting t-59. |

## P2 — развитие и технические улучшения

| Порядок | Задача | Статус | Содержание и зависимости |
|---:|---|---|---|
| 14 | [t-52 — account position lifecycle](backlog/t-52.%20account-position-lifecycle/proposal.md) | BACKLOG / P2 | Derived lifecycle и cross-zero из полного raw trade ledger. После t-53 и t-50; synthetic opening balance допускается только как marker, не как fake trade. |
| 15 | [t-55 — robot control API](backlog/t-55.%20robot-api/proposal.md) | BACKLOG / P2 | Account-scoped start/stop/restart через desired state, без прямого доступа к Runner/Executor/PositionBook. После t-63, t-57 и terminal semantics t-61. |
| 16 | [t-56 — account robot config packages](backlog/t-56.%20account-robot-config-packages/proposal.md) | BACKLOG / P2 | Manifests/templates, составной ключ (account_id, name) по t-63, локальное name одинаково в YAML и БД, strict typed merge и plan/apply. Не является командой запуска и не меняет desired state. После account identity t-63; lifecycle согласовать с t-57/t-61. |
| 17 | [Устранение дублирования trading system/backtest](t-xx.%20trading-system-deduplication/proposal.md) | CURRENT / DRAFT | Отдельный поток работ вне P0/P1 надёжности `trading_robot`. Сначала присвоить свободный t-NN и повторно проверить import-cycle против текущего кода. |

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
- **Не смешивать:** durable placement intent относится к t-58; общий scheduler — t-54.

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

### Синхронизация документации и domain skills

- **Статус:** UNASSIGNED.
- **Источник:** [ARCHTECTURE_REVIEW.md, риск 10](../ARCHTECTURE_REVIEW.md).
- **Суть:** часть `docs/robot` и risk-manager skills описывает прежние сигнатуры, in-memory гарантии и
  observability до t-34/t-35/t-39.
- **Объём:** после фиксации t-41 и t-36 обновить архитектурные схемы, contracts и эксплуатационные runbooks;
  не заявлять, что значимого in-memory состояния нет.

## P3 — рефакторинг

### Декомпозиция PositionBook и Supervisor по политикам

- **Статус:** UNASSIGNED / REFACTORING.
- **Источник:** [ARCHTECTURE_REVIEW.md, риск 9](../ARCHTECTURE_REVIEW.md).
- **Суть:** выделять `PlacementRecovery`, reconcilers, restart policy и health evaluator по мере реализации
  t-50/t-51/t-57, сохраняя `PositionBook`/Supervisor фасадами и владельцами синхронизации.
- **Ограничение:** не делать отдельный big-bang refactoring до закрытия P0/P1 рисков.

## Зависимости и рекомендуемый порядок исполнения

Приоритет задачи и готовность её предпосылок учитываются раздельно. Ранний catch-up этап t-50
выполняется для production recovery t-41, хотя полный net-контур t-50 имеет приоритет P1.

### Разделение t-36

Account identity вынесена в отдельную t-63. Риск-политика и admission остаются t-36,
хранение и бухгалтерия reservations — t-59.

### Порядок поставки с учётом зависимостей

#### Граф последовательности выполнения

Сплошная серая стрелка `A → B` означает: результат A нужен до завершения и приёмки B. При нескольких
входящих сплошных стрелках нужны все предпосылки. Синяя пунктирная линия без стрелки обозначает
зависимость по контракту или совместной интеграции: задачи должны согласовать подписанный на линии
аспект, но это не требует завершать одну задачу целиком перед началом другой.
Независимые ветви можно разрабатывать параллельно; порядок расположения узлов не задаёт очередь.
Приоритет указан в каждом узле и дополнительно выделен цветом; цвет рёбер обозначает тип связи.

T-41, T-50, T-58, T-59, T-62 и T-53 разделены на отдельно поставляемые результаты: иначе граф ошибочно
заставлял бы ждать целую задачу или создавал цикл между transport recovery и account catch-up.
Узлы интеграционной проверки обозначают совместную приёмку, а не новые задачи.

```mermaid
flowchart TD
    T67["T-67 · DONE<br/>TradingSystem report metrics correctness"]
    T65["T-65 · P0<br/>Ordering закрытия и terminal cleanup"]
    T63["T-63 · P0<br/>Account identity и scoped orders/trades"]
    T41T["T-41 · P0<br/>Транспорт и managed streams"]
    T50C["T-50 · P1 · ранний этап<br/>Account catch-up"]
    T41R["T-41 · P0<br/>Интеграция и приёмка recovery"]
    T58D["T-58 · DONE<br/>Exact decimal quantities live/recovery"]
    T69["T-69 · P0<br/>Durable attempts и safe retry"]
    T62U["T-62 · P0 · ранний контракт<br/>Instrument identity и quantity units"]
    T62E["T-62 · P0<br/>Evaluator notional / price / FX / margin"]
    T50N["T-50 · P1<br/>Net reconciliation и watermark"]
    T59S["T-59 · P0 · основа<br/>Reservation store и account lock"]
    T59A["T-59 · P0<br/>Accounting / partial fill / recovery"]
    T36["T-36 · P0<br/>Policy и атомарный admission"]
    T48["T-48 · P0<br/>Обязательное закрытие по deadline"]
    CLOSE["T-41 + T-48 · P0<br/>Интеграционная проверка recovery → close"]
    T51["T-51 · P1<br/>Reconciliation protections"]
    T53A["T-53 · P1 · фаза A<br/>Raw trade inbox и late attribution"]
    T53B["T-53 · P1 · фазы B–C<br/>Комиссии → net PnL"]
    T61["T-61 · P1<br/>Terminal config_missing"]
    T57["T-57 · P1<br/>Desired / observed state"]
    T54["T-54 · P1<br/>Scheduler, только если одобрен ADR"]
    T52["T-52 · P2<br/>Account position lifecycle"]
    T55["T-55 · P2<br/>Robot control API"]
    T56["T-56 · P2<br/>Account config packages"]
    T71["T-71 · DONE<br/>Изоляция store integration tests"]

    T41T --> T41R
    T50C --> T41R
    T63 --> T41R
    T65 --> T41R

    T58D --> T69
    T63 --> T69
    T63 --> T50N
    T58D --> T50N
    T62U --> T50N
    T62U --> T62E

    T63 --> T59S
    T59S --> T59A
    T69 --> T59A
    T50N --> T59A
    T59A --> T36
    T62E --> T36

    T69 --> T48
    T41R --> CLOSE
    T48 --> CLOSE
    T50N --> T51
    T69 --> T51

    T63 -->|"scoped keys / evidence"| T53A
    T53A --> T53B
    T53A -->|"полный raw ledger"| T52
    T50N --> T52

    T63 --> T61
    T61 --> T57
    T57 --> T55
    T63 --> T56

    T69 --> T54
    T59A --> T54
    T36 --> T54

    %% Контрактные зависимости: не задают порядок завершения задач.
    T65 -.-|"ordering и scoped identity"| T63
    T41T -.-|"контракт потери потока и catch-up"| T50C
    T41T -.-|"placement outcome и отсутствие скрытого retry"| T69
    T41T -.-|"подключение источников price / FX"| T62E
    T36 -.-|"policy: freshness и valuation buffer"| T62E
    T36 -.-|"единая транзакция admission / reserve"| T59S
    T69 -.-|"attempt evidence для late attribution"| T53A
    T61 -.-|"полнота config set и terminal block"| T56
    T57 -.-|"plan/apply и desired state"| T56
    T71 -.-|"shared-DB validation для store integration tests"| T65

    %% Индексы 0–31 — последовательность, 32–41 — контрактные зависимости.
    linkStyle default stroke:#64748b,stroke-width:1.5px
    linkStyle 32,33,34,35,36,37,38,39,40,41 stroke:#e6ecfa,stroke-width:2px,stroke-dasharray:6 4,color:#e6ecfa

    classDef p0 fill:#fee2e2,stroke:#b91c1c,color:#111827
    classDef p1 fill:#fef3c7,stroke:#b45309,color:#111827
    classDef p2 fill:#dbeafe,stroke:#1d4ed8,color:#111827
    class T65,T63,T41T,T41R,T69,T62U,T62E,T59S,T59A,T36,T48,CLOSE p0
    class T50C,T50N,T51,T53A,T53B,T61,T57,T54 p1
    class T52,T55,T56 p2
    classDef done fill:#dcfce7,stroke:#15803d,color:#14532d,stroke-width:3px
    class T71,T67,T58D done
```

Пояснения к последовательности:

- T-41 transport и ранний catch-up T-50 разрабатываются совместно по согласованному контракту;
  catch-up не ждёт net-этапа T-50. Account scope T-63 и ordering T-65 нужны пересекающейся интеграции
  T-41, но не блокируют начало работы над транспортом.
- Между T-65 и T-63 только пунктирная контрактная связь: hotfix T-65 допускается до T-63, а при обратном порядке
  использует уже scoped contracts. При объединении обе задачи сохраняют ordering и identity гарантии.
- T-62 можно начать с identity/units и вычислений параллельно трём текущим задачам. Подключение
  источников price/FX и сборку зависимостей согласовать с T-41; граф не означает отсутствие общих файлов.
- T-59 store/lock можно принять до net/watermark; полная бухгалтерия требует decimal quantities T-58 и placement outcome T-69.
  Policy-параметры T-36 согласуются заранее, но готовый admission не является предпосылкой T-62/T-59.
- T-53 A поставляется после нужного scoped-хранилища T-63, не ожидая комиссий. Для T-52 необходим
  полный raw ledger этой фазы и net-сверка T-50; комиссии/net PnL — отдельная последующая ветвь T-53.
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

t-63 + DONE decimal quantities t-58 + identity/units t-62 → t-50 net/watermark
t-58 + t-63 + t-41 contracts → t-69 (durable attempts / placement safety)
t-63 + decimal quantities t-58 + outcome t-69 + watermark t-50 → t-59 store/accounting
t-63 + t-50 + t-59 + полный evaluator t-62 → t-36 active admission

t-63 + safe retry t-69 → t-48 обязательное закрытие
t-41 + t-48 → интеграционная проверка recovery / отсутствие цен → overdue close
t-50 + t-58 → t-51 protections

t-63 → t-61 → t-57 → t-55
t-63 + t-61 → новая account identity и остановка исчезнувшей старой (ручной stop/check/start по D4)
t-63 → t-56
t-53 + t-50 → t-52 lifecycle
t-71 ⇢ t-65 (безопасная shared-DB верификация store integration tests)
```

Стрелки описывают необходимые результаты, а не запрещают раннюю разработку независимых этапов.
Store/lock основу t-59 можно принять до watermark; привязка accounting к покрытию выполняется после
net-этапа t-50. T-36 потребляет готовый t-59 и не является его реализационной предпосылкой.
Решение t-36 и запись t-59 выполняются в одной транзакции без отпускания account lock.

Ближайший порядок: T-58 decimal quantities и account scope t-63 завершены; проектирование t-41 продолжается.
T-69 обеспечивает безопасное размещение, t-48 — обязательное закрытие. Ранний catch-up t-50
готовится вместе с transport-контрактом t-41 и не ждёт t-63/net-сверки. Контракт единиц t-62 и
готовый decimal/account scope открывают net-этап t-50, затем t-59 и итоговый admission t-36.
Полный t-36 включается только после готовности t-58/t-63/t-50/t-59/t-62.

Полная t-41 не блокирует wall-clock guard t-48 при доступном orders API и выполненных order/placement
guards. Transport probe не открывает risk gate. T-49 отдельной веткой не исполняется.
T-51 пока сохраняется самостоятельной задачей; её обсуждавшееся поглощение здесь не выполнялось.

## Не выполнять как самостоятельные задачи

| Путь | Статус | Причина |
|---|---|---|
| `spec/t-38. active-risk-manager/` | SUPERSEDED | `proposal.md` пуст. Решение active sizing/CheckAndReserve — t-36; reservation store/accounting — t-59; account identity — t-63. |
| [price-provider-improvement](t-xx.%20price-provider-improvement/proposal.md) | SUPERSEDED | Scope поглощён t-41, включая managed transport бывшей t-49. После принятия t-41 каталог можно архивировать как исторический draft. |
| [t-49 — единое владение reconnect](backlog/t-49.%20finam-grpc-reconnect-ownership/proposal.md) | SUPERSEDED | Полностью поглощена t-41: ADR, managed stream/terminal outcome, lifecycle, retry/auth coordination, stability и migration всех streams. Исторический proposal и карта переноса сохранены; отдельного plan/реализации нет. |
| `spec/t-40. risk-management/` | SUPERSEDED / EMPTY | Каталог не содержит постановки. Risk scope закреплён за t-36/t-59/t-62; account identity — t-63. |
| [архитектурный анализ](t-xx1.%20archtecture-analyze/analyze-v1.md) | DONE / REFERENCE | Аналитический артефакт, не исполняемая задача. Актуальные риски сведены в `ARCHTECTURE_REVIEW.md` и этот реестр. |

## Выполненные задачи и закрытые пункты прежнего backlog

| Задача / прежний пункт | Статус | Что закрыто | Что осталось отдельно |
|---|---|---|---|
| [t-67 — корректность метрик отчётов ТС](t-67.%20report-metrics-correctness/final-verification.md) | DONE | Канонический расчёт и provenance метрик, атомарная публикация, nullable API/store контракт, CSV/UI единицы и shared fixture от publisher до frontend; все 50 AC отображены на evidence, COR-002/FIX-010 закрыты. | Race-вариант нового cross-surface fixture теста отдельно не запускался; прежнее publisher/API/store race evidence сохранено в status. |
| [t-25 — multi-symbol price provider](archive/t-25.%20multi-symbol-price-provider/final-verification.md) | DONE | Per-symbol streams, routing через конкретный stream, reconnect и изоляция символов; старый пункт t-24 о cross-delivery закрыт в принятой модели `symbol=TICKER@MIC`. | Полная canonical instrument identity для persistence/metrics остаётся P2 совместно с t-62. |
| [t-26 — robot metrics](archive/t-26.%20robot-metrics/final-verification.md) | DONE | `HealthRegistry`, `/healthz`, `/readyz`, per-robot health, panic metrics, robot/account labels и dashboards. | TradingGate как синхронный запрет open относится к t-36/t-50, а не readiness. |
| [t-28 — instance lease](archive/t-28.%20instance-lease/final-verification.md) | DONE | Lease/takeover и stuck-sweep истёкших runs. Старый пункт t-24 о perpetual running-run закрыт. | В архивной верификации не выполнялись DB/goose integration tests без `TEST_DATABASE_URL`; это ограничение проверки, не новая feature-задача. |
| [t-34 — trade stream и метрики](archive/t-34.%20trade-stream-metrics/status.md) | DONE | Trade stream, `finam_trades`, известная attribution, decimal trades, VWAP, gross PnL, slippage, live/recovery. | External/unresolved trades и комиссии — t-53; net reconciliation — t-50. |
| [t-35 — account streaming](archive/t-35.%20account-streaming/final-verification.md) | DONE | Нормализованный `AccountState`, reducer, snapshots/events, equity/cash/portfolio/broker positions. | Typed freshness/version read contract и net comparison — t-50; второй broker-position reader не нужен. |
| [t-37 — bounded startup retries](archive/t-37.%20robot-startup-retries/status.md) | DONE | Единый bounded budget, backoff, stable TTL, last error и метрики. | Persistent desired/observed и manual operations — t-57/t-55; общие stream failures — t-41 (включая поглощённую t-49). |
| [t-39 — position/capital dashboards](archive/t-39.%20position-capital-dashboards/status.md) | DONE | Account-first metrics, position/capital dashboards, freshness и Prometheus persistence. | Test race и future multi-account/board вопросы зарегистрированы выше. |
| [t-42 — stream/closing/reconcile fixes](archive/t-42.%20bugfix-stream-closing-reconcile/final-verification.md) | DONE | Dual broker IDs, восстановление сегмента по валидной метке, снижение reconcile spam. | Не заменяет account-level t-50 и placement outcome t-69. |
| [t-43 — closing fixes](archive/t-43.%20bugfix-fix-closing/final-verification.md) | DONE | Исправлены переходы close/recovery и восстановление по локальным order facts. | Реализованный retry после ошибки placement небезопасен при потерянном ответе; системное исправление — P0 t-69. |
| [t-71 — изоляция store-интеграционных тестов](archive/t-71.%20store-integration-test-isolation/task.md) | DONE | Адресные fixtures и cleanup для shared `*_test` БД, устойчивые assertions, unit seams и opt-in process/barrier/sentinel harness; short-task-flow завершён. | Полный runtime suite имеет известные FAIL по execution-label contract, immutable identity refusal и position-transition expectations; они зафиксированы в task.md и не заявляются как PASS. |
| [t-70 — снижение шума повторных WARN](t-70.%20position-recovery-log-noise/final-verification.md) | DONE | Дедупликация по эпизоду, точный fill, сохранение ошибок recovery и торгового поведения; COR-001 закрыт. | T70-R2: политика периодических напоминаний отложена. |
