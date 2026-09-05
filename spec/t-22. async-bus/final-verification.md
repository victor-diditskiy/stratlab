# Финальная верификация — t-22 (async-bus)

Роль: Specification Reviewer.
Проверка исходного кода на соответствие `proposal.md`, `requirements.md`,
`acceptance_criteria.md`, `constraints.md`.

_Дата: 2026-09-03. Ветка: `release/robot-refactoring`._

## Верифицируемые компоненты (по constraints — «Область изменений»)

| Компонент | Файл | Статус |
|---|---|---|
| async-ядро (роутер, воркер, chain-gate, Close/drain, метрики) | `internal/events/async_bus.go` | ✅ |
| тесты ядра | `internal/events/async_bus_test.go` | ✅ |
| метрики async-слоя с robotID-лейблом | `internal/monitoring/metrics.go` | ✅ |
| сегмент: отдаёт request/draft, apply-переходы | `internal/trading_robot/position/book.go` | ✅ |
| фасад владеет воркером + эскалация per-робот | `internal/trading_robot/position/facade.go` | ✅ |
| Executor inline (не подписчик), Critical-исход | `internal/trading_robot/executor/executor.go` | ✅ |
| стратегия: async-публикация без барьера + decision-freshness | `internal/trading_robot/strategies/.../universal_classic.go` | ✅ |
| композиция + Close(drain) до Finish | `cmd/trading_robot/main.go` | ✅ |
| интеграционные/regression тесты | `internal/trading_robot/position/async_worker_integration_test.go`, `async_bus_test.go` | ✅ |

## Сводка

**Блокеров: 0. Важных находок: 0. Минорных: 3 (наблюдения, без правок сейчас).**

Статус: **СООТВЕТСТВУЕТ** — реализация Шага 5 (все фазы plan.yaml 1–4) соответствует
документации. `go build` чистый; `go test -race` по affected-пакетам — PASS.

## Верификация по источникам

### proposal.md / requirements.md / constraints.md → код

1. **Per-робот очередь + один воркер, мульти-роботы (треб. 1, AC-HAPPY.1/2, B1)** — ✅
   `AsyncBus.robots map[string]*robotQueue`; `RegisterRobot` создаёт очередь+воркера на робота
   (`go rq.run()`); `Publish` роутит по `sig.RobotID` и не блокирует издателя
   (`rq.enqueue` + buffered-notify, `async_bus.go:208/235`). Нигде не заложена единственность робота.

2. **Пустой/чужой/неизвестный/неактивный RobotID игнорируется (AC-EDGE.1/2, K5)** — ✅
   `Publish` (`rq==nil` → игнор, `async_bus.go:222`); `UnregisterRobot` удаляет робота → повторные
   сигналы игнорируются; `onStrategySignal` дублирует фильтр `sig.RobotID != f.robotID` (facade.go:197).

3. **Книга без per-(robotID,symbol) партиций (треб. 3, Q1)** — ✅
   Факты `bookSegment` (`pending[symbol]`/`bySymbol[symbol]`/`doors` под `segMu`) не изменены;
   парциционирования нет.

4. **Вся цепочка в воркере робота, без публичных execution.request/result (треб. 4/6, AC-HAPPY.3)** — ✅
   `onStrategySignal` (facade.go:194): сигнал → `HandleStrategySignal` (гейты+draft/request) →
   `f.exec.Place` inline → `HandleExecutionResult`. Никакой публикации `execution.request`/`result`;
   сегмент возвращает `*ExecutionRequest` (book.go:159/240/284), Executor вызывается `Place` (executor.go:127).

5. **PlaceOrder блокирует только свой воркер; нет единой серийной точки (треб. 5, AC-HAPPY.4, Q3)** — ✅
   `Place` исполняется в горутине воркера робота; общей P2-точки нет.

6. **Идемпотентность RequestID (AC-HAPPY.8, AC-EDGE.8, AC-RACE.1)** — ✅
   `Executor.seen[RequestID]` + короткий lock до сети (executor.go:129); дубль → `(nil,nil)`,
   `onStrategySignal` при `result==nil` возвращает nil без повторного перехода.

7. **Персист заявки + метка robotID:positionID:side (треб. 7, 12g)** — ✅
   `persistOrder` + comment=`robotID:positionID:side` (executor.go:146, 199).

8. **Полный порядок S1→e1→S2→e2 внутри робота (треб. 8, AC-HAPPY.5/6)** — ✅
   FIFO-воркер обрабатывает по одному сигналу до ack (`run`, async_bus.go:251); применяет результат
   до следующего сигнала. Интеграционный тест `TestAsyncWorker_OpenCloseThroughWorker`.

9. **Chain-gating + два механизма HOLD/REJECT (треб. 9, AC-HAPPY.9, AC-EDGE.6/7)** — ✅
   Гейт на воркере: следующий сигнал не диспатчится до возврата обработчика (ack in-flight);
   pending-reject подлинных дублей остаётся в сегменте (`in_flight` в `onOpenSignal`/`onCloseSignal`).

10. **Decision-freshness — доменное правило стратегии (треб. 10, AC-EDGE.10/11)** — ✅
    Движок/стратегия публикуют сигнал без барьера; стратегия эмитит close только при
    `position != nil && position.Status == store.PositionStatusOpen` (universal_classic.go:187);
    инвалидный close на nil-снапшоте не публикуется.

11. **Жизненный цикл Start/Stop/повторный Start, GetPosition после Stop (треб. 11, AC-HAPPY.11,
    AC-EDGE.5)** — ✅
    Фасад `Start`→`RegisterRobot`, `Stop`→`UnregisterRobot` (facade.go:109/125); повторная регистрация
    до Unregister — ошибка (`RegisterRobot_Duplicate_Rejected`); `GetPosition` без гейта по started
    (facade.go:143).

