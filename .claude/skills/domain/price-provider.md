# Domain skill: price-provider (мультисимвольный потоковый провайдер цен)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [broker-transport/r01](../../../spec/contracts/broker-transport/r01.md), [market-data/r01](../../../spec/contracts/market-data/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-09-12 (по коду после T-25/T-26; drop-политика T-29 — НЕ внедрена)._

## Суть домена
`RealtimePriceCandleProvider` — потоковый поставщик минутных свечей с брокера (Finam gRPC) на **несколько
символов** (T-25). На каждый символ — свой `symbolStream` и своя горутина `runReader`. Множество РОБОТОВ
на один символ = несколько подписчиков на один стрим. Ячейка деградации = **символ**: при потере его
потока эскалируются ВСЕ владельцы символа, остальные символы продолжают работать (AC-HAPPY.6/EDGE.5).

## Ключевые сущности

```go
// подписчик, получающий свечу (движок робота): вызывается СИНХРОННО из processQueue
type RealtimePriceSubscriber interface {
    SendPrice(ctx context.Context, price *store.PriceCandle) error
}
```

- `symbolStream` — per-symbol стрим: `barChan`, `subscribers []*subscriberQueue`, `owners []streamOwner`,
  `reconnectAttempts`, `backoff`, `stopped/streamClosed` (под `s.mu`), `ctx/cancel`.
- `subscriberQueue` — очередь одного подписчика: `queue` (буфер 100), горутина `processQueue`.
- `streamOwner` — владелец стрима (робот): колбэки `onLost` + метрики; живут в `owners[]`,
  эскалируются на разрыв (`emitLost`), исчерпание (`emitExhausted`), успешный реконнект (`emitReconnected`).

## Место в коде
- `internal/price/provider/realtime_provider.go` — провайдер: `NewRealtimePriceCandleProvider`,
  `Subscribe(subscriber, symbol)`, `Unsubscribe`, `IsRunning(symbol)`, `Stop(symbol)`, `Run`.
  Опции `WithReconnect(ReconnectConfig)`, `WithClock`.
- `ReconnectConfig` — backoff: `InitialBackoff` (1s), `MaxBackoff` (30s), `MaxAttempts` (5).
- Хранилище свечей/история: `internal/price/provider/provider.go`, `converter.go`,
  `internal/price/cache/`, `internal/price/gluer/`.
- Провязка робота: `internal/trading_robot/engine/engine.go` (движок — подписчик),
  `internal/di/factory.go` (`NewRealtimePriceCandleProvider`).

## Как течёт поток (факты, важные для политики)
- **Реплей при подключении/переподключении:** брокер шлёт историю последних ~5 часов (~300 свечей)
  burst'ом; прошедшие минуты помечаются `cachedCandle` сверкой (движок, `engine.go`).
- **Тиковой поток:** текущая формирующаяся минута приходит на каждый тик (десятки–сотни свечей/мин,
  тот же `Datetime`) — это НЕ 1 свеча/мин. Движок решает 1 раз/мин (dedupe `handledMinute`).
- **Разрыв канала** (`barChan` закрыт) → `reconnect()` с нарастающим backoff; исчерпание `MaxAttempts`
  → терминальный путь: пометить `stopped`, `cancel()`, отцепить подписчиков, снять стрим,
  `emitExhausted` + вызвать `onLost` у всех владельцев (shared-stream, каждый робот останавливает себя).
- **НЕ глобальный `cancel()` процесса** при потере одного символа (соотв. T-24/AC-HAPPY.6).

## Течение в `runReader` / `reconnect`
1. `runReader` читает `barChan`; на выходе бара — сброс `reconnectAttempts=0`, `dispatchBar(bar)`.
2. `dispatchBar` копирует срез подписчиков и **отпускает `s.mu` до рассылки** (не держит лок стрима).
   Защита роутинга: свеча с чужим `Ticker` отбрасывается (AC-HAPPY.2/10).
3. Рассылка — **блокирующий send** в очередь подписчика, прерываемый `<-sq.ctx.Done()`:
   ```go
   select {
   case sq.queue <- candle:
   case <-sq.ctx.Done():
   }
   ```
4. `subscriberQueue.processQueue` в своей горутине: `sq.subscriber.SendPrice(sq.ctx, price)` — синхронно,
   с контекстом подписчика (порядок + прерывание блокирующей отправки при остановке).
5. `reconnect()`: backoff-ожидание вне лока, отменяемое по `ctx.Done()`; на успехе — новое подключение,
   `emitReconnected(ownersAll, symbol)`.

## Грабли
- **Backpressure/ослепление реконнекта (открытая проблема T-29):** блокирующий send в `dispatchBar`
  стоит внутри `runReader` → `barChan` не читается; зависший подписчик A блокирует доставку B того же
  символа и мешает обнаружить разрыв соединения. T-29 (drop-политика: same-minute replace +
  evict-oldest-minute, буфер 100→512–1024) — **запланирована, в код НЕ внедрена** — видишь старую
  блокирующую версию — это ожидаемо.
- `dispatchBar` копирует подписчиков и держит лок стрима — только копирование/чтение, рассылка вне лока.
- Изоляция между символами есть (per-symbol runReader); изоляция ВНУТРИ символа между подписчиками —
  отсутствует до T-29.
- `IsRunning(symbol)` — читает `s.stopped` под `s.mu` (не только `p.mu`), иначе data race (пойман `-race`).
- Не блокировать `Unsubscribe`/`Stop` поверх очереди: `wg.Wait()` ждёт завершения `processQueue`, который
  ждёт `SendPrice` — контракт «`SendPrice` обязан уважать ctx».
- **Завершение движка (t-44/t-45): НИКОГДА не закрывать канал цен движка, пока жив `processQueue`.**
  Порядок в `runner.terminate` — `Unsubscribe` (остановить очередь цен) → `cancel()` → `facade.Stop()`
  (снять воркер AsyncBus, любая терминация) → терминация в `done`. Правила:
  (1) движок `SendPrice` обязан уважать и ctx, и канал уведомления `priceDone` — селектить его в том же
  select, что и отправку (фикс паники «send on closed channel» в `logs5`); (2) `Unsubscribe` ДО `cancel()`,
  чтобы очередь была остановлена раньше, чем `close(e.prices)` в `run()`; (3) `facade.Stop` на криш-пути
  обязателен — иначе воркер AsyncBus остаётся зарегистрирован и авто-рестарт падает «already registered»
  (t-45, аномалия logs6).
- Свежая минута важна (вход решения), реплей-дыра не восстанавливается — при дропе жертвуют самой
  старой необработанной минутой (FIFO), не новой.

## Тестирование
- `internal/price/provider/realtime_provider_test.go`: Subscribe, рассылка баров, множественные
  подписчики, Stop, переподключение после закрытия канала, исчерпание попыток, мультисимвольная
  изоляция и роутинг-защита, конкурентные подписчики. Тайминги — через `WithClock`.
- Регресс-цель T-29 (ещё не покрыт): «зависший подписчик A не блокирует доставку B».

## Смежно
- Исторический провайдер для прогрева: `internal/price/provider/latest_candles_provider.go`,
  адаптер транспорта `internal/price/provider/adapter.go`, `internal/finam/client/`.
- Наблюдаемость стримов/дропов — в [[robot-metrics]] (T-26).
