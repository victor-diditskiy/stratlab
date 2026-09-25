# t-28. instance-lease — защита от двух рантаймов на одних роботов (lease/ttl + take-over)

Статус: PROPOSAL (не в работе)
Источник: аудит t-24 (2026-09-09) — «защиты от повторного запуска рантайма нет».
Закрывает: бэклог-пункт 2 (stuck-sweep) — per-robot зачистка при Acquire + глобальный sweep
истёкших lease раз в тик (§5.7); пункт 1 (in-flight) — частично, только владение run'ом
(не персистентность in-flight ордеров — это t-27).

---

## 1. Проблема

Желаемое состояние роботов — строка в БД (`robots.status = running`), которую читает реконсиляция
каждого рантайма (`supervisor.go: reconcile → deps.Robots.ListRunning`). При старте второго процесса:

1. `SeedRobots` → `EnsureRunning` саморегистрирует роботов по name: уже существующие в `running`
   не меняются (stop-статусы не воскрешаются, `robot_service.go:52-54`); в сценарии дублирования
   рантаймов роботы у первого в `running` — у второго тоже;
2. первая реконсиляция второго рантайма: `ListRunning` вернёт роботов, in-memory реестр `active`
   пуст → `reconcile` Часть A (`supervisor.go:280-295`) вызывает `startRobot` для **каждого**;
3. два процесса торгуют одними роботами параллельно: дубли ордеров, две книги на одну позицию,
   рассинхрон БД↔брокер.

В коде нет ни pg advisory lock, ни маркера владения, ни lockfile. Внутри одного процесса защита
есть (одногорутинный control-plane + реестр `active`), между процессами — нет.

Дополнительный дефект, закрываемый той же механикой: если процесс упал жёстко (SIGKILL),
`running`-run висит в БД вечно — `CloseStuckRuns` вызывается только в `StartRun`
(`run_manager.go:26`, см. бэклог-пункт 2).

## 2. Цели / не-цели

**Цели**
- G1. Второй рантайм НЕ поднимает робота, чей живой run принадлежит живому первому (защита от дубля).
- G2. Честный take-over: смерть первого процесса (краш/SIGKILL/сетевой разрыв) обнаруживается за
  конечное время (≤TTL), робот перезапускается вторым рантаймом; «мертвый» run финализируется с
  exit_reason=`lease_expired`.
- G3. Stuck-sweep: orphaned живой run с истёкшим lease зачищается — per-robot при Acquire (§5.2)
  и глобально раз в тик реконсиляции (§5.7); зомби не копятся в `CountByStatus('running')`.
- G4. Владелец видим в БД в любой момент (отладка «кто держит робота»), включая историю
  (owner_instance НЕ обнуляется при финализации, §5.6).

**Не-цели**
- Персистентность in-flight ордеров (pgqueue/outbox) — t-27; take-over восстанавливает робота из
  состояния БД, как обычный рестарт.
- Бесшовный take-over без окна простоя: окно до TTL приемлемо (движок минутных свечей).
- Защита общих ресурсов процесса (порт /metrics) — process-level lock (бывш. §8) вынесен в бэклог:
  он убивает валидный сценарий разделения роботов по процессам (7.1), решение — уровень t-24
  multi-robot, см. §8.
- Метрики конфликта владения (`trading_robot_lease_conflict_total`, MetricsRecorder в SupervisorDeps) —
  другая задача; конфликт виден в rate-limited Warn-логе (§6.3).

## 3. Рассмотренные альтернативы

| Вариант | Плюсы | Минусы | Решение |
|---|---|---|---|
| **A. pg advisory lock** (session-level по robot_id) | минимум кода; lock умирает с соединением | сессионные локи хрупки с пулом соединений (нужно выделенное соединение per-robot на всё время жизни робота); владелец невидим в БД; take-over = ручной цикл переподключения | отклонён |
| **B. lockfile/pidfile** | тривиально | не работает между хостами/k8s-нодами; stale-файлы; нет per-robot гранулярности | отклонён |
| **C. Lease/ttl в robot_runs** (плоский SQL) | владелец виден в БД (G4); работает с пулом; take-over = условный UPDATE; попутно stuck-sweep (G3); частичный unique index даёт жёсткую гарантию | миграция + heartbeat-механика | **выбран** |

## 4. Схема данных

### 4.1 Миграция (goose)

`migrations/20260910000001_add_robot_run_lease.sql`:

