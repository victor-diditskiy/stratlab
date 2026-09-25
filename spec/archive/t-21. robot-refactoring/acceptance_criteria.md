# Критерии приёмки: Рефакторинг торгового робота в event-driven (eventual) архитектуру (T-21)

Основано на `requirements.md`, в развитие `spec/t-20. trading-robot/acceptance_criteria.md`.

> **Базовая система AC (t-20) сохраняется.** AC ниже — рефакторинг-специфичные дельты:
> перенос пакета, Event Bus, разделение PM/Executor/Strategy, двухфазная позиция
> (`draft → open → closed/failed`), персист ордера через Executor, dedupe, эскалация
> через `WireFatal`. Внешние ссылки на t-20 помечаются префиксом `t-20:` (например,
> `t-20:AC-HAPPY.10/11`, `t-20:AC-ERR.3`), чтобы не смешиваться с нумерацией этого файла.

Формат: КОГДА / ТОГДА / ДОЛЖЕН.
Типы тестов: **unit** (движок/components с моками, как engine-тесты в t-20), **integration**
(store — реальная БД, `TEST_DATABASE_URL`, по `core/testing.md`), **e2e** (весь путь).

---

## Happy path

### AC-HAPPY.1 [Старт робота и восстановление позиций]
КОГДА робот запускается (Etap: bus → pm.Restore → executor → engine → price_provider)
ТОГДА PositionManager выполняет `Restore(ctx, symbol)` из БД до старта торговли
ДОЛЖЕН: `status = open` позиции робота подняты в память PM; повторный OPEN по ним не публикуется.
Тест: integration

### AC-HAPPY.2 [Открытие: сигнал → draft-позиция до исполнения]
КОГДА стратегия публикует `StrategySignal{Intent: IntentOpen, RequestID}` и PM валидирует риск
ТОГДА PM ставит `pending[symbol]=RequestID`, создаёт позицию `status = draft` в `finam_positions`
  (без `open_order_id`) и публикует `ExecutionRequest{RobotID, RunID, Exchange, symbol, side, size}`
ДОЛЖЕН: позиция существует в БД (`status = draft`) ДО вызова Executor — т.е. **draft создаётся
  до размещения открывающей заявки** (заявка ещё не отправлена брокеру; семантика draft: не
  открытая позиция); `position_events` зафиксировал `→ draft`.
Тест: integration

### AC-HAPPY.3 [Executor размещает ордер и персистит его]
КОГДА Executor получает `ExecutionRequest`
ТОГДА вызывает `OrderPlacer.PlaceOrder`, при успехе сохраняет ордер в `finam_orders`
  (`CreateOrder` с `RobotID`/`RunID`/`PositionID` из события) и публикует `ExecutionResult{success: true}`
ДОЛЖЕН: строка ордера в `finam_orders` с `position_id` из `ExecutionRequest.PositionID`
  (обязательное поле, NOT NULL; t-20:AC-EDGE.3/5).
Тест: integration

### AC-HAPPY.4 [Перевод позиции в open и связывание ордера]
КОГДА PM получает `ExecutionResult{success: true}` с `OrderID`
ТОГДА переводит позицию `draft → open` (`MarkOpen(id, openOrderID)`) и снимает `pending[symbol]`;
  обратная связь заявки (`finam_orders.position_id`) уже проставлена Executor'ом при `CreateOrder`
  (пост-хок `SetPositionID` PM не выполняет)
ДОЛЖЕН: `finam_positions.status = open`, `open_order_id` заполнен, ордер↔позиция связаны
  (посредством `position_id` заявки), `position_events` зафиксировал `draft → open`.
Тест: integration

### AC-HAPPY.5 [Закрытие позиции]
КОГДА стратегия получает открытую позицию и публикует `StrategySignal{Intent: IntentClose}` (на `CloseDealTime`)
ТОГДА PM валидирует наличие открытой позиции, публикует `ExecutionRequest`; Executor размещает закрывающий ордер,
  сохраняет ордер; по `ExecutionResult{success}` PM вызывает `ClosePosition`
