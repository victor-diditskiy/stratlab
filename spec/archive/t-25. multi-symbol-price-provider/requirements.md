# Требования: RealtimePriceCandleProvider — несколько символов (t-25)

## Резюме задачи
Перевести односимвольный потоковый ценовой провайдер `RealtimePriceCandleProvider`
(`internal/price/provider/realtime_provider.go`) на обслуживание N символов в одном инстансе:
per-symbol контекст стрима вместо одиночных полей, роутинг свечей по символу, per-symbol reconnect
и эскалация. Это снимает последний технический блокер запуска нескольких торговых роботов на разных
символах в одном рантайме (Вариант B из t-24/architecture-proposal.md, Ступень 1).

## Уточнения (решения заказчика)
- [Q] Как задаётся timeframe стрима символа (в `Subscribe` его нет)?
  [A] Только через `Run(ctx, symbol, timeframe)`. `Subscribe(subscriber, symbol)` подписывается на уже
  существующий (поднятый через `Run`) стрим; если такого стрима нет — ошибка.
- [Q] Ломать ли совместимость с текущими односимвольными сигнатурами?
  [A] Полная замена: старые сигнатуры убираются, обновляются все потребители (main.go, deprecated,
  тесты). Оставшиеся обёртки не требуются (микросервис один и внутренний).
- [Q] Как трактовать `IsRunning()` в multi-symbol?
  [A] Per-symbol: `IsRunning(symbol)` — есть ли живой стрим именно для этого символа.

## Финальные требования

### Дизайн структуры
1. Ввести per-symbol контекст `symbolStream` вместо одиночных полей провайдера. Каноническая
   структура полей — в `proposal.md` («Целевой дизайн», единый источник истины; требование не
   дублирует точный список полей, чтобы не расходиться с ним). По обязанностям стрим несёт:
   `symbol/ticker/timeframe`; `stream/barChan`; дочерний `stream.ctx/cancel` (жизненный цикл
   `runReader`/`reconnect`); `subscribers[]*subscriberQueue` (каждый с дочерним `sq.ctx`, треб. 21);
   лок `mu`; reconnect-поля (`backoff/reconnectAttempts/streamClosed`) + `stopped`; `wg` (runReader);
   `onReconnectExhausted`.
2. Провайдер хранит `map[symbol]*symbolStream` (`streams`), общий `client/ctx/cancel`, общий `mu`
   (защита карты стримов). Отдельного провайдерского `wg` НЕТ: каждая горутина учтена per-stream
   (`stream.wg`); глобальный `Stop()` итерирует стримы и дожидается их `stream.wg` (треб. 23).
3. Убрать глобальные `p.symbol/p.ticker/p.timeframe/p.running/p.stopped/p.stream/p.barChan/
   p.backoff/p.reconnectAttempts/p.streamClosed/p.onReconnectExhausted` — они становятся полями
   `symbolStream`. Общие `p.ctx/p.cancel/p.client/p.streams/p.mu` остаются; **провайдерского `p.wg`
   нет** (все горутины учтены per-stream `stream.wg`, треб. 2/23).

### АПИ (полная замена односимвольного)
4. `Run(ctx, symbol, timeframe, onLost func()) error` — создаёт/поднимает `symbolStream` для `symbol`
   с явным timeframe (решение Q1), дочерним `stream.ctx` и колбэком потери потока `onLost` (переносится
   в `stream.onReconnectExhausted`; решение B по находке №1 — колбэк приходит в Run, отдельного сеттера
   нет). Валидация формата символа (`strings.Contains(symbol, "@")`, `tools.GetTickerFromSymbol`) —
   здесь. Повторный `Run` на уже открытый символ — ошибка. `Run` после глобального `Stop()` — ошибка:
   признак «провайдер остановлен» — `p.ctx.Err() != nil` (глобальный `Stop()` отменяет `p.ctx`,
   отдельного `p.stopped` нет; AC-ERR.1). По отмене внешнего `ctx` горутина-наблюдатель
   вызывает **`Stop(symbol)`** (НЕ глобальный `Stop()`): остановка одного робота гасит только его
   символ в общем провайдере, остальные символы/роботы продолжают жить (AC-EDGE.10). Если `ctx` уже
   отменён на момент вызова `Run`, watcher немедленно зовёт `Stop(symbol)` — стрим создаётся и тут же
   штатно останавливается (не ошибка).