```sql
-- +goose Up
-- +goose StatementBegin
ALTER TABLE public.robot_runs
    ADD COLUMN owner_instance text,
    ADD COLUMN lease_until    timestamptz;

-- Жёсткая гарантия «не более одного живого run на робота»: даже гонка двух
-- рантаймов не создаст второй активный run (вставка упадёт с unique_violation).
-- ВАЖНО: перед созданием индекса — разовая зачистка дублей. Баг, который закрывает
-- эта задача, мог уже оставить несколько живых run'ов одного робота — на грязных
-- данных CREATE UNIQUE INDEX упадёт. Зачистка заодно закрывает stuck-sweep при деплое.
UPDATE public.robot_runs
SET status = 'crashed', exit_reason = 'pre_lease_cleanup', finished_at = now()
WHERE status IN ('started', 'running');

CREATE UNIQUE INDEX robot_runs_one_live_per_robot
    ON public.robot_runs (robot_id)
    WHERE status IN ('started', 'running');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS public.robot_runs_one_live_per_robot;
ALTER TABLE public.robot_runs
    DROP COLUMN IF EXISTS lease_until,
    DROP COLUMN IF EXISTS owner_instance;
-- +goose StatementEnd
```

Формат — по конвенции репозитория: `StatementBegin/StatementEnd`, схема `public.`
(как в `20260826000002_create_robot_runs.sql`, `20260831000001_add_position_status.sql`).

Примечания:
- колонки nullable — **откат безопасен**: код без lease-полей деградирует к текущему поведению
  (защиты нет, но ничего не ломается); предсуществующие финализированные run'ы получают NULL.
- `lease_until` обнуляется при финализации run'а (см. §6.4) — индекс смотрит только на статус,
  но NULL-lease у живого статуса после миграции значит «lease-legacy»: treated as expired
  (см. §5.2 Acquire, шаг 1).

### 4.2 Модель

`internal/store/robot_run.go` — добавить поля:

```go
type RobotRun struct {
    // ... существующие поля ...
    OwnerInstance *string    // идентификатор рантайма-владельца ("<uuid>@<host>:<pid>"); NULL у старых/финализированных
    LeaseUntil    *time.Time // до какого момента продлена аренда (по часам БД); NULL — неleased/финализирован
}
```

`robotRunColumns` и `robotRunScan` (`robot_run_store.go:29-44`) дополняются двумя колонками.

## 5. Протокол

### 5.0 Ключевой принцип: единые часы БД

Рантайм **никогда** не сравнивает свои часы с `lease_until`. Все решения «истёк ли lease» принимает
SQL-предикат `lease_until < now()` с часами PostgreSQL. Это исключает класс проблем рассинхрона
часов хостов (NTP-скачки, паузы VM): все рантаймы спорят об аренде в одной системе отсчёта.

### 5.1 InstanceID

Генерируется один раз в `BuildRobotProcess` (`internal/di/robot_process.go`) и проводится в
`SupervisorDeps.InstanceID`:

```go
func newInstanceID() string {
    host, _ := os.Hostname()
    return fmt.Sprintf("%s@%s:%d", uuid.NewString(), host, os.Getpid())
}
```

Формат `<uuid>@<host>:<pid>`: uuid — уникальность даже при рестарте процесса на том же хосте
(два «поколения» одного рантайма — разные владельцы), host/pid — только диагностика в логах/БД.

### 5.2 Acquire — атомарный захват run'а

Единственная точка старта run'а — `RunManager.StartRun` → новый метод
`RobotRunStore.AcquireRun(ctx, robotID, ownerInstance string, leaseTTL time.Duration)`.
Заменяет пару `CloseStuckRuns + CreateRun` (текущие `robot_run_store.go:133-147, 47-60`).
Три шага в **одной транзакции**:

```sql
-- (1) stuck-sweep (G3): живой run с истёкшим lease — финализируем честно.
UPDATE robot_runs
SET status = 'crashed', exit_reason = 'lease_expired',
    finished_at = now(), lease_until = NULL
WHERE robot_id = $1
  AND status IN ('started', 'running')
  AND (lease_until IS NULL OR lease_until < now());   -- NULL = legacy/сломанный lease → тоже мёртв

-- (2) захват: вставка нового run с lease (по часам БД!).
-- lease-режим ВЫКЛЮЧЕН (leaseEnabled=false, §6.3): вместо lease-параметров
-- вставляется (NULL, NULL) — иначе run с lease, который никто не продлевает
-- (heartbeat выключен), умрёт через TTL. ОДИН путь кода, разница — только в данных.
INSERT INTO robot_runs (robot_id, status, started_at, owner_instance, lease_until)
VALUES ($1, 'started', now(), $2, now() + make_interval(secs => $3))
-- частичный unique index robot_runs_one_live_per_robot:
--   живой run соседа → unique_violation (SQLSTATE 23505)

-- (3) RETURNING id, started_at — как в текущем CreateRun.
```

