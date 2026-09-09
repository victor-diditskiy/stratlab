# Proposal: RealtimePriceCandleProvider — поддержка нескольких символов

_Статус: проект (черновик к реализации)_
_Обновлено: 2026-09-04_
_От: proposal.md — раздел «Мультисимвольный ценовой провайдер» (выделен в отдельный файл)_

## Контекст

В T-23 построена общая инфраструктура multi-робота (общий `PositionBook` + per-робот
`RobotPositionFacade` + общий `Executor` + общий `AsyncBus`). Единственный реальный технический блокер
для запуска N роботов на **разных символах** в одном рантайме — текущий односимвольный ценовой
провайдер (Вариант B из architecture-proposal.md). Данный документ фиксирует работы по его переводу
на несколько символов.

## Ключевой факт (влияет на дизайн)

**Движок не фильтрует свечи по символу** в цикле `run()` (`internal/trading_robot/engine/engine.go`) —
он считает, что провайдер шлёт только свечи его символа. Поэтому при мультисимвольном провайдере
**роутинг по символам обязан выполнять сам провайдер** (`dispatchBar` на свой `symbolStream`), иначе
робот A обработает свечи робота B (dedupe по минуте + позиция A → некорректные решения).

Исходное состояние (`internal/price/provider/realtime_provider.go`):
- одиночные поля `p.symbol/p.ticker/timeframe/running/stopped/reconnectAttempts/streamClosed/backoff`,
  единый `stream/barChan`;
- `Run` блокирует второй символ (`if p.running`);
- `dispatchBar` шлёт ВСЕМ подписчикам все свечи (веер, без фильтра по символу);
- `Subscribe(subscriber)` без указания символа; `Unsubscribe(subscriber)` без символа.

`store.PriceCandle` содержит `Ticker` — пригодится для защитной фильтрации в `dispatchBar`.

## Файл

`internal/price/provider/realtime_provider.go` (+ тесты `realtime_provider_test.go`).

## Целевой дизайн

Ввести per-symbol контекст вместо одиночных полей. Остановка и продюсера, и консьюмера — через
**дочерние контексты** (per-symbol и per-subscriber), очередь **не закрывается** (`close` исключён —
закрытие канала и есть источник гонки «send on closed channel»):

```go
// symbolStream — состояние одного ценового потока на символ ("TICKER@MIC").
type symbolStream struct {
    symbol    string
    ticker    string
    timeframe marketdata.TimeFrame

    ctx    context.Context // дочерний; отмена = Stop(symbol)/исчерпание → выход runReader/reconnect
    cancel context.CancelFunc

    stream  BarStreamer
    barChan <-chan *store.PriceCandle

    subscribers []*subscriberQueue          // переехали сюда из провайдера
    mu          sync.Mutex                   // лок stream (список подписчиков/reconnect-поля)

    // reconnect per-символ
    cfg               ReconnectConfig // параметры backoff, унаследованы при Run (находка №2)
    backoff           time.Duration   // текущая пауза (стартует с cfg.InitialBackoff)
    reconnectAttempts int
    streamClosed      bool
    stopped           bool // Stop(symbol)/исчерпание — стрим не «воскрешать» (reconnect не поднимает)
    after             func(time.Duration) <-chan time.Time // инъектируемый timer (clock); nil → time.After

    wg sync.WaitGroup // горутина runReader этого стрима (Stop(symbol) ждёт её)

    // потеря именно ЭТОГО символа → эскалация только своего робота
    onReconnectExhausted func()
}

// ReconnectConfig — параметры переподключения ценового потока (находка №2).
// Значения по умолчанию соответствуют текущим пакетным константам.
type ReconnectConfig struct {
    InitialBackoff time.Duration // стартовая пауза перед переподключением (default: 1s)
    MaxBackoff     time.Duration // потолок экспоненциальной паузы (default: 30s)
    MaxAttempts    int           // лимит попыток переподключения (default: 5)
}

// WithReconnect — провайдерская опция: задаёт ReconnectConfig, наследуемый в каждый symbolStream
// при Run (находка №2). Убирает хак прямой записи `provider.initialBackoff` в тесте.
func WithReconnect(cfg ReconnectConfig) Option

// WithClock — провайдерская опция: инъектируемый таймер (форма time.After) для детерминированного
// таймингового reconnect-теста (никаких реальных time.Sleep). nil-значение по умолчанию = time.After.
// Прод-путь при этом НЕ теряет отменяемость: reconnect ждёт select {<-stream.ctx.Done(); <-after(d)}.
func WithClock(after func(time.Duration) <-chan time.Time) Option

// subscriberQueue — очередь/воркер одного подписчика на один стрим.
type subscriberQueue struct {
    subscriber RealtimePriceSubscriber
    queue      chan *store.PriceCandle
    ctx        context.Context // дочерний; отмена = Unsubscribe/Stop(symbol)
    cancel     context.CancelFunc
    wg         sync.WaitGroup
}

type RealtimePriceCandleProvider struct {
    client BarStreamCreator
    ctx    context.Context
    cancel context.CancelFunc // глобальный стоп ВСЕХ символов (Stop())

    mu      sync.Mutex
    streams map[string]*symbolStream // key = полный symbol
    // Отдельного провайдерского wg НЕТ: горутины учтены per-stream stream.wg,
    // глобальный Stop() итерирует стримы и дожидается их wg.

    cfg   ReconnectConfig              // default-конфиг, наследуется в каждый стрим при Run (находка №2)
    after func(time.Duration) <-chan time.Time // инъектируемый clock (default: time.After)
}

// Option — функциональная опция конструктора NewRealtimePriceCandleProvider (WithReconnect/WithClock).
type Option func(*RealtimePriceCandleProvider)
```

