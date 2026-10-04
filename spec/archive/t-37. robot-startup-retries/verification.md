# Верификация: robot-startup-retries — единый бюджет N ретраев + дефер MarkError (t-37)

Статус: ГОТОВО К РЕАЛИЗАЦИИ
Проблем: 0 блокеров, 0 важных, 1 минор

## Проверка против кода (свежий срез, текущая ветка master)

Ключевые утверждения и ссылки спецификации подтверждены фактическим кодом:

- **Root-баг подтверждён (R1/R9).** `onTerm` при `ReasonLost/ReasonCrash` (`supervisor.go:733-741`) сейчас
  вызывает `MarkError(status→error)` и только потом `scheduleRestart`. Это отравляет `desired` в БД
  (`status=error`), а reconcile-STOP (`supervisor.go:444-477`) на следующем тике гасит уже поднявшегося
  робота: `desired[r].Status != running` для активного handle → `Stop(ReasonStopped)` + `delete(pending)`.
  Ретрей-цепочка умирает на первом успешном рестарте. Дефер `MarkError` (наследие: status=running весь ретрай)
  делает STOP'овский цикл пустым по построению — R9 корректен, guard reconcile-STOP не нужен.
- **Перенос `MarkError` в исчерпанную ветку `scheduleRestart` (`supervisor.go:764-789`, ветка лимита 768-784)** —
  фактическая точка существует; сигнатура `scheduleRestart(robot *store.Robot)` требует расширения причиной →
  как заявлено в R2/constraints.
- **`failStart` (`supervisor.go:653-678`)** — уже `finishRun(crashed)+MarkError+scheduleRestart`; общий
  хелпер дефер-финализации с `onTerm` реализуем с минимальным рефакторингом (R2).
- **Bounded-семантика `RestartBackoff.Next()` (`backoff.go:37-59`)** — `limit` = макс. последовательных
  crash-рестартов; `allow=false` при `consecutive >= limit`. Сброс только `Reset()` (`backoff.go:62`) на
  fresh-старте (`startRobot`, `supervisor.go:614-616`) и `stopped/last_day`. Дозаправка по T — новое поле
  `lastCrash` + метод сброса счётчика; точки для J.30/часов `deps.Now` присутствуют (R4).
- **`lease_lost` (`supervisor.go:743-751`)** — Finish(crashed, lease_lost) без MarkError/backoff, `desired`
  остаётся running → AC-EDGE.4 не изменяет существующее.
- **Отмена `pending` по `stopped/pending_stop` (`supervisor.go:479-490`)** — существует, сохраняется (R9/G-1).
- **Метрики.** В `supervisor_metrics.go` уже есть `trading_robot_restart_total` (restartTotal),
  `trading_robot_restart_backoff_seconds` (restartBackoff), `ResetActiveDesired`/`ClearRobot` (J.30).
  `trading_robot_errored_total{robot}` — в `TradingRecorder.RobotErrored` (`metrics.go:266`, имя на :353),
  эмитится через `ErroredHook` (существующий путь в `scheduleRestart`). Новые `in_retry`/
  `retry_budget_remaining` + методы `SetInRetry/SetRetryBudget` — добавление в интерфейс `supervisorMetrics`
  (`supervisor.go:97-110`), `nopSupervisorMetrics` и тестовый `spyMetrics` (controlplane_metrics_test.go) —
  реализуемо.
- **`/readyz` не гейтится роботами (R8).** `health_registry.go` — нет `RobotsStableOK/SetRobotsStableOK`;
  файл не меняется (constraints это фиксируют). AC-HAPPY.8 корректен.
- **Store `UpdateLastError`.** Прямого метода нет; `RobotStore` имеет `UpdateStatus(ctx,id,status,msg)`
  (`robot_store.go`), `RobotService.MarkError` (`robot_service.go:93`) пишет status+last_error. Точечный
  `UpdateLastError` (только `last_error`, без status) — новая реализация; добавление в интерфейс `RobotState`
  (supervisor.go:57-68) + `RobotService` + фейки, как заявлено (R6, constraints).
- **Логи «не запускается».** `supervisor.go:429` (Warn reconciliation) и `di/robot_process.go:~567` (seed Warn)
  имеют `robot *store.Robot` с полем `LastError` — логгерное добавление `zap.Stringp("last_error", …)`
  тривиально, AC-HAPPY.9/AC-ERR.4 (R10).
