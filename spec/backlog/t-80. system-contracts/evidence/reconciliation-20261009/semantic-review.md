# ST-RECONCILIATION: рабочий разбор B

Source snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
243 входа сохранены в sources-B.zip/json. Inventory не означает полного прочтения.
Разбор B завершён; результат VAL-DOMAIN-RECONCILIATION — в validation.md.
Документы — в основном checkout; runtime источники читаются из B.

## Установленные цепочки

1. `AccountState.FromProtoResponse` переносит equity/unrealized, позиции, cash и MC/FORTS.
   MCT → unset при сохранении остальных полей. Числа — decimal, money — units+nanos/1e9.
   Missing/empty/malformed decimal → zero, nil position элементы пропускаются, nil cash → zero Money.
   Это permissive normalization, не доказательство полноты/валидности broker payload.
2. `Changed`: equity/unrealized/branch fields/cash с PriceTolerance default 1e-6;
   symbol/quantity/average price позиции сравниваются точно, pnl/margin с PriceThreshold default 0;
   current_price игнорируется. Сравнение с последним **сохранённым** состоянием, поэтому накопленная
   малая дельта со временем превышает порог. Допуск абсолютный, не относительный trade tolerance.
3. Sort key позиции только symbol+quantity+average price; при двух позициях с одинаковым ключом
   и разными pnl/margin перестановка может дать Changed=true, хотя мультимножество прежнее.
   Serialize использует тот же неполный ключ и сохраняет все поля. Проверить против T-35
   AC-EDGE.2/детерминизма и возможных ограничений входа; это кандидат GAP, пока без назначенного ID.
4. Reducer single worker: hydration snapshot + отдельный MAX(seq), event seq=lastSeq+1.
   SaveEventAndSnapshot открывает собственную SQL transaction, insert event + upsert snapshot;
   reducer передаёт один payload обоим. После успеха обновляет lastState/seq/version;
   после ошибки оставляет прежние и продолжает поток. Gauges обновляются **до** dedup/persist,
   поэтому они не являются доказательством committed snapshot и могут показывать rejected write.
5. Store чтение: ListEvents seq>afterSeq, limit>=0 добавляет LIMIT (0 пустой), limit<0 без лимита;
   Replay seq>=fromSeq. Payload — канон. Self-heal только при отсутствующей строке snapshot,
   читает MAX(seq), делает отдельный Upsert с materialized values NULL и OccurredAt в CalculatedAt.
   Existing stale snapshot не сравнивается с MAX(seq); hydration смешивает старый payload и новый
   seq/version. Ошибки hydrate логируются, worker продолжает; ошибка MaxSeq даёт 0.
   Проверить T-35 обещание устойчивости stale snapshot и последствия повторного кадра/seq collision.
6. Snapshot Upsert без CAS/условия seq. Self-heal read→upsert не одна transaction и может
   перезаписать более новую строку при concurrent writer. Single worker внутри процесса не
   межпроцессная гарантия. Проверить реальные callers GetLatestSnapshot и scope single-account writer
   перед формулировкой ограничения; SQL не запускался.
7. `AccountRead` копирует state и возвращает account, seq-derived version, identity/current identity,
   received/applied timestamps, Fresh. Hydration не устанавливает live Fresh. SetGenerationIdentity
   блокируется generationMu против processFrame и снимает Fresh. Чужое поколение frame отвергается
   до gauges/persist. Dedup обновляет timestamps/identity/Fresh, но не меняет lastState/version;
   поэтому current_price и подпороговые поля остаются от сохранённого payload при новом freshness.
8. `ApplyAccountFrame` присваивает ctx/ack envelope, ставит в очередь, ждёт ack/cancel. ProcessFrame
   проверяет ctx только перед generation lock; после ожидания lock/DB success нет отдельной проверки
   перед Fresh=true. Возможный cancel-before-ack сценарий требует точной сверки с будущим T-50;
   пока это не заявленный выполненный runtime counterexample. SendAccountFrame хранит указатель,
   не копирует вход; immutable envelope — требование к caller, reader возвращает копию.
9. `Coordinator.CatchUp` объединяет только незавершённые вызовы exact Key(account, auth,transport,
   subscription). Первый caller владеет work context; отмена follower прекращает только его ожидание,
   отмена leader прекращает общую работу. После завершения запись удаляется: следующий call того
   же key запускает sources заново. Это singleflight, не постоянный cache успеха.
10. В run источники последовательны: orders, затем trades при действующем ctx/identity. Applied и
    Incomplete источники в том же run не повторяются; ошибки повторяются без transient classifier.
    Проверки поколения до/между/после sources запрещают Successful старого результата, но не
    откатывают уже committed facts. Incomplete+applied или оба incomplete завершают run как неполный.
    Production config: общий timeout 15s, 3 attempts, retry delay 200ms. Default constructor 10s/1.