ДОЛЖЕН: `finam_positions.status = closed` (+ `close_order_id`), `pending[symbol]` снят,
  `position_events` зафиксировал `open → closed`; повторного CLOSE нет.
Тест: integration

### AC-HAPPY.6 [Дедупликация свечей одной минуты]
КОГДА за одну минуту (`OpenDealTime`/`CloseDealTime`) приходят несколько fill-свечей
ТОГДА движок вызывает `HandleCandle` только для первой свечи минуты (dedupe)
ДОЛЖЕН: в течение минуты принимается только одно решение; вторая свеча не приводит к повторному сигналу.
Тест: unit/integration

### AC-HAPPY.7 [Graceful shutdown]
КОГДА приходит SIGINT/SIGTERM
ТОГДА `cancel()` сигналит движку/провайдеру; главный цикл ждёт закрытия `errCh`
ДОЛЖЕН: `Finish(RobotRunStopped)` + `MarkStopped`; повторный сигнал/таймаут — принудительный выход.
Тест: integration

### AC-HAPPY.8 [Живой путь сохраняет контракты статусов R1–R6]
КОГДА робот проходит весь жизненный цикл (EnsureRunning → StartRun/MarkRunning → работа → остановка)
ТОГДА статусы робота и запуска не меняются по смыслу (Робот+Run: started/running/stopped/crashed)
ДОЛЖЕН: `EnsureRunning` (R1), `StartRun`/`MarkRunning` (R2), `Finish` (R4/R5) — как в t-20.
Тест: e2e

### AC-HAPPY.10 [Event Bus: publish/subscribe и развязка]
КОГДА компонент публикует событие и подписчик подписан на его топик
ТОГДА подписчик получает событие (ин-стандарт-синхронном/асинхронном виде) и обрабатывает
ДОЛЖЕН: `internal/events` доставляет события на топики `strategy.signal`/`execution.request`/
  `execution.result`; неподписанные топики — no-op; подписаны только PM и Executor
  (t-21: по A2 мониторинг/analytics — будущее).
Тест: unit

### AC-HAPPY.11 [Полный торговый путь e2e]
КОГДА стратегия публикует `StrategySignal{IntentOpen}` и есть деньги/риск-допустимость
ТОГДА событие проходит `PM → Executor → OrderPlacer → ExecutionResult → PM`
ДОЛЖЕН: ордер в `finam_orders` (с `position_id` из `ExecutionRequest`), позиция `draft→open`
  с `open_order_id`, связка order↔position, метрики `signals_published`/`execution_success`
  инкрементированы (AC-HAPPY.2/3/4 вместе).
Тест: e2e

### AC-HAPPY.12 [JSON-логирование всех компонентов робота]
КОГДА любой компонент робота (движок, стратегия, PM, Executor, шина, эскалация) пишет лог
ТОГДА запись идёт через общий `*zap.Logger` (JSON, stdout+файл, ротация per-robot)
ДОЛЖЕН: stdlib `log` из стратегии/движка не используется; каждая запись — JSON и присутствует и
  в stdout, и в файле (R5, т-20:AC-HAPPY.12 для всех компонентов).
Тест: unit + integration

### AC-HAPPY.13 [Логи создания и перехода позиции]
КОГДА PM создаёт/обновляет позицию (`draft`→`open`/`closed`/`failed`)
ТОГДА логируются создание (`position_id`, symbol, side, status=draft) и каждый переход
  (`position_id`, `from_status→to_status`, order_id при наличии)
ДОЛЖЕН: журнал логов отражает полный жизненный цикл позиции (создание + обновление).
Тест: unit/integration

### AC-HAPPY.14 [Логи создания и исполнения заявки]
КОГДА Executor размещает заявку и получает `ExecutionResult`
ТОГДА логируются создание заявки (`order_id`, symbol, side, size) и результат исполнения
  (`order_id`, success, filled_quantity; при failure — reason)
ДОЛЖЕН: лог связывает заявку с её исполнением; при failure видна причина.
Тест: unit/integration

