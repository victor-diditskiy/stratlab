# Proposal — t-24 multi-robot: Вариант C (супервизор/контроллер жизненного цикла)

> Обзор всех рассмотренных вариантов архитектуры и обоснование выбора C — в
> [spec/t-24. multi-robot/architecture-proposal.md](architecture-proposal.md) (актуализирован).

Документ описывает **целевую архитектуру** запуска нескольких торговых роботов в одном рантайме
через **супервизор/контроллер жизненного цикла (Вариант C)**, а также все изменения кода, необходимые
для её достижения. Текущее состояние (что уже реализовано) и целевую архитектуру (что добавить) см.
в разделе «Что есть vs что добавить».

---

## 1. Контекст и цель

Запустить N торговых роботов в одном процессе на общей инфраструктуре, где жизненным циклом каждого
робота управляет **супервизор**: он реконсилирует **желаемое состояние** (из таблицы роботов) с
**фактически запущенными** роботами и **динамически их запускает/останавливает без рестарта процесса**.

Ключевая идея Варианта C — не статический список конфигов при старте, а **контроллер**, который по
изменению состояния в реестре (`robots`) сам поднимает/гасит робота. Это даёт управление из
backoffice/web и персистентное состояние, переживающее рестарт.

### Уже реализовано (фундамент)

- **Общий слой торгового пути (T-23):** единый `position.PositionBook` + per-робот
  `position.RobotPositionFacade` + общий `executor.Executor` + общий `events.AsyncBus`
  (per-робот воркер, `RegisterRobot`/`UnregisterRobot`, `Close(ctx,timeout)` — глобальный drain).
- **Мультисимвольный ценовой провайдер (t-25):** `provider.RealtimePriceCandleProvider` — per-symbol
  `symbolStream`, `Run(ctx, symbol, timeframe, onLost)`, `Subscribe/Unsubscribe(sub, symbol)`,
  `Stop(symbols...)`, роутинг `dispatchBar` по своему символу + защита `candle.Ticker`, per-symbol
  reconnect и per-symbol эскалация `onLost`. **Главный технический блокер снят.**
- **Сервисы реестра (T-20):** `RobotService` (EnsureRunning/List/MarkError/MarkStopped), `RunManager`
  (StartRun/Finish/MarkRunning).

### Чего ещё нет (дефицит для цели)

- Per-робот компоновщик **`Runner`** не выделен: сборка одного робота по-прежнему в
  `cmd/trading_robot/main.go` (hardcode).
- **Супервизора нет**: ни цикла реконсиляции, ни реестра активных роботов, ни динамического
  старта/останова.
- `engine.New` возвращает приватный `*engine`; `SendPrice` не входит в интерфейс `engine.Engine`.
- **Shared-symbol не реализован:** ценовой стрим — один на символ, но без refcount владельцев
  (`Run` на уже идущий символ = ошибка), без `Release` и без рассылки `onLost` всем владельцам — нужно
  для N роботов на один символ (R1.15).
- Единый журнал частично: лейблы `robot_id` есть, но файл именуется по роботу, нет постоянного
  `symbol`-лейбла и процессного конфига логгера.

---

## 2. Источник истины и термины

| Термин | Значение |
|---|---|
| **Желаемое состояние** | Таблица `robots`: робот со `Status=running` должен быть запущен в этом процессе; `stopped`/`error` — остановлен; `terminated` — процессный стоп, при перезапуске рантайма восстанавливается в `running`. Конфиг хранится в `robots.config` (JSONB, `ParseConfigJSON`). |
| **Реестр активных** | Сопоставление `robotID ↦ *Runner`, созданных этим супервизором в текущем процессе. |
| **Active Runner** | Запущенный и подписанный на цены Runner. |

Управление роботом (старт/стоп/перезапуск **без рестарта процесса**) сводится к изменению `Status`/
`config` в `robots`; супервизор подхватывает это на очередной реконсиляции.

---

## 3. Целевая архитектура

```mermaid
classDiagram
    direction TB

    class Bootstrap {
        +BuildContainer()
        +Run()
    }

    class Supervisor {
        -registry : map~robotID, *Runner~
        +Run(ctx)
        -reconcile()
        -startRobot(robot)
        -stopRobot(robotID)
    }

    class Runner {
        -robot : *store.Robot
        -runID : string
        -facade : *RobotPositionFacade
        -eng : engine.Engine
        -errCh : <-chan error
        +Start(ctx) error
        +Stop(reason, err)
        +SubscribePrices(ctx, symbol, onLost)
        +RobotID() Symbol() RunID()
    }

    class Strategy
    class Engine

    %% --- общий слой: независимые ресурсы процесса (владеет Bootstrap) ---
    class PositionBook {
        -segments : map~robotID, bookSegment~
    }
    class bookSegment
    class AsyncBus {
        +RegisterRobot(robotID, h, onFatal)
        +UnregisterRobot(robotID)
        +Publish(ev)
        +Close(ctx, timeout)
    }
    class Executor {
        +Place(ctx, req)
    }
    class RealtimePriceCandleProvider
    class RobotService
    class RunManager
    class RobotPositionFacade {
        +Start()
        +Stop()
        +SetRunID()
        +GetPosition(symbol)
        +SetFatalHandler(fn)
    }

    %% Bootstrap владеет общим слоем (композиция)
    Bootstrap *-- PositionBook : владеет
    Bootstrap *-- AsyncBus : владеет
    Bootstrap *-- Executor : владеет
    Bootstrap *-- RealtimePriceCandleProvider : владеет
    Bootstrap *-- RobotService : владеет
    Bootstrap *-- RunManager : владеет

    %% сегменты — состояние книги робота; переживают рестарт
    PositionBook *-- bookSegment : сегменты (по robotID)

    Bootstrap --> Supervisor : создаёт и запускает
    Supervisor o-- Runner : реестр активных, владеет

    %% супервизор управляет ЖЦ robot/run через сервисы реестра
    Supervisor ..> RobotService : ЖЦ robot (EnsureRunning/MarkStopped/MarkError)
    Supervisor ..> RunManager : ЖЦ run (StartRun/MarkRunning/Finish)

    %% Runner владеет per-робот движком и стратегией
    Runner o-- Engine : владеет (движок)
    Runner o-- Strategy : владеет (стратегия)

    %% Runner управляет ЖЦ фасада (создаёт/Start/Stop)
    Runner ..> RobotPositionFacade : управляет ЖЦ

    %% фасад — per-робот связка: держит сегмент книги,
    %% регистрирует СВОЙ воркер в AsyncBus, зовёт Executor inline
    RobotPositionFacade --> bookSegment : сегмент (состояние в книге)
    RobotPositionFacade ..> AsyncBus : воркер (Register/Unregister)
    RobotPositionFacade ..> Executor : Place (inline)
    RobotPositionFacade ..> PositionBook : GetPosition

    %% поток: стратегия публикует → AsyncBus → воркер-фасад
    Strategy ..> AsyncBus : публикует StrategySignal
    AsyncBus ..> RobotPositionFacade : доставка → onStrategySignal
    Engine ..> Strategy : HandleCandle
    Engine ..> RobotPositionFacade : GetPosition + SetFatalHandler
    Engine ..> RealtimePriceCandleProvider : подписка (SendPrice)
```

**Поток обработки одной свечи (per-робот)** — как решение робота превращается в заявку:

```mermaid
sequenceDiagram
    autonumber
    participant P as RealtimeProvider (общий)
    participant E as Engine (per-робот)
    participant S as Strategy (per-робот)
    participant B as AsyncBus (общий)
    participant F as RobotPositionFacade (per-робот)
    participant K as bookSegment (в PositionBook)
    participant X as Executor (общий)

    P->>E: SendPrice(candle)
    E->>E: цикл решения (dedupe/грелка/IsLastDay)
    E->>S: HandleCandle(...)
    S->>B: Publish(StrategySignal{robotID, ...})
    B->>B: роут по robotID → очередь/воркер
    B->>F: onStrategySignal(sig)
    F->>K: HandleStrategySignal(sig)
    K-->>F: ExecutionRequest + outcome
    F->>X: Place(req) — inline
    X-->>F: ExecutionResult
    F->>K: HandleExecutionResult(res)
    K-->>F: переход подтверждён (persist)
```

### 3.1 Общий (процессный) слой — независимые ресурсы, строятся один раз

`PositionBook`, `AsyncBus`, `Executor`, провайдер цен, сервисы реестра, логгер — это **общие
независимые ресурсы процесса**, а не чьи-то внутренности. Они создаются в `Bootstrap` из DI **один раз**
и живут весь срок жизни процесса. Runner их **не владеет** — он получает **ссылки** на них (зависимости)
и держит с ними связь:

- `PositionBook`, `Executor`, `AsyncBus` — общий конвейер по `robotID` (T-23);
- `RealtimePriceCandleProvider` — мультисимвольный ценовой транспорт (t-25);
- `LatestCandlesProvider`, `SecuritiesStore`, `AssetService` — зависимости движков;
- `RobotService`, `RunManager` — сервисы реестра/запусков;
- общий `logger` (единый файл процесса) и общий `TradingRecorder` (метрики, robotID — лейбл).

### 3.2 `Runner` — per-робот компоновщик (`internal/trading_robot/supervisor/`, файл `runner.go`)

> Уточнение (фаза 6, task-6.4): фактически Runner реализован в `internal/trading_robot/supervisor/runner.go`
> рядом с supervisor.go, а не в отдельном пакете `runner/`, как предполагалось изначально.

`Runner` — компоновщик ОДНОГО робота. Он **владеет только своими per-робот сущностями**, а к общему
слою лишь **ссылается** (depends on):

```go
type Runner struct {
    rc       *RobotConfig
    robot    *store.Robot            // EnsureRunning
    runID    string                  // RunManager.StartRun
    facade   *position.RobotPositionFacade // per-робот связка: сегмент книги + воркер AsyncBus
    eng      engine.Engine           // интерфейс (Run + SendPrice)
    errCh    <-chan error
    logger   *zap.Logger
    symbol   string
}
```