- **Конфиг.** `config/supervisor.go` — `RestartBackoffLimit/Step/Max` (raw + ApplyYAML + Validate) на месте;
  добавить `RestartStableTTL` (≥0/-1 → 60м) в `Validate` — backward-compat, не ломает существующие ключи (R11).

## Проблемы

### МИНОР: AC-HAPPY.5 формулировка «ровно после N неудач» расходится с точной семантикой `Next()`
Где: acceptance_criteria.md, AC-HAPPY.5 (требование R5/R11)
Проблема: существующая семантика `RestartBackoff` — `limit` = макс. **последовательных crash-рестартов**:
`Next()` отдаёт `allow=true` N раз (сопутствующий счётчик consecutive растёт до N), парковка наступает когда
очередной крах приходит при `consecutive == limit` (т.е. на (N+1)-й неудаче после N разрешённых рестартов).
Формулировка AC-HAPPY.5 «N-й аварийный терм подряд … → MarkError» можно прочесть как «парковка на N-й
неудаче», что на единицу отличается. Якорь N=0 (AC-EDGE.5: каждый крах → park сразу, `consecutive=0>=0`) —
консистентен с существующим кодом, т.е. фактическое значение «>= N сrash-рестартов подряд → парковка».
Решение: уточнить AC-HAPPY.5/AC-EDGE.8/R5 формулировкой «N разрешённых авто-рестартов подряд, парковка на
неудаче при `consecutive == restart_backoff_limit` (N+1-я последовательная неудача; при N=0 — первая же)»,
зафиксировав соответствие существующей `RestartBackoff.Next()`. Кода это не меняет — только однозначность
трактовки для impl-агента и тестов. **Исправлено** в requirements.md (R5) и acceptance_criteria.md
(AC-HAPPY.5, AC-EDGE.8).

### Проверено — снят (ложное срабатывание): ссылки proposal.md точны
Первоначально помечался как минор «ссылка `engine.go:258-277` устарела». Повторная сверка по текущему срезу:
блок ретрая getHistory/GetTime с эскалацией в `errChan` действительно находится в `engine.go:258-277` (якоря
на 258/265/269/276); `supervisor.go:737` (MarkError onTerm) и `:674` (failStart), `:444-477` (reconcile-STOP),
`:723-731` (stopped), `runner.go:254` (Start вернул nil после запуска движка) и `:411-419` (observe) — все
совпадают. Проблемы нет; из перечня удалено.

## Чеклист

- ✓ Полнота: каждый AC имеет стратегию теста (unit на фейках супервизора с управлением `deps.Now` /
  store-integration `UpdateLastError` / health_registry); все ERR (AC-ERR.1-4) и EDGE (AC-EDGE.1-8) описаны
  с КОГДА/ТОГДА/ДОЛЖЕН и явными путями кода.
- ✓ Согласованность requirements↔AC↔constraints: дефер/перенос MarkError/общий хелпер (R2↔AC-HAPPY.1/3/5↔constraints),
  единый бюджет без фазового маркера (R1↔AC-HAPPY.1/2↔constraints), T-дозаправка (R4↔AC-HAPPY.4/EDGE.1),
  readyz не гейтится (R8↔AC-HAPPY.8↔constraints «health_registry не меняется»), N=0 (R11↔AC-EDGE.5). Противоречий нет.
- ✓ Реализуемость: ограничения конкретны (файл/метод/интерфейс), циклических зависимостей нет
  (store/monitoring/config не зависят от supervisor), выхода за сервис нет (только PostgreSQL — существующий store).
- ✓ Тестируемость: условия успеха/провала однозначны; часы `deps.Now` для T-логики; фейк `RobotState` для
  ошибок БД (AC-ERR.1/2); `spyMetrics` для новых gauge (AC-HAPPY.7/EDGE.7); owner-guard (AC-ERR.3) —
  существующая регрессия t-30.
- ✓ Совместимость с skills: constraints не противоречат code-style/skeleton; добавление методов в интерфейсы
  (supervisorMetrics, RobotState) требует правки тестовых фейков — заявлено в constraints.