5. `Subscribe(subscriber, symbol) error` — подписка конкретного подписчика на конкретный символ.
   Если `streams[symbol]` нет — ошибка (стрим обязан быть поднят через `Run`, решение Q1);
   если стрим уже остановлен — ошибка. Создаёт `subscriberQueue` (буфер, напр. 100) с дочерним
   `sq.ctx` и добавляет его в `stream.subscribers` под `stream.mu`; запускает `processQueue`.
   **Уточнение №3 (гранулярность):** на один символ — РОВНО ОДИН `Run`/один `symbolStream` (повторный
   `Run` на тот же символ — error, AC-EDGE.2). При этом НЕСКОЛЬКО РАЗНЫХ подписчиков на один и тот же
   стрим допустимы (fan-in): каждому идут свечи этого символа (AC-HAPPY.11). Повторный `Subscribe`
   ТОГО ЖЕ `(subscriber, symbol)` — error (AC-EDGE.3), чтобы `Unsubscribe` оставался однозначным.
6. `Unsubscribe(subscriber, symbol) error` — роутинг в нужный stream; `sq.cancel()` + удаление из
   `stream.subscribers` под `stream.mu`; `processQueue` завершается по `sq.ctx.Done()`. Очередь
   **не закрывается** (`close` исключён, треб. 21). При удалении последнего подписчика stream
   **не** закрывается (стримом владеет `Run`, треб. 7/AC-EDGE.9).
7. `Stop(symbol) error` — остановить один символ в строгом порядке (жизненный цикл, треб. 20):
   `stream.cancel()` → закрыть стрим → `sq.cancel()` всех подписчиков → дождаться `stream.wg`
   (runReader), затем убрать из `streams`. Идемпотентно на отсутствующий/уже остановленный символ
   (no-op); `runReader`/`reconnect` после этого стрим не «воскрешают» (AC-ERR.5).
8. `Stop() error` — остановить ВСЕ стримы (полный выход процесса); идемпотентно.
9. Колбэк потери потока — per-symbol, передаётся **параметром `Run(ctx, symbol, timeframe, onLost)`**
   (решение B по находке №1); метод `SetOnReconnectExhausted` НЕ существует. Обоснование per-symbol:
   при исчерпании reconnect одного символа эскалируется ТОЛЬКО робот-владелец символа, а не весь
   процесс (критерий готовности t-25, изоляция). Бессимвольный колбэк исключён как неоднозначный
   («исчерпание какого символа?» — выразить одной функцией нельзя). Отдельная регистрация «до Run»
   не нужна: колбэк приходит в том же вызове, что создаёт стрим.
10. `IsRunning(symbol) bool` — есть ли активный (не остановленный) стрим для символа (решение Q3).
    Ранее одиночный `IsRunning()` убирается.

### Роутинг свечей
11. `dispatchBar(stream, candle)` — разослать свечу ТОЛЬКО подписчикам своего `stream`
    (не веером по всем): копию списка подписчиков под `stream.mu.RLock`, отправка в очередь
    `select { case sq.queue <- candle; case <-sq.ctx.Done() }` — при отмене подписчика
    (Unsubscribe/Stop) отправка отменяется, «send on closed channel» невозможен (треб. 21).
    Для защиты дополнительно сверять `candle.Ticker == stream.ticker` (при несовпадении —
    пропустить чужую свечу). `candle.Ticker` гарантированно заполнен голым тикером:
    прод-адаптер (`adapter.newPriceCandle` ставит `Ticker: normalizeTicker(symbol)`) и тестовый
    хелпер `createTestCandle(symbol, ...)` (находка №4). Сверка остаётся строгой (equality).
12. Движок (`engine.run`) НЕ фильтрует свечи по символу и полагается на провайдер: поэтому роутинг
    по символам обязан выполняться в провайдере (треб. 11) — робот A получает только свечи символа A.

