# Повторный анализ и безопасная редакция proposal t-36: aggregate-risk-limits

> Исторический анализ до декомпозиции от 2026-09-30. Канонические границы и принятые policy решения
> находятся в [актуальном proposal t-36](proposal.md). Account identity/scoping перенесены в
> [t-63](../t-63.%20account-identity-scoping/proposal.md); read/freshness — t-50; decimal fill path —
> ранний этап t-58; store/lock/accounting reservations — t-59; instrument evaluation — t-62.
> Сохранённые ниже прежние рекомендации и статусы открытых решений не являются текущим планом исполнения.

## Требует вмешательства владельца

Ниже перечислены только решения, которые нельзя корректно вывести из исходного кода: они задают
бизнес-семантику или materially меняют эксплуатационную архитектуру. Для каждого пункта приведён
рекомендуемый вариант. До фиксации этих решений задачу нельзя переводить в requirements/plan.

### U-1. Где должна действовать гарантия лимита

Нужно выбрать периметр:

1. **Один процесс:** гарантировать лимит только между роботами одного `trading_robot` runtime и закрепить
   deployment-инвариант «на брокерский account одновременно работает ровно один процесс».
2. **Весь брокерский account:** гарантировать лимит между разными процессами через account-level lease
   или транзакционные reservations в PostgreSQL.

**Рекомендую:** вариант 2, транзакционные reservations в PostgreSQL. Формулировка proposal «лимиты всего
счёта» и критерий приёмки иначе не выполняются. Текущие leases защищают только конкретный `robotID`, а не
account.

### U-2. Что именно считается экспозицией

Нужно утвердить формулы и единицы для первой версии:

- gross или signed-net по `(account, symbol)`;
- gross или signed-net между роботами с противоположными позициями;
- номинал позиции либо broker margin;
- источник стоимости нового фьючерсного контракта;
- валюта лимита и правила FX-конвертации;
- какие поля MC/FORTS являются лимитирующими;
- допустимый запас на slippage.

**Рекомендую для v1:** ограничить scope инструментами текущего live-робота (фьючерсы), контролировать
одновременно:

- абсолютную robot-attributed gross-экспозицию;
- broker net по символу как отдельный reconciliation-инвариант;
- занятый/прогнозный margin счёта;
- leverage относительно свежего equity.

Net нельзя использовать вместо gross: встречные позиции двух роботов способны обнулить broker net,
сохранив существенный риск и комиссии.

### U-3. Политика при частично доступном лимите

Нужно выбрать поведение, если исходный размер позиции не помещается в остаток лимита:

1. отклонить весь open;
2. уменьшить размер до допустимого с округлением по quantity step.

**Рекомендую для v1:** полный отказ с типизированной причиной. Это соответствует текущему proposal
«попытка ... отклоняется», проще для аудита и не меняет торговую модель стратегии неявным уменьшением
позиции.

### U-4. Источник и значения конфигурации лимитов

Нужно определить владельца конфигурации, единицы и реальные значения:

- account-wide лимиты;
- symbol override;
- robot-symbol override;
- допустимый leverage/margin utilization;
- freshness timeout;
- precedence правил;
- обязательность правил и поведение при их отсутствии;
- возможность изменения без рестарта.

**Рекомендую:** отдельная versioned account-risk policy, не `robots.config`. `robots.config` является
стратегической конфигурацией одного робота и не может быть каноном общей политики счёта.

### U-5. Соотношение t-33 и t-36 и порядок исполнения

`spec/backlog/t-33. active-risk-manager/proposal.md` пуст, а t-36 уже включает sizing, капитал и
агрегатный admission control.

Нужно выбрать:

1. t-33 — sizing/policy, t-36 зависит от неё и реализует coordinator/reservations;
2. t-33 помечается superseded, весь активный риск-контур реализуется в t-36.

**Рекомендую:** вариант 2. Архитектурное ревью рассматривает sizing, freshness, reservations и
агрегатные лимиты как один P1 risk-контур. Перед ним должны быть закрыты либо явно включены в scope:

- P0 `placement_unknown` и запрет слепого retry после неопределённого исхода;
- read-only net-position reconciliation и trading gate по несведённому символу.

---

## Итог анализа

Бизнес-цель proposal правильная: несколько роботов одного счёта действительно могут независимо пройти
локальные гейты и одновременно увеличить общий риск. Но текущая реализационная гипотеза неверна:
расширение `SizeRequest` и суммирование позиций по snapshot не обеспечивают лимит.

После самостоятельных уточнений задача формулируется не как «добавить агрегатную математику в
`ComputePositionSize`», а как:

> Добавить account-wide admission control для новых robot-open: на свежем и сведённом состоянии счёта
> атомарно проверить policy, зарезервировать риск до внешнего side effect, сопровождать reservation до
> broker fact и восстанавливать её после рестарта. Защитные close не блокировать risk-лимитами.

