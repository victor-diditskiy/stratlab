# Engine — цикл свечей

Per-роботный движок: превращает поток цен в `HandleCandle` для стратегии, управляет историей, грелкой, расписанием и **WarmUp**. Задачи: t-20/t-21, t-41 (strategy-warmup).

## 1. Роль

- Подписан на цены символа (`SendPrice(candle)`) от [RealtimePriceCandleProvider](price-provider.md).
- `SendPrice` уважает `ctx` И канал уведомления `priceDone` (t-44): `run()` закрывает `priceDone` до
  `close(e.prices)`, а `SendPrice` селектит по нему — исключена паника «send on closed channel» при
  teardown движка, когда очередь провайдера ещё доставляет свечу.
- Решает, нужна ли свеча стратегии: dedupe, грелка, проверка «последний день торговли» (`IsLastDay`).
- Держит `PriceHistory` (`getHistory`) и передаёт стратегии снапшот позиции (`GetPosition`).
- Эскалирует фатальные ошибки через фасад (`SetFatalHandler`).

## 2. Контракт стратегии

```go
type Strategy interface {
    Name() string
    HandleCandle(ctx context.Context, history *PriceHistory, latestCandle *store.PriceCandle,
        position *store.FinamPosition, cachedCandle bool) error
    WarmUp(ctx context.Context, history *PriceHistory, now time.Time) error
}
```

`HandleCandle` — точка решений; `WarmUp` — прогрев состояния на истории (t-41), см. ниже.

## 2a. Терпеливый старт (t-45)

Проблема: стартовые gRPC-вызовы к брокеру (`getHistory` / `GetTime`) выполнялись одноразово; транзиентный
флаг брокера (`Unavailable/DeadlineExceeded/Canceled`) сразу валил движок → краш → каскад авто-рестартов
→ сжигание restart-backoff → парковка робота в `error` (аномалия logs6).

Решение (`engine/startup_retry.go`): `getHistory`/`GetTime` ретраются с экспоненциальным backoff
(300ms→×2, cap 8s, до 6 попыток ≈ 15-20s) в пределах ограниченного окна терпения. Классификация:
- транзиентные grpc-коды ретраятся (ретрай уважает `ctx.Done` — стоп робота прерывает без ложного краша);
- детерминированные/фатальные (security не найден, не-gRPC сбой БД, `getSecurity`) — краш сразу, без ретрая;
- после исчерпания окна — краш по существующему пути супервизора (корректно для длительной недоступности).

Backpressure во время ретрая: `run()` не читает `e.prices` (unbuffered) — при реальном флапе стрим сам
не шлёт свечи (реконнектится), окно после частичного подъёма ограничено бюджетом ретрая и буфером
очереди подписчика (100). Наблюдаемость: Warn на каждую ретраируемую попытку (call/attempt/backoff).

## 2b. Последний день обращения (t-46)

Движок в день `LastDayOfAppeal` **ждёт штaтного закрытия позиции стратегией**, а не кидает робота на
дедлайне. Причина: раньше движок на `Hour() > 10` (11:00 MSK) пассивным `sendBizStop` останавливал робота
с открытой позицией, не размещая close — конфиги закрывают на своём `close_deal_time` (11:00–12:30 MSK),
т.е. кил опережал штатное закрытие (аномалия logs7: 6 из 7 роботов бросили позицию открытой).

Логика в `run()` (все времена — MSK):
- `position == nil` → `BizStop` (last_day, `stopped`): штатное завершение **после** фактического закрытия
  (последовательность `10:05 close → 10:06 terminate`, как в logs7 для `af3a259a`);
- `open` / `closing` **до 15:00** → движок продолжает цикл, вызывает `strategy.HandleCandle`: стратегия
  закрывает на своём `close_deal_time`; книга переводит позицию в `nil` → движок завершается;
- на **15:00** (`LastDayForceCloseHour = 15`): `closing` → терминал `BizStop` (in-flight close доверен
  брокеру, чтобы робот с зависшим филлом не крутился вечно); `open` → движок НЕ останавливает — форс-закрытие
  размещает сама **стратегия** (у движка нет доступа к шине заявок).

Форс-закрытие (15:00, `LastDayForceCloseMinute = 900`) живёт в стратегии `FuturesUniversalClassic`
(`HandleCandle`, one-shot `forceCloseSent`): если к 15:00 позиция открыта — размещает `IntentClose` по
рынку, игнорируя `cachedCandle` (закрыть обязаны даже на переигранной свече). Плюс книжный предохранитель
`lastDayGate` (см. [position-book.md](position-book.md)) отклоняет любые `IntentOpen` в день экспирации.

Лог: «last day of appeal matched» печатается **один раз** на запуск (раньше ~887 строк за утро на робота);
затем движок работает тихо до терминации.

## 3. WarmUp (t-41)

Проблема: если движок стартует **после** закрытия окна старта стратегии, последний торговый день не восстанавливается по живым свечам. `WarmUp` решает это:

- Вызывается **один раз** в `run()` после `getHistory` + `GetTime`, до цикла решений, при наличии истории и валидного времени брокера.
- Ошибка прогрева **не фатальна** — логируется `Warn` («will recompute on live candles»), движок продолжает.
- `getHistory` получает горизонт `to := tm` (не `tm-3h`), чтобы прогреть актуальный день.
- Если последняя свеча сильно старше `now-3h` — движок предупреждает (кламп), но обрабатывает дальше.

Детали правил прогрева (фильтр дня, security, окна SMA, koef, частичный прогрев) — в [strategy.md](strategy.md#warmup-t-41).

## 4. Цикл свечей

```mermaid
flowchart LR
    P[RealtimePriceCandleProvider] -->|SendPrice| E[Engine]
    E -->|решение: dedupe/грелка/IsLastDay| H[History + GetPosition]
    E -->|HandleCandle| S[Strategy]
    E -->|WarmUp (старт, разово)| S
    S -->|StrategySignal| Bus[AsyncBus]
```

## 5. Связанные

- [strategy.md](strategy.md) — поведение на сигналы и прогрев.
- [runner.md](runner.md) — владелец движка.
- [price-provider.md](price-provider.md) — источник цен.
- Задачи: t-20/t-21, t-41.