**Фасад:** `RobotPositionFacade` — per-робот связка, которую Runner создаёт при старте
(`NewRobotPositionFacade(book, bus, exec, robotID, accountID)`). Фасад **не владеет** ни книгой, ни
шиной, ни исполнителем — он держит **ссылку на сегмент книги** (`bookSegment`, состояние в `PositionBook`)
и **регистрирует свой воркер** в `AsyncBus`: `facade.Start()` = `bus.RegisterRobot(robotID, facade.onStrategySignal, onFatal)`;
`facade.Stop()` = `bus.UnregisterRobot(robotID)`. Воркер зовёт общий `Executor.Place` inline
и применяет результат обратно в сегмент.

**Старт — `Start(ctx, robot, runID)`.** Регистрацию робота и запуск run уже выполнил **супервизор**
(через `RobotService.EnsureRunning` и `RunManager.StartRun/MarkRunning`) и передал в Runner готовые
`robot` + `runID`. Runner лишь **собирает** робота вокруг общего слоя:
`создать фасад (SetRunID/SetExchange на сегменте) → Restore → стратегия (фабрика) → engine.New →
facade.Start (= RegisterRobot) → engine.Run(errCh)`.

**Per-робот контекст (изоляция и снятие ценового стрима).** Runner владеет **дочерним** `childCtx,cancel`
(от глобального ctx супервизора). **Один и тот же** `ctx` передаётся в `engine.Run(ctx, symbol)` и в
`provider.Run(ctx, symbol, timeframe, onLost)`. По отмене `childCtx` провайдер отпускает владение ЭТОГО
робота над стримом символа (`releaseOwner`, AC-EDGE.10/13) а `Runner.Stop` вызывает `cancel()` → штатно
завершается движок и снимается владение своего символа. **Shared-symbol (R1.15):** несколько роботов на
один символ делят ОДИН ценовой стрим — `provider.Run` присоединяет владельца (refcount), реальный
teardown стрима — только на последнем владельце; отмена ctx одного робота не гасит поток соседей.
Рестарт робота создаёт **новый** контекст для того же symbol (владение — по ctx/Release). Стоп одного
робота не затрагивает соседей (общий процессный ctx не отменяется).

**Методы:**

- `Start(ctx) error` — последовательность старта; ошибка любого шага — фатальный сбой старта.
- `Errors() <-chan error` — канал ошибок движка.
- `SubscribePrices(ctx, symbol, onLost)` — `provider.Run(ctx, symbol, timeframe, onLost)` (shared-владелец)
  + `provider.Subscribe(eng, symbol)`; на ошибке `Subscribe` — `provider.Release(ctx, symbol)` (снятие
  ТОЛЬКО своего владения, без Stop общего стрима); `onLost` → остановить **своего** робота (изоляция).
- `Stop(reason, err)` — **локальный teardown**: `cancel()` своего ctx (движок + ценовой стрим), затем
  `facade.Stop()` (= `AsyncBus.UnregisterRobot`, воркер робота останавливается). Завершение run/статуса
  (`RunManager.Finish`, `MarkStopped`/`MarkError`) выполняет **супервизор** — Runner сервисами реестра не
  пользуется (см. §3.3).
- `RobotID()/Symbol()/RunID()` — атрибуты для супервизора.

**Изоляция:** падение/остановка одного Runner не трогает соседей.

### 3.3 `Supervisor` — контроллер жизненного цикла (`internal/trading_robot/supervisor/`)

Владеет реестром активных Runner и общим слоем; реализует цикл реконсиляции.

**Жизненным циклом `robot` и `run` управляет именно супервизор** — через `RobotService` (статус робота:
`EnsureRunning`/`MarkStopped`/`MarkError`) и `RunManager` (запуск: `StartRun`/`MarkRunning`/`Finish`).
Раннер этими сервисами НЕ пользуется — он получает от супервизора готовые `robot` и `runID`.

**Диаграмма: Supervisor и N Runners (control-plane / поток управления).** Супервизор — единственная
горутина цикла `Run(ctx)` (все обращения к реестру `active[]`/`pending`/`backoffs`/`errored` — в ней, без
гонок по построению). Он стартует/останавливает раннеров по желаемому состоянию и получает терминации
обратно через буферизованный `termCh` (наблюдатель `Done()` на каждoго активного раннера):

```mermaid
flowchart TB
    subgraph S["Supervisor — control-plane, ОДНА горутина Run(ctx)"]
        direction TB
        A["reconcile(ctx) по тику<br/>active[]: реестр активных раннеров<br/>старты / стопы / авто-рестарт по backoff"]
        T["termCh (буфер)<br/>доставка терминаций от раннеров"]
        G["gracefulShutdown(ctx) по ctx.Done()"]
        A --> T
        A --> G
    end

    subgraph Runners["N × Runner — per-робот, БЕЗ своей горутины"]
        direction TB
        R1["Runner#1 — движок/стратегия/фасад"]
        R2["Runner#… — движок/стратегия/фасад"]
    end

    subgraph St["Желаемое состояние и финализация (БД)"]
        RS["RobotService — ListRunning (желаемое)<br/>MarkStopped / MarkError"]
        RM["RunManager — StartRun / MarkRunning / Finish"]
    end

    A -- "startRobot / stopRobot / авто-рестарт" --> R1
    A -- "…" --> R2
    R1 -- "Done(): {robotID, symbol, runID, reason}" --> T
    R2 --> T
    S -- "ListRunning" --> RS
    S -- "StartRun / Finish" --> RM
    S -- "MarkStopped / MarkError" --> RS
```

**Диаграмма: как робот ПОДНИМАЕТСЯ изначально (кто управляет).** Желаемое состояние — из seed/БД;
единственный управляющий активных раннеров — Supervisor, но **ни одного робота в реестре ещё нет**,
поэтому первый старт происходит не по прямому вызову от Bootstrap, а **самовосстановлением на первой
реконсиляции**: `ListRunning` отдаёт `running`-роботов, супервизор видит их отсутствие в `active[]` и
вызывает `startRobot` (StartRun → NewRunner → Runner.Start → MarkRunning):

```mermaid
sequenceDiagram
    autonumber
    participant Boot as Bootstrap (main.go)
    participant Sup as Supervisor.Run(ctx) — цикл reconcile
    participant RS as RobotService (БД → желаемое)
    participant RM as RunManager (ЖЦ run)
    participant R as Runner (per-робот, создаётся супервизором)

    Note over Boot,RS: SEED (фаза 5, R4.18) — задаёт желаемое состояние
    Boot->>RS: EnsureRunning(rc) — find-or-create, Status=running
    RS-->>Boot: robot {id, symbol, status=running}
    Boot->>Sup: Supervisor.Run(ctx) — запуск цикла control-plane

    Note over Sup,RS: ЦИКЛ: реконсиляция по тику
    Sup->>RS: ListRunning() — читает желаемое состояние
    RS-->>Sup: [r1(running), r2(stopped), …]
    Note over Sup,R: reconcile: r1 желаем running, но НЕТ в активном реестре → startRobot
    Sup->>RM: StartRun(robotID, now)
    RM-->>Sup: runID
    Sup->>Sup: NewRunner(robot) — свежий Runner (фабрика)
    Sup->>R: Start(ctx, robot, runID) — упорядоченный контракт
    Note over R: Restore → facade.Start → engine.Run → provider.Run+Subscribe
    Sup->>RM: MarkRunning(runID)
    Sup->>Sup: active[r1]=runner + наблюдатель Done() → termCh
    Note over Sup: следующий тик — stable no-op (r1 уже активен)

    Note over Sup: у остановленного/ошибочного (r2) запуска нет → он НЕ поднимается
```

### Как супервизор отслеживает активность Runner

Статус в БД — НЕ источник «живости»: `robots.Status=running` выражает **желаемое состояние и
финализацию**, но не факт работы (после рестарта процесса записи `running` без активного Runner;
крашнувшийся робот ещё может быть помечен `running`). Активность супервизор ведёт по **двум
источникам**:

1. **Реестр активных (in-memory `map[robotID]*Runner`)** — авторитетный источник «что реально запущено
   в этом процессе». Его ведёт супервизор; с ним сравнивается желаемое состояние на реконсиляции.
   `running` в БД + отсутствие в реестре → требуется старт.
2. **Терминальные события (асинхронно, между тиками):** на каждый активный Runner супервизор вешает
   наблюдателя на `Done()` (`RobotTermination` с reason; уточнение фазы 6, task-6.4: фактически
   супервизор читает `Done()`, а не `Errors()` — `Errors()` остался как совместимая поверхность
   errCh движка); при закрытии `errCh` (краш / `onLost` / штатный стоп) наблюдатель
   немедленно шлёт супервизору событие «Runner#i завершился». Супервизор без ожидания следующего тика:
   убирает робота из реестра → классифицирует (краш vs штатный) → `RunManager.Finish` +
   `RobotService.MarkError/MarkStopped` → решает о рестарте (backoff по `robot_runs`).

Итого: **реконсиляция — по тику (реестр ↔ желанное из БД), реакция на завершение робота — событийная
(по закрытию `errCh`)**. Статус — маркер желаемого/финализации (отстаёт), живость — реестр + наблюдатели.

**Инварианты реконсиляции (изоляция, гонки-устойчивость):**
- **Рестарт строго последователен per-робот (stop→start).** Teardown старого робота полностью завершён
  (включая `cancel()` его ctx и `facade.Stop()`=`UnregisterRobot`, синхронно) **ДО** `provider.Run` нового
  для того же symbol. Иначе старый ctx-наблюдатель провайдера (`<-ctx.Done() → p.Stop(symbol)`,
  realtime_provider.go:196-199) снимет только что поднятый новый поток цен.
