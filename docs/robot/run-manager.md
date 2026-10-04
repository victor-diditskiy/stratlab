# RunManager — ЖЦ run'ов и владение (lease)

Реестр запусков роботов: старт, отметка running, финализация, а также **lease-владение** активным run'ом между процессами. Общий ресурс процесса (владеет `Bootstrap`). Задачи: t-24, t-28 (lease), t-30 (runtime-run-fixes).

## 1. Роль

- `StartRun(accountID, robotID, owner, leaseTTL, now)` → `runID` — новый scoped запуск.
- `MarkRunning(runID)` — запуск подтверждён, робот работает.
- `Finish(runID, reason)` — корректное завершение (stopped/last_day/эскalе).
- **close-stuck** — на рестарте закрывает «застрявшие» run'ы (не завершены, нет heartbeat).

## 2. Lease-владение (t-28)

Проблема: если процесс упал, его run'ы «повисают» в БД, и другой процесс не знает, кто теперь владеет.

- Процесс, стартующий робота, **оформляет владение** run'ом (owner + heartbeat).
- Пока робот жив, heartbeat обновляется.
- Если heartbeat протух (процесс мёртв) — другой процесс выполняет **take-over**: переоформляет владение и продолжает торговлю.
- Это делает владение run'ом **детерминированным** и безопасным при многопроцессном деплое.
- Все acquire/renew/finalize операции сверяют account владельца; одинаковые robot/run-подобные значения
  другого account не дают права на переход.

## 3. Связь с супервизором

`Supervisor` вызывает `RunManager` при старте/финализации раннеров (см. [architecture.md](architecture.md) и [lifecycle.md](lifecycle.md#1-bootstrap-и-seed)):

```mermaid
flowchart LR
    Sup[Supervisor] -->|StartRun| RM[RunManager]
    Sup -->|Finish / close-stuck| RM
    RM -->|runID / heartbeat| DB[(robot_runs)]
    RM -->|take-over по протухшему heartbeat| Sup
```

## 4. Связанные

- [robot-service.md](robot-service.md) — желаемое состояние роботов (пара к «факту» run'ов).
- [lifecycle.md](lifecycle.md) — статусы и lease.
- [runner.md](runner.md) — потребитель runID в раннере.
- Задачи: t-24, t-28, t-30.
