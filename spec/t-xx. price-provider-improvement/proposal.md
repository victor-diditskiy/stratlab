# Proposal: Улучшение обработки потери соединения с брокером у мультисимвольного провайдера цен

## Контекст

`RealtimePriceCandleProvider` (`internal/price/provider/realtime_provider.go`) — мультисимвольный
провайдер потоковых цен. На каждый символ держится свой `symbolStream` с per-symbol reconnect
(backoff 1s→30s, `MaxAttempts=5`). При исчерпании попыток стрим символа останавливается и вызывается
колбэк `onLost`.

Модель развёртывания: несколько СИМВОЛОВ (каждый — свой ценовой стрим), несколько РОБОТОВ на один
конкретный символ (много подписчиков на один стрим — `Subscribe` уже поддерживает
`subscribers []*subscriberQueue`). Значит ячейка деградации = **символ**; при его потере нужно явно
оповестить ВСЕХ роботов-подписчиков этого символа, остальные символы продолжают работать.

## Проблема

Три очевидных варианта поведения при потере соединения неоднозначны:

1. **Останавливать только пострадавший символ (текущий).** Риск «молчаливой» остановки стратегий
   символа: при исчерпании провайдер тихо квиряет очереди подписчиков (`sq.cancel()`), а движок просто
   «зависает» на `select` чтения `e.prices` — канал `prices` провайдер НЕ закрывает (`engine.go:160-255`).
   Робот числится в статусе `running`, но не торгует.
2. **Graceful degradation всей системы.** Система будет часто останавливаться: потеря 1 символа из N
   (экзотика, делистинг, неликвидные фьючерсы) роняет всех.
3. **Бесконечный ретрай.** ТС фактически не работают, и нет точки эскалации (`onLost` не сработает
   никогда → система не узнает о недоступности символа).

Дополнительные факты из кода:
- Текущая продакшен-провявка `onLost = cancel()` (`cmd/trading_robot/main.go:189`) на единственный
  символ гасит весь процесс и фиксирует это как **штатную** остановку (`RobotRunStopped`/`MarkStopped`),
  а не как сбой — вводит дежурного в заблуждение.
- Ни один из 3 вариантов не ловит кейс «канал жив, а цены не идут» (TCP не рвётся → reconnect не
  срабатывает) — нужен staleness watchdog.
- Транспортное gRPC-соединение, скорее всего, общее (`adapter.go` делегирует в `go-finam-grpc`): блёстка
  коннекта рвёт все server-streaming RPC разом.

## Стандарт индустрии

Во всех продакшн-торговых системах и OMS/EMS: **«нет данных» ≠ «не торгуем» — их разделяет статус
доступности.** Символ без цены помечается `untradeable`: стоп новых ордеров, существующие позиции по
риск-политике, и главное — **не молчать** (явный статус в БД/UI + alerting + авто-восстановление).
Фреймворки (vn.py, CCXT, Backtrader-live) — reconnect-loop + per-symbol availability-флаг; недоступный
инструмент исключается из торговли, а не роняет систему. Circuit breaker (resilience4j/Hystrix): после
N сбоев — открыть цепь, перейти на медленный heartbeat-поллинг, авто-закрытие после восстановления.

## Принятое решение: гибрид «исправленный вариант 1»

База — **пер-символьная изоляция** (blast-radius = символ). Её дефект («тихая остановка») устраняется
тремя слоями, которых сейчас нет:

1. **Явное уведомление подписчиков о потере символа.** При исчерпании reconnect (или staleness)
   провайдер вызывает опциональный метод `OnSymbolLost(symbol, reason)` у ВСЕХ подписчиков символа;
   движок эскалирует это в `errChan` (не «зависает» молча), робот завершается с явным статусом.
2. **Per-symbol staleness watchdog.** Детекция «нет свежей свечи за N минут» независимо от состояния
   канала — ловит кейс, который не ловит ни один из 3 вариантов.
3. **Явный статус вместо тихой остановки.** Потеря потока символа фиксируется как `RobotRunCrashed` +
   `RobotService.MarkError` с маркером `ExitReason = symbol_price_stream_lost` (не как штатный `stopped`).