Ключевое следствие дизайна: `processQueue` и `dispatchBar` выходят/отменяют отправку по
`<-sq.ctx.Done()`; `runReader`/`reconnect` — по `<-stream.ctx.Done()` и `stream.stopped`. Канал
очереди не закрывается, поэтому «send on closed channel» невозможен по построению. Тот же `sq.ctx`
передаётся как `ctx` в `SendPrice` (вместо глобального `p.ctx`) — блокирующая отправка в unbuffered
канал движка прерывается при остановке именно этого символа/подписчика, а не всего процесса.

## Изменения API

- Убрать глобальные `p.symbol/p.ticker/p.running/p.stopped/reconnect*` → они становятся полями
  `symbolStream`. Общие `p.ctx/p.cancel/p.client/p.streams` остаются.
- Конструктор `NewRealtimePriceCandleProvider(client, opts ...Option)` — принимает провайдерские
  опции **`WithReconnect(cfg)`** (ReconnectConfig → `<provider>.cfg`) и **`WithClock(after)`**
  (`<provider>.after`); без опций — значения по умолчанию (1s/30s/5, `time.After`) (находка №2).
- `Run(ctx, symbol, timeframe, onLost func())` — создаёт `symbolStream` для symbol и его дочерний
  `stream.ctx` (от внешнего ctx); `onLost` переносится в `stream.onReconnectExhausted` (решение B
  по находке №1: колбэк приходит в Run, отдельного сеттера нет). При создании стрима наследует
  `<provider>.cfg` и `<provider>.after` в `stream.cfg`/`stream.after` — reconnect каждого символа
  использует собственную копию параметров (находка №2). Валидация формата
  (`strings.Contains(symbol, "@")`, `GetTickerFromSymbol`) — здесь, как сейчас. Повторный `Run` на
  уже открытый символ — ошибка. Горутина-наблюдатель: `<-ctx.Done()` → **`Stop(symbol)`** (НЕ
  глобальный `Stop()`) — остановка одного робота гасит только его символ в общем провайдере.
- `Subscribe(subscriber, symbol)` — подписка на конкретный символ. Стрим обязан быть поднят через
  `Run` (если `streams[symbol]` нет — ошибка). Создаёт `subscriberQueue` с дочерним `sq.ctx` и
  добавляет его в `stream.subscribers`; запускает `processQueue`. Заменяет `Subscribe(subscriber)`.
- `Unsubscribe(subscriber, symbol)` — роутинг в нужный stream; `sq.cancel()` + удаление из
  `stream.subscribers` под `stream.mu`; `processQueue` завершается по `sq.ctx.Done()`. Очередь
  **не закрывается**. Стрим при нуле подписчиков живёт (владелец — `Run`).