- **Наблюдатель (`r.observe` на `Done()`/errCh) навешивается немедленно после `engine.Run`** (до первого тика реконсиляции).
  Движок шлёт в небуферизованный `errCh` **блокирующе** (engine.go:319); при краше на старте
  (А-путь recover→crash) без читателя run-горутина зависнет на send.
- **`facade.Stop()` вызывается на ЛЮБОМ стопе робота** (штатном, краше, business-stop, graceful). Воркер
  AsyncBus живёт по глобальному `baseCtx` шины (а не по per-робот ctx) — останавливается только через
  `UnregisterRobot`; иначе останется зарегистрированным и продолжит принимать сигналы.

**Цикл (по ticker N):**

1. Прочитать желаемое состояние: `RobotService.ListRunning()`.
2. Для каждого «должен running, но не запущен» → `startRobot(rc)`:
   `RobotService.EnsureRunning(rc)` (саморегистрация/обновление) → `RunManager.StartRun(ctx, robotID)`
   → `RunManager.MarkRunning(runID)` → `NewRunner.Start(ctx, robot, runID)` →
   `provider.Run+Subscribe (onLost→stopRobot)` → добавить в реестр.
3. Для каждого «запущен, но желаемо НЕ running» (stopped/error/удалён) → `stopRobot(robotID)`:
   `Runner.Stop` → `RunManager.Finish` → `RobotService.MarkStopped`/`MarkError`.
4. Для каждого активного с завершившимся `errCh` (crashed) → финализировать
   (`RunManager.Finish(crashed)`, `RobotService.MarkError`); если всё ещё желаем running — политика
   авто-рестарта (backoff по `robot_runs`) либо оставить в `error`.
5. Shared-symbol перед стартом: несколько роботов на один `(account, symbol)` в одном процессе
   ДОПУСКАЮТСЯ — каждый стартует свой движок/фасад/сегмент и присоединяется к ОБЩЕМУ ценовому потоку
   символа (`provider.Run` — shared-владелец, refcount; R1.15). Старт не блокируется дублем символа.

**Диаграмма: жизненный цикл робота (state machine, управляемая супервизором).** Точка входа `[*]`
(слева) — робот уже известен реестру (seed/БД), но ещё не поднят: он в состоянии «не активен», и
дальнейшее — за реконсиляцией. Выход `[*]` (справа) — graceful shutdown процесса или удаление робота.
Активность ведётся по реестру + терминальным событиям: reason `stopped`/`last_day` → без авто-рестарта;
`crash`/`lost` → авто-рестарт по backoff, а при исчерпании лимита — стоп в `error` до вмешательства:

```mermaid
stateDiagram-v2
    direction LR

    state "не активен (нет Runner в active[] супервизора)" as NA
    state "starting — подъём" as ST
    state "running — активен" as RN
    state "stopping — локальный teardown" as SP
    state "backoff — авто-рестарт (pending)" as BO
    state "error — лимит исчерпан" as ER
    state "terminated — процессный стоп (graceful)" as TR

    [*] --> NA : seed/БД — робот в реестре, ещё не поднят
    NA --> ST : reconcile → желаемое running
    ST --> RN : старт OK (StartRun → MarkRunning → provider.Run+Subscribe)
    ST --> BO : сбой старта → Finish(crashed)+MarkError
    RN --> BO : терминация crash / lost
    RN --> SP : желаемое ≠ running (stopped / pending_stop)
    RN --> NA : last_day / штатный стоп → Finish(stopped)+MarkStopped (без рестарта)
    RN --> TR : graceful shutdown процесса по сигналу → Finish(stopped)+MarkTerminated
    SP --> NA : teardown завершён → Finish(stopped)+MarkStopped
    BO --> RN : авто-рестарт (истёк backoff, желаемое всё ещё running)
    BO --> ER : backoff-лимит → остаётся в error (требует вмешательства)
    ER --> ST : желаемое running снова (рестарт процесса / backoffice)
    NA --> ST : повторное включение (желаемое running)
    TR --> RN : перезапуск рантайма → seed (EnsureRunning) возвращает в running
    NA --> [*] : робот удалён из реестра
```

### Работа с ошибками (разрез Runner ↔ супервизор)

Ошибки рождаются в разных слоях per-робота, но **сходятся в единую поверхность** — `errCh` движка
(единственное исключение — потеря цен через `onLost`). Изоляция строится на том, что любая ошибка
останавливает **только своего** робота и возвращается супервизору для финализации, а не роняет процесс.

**Слои ошибок и куда они эскалируются (факт кода):**

| Источник | Условие | Эскалация → |
|---|---|---|
| Стратегия (`HandleCandle`) | одиночные ошибки — лог; `strategyErrThreshold` (5) подряд | `engine.escalate` → `errCh` |
| Стратегия (`HandleCandle`) | `context.Canceled/DeadlineExceeded` | штатный выход (НЕ краш) |
| Позиция/исполнитель (фасад) | `facade.escalate(critical, err)`: критическая сразу, некритичная по порогу `defaultFatalThreshold`, `fatalOnce` = ровно один стоп | `onFatal` (= движок) → `errCh` |
| AsyncBus-воркер (цепочка) | сбой персиста draft/перехода, «ордер размещён, но не персистен» (AC-ERR.7/8) | `facade.escalate(true, err)` → движок → `errCh` |
| Цены (провайдер, t-25) | per-symbol потеря/исчерпание реконнектов | **`onLost` → Runner.Stop своего робота** (не через errCh) |
| Движок (бизнес-стоп) | последний день обращения `last_day` (с/без позиции) | **типизированная ошибка (не краш)** в `errCh` → `MarkStopped` без авто-рестарта |

**`Errors() <-chan error` — единая поверхность ошибок Runner** (оборачивает `errCh` движка):
- **типизированная ошибка бизнес-стопа = НЕ краш** и **проверяется ПЕРВОЙ**: движок возвращает
  типизированную ошибку `BizStop` (единственный вид — последний день обращения `last_day`, с/без позиции)
  вместо пустого закрытия. Реализовано (фаза 6, task-6.1): обе last-day ветки engine.run отправляют
  `BizStop{Symbol}` в errCh через общий `escalateOnce` (защита от двойного send на unbuffered-канале при
  гонке с параллельным крашем — побеждает первый). Супервизор различает `last_day` (→ `MarkStopped`
  **без авто-рестарта**). CRITICAL last-day с открытой позицией теперь достигает статуса в БД как
  отдельный бизнес-стоп. (Отдельного бизнес-стопа «закрытие канала цен» НЕТ — реальная потеря цен
  обрабатывается только через `onLost` провайдера → reason `lost`, AC-EDGE.5/12; ветка
  `prices channel closed` в движке — самозакрытие канала в собственном `defer`, не бизнес-стоп.)
- **значение в канале = краш** (любая иная / не-типизированная, escalated);
- **закрытие без значения + отменённый ctx = штатный стоп** (MarkStopped, не краш).

**Порядок классификации в супервизоре:** (1) `errors.As(err, &BizStop{…})` → бизнес-стоп
(`last_day` → без авто-рестарта); (2) иное значение → краш
(`Finish(crashed)`+`MarkError` → рестарт/backoff); (3) закрытие без значения + отменённый ctx → штатный
стоп (`Finish(stopped)`+`MarkStopped`).

**Ответственность Runner:**
- наблюдать `errCh` движка и доставлять терминацию (`RobotTermination` с reason) супервизору через `Done()`;
- `onLost` (потеря цен своего символа) → остановить **своего** робота (изоляция per-символ);
- НЕ завершать процесс, НЕ трогать `RobotService`/`RunManager` — только сигнализировать супервизору.

**Ответственность Supervisor (потребление и финализация):**
- получать терминации активных Runner через `Done()` (событийно, между тиками);
- **классификация терминации (порядок проверки):** (1) **сначала** `errors.As(err, &BizStop{…})` →
  бизнес-стоп (`last_day` → без авто-рестарта); (2) иначе значение → краш;
  (3) закрытие без значения + отменённый ctx → штатный стоп;
- crash → `RunManager.Finish(crashed)` + `RobotService.MarkError`; если всё ещё желаем running —
  авто-рестарт с **backoff по `robot_runs`** либо оставить в `error`;
- штатный стоп → `RunManager.Finish(stopped)` + `RobotService.MarkStopped`;
- **ошибки старта** (`EnsureRunning`/`StartRun`/`MarkRunning`/`NewRunner.Start`/подписка)
  → `RobotService.MarkError`, но **процесс не падает**: пропускаем робота, продолжаем реконсиляцию
  остальных (изоляция на старте тоже пер-робот);
- **graceful shutdown:** `cancel()` → ждать закрытия всех `errCh` в пределах бюджета → финализация
  каждого (`Finish(stopped)` + **`MarkTerminated`** — процессный стоп по сигналу, НЕ ручной `stopped`;
  при перезапуске рантайма seed вернёт робота в `running`) → `asyncBus.Close`. **Финализация — на
  `context.WithoutCancel(ctx)`
  (fctx), НЕ на исходном ctx:** к моменту graceful ctx УЖЕ отменён (shutdown запускается по `ctx.Done()`),
  и БД-операции на нём падают с `context canceled` — run остаётся started/running с живым lease
  (lease_until в будущем), и после перезапуска процесса роботы простаивают с `ErrLeaseHeld`
  («robot run held by another instance») до истечения lease-TTL. fctx снимает отмену, СОХРАНЯЯ значения
  ctx (GetTx в store читает транзакцию из значений — `context.Background()` здесь нельзя). `Bus.Close`
  тоже на fctx: `context.WithTimeout` от отменённого родителя стреляет мгновенно, дрейн шины оборвался бы
  сразу. **Роботы, не уложившиеся в бюджет Graceful**, финализируются как `crashed` с
  `exit_reason=shutdown_timeout` — `FinishRun` сбрасывает `lease_until` в NULL, поэтому следующий инстанс
  захватывает робота сразу (шаг 1 `AcquireRun` зачищает NULL/истёкший lease), а не ждёт истечения TTL;
  статус робота НЕ меняется (желаемое `running` остаётся — рестарт подхватит его), восстановление
  in-flight состояния — `Restore` на следующем старте (AC-ERR.6).