**Границы решения (scope):**
- Whole-system stop применяется ТОЛЬКО при потере общего ресурса (общая сессия/соединение). На v1
  пер-символьный путь покрывает и его: при падении транспорта деградируют все символы разом.
- Бесконечный ретрай — внутренняя backoff-политика с потолком (`MaxAttempts` уже есть); после потолка →
  деградация + alerting.
- Авто-восстановление на v1 — «fail loudly + перезапуск супервизором» (новый код не нужен; `StartRun` →
  `CloseStuckRuns` закрывает зависший running-run). In-process per-symbol recovery — явным «швом» на v2.
- Отдельный enum-статус и миграцию БД НЕ вводим на v1: спасаемся `RobotRunCrashed` + маркером в
  `ExitReason` + структурированным сообщением; alerting группируется по ExitReason.

## Анализ кода (ключевые файлы)

| Файл | Роль |
|---|---|
| `internal/price/provider/realtime_provider.go` | мультисимвольный провайдер, `symbolStream`, `reconnect()`, `onReconnectExhausted`, опции `WithReconnect`/`WithClock` |
| `internal/trading_robot/engine/engine.go` | движок робота: читает `e.prices`, `escalate`/`escalateOnce` в небуферизованный `errChan`, порог ошибок стратегии |
| `cmd/trading_robot/main.go` | entrypoint: `Run(ctx,symbol,timeframe,onLost=cancel())`, цикл завершения (errCh error → Crashed+MarkError; closed → штатный stop) |
| `internal/trading_robot/robot_service.go`, `run_manager.go` | статусы робота/запуска (`MarkError`, `Finish`, `CloseStuckRuns`) |
| `internal/store/robot_run.go`, `robot.go` | перечисления статусов |
| `internal/price/provider/adapter.go`, `latest_candles_provider.go` | транспорт (общий gRPC), исторический провайдер для прогрева |

## План реализации (фазы)

### Фаза 1 — Провайдер: явное уведомление подписчиков о потере символа
Файл: `internal/price/provider/realtime_provider.go`
- Опциональный интерфейс и sentinel (не ломают `RealtimePriceSubscriber`):
  ```go
  type DegradableSubscriber interface {
      OnSymbolLost(ctx context.Context, symbol string, reason error)
  }
  var ErrSymbolLost = errors.New("поток цен символа потерян")
  ```
- Единый терминальный путь из exhaustion-ветки `reconnect()`:
  ```go
  func (s *symbolStream) loseStream(reason error)
  ```
  Порядок: `stopped=true; streamClosed=true; cancel()` → снимок `subscribers`, `nil` → вне лока
  `sq.cancel(); sq.wg.Wait()` → `removeStream` → для каждого подписчика `type-assert DegradableSubscriber`
  → `OnSymbolLost` → `onReconnectExhausted()`.
- Exhaustion-ветка вызывает `loseStream(fmt.Errorf("%w: символ %s, исчерпаны попытки переподключения", ErrSymbolLost, s.symbol))`.

Тесты (`realtime_provider_test.go`): `TestProviderDegradableSubscriberNotifiedOnExhaustion`,
`TestProviderDegradableOnlyForOwnSymbol`, `TestProviderDegradablePlainSubscriberNoPanic`,
`TestProviderLoseStreamNoLeak`.

### Фаза 2 — Провайдер: per-symbol staleness watchdog
Файл: `internal/price/provider/realtime_provider.go`
- Поля `staleAfter` на провайдере и `symbolStream` (наследование как `cfg`), опция
  `func WithStaleness(d time.Duration) Option` (0 = выключено).
- В `runReader` одноразовое «окно тишины» через инъектируемый `s.after` (паттерн `WithClock`),
  перевооружается при каждой доставленной свече (`armStale()`, nil если выключено); при срабатывании →
  `loseStreamOnStale()` → `loseStream(...)`.

Тесты: `TestProviderStalenessTimesOut`, `TestProviderStalenessResetByCandle`,
`TestProviderStalenessDisabledByDefault`, `TestProviderStalenessFromReconnectedStream`.

