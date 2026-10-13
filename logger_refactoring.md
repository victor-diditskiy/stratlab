# Рефакторинг логирования: «Единый журнал» (П4)

## Контекст

Сейчас каждый робот создаёт собственный ротируемый логгер с именем файла от `rc.Name`
(`helper.NewRobotLogger` → `logs/<robot>.log`). На несколько роботов это один общий
процесс — но N логгеров/файлов на процесс. Цель «Единого журнала» (заметки п.5):

- один **процессный** логгер (ротация в файл + stdout);
- **все** записи любого компонента атрибутируются роботу через `robot_id` (+ `run_id`),
  а где есть символ — и `symbol` (П4);
- уровни и каталог логов выносятся в опции процесса/флаги (не в `rc.Name`).

## Иерархия логгеров

```
processLogger = base.With(app="robot", instance, version)   // корень, не атрибутирует робота
  ├─ loggers[robotID] = processLogger.With(robot_id, robot_name, symbol)  // PER-РОБОТ (derived, static)
  │     → engine, strategy, facade, bookSegment
  └─ shared singletons (Executor, AsyncBus, PositionBook-общий)
        → атрибуция из события/запроса/сегмента, НЕ через With
```

## Главное правило (критичный корнер)

**Статический `.With()` допустим ТОЛЬКО для per-роботных компонентов.**
`bookSegment` под это попадает: он создаётся методом `book.Segment(robotID)`,
правильный момент для производного логгера — там.

**Общим синглтонам (Executor, AsyncBus, PositionBook) `.With()` запрещён**: одна копия
на процесс, разовая приклейка robot_id при инициализации припишет все операции
последнему инициализированному роботу. robot_id обязан приходить из контекста:

- **AsyncBus** — уже берёт из `robotQueue.robotID` / `sig.RobotID` ✅ (правок не нужно);
- **Executor** — из `req.RobotID` / `req.RunID` (уже есть в `ExecutionRequest`);
- **bookSegment** — производный логгер при создании сегмента.

## Конкретные правки

| Файл | Что править | Как |
|---|---|---|
| `internal/trading_robot/executor/executor.go` | 4 лога: `duplicate execution request ignored`, `order placement failed`, `CRITICAL order placed but not persisted`, `order placed` | добавить `zap.String("robot_id", req.RobotID)`, `zap.String("run_id", req.RunID)` |
| `internal/trading_robot/position/book.go` | reject-логи: `open signal rejected`, `close signal rejected: no open position`, `position id mismatch` | robot_id из сигнала/сегмента |
| `internal/trading_robot/position/book.go` | `bookSegment` | `s.logger = book.logger.With(robot_id, robot_name, symbol)` в `Segment(robotID)` |
| `internal/trading_robot/position/facade.go` | `escalate()` — CRITICAL логи без robot_id | robot_id из `f.robotID` (или производный логгер фасада) |
| `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go` | логи `start/end window sma`, `koef computed`, `open skipped`, `last day of appeal`, `early close` | производный логгер стратегии (`logger.With(robot_id, run_id, symbol)`) |
| `internal/trading_robot/engine/engine.go` | все логи (`history loaded`, `handle candle`, ошибки) | производный логгер движка |
| `cmd/trading_robot/main.go` | роспись логгеров | собрать `loggers[robotID]`, передать в engine/strategy/facade |

Уже корректно (не трогаем): `signal published` в стратегии, логи AsyncBus, логи
состояний позиции в book (`position creating/opened/closed/failed`).

## Обработанные корнер-кейсы

1. `With()` на общих синглтонах → переведено на контекстный robot_id (Executor из `req`,
   AsyncBus уже из события) — случай, где «просто приклеить логгер» ломает атрибуцию.
2. Устаревший symbol при рестарте (задел B1, несколько роботов на процесс). Derived-логгер
   создаётся ПО РАЗУ и при смене robot-полей устареет. Абстракция строится на **контекстном
   robot_id**; derived-логгер — только оптимизация, не источник истины. На одном роботе риска нет.
3. Цепочка `onFatal → escalate`: фатальная ошибка воркера логируется в AsyncBus с robot_id,
   но эскалация владельца (`facade.escalate`) была без него — фиксируем обе стороны,
   чтобы «чей робот упал» не терялось.
4. Несовпадение `position_id` при отказе закрытия (самый «двухроботовый» корнер) —
   требует robot_id на reject-логе.
5. `request_id` как сквозной ключ через `ExecutionRequest`/`Result` — дополняет robot_id
   для сцепки, но не заменяет его для фильтрации по роботу.

## Доборы сверх П4

- **`run_id`** рядом с robot_id на всех записях цепи (сейчас только в `signal published`
  и создании позиции; executor персистит RunID в БД, но не логирует).
- **Раздельные уровни** `LOG_LEVEL_FILE` (info, ротация) vs `LOG_LEVEL_STDOUT` (debug).
- **Identity процесса**: `app=robot`, `instance`, `version` как базовые поля корня.
- **Аудит секретов**: запрет на логирование `FINAM_API_KEY`/token/account_id (сейчас ок —
  зафиксировать как правило).

## Открытые вопросы

1. Поле-ключ: `robot_id` (uuid) vs `robot_name` (читаемое). Предлагается **оба**:
   `robot_id` + `robot_name`.
2. Единый производный логгер на робота для всех его per-роботных компонентов ИЛИ
   отдельный на facade/сегмент? Предлагается **один общий** `loggers[robotID]`.
3. `symbol` в derived-логгере: брать из `robot.Symbol` раз (риск устаревания на рестартах)
   ИЛИ из свечи `latestCandle.Ticker` на каждой записи? Для корректности — **из свечи**,
   а `robot_name` — из конфига.
4. Стоит ли сводить `request_id`/`run_id` в единый TraceID (влияет на ELK/сбор логов)?
5. Где хранить маппинг робот→логгер: DI, main.go, или AsyncBus регистрирует логгер
   вместе с воркером (влияет на B1)?

## Верификация

Перед прогоном починить sandbox Bash (E2BIG из-за раздутого списка git-worktree):
`git worktree prune` / `git worktree remove <пути>` + перезапуск сессии.

Далее:
- `go build ./...`
- `go test ./internal/trading_robot/...`
- проверить, что в файле/stdout каждая запись несёт `robot_id` (и `run_id` где есть).