**Ключевой инвариант изоляции:** любая ошибка останавливает ровно одного робота (по `robotID`);
соседи не затрагиваются; процесс-супервизор живёт и продолжает реконсиляцию.

### Устойчивость к паникам и точки восстановления

Паники возможны в четырёх местах: движок-цикл (`engine.run`), AsyncBus-воркер (фасад→сегмент→Executor),
композиция старта (`Runner.Start` шаги) и супервизор/общий слой. Политика — **два класса**:

**A. Per-робот граница (движок/стратегия/фасад/воркер) — recover + «краш» робота (РЕАЛИЗОВАНО, Задача 5 fixes-and-updates):**
- `recover` на границе горутины робота конвертирует панику в **краш по существующему пути**: движок →
  `errCh` → супервизор финализирует (`Finish(crashed)`+`MarkError`) → по политике рестарт с backoff.
  Реализованные поверхности: (1) `engine.run` — recover-дефер регистрируется последним (LIFO → срабатывает
  первым) и пишет значение в `errChan` ДО `close(errChan)` (`e.escalate`) → читатель `r.observe` видит
  «значение+close» → корректный `ReasonCrash` (backoff + авто-рестарт со свежим состоянием), а не тихий
  close-без-значения (ушёл бы в stopped/lost); (2) AsyncBus-воркер `robotQueue.run` — обёртка `safeSignal`
  превращает панику chain в error → критический `onFatal` → `escalate(true)` + стоп воркера (очередь не
  продолжается); (3) `r.observe` + терминационный форвардер — recover + пере-классификация в `crash`
  (терминация не теряется молча);
- лог полного stack; счётчик `robot_panic_total{robot}` — **в t-26** (в t-24 инкремент не добавляется);
- даёт гарантию: **паника одного робота не валит процесс и соседей** (изоляция).

**C. Общие компоненты (PositionBook / AsyncBus / Executor / RealtimePriceCandleProvider):**
- паника в общем компоненте бывает двух родов: **(1)** инлайн из горутины робота — уже содержится
  границей A; **(2)** внутри **собственной горутины** компонента (пример: per-symbol `symbolStream`
  провайдера, внутренняя бухгалтерия воркера шины);
- **per-robot/per-symbol подчасти** (воркер робота в шине, `symbolStream` провайдера, сегмент книги)
  оборачиваются `recover` **на своей границе** → паника превращается в **локальную эскалацию владельца**:
  у провайдера — `onLost` → реконнект/рестарт робота (t-25), у воркера — `fatal` → краш робота. Процесс
  и соседние роботы живут. `recover` снимает и удержанные локальные мутексы (defer unlock);
- НО повреждение **общего ядра** компонента (реестры-карты книги/шины, инварианты агрегата) — продолжать
  небезопасно → трактуется как **fail-fast (как B)**: лог stack + выход процесса, восстановление из БД;
- метрики: `shared_panic_total{component}` + `robot_panic_total{robot}`.
- **Инвариант:** паника в per-подчасти общего компонента → изоляция робота; паника в общем ядре →
  fail-fast процесса.

**B. Супервизор/процессный уровень — recover для лога + fail-fast (РЕАЛИЗОВАНО, Задача 5 fixes-and-updates):**
- здесь нет ни робото-границы, ни переиспользуемой подчасти; паника супервизора = повреждение
  control-plane — продолжать небезопасно;
- реализовано двухуровнево: per-step `runSafe` (recover на отдельном `reconcile`/`onTerm` — тик
  продолжается) + на выходе из цикла main-level last-resort — лог `debug.Stack()` + `os.Exit(1)`
  («умри громко», без continue/самовосстановления; рестарт — зона process manager);
- перезапуск инфраструктуры восстанавливает всё из БД.

**Открыто на t-26:** C-класс per-symbol горутин провайдера (`runReader`/`reconnect`, t-25-слой) recover ещё
не добавлялся; паник-счётчики `robot_panic_total`/`shared_panic_total{component}`. Recover везде использует
`defer unlock` (удержанные мутексы не залипают).

**Точки восстановления (почему рестарт консистентен):**
- **книга позиций в БД** (`finam_positions` + draft/pending) — `Restore` перечитывает в сегмент на старте
  (треб. 17: сегмент переживает рестарт) → крашнувшийся робот рестартует с корректными позициями;
- **заявки в БД/брокере** — draft-восстановление по классификации брокерских ордеров (26a): «ордер
  размещён, но не персистен» → executor `Critical` → эскалация → рестарт сверяет с брокером;
- **журнал запусков** — `RunManager.StartRun` закрывает «зависшие» started/running при новом старте;
- **желаемое состояние в `robots`** — процессный рестарт поднимает всех `Status=running` (самовосстановление).

**Метрики (что добавить).** Торговый путь уже метричен на общем `TradingRecorder` (сигналы,
исполнение, `position_restore_duration`, async-слой per-`{robot}`) — но в T-23 `robotID` в
сигнальных/исполнительных метриках **дропается** (M2 отложено). Для multi-робота нужен слой супервизора.
Списки A–E ниже — **целевой набор t-26**; в t-24 реализован РОВНО один control-plane коллектор —
`trading_robot_errored_total{robot}` (Задача 3 fixes-and-updates: переход робота в `errored`, «тупик без
алерта»; префикс `trading_*` — forward-compatible с Задачей 6 унификации метрик); остальные списки A–E в
t-24 НЕ регистрируются:

- **A. `robotID` как лейбл** (долг M2, критично для атрибуции): `signals_published_total{robot,symbol}`,
  `signals_rejected_total{robot,symbol,reason}`, `execution_*_total{robot,symbol}`,
  `order_place_duration_seconds{robot}`, `position_restore_duration_seconds{robot}`.
- **B. Control-plane супервизора:** `reconcile_runs_total`, `reconcile_duration_seconds`,
  `reconcile_errors_total`; `robots_desired_running{robot}` (БД) vs `robots_active{robot}`
  (факт в реестре — видно расхождение desired↔active); `robots_start_attempts_total`,
  `robots_start_errors_total{robot,reason}`, `robots_stop_total{robot,reason}`, `robots_crash_total{robot,reason}`,
  `robots_restart_total`, `robots_restart_backoff_seconds{robot}`, `robots_c4_rejected_total{robot,symbol}`.
- **C. Liveness/цены (per-symbol, t-25 onLost):** `price_stream_lost_total{robot,symbol}`,
  `price_stream_reconnected_total`, `price_stream_reconnect_exhausted_total`.
- **D. Учёт запусков (RunManager):** `robot_runs_active` (gauge по статусам), `robot_runs_finished_total{status,exit_reason}`.
- **E. «Робот жив/мёртв»:** `robot_up{robot}` — синхронизировать gauge'ы состояния роботов с реестром
  супервизора (а не только со статусом в БД).

### Хелсчеки (engine + runner + supervisor)

**Две плоскости:** *Liveness* — процесс/горутина отвечает (не зависла); *Readiness* — способен выполнять
работу (цены идут, решения зовутся, сервисы подключены). Для робота именно readiness критична —
слепая зона «running, но не торгует» (AC-ERR.2).

**Механизм:** общий `HealthRegistry` (один на процесс) — каждый слой публикует своё состояние,
супервизор агрегирует в per-робот `HealthRecord` и процессный aggregate, экспонирует через Prometheus +
HTTP `/healthz` (liveness) и `/readyz` (readiness, per-робот — `/health/robots`).

- **Engine (per-робот):** свежесть цен
  `engine_price_staleness_seconds{robot,symbol}` (роль «робот слеп»: превышение порога по таймфрейму
  в торговую сессию → degraded/sick); живость решений (последняя обработанная минута/counter processed);
  errCh открыт (не терминация), контекст жив.
- **Runner (per-робот):** Runner **метрик не эмиттит** (тонкий адаптер без своей горутины и состояния).
  Видимые «раннер-metric-и» — на самом деле факты владельцев: фаза ЖЦ
  `created/running/stopping/stopped/crashed/lost` — это **наблюдение супервизора** по реестру активных
  и наблюдателям на `errCh`/`onLost`; подписка активна/`onLost` — от **провайдера** (t-25);
  Restore и последняя фатальная эскалация — от **фасада/движка**. Всё уходит в `TradingRecorder`/
  `HealthRegistry` напрямую от владельцев фактов, Runner лишь прозрачен для этого.
- **Supervisor (процесс):** reconcile жив (последний успешный прогон, интервал, независшая длительность);
  консистентность реестра с БД (`desired: robots running из БД` vs `active: реестр` — расхождение →
  degraded); общие singletоны (AsyncBus не closed и воркеры живы, PositionBook доступен, БД ping,
  брокер-коннект + `order_place_duration`, провайдер не исчерпал реконнекты глобально); роботы в backoff
  рестарта → «не готовы к старту».
- **Otop-level:** `/healthz` — процесс жив (supervisor-loop работает); `/readyz` — процесс готов
  торговать (БД/брокер/провайдер/reconcile в норме); `robot_ready{robot}` 0/1 =
  `фаза=running && цены свежи && подписка+фасад активны && нет фатальных (в пределах порога) &&
  не в backoff`.

**Контур хелсчеков vs Prometheus/Grafana.** Два дополняющих контура:

- **Внутренние метрики (источник истины «изнутри»):** `robot_ready{robot}`, `robots_active{robot}` vs
  `robots_desired_running{robot}`, `engine_price_staleness_seconds{robot,symbol}`, фазы ЖЦ — семплируются
  supervisor'ом и попадают в алерты.
- **Внешние зонды (проверка «снаружи»):** `blackbox_exporter` / Grafana Synthetic Monitoring
  (`probe_success`) ходят на `/healthz` и `/readyz` — подтверждают, что процесс отвечает и сам объявляет
  готовность.