Сложность: **средне-высокая**, с архитектурным решением и персистентным состоянием при выборе
account-wide гарантии.

## Что исправлено самостоятельно

### F-1. Исправлена инвентаризация существующего choke point

Фактически уже существует только единая логическая точка sizing для открытий live-робота:

```text
StrategySignal(open)
  → bookSegment.onOpenSignal
  → RiskManager.ComputePositionSize
  → draft/opening
  → Executor.Place
```

При этом `RiskManager` не видит `PositionBook`. Контракт `SizeRequest` содержит только `RobotID`,
`Symbol`, `Side`, `Price`, `PriceStep`, а текущий вызов заполняет только первые три поля:

- `internal/trading_robot/risk_management/risk.go:15-34`;
- `internal/trading_robot/position/book.go:520-528`.

У risk-layer нет ссылки на книгу, account snapshot, store позиций или account identifier. Комментарии
кода/skill о том, что он «видит весь портфель», устарели.

Исправленная формулировка для proposal:

> Все открытия live-роботов проходят через один логический вызов sizing, но согласованный account-wide
> risk-state, атомарное резервирование и доступ risk-layer к книге пока отсутствуют.

### F-2. Исправлена семантика критерия приёмки

Отсечка новых сигналов не может гарантировать, что экспозиция **никогда** не превысит лимит: после
admission могут измениться цена, equity, margin, broker fill price или внешняя позиция.

Критерий разделён на два свойства:

1. **Admission guarantee:** новый robot-open не принимается, если projected risk после атомарного
   reservation превышает настроенный лимит.
2. **Runtime detection:** фактическое превышение или расхождение с брокером обнаруживается, отражается
   метрикой/readiness и блокирует последующие открытия до сходимости.

Защитные close проходят независимо от исчерпания лимита. Они могут блокироваться только отдельным
safety-инвариантом, если достоверно неизвестно, какую позицию закрывать.

### F-3. Устранена гонка параллельных открытий на уровне решения

Текущие `bookSegment` имеют разные `segMu`, поэтому два робота одного счёта могут параллельно вызвать
риск-проверку. Передача готового snapshot через `SizeRequest` не даёт сериализации.

Целевая операция:

```text
RiskCoordinator.EvaluateAndReserve(request)
  → atomically:
      read policy + current reservations
      validate account freshness/reconciliation
      calculate projected limits
      create reservation OR return typed rejection
```

Ключ сериализации — минимум `(accountID, symbol)`, а account-wide капитал/margin должен защищаться тем же
транзакционным контуром. При варианте U-1.2 операция выполняется в PostgreSQL с блокировкой/оптимистичной
версией account-risk row; process-local mutex недостаточен.

### F-4. Sizing отделён от admission control

`ComputePositionSize() (decimal.Decimal, error)` не умеет выразить reservation и типизированную
бизнес-причину. Предлагаемая граница:

```go
type RiskRequest struct {
    AccountID string
    RobotID   string
    Symbol    string
    Side      v1.Side
    Price     decimal.Decimal
    PriceStep decimal.Decimal
}

type RiskDecision struct {
    Accepted      bool
    Size          decimal.Decimal
    ReservationID string
    Reason        RejectionReason
}

type RiskCoordinator interface {
    EvaluateAndReserve(ctx context.Context, req RiskRequest) (RiskDecision, error)
}
```

Чистую sizing-policy можно оставить внутренней зависимостью coordinator. Интерфейс стратегии и
`Engine` менять не требуется.

Техническая ошибка coordinator — fail-closed для open с отдельной причиной `risk_unavailable`, а не
молчаливое объединение с обычным исчерпанием лимита.

### F-5. Определены источники risk-state

Один источник истины недостаточен. `RiskSnapshot` должен объединять:

1. **Broker account state:** equity, cash, MC/FORTS margin и broker-net positions.
2. **Robot-attributed ledger:** позиции/ордера по `robotID`, включая фактические fills.
3. **Active reservations:** ещё не отражённый брокером projected risk.

Назначение уровней:

| Проверка | Источник |
|---|---|
| `(robotID, symbol)` gross | robot ledger + reservations |
| `(account, symbol)` broker net | `AccountState.Positions` + reservations + reconciliation status |
| account margin/leverage | свежий `AccountState` + reservations |
| recovery незавершённых открытий | persisted position/order state + reservations + targeted broker query |

Broker net не заменяет robot-attributed gross, а локальная книга не доказывает полноту broker account.

### F-6. Добавлен runtime `AccountStateProvider` и корректная freshness-семантика