- `dispatchBar(stream, candle)` — разослать свечу **только подписчикам своего stream**: копию списка
  под `RLock`, отправка `select { case sq.queue <- candle; case <-sq.ctx.Done() }` (отмена при
  отписке). Для защиты дополнительно сверить `candle.Ticker == stream.ticker` (пропустить чужой).
- `Stop(symbol)` — остановить один символ: `stream.cancel()` (выход runReader/reconnect),
  `sq.cancel()` всех подписчиков (выход processQueue), закрыть стрим, дождаться `stream.wg`,
  удалить из `streams`. Идемпотентно. `Stop()` без аргумента — остановить все стримы.
- Колбэк потери потока — **параметр `Run(ctx, symbol, timeframe, onLost)`**, а не отдельный метод
  (решение B по находке №1): per-symbol, чтобы исчерпание одного символа эскалировало только
  робота-владельца, а не вызывало `cancel()` всего процесса. Отдельный `SetOnReconnectExhausted`
  отсутствует (бессимвольный вариант исключён как неоднозначный).
- `SendPrice(sq.ctx, price)` — вызывается с контекстом подписчика, а не общим `p.ctx` (см. дизайн).

## Поведение reconnect

- `reconnect()` целиком в `symbolStream`: экспоненциальный backoff по `stream.cfg`
  (`InitialBackoff → MaxBackoff`, лимит `MaxAttempts`), подъём своего `NewBarStreamWithChannel`.
  Задержка ожидания между попытками — **отменяемая** во всех путях:
  `select { case <-stream.ctx.Done(): return false; case <-stream.after(delay): }`, где
  `after` — инъектируемый таймер (nil → `time.After`; важная №1 ревью: сохранена отменяемость
  backoff при Stop(symbol)/Stop(), иначе поток в фазе ожидания блокировал бы `stream.wg.Wait()`
  до `MaxBackoff`). Выход по `<-stream.ctx.Done()` и проверка `stream.stopped` (стрим
  **не пересоздаётся** после Stop(symbol)/исчерпания).
- `Stop(symbol)`: `stream.cancel()` → закрыть стрим → канал `barChan` закроется → `runReader` по
  `!ok` войдёт в `reconnect()` → тот увидит `stream.stopped`/`ctx.Done()` и вернёт false → `runReader`
  завершится; `Stop(symbol)` ждёт `stream.wg`, затем удаляет стрим из `streams`. Утечки/«воскрешения»
  стрима нет.
- Исчерпание попыток → `stream.onReconnectExhausted()` (эскалация робота-владельца), `stream.cancel()`
  и `sq.cancel()` всех подписчиков (их `processQueue` завершаются — без утечки горутин), стрим
  помечается `stopped` и отцепляется из `streams`; остальные символы продолжают жить.

## Тесты (добавить в `realtime_provider_test.go`)

1. Два символа в одном провайдере — оба получают СВОИ свечи.
2. Свеча символа A **не** доставляется воркеру/движку символа B (защита роутинга; до отправки решения).
3. Отписка последнего подписчика закрывает стрим; повторная подписка — новый стрим.
4. Reconnect одного символа не трогает другой; исчерпание одного символа зовёт его
   `onReconnectExhausted`, остальные работают.
5. Существующие тесты одиночного символа продолжают проходить (с обновлённой сигнатурой `Subscribe`).
6. Тайминговый reconnect-тест — детерминированный через инъектируемый clock (`WithClock`), без
   реальных `time.Sleep`: `reconnect` ждёт по инъектированному `after(d)` (канал из `select`,
   управляется тестом), а не спит по-настоящему (находка №2). Прямая запись
   `provider.initialBackoff` убирается в пользу `NewRealtimePriceCandleProvider(client, WithReconnect(cfg))`.

## Критерий готовности

- Один провайдер на процесс обслуживает N символов; каждый движок получает ТОЛЬКО свечи своего символа.
- Потеря/исчерпание reconnect одного символа не останавливает остальных.
- Существующее поведение одиночного символа не регрессирует.
