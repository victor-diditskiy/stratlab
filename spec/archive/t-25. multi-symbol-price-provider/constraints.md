# Ограничения: RealtimePriceCandleProvider — несколько символов (t-25)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md (ошибки через `pkg/errors` + wrap; интерфейсы там же где используются)
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md (testify; для провайдера — mock BarStreamCreator)

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/price/provider/realtime_provider.go` — ввести тип `symbolStream` и
  `RealtimePriceCandleProvider.streams map[symbol]*symbolStream` вместо одиночных полей
  → AC-HAPPY.1/3, AC-EDGE.1/2.
- ОБЯЗАН: `internal/price/provider/realtime_provider_test.go` — добавить multi-symbol кейсы и
  обновить существующие под новую сигнатуру → AC-HAPPY.1-11, AC-EDGE.1-13, AC-ERR.1-6.
- ОБЯЗАН: `cmd/trading_robot/main.go` и `cmd/trading_robot_deprecated/main.go` — обновить вызовы
  Run/Subscribe/SetOnReconnectExhausted/Stop под multi-symbol API → AC-HAPPY.3, треб. 15/16.
- НЕ ДОЛЖЕН: менять `internal/store/price_candle.go` (`PriceCandle` уже содержит `Ticker`) —
  защитная фильтрация использует его без изменений (треб. 17) → AC-HAPPY.10.
- НЕ ДОЛЖЕН: менять `internal/trading_robot/engine/engine.go` — движок НЕ фильтрует свечи по
  символу; роутинг по символам обязан остаться в провайдере (треб. 12) → AC-HAPPY.2.
- НЕ ДОЛЖЕН: менять DI (провайдер остаётся singleton-инстансом на процесс, треб. 2) — точка
  сборки multi-робота вне скоупа этой задачи.

### Компоненты
- ОБЯЗАН: `symbolStream` — локализует всё per-symbol состояние: `symbol/ticker/timeframe`,
  дочерний `ctx/cancel`, `stream/barChan`, `subscribers[]*subscriberQueue`, `mu sync.Mutex`,
  reconnect-поля, `stopped bool`, `wg sync.WaitGroup` (runReader), `onReconnectExhausted func()`
  → AC-HAPPY.1-7.
- ОБЯЗАН: `subscriberQueue` несёт дочерний `ctx/cancel` (per-subscriber) в дополнение к
  `subscriber/queue/wg` (треб. 21) → AC-EDGE.11/12, AC-ERR.4.
- ОБЯЗАН: **очереди не закрываются (`close` на `sq.queue` запрещён)**. Остановка продюсера и
  консьюмера — ТОЛЬКО отменой контекстов: `dispatchBar`/`processQueue` селектят на `<-sq.ctx.Done()`,
  `runReader`/`reconnect` — на `stream.ctx.Done()`/`stream.stopped`. Этим «send on closed channel»
  исключён по построению (треб. 21, AC-EDGE.11). `SendPrice` вызывается с `sq.ctx`, не с общим `p.ctx`.
  Не использовать атомарный флаг вместо локов — он не закрывает TOCTOU между отправкой и close.
- ОБЯЗАН: дисциплина блокировок: `p.mu` защищает только карту `p.streams`; `stream.mu` защищает
  `stream.subscribers`/reconnect-поля. Не держать длинные ожидания (backoff в `reconnect`) под
  локом — ожидание вне лока, как сейчас (треб. 13) → AC-EDGE.11.
- ОБЯЗАН: `dispatchBar(stream, candle)` копирует список подписчиков своего stream под `RLock` и
  шлёт только им; обязательная сверка `candle.Ticker == stream.ticker` (пропуск чужой) (треб. 11)
  → AC-HAPPY.2, AC-HAPPY.10.
- ОБЯЗАН: жизненный цикл per-stream (треб. 20): `Stop(symbol)` = `stream.cancel()` → закрыть стрим →
  `sq.cancel()` подписчиков → дождаться `stream.wg` (runReader) → удалить из `streams`. `reconnect()`
  выходит по `stream.ctx.Done()`/`stream.stopped` и НЕ пересоздаёт стрим после Stop/исчерпания.
  → AC-ERR.5, AC-ERR.6.
- ОБЯЗАН: эскалация при исчерпании reconnect ТОЛЬКО через `stream.onReconnectExhausted()` символа
  (заполняется из **параметра `onLost` вызова `Run`**, отдельного сеттера нет — решение B по
  находке №1), без глобального `p.cancel()` на потерю одного символа; исчерпание завершает
  `sq.cancel()` своих подписчиков (без утечки processQueue) (треб. 14/22) → AC-HAPPY.7, AC-ERR.4.
- ОБЯЗАН: watcher в `Run` (по отмене внешнего ctx) вызывает **`Stop(symbol)`**, НЕ глобальный
  `Stop()` — иначе остановка одного робота в общем провайдере гасит все символы (треб. 4, AC-EDGE.10).
- ОБЯЗАН: `Unsubscribe(sub, symbol)` — одна логическая подписка на пару; повторный `Subscribe` на ту
  же пару — error; `Stop(symbol)`/`Stop()` идемпотентны с защитой от двойной остановки (`stopped`/
  отсутствие в `streams`) (треб. 6-8/23, AC-EDGE.3/6/7/9, AC-ERR.3/6).
- ОБЯЗАН: **гранулярность (Уточнение №3, треб. 5):** на один символ ровно один `Run`/один
  `symbolStream` (повторный `Run` на тот же символ — error, AC-EDGE.2); НЕСКОЛЬКО РАЗНЫХ подписчиков
  на один стрим допустимы (fan-in, каждому идут свечи символа, AC-HAPPY.11); повторный `Subscribe`
  ТОГО ЖЕ `(sub, symbol)` — error (AC-EDGE.3). Дублирование символа между роботами частично гасится
  на втором `Run`; полная валидация списка роботов — вне скоупа (t-24).
- ОБЯЗАН: **никакого провайдерского `wg`** — все горутины учтены per-stream `stream.wg`; глобальный
  `Stop()` итерирует стримы (треб. 2/23). Зафиксировано: порядок `Stop(symbol)` принципиален —
  `stream.cancel()` → закрыть стрим → **`sq.cancel()` подписчиков ДО** `stream.wg.Wait()` (именно
  `sq.cancel()` разблокирует `dispatchBar`/`processQueue`, зависшие на полной очереди/блокирующей
  `SendPrice` в движок) → удалить из `streams` (треб. 7/20).
- ОБЯЗАН: **ReconnectConfig/WithClock (треб. 13.1, находка №2)** — заменить пакетные константы
  `initialReconnectBackoff/maxReconnectBackoff/maxReconnectAttempts` типом
  `ReconnectConfig{InitialBackoff,MaxBackoff,MaxAttempts}` (default 1s/30s/5). Конструктор
  `NewRealtimePriceCandleProvider(client, opts ...Option)` с опциями `WithReconnect(cfg)` и
  `WithClock(after func(time.Duration) <-chan time.Time)` (Option = `func(*RealtimePriceCandleProvider)`).
  При `Run` провайдерские значения наследуются в `stream.cfg`/`stream.after` (копия per-символ).
  Backoff — переход с констант на `stream.cfg`; задержка ожидания в `reconnect` — через
  `select { case <-stream.ctx.Done(); case <-stream.after(delay): }` (nil-`after` = `time.After`),
  т.е. **отменяемая во всех путях** (важная №1 ревью: поток в backoff не должен блокировать
  `Stop(symbol)`/`Stop()`, которые ждут `stream.wg`). Не использовать `time.Sleep` для ожидания.
  Цель: убрать хак прямой записи `provider.initialBackoff` в тесте и сделать тайминговый
  reconnect-тест детерминированным (AC-HAPPY.6/12).
- ОБЯЗАН (мелкая фиксация): `Run` с уже отменённым внешним `ctx` немедленно останавливает символ
  через watcher (штатно, не ошибка) → AC-EDGE.13.
- ОБЯЗАН (мелкая фиксация): выход `processQueue`/`dispatchBar` на глобальном `Stop()` обеспечивается
  per-symbol `sq.cancel()` (Stop() итерирует стримы и отменяет подписчиков); отдельный
  `<-p.ctx.Done()` в select не обязателен (треб. 21/23).
- ОБЯЗАН (мелкая фиксация): признак «провайдер остановлен» для `Run` после глобального `Stop()` —
  `p.ctx.Err() != nil` (глобальный `Stop()` отменяет `p.ctx`), отдельного `p.stopped` нет → AC-ERR.1,
  треб. 4.

### Тестирование
- ОБЯЗАН: покрыть multi-symbol роутинг (AC-HAPPY.1/2), per-symbol reconnect и эскалацию
  (AC-HAPPY.6/7), idempotent Stop/Unsubscribe (AC-EDGE.6/7), защиту роутинга по Ticker (AC-HAPPY.10),
  конфигурируемый backoff и детерминированный тайминг reconnect (AC-HAPPY.12).
- ОБЯЗАН: **детерминированный reconnect-тайминг (AC-HAPPY.12)** — тайминговые кейсы строить через
  `NewRealtimePriceCandleProvider(client, WithReconnect(cfg), WithClock(after))`, где `after`
  возвращает канал, которым тест управляет (закрытие → «истекла задержка») и который составлен с
  `stream.ctx.Done()` в `select` (отменяемость сохранена); НЕ использовать реальные `time.Sleep`/
  `time.After` в ожидании backoff и НЕ писать напрямую в неэкспортируемое поле
  `provider.initialBackoff` (существующий хак удаляется).
- ОБЯЗАН: отсутствие «send on closed channel» при конкурентных dispatchBar и Stop/Unsubscribe —
  многократный прогон под `-race` (AC-EDGE.11). Жизненный цикл runReader/reconnect и idempotent
  стоп — AC-ERR.5/6.
- ОБЯЗАН: проверки утечки горутин `processQueue`/`runReader` при Unsubscribe/исчерпании/Stop(symbol)
  (AC-EDGE.12, AC-ERR.4) — через `-race` и проверку счётчиков wg/goroutine.
- ОБЯЗАН: **мигрировать существующие тесты на новые сигнатуры и внутренние поля**, а не только
  добавить новые: исчезают `provider.subscribers/provider.mu/provider.running/IsRunning()/
  dispatchBar(candle)/Subscribe(subscriber)/SetOnReconnectExhausted(fn)` → per-symbol формы
  (`IsRunning(symbol)`, `dispatchBar(stream, candle)`, `Subscribe(sub, symbol)`, колбэк потери —
  параметр `onLost` в `Run`), `createTestCandle(...)` → `createTestCandle(symbol, ...)` (проставляет
  `Ticker` для защитной сверки, находка №4). Список
  затронутых кейсов — треб. 18 (t-25 requirements). → AC-HAPPY.9, треб. 18.
- ОБЯЗАН: полный пакет `go test ./internal/price/provider/...` зелёный; проект `go build ./...`
  (после обновления потребителей) (треб. 19, AC-HAPPY.9).

## Область изменений
Создать: нет новых файлов (правки в существующих).
Изменить:
- `internal/price/provider/realtime_provider.go` — multi-symbol рефакторинг.
- `internal/price/provider/realtime_provider_test.go` — новые + обновлённые тесты.
- `cmd/trading_robot/main.go`, `cmd/trading_robot_deprecated/main.go` — новые сигнатуры API.
Не трогать:
- `internal/store/price_candle.go`, `internal/trading_robot/engine/engine.go`,
  `internal/di/container.go` — роутинг и фильтрация остаются в провайдере (треб. 12/17).
