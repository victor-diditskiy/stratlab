# Core skill: Logger (zap)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [observability/r01](../../../spec/contracts/observability/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-09-09_

## Библиотека и файлы
- **uber-go/zap** + **lumberjack.v2** (ротация). Везде голый `*zap.Logger`, своей обёртки-типа нет.
- `internal/trading_robot/helper/rotating_logger.go` — фабрика логгеров (мультивывод stdout+файл, ротация).
- `internal/trading_robot/helper/ordered_core.go` — кастомный `zapcore.Core` (orderedCore) с фиксированным порядком полей.
- `internal/di/robot_process.go` (`NewProcessLogger`) — процессный логгер: `LOG_DIR/process.log`, один на процесс.

## Порядок полей в лог-записи (fixed, orderedCore)
```
ts, level, robot_id, run_id, request_id, <остальные поля в порядке появления>, caller, message
```
- Порядок обеспечивает `orderedCore` (не `zapcore.NewCore`) — менять энкодер нельзя, сломается порядок.
- Priority-ключи `robot_id`, `run_id`, `request_id` заданы в `priorityLogKeys` (ordered_core.go). Новый приоритетный ключ → добавить туда.
- `stacktrace` пишется после `message` (как в zap по умолчанию).

## Использование
- Базовый логгер создаётся один раз: `helper.NewRobotLogger(helper.LogConfig{...})` (JSON, lumberjack, stdout+файл).
- Per-робот атрибуция через **derived-логгеры**: `logger.With(zap.String("robot_id", id), zap.String("run_id", runID))`.
- `.With(...)` допустим ТОЛЬКО в per-роботных компонентах (Runner, фасад позиций, стратегия, engine). Общим синглтонам процесса (Executor, AsyncBus, PositionBook) `.With(robot_id)` **запрещён** — все операции приписались бы последнему инициализированному роботу; robot_id/run_id/request_id берутся из события/запроса per-call.
- `request_id` — per-call поле из `uuid` события (не в With).
- Nil-guard: если логгер не передан — `zap.NewNop()`.

## Соглашения
- Ключи полей — snake_case строковые литералы (`robot_id`, `run_id`, `request_id`, `symbol`); констант для ключей нет.
- Формат — JSON (`EncodeTime: ISO8601TimeEncoder`, `EncodeLevel: lowercase`), caller — short (`file:line`).
- В тестах логгер подменяется `zap.NewNop()`; для проверки формата/порядка полей — тесты в `helper/rotating_logger_test.go` (чтение строки + `json.Decoder` по токенам).
- Не логировать секреты (`FINAM_API_KEY`, token).

## Важно знать про zap (при отладке вывода)
- Стандартный `zapcore.jsonEncoder.EncodeEntry` жёстко фиксирует порядок: `level → ts → name → caller → message → with-поля → per-call поля → stacktrace`; кастомный порядок полей через `EncoderConfig` задать нельзя.
- Context-поля (`With`) сериализуются в буфер энкодера в момент `With` — их нельзя переупорядочить в `EncodeEntry`.
- `EncodeEntry` возвращает буфер с `}` + `\n` в конце — при ручной склейке обрезайте `\n` (`TrimNewline`).