### AC-HAPPY.15 [Сквозная трассировка по request_id]
КОГДА сигнал проходит `StrategySignal → ExecutionRequest → ExecutionResult`
ТОГДА `request_id` присутствует в логах публикации сигнала и обработки исполнения
ДОЛЖЕН: по `request_id` восстанавливается цепочка сигнал→исполнение (A1).
Тест: unit

### AC-HAPPY.16 [Уровень логов dedupe-пропуска]
КОГДА движок пропускает повторную fill-свечу минуты (dedupe, AC-HAPPY.6)
ТОГДА лог dedupe-пропуска и «исторической свечи» пишется на уровне `debug` (не `info`)
ДОЛЖЕН: поток dedupe-пропусков (несколько fill-свечей в минуту) не заливает лог уровня `info`.
Тест: unit

### AC-HAPPY.17 [Comment на открывающей заявке]
КОГДА Executor размещает открывающую заявку
ТОГДА на `orders.Order` выставлен `Comment = "robotID:positionID:side"`
ДОЛЖЕН: comment отражает `robot_id`, `position_id` (draft.ID открывающей позиции) и `side`,
  и читаем в `OrderState.Order.Comment` (треб. 12g); простановка не меняет семантику
  `ExecutionResult.success` (12d).
Тест: unit/integration

---

## Edge cases

### AC-EDGE.1 [Дубликат OPEN при уже открытой позиции]
КОГДА приходит `StrategySignal{Intent: IntentOpen}`, а у PM уже есть открытая позиция по символу
ТОГДА PM отклоняет сигнал
ДОЛЖЕН: метрика `signals_rejected_total{reason="duplicate_open"}` инкрементирована; `ExecutionRequest` не публикуется.
Тест: unit

### AC-EDGE.2 [CLOSE без позиции]
КОГДА приходит `StrategySignal{Intent: IntentClose}`, а открытой позиции нет
ТОГДА PM отклоняет сигнал
ДОЛЖЕН: метрика `signals_rejected_total{reason="no_position"}`; `ExecutionRequest` не публикуется.
Тест: unit

### AC-EDGE.3 [In-flight гейт на open и close]
КОГДА сигнал (OPEN или CLOSE) приходит, пока по символу уже есть `pending`
ТОГДА PM отклоняет повторный сигнал
ДОЛЖЕН: метрика `signals_rejected_total{reason="in_flight"}`; второй `ExecutionRequest` не публикуется.
Тест: unit

### AC-EDGE.4 [Восстановление без повторного открытия после рестарта]
КОГДА после рестарта в БД есть `status = open` позиция робота
ТОГДА PM поднимает её в память; стратегия получает `position != nil` в `HandleCandle`
ДОЛЖЕН: на `OpenDealTime` не публикуется `IntentOpen` (gap_2; соответствует t-20:AC-ERR.3, t-20:AC-HAPPY.10/11).
Тест: integration

### AC-EDGE.5 [Идемпотентность ордера]
КОГДА Executor повторно пытается сохранить ордер с тем же биржевым `order_id`
ТОГДА `CreateOrder` использует `ON CONFLICT (order_id) DO NOTHING`
ДОЛЖЕН: дубликат не создаётся (t-20:AC-EDGE.5, `ok=false`).
Тест: integration

### AC-EDGE.6 [Обработка «зависших» draft-позиций при старте]
КОГДА на старте в БД найдены `status = draft` строки незавершённого запуска
ТОГДА PM обрабатывает их (решение по 26a: откат/удаление либо перевод в `open` по подтверждению ордера)
ДОЛЖЕН: trading стартует без двойной позиции; правило (reconcile/rollback) применено до `engine.Run`.
Тест: integration

### AC-EDGE.7 [Агрегация fill-свечей — вне скоупа]
КОГДА наблюдается желание агрегировать fill-свечи в реальную M1 OHLC
ТОГДА это отдельная задача, не блокирующая рефакторинг
ДОЛЖЕН: рефакторинг завершается без OHLC-агрегации; поведение эквивалентно текущему для `universal_classic`.
Тест: (не тестируется)

