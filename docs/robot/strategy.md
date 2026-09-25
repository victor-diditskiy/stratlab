# Strategy — стратегия решений

Логика принятия торговых решений. Основная реализация — `FuturesUniversalClassic` (SMA-окна, индикатор koef). Задачи: t-20/t-21, t-41 (warmup).

## 1. Контракт

Стратегия реализует `engine.Strategy` (см. [engine.md](engine.md#2-контракт-стратегии)):
- `Name()`
- `HandleCandle(ctx, history, latestCandle, position, cachedCandle)` — решение по текущей свече.
- `WarmUp(ctx, history, now)` — прогрев состояния на истории.

## 2. FuturesUniversalClassic

Состояние на SMA-окнах:
- `startWindowSMA` / `endWindowSMA` — средние по окнам внутри торговой сессии.
- `koef` — производный индикатор (например, отношение/разница окон), на основе которого стратегия решает открывать/закрывать.
- `startWindowIdx` / `endWindowIdx` — индексы свечей окон.
- `security` — загруженный по тикеру инструмент (обязательная зависимость конструктора).

### Конструктор и обязательный securities

`NewFuturesUniversalClassic` возвращает `(*FuturesUniversalClassic, error)`; при `securities == nil` возвращается ошибка — стратегия **не работает без реестра инструментов** (решение t-41 из верификации). Call-сайты: `runner_wiring.go`, `cmd/strategy_comparison_tests/futures_simple/main.go`, тесты.

## 3. Сигналы

Стратегия публикует `StrategySignal` в шину (`IntentOpen` / `IntentClose` по символу), не исполняя заявки сама. Обработка сигнала → в [position-book.md](position-book.md) / [position-facade.md](position-facade.md).

## 4. WarmUp (t-41)

Правила прогрева состояния стратегии на истории перед началом живой торговли:
1. **nil/пустая история** → бездействие (nil).
2. **Фильтр дня** — учитываются только свечи торгового дня, округлённого по UTC (`Truncate(24h)`).
3. **security по тикеру** — ошибка возвращается наружу (нет fail-open).
4. **Окна SMA + индексы** — предвычисляются для `now`.
5. **koef** — считается при обеих ненулевых SMA; иначе состояние «partial» (досчитается на живых свечах).
6. **Идемпотентность** — повторный вызов безопасен.
7. **Не изменяет** `HandleCandle` и cached-ветку — прогрев лишь подготавливает состояние.

## 5. Связанные

- [engine.md](engine.md) — кто зовёт `HandleCandle`/`WarmUp`.
- [runner.md](runner.md) — фабрика стратегий и проводка.
- Задачи: t-20/t-21, t-41.