T-35 создала `AccountState`, reducer и persisted snapshot, но публичного thread-safe read-model нет.
`AccountReducer.lastState` приватен. Кроме того, идентичный кадр не обновляет `lastState`, а изменение
только `CurrentPrice` намеренно игнорируется detector'ом.

Следовательно, `account_snapshots.calculated_at` нельзя считать временем последнего живого кадра.
Нужен отдельный runtime provider:

```go
type AccountRiskState struct {
    State          *account_stream.AccountState
    LastObservedAt time.Time // любой принятый валидный broker frame
    LastAppliedAt  time.Time // кадр применён к runtime read-model
    StreamHealthy  bool
}

type AccountStateProvider interface {
    Snapshot(accountID string) (AccountRiskState, bool)
}
```

`lastObservedAt` обновляется и для dedup-кадров. Persisted `calculated_at` остаётся временем изменения
состояния и не подменяет heartbeat/freshness.

Правило open:

```text
нет snapshot
OR !StreamHealthy
OR now-LastObservedAt > maxAge
OR !NetPositionReconciled(symbol)
    → reject open
```

Close по этому risk-гейту не отклоняется.

### F-7. Определён lifecycle reservation

Reservation создаётся до draft/размещения и сохраняется до доказанного broker outcome.

| Состояние торгового пути | Учёт риска |
|---|---|
| decision accepted, draft ещё нет | полный reservation |
| `draft`/`opening`, заявка ещё не подтверждена | полный reservation |
| order accepted, fill=0 | полный reservation |
| partial fill | actual filled exposure + reservation на незаполненный остаток |
| full open fill | reservation закрыт, риск учитывается как actual position |
| broker rejected/canceled с доказанным terminal outcome | reservation освобождён |
| placement outcome unknown | reservation удерживается, новые open блокируются/учитывают его |
| `closing` или close pending | исходная экспозиция сохраняется до подтверждённого close fill |
| partial close | риск уменьшается только на подтверждённый закрытый объём |
| full close fill | фактическая экспозиция освобождена |

Освобождение reservation по клиентскому timeout запрещено: брокер мог принять заявку.

После рестарта reservation восстанавливается из персистентного состояния. Для `opening`/unknown
сначала выполняется targeted broker reconciliation; отсутствие строки в одном snapshot ещё не считается
доказательством отсутствия заявки без заданной recovery-policy.

### F-8. Добавлен общий TradingGate

Readiness сама по себе не останавливает уже работающий `Engine`. Поэтому для open вычисляется явный gate:

```text
TradingGate(open) =
    account_state_fresh
    AND orders_reconciled
    AND trades_reconciled
    AND net_position_reconciled(symbol)
    AND risk_policy_valid
    AND no_unresolved_placement_conflict(symbol)
```

Деградация gate:

- меняет readiness;
- запрещает новые open;
- не останавливает получение broker facts/recovery;
- не запрещает защитные close только из-за capital/risk-limit degradation.

Текущий `reconciled` не переиспользуется как универсальный флаг: он доказывает только order-level
сходимость и имеет слишком узкую семантику.

### F-9. Добавлены типизированные причины и наблюдаемость

Текущий путь объединяет ошибку `ComputePositionSize` и `size <= 0` в `risk_size_rejected`. Для
эксплуатации нужны как минимум:

```text
account_exposure_limit
symbol_exposure_limit
robot_symbol_limit
capital_limit
leverage_limit
stale_account_state
net_position_not_reconciled
risk_policy_invalid
risk_reservation_conflict
placement_unknown
risk_unavailable
```

Существующую `trading_signal_rejected_total{robot,symbol,reason}` можно сохранить, передавая точный
reason. Дополнительно нужны bounded-cardinality метрики:

- risk utilization по account/symbol/policy;
- active reserved risk;
- limit violations;
- account-state age;
- reconciliation state/age;
- число unresolved placement outcomes.

Лог отказа должен быть структурированным и содержать `account`, `robot_id`, `symbol`, policy/limit,
current, requested, projected, reservation ID и reason. Нормальный бизнес-отказ — Warn или согласованный
Info, ошибка инфраструктуры — Error.

### F-10. Исправлены зависимости и оценка сложности

Прямые зависимости:

- t-34: fills, partial fills, order/trade attribution и фактический остаток позиции;
- t-35: equity, cash, broker positions и margin-поля;
- `placement_unknown`: безопасный lifecycle reservation при неопределённом результате RPC;
- net-position reconciliation: доказательство согласованности local ledger и broker net;
- решение U-1: process-wide либо account-wide сериализация.

Поэтому исходная оценка «низко-средняя» заменена на «средне-высокая».

## Исправленная целевая схема