### AC-EDGE.8 [`futures_simple` компилируется]
КОГДА обновляется `cmd/strategy_comparison_tests/futures_simple/main.go` под новую сигнатуру
ТОГДА `go build ./cmd/strategy_comparison_tests/futures_simple/...` выполняется без ошибок
ДОЛЖЕН: файл компилируется и корректно работает (треб. 24a).
Тест: build/integration

### AC-EDGE.9 [Частичное заполнение / отменённый ордер]
КОГДА `PlaceOrder` вернул `OrderState`, но `FilledQuantity` = 0 или частичный (стрима исполнений нет)
ТОГДА `ExecutionResult.success = true` трактуется как «ордер размещён/принят»
ДОЛЖЕН: позиция переводится `draft→open` по факту размещения; `FilledQuantity` сохранён, как есть
  (semantics 12d, поведение как в t-20:AC-EDGE.3).
Тест: integration

### AC-EDGE.10 [Повторная доставка ExecutionResult (идемпотентность)]
КОГДА `ExecutionResult` для одного и того же `RequestID` доставляется повторно (at-least-once)
ТОГДА PM повторно не создаёт новую позицию и не ломает статус
ДОЛЖЕН: остаётся одна позиция/один ордер по событию, повторный `MarkOpen` идемпотентен.
Тест: unit + integration

### AC-EDGE.11 [Открыл → закрыл → снова открыл — отдельные записи]
КОГДА робот открывает, закрывает и затем снова открывает позицию по тому же инструменту
ТОГДА каждая сделка фиксируется отдельной позицией
ДОЛЖЕН: в `finam_positions` две отдельные записи (история без перезаписи); `position_events` — полный след.
Тест: integration

### AC-EDGE.12 [Закрывающая сторона противоположна открывающей]
КОГДА стратегия закрывает позицию (по `position.Side`, маппинг `"BUY"/"SELL"` → `v1.Side`)
ТОГДА сторона закрытия — обратная стороне открытия
ДОЛЖЕН: `IntentClose` несёт `Side`, противоположный `position.Side` открытия (`getOpponentSide`).
Тест: unit

### AC-EDGE.13 [Потеря сделки при in-flight на следующей минуте — допустима]
КОГДА на следующей минуте приходит сигнал, но предыдущий `ExecutionResult` ещё в полёте
ТОГДА PM отклоняет новый сигнал (реason `in_flight`)
ДОЛЖЕН: повторного ордера нет; сделка по этой минуте осознанно пропущена (dedupe + гейт — backstop).
Тест: unit

### AC-EDGE.14 [Без секретов и чувствительных данных в логах]
КОГДА компоненты логируют ошибки/метаданные
ТОГДА токены/ключи и чувствительные данные не попадают в записи
ДОЛЖЕН: в логах нет `FINAM_API_KEY`/аккаунта/секретов (правило микросервисов).
Тест: unit (сканирование/антипаттерн-тест)

### AC-EDGE.15 [Восстановление draft по исполненной брокерской заявке]
КОГДА на старте есть `status = draft` и у брокера по comment `robotID:positionID` найдена заявка `FILLED`/`EXECUTED`
ТОГДА PM переводит `draft → open` c `open_order_id` (`MarkOpen(id, orderID, openedAt)`), НЕ откатывает
ДОЛЖЕН: позиция восстановлена как открытая (в памяти PM + `position_events` `draft → open`),
  повторный OPEN по ней не публикуется (gap_2); `opened_at` — из брокерской метки, иначе `now` (26a-iv).
Тест: integration

### AC-EDGE.16 [draft с активной незаполненной заявкой → pending]
КОГДА на старте по comment найдена заявка в статусе `NEW`/`PARTIALLY_FILLED`
ТОГДА PM переводит draft в `pending` (`MarkPending(id)`) — статус «заявка размещена, но не
  исполнена» (26a-v/26g)
