# RobotService — желаемое состояние роботов

Реестр роботов в БД = **желаемое состояние** (`robot.status`), из которого супервизор вычисляет, кого поднимать/останавливать. Общий ресурс процесса (владеет `Bootstrap`). Задачи: t-20/t-21, t-24.

## 1. Роль

- `ListRunning()` — читает желаемое состояние (какие роботы должны работать).
- `EnsureRunning(rc)` — find-or-create, статус `running` (seed при старте).
- `MarkStopped` / `MarkError` — финализация статуса по итогам работы/краха.

## 2. Модель «желаемое ↔ факт»

`RobotService` — **желаемое** (кто должен торговать), а [RunManager](run-manager.md) — **факт** (текущие run'ы). Супервизор сводит одно с другим:

| Полюс | Сервис | Смысл |
|---|---|---|
| Желаемое | `RobotService` | `robot.status = running` → робота нужно поднять |
| Факт | `RunManager` | активный run с heartbeat → робот реально работает |

Смена статуса через БД (без рестарта процесса) немедленно влияет на следующий тик `reconcile`: робот стартует или останавливается.

## 3. Связь с супервизором

```mermaid
flowchart LR
    Sup[Supervisor.reconcile] -->|ListRunning| RS[RobotService]
    Sup -->|EnsureRunning / MarkStopped / MarkError| RS
    RS --> DB[(robots)]
```

Детали цикла и статусов — в [lifecycle.md](lifecycle.md#2-статус-автомат-робота).

## 4. Связанные

- [run-manager.md](run-manager.md) — факт-пара.
- [supervisor / runner.md](runner.md) — потребитель желаемого состояния.
- [store.md](store.md) — таблица `robots`.
- Задачи: t-20/t-21, t-24.