```text
StrategySignal(open)
    │
    ▼
bookSegment: локальные per-robot гейты
    │
    ▼
TradingGate: freshness + reconciliation + unresolved outcomes
    │
    ▼
RiskCoordinator.EvaluateAndReserve
    ├── AccountStateProvider
    ├── robot-attributed ledger
    ├── active reservations
    └── RiskPolicy
    │
    ├── rejected → typed metric/log, заявки и draft нет
    │
    ▼
draft → opening → Executor.Place → order/trade facts
    │                              │
    └──────── reservation lifecycle┘
                  │
                  ▼
       commit / adjust / retain / release
```

`PositionBook` может остаться фасадом и владельцем позиционной синхронизации, но account-wide policy и
reservation не следует добавлять как ещё одну неявную map внутрь его per-robot сегментов.

## Исправленные критерии приёмки для будущих requirements

### AC-RISK-1. Атомарность

Два робота одного account одновременно запрашивают открытия, сумма которых превышает лимит. После
параллельного `EvaluateAndReserve` сумма принятых reservations и фактической экспозиции не превышает
лимит; лишний запрос получает типизированный reject.

### AC-RISK-2. Нет side effect при reject

При отказе риска не создаётся draft, не вызывается Executor и не размещается broker order. Метрика и лог
содержат точную причину.

### AC-RISK-3. Freshness fail-closed

При отсутствующем, unhealthy или stale account state новый open отклоняется. Close существующей позиции
не отклоняется только по этой причине.

### AC-RISK-4. Reconciliation gate

При расхождении local aggregate и broker net новые open по несведённому символу запрещены до
восстановления сходимости. Расхождение отражено в readiness и метриках.

### AC-RISK-5. Partial fill

После partial fill занятый риск равен фактической исполненной части плюс reservation незаполненного
остатка. Повторное broker event не удваивает ни actual, ни reservation.

### AC-RISK-6. Неопределённый исход размещения

Timeout/EOF после вызова Place не освобождает reservation и не разрешает немедленный повтор. Сначала
выполняется targeted query/recovery; повтор допустим только после доказанного отсутствия заявки.

### AC-RISK-7. Close не освобождает риск преждевременно

Close pending/`closing` продолжает занимать риск до подтверждённого fill. Partial close уменьшает риск
только на исполненный объём.

### AC-RISK-8. Restart recovery

После рестарта active reservations/неопределённые открытия восстанавливаются до допуска новых open.
Перезапуск не создаёт окно, в котором тот же лимит можно занять повторно.

### AC-RISK-9. Межпроцессная гарантия

Если выбран U-1.2, два процесса одного account не могут независимо зарезервировать один остаток лимита.
Тест выполняет конкурентные транзакции через общий PostgreSQL.

### AC-RISK-10. Runtime violation

Если лимит нарушился без нового сигнала из-за движения equity/market state или внешней сделки, система
обнаруживает нарушение, блокирует новые open, сохраняет возможность защитного close и публикует
метрику/лог причины.

### AC-RISK-11. Детерминированность

Одинаковые `RiskSnapshot`, policy и request дают одинаковый business decision. Конкурентность влияет
только на то, какая транзакция первой получила reservation, но не позволяет превысить лимит.

## Обязательная тестовая матрица

| Сценарий | Ожидаемое поведение |
|---|---|
| два робота, один символ, общий остаток меньше суммы запросов | один accept, один typed reject |
| два робота, разные символы, исчерпан account capital | account-level reject |
| противоположные стороны по одному символу | проверяются отдельно утверждённые gross и net policy |
| stale snapshot при зелёном процессе | open reject, close allowed |
| stream recovered, но net ещё не reconciled | open остаётся закрыт |
| partial open fill | actual + остаток reservation без двойного счёта |
| canceled/rejected order | reservation освобождается по terminal broker fact |
| placement timeout | reservation удерживается, retry запрещён до query |
| process restart с `opening` | reservation восстановлен до допуска сигналов |
| два runtime одного account | общий лимит не превышен |
| equity снизился после открытия | violation виден, новые open запрещены |
| manual/external broker trade | net mismatch виден, новые open по символу запрещены |

## Расхождение в ARCHTECTURE_REVIEW.md

`ARCHTECTURE_REVIEW.md:51` утверждает, что переходы `opening/closing` персистятся до внешнего side
effect. Для текущего кода это верно только для `opening`:

- open: `draft → opening` выполняется до `Executor.Place`;
- close: позиция остаётся `open` во время размещения и переходит `open → closing` только после успешного
  результата Place (`book.go:685-688`, `book.go:782-834`).

Это не меняет risk-правило: исходная экспозиция учитывается полностью до подтверждённого close fill.

## Вердикт

Технические неоднозначности proposal, которые можно разрешить по коду и архитектурному ревью,
исправлены выше. Остались пять решений U-1—U-5, требующих подтверждения владельца. После их фиксации
можно обновлять сам `proposal.md`, затем формировать requirements и проверяемый plan.
