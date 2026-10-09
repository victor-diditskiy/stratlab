# ST-EVENTS — смысловой разбор на B

Срез `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`; входы в sources-B.json.
Метод: чтение реализации, её production callers, прежних REQ/AC/CON, final evidence и тестовых
oracles без исполнения. Runtime/race/DB/broker/network NOT_RUN.

## Реальный путь

DI RobotProcess создаёт AsyncBus. Runner запускает facade.Start до engine/price subscription.
Strategy universal_classic публикует StrategySignal, bus stamp-ит нулевой Timestamp и маршрутизирует
по RobotID. Очередь содержит указатели, не копии; publisher должен прекратить их изменение.
Publish ждёт короткие mutex секции и synchronous metrics callback, но не handler. Очередь —
неограниченный slice. Нет drop/cap/durable storage, дедупликации, проверки account или context Publish.
AsyncBus не использует InMemoryBus. Первоначальный rg с исключением !**/*test* не нашёл harness, но Git-поиск на самом B подтвердил
cmd/strategy_comparison_tests/futures_simple/main.go:runBacktest → NewInMemoryBus → signalRecorder.handle.
Исходник сохранён в sources/. Это достижимый offline consumer; synchronous
return нужен для чтения recorder после HandleCandle. Нет live-публикации AccountEvent/PositionEvent через неё.

Один robotQueue.run вызывает handler синхронно. Следующий signal начинается после возврата
предыдущего; это FIFO принятия под queue mutex, не глобальный порядок concurrent Publish по
Timestamp/RequestID. Разные robot queues имеют отдельные goroutines. Фасад выполняет segment →
executor inline → HandleExecutionResult до возврата (close retry также внутри). Business rejection
и identity refusal возвращают nil, error/panic chain эскалируются. Fill settlement и текущая book
семантика не доказываются bus ack: их проверяют orders/trades/positions. Общие RPC/locks/stores
могут задерживать несколько роботов, scheduler/QoS гарантия из отдельных goroutines не выводится.

RegisterRobot отвергает пустой ID, nil handler, duplicate ID и closed bus; ключ только RobotID.
Unregister удаляет map entry, ставит closing без drain и ждёт done. Следующий последовательный
Register после возврата безопасен от старого worker; concurrent Register после delete, но до done,
может запустить второй worker того же ID. У метода нет timeout/per-worker cancel.

Error handler и panic safeSignal вызывают onFatal, затем worker stop и return. Panic защищена
только внутри SignalHandler, не в metrics/onFatal. Production callback: facade.escalate →
Engine.escalate → error channel → Runner.observe/terminate → facade.Stop. Это не прямой вызов
Unregister из того же worker. Пользовательский onFatal, который синхронно Unregister-ит своего
робота, ждёт собственный done; такой callback не даёт гарантии завершения. После error map entry
остаётся до teardown владельцем; bus может принять новые сигналы в очередь уже мёртвого worker.

## Закрытие и контексты

Close под b.mu ставит closed и очищает map; затем stopWorker(true) и ожидает done всех захваченных
workers до timeout/caller cancellation. Успех вызывает b.cancel; timeout возвращает wrapped error
и тоже отменяет baseCtx. Последующий Close видит closed и возвращает nil сразу, даже если первый
Close ещё ждёт или вернул timeout. Нулевой timeout немедленно готов к timeout ветке; если done тоже
готов, select не задаёт приоритет. Нельзя обещать обязательный успешный drain в таком состоянии.

waitWork слушает ready/stop, не ctx.Done; popNext также не проверяет context. Одна отмена root context
не unregister-ит idle workers, не запрещает Publish/Register и не отбрасывает очередь. Handler получает
bus baseCtx, не context Publish и не runner context. Timeout не принудительно завершает произвольный
handler и не запрещает последующие calls уже draining worker, если тот возвращает nil при отмене.
Close ожидающая goroutine может остаться до eventual done. Восстановимость broker/DB side effects
не является свойством этого механизма; остаток передан orders/positions/robot-lifecycle.

Контрпример admission/drain: Publish захватил rq и closed=false, отпустил b.mu; Close закрывает map,
worker видит пустую очередь и выходит; Publish затем enqueue-ит signal и возвращает nil. enqueue
не проверяет closing/done. Аналогично возможна поздняя запись относительно Unregister или fatal.
Это опровергает безусловное «все принятые сигналы обработаны» при concurrent teardown.

Production shutdown сначала завершает runners через facade.Stop (не drain, только in-flight), а
Supervisor.gracefulShutdown вызывает AsyncBus.Close после финализации runners; deferred
RobotProcess.Close затем может повторить уже закрытый API. Полный drain API шины поэтому не доказывает
сквозную доставку всех queued сигналов на остановке процесса. Точная политика process teardown —
ST-ROBOT-LIFECYCLE; T-22 HAPPY.12/ERR.6 остаются исходными ожиданиями, не выполненным runtime PASS.

## Синхронная шина и типы событий

InMemoryBus берёт snapshot handlers по topic, сортирует subscription IDs и вызывает их синхронно
без bus lock; после error продолжает остальных и возвращает первую wrapped ошибку. Unsubscribe
удаляет регистрацию, но не останавливает уже снятый snapshot. Concurrent Publish могут пересекаться,
общего FIFO нет. Нет panic recovery, nil Event/logger protection или context admission; Timestamp
stamp-ится только для поддерживающего setter события. Это отдельный offline путь на B, не второй implementation layer AsyncBus. Он включён отдельным
EVENTS-REQ/AC-006; сравнение сделок/история/состояние позиций harness относятся ST-SCENARIOS/ST-OFFLINE.

OrderStateEvent/TradeEvent доставляются broker providers напрямую через subscriber interfaces;
они не являются async hops. Их DTO поля/account validation/typed resolution принадлежат identity,
orders/trades. StrategySignal не имеет AccountID, ExecutionRequest имеет, ExecutionResult/PositionEvent
не имеют; docs «каждое событие несёт account_id» неточно. Raw OrderStateEvent/TradeEvent имеют OrderID/
ExecID поля (ExecID только у OrderState), а не canonical OrderRef; typed resolution downstream.
Нельзя объявлять bus полноценным account-scoped boundary по одному тексту docs.

## Исторические нормы и будущие дельты

T-22 requirements Q7 drop-and-log заменён финальным п.13 HOLD без drop; это уже явное изменение
источника, а не новый GAP. REQ 1/2/5/8/9/11–16/20/21/23 относятся bus/ownership. REQ 3/4/6/7/10/14
имеют доменные части segment/place/apply/decision freshness и переданы соответствующим соседям.
REQ 17–19 и 22 — отложенный pgqueue/multi-account/strategy state, не текущая bus гарантия.
T-22 final-verification заявил исторический PASS, но тесты sequential Close/Unregister не доказывают
описанные interleavings. Старые findings gauge partially изменены кодом: now dequeue/reset есть,
но RobotApplied вызывается и после handler error; метрики/late gauge updates проверяет observability.
T-26 не обнаружил bus dedup implementation: current Executor.seen/position pending — другие владельцы.

Кандидат фиксирует 6 обязанностей и границы выше; GAP сохраняют admission race, concurrent replacement,
docs-only false model и предел shutdown. Это документирование, runtime код не исправляется.