- **Алерт-правила (Prometheus alerting):** `robot_ready == 0` (робот не готов), `robots_active <
  robots_desired_running` (реестр разошёлся с желаемым), `engine_price_staleness > threshold` (робот
  «слеп»), `changes(robot_ready) > N` (флап/рестарт-цикл).

**Нюанс:** не полагаться только на `up`/`probe_success` — они ловят «процесс мёртв/эндпоинт не отвечает»,
но не «робот running, а слеп». Именно для этого `robot_ready` и staleness должны быть внутренними
метриками supervisor'а (а не только скрап-статусом).

**Совместимость с текущей наблюдаемостью (факт кода).** Сейчас в коде уже есть `/metrics` (Prometheus
text, promhttp) c gauge'ами из БД (`trading_robots_status`, `trading_robot_runs_status`, …) и
`TradingRecorder` торгового пути — всё в одном реестре. Для бесшовной интеграции:

- **Именование — префикс `trading_*`.** Предложенные метрики выровнять по существующей схеме:
  `trading_robots_active{robot}`, `trading_robots_desired_running{robot}`, `trading_robot_ready{robot}`,
  `trading_robot_price_staleness_seconds{robot,symbol}`, `trading_robot_runs_active`,
  `trading_robot_runs_finished_total{status,exit_reason}`, `supervisor_reconcile_*` и т.д.
- **Реальное время vs БД-поллинг.** Существующие `Collect()`-gauge'ы роботов читаются из БД на скрейп
  (статус/история, не живость); новые supervisor-метрики (`active`/`ready`/staleness) — in-memory,
  обновляются супервизором непрерывно. Это дополнение, а не замена БД-gauge'ов (БД нужна для
  истории/админки).
- **Однократная регистрация.** Новые supervisor-коллекторы регистрировать один раз при старте
  (в `NewMetrics`/`NewSupervisorMetrics}` в тот же `reg`), а не в рантайме — `NewTradingRecorder`
  паникует на дублях регистрации.
- **`/healthz`, `/readyz` — в тот же mux** `startMetricsServer` (или отдельный порт), чтобы
  blackbox/Grafana пробы бились в тот же эндпоинт, что и скрейп.
- **Кардинальность** лаbel'ов `robot`/`symbol` ограничена числом роботов — без взрыва; Grafana
  агрегирует по `$robot`.

### Почему Runner + Engine не избыточны (граница ответственности)

Три per-робот уровня — не три «процесса», а **три разных рода обязанностей**, каждый меняется по своим
причинам:

| Уровень | Род ответственности | Что делает | Чем НЕ занимается | Как тестируется |
|---|---|---|---|---|
| **Engine** | Домен решений | владеет ГОРУТИНОЙ цикла цен (единственный длительноживущий per-робот процесс): приём цен (`SendPrice`), прогрев истории, dedupe, `HandleCandle`, эскалация ошибок → `errCh` | НЕ знает фасад/шину/провайдер/БД/DI — зависимости инжектятся узкими интерфейсами (`positionManager`, `fatalHandlerSetter`, `LatestCandlesProvider`, …) | unit-тест в отрыве (моки) |
| **Runner** | Композиция + lifecycle | НЕТ своей горутины. Собирает одного робота из общего слоя (фасад → Restore → стратегия → engine.New → facade.Start → engine.Run), подписывает цены, отдаёт супервизору `Start/Stop/Errors/RobotID/Symbol/RunID` | НЕ решает (нет цикла), НЕ читает `errCh` как контроллер — лишь проксирует его супервизору | компонентная сборка одного робота в изоляции |
| **Supervisor** | Control-plane | регистр активных, цикл реконсиляции, `RobotService`/`RunManager`, классификация терминаций, рестарт-backoff, хелсчеки | НЕ собирает робота руками (это Runner), НЕ владеет решением | супервизор-тесты на фейковом движке/сервисах |

**Почему два per-робот объекта не избыточны (а не один):**

- **Разные роды ответственности → разные причины изменения.** Домен (решения/цены) правится независимо
  от компоновки (как собирается робот) и от контроля (как им управляет процесс). Свести Engine+Runner
  в один объект значило бы смешать «что решать» и «как собраться», и любое изменение wiring меняло бы
  движок (против лёгкого юнит-теста движка).
- **Engine чистый ≠ reuse.** Чистый Engine, собранный Runner'ом в live, может быть собран и в другом
  хосте (бектест, A-1 «единый live/бектест») — без изменения самого двига. Runner — это и есть «live-хост-
  клей», который в бектесте меняется на другой компоновщик.
- **Изоляция компоновки.** Runner даёт точку компоновки одного робота, тестируемую и переиспользуемую
  в отрыве от супервизора (при коллапсе в супервизор композиция смешивалась бы с контролем и разбухала).
- **Граница — жёсткая конвенция:** у Runner НЕТ своей горутины и решения; единственный длительноживущий
  процесс per-робот — Engine. Супервизор владеет контролем ЖЦ, а не внутренностями уровня движка.

**Ключевой инвариант:** Engine — единственная per-робот горутина; Runner — тонкий композиционный
адаптер без своего цикла; Supervisor — процессовый control-plane над N Runner.

### 3.4 `Bootstrap` — точка входа (`cmd/trading_robot/main.go`)

Сборка общего слоя + создание `Supervisor` + запуск `Supervisor.Run(ctx)`; обработка
`SIGINT/SIGTERM` → graceful shutdown через супервизор. (Статический оркестратор из прежней формулировки
не нужен — старт всех роботов выполняет первая реконсиляция супервизора.)

---

## 4. Необходимые изменения кода

### 4.1 Ядро multi-робота
| Изменение | Где | Цель |
|---|---|---|
| 1. Расширить `engine.Engine` интерфейсом `SendPrice(ctx, *store.PriceCandle)` (и вернуть `Engine` из `New`) + экспонировать хелс-снимок (свежесть цен, живость решений) + **возврат типизированного бизнес-стопа** `BizStop` (`last_day`) в `errCh` | `internal/trading_robot/engine/engine.go` | Подписать движок как `RealtimePriceSubscriber` и держать интерфейсно супервизору; движок — источник readiness-факта (staleness/processed). Сейчас `main.go:195` подписывает конкретный `*engine` — после правки `Runner` держит `engine.Engine` и подписывает его интерфейсно. Заодно выход `last day of appeal` переводится на типизированную ошибку (классификация супервизором, см. §3.3); ветка «закрытие канала цен» бизнес-стопом НЕ является (потеря цен — через `onLost`). |
| 2. Выделить `Runner` — **тонкий** компоновщик без своей горутины. Вбирает текущую последовательность `main.go` шаги 5.2→5.7: создаёт **свой дочерний ctx** → `NewRobotPositionFacade(book,bus,ex,robotID,accountID)` + `SetRunID`/`SetExchange` → `Restore` → стратегия → `engine.New` → `facade.Start` → `engine.Run(ctx)` → `realTime.Run(ctx,…)+Subscribe` (один и тот же ctx в движок и провайдер). Плюс производный логгер `logger.With(robot_id, run_id)` (как в `main.go:170`). Методы `Start(ctx, robot, runID)/Stop/Errors/RobotID/Symbol/RunID`; `Stop` → `cancel()` своего ctx + `facade.Stop()` (локальный teardown; `Finish`/статус — у супервизора) | `internal/trading_robot/supervisor/runner.go` (факт фазы 6: пакет один — `supervisor/`) | Перенос сборки одного робота из `main.go`; композиция и per-робот ctx у Runner, контроль ЖЦ у супервизора. Сборка стратегии — **реализована** (Задача 1 fixes-and-updates): фабрика `StrategyConstructor func(robot, runID) → engine.Strategy`, прод-проводка `wireStrategyFactory` регистрирует реальный `NewFuturesUniversalClassic` (ParseConfigJSON+Validate); детальная проработка интерфейса-фабрики в DI (переиспользование для бектеста) — Отложенные задачи §7. |
| 3. Реализовать `Supervisor` — реестр активных + реконсиляция + backoff + shared-symbol + наблюдатели на `errCh`/`onLost` + потребление `RobotService`/`RunManager`. Вбирает шаги 3–4 и 7 `main.go`: `EnsureRunning`→`StartRun`→`MarkRunning` (старт), и цикл завершения — `cancel`→ждать `errCh`→`asyncBus.Close`→`Stop`→`Finish`+`MarkStopped/MarkError` (штатный стоп/graceful/краш). `brokerOrderReader` остаётся в композитном корне | `internal/trading_robot/supervisor/` | Целевая динамика без рестарта процесса. |
| 4. Перевести `main.go` на Bootstrap (общий слой из DI один раз: контейнер, единый логгер процесса, `asyncBus`, `executor`, `book`, `provider`, `Metrics+TradingRecorder`, `brokerOrderReader`; затем `Supervisor.Run(ctx)` + обработка `SIGINT/SIGTERM` → graceful shutdown через супервизор; `/metrics` — в том же mux) | `cmd/trading_robot/main.go` | Точка входа процесса; убрать hardcode шагов 1–7. |

**Карта миграции из `main.go`:** шаги 1–4 (конфиг/логгер/EnsureRunning/StartRun/MarkRunning) → `Supervisor.startRobot`; шаги 5.x (сборка фасада/книги/стратегии/движка/подписки) → `Runner.Start`; шаг 7 (цикл завершения/graceful) → `Supervisor`; сборка общего слоя (asyncBus/executor/book/provider/metrics/brokerOrderReader) → `Bootstrap`.