ДОЛЖЕН: `finam_positions.status = pending` (+ `position_events` `draft → pending`); повторный
  `IntentOpen` по символу не публикуется — вторая открывающая заявка не создаётся; закрытие по
  `pending` не инициируется (AC-EDGE.20); источник истины — брокер.
Тест: integration

### AC-EDGE.17 [draft с терминальной неисполненной заявкой → откат]
КОГДА на старте по comment найдена заявка в терминальном неисполненном статусе
  (`CANCELED`/`REJECTED`/`EXPIRED`/`FAILED`/`DENIED_BY_BROKER`/`REJECTED_BY_EXCHANGE`)
ТОГДА это трактуется как «нет подтверждения» (заявка не исполнена и уже не исполнится)
ДОЛЖЕН: откат `draft → failed (restart_aborted)` (26a-vi).
Тест: integration

### AC-EDGE.18 [draft без подтверждающей заявки → откат]
КОГДА на старте есть `status = draft`, а по comment `robotID:positionID` совпадения у брокера нет
  (нет заявок либо comment не совпадает)
ТОГДА применяется прежнее правило отката `draft → failed (restart_aborted)`
ДОЛЖЕН: не-подтверждённая позиция не становится источником истины; `position_events` фиксирует `draft → failed` (26a-vii).
Тест: integration

### AC-EDGE.21 [draft + локальная заявка в БД (MarkOpen не успел) → open по локальной позиции]
КОГДА на старте есть `status = draft`, заявка уже размещена у брокера и сохранена в
  `finam_orders.position_id = draft.ID`, но `MarkOpen` не успел обновить `status`/`open_order_id`
  (корнер-кейс «заявка размещена и персистирована, позиция не обновлена») — проблемa:
  брокерский `GetOrders` может уже не вернуть исполненную заявку, и прежний путь откатил бы
  реально открытую позицию
ТОГДА PM ДО брокерской сверки запрашивает локальные заявки позиции
  (`OrderStore.GetOrdersByPositionID(position_id)`) и при совпадении направления
  (`FinamOrder.Side == position.Side` — открывающая заявка) переводит `draft → open`
ТОГДА `open_order_id` берётся из локальной заявки; `opened_at` — из `FinamOrder.TransactAt`,
  иначе `now`; заявка другого направления (например, закрывающая) подтверждением открытия не считается
ДОЛЖЕН: позиция восстановлена как открытая (в памяти PM + `position_events` `draft → open`)
  без обращения к брокеру; повторный OPEN не публикуется; при отсутствии локальной открывающей
  заявки — переход к брокерской сверке (26a-ii, `GetOrders`).
Тест: unit/integration

### AC-EDGE.19 [Сбой GetOrders на старте — критично, робот падает]
КОГДА `GetOrders` на старте возвращает ошибку (не удаётся получить состояние заявок брокера)
ТОГДА восстановление не может корректно классифицировать draft-позиции
ДОЛЖЕН: PM эскалирует критическую ошибку (`SetFatalHandler([CRITICAL ...])`, маркер `critical`),
  робот останавливается — торговля не начинается с неопределённым состоянием draft
  (26a; AC-ERR.3/AC-ERR.8; fail-safe откат неприменим).
Тест: integration

### AC-EDGE.20 [Стратегия: нет open / нет close по pending]
КОГДА `PM.GetPosition` возвращает позицию со статусом `pending`
ТОГДА стратегия в `HandleCandle` не публикует ни `IntentOpen` (position != nil), ни `IntentClose`
  (ветка close только для `status = open`)
ДОЛЖЕН: по восстановленной `pending` не выставляется новая открывающая заявка и не генерируется
  закрытие (26g; треб. 14/15; защита от двойного открытия на старте).
Тест: unit

---

## Гонки и консистентность

### AC-RACE.1 [Executor: один ExecutionRequest = один ордер у брокера]
КОГДА один и тот же `ExecutionRequest` (один `RequestID`) доставляется Executor'у повторно (at-least-once)
ТОГДА Executor дедуплицирует по `RequestID`/внутренней идемпотентности
ДОЛЖЕН: `OrderPlacer.PlaceOrder` вызывается ровно один раз — двойной ордер у брокера не создаётся
  (гейт PM не защищает от дублей на стороне Executor).
