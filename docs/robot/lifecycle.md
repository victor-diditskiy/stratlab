# Жизненный цикл робота и run'ов

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [robot-lifecycle/r01](../../spec/contracts/robot-lifecycle/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Перенесено из `architecture.md`, обогащено диаграммами из `spec/t-24` (multi-robot). Статусы и модели исходят из [run-manager.md](run-manager.md), [robot-service.md](robot-service.md), [runner.md](runner.md).

## 1. Bootstrap и seed

Bootstrap один раз загружает immutable snapshot для обязательного process account, валидирует весь
набор, применяет его через scoped `(account_id,name)` API и только затем запускает account streams,
recovery и supervisor. Первая ошибка source/validation/apply прекращает запуск и вызывает идемпотентный
cleanup; повторного чтения YAML между validate и apply нет.

Процесс стартует с `Bootstrap` (main.go): собирает общий слой один раз, задаёт желаемое состояние (`EnsureRunning`) и запускает управляющий цикл `Supervisor.Run(ctx)`:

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

## 2. Статус-автомат робота

Робот (в смысле активного раннера) проходит состояния в зависимости от желаемого `robot.status`, исхода старта и терминации:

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
    ST --> BO : сбой старта → Finish(crashed)+scheduleRestart (дефер MarkError, t-37)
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

Легенда состояний:
- **не активен** — робот есть в реестре БД, но раннера в `active[]` супервизора нет.
- **starting / running** — подъём и штатная работа раннера.
- **stopping** — локальный teardown (желаемое перестало быть `running`).
- **backoff** — после краша/потери стрима ждёт авто-рестарта. На ретраях (пока бюджет N не исчерпан)
  `robot.status` остаётся `running` (дефера `MarkError`, t-37 R2/R6): пишется только `last_error`, желаемое
  состояние не «отравляется», reconcile-STOP не гасит работающий рестарт. Бюджет дозаправляется до N через
  `RestartStableTTL` стабильной работы (t-37 R4).
- **error** — лимит попыток авто-рестарта исчерпан; здесь (не на самом крахе) выполняется `MarkError`
  с реальной причиной и `robot.status` переходит в `error` — требуется вмешательство (t-37 R3).
- **terminated** — процессный graceful shutdown.

## 3. Lease-владение run'ами

Владение активным run'ом между процессами регулируется **lease** (см. [run-manager.md](run-manager.md), задача t-28):

- Процесс, стартующий робота, оформляет владение run'ом (пишет owner/heartbeat).
- Heartbeat обновляется, пока робот жив.
- Если процесс упал и не обновил heartbeat — другой процесс может **take-over** (перехватить run и продолжить торговлю).
- При старте процесс сверяет «застрявший» run (не завершён, no heartbeat) → `close-stuck` на рестарте.

## 4. Graceful shutdown

По сигналу (SIGINT/SIGTERM):
1. Контекст отменяется → `Supervisor.gracefulShutdown`.
2. Активные раннеры получают `Stop` с reason.
3. Данные Роботы: движок/фасад останавливают подписки, заявки не размещаются.
4. `Finish(stopped) + MarkTerminated` — БД фиксирует корректное завершение, чтобы при следующем старте не было «застрявших» run'ов.

## 5. Восстановление после рестарта

Восстановление создаёт новые components без старых in-memory maps и читает scoped durable identity.
Известная заявка представлена `KnownOrder`/`OrderRef`; source history сохраняет тип доказательства O/E.
Unresolved legacy не материализуется догадкой и запрещает новый effect до внешнего repair. Missing-config
terminal transition остаётся ответственностью t-61.

Полный порядок восстановления состояния (**restore**) — применим идемпотентно:

- **Позиции** — `PositionBook.Restore` загружает held-сегменты (`open|closing|opening`) по символам (см. [position-book.md](position-book.md)).
- **Заявки/филлы** — поток счёта (`OrderStreamProvider`) реплаит/снапшотит заявки, `OrderStreamHandler` атрибутирует по метке `robotID:positionID:side` (см. [order-management.md](order-management.md)).
- **Run** — владение переоформляется через lease.
- **Стратегия** — [WarmUp](engine.md) прогревает состояние на истории, чтобы робот «вспомнил» торговый день после закрытия окна старта (t-41).
