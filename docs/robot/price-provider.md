# RealtimePriceCandleProvider — провайдер цен реального времени

Мультисимвольный поток цен; общий ресурс процесса (владеет `Bootstrap`), на который подписываются движки роботов. Задачи: t-25/t-29.

## 1. Роль

- Единая подписка на цены для **многих символов** (роботы-одиночки и мультироботы).
- Доставляет свечи в движки через `SendPrice(candle)` — движок решает, нужна ли свеча (dedupe/грелка/расписание).
- Скрывает низкоуровневый Finam streaming (reconnect, потеря стрима).

## 2. Ключевые свойства

- **Shared-stream** — одна горутина/стрим на процесс; символы распределяются внутри провайдера, а не дублируются по роботам.
- **onLost** — потеря стрима по символу уведомляет подписчиков (→ сброс reconciled-гейта в [position-book.md](position-book.md#3-reconciled-гейт), см. `Closed`).
- **Backpressure** — не «заваливает» медленный движок; используется буферизация/пропуск.
- **Reconnect** — прозрачное переподключение к Finam streaming с сохранением подписок.

## 3. Место в потоке

```mermaid
flowchart LR
    FP[Finam Streaming] --> PR["RealtimePriceCandleProvider (общий)"]
    PR -->|SendPrice(candle)| E1[Engine робота #1]
    PR -->|SendPrice(candle)| E2[Engine робота #2]
    E1 -->|подписка| PR
    E2 -->|подписка| PR
```

Потребление свечи движком → в [engine.md](engine.md); превращение цены в торговое решение — в [strategy.md](strategy.md).

## 4. Связанные

- [engine.md](engine.md) — цикл свечей и потребление `SendPrice`.
- [runner.md](runner.md) — `Runner.SubscribePrices(ctx, symbol, onLost)`.
- Задачи: t-25/t-29.
