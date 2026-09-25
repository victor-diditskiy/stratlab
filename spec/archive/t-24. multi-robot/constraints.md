# Ограничения: Multi-robot через супервизор (t-24)

_Дельтa ТОЛЬКО специфики задачи; базис и доменные контракты в skills НЕ дублируются и НЕ
переопределяются здесь._

## Базис (из skills, не переопределяется)
- Паттерны/ошибки (`pkg/errors`, wrap, sentinel) → `.claude/skills/core/code-style.md`
- Структура пакетов/паттерны cmd → `.claude/skills/core/skeleton.md`
- Тесты (testify, реальная БД за `TEST_DATABASE_URL`) → `.claude/skills/core/testing.md`
- Домены (контракты НЕ менять): [[async-bus]], [[trading-position]], [[trading-executor]],
  [[trading-strategy]] → их скилы. Меняются только точечные места, явно названные здесь (дедуп
  `addOpen`, recover в воркере, фасад-метрики), по факт-ceкции ниже.

## Специфика задачи

### Ключевые инварианты (дельта; ядро t-24)
- **Три уровня:** Engine — единственный длительноживущий per-робот компонент (горутина цикла цен);
  **Runner — НЕ горутина**, тонкий композиционный адаптер; **Supervisor** — processesый control-plane.
- **Per-робот ctx:** Runner владеет дочерним `childCtx,cancel` (от глобального ctx супервизора);
  **один и тот же** ctx → `engine.Run(ctx,…)` **и** `provider.Run(ctx,symbol,onLost)`. Рестарт = новый ctx
  для того же symbol (иначе «провайдер уже запущен»).
- **Строгий порядок реконсиляции per-робот:** teardown старого полностью завершён (cancel ctx +
  `facade.Stop()` + `provider.Stop(symbol)` + **дожидание наблюдателя**) ДО `provider.Run` нового.
- **Порядок старта Runner:** `SetRunID/SetExchange` → `Restore` → `facade.Start` (=`RegisterRobot` воркера)
  → `engine.Run` → наблюдатель `Errors()` немедленно → `provider.Run+Subscribe`. Ошибка любого шага =
  ошибка старта (`MarkError`, процесс жив).
- **Классификация терминаций:** (1) `errors.As(err,&BizStop)` → бизнес-стоп; (2) значение → краш;
  (3) закрытие без значения + отменённый ctx → штатный стоп. **`facade.Stop()` на любом стопе** (воркер
  AsyncBus живёт по глобальному baseCtx, гасится только через `UnregisterRobot`).
- **Контекст финализации graceful shutdown (фикс graceful-lease):** shutdown запускается по `ctx.Done()`
  — глобальный ctx УЖЕ отменён. Финализация run/статусов (`RunManager.Finish`/`MarkStopped`) и
  `Bus.Close` выполняются на `context.WithoutCancel(ctx)` (fctx): снята отмена, СОХРАНЕНЫ значения
  (GetTx в store читает транзакцию из значений — `context.Background()` нельзя). На отменённом ctx
  БД-финализация падает с `context canceled`, lease живых run'ов не релизится (lease_until остаётся в
  будущем) → после перезапуска `ErrLeaseHeld` («robot run held by another instance») до истечения
  lease-TTL. `Bus.Close` — тоже на fctx (`WithTimeout` от отменённого родителя стреляет мгновенно).
  Роботы, не уложившиеся в бюджет Graceful, финализируются `crashed`/`shutdown_timeout` — `FinishRun`
  сбрасывает `lease_until` в NULL (следующий инстанс захватывает сразу, шаг 1 `AcquireRun` зачищает
  NULL/истёкший lease); статус робота НЕ меняется (желаемое `running` подхватит рестарт).
  → R3.16, AC-HAPPY.8.