11. DI sources: ReconcileFromOrdersForCatchUp → read/apply error classification; trades → тот же
    process book + held-only coverage из MIG-009. Catch-up не делает signed net comparison,
    не проверяет closed financial metrics, не заменяет durable placement resolver.
12. `RobotProcess` запускает catch-up на startup/order loss/trade loss и сохраняет lastCatchUp.
    `AccountRecoveryReady` требует successful current-key result и Fresh/current identity у reducer,
    но production callers этого метода в Git B не найдены. `SetAccountGenerationIdentity` также
    не имеет production caller; publisher T-41 остаётся будущим (уже установлено MIG-006).
    Нет основания объявить account TTL/net gate подключённым к risk/open или /readyz.
    Сам Fresh не имеет таймера TTL; AccountRecoveryReady не проверяет возраст ReceivedAt.
13. T-35 описывает выполненный account log/reducer, её final-verification повторно принимает A/B/C.
    T-50 proposal разделяет ранний catch-up/read API и будущие net/state machine/admission;
    T-41 generation/managed runtime не реализован на B. T-51/52/53 — будущие защиты/lifecycle/inbox.
    Эти обещания не следует автоматически классифицировать как регрессию или SPEC_ONLY выполненной задачи.

## Источники и способы

Прочитаны frame.go, coordinator.go полностью, state.go normalization/serialize/Changed и helpers,
reducer.go до emitStateMetrics, account_event_store.go transaction/read/self-heal, production DI
catch-up/ready/setter. Начата сверка T-35 REQ/AC/CON и T-50 proposal. Поиск callers выполнен
через `git grep` B в internal/cmd с исключением только *_test.go и чувствительных путей.
Runtime/тесты/БД/network не запускались.

## Итоговый проход

- Provider использует ApplyAccountFrame и ждёт ack; envelope приходит от adapter с immutable
  identity конкретного handle и receive timestamp после rawCh. Отдельные transport ограничения
  уже принадлежат MIG-006; они не дублируются как новый account GAP.
- Полный Git B поиск callers по *.go (исключая только *_test.go и чувствительные пути)
  подтвердил: GetLatestSnapshot production вызывается hydration; ReadAccountState — только
  AccountRecoveryReady; AccountRecoveryReady и setter поколений не имеют production callers.
  Поиск AccountRead/net_position_reconciled/account_state_max_age/TradingGate и трассировка
  AccountState consumers не обнаружили подключённого account net/TTL admission.
- T-35 все 17 REQ, HAPPY.1–9, EDGE.1–7, ERR.1–5 и CON сопоставлены в MIG-010. Corrections A/B/C
  подтверждают portfolio fields, LIMIT и NUMERIC, повторный final-verification принимает их.
  T-50/51/52 остаются BACKLOG/PROPOSAL; код ранних hooks не означает полный реализованный scope.
- Equal sort-key позиции не ограничены unique input guard: GAP-RECON-001 CODE_DIFF.
  Fallback lastSeq=0 при failed MaxSeq и отсутствие re-hydration сохранены GAP-RECON-002 CODE_ONLY:
  старые oracle определяют успешную hydration и write rollback, не этот error-start policy.
- Existing stale snapshot и concurrent read-repair описаны как L-006, не как новый гарантированный
  defect штатного single-writer lifecycle. Unknown commit не назван rollback. Cancel-before-ack
  не означает отсутствие effects; frame ownership и отсутствие второго ctx check — L-007.
- Account metrics emit до persistence и dedup сохраняет прежний payload при свежем timestamp;
  эти границы явно описаны L-004. Notional (netting по symbol, futures price_step, lazy metadata,
  clear gauges) передан ST-OBSERVABILITY, а не превращён в account net proof.
- Кандидат: 7 REQ/7 AC/1 CON, 8 ограничений и 2 GAP RECORDED. Все пункты имеют кодовый источник
  и исходное ожидание/статус предлагаемого поведения. Незакрытого локального элемента для
  подготовки контракта B не осталось; зависимые handoffs проверяются следующими этапами.

Статическая сверка охватила normalization/threshold, SQL transaction/rollback до commit,
read boundaries/hydration, generation lock/clone/ack, coordinator retries/cancel/singleflight,
production callbacks и отсутствие подключения будущих net/TTL consumers. Структурная проверка
сохраняется отдельно; её PASS не доказывает эти сценарии runtime. Код не менялся; Go tests/build,
race, БД и broker не запускались. Актуальность B..T и публикация норм впереди.