Тест: unit + integration

### AC-RACE.2 [Игнор `ExecutionResult` для неизвестного RequestID]
КОГДА PM получает `ExecutionResult`, для которого нет записи в `pending`/draft
ТОГДА PM игнорирует результат
ДОЛЖЕН: чужой `pending` не снимается, чужая позиция не изменяется; состояние PM консистентно.
Тест: unit

### AC-RACE.3 [Нет data races при конкурентной доставке событий]
КОГДА `StrategySignal` и `ExecutionResult` обрабатываются конкурентно (goroutine движка и Executor)
ТОГДА PM/Executor синхронизируют состояние (mutex/атомарность, мутация только под локом)
ДОЛЖЕН: `go test -race` по пакетам `position`/`executor`/`events` проходит без гонок.
Тест: unit (race)

### AC-RACE.4 [Консистентный снапшот позиции для стратегии]
КОГДА движок запрашивает `PM.GetPosition(symbol)` для передачи в `HandleCandle`
ТОГДА возвращается целостный снапшот (нет «полуобновлённых» полей в момент in-flight)
ДОЛЖЕН: стратегия видит согласованное состояние (либо in-flight как ещё `draft`/не-открытая, либо `open`)
  — без расщепления изменений.
Тест: unit (race)

### AC-RACE.5 [Транзакционность перехода + аудита]
КОГДА PM выполняет переход позиции в `finam_positions` (например `draft→open`)
ТОГДА соответствующая запись `position_events` пишется в той же транзакции/unit-of-work
ДОЛЖЕН: при сбое БД в середине перехода состояние и журнал не расходятся (нет `open` без аудит-записи и наоборот).
Тест: integration

### AC-RACE.6 [Graceful shutdown дрейнает Executor/PM]
КОГДА робот завершает работу
ТОГДА останавливаются и движок (закрытие `errCh`), и Executor/PM (стоп подписок/шин, дожидание in-flight)
ДОЛЖЕН: нет висящих горутин и «зависших» in-flight без фиксации; статусы финализируются корректно.
Тест: integration

### AC-RACE.7 [Нет самодедлока PM на синхронной шине]
КОГДА торговый путь исполняется на синхронной шине (V-21) — цепочка
  `Publish(execution.request)` → Executor → `PlaceOrder` → `Publish(execution.result)` в той же горутине
  движка, начатой `onStrategySignal`
ТОГДА PM не удерживает не-reentrant mutex поверх публикаций и внешних вызовов
  (V-20: `pending` под коротким `Lock` → `Unlock` до `Publish(execution.request)`;
  `onExecutionResult` — отдельная короткая критическая секция)
ДОЛЖЕН: полный торговый путь завершается за конечное время — без зависания на повторном
  `Lock()` (самодедлок), и `go test -race` по `position`/`executor`/`events` не падает/не виснет.
Тест: unit (race) + integration

### AC-RACE.8 [Lock никогда не удерживается поверх сети/БД; GetPosition не блокируется]
КОГДА `onStrategySignal`/`onExecutionResult` выполняются конкурентно с медленными вызовами
  (`PlaceOrder` до `OrderPlaceTimeout`, SQL-персист `finam_position`/`finam_orders`)
ТОГДА критическая секция PM закрывает только память (`pending`, позиции); `PlaceOrder`/SQL/
  `Publish` выполняются вне лока; `GetPosition(symbol)` — короткая секция чтения
ДОЛЖЕН: `GetPosition` для `HandleCandle` никогда не блокируется на сети/БД и не «залипает»
  на время брокерского вызова; доступ к состоянию PM остаётся отзывчивым при in-flight
  (конкретизация AC-RACE.3/AC-RACE.4, механика V-20).
Тест: unit (race)

---

## Ошибки