Два исхода:

| Исход | Код | Дальнейшее |
|---|---|---|
| Успех | run захвачен, lease до `now()+TTL` | старт как сейчас (runner.Start → MarkRunning) |
| `unique_violation` (23505) | у **живого** соседа неистёкший lease | sentinel `store.ErrLeaseHeld` (см. §7.1) — робот НЕ стартует |

Важно: различение unique_violation по `errors.As(err, &pq.Error{Code: "23505"})` (драйвер
`lib/pq`, go.mod:16). Другие ошибки — обычный сбой (retry следующим тиком).

Выбор make_interval вместо арифметики на стороне Go: lease ставится часами БД, а не хоста —
принцип §5.0 соблюдён уже в точке записи.

Отличие от прежнего `CreateRun`: `metadata` не вставляется — на реальном пути она и так nil
(`run_manager.go:29` создаёт run без Metadata). Если когда-нибудь понадобится metadata на
реальном пути — добавить параметр в AcquireRun.

### 5.3 Heartbeat — продление lease

Каждый тик реконсиляции супервизор продлевает lease всех своих активных run'ов **одним** запросом:

```sql
UPDATE robot_runs
SET lease_until = now() + make_interval(secs => $1)
WHERE owner_instance = $2
  AND status IN ('started', 'running')
  AND id = ANY($3)          -- pq.Array: id активных run'ов этого рантайма
RETURNING id;               -- ВАЖНО: какие именно продлились (см. §5.4)
```

- Метод `RobotRunStore.RenewLeases(ctx, ownerInstance string, ttlSec int, runIDs []string) ([]string, error)`.
- Возвращает **список продлённых id**, а не счётчик: супервизору нужно знать, КАКИЕ run'ы
  потеряны (§5.4), по одному числу это не вывести.
- Стоимость: один UPDATE на тик (интервал 2s — копейки). Оптимизация «раз в N тиков» не нужна в v1.
- Место в коде: начало `reconcile` (`supervisor.go:226`), после чтения желаемого состояния,
  по списку `runID` из `s.active`. При `len(active)==0` — не вызывается.
- Возврат не содержит какой-то из переданных id → этот run потерян (зачищен/захвачен) → §5.4.

### 5.4 Обнаружение потери lease (проверка валидности своей аренды)

Heartbeat-запрос возвращает список продлённых id (§5.3). Для каждого активного run'а, НЕ вошедшего
в обновление, супервизор останавливает робота:

```go
renewedSet := make(map[string]struct{}, len(renewed))
for _, id := range renewed {
    renewedSet[id] = struct{}{}
}
if len(renewedSet) < len(runIDs) {
    for _, h := range s.active {
        if _, ok := renewedSet[h.runID]; !ok {
            h.runner.Stop(ReasonLeaseLost, ErrLeaseLost) // «наш run уже не наш» (onTerm без MarkError/backoff, §5.4)
        }
    }
}
```

Смена владельца / исчезновение строки = внешний захват или зачистка → лечим локальным stop'ом,
не торгуем на чужой аренде. Терминация классифицируется НОВЫМ reason'ом **`ReasonLeaseLost`**
(НЕ общий `ReasonLost` — потеря ценового стрима, тот остаётся с MarkError+backoff):

onTerm(ReasonLeaseLost): `Finish(crashed, exit_reason='lease_lost')` + **повтор Acquire на
следующем тике**. Намеренно БЕЗ MarkError и БЕЗ scheduleRestart (backoff-бюджет не расходуется):

- **Без MarkError** — кросс-рантайм-интерференция: MarkError от просроченного владельца ставит
  robots.status=error в ОБЩЕЙ БД → новый владелец увидит «не running» в своём ListRunning и
  остановит робота, которого только что take-over'нул. Без MarkError робот остаётся desired
  running — новый владелец не затронут.
- **Без backoff/errored** — повтор Acquire каждый тик (дешёвый SQL + rate-limited Warn);
  errored-парковка (`s.errored` — per-process) навсегда лишила бы рантайм способности take-over:
  parked-рантайм больше никогда не стартует робота, даже когда lease освободится.

Следующий тик: Часть A/B → startRobot → AcquireRun — если lease удерживает сосед, получим
ErrLeaseHeld (7.1); если мы сами проспали TTL (7.5) — зачистка своего истёкшего run'а в AcquireRun
шаге (1) и возврат робота себе.

