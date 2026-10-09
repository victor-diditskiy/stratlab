# ST-ORDERS: рабочий смысловой разбор B

Source snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Авторский static-разбор документарного переноса; итоговый verdict — validation.md.
Тексты входов сохранены в `sources-B.zip`, SHA-256 — `sources-B.json`.
Включение в inventory не означает прочтения или подтверждения каждой нормы.

## Прослеженные цепочки

1. `executor/executor.go:Place`: ValidateAccount → ValidatePositionScope → CheckLegacyPosition →
   seen[RequestID] под mutex → place вне mutex. Повтор возвращает nil,nil; исход первого вызова
   не хранится и не ожидается. PlaceRetry выполняет guards, но не проверяет seen. RequestID живёт
   только в памяти процесса. `position/facade.go:placeCloseWithRetry` реально вызывает PlaceRetry.
2. `OrderPlacer.PlaceOrderWithComment` формирует MARKET, process account, decimal quantity и comment;
   `place` применяет RetryUnauthenticated к изменяющему RPC. Standalone PlaceOrder принимает int,
   обходит executor и вызывается `internal/trading_system/strategies/filtered_trend_v1/strategy.go`.
   Альтернативный recorder реализован в `cmd/strategy_comparison_tests/filtered_trend_v1/main.go`.
   Поиск сделан `git grep` по B, исключались только `*_test.go`, не каталоги с `tests` в имени.
3. Любая ошибка placer становится ExecutionResult{Success:false, Critical:false}; доказательства,
   что broker не создал заявку, executor не требует. Close facade повторяет такой результат.
   Неопределённый внешний исход не закрывается status ordering T-65; будущий владелец — T-69.
4. Успех требует persistOrder/CreateOrderRef и совпадающих canonical account/O/E. Нет ответа/IDs,
   ошибка persistence или неверный возвращённый ref после успешного RPC дают Critical.
   QuantityFailure идёт отдельным typed результатом, сохраняет request/response/IDs и не попадает
   в обычный retry/rejection. Нельзя описывать текущий Executor как API, никогда не возвращающий error:
   account/parent/legacy guards возвращают ошибки до RPC.
5. ParseOptionalQuantity: nil/empty — отсутствие observation; explicit zero — observation;
   malformed/negative/out-of-NUMERIC — typed failure, raw payload не сохраняется. Точность decimal
   сохраняется, NUMERIC bounds проверяются по коэффициенту/exponent. Live converter → handler →
   DI callback StopCancel; GetOrders reader возвращает ошибку до выдачи собранного snapshot.
6. CreateOrderRef/RecordEvidence сохраняют максимум cumulative fill в identity, materialization
   подхватывает раннее observation; UpdateOrderFilledQuantity валидирует domain и не уменьшает
   payload. Повторный fill не складывается с предыдущим. ListKnownOrders, LookupKnownOrder и orderScan прочитаны: presence берётся из nullable
   observed, payload projection учитывает max. inTx откатывает собственную transaction;
   caller-owned transaction требует rollback caller при ошибке, а не безусловного commit.
7. ApplyOrderState и ForCatchUp запрещают ambient transaction, проверяют account, используют
   только OrderId; ExecId здесь diagnostics. Attribution проверяется до и повторно под общим
   position lock, затем legacy guard, RecordEvidence, applyOrderStateLocked. Ошибка lookup не
   превращается в отсутствие identity/comment fallback. Identity owner уже MIG-002.
8. Обычный ReconcileFromOrders ограниченно повторяет чтение, затем applyBrokerOrders. Catch-up
   выполняет одно чтение (retry у coordinator) и требует applied=true для каждой строки.
   Обычный apply допускает false,nil (неатрибутированный факт) и затем markAllReconciled.
   Оба режима заранее отвергают snapshot с любым пустым OrderId. Не обещать атомарность всего
   snapshot: последующие apply-ошибки могут возникнуть после успешно применённых первых строк.
9. markAllReconciled/checkCompleteness проверяют CheckLegacyPosition для snapshot IDs и
   commitCompleteness; это не доказательство полноты всех broker facts или account net.
   Полное владение gate/freshness передаётся ST-RECONCILIATION.
10. classifyOrder: FILLED/EXECUTED; NEW/PARTIALLY_FILLED; остальные terminal. Date cutoff нет.
    Active c fill>0 при opening вызывает applyOpenFilled; terminal открывающая при opening
    вызывает failed независимо от положительного fill. Исторический T-32 REQ 17/18 обещал
    settled-partial по terminal+fill и удержание active partial: это отдельное расхождение.
