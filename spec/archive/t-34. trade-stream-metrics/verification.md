# Верификация: учёт цен сигнала и фактического исполнения, проскальзывание и доходность (t-34)
Статус: ГОТОВО К РЕАЛИЗАЦИИ
Проблем: 0 блокеров, 0 важных, 1 минор (открытое допущение на impl)

Роль: Specification Reviewer (чистая сессия, в создании спеки не участвовал — предвзятости автора нет).
Проверено по фактическому коду (codegraph, main-репо): position_store.go, position/shared.go, position/order_apply.go,
internal/events/types.go, finam/client/services.go, order_stream/{order_stream_provider,real_order_streaming}.go,
strategies/futures/universal_classic/universal_classic.go.

## Проблемы (первичная серия)

Первичная верификация выявила 3 находки → все закрыты доработками в ревизии «после верификации»:

### ВАЖНАЯ (закрыта): источник live-трейд-ленты `SubscribeTrades` не описан
Первично: локальный `client.AccountService` содержит pull `GetTrades`, но стрим-метод трейдов не назван.
Доработка: constraints §6 задокументирован источник по аналогии с существующими провайдерами
(`TradeStreaming`/`TradeStreamHandle`/`RealTradeStreaming` поверх `client.NewTradeStreamWithCallback(...)`,
мост callback→канал, `TradeStreamProvider` per-аккаунт с `WithReconnect/WithClock/WithLogger`, проводка в DI,
account-метрики по образцу `OrderStreamMetrics`), задан live- и recovery-путь и явный fallback на pull `GetTrades`,
если вендора законсервирован. Локальный интерфейс `TradeStreaming` от имени метода не зависит.

### МИНОР (закрыт): знак `slippage` не закреплён
Доработка: requirements 6, AC-HAPPY.6, AC-EDGE.9 — проскальзывание **всегда неотрицательное**
`|fill − signal|` (трактуется как издержка-комиссия, знак не учитывается). Условие успеха/провала теста
стало однозначным.

### МИНОР (закрыт): не описан механизм per-position мьютекса
Доработка: constraints §4 + requirements 14 — описан протокол «prepare → release → call → re-acquire → re-check»
для broker-RPC вне лоха, единый порядок захвата (сортировка по positionID, non-reentrant), FIFO-очередь позиции,
идемпотентность применений; `-race`-тест AC-ERR.5 воспроизводим.

## Проблемы (текущие)

### МИНОР (допущение на impl): точное имя вендор-метода стрима трейдов подтвердить при реализации
Где: constraints §6 («Допущение»); live-путь AC-HAPPY.3/4/8, AC-ERR.5
Проблема: ожидаемый `NewTradeStreamWithCallback(ctx, accountID, func(t *trade.Trade){...})` (аналог имеющегося
`NewOrderStreamWithCallback`), либо аналог поверх `AccountsService.SubscribeTrades` — точно не зафиксирован во внешнем
`github.com/Ruvad39/go-finam-grpc`. Если стрим-метода нет — live-путь не собирается, остаётся pull-восстановление.
Решение: на impl-этапе подтвердить наличие метода и при его отсутствии использовать fallback на pull `GetTrades`
(локальный интерфейс `TradeStreaming` не меняется). Доработкой в constraints §6 зафиксировано.

## Чеклист (повторная верификация)

✓ **Полнота** — каждый AC имеет стратегию теста (unit/integration/e2e); ERR.1–6 и EDGE.1–12 описаны; тест указан в каждом AC.
✓ **Согласованность** — requirements↔AC↔constraints↔skills согласованы после доработок (проскальзывание-модуль,
механизм мьютекса, источник SubscribeTrades внесены в требования, AC и ограничения согласованно). Единственная
неопределённость — точный вендор-метод — вынесена в МИНОР-допущение.
✓ **Реализуемость** — ограничения конкретны и подтверждены кодом: `ClosePosition(ctx,…closePrice,commission,pnl)`
существует и упрощаем; `positionStore`/`bookSegment`/`localOrders.GetOrderByID`/`parseOrderLabel` есть;
recovery `GetTrades` в `client.AccountService` есть; стрим-паттерн есть эталоном `OrderStreaming`/`OrderStreamProvider`;
`universal_classic` принимает `latestCandle.Close` (в `publishSignal` пока `nil` — ровно расширение по AC-HAPPY.1/2).
Циклических зависимостей order_stream/position/store/events нет; выхода за сервис нет (Finam API — для информации).
✓ **Тестируемость** — каждый AC → ≥1 тест; условия успеха/провала однозначны (знак slippage закреплён модулем);
AC-ERR.5 задаёт `-race` и теперь имеет воспроизводимый протокол сериализации.