Семантика ErrLeaseLost против гонки: теоретически run с нашим `owner_instance` может быть
зачищен только зачисткой `lease_until IS NULL OR < now()` — т.е. наш heartbeat реально проспал
TTL (фриз/долгий стук БД). Тогда stop+re-acquire — корректное действие.

### 5.5 Take-over (G2)

Отдельного кода нет — покрыт Acquire:

```
Рантайм A (жив)  ──SIGKILL──▶  process dead
   lease_until = T
                                 ... время идёт ...
                                 T+ε: lease_until < now()
Рантайм B, тик реконсиляции:
   AcquireRun(robot):
     (1) UPDATE → зачистка run'а A: status=crashed, exit_reason=lease_expired  (G2+G3)
     (2) INSERT → свой run  → успех
   → startRobot как обычно (Restore книги из БД, fresh-старт)
```

Окно простоя робота после смерти рантайма = ≤ TTL (до истечения lease) + 1 тик реконсиляции.

### 5.6 Release — штатное завершение

- `FinishRun` (`robot_run_store.go:92-105`) дополняется:
  `SET ... lease_until = NULL` — любой финальный статус отпускает аренду (owner_instance
  НЕ обнуляется, §6.4 — история владения).
- Покрывает все пути: onTerm (stopped/last_day/crash/lost), failStart, gracefulShutdown —
  все они финализируют run через `finishRun`.
- Процесс убит без финализации — lease истекает сам по TTL (никакой дополнительной механики).

Graceful-оптимизация (опционально, v1.1): в `gracefulShutdown` перед остановкой роботов одним
запросом обнулить lease всех своих активных run'ов (`lease_until = NULL` без финализации) —
сосед сможет подхватить робота сразу, не дожидаясь TTL. В v1 не делаем: штатный SIGTERM финализирует
run'ы сам (release через FinishRun), TTL-ожидание нужно только для соседа, желающего взять ЧУЖОГО
остановленного робота — а его не берут: статус в БД уже stopped/error, желаемого running нет.

### 5.7 Глобальный stuck-sweep раз в тик

Зачистка в AcquireRun (§5.2) — per-robot и срабатывает только когда кто-то стартует робота.
Зависший run робота, которого НИКТО не стартует (desired=stopped, процесс умер без финализации,
других рантаймов нет), остался бы зомби навсегда и портил `CountByStatus('running')`. Поэтому
каждый тик реконсиляции — один глобальный UPDATE (дешёво, по частичному индексу):

```sql
UPDATE robot_runs
SET status = 'crashed', exit_reason = 'lease_expired', finished_at = now(), lease_until = NULL
WHERE status IN ('started', 'running')
  AND (lease_until IS NULL OR lease_until < now());
```