### Reconnect (per-symbol)
13. `reconnect()` целиком живёт в `symbolStream`: экспоненциальный backoff по `stream.cfg`
    (`InitialBackoff → MaxBackoff`, лимит `MaxAttempts`), подъём СВОЕГО `NewBarStreamWithChannel`.
    Выход по `<-stream.ctx.Done()` и проверка `stream.stopped` — стрим **не пересоздаётся** после
    `Stop(symbol)`/исчерпания (треб. 20). Сброс счётчика попыток при успешном приходе бара.
13.1 **ReconnectConfig + инъектируемый clock (находка №2).** Пакетные константы
    `initialReconnectBackoff/maxReconnectBackoff/maxReconnectAttempts` заменяются типом
    `ReconnectConfig{InitialBackoff, MaxBackoff, MaxAttempts}` (default 1s/30s/5, наследование в
    провайдера). Конструктор принимает опции `WithReconnect(cfg)` и
    `WithClock(after func(time.Duration) <-chan time.Time)` (`Option func(*RealtimePriceCandleProvider)`).
    При `Run` провайдерские `cfg`/`after` наследуются в `stream.cfg`/`stream.after` (копия per-символ);
    `stream.after == nil` → `time.After`. Задержка между попытками reconnect — **отменяемая** во всех
    путях: `select { case <-stream.ctx.Done(); case <-stream.after(delay) }` (сохранена отменяемость
    backoff при `Stop(symbol)`/`Stop()`, важная №1 ревью; иначе поток в фазе ожидания блокировал бы
    `stream.wg.Wait()` до `MaxBackoff`). Это убирает
    хак прямой записи `provider.initialBackoff` в тайминговом тесте и делает reconnect-тест
    детерминированным через инъектированный таймер (никаких настоящих `time.Sleep` в ожидании
    backoff).
14. Исчерпание попыток символа → `stream.onReconnectExhausted()` (эскалация робота-владельца символа);
    `stream.cancel()` + `sq.cancel()` всех подписчиков (их `processQueue` завершаются — без утечки
    горутин, треб. 22), стрим помечается `stopped`/мёртвым и отцепляется из `streams`; остальные
    символы продолжают работать. Глобального `cancel()` всего процесса в провайдере на потерю одного
    символа НЕТ (эскалацию выполняет колбэк владельца).

### Потребители (полная замена)
15. Обновить `cmd/trading_robot/main.go`: один вызов `Run(ctx, symbol, timeframe, onLost)` с колбэком
    потери потока внутри (вместо отдельного `SetOnReconnectExhausted`), затем `Subscribe(eng, symbol)`.
    `onLost` отменяет контекст этого робота, а не глобальную отмену процесса (семантика текущей
    эскалации сохраняется на уровне робота).
16. Обновить `cmd/trading_robot_deprecated/main.go` (все вызовы Subscribe/Run) под новую сигнатуру.
17. `internal/store.PriceCandle` не меняется (поле `Ticker` уже есть и используется для защитной
    фильтрации в треб. 11).

