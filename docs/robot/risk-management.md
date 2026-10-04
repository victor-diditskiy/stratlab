# RiskManager — управление риском

Определение размера позиции, агрегатные лимиты, протекции сверки. Общий для процесса ресурс, вызывается ядром книги перед формированием `ExecutionRequest`. Задачи: t-33 (риск), t-36 (агрегатные лимиты), t-38 (протекции сверки).

Расчёт получает уже проверенный account/robot/position scope. T-63 не меняет финансовые формулы,
reserve/admission transaction или account limits: эти механизмы принадлежат t-36/t-59. Владельцем
агрегатов фактического исполнения остаётся trade path, а risk layer их не перезаписывает.

## 1. Роль

- Рассчитывает **размер** позиции под сигнал стратегии (`ComputePositionSize`).
- Если размер ≤ 0 — позиция **не открывается** (отказ размера → `MarkFailed`, см. [position-book.md](position-book.md)).
- Является отдельным гейтом перед `ExecutionRequest`, независимым от reconciled-гейта.

## 2. Направления

| Направление | Что делает | Задача |
|---|---|---|
| Размер позиции | фикс-аллокация по свободным средствам/плечу; risk-протекции | t-33 |
| Агрегатные лимиты | суммарные лимиты на символ/плечо/счёт поверх отдельных роботов | t-36 |
| Протекции сверки | защита от открытия при расхождении с брокером (смимается с reconciled-гейтом) | t-38 |

## 3. Место в потоке

В hit-пути открытия (см. [position-book.md](position-book.md#4-полный-поток)):

```mermaid
flowchart LR
    S[StrategySignal IntentOpen] --> PM["Ядро книги (гейты)"]
    PM -->|reconciled + in_flight + duplicate| RK[RiskManager.ComputePositionSize]
    RK -->|size>0| REQ[ExecutionRequest → Executor.Place]
    RK -->|size≤0| FAIL[MarkFailed — отказ размера]
```

## 4. Связанные

- [position-book.md](position-book.md) — гейты, к которым добавляется risk-гейт.
- [executor.md](executor.md) — куда уходит `ExecutionRequest`.
- Задачи: t-33, t-36, t-38.