### 4.2 Контроль и политики
| Изменение | Где | Цель |
|---|---|---|
| 5. Shared-symbol (общий ценовой поток по символу, refcount владельцев) | провайдер + супервизор | N роботов на один `(account, symbol)` делят один стрим; стрим жив, пока есть владельцы; onLost — всем владельцам. |
| 5a. Чтение желаемого состояния реконсиляции: `RobotService.ListRunning()` (мост к `RobotStore.List`) + mapper `store.Robot → RobotConfig` (Symbol/StrategyType/Exchange/Config=`ParseConfigJSON`) | `RobotService` + mapper в `internal/trading_robot/` | Супервизор на каждом тике читает `robots` и строит `RobotConfig` для старта. Сейчас сервис имеет только EnsureRunning/MarkError/MarkStopped; `List` есть на `RobotStore` (robot_store.go:177) — нужен метод на сервисе и преобразование `store.Robot`→`RobotConfig`. |

### 4.3 Наблюдаемость (хелсчеки / метрики / логи)
| Изменение | Где | Цель |
|---|---|---|
| 6. `HealthRegistry` + HTTP `/healthz`, `/readyz`, per-робот `/health/robots` (в тот же mux `startMetricsServer`) | supervisor / monitoring | Liveness+readiness: `robot_ready`, staleness, фазы, desired↔active. |
| 7. Метрики супервизора (control-plane + per-робот; префикс `trading_*`), `robotID`-лейблы в сигнальных/исполнительных метриках (долг M2) | `internal/monitoring/metrics.go` | Атрибуция по роботу; reconcile/старты/стопы/краши/restart/backoff/shared-symbol. **M2 — это правки интерфейсов `TradingRecorder` и call-site** (`SignalPublished(symbol)` без robotID, `SignalRejected(_ /*robotID*/…)` — robotID отброшен, `Execution*(symbol)`, `OrderPlaceObserve(_ string,…)` без symbol), а не только новые коллекторы. |
| 8. Единый файл журнала процесса + постоянные лейблы `robot_id`/`symbol`/`run_id` + соблюдение матрицы логов по уровням (супервизор/раннер/движок/стратегия/позиции) | сборка логгера, `helper/rotating_logger.go` | Единый журнал с селектом по лейблам; переходы/аномалии — info/warn, per-candle — debug. **Перевод ценового провайдера со `stdlib log.Printf` на процессный zap-логгер** (сейчас `RealtimePriceCandleProvider` пишет мимо единого журнала). |

### 4.4 Устойчивость к паникам и восстановление
| Изменение | Где | Цель |
|---|---|---|
| 9. recover-границы классов A/C/B: per-робот горутинки (движок/воркер), per-robot/symbol подчасти общих компонентов (провайдер/шина), супервизор; общее ядро — fail-fast | engine / фасад / провайдер / супервизор | Паника робота → краш этого робота (изоляция); паника ядра → лог + выход с восстановлением из БД. |
| 10. Счётчики паник/recovery `robot_panic_total{robot}`, `shared_panic_total{component}` | monitoring / HealthRegistry | Наблюдаемость паник и recovery-событий. |
| 11. Использовать существующие точки восстановления после паник: `Restore` (книга из БД, сегмент переживает рестарт), `RunManager.StartRun` (close-stuck), draft-восстановление по брокеру (26a) | PositionBook / фасад / RunManager | Консистентный рестарт робота и процесса после паники. |

---

## 5. Валидация конфигов и политики (до реальной торговли)

- **Shared-symbol:** несколько роботов на один `(account, symbol)` в одном процессе делят ОДИН ценовой
  поток символа (refcount владельцев провайдера, R1.15) — не блокируется супервизором.
- **Fills-атрибуция (Задача 1):** готовый коммент `robotID:positionID:Side` (12g); при нескольких
  роботах обязательна политика close→своя книга (фундамент в `PositionBook`).
- **Риск-лимиты (Задача 3)** и **order-interleaving (Задача 4)** — слой поверх общего конвейера;
  не блокируют Ступень 1 для РАЗНЫХ символов, критичны для роботов на одном символе.
- **DB↔broker реконсиляция (Задача 2)** — отдельная задача.

---

## 6. Единый журнал и наблюдаемость

Единый логгер процесса (один файл с ротацией, имя из `LOG_DIR`/флага, а не из имени робота)
+ структурированные поля `robot_id`/`symbol`/`run_id` на производных логгерах движка/фасада/стратегии/
исполнителя. Метрики торгового пути — на общем `TradingRecorder` (robotID — значение-лейбл).

### 6.1 Матрица логов по уровням (debug/info/warn/error)

Общие поля на всех записях: `robot_id`, `symbol`, `run_id` (где применимо) — селект/фильтр по единому файлу.

**Supervisor (control-plane):**
- **debug** — только включаемый trace (по флагу) для расследования, не штатно на каждый тик. Штатно реконсиляция **логирует только переходы и аномалии**; стационарные тики «ничего не изменилось» не логируются — их цена видна по метрикам (`reconcile_runs_total`, `reconcile_duration_seconds`), а не по логу;
- **info** — boot/shutdown супервизора; **переходы**: `robot started (robot_id, run_id)`; `robot stopped (reason)`; `robot crashed (reason)`; `restart scheduled (robot_id, next_backoff)`; сводка реконсиляции (desired M, active N);
- **warn** — **аномалии**: транзиентный сбой чтения БД на реконсиляции; дрейф desired↔active (часть не поднята / лишние); start-ошибка ретраится; `onLost` → остановка робота (изоляция); здоровье degraded (staleness);
- **error** — фатальный сбой старта после ретраев (→ `MarkError`); сбой цикла реконсиляции; drain-таймаут graceful shutdown.

**Runner (тонкий адаптер — минимум логов):**
- **debug** — штатно почти нет; включаемый trace для диагностики подписок/пересоединений цен (по флагу). Компоновка — однократное событие, не debug;
- **info** — **однократные шаги старта** (фасад создан, Restore ок, стратегия собрана, движок создан, цены подписаны) → `runner started (robot_id, run_id, symbol)`; и `runner stopped (reason)`. По этим info видно «робот собрался» и на каком шаге застрял при сбое;
- **warn** — `onLost` → остановка своего робота (изоляция per-символ); критический сбой Restore;
- **error** — локальный сбой шага старта (какой шаг, ошибка); финальный `MarkError` — у супервизора.

**Engine (домен решений):**
- **debug** — приём свечи/dedupe, итерации цикла, длина грелки (`local history loaded`), outcome `HandleCandle`;
- **info** — `starting engine (strategy, symbol)`; `engine stopped`; `last day of appeal matched`; снапшот позиции;
- **warn** — канал цен закрыт / nil-свеча / гонка «send on closed»; **одиночная ошибка стратегии (transient)** — warn, а не error; `engine_price_staleness` превышен;
- **error** — фатальный сбой старта движка (security/history/time → `errCh`); **CRITICAL strategy escalation** (порог 5); **CRITICAL last_day c открытой позицией**.

**Стратегия (HandleCandle — домен сигналов):**
- **debug** — значения индикаторов, оценка условий, расчёт размера;
- **info** — **аудит-решение**: `open/close signal (symbol, side, size)` (трейс-бухгалтерия решений);
- **warn** — грелка не завершена / нет данных, риск-ограничение размера, `close_before_weekend`, last-day guard;
- **error** — неожиданные ошибки внутри `HandleCandle` (transient) — логируются и **считаются к порогу движка** (сами робота не роняют).

**Слой позиций (bookSegment/фасад) — «нормальные rejections»:** детерминированные бизнес-исходы
`in_flight` / `duplicate_open` / `open_pending` / `no_position` — это **не ошибки** (AC-ERR.8: применяются
внутри, робот жив) и не эмиттятся стратегией. Их эмиттит сегмент книги на **debug** (`open signal rejected:
in_flight` …), а учитывает метрика `signals_rejected_total{reason}`. В error они не идут.

**Плотность/риск шума:** per-candle детали — только debug (высокая частота); аудит-решения — info;
одиночные сбои стратегии — warn (transient), порог → error CRITICAL; avoidance там, где факт уже учтён
метрикой (не дублировать лог и метрику для одного события без причины).

---

## 7. Отложенные работы (не блокируют Вариант C для разных символов)

### Задача 1. Fills-атрибуция
Broker net-position на `(account, instrument)` не сегрегируем напрямую по роботу. Нужна формализованная
политика атрибуции филлей на базе коммент-бухгалтерии (учёт `FilledQuantity`, partial fill, политика
close→своя книга, распределение PnL/комиссии).
**Критерий:** после N сделок нескольких роботов на одном символе суммарная книга == broker-net,
атрибуция детерминированна и воспроизводима.

### Задача 2. DB vs broker (реконсиляция)
`finam_positions.RobotID` сегрегирует позиции по роботу, но брокер видит агрегат; при встречных сделках
ledger ↔ net дрейфует. Нужна регулярная сверка книг роботов (маркированные ордера) и broker-позиций.
**Критерий:** расхождение DB↔broker обнаруживается и резолвится; нет «тихих» рассинхронов.

### Задача 3. Риск-лимиты (агрегатные)
Независимые `start_capital`/`allocation` роботов делят общий капитал/плечо счёта. Нужен агрегатный
риск-контроль: лимиты по `(account, symbol)`/`(robotID, symbol)`, суммарное плечо, отсечка новых сигналов.
**Критерий:** совокупная экспозиция не превышает лимитов; превышение блокирует открытие.

### Задача 4. Order-interleaving
Несколько роботов на одном символе шлют ордера в одну очередь брокера. Нужна централизованная
сериализация ордеров по символу в общем конвейере (общий Executor = единый order-placer), идемпотентность
по `requestID`.
**Критерий:** ордера достигают брокера в заданном порядке; идемпотентность сохраняется при ретраях.

### Задача 5. Фабрика стратегий
Сейчас стратегия собиралась hardcode в `main.go`
(`universal_classic.NewFuturesUniversalClassic(…)`). Для multi-робота Runner должен строить стратегию по
`StrategyType` из конфига/БД (`robots.strategy_type` + `ParseConfigJSON`) — **реализовано** (§7.5 ниже,
Задача 1 fixes-and-updates).