- Метод `RobotRunStore.SweepExpiredLeases(ctx) (int64, error)`; вызов в начале `reconcile`
  рядом с heartbeat (§5.3). При lease-режиме ВЫКЛЮЧЕН — не вызывается (иначе зачистит все
  legacy/без-lease run'ы, для которых heartbeat и не предусмотрен).
- Конфликт с §5.2 не возникает: sweep не трогает живые lease, AcquireRun-шаг (1) — тот же предикат
  под robot_id; одновременно запущенные sweep и чужой AcquireRun в транзакции разнесены строками
  (sweep берёт только истёкшие).
- В нем не зачистится чужой только-что захваченный run: у него свежий lease. Legacy-строки
  (NULL lease, §7.9) вычистит первый тик.

Этим G3 закрыт полностью (не только для стартующих роботов).

## 6. Интеграция с кодом (по файлам, с сигнатурами)

### 6.1 `internal/store/robot_run_store.go`

```go
// ErrLeaseHeld — робот уже жив у другого рантайма (неистёкший lease). Не краш робота.
var ErrLeaseHeld = errors.New("robot run lease held by another instance")

func (s *RobotRunStore) AcquireRun(ctx context.Context, robotID, ownerInstance string, leaseTTL time.Duration) (*RobotRun, error)
// транзакция §5.2; unique_violation → ErrLeaseHeld; возвращает созданный run.
// leaseTTL <= 0 → вставка (owner_instance=NULL, lease_until=NULL) — lease-режим выключен (§5.2).

func (s *RobotRunStore) RenewLeases(ctx context.Context, ownerInstance string, ttlSec int, runIDs []string) ([]string, error)
// §5.3; возвращает id ПРОДЛЁННЫХ run'ов (RETURNING id), а не счётчик.

func (s *RobotRunStore) SweepExpiredLeases(ctx context.Context) (int64, error)
// §5.7; глобальная зачистка истёкших lease, раз в тик.

func (s *RobotRunStore) MarkRunRunningGuarded(ctx context.Context, id, ownerInstance string) (bool, error)
// owner-guard над MarkRunRunning (§5.2а): UPDATE ... WHERE id=$1 AND owner_instance=$2 AND status='started'
// → false, если 0 строк (run потерян/зачищен/захвачен — lease-lost).
```

- `CreateRun` удаляется (заменён AcquireRun; вне робо-пути не используется, только тесты —
  тесты переводятся на AcquireRun с `leaseTTL <= 0`).
- `CloseStuckRuns` — удаляется (его работа разделена: зачистка в AcquireRun-шаге (1) и
  глобальном sweep §5.7, финализация в FinishRun). Единственный вызыватель — `RunManager.StartRun`.

### 6.2 `internal/trading_robot/run_manager.go`

```go
func (m *RunManager) StartRun(ctx context.Context, robotID, ownerInstance string, leaseTTL time.Duration, startedAt time.Time) (*store.RobotRun, error)
// startedAt сохраняется для совместимости сигнатуры логов; в AcquireRun время — часы БД.
// ErrLeaseHeld пробрасывается наверх БЕЗ оборачивания через pkg/errors.Wrap (errors.As должен достать).

func (m *RunManager) MarkRunning(ctx context.Context, runID, ownerInstance string) error
// §5.2а: guarded-вариант (MarkRunRunningGuarded). false → sentinel ErrLeaseLost.
```

```go
// ErrLeaseLost — наш run потерян (зачищен/захвачен соседом или lease истёк).
var ErrLeaseLost = errors.New("robot run lease lost")
```

### 6.3 `internal/trading_robot/supervisor/supervisor.go`

`RunLifecycle` (интерфейс `supervisor.go:56-61`) расширяется:

```go
type RunLifecycle interface {
    StartRun(ctx context.Context, robotID, ownerInstance string, leaseTTL time.Duration, startedAt time.Time) (*store.RobotRun, error)
    MarkRunning(ctx context.Context, runID, ownerInstance string) error // §5.2а: owner-guard, ErrLeaseLost при 0 строк
    Finish(ctx context.Context, runID string, status store.RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error
    RenewLeases(ctx context.Context, runIDs []string) ([]string, error) // instanceID/TTL берёт из замыкания-адаптера
}
```

`SupervisorDeps` (`supervisor.go:69-97`) дополняется:

```go
// InstanceID — идентификатор рантайма-владельца ("<uuid>@<host>:<pid>"). Пустая строка = lease-режим
// выключен (unit-тесты/бэктест без БД-аренды: поведение идентично текущему).
InstanceID string
// LeaseTTL — срок аренды run'а. 0 → DefaultLeaseTTL (120s).
LeaseTTL time.Duration
```

Изменения в методах:

- **`reconcile`** — в начало тика, после чтения желаемого:
  1. `leaseEnabled := s.deps.InstanceID != ""`. Если включен: `runIDs := collectActiveRunIDs(s.active)`;
     при `len(runIDs)>0` → `renewed, err := s.deps.Runs.RenewLeases(ctx, runIDs)`;
     ошибка — Warn, НЕ прерываем тик (lease ещё жив, TTL≫интервал; §7.4);
     отсутствующие в `renewed` id → §5.4 (Stop(ReasonLeaseLost, ErrLeaseLost)).
  2. Глобальный stuck-sweep §5.7 — `SweepExpiredLeases` (только при leaseEnabled), ошибка — Warn.
  3. Часть A (старты, `supervisor.go:280-295`) — без изменений по структуре;
     изменение внутри `startRobot`.

- **`startRobot`** (`supervisor.go:303-357`): `s.deps.Runs.StartRun(ctx, robot.ID, s.deps.InstanceID, s.deps.LeaseTTL, s.deps.Now())`;
  ветка `errors.Is(err, store.ErrLeaseHeld)` — **новая**, ПЕРВАЯ в обработке ошибки (раньше
  общего Error-лога `supervisor.go:306` — иначе Error на каждом тике при живом соседе):
  ```go
  run, err := s.deps.Runs.StartRun(...)
  if err != nil {
      if errors.Is(err, store.ErrLeaseHeld) {
          // Робот исправен — он просто жив у другого рантайма. НЕ failStart (не MarkError/backoff).
          // Rate-limited Warn (один лог в 30s на robotID); метрика — вне скоупа (§2 не-цели).
          s.leaseConflictLog(robot)
          return
      }
      s.deps.Logger.Error("reconcile: start run failed", ...) // как сейчас
      return
  }
  ```
- **`MarkRunning` с owner-guard (§5.2а)** — закрывает окно между Acquire и первым heartbeat:
  `runner.Start` может длиться секунды (Restore из БД); если за это время lease истёк и сосед
  зачистил наш run — сейчас `MarkRunning` воскресил бы его в `running` (или словил бы
  unique_violation, `supervisor.go:320-322` — сегодня просто Warn). После guard'а:
  `errors.Is(err, ErrLeaseLost)` → НЕ регистрировать робота в `active`, а остановить
  (`runner.Stop(ReasonLeaseLost, err)`) — onTerm §5.4 (Finish(crashed, lease_lost), без MarkError/backoff).
- `finishRun`/`gracefulShutdown` — без изменений в логике (release через FinishRun, §5.6).

### 6.4 `internal/store/robot_run_store.go: FinishRun`

```sql
UPDATE robot_runs
SET status = $1, exit_reason = $2, error_message = $3, finished_at = $4,
    lease_until = NULL
WHERE id = $5
```

`owner_instance` при финализации **НЕ обнуляется**: уникальному индексу owner не нужен
(смотрит только на статус), а история «кто владел до краша» — то, что нужно при разборе
инцидентов (G4). Обнулять нельзя и потому, что take-over зачистки пишут exit_reason в ЧУЖОЙ
run — владелец там единственный источник атрибуции.

### 6.5 `internal/di/robot_process.go` + `supervisor_wiring.go`

- `BuildRobotProcess`: `instanceID := newInstanceID()` → в `NewSupervisorWithProcessDeps`
  (пустая строка → lease-режим выключен: AcquireRun пишет NULL owner/lease, §5.2;
  heartbeat/sweep в reconcile не вызываются, §6.3 — поведение идентично текущему);
- **`internal/trading_robot/supervisor/supervisor_wiring.go`** — ОБЯЗАТЕЛЬНОЕ звено проводки:
  `SupervisorDeps` собирается не в BuildRobotProcess, а в `NewSupervisorWithProcessDeps`
  (`supervisor_wiring.go:24-55`), который вызывается из `BuildRobotProcess`
  (`robot_process.go:207-208`). Функция расширяется параметром instanceID и проводит его в
  `SupervisorDeps.InstanceID` (LeaseTTL доходит через `cfg.Supervisor`). Без этого звена
  InstanceID останется пустым → lease молча выключен навсегда. Compile-time assertion
  `supervisor_wiring.go:58-62` поймает смену сигнатур RunLifecycle на компиляции;
- `ApplyProcessConfig`: env `ROBOT_LEASE_TTL` (duration-строка, переиспользует механизм
  `SupervisorConfig.ApplyYAML` по аналогии с `ROBOT_CONF_INTERVAL`, `robot_process.go:85-89`);
- YAML-блок `supervisor:` получает поле `lease_ttl:`.

### 6.6 `internal/config/supervisor.go`

```go
type SupervisorConfig struct {
    // ... существующие ...
    // LeaseTTL — срок аренды run'а робота (t-28). Валидация: LeaseTTL >= 3*IntervalReconcile
    // (heartbeat обязан успеть минимум трижды между продлениями). 0 → дефолт 120s.
    LeaseTTL time.Duration
}
// DefaultSupervisorConfig: LeaseTTL: 120 * time.Second
// Validate: if c.LeaseTTL < 3*c.IntervalReconcile { error }
// rawSupervisorConfig: lease_ttl rawDuration
```

Метрики конфликта владения (`trading_robot_lease_conflict_total`) — вне скоупа t-28
(наблюдаемость метриками — отдельная задача); наблюдаемость конфликта — rate-limited Warn-лог (§6.3).

## 7. Краевые случаи (полная таблица)

| # | Случай | Поведение |
|---|---|---|
| 7.1 | Второй рантайм, живой первый | `ErrLeaseHeld` на каждом тике: робот не стартует; Warn с rate-limit (метрика — вне скоупа, §2 не-цели). Роботы, которых НЕТ у первого (разные seed-глобы), стартуются вторым нормально — per-robot гранулярность |
| 7.2 | SIGKILL первого рантайма | через ≤TTL+1 тик второй зачищает (`lease_expired`) и стартует робота (§5.5) |
| 7.3 | Одновременный take-over двумя рантаймами | предикат `lease_until < now()` в зачистке + частичный unique index: победит ровно один INSERT, второй получит `ErrLeaseHeld` |
| 7.4 | Транзиентные ошибки БД (heartbeat не прошёл) | Warn, тик продолжается; lease ещё жив (TTL = 30+ интервалов). Серия ошибок > TTL → run зачищен другим/при Acquire → Stop(ReasonLeaseLost) → re-acquire на следующем тике (§5.4) |
| 7.5 | Фриз рантайма > TTL, потом ожил | его run зачищен/захвачен (7.2/7.3) → RenewLeases вернёт 0 строк по нему → Stop(ReasonLeaseLost) → re-acquire на следующем тике (перехват обратно или ErrLeaseHeld у нового владельца, 7.17). Двух живых владельцев одного run не бывает (индекс) |
| 7.6 | Часы БД скачут назад | `lease_until = now()+TTL` и предикат `< now()` — оба от одних часов; отрицательные сдвиги лишь удлиняют/укорачивают аренду одинаково для всех. Консистентно |
| 7.7 | Робот в errored (backoff-лимит) | run давно финализирован (lease=NULL) — lease-логика его не касается |
| 7.8 | Ручной стоп робота | reconcile Часть СТОПЫ → Stop → onTerm(stopped) → FinishRun → lease=NULL. Сосед не может взять робота в статусе stopped (желаемого running нет) |
| 7.9 | Legacy-строки (run'ы до миграции) | NULL lease → в AcquireRun трактуется как мёртвый (`lease_until IS NULL` в предикате зачистки) — первый же тик их вычистит |
| 7.10 | Откат миграции | колонки nullable; код без lease-логики работает как раньше |
| 7.11 | Ложный take-over (длинный фриз живого рантайма) | см. 7.5: оживший владелец теряет run корректно. Трейд-офф TTL §9; для VM-пауз дольше 120s поднять lease_ttl конфигом |
| 7.12 | БД недоступна при старте второго рантайма | `AcquireRun` падает → `startRobot` return без failStart (текущее поведение сбоя StartRun, `supervisor.go:305-308`) — retry следующим тиком |
| 7.13 | Lease истёк между Acquire и MarkRunning (runner.Start долгий: Restore из БД) | сосед зачистил наш run → `MarkRunning` (owner-guard, §5.2а) вернёт 0 строк → ErrLeaseLost → Stop(ReasonLeaseLost) → re-acquire на следующем тике. Без guard'а был бы resourcesurrection run'а или unique_violation |
| 7.14 | lease-режим выключен (InstanceID="") | AcquireRun пишет (NULL, NULL); heartbeat/sweep не вызываются; run'ы живут без TTL — поведение идентично текущему (важно для unit-тестов/бэктестов: run не «умирает» через TTL без heartbeat) |
| 7.15 | Зависший run робота, которого никто не стартует (desired=stopped, процесс умер) | глобальный sweep §5.7 зачищает раз в тик — зомби не копятся в `CountByStatus('running')` |
| 7.16 | Грязные данные при деплое (дубли живых run'ов от старого бага) | pre-clean в миграции §4.1 закрывает все живые run'ы до `CREATE UNIQUE INDEX` — иначе миграция упадёт |
| 7.17 | A замерз > TTL, B take-over'нул, A ожил | heartbeat-промах → Stop(ReasonLeaseLost) → Finish(crashed, lease_lost) БЕЗ MarkError → robots.status остаётся running → B продолжает торговать; A повторяет Acquire каждый тик (ErrLeaseHeld, rate-limited) — режим «запасной владелец». Смерть B → A бесшовно подхватывает |
| 7.18 | Флап при краше в гонке с соседом: B перехватил робота в окне между крашем run'а A и A's MarkError | B стартует робота → A's MarkError (status=error) → B остановит на своём тике → A по backoff вернёт робота. Сходится к исходному владельцу; несколько переключений принимаются |

## 8. Process-level lock — вне скоупа (бэклог)

Lease защищает per-robot, но не разделяемые ресурсы процесса (порт /metrics, каталог логов).
Дешёвая надстройка — pg advisory lock на bootstrap (`pg_try_advisory_lock(hashtext(instanceKey))`
на выделенном соединении; не удержан → фейл старта всего процесса с внятной ошибкой
`another instance is running`).

**Не делаем в t-28.** Процессный лок убивает валидный сценарий разделения роботов по процессам
(7.1: два рантайма с разными seed-глобами торгуют непересекающимися подмножествами) — гранулярность
владения (process vs robot) — архитектурное решение уровня t-24 multi-robot. Отдельно advisory lock
без lease честного take-over не даёт (зачистки run'ов и рестарта роботов вторым рантаймом не
будет) — то есть лок имеет смысл только поверх lease, т.е. после t-28. Пункт — в бэклог.

## 9. Тесты

**store (`robot_run_store_test.go`, testcontainer/реальная БД):**
- `TestAcquireRun_Free` — нет живых run'ов → захват, owner_instance/lease_until заполнены.
- `TestAcquireRun_LeaseHeldByOther` — живой run чужого instance → `ErrLeaseHeld`, второй run не создан.
- `TestAcquireRun_ExpiredLease_TakeOver` — run с `lease_until = now()-1s` → зачищен
  (`crashed`, `lease_expired`) + свой run захвачен.
- `TestAcquireRun_LegacyNULLLease` — живой run с NULL lease → зачистка (treated as expired).
- `TestAcquireRun_LeaseDisabled` — `leaseTTL <= 0` → run с (NULL, NULL), без lease.
- `TestAcquireRun_ConcurrentRace` — два горутины AcquireRun одного робота одновременно:
  ровно один успех, второй — ErrLeaseHeld (проверка атомарности транзакции+индекса, а не только
  последовательных исходов).
- `TestAcquireRun_UniqueIndexDirectInsert` — прямой INSERT второго живого run → unique_violation
  (проверка самого индекса).
- `TestRenewLeases_Extends` — lease_until отодвинулся; `TestRenewLeases_Partial` — чужой/закрытый
  run не продлевается (его id отсутствует в возвращённом списке).
- `TestSweepExpiredLeases` — истёкший/NULL-lease живой run зачищен, свежий lease не тронут.
- `TestMarkRunRunningGuarded` — чужой/зачищенный run → false; свой → true, статус running.
- `TestFinishRun_ReleasesLease` — lease_until NULL, owner_instance СОХРАНЁН (история владения, §6.4).

**supervisor (на фейках RunLifecycle):**
- `TestSupervisor_LeaseHeld_DoesNotStartRobot` — StartRun → ErrLeaseHeld: робота нет в active,
  MarkError НЕ вызывался, backoff НЕ запланирован, общий Error-лог НЕ записан (только rate-limited Warn).
- `TestSupervisor_Heartbeat_RenewsActiveRuns` — каждый тик RenewLeases по runID всех active.
- `TestSupervisor_LeaseLost_StopsRunnerAsLost` — RenewLeases вернул не все id → Stop(ReasonLeaseLost)
  для потерянных, только для них.
- `TestSupervisor_LeaseRenewError_NonFatalTick` — ошибка RenewLeases → Warn, тик продолжается.
- `TestSupervisor_LeaseLost_NoMarkError_NoBackoff` — ReasonLeaseLost → MarkError НЕ вызван, robots.status не изменён, scheduleRestart НЕ вызван (7.17).
- `TestSupervisor_MarkRunningLeaseLost_DoesNotRegister` — MarkRunning → ErrLeaseLost (7.13):
  робот НЕ в active, Stop(ReasonLeaseLost) вызван.
- `TestSupervisor_SweepExpiredLeases_EveryTick` — sweep вызывается при leaseEnabled, не вызывается при off.
- `TestSupervisor_TakeOver` — два Supervisor (разные InstanceID, общая фейковая «БД»):
  первый «умирает» (перестал продлевать), второй после TTL зачищает и стартует.

**config:** дефолт 120s; валидация `LeaseTTL >= 3*IntervalReconcile`; env/YAML переопределение.

## 10. План (набросок для plan.yaml)

- **phase-1. Схема + store:** миграция (§4, с pre-clean), поля модели, `AcquireRun`/
  `RenewLeases`/`SweepExpiredLeases`/`MarkRunRunningGuarded`/`FinishRun`, удаление
  `CloseStuckRuns`/`CreateRun`, тесты store (включая конкурентный).
- **phase-2. Supervisor/RunManager:** RunLifecycle+SupervisorDeps, heartbeat + глобальный sweep
  в reconcile, ErrLeaseHeld-ветка в startRobot (до общего Error-лога), owner-guard в MarkRunning,
  lease-lost → ReasonLeaseLost onTerm (без MarkError/backoff), тесты supervisor/run_manager.
- **phase-3. DI/конфиг:** InstanceID, lease_ttl (YAML/env/валидация), lease-off режим, тесты config/di.

## 11. Ограничения

- Take-over не решает рассинхрон in-flight (ордер у брокера, не персистнут) — рестарт после
  take-over видит состояние БД; это бэклог-пункт 1 (t-27/pgqueue).
- Часы БД — единый источник истины (§7.6); пауза самой БД (failover) одинаково влияет на все
  рантаймы — консистентно.
- Per-robot гранулярность (7.1) означает: два рантайма с РАЗНЫМИ seed-глобами будут торговать
  разными непересекающимися подмножествами роботов — это валидное использование (разделение
  роботов по процессам). Именно поэтому process-level lock (§8) вынесен из скоупа: он запретил
  бы этот сценарий. Гранулярность владения — решение уровня t-24 multi-robot.
