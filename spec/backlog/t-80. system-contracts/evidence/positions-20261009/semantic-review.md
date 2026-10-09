# ST-POSITIONS: рабочая смысловая сверка

Срез B: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Статус: смысловой разбор B завершён.
Источники зафиксированы в sources-B.json/zip. Начальные рабочие выводы сохранены; актуальный итог — в последнем разделе.

## Подтверждённые цепочки

- `internal/store/position_store.go:ApplyPositionCommitted`: ambient transaction запрещена;
  account/owner/ref валидируются; own transaction возвращает snapshot только после commit.
  `transitionResult` повторно читает под row lock и записывает status+audit в одной transaction;
  same-effect не создаёт event. Старые wrappers не получают автоматически committed гарантию.
- `book.go:HandleExecutionResult`: поиск pending по request, position lock и повторная проверка
  владельца pending. Успешное открытие — AcceptOpen/bind; само placement не подтверждает fill.
  Успешное закрытие — MarkClosing; только invalid-transition допускает post-read same-effect
  для closing/closed с точным ref. Persist/ctx errors не превращаются в успешный no-op.
- `book.go:onOpenSignal`: last-day gate до pending (ошибка fail-open), затем reconciled, in-flight,
  held и pendingPos. Risk size до draft, <=0/error — business reject без draft/RPC.
  CreatePosition(draft) → committed MarkOpening → ExecutionRequest. Ошибка MarkOpening
  вызывает попытку MarkFailed, снимает pending, возвращает ошибку без размещения.
- `book.go:onCloseSignal`: текущая open и exact PositionID, pending, order-based close size,
  signal exit price; MarkClosing выполняется после placement result. Комментарий перед функцией
  о MarkClosing до размещения устарел. Отсутствие positive-size guard уже передано из MIG-009.
- `facade.go:onStrategySignal/applyPlaceResult/placeCloseWithRetry`: чужой robot игнорируется;
  open Place один раз; close использует Place/PlaceRetry, удерживает pending между попытками.
  Identity refusal не retry; QuantityFailure и Critical не повторяют placement. Исчерпание
  close retry/Critical снимает pending и возвращает error; cancellation backoff возвращает
  error без clearPending. Nil result трактуется как executor duplicate, без apply.
- `book_recovery.go:RestorePositions`: сначала held candidates, затем draft/local orders;
  при пустой области нет RPC. GetOrders retry только brokerretry.IsTransient, внешний snapshot
  вне position lock. Любая строка без OrderId отказывает сверке. После snapshot для каждой
  позиции повторное чтение под lock; сменившиеся status/ref не применяют старый snapshot.
  Changed held candidate синхронизируется; terminal/missing candidate убирается адресно.

## Исходный список дальнейшей сверки (закрыт итоговым проходом)

1. Полный T-65 REQ/AC/CON и corrections против order/trade/recovery apply и legacy callers.
2. Recovery classification: partial terminal, active-open ambiguity, phantom, opening/draft.
3. LoadHeld, completeness tokens и exact cleanup; границы symbol-only clearPending фасада
   и pre-placement cleanup против T-65 ownership oracle, с учётом single worker.
4. T-21/22/23/27/30/31/32/34/42/43/48/51/58/65/69/74: прежние обещания и будущие дельты.
5. Конкретные GAP только после проверки альтернативных production paths.

Runtime/БД/broker не запускались. Контракт, статический verdict и checkpoint ещё не готовы.

## Уточнение: recovery и канон

Подтверждён GAP-POSITIONS-001: addOpen/addClosing/addOpening дедуплицируют по ID,
но не обновляют status/ref существующей записи. Runner production wiring подтверждает
достижимость LoadHeld → фоновый ReconcileSymbol. В inventory добавлены runner.go/runner_wiring.go.
Order apply и execution result используют замену snapshot, heavy recovery — перечисленные helpers.
Проверены тела existing tests Recovery_AC_REC_003/004, RecoverClosing_ActiveCloseTrusted,
RecoverOpen_ActiveCloseBringsToClosing и RestoreTwice_Idempotent; они не запускались.

Отдельно требует разбора: tryRestoreFromLocalOrder переводит draft в open по canonical
локальной заявке без проверки fill; restoreRollback не удаляет pendingPos ранее загруженного draft.
Частично исполненные terminal opening уже относятся к GAP-ORDERS-003, новый GAP не создаётся.

## Подтверждённые дополнительные расхождения

- GAP-POSITIONS-002: LoadHeld(draft) → RestorePositions → restoreRollback оставляет pendingPos,
  хотя persisted failed исключён из следующих выборок. Exact cleanup других веток не покрывает этот путь.
- GAP-POSITIONS-003: T-65 AC-COMP-002 проверял test-only t65ScopedSameEffect; production result predicate
  требует дополнительно raw O. Scope finding — API/документированный oracle, не доказанный broker incident.
- Local draft→open по accepted known order — явная историческая ветка T-21 26a(i)/T-31 п.6,
  сохранена как L-003; не объявлена новым выполнением современного fill-only инварианта.
- Deadline CloseDeadline/guard не обнаружены в position/store/robot production code на B.
  T-48 — BACKLOG/PROPOSAL; candle/last-day trigger передан ST-LIVE-STRATEGIES/ST-ROBOT-LIFECYCLE.
- По Git B отсутствуют вызовы legacy MarkOpen/MarkOpening/MarkFailed/MarkClosing/RevertClosing/ClosePosition
  вне store и bound wrappers (production *.go, исключены только *_test.go); runtime использует committed API.
- Уточнение источников T-65: прочитаны все 58 сценариев AC, исторический final-verification;
  state/concurrency/recovery coverage ограничено статическим разбором и GAP выше, без перезапуска tests.

## Итоговый смысловой проход

Локальный разбор B завершён: signal/prepare, committed result/status/audit, stream/recovery,
light startup, completeness и lifecycle сведены в 8 REQ/AC и 2 CON. 7 ограничений не превращены
в обязанности сохранять дефекты; GAP-POSITIONS-001…003 RECORDED, прежние oracle сохранены.
Карта MIG-011 связывает старые T-21/23/27/31 нормы с поздними T-22/32/34/43/65 заменами.
T-21 checkpoint phase-10 отмечает реализацию recovery и явно skipped DB tests; этот historical
SKIP не использован как PASS. T-23 checkpoints — historical evidence, не новое runtime выполнение.

Существенное уточнение: onCloseSignal передаёт sig.Side без вычисления opposite; правильная
сторона — обязанность strategy consumer. Signal exit price пишется только при nonnil sig.Price.
CreatePosition также пишет audit, но родительские locks создания FOR UPDATE отличаются от
FOR SHARE протокола transitions; CON-001 относится к apply transition, не обещает свободное
создание новых позиций при произвольном parent writer.

Legacy draft local order acceptance — исходный T-21 oracle, L-003; противоречивое общее
утверждение «весь recovery только по fill» не перенесено. Phantom/terminal partial уже
GAP-ORDERS-003, financial/replay gaps MIG-009 не дублируются. Deadline/net/durable attempts
будущих задач не объявлены действующими. Child runner convergence error только логируется;
возврат error из book сам по себе не доказательство fatal delivery.

Метод: чтение конкретных code paths/SQL/callers, исходных REQ/AC/CON/corrections и bodies
existing test fixtures. Проверка source hashes/links/ID — отдельный check_positions.py.
Runtime, Go tests/build/race, БД и broker NOT_RUN. Остатка для подготовки кандидата B нет;
междоменные handoffs и B..T проверяются последующими этапами.