**Статус: РЕАЛИЗОВАНО (Задача 1 fixes-and-updates).** `StrategyConstructor func(robot *store.Robot, runID string)`;
`Factory.Create(t, robot, runID)` передаёт per-run контекст; прод-проводка `wireStrategyFactory(pd)` в
`runner_wiring.go` регистрирует реальный `NewFuturesUniversalClassic(pd.Bus, pd.Securities, pd.Asset,
ParseConfigJSON(robot.Config)+Validate, robot.ID, runID, pd.Logger)`; заглушка «deferred» из
`newStrategyFactory()` удалена (реестр пуст, регистрация — в проводке/тестах).

**Осталось (открыто):** интерфейс-фабрика в DI, переиспользование для бектеста.
**Критерий:** добавление новой стратегии не требует правки сборки в Runner.
**Статус в T-23:** hardcode в `main.go:153`; контракт `StrategyType`/конфиг уже в `RobotConfig`+`ParseConfigJSON`.

### Задача 6. Унификация имён и лейблов метрик
Сейчас в одном реестре смешаны: DB-гейджи `trading_*` (`trading_robots_status`, `trading_robot_runs_status`, …)
и счётчики торгового пути/async-слоя БЕЗ префикса (`signals_published_total`, `execution_*_total`,
`async_robot_queue_depth`, лейбл робота `robot` нижним регистром). Цель — единый префикс `trading_*` и
единый лейбл робота `{robot}`. **Совместимость:** переименование уже отдаваемых метрик — правка
Grafana-дашбордов и алертов, поэтому выносится отдельной задачей и НЕ блокирует T-24. Новые супервизорские
метрики T-24 уже используют `trading_*`/`{robot}`.
**Критерий:** все метрики процесса — единый префикс `trading_*`, робот-атрибуция — лейбл `robot`, без
дублей/несогласованности в одном `reg`; влияние на Grafana/алерты оценено и внесено.

### Задача 7. Очистка идемпотентности Executor (`seen`)
`Executor.seen` (`map[uuid.UUID]struct{}`, executor.go:89) растёт без очистки — неограниченный рост памяти
за долгий прогон и много сделок. Нужна TTL/размерная очистка (по возрасту `requestID` либо cap+дроп
старейших) без потери идемпотентности актуальных in-flight запросов.
**Критерий:** набор `seen` ограничен сверху; ветка AC-RACE.1 (дедуп по `RequestID`) сохранена для
незавершённых in-flight.

---

## 8. Что есть vs что добавить (сводно)

| Компонент | Статус |
|---|---|
| Общий `PositionBook` + per-робот сегменты + `RobotPositionFacade` (Restore/draft-recovery) | Есть (T-23) |
| Общий `Executor`, общий `AsyncBus` (per-робот воркер) | Есть (T-22/23) |
| Мультисимвольный ценовой провайдер (per-symbol stream, reconnect, `onLost`) | Есть (t-25) |
| `RobotService`, `RunManager` (реестр/запуски, close-stuck) | Есть (T-20) |
| `main.go` — односимвольный hardcode (шаги 1–7: единый робот, graceful-цикл, `brokerOrderReader`) | Есть — перенос: шаги 3–4/7 → Supervisor, шаги 5.x → Runner, общий слой+`brokerOrderReader` → Bootstrap (п.4-2/3/4) |
| Метрики торгового пути (`TradingRecorder`), БД-gauge'ы роботов, `/metrics` (promhttp) | Есть (R6.3/треб.30) — без `robotID` в сигнальных метриках (M2 открыт) |
| `engine.Engine` интерфейсом (`Run`+`SendPrice`), `New→Engine`, хелс-снимок, **типизированный бизнес-стоп** `BizStop` (`last_day`) | **Добавить** (п.4-1) |
| `Runner` (тонкий компоновщик без своей горутины, **per-робот ctx**, Stop = локальный teardown) | **Добавить** (п.4-2) |
| `Supervisor` (реестр + реконсиляция + start/stop + backoff + классификация терминаций incl. бизнес-стопы) | **Добавить** (п.4-3) |
| Bootstrap в `main.go` (общий слой + супервизор + graceful shutdown) | **Добавить** (п.4-4) |
| Shared-symbol: общий ценовой поток по символу (refcount владельцев, Release, onLost всем) | **Добавить** (п.4-5) |
| Чтение желаемого состояния (`RobotService.ListRunning` + mapper `store.Robot→RobotConfig`) | **Добавить** (п.4-5a) |
| `HealthRegistry` + `/healthz`/`/readyz`/`/health/robots`, `robot_ready`, staleness | **Добавить** (п.4-6) |
| Метрики супервизора + `robotID`/`symbol`-лейблы в сигнальных/исполнительных (M2) — **правки интерфейсов `TradingRecorder` + call-site** и новые коллекторы | **Доработать** (п.4-7) |
| Единый файл журнала + лейблы `robot_id`/`symbol`/`run_id` + матрица логов по уровням + **перевод провайдера со stdlib log на zap** | **Доработать** (п.4-8) |
| recover-границы A/C/B + `robot_panic_total`/`shared_panic_total` | **Добавить** (п.4-9/4-10) |
| Точки восстановления после паник (Restore / StartRun close-stuck / draft-recovery) | Есть (T-23/T-20) — используются (п.4-11) |
| Задачи 1–4 (Fills-атрибуция / DB↔broker / риск-лимиты / order-interleaving) + 6 (унификация метрик) + 7 (очистка `Executor.seen`) | Отложено (разд. 7) |
| Задача 5 (фабрика стратегий) | Задел-часть реализована (Задача 1 fixes-and-updates): реальная проводка universal_classic; открыт интерфейс-фабрика в DI, переиспользование для бектеста (§7.5) |

---

## 9. Критерий готовности Варианта C

- Робота можно запустить/остановить сменой `Status` в `robots` **без рестарта процесса**;
- N роботов на N символах в одном рантайме; каждому доставляются только свечи его символа; решения
  независимы; падение/потеря цен одного не гасит остальных;
- graceful shutdown финализирует статусы/запуски **всех** роботов (в т.ч. на отменённом ctx —
  `context.WithoutCancel`; lease живых run'ов релизится, не уложившиеся в бюджет —
  `crashed`/`shutdown_timeout`);
- один общий логгер с ротацией + лейблы `robot_id`/`symbol`.

---

## Связь с вариантами архитектуры

Полный обзор вариантов (A–E/А-1/А-2) и обоснование выбора C — в
[spec/t-24. multi-robot/architecture-proposal.md](architecture-proposal.md). Общий PM + общий Executor
(единый order-placer) формируют **единый конвейер по `robotID`** (близко к B/C); B (мультисимвольный
слой) реализован (t-25); C (супервизор) — целевая архитектура данного документа.

---

# Приложение А. Диаграмма «Целевая архитектура» — детализированная

Отдельный экземпляр диаграммы раздела 3 (классы / связи) с кратким описанием каждого компонента и
уточнёнными, более информативными метками связей. Раскрывает **роль** каждого сущности в ЖЦ роботов и
**семантику** каждой связи (композиция процесса / владение per-робот / зависимость ЖЦ / поток данных).
Описание по типу связи: `*--` (композиция, ресурс принадлежит владельцу), `o--` (владеет/реестр),
`-->` (создаёт/направляет), `..>` (зависимость/вызывает).

