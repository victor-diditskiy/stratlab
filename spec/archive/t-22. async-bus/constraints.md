# Ограничения: async-bus (T-22)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md (testify; интеграционные — реальная БД)
- Домен → .claude/skills/domain/trading-strategy.md (контракт порядка, RequestID/PositionID,
  цепочка Signal→PM→Executor→Result; события в internal/events/types.go)

Ниже — только специфика T-22.

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/events/async_bus.go` — async-доставка per-робот: роутер сигналов по `RobotID`
  в bounded-очередь робота + один воркер-горутина; собственные подписки/создание очередей →
  AC-HAPPY.1/2, AC-EDGE.1/2
- ОБЯЗАН: worker-цепочка робота, исполняющая `Signal → сегмент(pending+draft) → PlaceOrder(+persist)
  → применение результата` в одной горутине робота → AC-HAPPY.3/4/5/7, AC-ERR.1/2 —— вероятно в
  `internal/events/async_bus.go` или отдельном файле воркера; точное расположение — на impl-этапе
- ОБЯЗАН: chain-gate на воркере (in-flight по `(robot, symbol)`): не диспатчить следующий сигнал,
  пока предыдущий результат не применён → AC-HAPPY.9, AC-EDGE.6/10
- ОБЯЗАН: `Close(ctx, timeout)` с drain очередей всех роботов и ожиданием воркеров → AC-HAPPY.12,
  AC-ERR.6
- ОБЯЗАН: метрики воркеров/очередей (глубина очереди gauge, латентность воркера, in-flight, HOLD,
  применённые) с `robotID`-лейблом; drop-счётчиков НЕТ (дропы отменены, накопление без потерь) →
  AC-HAPPY.13 (треб. 13/15)
- НЕ ДОЛЖЕН: менять факты книги `bookSegment` (`pending[symbol]`, `bySymbol[symbol]`, `doors` под
  одним `segMu`) — without per-(robotID,symbol) partitions → AC-HAPPY.7 (решение Q1)
- ОБЯЗАН: реструктурировать методы-оркестраторы сегмента `onOpenSignal`/`onCloseSignal`: сегодня они
  сами `bus.Publish(ExecutionRequest)`; в воркерной модели сегмент ОТДАЁТ готовый request/draft,
  воркер размещает ордер (через разделяемый Executor), затем зовёт `applyOpenResult/applyCloseResult`.
  ФАКТЫ (`pending`/`byPos`/`bySymbol`) не меняются, меняется только поток вызовов → AC-HAPPY.3/7 (п.3)
- ОБЯЗАН: `Executor` становится разделяемым компонентом размещения (не подписчиком
  `execution.request`): сохраняет `seen`-идемпотентность, `persistOrder`, персист метки; вызывается
  воркером робота inline → AC-HAPPY.8, AC-ERR.3 (п.3/п.5)

- НЕ ДОЛЖЕН: вводить единую серийную точку исполнения (P2) на всех роботов → AC-HAPPY.4 (решение Q3)
- НЕ ДОЛЖЕН: делать `execution.request`/`execution.result` публичными async-хопами (цепочка
  выполняется в воркере робота) → AC-HAPPY.3 (решение Q6)
- НЕ ДОЛЖЕН: дропать торговые сигналы при переполнении очереди — сигналы накапливаются (HOLD,
  chain-gate) и обрабатываются без потерь → AC-EDGE.7/AC-HAPPY.10 (решение: drop отменён)

### Компоненты (роутер и контракты)
- ОБЯЗАН: роутер `Publish(signal) → queue(robotID)` с игнором пустого/чужого RobotID (K5) и
  неизвестного/неактивного робота → AC-EDGE.1/2. ВАРИАНТ A (реш. п.7): контракты `Publish`/`Topic()` и
  события (`StrategySignal`/`ExecutionRequest`/`ExecutionResult`) НЕ меняются — Router внутри async-слоя
  при `Publish(strategy.signal)` берёт `RobotID` и кладёт в очередь робота; публичного
  `Subscribe(strategy.signal)` от фасадов нет (единый получатель — воркер робота). КАЖДЫЙ робот
  регистрирует очередь/воркера в Router. При pgqueue Router = обёртка «очередь на робота».

### Компоненты (владелец воркера и эскалация)
- ОБЯЗАН: ВЛАДЕЛЕЦ воркера/очереди — РОБОТ-facade: `Start` создаёт очередь+воркера робота и
  регистрирует `robotID` в Router, `Stop` — дренирует/удаляет (вместо `ensureSubscribed/unsubscribe`);
  `SetFatalHandler(onFatal)` остаётся на фасаде, воркер зовёт его при эскалации → AC-HAPPY.11/EDGE.12,
  AC-ERR.7 (реш. п.7)
- ОБЯЗАН: `execution.request/result` остаются в types.go как value-objects (НЕ публикуются): сегмент
  возвращает `ExecutionRequest` воркеру, Executor вызывается inline и возвращает исход (в т.ч.
  `Critical`) → AC-HAPPY.3/8, AC-ERR.7
- ОБЯЗАН: очередь робота НАКАПЛИВАЕТ сигналы (HOLD, chain-gate), дропов нет; обработка — в порядке
  применения; издатель не блокируется → AC-EDGE.7, AC-HAPPY.10 (решение: drop отменён)
- ОБЯЗАН: async-слой проектируется под МУЛЬТИ-роботов (per-робот очередь/воркер с самого начала),
  даже при текущем одном роботе на процесс (B1) — структура и гейты не закладывают единственность
  робота → AC-HAPPY.1/14 (п.3)
- ОГРАНИЧЕНИЕ: робот торгует 1 СИМВОЛом — воркер сериализует все символы робота (head-of-line внутри
  робота при многих символах приемлем); мульти-символьное расширение вне scope → п.3, треб. 20
- ОБЯЗАН: порядок внутри робота обеспечивает FIFO-воркер; целостный chain-gate сохраняется ЯВНО как
  задел под pgqueue (in-flight lease), а не вырезается → треб. 21 (п.6)
- ОБЯЗАН: воркер робота сохраняет идемпотентность исполнения по `RequestID` (один RequestID = один
  ордер) и игнор результата с неизвестным `RequestID` → AC-HAPPY.8, AC-EDGE.3/8 (наследует AC-RACE.1/2)
- ОБЯЗАН: атрибуция Critical без отдельного топика-результата: разделяемый `Executor` возвращает
  воркеру исход с `Critical` (ордер у брокера, но не в БД) → воркер робота эскалирует ТОЛЬКО своего
  робота через фасад владельца (onFatal); broadcast/`hasPending` для атрибуции не нужны, остаются
  лишь RequestID-корреляция применения → AC-ERR.7/AC-ERR.6, треб. 14 (п.5)
- ОБЯЗАН: ошибка цепочки в async-воркере эскалируется КРИТИЧЕСКИ (до pgqueue): при error от обработчика
  воркер зовёт onFatal владельца (per-робот) и прекращает обработку сигналов робота; log-and-continue
  запрещён (потеря in-flight состояния); бизнес-исходы (AC-ERR.1/in_flight/duplicate_open/no_position)
  ошибками цепочки НЕ являются → треб. 23, AC-ERR.8
- ОБЯЗАН: воспроизведение переиспользуемых интерфейсов `bus` (`Publish`/`Subscribe`) там, где они
  уже определены (position/shared.go, executor/executor.go) — async-реализация под тем же контрактом,
  без расширения по месту использования

### Тестирование
- ОБЯЗАН: unit — роутинг по RobotID, chain-gate (удержание S(n) до ack), накопление (HOLD) без потерь
  (не drop-and-log — дропы отменены), повторная доставка RequestID, GetPosition после Stop,
  игнор чужого/неизвестного → AC-HAPPY.1/2/8/9/10/11, AC-EDGE.1/3/6/7/8/10
- ОБЯЗАН: unit — порядок S1→e1→S2→e2 и независимость двух роботов → AC-HAPPY.5/14
- ОБЯЗАН: integration (реальная БД) — open/close через воркер с персистом позиций/заявок;
  сбой размещения (≠критич.); критический сбой персиста ордера; graceful shutdown →
  AC-HAPPY.6/7/12, AC-ERR.1/2/3/6
- ОБЯЗАН: тесты не используют моки БД — только реальная БД (testing.md); фейки допустимы для
  `orderPlacer`/брокера

## Область изменений

**Создать:**
- `internal/events/async_bus.go` (async-доставка per-робот, роутер, воркер, chain-gate, Close)
- тесты к нему (`async_bus_test.go`)

**Изменить:**
- `internal/events/bus.go` — синхронная `InMemoryBus` заменяется/дополняется async-доставкой;
  контракты `Publish`/`Subscribe` и события (`types.go`) сохраняются
- `internal/trading_robot/engine` — публикация `strategy.signal` становится асинхронной (без
  барьера/ожидания результата)
- `internal/trading_robot/executor` — логика размещения/персиста вызывается из воркера робота
- `internal/trading_robot/position` — минимально: фасад провязывает воркер/очередь и эскалацию;
  факты книги не меняются
- `cmd/trading_robot/main.go` — композиция async-шины и роботов; ОБЯЗАНА перестроить последовательность
  остановки: `Close(drain)` воркеров встраивается ДО `RunManager.Finish` (закрытие `errCh` движка
  больше не гарантирует доигранную in-flight цепочку асинхронного воркера, п.2)

**Не трогать (без необходимости):**
- контракты событий (`internal/events/types.go`) — `StrategySignal`/`ExecutionRequest`/
  `ExecutionResult` как состав событий; `position.updated` остаётся no-op (A2) → AC-EDGE.9
- факты книги `bookSegment`/`book_recovery.go` — core без per-key партиций (решение Q1)
- персист `PositionStore`/`OrderStore` — без изменений схемы (интеграционные тесты проверяют переходы)