### Фаза 3 — Движок: явная реакция на потерю символа
Файл: `internal/trading_robot/engine/engine.go`
```go
func (e *engine) OnSymbolLost(_ context.Context, symbol string, reason error) {
    err := fmt.Errorf("%w: символ %s, движок остановлен", reason, symbol)
    e.logger.Error("CRITICAL потеря потока цен символа", zap.Error(err), zap.String("symbol", symbol), zap.Bool("critical", true))
    e.escalate(err)
}
```
`Engine`-интерфейс не меняется; движок остаётся подписанным через `Subscribe(eng, symbol)`.

Тесты (`engine_test.go`): `TestEngine_OnSymbolLostEscalatesToErrChan`,
`TestEngine_OnSymbolLostIsTerminal`, `TestEngine_PlainCandlePathUnaffected`.

### Фаза 4 — main.go: явный статус вместо тихой остановки + wiring staleness
Файлы: `cmd/trading_robot/main.go`, `internal/di/factory.go`
- `onLost` → только observability (лог/alert), БЕЗ глобального `cancel()`; жизненным циклом управляет
  эскалация движка через errCh.
- В errCh-ветке ошибок — `classifyExit(err) (reason string, isSymbolLost bool)` через
  `errors.Is(errors.Cause(err), provider.ErrSymbolLost)`; для symbol-lost: `Finish(..., RobotRunCrashed,
  exitReasonSymbolLost, ...)` + `MarkError`. Константа `exitReasonSymbolLost = "symbol_price_stream_lost"`.
- Wiring: `WithStaleness(окно)` при сборке провайдера в `internal/di/factory.go` (напр. 5 мин).

Тесты (`cmd/trading_robot/main_test.go`): `TestClassifyExit_SymbolLost`, `TestClassifyExit_GenericError`,
`TestClassifyExit_NilSafe`.

### Фаза 5 — Авто-восстановление (v1 vs v2)
- **v1:** fail loudly + перезапуск супервизором (новый код не нужен). При рестарте `StartRun` →
  `CloseStuckRuns` закрывает зависший running-run; новый run со свежим `Run` + прогрев истории.
- **v2 (шов, не строим):** in-process per-symbol recovery watcher — probe `NewBarStreamWithChannel`,
  при возврате живой свечи re-Run стрима, повторная Subscribe, новый `engine.New`+re-Run+прогрев.
  Барьер: `engine.Run` одноразовый (errChan закрывается) → реинстанциация движка. В errCh-ветке на
  symbol-lost оставить точку ветвления «пересоздать движок символа».

## Критические файлы
- `internal/price/provider/realtime_provider.go` (+ `_test.go`)
- `internal/trading_robot/engine/engine.go` (+ `_test.go`)
- `cmd/trading_robot/main.go` (+ новый `main_test.go`)
- `internal/trading_robot/robot_service.go`, `run_manager.go`, `internal/store/robot_run.go`
- `internal/di/factory.go`

## Явные исключения (scope)
- Работаем в main-чекayте `/Users/vdiditskiy/go/src/github.com/victor-diditskiy/finam-downloader`
  (мультисимвольный код и движок есть именно там; worktree session1 — старый односимвольный вариант).
- `RealtimePriceSubscriber`, `Engine`, `Run/Subscribe/Stop` сигнатуры не меняются; новые методы — через
  отдельные опциональные интерфейсы.
- Миграция БД и новый enum-статус — НЕ делаем на v1.

## Верификация
1. `go build ./...`, `go vet ./...` в main-чекayте.
2. `go test ./internal/price/provider/...`, `go test ./internal/trading_robot/engine/...`,
   `go test ./cmd/trading_robot/...` (детерминированные тайминги через `WithClock`).
3. Ручной сценарий на фейковом `BarStreamCreator`: после `MaxAttempts` исчерпания → `IsRunning==false`,
   degradable-движок получает `OnSymbolLost`, робот завершается `RobotRunCrashed` с
   `ExitReason=symbol_price_stream_lost` (не «штатный» stopped); при «тишине» (канал жив, свечей нет) —
   срабатывает staleness watchdog. `go test -race` на связанных пакетах.
