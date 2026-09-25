# Этап доработок (fixes) — статус

1. ✅ **Выполнено.** 🔴 Критично: восстановленная позиция не попадает в state sink → не закроется в БД

main.go:86 создаёт StoreEventSink, main.go:89 вызывает RestoreOpenPositions, который через strategy.RestorePosition кладёт позицию во внутреннее состояние стратегии (openOrder). Но ничего не сообщается sink-у.

Sink отслеживает открытую позицию в памяти (openPosID map[symbol], заполняется только в OnPositionOpened — sink.go). Для восстановленной позиции записи нет. Когда позиция закрывается по расписанию:

- strategy эмитит OnPositionClosed → sink.OnPositionClosed → takeOpenPosition(symbol) возвращает "" → событие логируется и пропускается (sink.go), ClosePosition в БД не вызывается;
- закрывающий ордер тоже не связывается с позицией (PositionID = nil).

Итог: после любого рестарта с открытой позицией finam_positions.is_open навсегда остаётся TRUE — при каждом следующем рестарте позиция снова «восстанавливается» (ложный повторный стейт, нарушение checkpoint фазы 6 «повторная доставка не дублирует»).

Решение: «источник истины — БД» (фолбэк в sink, self-healing)

Добавить помощник resolveOpenPosition(ctx, symbol):
- быстрый путь — openPosID[symbol] из памяти;
- мисс — запрос открытой позиции робота по символу из finam_positions (GetOpenPositionsByRobot(ctx, robotID) + фильтр symbol && is_open) — не кэшируем результат в map автоматически, просто используем.

Применение:
- OnPositionClosed: posID := takeOpenPosition(symbol); если пусто → resolveOpenPosition из БД; если всё ещё нет → skip (легитимный случай). Затем ClosePosition + линковка.
- OnOrderPlaced: PositionID — сначала из памяти, при миссе из БД (для закрывающего ордера найдет восстановленную позицию).

2. ✅ **Выполнено.** 🟠 Средне: движок глотает runtime-ошибки стратегии → робот «running» при неработающей стратегии

engine.run() при ошибке HandleCandle только логирует (engine.go), в errCh она не попадает. errCh (читаемый в main.go:127) получает лишь стартовые ошибки getHistory/GetTime.

Следствие по main.go:127-137: пока движок жив, select висит на errCh и сигнале. Если стратегия систематически падает (например, биржа недоступна, конфиг кривой), робот так и остаётся в статусе running, хотя фактически не торгует — это расходится с AC-ERR (робот должен уйти в error при сбое). (Отмечу: есть тест TestEngine_Run_HandleCandleError, который сознательно закрепляет «ошибка не уходит в errChan», — так что это осознанный дизайн движка, но для жизненного цикла робота он создаёт слепую зону.)

Рекомендация: добавить в движок счётчик/канал ошибок стратегии (или флаг «стратегия в ошибке»), который main использует для перевода робота в error. Либо вынести робота в error по метрике/здоровью.

3. ✅ **Выполнено.** 🟠 Средне: context.Background() → нет штатной остановки движка

main.go:36 — неотменяемый контекст. Движок завершается только по ctx.Done() (engine.go:78), но этот сигнал никто не шлёт. При SIGINT (main.go:120-126) останавливается лишь провайдер цен (realTime.Stop()), а горутина движка продолжает работать до выхода процесса. Чистого завершения движка (с корректным доведением состояния стратегии/sink) нет.

Рекомендация: ctx, cancel := context.WithCancel(...) и cancel() в ветке сигнала перед Finish/MarkStopped.

4.  Гонка при старте: компоненты запускаются до готовности других

Проблема:
text

eng.Run(ctx, symbol)     // запускает движок в горутине, возвращает errCh
priceProvider.Run(ctx)   // запускает поток цен

Между этими строчками движок уже работает, но может не получить историю или начать обрабатывать свечи до подписки.

Риск:

    Стратегия получит HandleCandle без исторических данных (пустой PriceHistory)

    OrderPlacer может попытаться отправить ордера до полной инициализации клиента

Решение:
```golang
// Ввести waitgroup или синхронизацию:
type EngineReady struct { sync.WaitGroup }

// В engine.Run:
ready.Add(1)
go func() {
if err := eng.initHistory(ctx, symbol); err != nil {
errCh <- err
return
}
ready.Done()
// основной цикл
}()

// В main:
ready.Wait()
priceProvider.Run(ctx)
```

5. Потеря событий при эскалации

Проблема (из sink.go):
go

const defaultSinkErrorThreshold = 5
// При 5 ошибках подряд вызывается onFatal -> engine.stop()
// Но события, которые вызвали эти ошибки, уже потеряны

Стратегия сгенерировала OrderPlacedEvent → он попал в буфер/канал → persistence упал → робот остановился, но ордер в брокере уже исполнен. При перезапуске состояние не восстановится.

Решение:
```golang
// 1. Сделать sink синхронным с retry
type RetryableSink struct {
    store   Store
    maxRetries int
    backoff   time.Duration
}

func (s *RetryableSink) OnOrderPlaced(ctx context.Context, ev OrderPlacedEvent) {
    for i := 0; i < s.maxRetries; i++ {
        if err := s.store.SaveOrder(ctx, ev); err == nil {
            return
        }
        time.Sleep(s.backoff)
    }
    // Если все retries упали - логируем fatal
    log.Fatal("persistence failed after retries")
}
```