11. Close FILLED вызывает committed close даже при неполном объёме, затем recalcPosition(false).
    Таков replacement T-34 REQ 15/19; прежняя формулировка docs/order-management §3 об остатке open
    устарела. Trade aggregates/readiness имеют соседнего владельца; комментарий о «критической
    эскалации» ещё не доказывает фактический stop.
12. Live rejected close: applyCloseRejected делает committed RevertClosing с ExpectedOrderRef,
    обновляет канон, возвращает error. OrderStreamHandler.SendOrderState пишет error log и
    возвращается; fatal callback для обычной apply error отсутствует. Production DI передаёт
    в handler PositionBook напрямую, facade здесь не участвует. T-43 T-4/AC-ERR.3 требует stop;
    T-65 EVD-014 уже признаёт этот остаток и передаёт T-51. QuantityFailure callback — отдельная
    ветка, не альтернативный fatal receiver общей ошибки.
13. RestorePositions — отдельный алгоритм: local draft restore перед RPC, no-work skip,
    bounded GetOrders, comment index, mergeLocalOrdersByPositionID, per-position re-read
    и sameRecoveryCandidate перед apply. Local order не подтверждает актуальный terminal status:
    синтезируются NEW/PARTIALLY/FILLED по сохранённым quantity. Ошибка ListKnownOrders теперь
    возвращается, несмотря на старый комментарий best-effort. E-only recovery отказывает.
14. Recovery выбирает последнюю заявку стороны по TransactAt→AcceptAt, при равенстве первую.
    Closing terminal/нет эффективной заявки → RevertClosing + error (замена T-31 через T-43).
    Open без заявки остаётся held; visible terminal opening order может дать phantom failed.
    tryRestoreFromLocalOrder открывает draft по сохранённому same-side order без требования fill;
    это исторический recovery режим, не live placement result.

## Исторические границы

- T-58 REQ r4 / final-verification PASS: шесть quantity обязанностей, два закрытых correction cycles.
  T-69 durable attempts не реализована этой задачей. Ссылки старых docs на resolver в T-58 устарели.
- T-65 final-verification подтверждает 58 AC исторического snapshot; это не новый runtime PASS T-80.
  Status ordering, committed transitions и cleanup остаются ST-POSITIONS; здесь consumers/seams.
- T-43 final-verification утверждает AC-ERR.3 PASS по applyCloseRejected, но текущая end-to-end
  handler цепочка stop не подтверждает. Исторические команды не повторялись.
- T-31 требования closing→failed заменены T-43. T-32 частичный close→open заменён T-34.
  Не считать уже заменённую норму новой регрессией. Сохранившаяся копия в docs — рассинхрон docs.
- T-69 task.md: унаследованные документы ожидают SPEC-03. T-75 отсутствует в inventory B,
  будущий attempt fallback известен через T-74. Эти дельты не выдаются за реализованную систему.

## Итог авторского прохода

Дочитаны nullable reads, evidence/payload atomic write и T-58 NUMERIC migration/DOWN guard.
Перенос исторических норм и handoffs завершён в MIG-008: T-21/22/27/30/31/32/34/42/43/58/65/74;
будущие T-69/T-75 отделены. T-40 самостоятельного artifact на B не найден, старые dual-key нормы
не восстановлены по предположению. T-30 plan resolved MINOR-2 задаёт 4 total calls, поэтому
текстовая неоднозначность «3 попытки» не зарегистрирована как новый defect.
Контракт: 9 REQ / 9 AC / 1 CON, 6 ограничений, GAP-ORDERS-001…004 RECORDED.
Сквозные status/audit/cleanup, trade aggregates и account gates остаются у соседних этапов;
их полнота не выведена из завершения orders. Исторические вердикты не заменяют новый runtime run.

Проверка выполняется после переноса документов в основной checkout по REQ-010a. Кодовый вход —
Git B и сохранённый sources-B.zip, не текущий HEAD/WIP основного checkout. Manifest охватывает
278 входов, включая test sources как исторический oracle, не как запущенные проверки.
Структурная проверка отдельно подтверждает IDs/anchors/sources и hashes. Смысловой вывод основан
на перечисленных цепочках и адресной карте, не на количестве файлов или успешном exit checker.
Runtime, Go tests, build, БД, broker и сеть не запускались.