- **Желаемое состояние** = таблица `robots` (`running` → запустить; `pending_stop` → остановить→`stopped`;
  `stopped`/`error` → не запускать; **`terminated`** → процессный стоп, при перезапуске рантайма
  восстанавливается seed'ом в `running`). Активность — по реестру супервизора + терминальным событиям,
  а не по статусу БД (статус отстаёт).

### Структура (новые/изменяемые файлы)

#### Создать
- **ОБЯЗАН** `internal/trading_robot/supervisor/runner.go` — Runner (компоновщик без горутины): шаги
  старта из инварианта, `Stop(reason,err)`, `Errors() <-chan error`, атрибуты `RobotID/Symbol/RunID`;
  производный logger `With(robot_id,run_id,symbol)`; передаёт супервизору **reason** терминации
  (`lost`/`last_day`/`crash`/`stopped`) → R2.5-10, AC-HAPPY.3/5/16, AC-EDGE.13/18, AC-EDGE.12(контракт).
- **ОБЯЗАН** `internal/trading_robot/supervisor/supervisor.go` — Supervisor (control-plane): реестр
  `map[robotID]*runnerHandle` (состояния `starting/running/stopping/backoff/error`), цикл реконсиляции по
  тику; `startRobot`/`stopRobot`/`classify(err,ctx)`/`backoff`/C4; graceful shutdown (финализация на
  `context.WithoutCancel` — см. инвариант выше; `shutdown_timeout` для не уложившихся в бюджет);
  метрики control-plane.
  → R3, AC-HAPPY.3/6/7/8/9/10/14/15, AC-EDGE.1/4/11/14/15, AC-ERR.1-10.
- **ОБЯЗАН** `internal/trading_robot/engine/bizstop.go` — типизированный бизнес-стоп `BizStop`
  (единственный вид — последний день обращения `last_day`, НЕ `Kind`-агрегатор: отдельного бизнес-стопа
  «закрытие канала цен» нет), `errors.As(&BizStop)` — проверяется ПЕРВОЙ; контракт движка (Q7) — в текущем
  коде отсутствует (целевой). → R5.22, AC-ERR.2, AC-EDGE.6/12.
  *Уточнение (в ходе task-1.1/1.3):* `BizStop` живёт в пакете **engine**, а не supervisor — его генерирует
  движок, а supervisor уже импортирует engine (для `Engine`), иначе был бы цикл импортов. Supervisor
  распознаёт `errors.As(err, &engine.BizStop{})`.
- **ОБЯЗАН** `internal/trading_robot/supervisor/backoff.go` — in-memory экспоненциальный backoff
  (`restart_backoff_step/max/limit`), сбрасывается при рестарте процесса; исчерпание лимита → `error`
  без авто-рестарта. → R7.31, AC-HAPPY.9/10, AC-ERR.8.
- **ОБЯЗАН** `internal/trading_robot/supervisor/strategy_factory.go` — **задел-фабрика** стратегий:
  `map[StrategyType]func(...)` (дешёвый map), сейчас один тип `FuturesSimpleConfig`; детали — Задача 5.
  → R2.5, R1.4.
- **ОБЯЗАН** `internal/config/supervisor.go` — файл блока `supervisor:` с дефолтами (`interval_reconcile`,
  `restart_backoff_step/max/limit`). **Блок `health:` (пороги staleness/ready) — в t-26.** → R7.31/32, AC-HAPPY.18.
- ~~`internal/health/`~~ (`HealthRegistry`) и ~~`supervisor_metrics.go`~~ (control-plane коллекторы) —
  **создаются в t-26** (перенесены из t-24, см. t-26 §7); в t-24 новые коллекторы/хелсчеки не добавляются.

#### Изменить
- **ОБЯЗАН** `internal/trading_robot/engine/engine.go` —
  - интерфейс `Engine` + `SendPrice(ctx context.Context, *store.PriceCandle)` (реализует
    `RealtimePriceSubscriber` провайдера) — Runner подписывает движок интерфейсно; → R2.9, AC-HAPPY.4.
  - **типизированный бизнес-стоп**: `last_day` (последний день обращения) возвращается как `BizStop`-ошибка
    в `errCh` (НЕ пустое закрытие, НЕ краш); `errors.As(&BizStop)` — см. bizstop.go. («Закрытие канала цен»
    бизнес-стопом НЕ является — потеря цен через `onLost`, reason-контракт.) → R5.22, AC-ERR.2, AC-EDGE.6/12.
  - **хелс-снимок движка — интерфейс-задел** (свежесть цен/`lastProcessedAt`, живость цикла/решений);
    наблюдаемость поверх снимка (`HealthRegistry`, `robot_ready`, staleness) — в t-26 → R6.28, AC-HAPPY.12.
  - ДОПУСТИМО recover на границе `run()` (паника-политика A) + `defer unlock`. → R5.23/24, AC-EDGE.8/ERR.3.
- **ОБЯЗАН** `internal/trading_robot/robot_service.go` — добавить `ListRunning()` (чтение желаемого
  состояния) + mapper `store.Robot→RobotConfig`; `EnsureRunning` НЕ перезаписывает `stopped`/`error`/
  `pending_stop` на `running` (вопреки upsert `CreateOrGetByName`, robot_store.go:60-71).
  ИСКЛЮЧЕНИЕ (доработка): **`terminated` НЕ является stop-статусом** — при seed он восстанавливается
  в `running` через `CreateOrGetByName` (процессный стоп по сигналу ≠ ручному; перезапуск рантайма
  возобновляет роботов). → R3.12, R4.18, AC-HAPPY.2/17, AC-ERR.7.
- **ОБЯЗАН** `internal/price/provider/realtime_provider.go` (t-25, точечно):
  - `dispatchBar` сверяет полную идентификацию (`Ticker` **+** `SecurityBoard`/MIC), не только Ticker;
  - `Stop(symbol)` **дожидается** отвязанного ctx-наблюдателя (WaitGroup/канал) — закрывает гонку рестарта;
  - передача `onLost`-причины (reason) в Runner/супервизор (см. инварианты);
  - перевод `stdlib log.Printf` на процессный zap-логгер → R6.20/29, AC-HAPPY.4, AC-EDGE.3/5/12/17.
- **ОБЯЗАН** `internal/trading_robot/position/book.go` — `addOpen` дедуп по `positionID` (идемпотентный
  повторный `Restore` в переживающий сегмент; сейчас `append` без дедупа, book.go:428-434).
  → AC-EDGE.16, AC-HAPPY.16.
- **ОБЯЗАН** `internal/events/async_bus.go` — recover на границе воркера (`defer unlock`) — паника C
  per-робот → эскалация `onFatal`, не смерть процесса. → R5.23, AC-ERR.3/4/8.
- ~~`internal/trading_robot/position/facade.go` (robotID-атрибуция фасад-метрик, M2)~~ — **в t-26**;
  в t-24 сигнальные/исполнительные метрики НЕ атрибутируются (M2/унификация — Задача 6/t-26).
- **ОБЯЗАН** `cmd/trading_robot/main.go` — Bootstrap: build общего слоя один раз → `Supervisor.Run(ctx)`;
  seed `config/robot/*.yaml` (glob) через `EnsureRunning`; `SIGINT/SIGTERM` → graceful через супервизор;
  сохранить существующий `/metrics` (не ломать); убрать односимвольный hardcode шагов.
  **`/healthz`/`/readyz`/`/health/robots` в тот же mux — в t-26.**
  → R4.17/18/19/20, R6.26, AC-HAPPY.1/2/8/11, AC-EDGE.2/9/14/15.
- **ОБЯЗАН** `internal/di/container.go` — сборка `Supervisor`, `HealthRegistry` (агрегат), seed-ридер
  желаемого. → AC-HAPPY.1.
- **ОБЯЗАН** `internal/monitoring/metrics.go` — **обратная совместимость:** существующие `/metrics`
  (promhttp), recorder-метрики и БД-gauge'ы продолжают работать в том же `reg` и НЕ переименовываются;
  регистрация остаётся уникальной (без паники дублей). **Добавление control-plane/robot-коллекторов,
  M2, `robot_panic_total`/`shared_panic_total` — в t-26** (унификация имен/лейблов существующих метрик —
  Задача 6, вне t-24). → R6.26/30, AC-HAPPY.11.

### Компоненты (ключевые интерфейсы)
- `engine.Engine` → `Run(ctx, symbol) <-chan error` + `SendPrice(ctx, *store.PriceCandle)` (реализует
  `provider.RealtimePriceSubscriber`).
- `Strategy` — контракт из trading-strategy (HandleCandle НЕ меняется); добавляется только фабрика-задел.
- `Runner` — поля: `robotID`, `symbol`, `runID`, `childCtx/cancel`, ссылки на общий слой (фасад, движок,
  провайдер, logger). Методы: `Start`, `Stop(reason,err)`, `Errors()`, геттеры. НЕ пользуется
  `RobotService`/`RunManager` — получает готовые `robot`+`runID` от супервизора. Метрик не эмиттит.
- `Supervisor` — реестр `map[robotID]*runnerHandle` + `ErrCh`-мультиплексор потерь/крашей; цикл
  `reconcile` (тик `interval_reconcile`): read желаемого → start/stop/classify/backoff; C4; graceful.
- `BizStop` — типизированный бизнес-стоп движка (последний день обращения), `errors.As`-совместимый
  (`Reorder`/`Cause` via `pkg/errors`); единственный вид `last_day`, без поля `Kind`.
- ~~`HealthRegistry`~~ (`RegisterRobot`/`UnregisterRobot`/`SetReady`, `robot_ready`) — **в t-26.**

Наблюдаемое состояние супервизора, к которому в t-26 подключатся коллекторы/хелсчеки (не реализуется как
метрики в t-24): фазы ЖЦ (`created/running/stopping/stopped/crashed/lost`) в реестре; желаемое `running` из
`robots` vs активные в реестре (для `trading_robots_active`/`desired_running`); backoff-состояние. В t-24 это
внутреннее состояние супервизора без экспорта в Prometheus.

### Метрики — перенесены в t-26
Точный контракт новых коллекторов (`trading_robots_*`, `supervisor_*`, `robot_panic_total`,
`shared_panic_total`, backoff/start/stop/crash, ценовые `price_stream_*`) и их регистрация (однократно
в `reg`, кардинальность лейблов `robot`/`symbol` — ограничена числом роботов/символов) — **в t-26**
(см. t-26 §3/§7). В t-24 по метрикам остаётся только **обратная совместимость**: существующие
`/metrics`/recorder-метрики/БД-gauge'ы продолжают работать и НЕ переименовываются (R6.26).

### Тестирование
- Supervisor — **unit на фейках**: фейковый Runner/сервисы (fake robotService, runManager, провайдер),
  НЕ реальная БД (кроме явно указанного). Покрыть по AC: reconшения (HAPPY.3/14/15, EDGE.1/11/14),
  классификация (ERR.1/2, EDGE.6/12), backoff (HAPPY.9/10, ERR.8), C4 (HAPPY.6, EDGE.14), graceful
  (HAPPY.8, EDGE.9 — incl. финализация на отменённом ctx и `shutdown_timeout` для не уложившихся
  в бюджет), гонки (EDGE.3/13/18).
- Seed/EnsureRunning — integration с реальной БД (AC-HAPPY.1/2/17, EDGE.2/14).
- Движок — unit: типизированные стопы (`errors.As`), SendPrice, дедлок наблюдения; integration last_day.
- Провайдер — integration рестарт/onLost (EDGE.3/5/17), unit Ticker+MIC (HAPPY.4).
- Книга/воркер — unit: дедуп `addOpen`/Restore (EDGE.16), recover (EDGE.8, ERR.4).
- Хелсчеки (HTTP-хендлеры `/healthz`/`/readyz`/`/health/robots`) и новые метрики (unit `reg.Gather()` без
  дублей) — **в t-26** (AC-HAPPY.12/EDGE.9/15, HAPPY.11).
- Обратная совместимость метрик — unit/integration: существующие `reg`/`/metrics` в `main.go`/Bootstrap не
  падают на дублях и НЕ переименованы (HAPPY.11).

### Грабли (специфика t-24)
- НЕ держать в Runner/Супервизоре per-роботного исполнения поверх сети/БД дольше короткой критической
  секции; супервизор НЕ владеет позицией/заявками — только ЖЦ.
- НЕ вводить per-(account,symbol) партиции в книге (Q1) — только per-робот сегмент (async-bus/trading-
  position контракты).
- НЕ удалять синхронную `InMemoryBus` — нужна бектесту `cmd/strategy_comparison_tests`.
- НЕ переименовывать существующие recorder-метрики в `trading_*` здесь — это Задача 6 / t-26 (вне T-24).
- НЕ добавлять новые коллекторы/хелсчеки в t-24 — весь слой метрик/хелсчеков перенесён в **t-26**
  (кроме интерфейса хелс-снимка движка, который остаётся заделом в t-24).
- `Executor.seen` (неограничен) — Задача 7, вне T-24; partial fill — вне scope (AC-EDGE.19).
- НЕ использовать `RobotService.MarkStopped` внутри `Runner.Stop` — Stop только локальный teardown,
  финализацию (`Finish`+`MarkStopped/MarkError`) делает супервизор (R2.6/R3).

## Область изменений
**Создать:** `internal/trading_robot/supervisor/` (runner.go, supervisor.go, backoff.go,
strategy_factory.go + тесты); `internal/trading_robot/engine/bizstop.go` (в пакете engine — контракт
бизнес-стопа движка, см. примечание выше); `internal/config/supervisor.go` + тесты; `config/robot/*.yaml`
(seed-конфиги). ~~`internal/health/`~~, ~~`supervisor_metrics.go`~~ — в t-26.

**Изменить:** `internal/trading_robot/engine/engine.go`; `internal/trading_robot/robot_service.go`;
`internal/price/provider/realtime_provider.go`; `internal/trading_robot/position/book.go`;
`internal/events/async_bus.go`; `internal/monitoring/metrics.go` (только обратная совместимость);
`internal/di/container.go`; `cmd/trading_robot/main.go`. ~~`internal/trading_robot/position/facade.go`
(M2)~~ — в t-26.

**Не трогать:**
- `internal/trading_system/*` — торговые системы/их конфиги вне scope T-24 (используются только как
  тип `FuturesSimpleConfig`).
- `internal/events/InMemoryBus` — бектестовый харнесс, не удалять.
- Контракты `Strategy.HandleCandle`, `Executor.Place` (включая `!error`), гейты `bookSegment` —
  зафиксированы доменными skills, НЕ менять.
- Полная унификация имен/лейблов существующих метрик (`trading_*`) — Задача 6; очистка `Executor.seen` —
  Задача 7 (обе вне T-24).
- **Слой метрик/хелсчеков (`internal/health/`, control-plane коллекторы, M2 в `facade.go`)** — в t-26:
  в t-24 их доработка НЕ производится (остаются только обратная совместимость `/metrics` и задел
  интерфейса хелс-снимка движка).