### Тесты
18. В `realtime_provider_test.go` добавить: (1) два символа в одном провайдере — каждый получает СВОИ
    свечи; (2) свеча символа A не доставляется подписчику символа B (защита роутинга); (3) отписка
    поведения при последнем подписчике + повторная подписка; (4) reconnect одного символа не трогает
    другой; исчерпание одного зовёт его `onReconnectExhausted`, другие живут; (5) существующие тесты
    одиночного символа проходят с обновлённой сигнатурой. Плюс новые AC на конкурентность и
    жизненный цикл (AC-EDGE.11, AC-ERR.4/5).
    **Скоуп переработки существующих тестов (не «обновление сигнатуры», а содержательная
    миграция):** методы/поля, которые исчезают или меняют форму —
    `provider.subscribers`, `provider.mu` (слой -> per-stream `stream.mu`), `provider.running`,
    `IsRunning()` без аргумента -> `IsRunning(symbol)`, `dispatchBar(candle)` -> `dispatchBar(stream,
    candle)` (тест маршрутизирует свечу в конкретный стрим, добытый через `Run`/`streams`),
    `Subscribe(subscriber)` -> `Subscribe(subscriber, symbol)`, `SetOnReconnectExhausted(fn)` ->
    параметр `onLost` в `Run(ctx, symbol, timeframe, onLost)` (метод удалён),
    `createTestCandle(...)` -> `createTestCandle(symbol, ...)` (проставляет `Ticker` для защитной
    сверки, находка №4). Reconnect-тайминг (находка №2): вместо хака
    `provider.initialBackoff = ...` и реальных `time.Sleep` тайминговые кейсы строятся через
    `NewRealtimePriceCandleProvider(client, WithReconnect(cfg), WithClock(after))`, где `after` —
    канал-стенография таймера (тест закрывает канал/управляет им для детерминированного ожидания,
    а select по-прежнему отменяем по `stream.ctx.Done()`). Затрагиваемые кейсы:
    `TestNewRealtimePriceCandleProvider`,
    `TestProviderRun`, `TestProviderSubscribe`, `TestProviderSendsBarsToSubscriber`,
    `TestMultipleSubscribers`, `TestProviderStopWithSubscribers`, `TestProviderReconnectsAfterChannelClose`,
    `TestProviderGivesUpAfterMaxReconnectAttempts`, `TestConcurrentSubscribers`.
19. Проект компилируется целиком (`go build ./...`); `go test ./internal/price/provider/...` зелёный.

### Дизайн конкурентности (контексты вместо close)
20. Жизненный цикл `runReader` per-stream: `reconnect()` выходит по `stream.ctx.Done()`/`stream.stopped`
    и НЕ пересоздаёт стрим после `Stop(symbol)`/исчерпания. `Stop(symbol)` ждёт `stream.wg` перед
    удалением стрима из `streams`, чтобы не оставалось плавающей горутины и не было use-after-free.
21. Очереди подписчиков **не закрываются** (`close` на `sq.queue` запрещён). Остановка продюсера и
    консьюмера — только через дочерние контексты: `stream.ctx` (per-symbol) и `sq.ctx` (per-subscriber).
    `dispatchBar` и `processQueue` слушают `<-sq.ctx.Done()`; `runReader`/`reconnect` — `stream.ctx.Done()`.
    Этим «send on closed channel» исключён по построению (AC-EDGE.11). `SendPrice` вызывается с
    `sq.ctx` (не глобальным `p.ctx`) — блокирующая отправка в движок прерывается при остановке именно
    этого подписчика/символа. Глобальный `Stop()` (треб. 23) останавливает каждый стрим → `sq.cancel()`
    каждого подписчика, поэтому для выхода `processQueue` достаточно `<-sq.ctx.Done()`; отдельный
    `<-p.ctx.Done()` в select не обязателен (может быть добавлен для раннего выхода).
22. При исчерпании попыток символа провайдер сам завершает его подписчиков: `sq.cancel()` каждого →
    `processQueue` выходит, без утечки горутин. То же для `Stop(symbol)`. (Дополняет треб. 14.)
23. `Stop()` (все символы) отменяет `p.ctx` (глобальный признак для dispatchBar), итерирует стримы и
    для каждого выполняет Stop-семантику треб. 7, дожидаясь всех `stream.wg` (общего провайдерского
    `wg` нет). Общий `p.ctx` при остановке ОДНОГО символа НЕ отменяется (треб. 7/14) — изоляция
    символов.

## Критерий готовности
- Один провайдер на процесс обслуживает N символов; каждый движок/подписчик получает ТОЛЬКО свечи
  своего символа.
- Потеря/исчерпание reconnect одного символа не останавливает остальных (эскалация per-symbol).
- Существующее поведение одиночного символа не регрессирует (тесты треб. 18.5).

## Область изменений
- Домены этого сервиса: price/provider (RealtimePriceCandleProvider + его тесты);
  cmd/trading_robot/main.go и cmd/trading_robot_deprecated/main.go (потребители API).
- Зависимости от других сервисов: нет (локальный микросервис, внешний Finam API не меняется).