```mermaid
classDiagram
    direction TB

    %% ================= per-робот управляющие сущности =================
    class Bootstrap {
        + точка входа: DI-сборка общего слоя (1 раз) + Supervisor.Run(ctx)
        + грациозный shutdown (SIGINT/SIGTERM -> супервизор)
        +BuildContainer()
        +Run()
    }

    class Supervisor {
        + control-plane: реестр активных роботов, цикл reconcile
        + классификация терминаций (BizStop/краш/штатный) + backoff
        + graceful shutdown, передаёт reason супервизору
        -registry : map~robotID, *Runner~
        +Run(ctx)
        -reconcile()
        -startRobot(robot)
        -stopRobot(robotID)
    }

    class Runner {
        + компоновщик БЕЗ собственной горутины: упорядоченный старт/стоп
        + пер-робот ctx, единая поверхность Errors(), reason терминации
        -robot : *store.Robot
        -runID : string
        -facade : *RobotPositionFacade
        -eng : engine.Engine
        -errCh : <-chan error
        +Start(ctx) error
        +Stop(reason, err)
        +SubscribePrices(ctx, symbol, onLost)
        +RobotID() Symbol() RunID()
    }

    class Strategy {
        + per-робот логика решений (HandleCandle), контракт не меняется
    }

    class Engine {
        + per-робот цикл цен: Run / SendPrice / HealthSnapshot
        + типизированный бизнес-стоп last_day (BizStop), эскалация фасада
    }

    %% ================= общий (процессный) слой — владеет Bootstrap =================
    class PositionBook {
        -segments : map~robotID, bookSegment~
        + общее ядро позиций: сегмент на робота, БД-персист
    }
    class bookSegment {
        + состояние позиций/ордеров робота
        + переживает рестарт (Restore) — идемпотентен
    }
    class AsyncBus {
        + общая шина доставки: очередь + воркер per-робот
        + onFatal -> краш робота (recover на границе воркера)
        +RegisterRobot(robotID, h, onFatal)
        +UnregisterRobot(robotID)
        +Publish(ev)
        +Close(ctx, timeout)
    }
    class Executor {
        + общий исполнитель заявок: Place(+persist), возврат outcome
        +Place(ctx, req)
    }
    class RealtimePriceCandleProvider {
        + общий поток цен: per-symbol стрим, reconnect, onLost, zap
    }
    class RobotService {
        + реестр роботов = желаемое состояние (ListRunning)
        + ЖЦ: EnsureRunning/MarkStopped/MarkError (AC-HAPPY.17)
    }
    class RunManager {
        + реестр запусков: StartRun/MarkRunning/Finish
        + close-stuck на рестарте
    }
    class RobotPositionFacade {
        + per-робот фасад: сегмент + собственный воркер + исполнитель inline
        +стоп/старт фасада, эскалация фатальных ошибок позиции
        +Start()
        +Stop()
        +SetRunID()
        +GetPosition(symbol)
        +SetFatalHandler(fn)
    }

    %% ================= связи: композиция общих ресурсов (Bootstrap) =================
    Bootstrap *-- PositionBook : "владеет общим ядром позиций (создаётся 1 раз)"
    Bootstrap *-- AsyncBus : "владеет общей шиной доставки торгового пути"
    Bootstrap *-- Executor : "владеет общим размещателем заявок"
    Bootstrap *-- RealtimePriceCandleProvider : "владеет общим потоком цен"
    Bootstrap *-- RobotService : "владеет реестром роботов (желаемое состояние)"
    Bootstrap *-- RunManager : "владеет реестром запусков"

    %% ================= связи: сегментация книги =================
    PositionBook *-- bookSegment : "1 робот = 1 сегмент (ключ robotID)"

    %% ================= связи: супервизор управляет ЖЦ =================
    Bootstrap --> Supervisor : "создаёт (ровно 1) и запускает Run(ctx)"
    Supervisor o-- Runner : "реестр активных роботов, создаёт/останавливает по желаемому состоянию"
    Supervisor ..> RobotService : "ЖЦ робота (ListRunning/EnsureRunning/MarkStopped/MarkError)"
    Supervisor ..> RunManager : "ЖЦ запуска (StartRun/MarkRunning/Finish)"

    %% ================= связи: Runner владеет per-робот движком =================
    Runner o-- Engine : "владеет движком (создаёт/запускает цикл цен, читает errCh)"
    Runner o-- Strategy : "владеет стратегией (через фабрику StrategyConstructor -> wireStrategyFactory)"
    Runner ..> RobotPositionFacade : "управляет ЖЦ фасада (SetRunID -> Restore -> Start -> Stop)"

    %% ================= связи: фасад и его ресурсы =================
    RobotPositionFacade --> bookSegment : "сегмент позиции (состояние в PositionBook)"
    RobotPositionFacade ..> AsyncBus : "регистрирует СВОЙ воркер (Register/UnregisterRobot)"
    RobotPositionFacade ..> Executor : "Place (inline, без отдельной публикации)"
    RobotPositionFacade ..> PositionBook : "GetPosition (ядро книги движку)"

    %% ================= связи: поток сигналов и цен =================
    Strategy ..> AsyncBus : "публикует StrategySignal (роутинг по robotID)"
    AsyncBus ..> RobotPositionFacade : "доставка onStrategySignal (воркер робота)"
    Engine ..> Strategy : "HandleCandle(history, price, position, cached)"
    Engine ..> RobotPositionFacade : "GetPosition + SetFatalHandler(escalate в errCh)"
    Engine ..> RealtimePriceCandleProvider : "подписка SendPrice (RealtimePriceSubscriber)"
```

## Компоненты (краткое описание)

| Компонент | Слой | Роль в ЖЦ/архитектуре |
|-----------|------|------------------------|
| **Bootstrap** (`cmd/trading_robot/main.go`) | per-процесс | Точка входа: из DI **один раз** собирает общий слой и логгер, создаёт единственный `Supervisor`, запускает `Run(ctx)`; на SIGINT/SIGTERM — грациозный shutdown через супервизор. |
| **Supervisor** | control-plane | Процессный контроллер жизненного цикла всех роботов: реестр активных `Runner`, цикл `reconcile` по `interval_reconcile` (чтение желаемого состояния → start/stop), классификация терминаций (`BizStop`=стоп против краша), авто-рестарт с backoff, graceful shutdown. Сам не владеет позицией/заявками — только ЖЦ. |
| **Runner** | per-робот | Тонкий **компоновщик без собственной горутины**: упорядоченный старт (SetRunID/SetExchange → Restore → facade.Start → engine.Run → наблюдатель Errors() → provider.Run+Subscribe), локальный `Stop(reason, err)`, единая поверхность `Errors()`, пер-робот ctx и причина терминации (`lost`/`last_day`/`crash`/`stopped`) для супервизора. |
| **Strategy** | per-робот | Логика торговых решений (`HandleCandle`); контракт не меняется (зафиксирован доменным skill). Создаётся Runner'ом через фабрику `StrategyConstructor` (per-run контекст robot+runID); прод-проводка `wireStrategyFactory` регистрирует реальный `NewFuturesUniversalClassic` (Задача 1 fixes-and-updates). |
| **Engine** | per-робот | Длительный живой цикл цен: `Run(ctx)`/`SendPrice`/`HealthSnapshot`; формирует позиционное решение, генерирует типизированный стоп `last_day` (`BizStop`), эскалация фатальных ошибок в `errCh`. |
| **PositionBook** | общий | Общее ядро позиций с прошлых этапов: `bookSegment` на каждого робота (ключ `robotID`), персист в БД. |
| **bookSegment** | общий (подчасть) | Состояние позиций/ордеров одного робота в книге; переживает рестарт (`Restore` идемпотентен — дедуп `addOpen`). |
| **AsyncBus** | общий | Общая in-memory шина: очередь + воркер на робота, доставка сигналов по `robotID`; `onFatal` → краш робота (recover на границе воркера). |
| **Executor** | общий | Общий размещатель заявок: `Place` (+persist), возвращает outcome; вызывается воркером/фасадом inline. |
| **RealtimePriceCandleProvider** | общий | Общий поток свечей: per-symbol стрим, reconnect с backoff, `onLost`, zap-логирование; подписывается движок как `RealtimePriceSubscriber`. |
| **RobotService** | общий | Реестр роботов: `ListRunning()` (желаемое состояние), `EnsureRunning` (без перезаписи ручного стопа, AC-HAPPY.17), `MarkStopped`/`MarkError`. |
| **RunManager** | общий | Реестр запусков: `StartRun`/`MarkRunning`/`Finish`, close-stuck на рестарте. |
| **RobotPositionFacade** | per-робот | Фасад позиций робота: держит свой сегмент книги, регистрирует СВОЙ воркер в `AsyncBus`, вызывает `Executor` inline; экспонирует `GetPosition`/`SetFatalHandler` движку и агр getgres фильтрацию по `robotID`. |

## Связи (семантика)

| Связь | Тип | Что означает по факту |
|-------|-----|------------------------|
| `Bootstrap *-- PositionBook / AsyncBus / Executor / RealtimePriceCandleProvider / RobotService / RunManager` | композиция | Bootstrap **владеет** общими ресурсами процесса: создаёт их ровно один раз из DI и передаёт супервизору/роботам как общий слой. Уничтожаются только при выходе процесса. |
| `PositionBook *-- bookSegment` | композиция | В общем ядре — по **одному сегменту на робота** (`bookSegment` создаётся под `robotID`); сегмент — персистентая точка состояния, переживает рестарт робота. |
| `Bootstrap --> Supervisor` | создание | Bootstrap создаёт **единственный** Supervisor и запускает его `Run(ctx)`; это корень процесса, контролирующий всех роботов. |
| `Supervisor o-- Runner` | владение/реестр | Supervisor держит реестр активных `Runner` (по `robotID`); создаёт/уничтожает их по желаемому состоянию (реконсиляция тика). |
| `Supervisor ..> RobotService` | зависимость ЖЦ | Супервизор управляет статусом роботов: читает желаемое (`ListRunning`), стартует (`EnsureRunning`), финализирует (`MarkStopped`/`MarkError`). |
| `Supervisor ..> RunManager` | зависимость ЖЦ | Супервизор управляет записями запусков: `StartRun`→`MarkRunning`→`Finish` (в т.ч. close-stuck при рестарте). |
| `Runner o-- Engine` | владение per-робот | Runner создаёт и запускает движок (`engine.Run`) и читает его `errCh` (`Errors()`) — единственный «живой» per-робот компонент. |
| `Runner o-- Strategy` | владение per-робот | Runner владеет стратегией (через фабрику `StrategyConstructor`); передаёт её движку. |
| `Runner ..> RobotPositionFacade` | зависимость ЖЦ | Runner управляет фасадом: `SetRunID`/`Restore` → `facade.Start` (регистрация воркера ДО `engine.Run`) → `facade.Stop` (teardown, в т.ч. `UnregisterRobot`). |
| `RobotPositionFacade --> bookSegment` | навигация | Фасад держит **свой** сегмент позиции внутри `PositionBook` — состояние робота. |
| `RobotPositionFacade ..> AsyncBus` | зависимость | Фасад регистрирует **свой** воркер (`RegisterRobot(robotID, ...)`), получает сигналы и отписывается (`UnregisterRobot`). |
| `RobotPositionFacade ..> Executor` | зависимость | Фасад/воркер вызывает `Executor.Place` **inline** (без отдельной публикации); `ExecutionResult{Critical}` → эскалация фасада. |
| `RobotPositionFacade ..> PositionBook` | зависимость | Фасад даёт движку текущую позицию через `GetPosition` (ядро книги). |
| `Strategy ..> AsyncBus` | поток данных | Стратегия **публикует** `StrategySignal{robotID,...}`; шина роутит по `robotID` в очередь нужного робота. |
| `AsyncBus ..> RobotPositionFacade` | поток данных | Шина доставляет сигнал в воркер фасада (`onStrategySignal`) → цепочка «draft/pending → Place → применение». |
| `Engine ..> Strategy` | поток данных | Движок зовёт `Strategy.HandleCandle(history, price, position, cached)` для решения. |
| `Engine ..> RobotPositionFacade` | зависимость | Движок берёт позицию (`GetPosition`) и провязывает эскалацию фасада (`SetFatalHandler`) в свой `errCh`. |
| `Engine ..> RealtimePriceCandleProvider` | поток данных | Движок подписан на свечи провайдера как `RealtimePriceSubscriber` (`SendPrice`). |