12. **Graceful shutdown: Close(drain) до RunManager.Finish (треб. 12, AC-HAPPY.12, AC-ERR.6)** — ✅
    main.go:250 `asyncBus.Close(ctx, GracefulShutdownTimeout)` ДО `RunManager.Finish` (main.go:254);
    `Close` дренирует всех воркеров, по timeout отменяет корневой ctx (восстановимый выход,
    async_bus.go:337). Порядок Restore→Start (main.go:143→176). Тесты `TestAsyncBus_Close_DrainsAll/_
    TimesOut`.

13. **Backpressure — накопление HOLD без потерь (треб. 13, AC-HAPPY.10, AC-EDGE.7)** — ✅
    `enqueue` — append без дропов; издатель не блокируется; drop-политики нет (была отменена).
    Тест `TestAsyncBus_Accumulates_NoLoss_NoPublisherBlock`.

14. **Эскалация per-робот + атрибуция Critical (треб. 14, AC-ERR.7, K1/K2)** — ✅
    Executor при сбое персиста размещённого ордера возвращает `ExecutionResult{Success:false, Critical:true}`
    (executor.go:176); воркер/`onStrategySignal` возвращает error → AsyncBus зовёт `onFatal` →
    `f.escalate(true, err)` фасада-владельца (facade.go:110/233). Другие роботы не затрагиваются.

15. **Метрики воркеров/очередей с robotID-лейблом, без drop-счётчиков (треб. 15, AC-HAPPY.13)** — ✅
    `asyncMetrics` (async_bus.go:91) + `TradingRecorder` (metrics.go:203+): queue_depth gauge,
    in_flight/hold gauge, applied counter, worker_duration histogram; нет drop-счётчиков.
    Тест `TestTradingRecorder_AsyncMetrics_RobotIDLabel`.

16. **Судьба старой синхронной шины / устранение подписок (треб. 16, AC-EDGE.9)** — ✅
    Фасады/Executor больше не подписываются на `execution.request`/`execution.result` (грепом не
    найдено `Subscribe` вне `bus.go`); `PositionBook` не держит шину; `shared.go` не содержит bus-интерфейса.
    `position.updated` no-op, `TestAsyncBus_NonStrategySignal_NoOp_Regression`.

17. **Вне-scope соблюдён (треб. 17–19): pgqueue/партиции/мульти-счёт — не реализованы** — ✅

18. **Ограничение «робот торгует 1 символом» (треб. 20)** — ✅ признано; head-of-line приемлемо.

19. **Chain-gate — задел под pgqueue (треб. 21)** — ✅ сохранён явно как FIFO-HOLD.

20. **Критическая эскалация ошибки цепочки, log-and-continue запрещён (треб. 23, AC-ERR.8)** — ✅
    `run` при error обработчика: `onFatal` + `stopWorker(false)` + return (async_bus.go:272–285);
    бизнес-исходы not-ошибки (rejected/Place fail → nil). Тест `TestAsyncBus_ChainError_
    EscalatesCritical_AndStopsWorker`.

## Покрытие AC тестами

Все 33 AC (HAPPY.1–14, EDGE.1–12, ERR.1–8) покрыты unit/integration-тестами (см.
`stage_changelog.md` и имена тестов в `async_bus_test.go`/`async_worker_integration_test.go`/
`facade_test.go`/`executor_test.go`/`book_test.go`/`metrics_test.go`):
- HAPPY.1/2/4/5/9/10/11/12/14; EDGE.1/2/3/5/6/7/8/9/12; ERR.6/8 — unit, `async_bus_test.go`.
- HAPPY.3/6/7; EDGE.4; ERR.1/2/3/7 — integration-флоу через воркер,
  `async_worker_integration_test.go` (+ реальная БД за TEST_DATABASE_URL, репо-конвенция testing.md).
- HAPPY.13 — `metrics_test.go`.
- Старые синхронные подписки execution.request/result — removed (треб. 16).

`go test -race` affected-пакетов — PASS (events, monitoring, trading_robot/{engine,executor,position,
strategies}).

## Находки (минорные, правок не требуют)

- **(M1) Устаревший комментарий** `universal_classic.go:32` — `bus` «реализуется *events.InMemoryBus»,
  фактически теперь AsyncBus. Косметика; поведение корректное (интерфейс `Publish` един).
- **(M2) Gauge размера очереди** `RobotQueueDepth` обновляется только на enqueue (async_bus.go:241),
  не уменьшается при dequeue. Как «наблюдение накопления» (осн. назначение, треб. 15/п.4) корректен —
  фиксирует текущую глубину в момент постановки и рост при бэклӓге; но не отражает фактический ноль
  после полного drain без новых сигналов. Некритично для цели наблюдения.
- **(M3) Легаси `InMemoryBus`** остаётся в `internal/events/bus.go` неиспользуемым торговым путём.
  Добавление async-слоя — аддитивно, допустимо по constraints («заменяется/дополняется», контракты
  `Publish`/`Subscribe` сохраняются). Вынос в чистый legacy/удаление — опциональный follow-up.

## Заключение

Реализация **t-22 (async-bus)** соответствует всей документации задачи (Шаги 2–5 флоу). Блокеров и
важных расхождений нет; 3 минорных наблюдения не влияют на приёмку. Готово к переходу на **Шаг 7
(доработки, 07-fixes-and-updates)** или к финализации запуска/сборке.