### AC-ERR.1 [Сбой размещения ордера → позиция failed]
КОГДА `OrderPlacer.PlaceOrder` возвращает ошибку (или `OrderState` не получен)
ТОГДА Executor публикует `ExecutionResult{success: false}`; PM снимает `pending` и переводит позицию `draft → failed`
ДОЛЖЕН: `finam_positions.status = failed`, `position_events` зафиксировал `draft → failed`,
  метрика `execution_failure_total` инкрементирована; повторных сигналов не теряется.
Тест: integration

### AC-ERR.2 [Эскалация по порогу ошибок стратегии]
КОГДА `HandleCandle` возвращает ошибку N раз подряд (порог движка)
ТОГДА движок вызывает `escalate` → `errChan`
ДОЛЖЕН: `Finish(RobotRunCrashed)` + `MarkError`; робот останавливается.
Тест: integration

### AC-ERR.3 [Критическая ошибка персистентности позиции]
КОГДА PM не может сохранить/перевести позицию (например, `CreatePosition(draft)` / `MarkOpen` падает)
ТОГДА PM вызывает `SetFatalHandler` сразу ([CRITICAL ...]) и робот останавливается
ДОЛЖЕН: робот не продолжает торговлю с рассинхронизированным состоянием (t-20:AC-ERR.3).
Тест: integration

### AC-ERR.4 [Пороговая эскалация некритичных сбоев]
КОГДА накапливаются пороговые (некритичные) ошибки персистентности за порог N (PM)
ТОГДА компонент вызывает `SetFatalHandler` (после порога)
ДОЛЖЕН: робот останавливается; `fatalOnce` защищает `errChan` от двойной отправки.
  (У Executor пороговой ветки нет: сбой персиста ордера — КРИТИЧЕН, AC-ERR.7.)
Тест: integration

### AC-ERR.5 [Фатальный обработчик провязан в движок]
КОГДА PM/Executor эскалируют фатальную ошибку
ТОГДА движок направляет её в `errChan` — pm провязывается из конструктора (`engine.New(..., pm, logger)`),
  ex — через `engine.WireFatal(ex)` (V-10)
ДОЛЖЕН: главный цикл видит `errCh err!=nil` → `RobotRunCrashed`; graceful drain сохранён.
Тест: integration

### AC-ERR.6 [Нет невалидных статусов робота]
КОГДА движок завершается штатно (`errCh` закрыт, `err == nil`)
ТОГДА статус запуска = `RobotRunStopped`, робот = `MarkStopped`
ДОЛЖЕН: штатная остановка не считается ошибкой (поведение статусов R4–R6 сохранено).
Тест: e2e

### AC-ERR.7 [Критичность сбоя персиста ордера Executor'ом]
КОГДА `Executor.CreateOrder` (персист ордера в `finam_orders`) завершается ошибкой ПОСЛЕ
  размещения ордера у брокера
ТОГДА Executor немедленно вызывает `SetFatalHandler([CRITICAL ...])` (стоп робота), НЕ публикует
  `ExecutionResult{success: true}` (заявка не сохранена) и публикует `ExecutionResult{success: false}`
ДОЛЖЕН: робот останавливается на единичном сбое персиста ордера; `fatalOnce` — одна остановка;
  PM переводит позицию `draft → failed` (не `open`), `pending` снимается (нет «зависшего» in-flight);
  `success` невозможен без строки заявки в `finam_orders` (12b/12f).
Тест: unit + integration

### AC-ERR.8 [Маркер критичности сохраняется при переносе эскалации]
КОГДА PM/Executor эскалируют фатальную ошибку персистентности позиции
ТОГДА лог содержит `zap.Bool("critical", true)` и текст `CRITICAL`
ДОЛЖЕН: маркер критичности и флаг `critical` сохранены при переносе sink-логики в PM/Executor
  (не потеряны; t-20:AC-ERR.3).
Тест: unit

---

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда
- domain/store — PositionStore (двухфазное создание, `position_events`), миграции
- (домена trading_robot в skills нет — следовать требованиям T-21 и t-20)
