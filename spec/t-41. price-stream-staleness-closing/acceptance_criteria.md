# Критерии приёмки: Восстановление потоков и транспорта Finam (T-41)

Статус: DELTA ДОБАВЛЕНА; ТРЕБУЕТ НЕЗАВИСИМОГО SPEC-03
Ревизия: 17
Основано на requirements revision: 16
Изменения r17: AC-SEC-003 разделяет запрещённые business effects и допустимую raw запись валидного Trade согласно AC-COMP-011/013; identity mismatch не получает raw attribution.
Изменения r16: domain predicate отсутствующих local orders перенесён в T-51; T-41 потребляет текущий source outcome.
История r15: принято окно Trades семь суток от фактического старта pass; актуализирован поставленный raw-only API T-53.
История r14: устранены противоречия r12/r13 по retention; проверенный explicit Trades request включён как evidence, подготовлен независимый handoff.
История r13: доступная выдача Finam и перекрёстная сверка вместо требования полной истории по датам.
История r12: raw intake остаётся T-53; принята вся доступная история GetTrades в бюджете 30с/15 RPC.
История r11: метрики stream ingress/processing/backpressure/recovery и Account dedup freshness.
История r10: приняты periodic 30м ±60с, бюджет 30с/15 RPC; добавлена наблюдаемость кастомного клиента.
История r9: пользователь установил Account max_age = 24 часа; успешно обработанные дубликаты обновляют freshness.
История r8: принят DEC-41-013; raw-only late intake отделён от business apply, добавлены проверяемые границы.
История r6 (2026-10-11, детальная проработка): уточнены drain до публикации, cutover при неполном catch-up, ack timeout и достаточность recovery evidence; лишние ownership gates сняты без передачи доменных норм. На момент r6 DEC-41-011/012/013 были открыты; актуальный выбор — в r7.
История r5: уточнены границы activation/apply, доказательство price delivery и сохранение контрактов T-53/T-62; открытые решения не приняты автоматически. Независимый SPEC-03 по дельте не выполнен.
История r4: AC-REC-011 проверяет runtime generation publisher, handle-bound identity, catch-up trigger и fail-closed readiness; предыдущие критерии сохранены.

## 1. Стратегия приёмки

- Основные safety-риски проверяются на границе наблюдаемых effects: число broker calls, активное поколение,
  доставленные события, gate/readiness, terminal outcome и освобождение ресурсов.
- Lifecycle, retry, время и конкурентные interleavings проверяются детерминированно инъектируемыми clocks,
  barriers и фейками; `-race` и повторные прогоны служат дополнительным, а не единственным evidence.
- Managed module и application wiring проверяются раздельными contract/component наборами без live Finam API.
- Store-backed inventory применяется только через допустимую test DB; остальные сценарии выполняются unit,
  contract, component, e2e-offline или static без реальной БД.
- Исторические дефекты получают отдельные отрицательные oracle: self-deadlock, old-generation effect,
  duplicate `PlaceOrder`, false reconnect на открытии, блокировка общего reader и потеря health flags.
- Точные числовые policy values задаются fixture-конфигурацией; AC проверяют контрактные границы, defaults,
  validation и `N-1/N/N+1`, не вводя новые значения сверх requirements.

## 2. Матрица покрытия требований

| Requirement | Acceptance criteria | Роли сценариев | Уровень | Статус |
|---|---|---|---|---|
| REQ-INV-001 | AC-REC-001, AC-CONC-002, AC-REC-004, AC-ERR-011 | recovery + concurrency + negative | component | покрыто |
| REQ-INV-002 | AC-HAPPY-005, AC-CONC-009 | positive + stale/late | component | покрыто |
| REQ-INV-003 | AC-DATA-007, AC-ERR-011 | crash boundary + negative | component | покрыто |
| REQ-INV-004 | AC-HAPPY-006, AC-REC-006 | positive + negative | component | покрыто |
| REQ-INV-005 | AC-HAPPY-001, AC-HAPPY-002, AC-DATA-006 | positive + evidence boundary | unit/component | покрыто |
| REQ-INV-006 | AC-SEC-004, AC-CONC-008 | isolation + concurrency | component | покрыто |
| REQ-INV-007 | AC-ERR-007, AC-NFR-005, AC-NFR-007 | exhaustion + resource bound | unit/component | покрыто |
| REQ-INV-008 | AC-CONC-006, AC-CONC-009 | activation + late source | component | покрыто |
| REQ-FUNC-001 | AC-HAPPY-001, AC-DATA-001 | positive + identity | contract | покрыто |
| REQ-FUNC-002 | AC-STATE-004 | terminal paths | contract | покрыто |
| REQ-FUNC-003 | AC-TIME-001, AC-TIME-004 | threshold + session boundary | unit/component | покрыто |
| REQ-FUNC-004 | AC-EDGE-001 | invalid input boundary | unit | покрыто |
| REQ-FUNC-005 | AC-EDGE-002 | replay boundary | unit | покрыто |
| REQ-FUNC-006 | AC-HAPPY-002, AC-OBS-005 | positive + observability | component/contract | покрыто |
| REQ-FUNC-007 | AC-HAPPY-003 | recovery positive | component | покрыто |
| REQ-FUNC-008 | AC-ERR-010 | bounded failure | component | покрыто |
| REQ-FUNC-009 | AC-HAPPY-004, AC-ERR-001 | positive + error | component | покрыто |
| REQ-FUNC-010 | AC-EDGE-003 | prohibited reconnect | component | покрыто |
| REQ-FUNC-011 | AC-HAPPY-005 | process recovery | component | покрыто |
| REQ-FUNC-012 | AC-COMP-007, AC-CONC-009 | capability + fencing | contract/component | покрыто |
| REQ-FUNC-013 | AC-CONC-010 | TOCTOU ordering | component | покрыто |
| REQ-FUNC-014 | AC-HAPPY-006, AC-COMP-007 | contract + consumer migration | contract/static | покрыто |
| REQ-FUNC-015 | AC-HAPPY-007 | directional safety | component | покрыто |
| REQ-FUNC-016 | AC-CONC-007 | field ownership | unit | покрыто |
| REQ-FUNC-017 | AC-HAPPY-008 | persisted exposure | store-integration/component | покрыто |
| REQ-FUNC-018 | AC-NFR-002, AC-NFR-004 | capacity + isolation | component | покрыто |
| REQ-FUNC-019 | AC-NFR-003, AC-REC-009 | overflow + recovery | component | покрыто |
| REQ-FUNC-020 | AC-HAPPY-009, AC-HAPPY-010 | rollback + shutdown | component | покрыто |
| REQ-STATE-001 | AC-STATE-001 | state matrix | unit/contract | покрыто |
| REQ-STATE-002 | AC-STATE-002, AC-STATE-003 | valid/idempotent/invalid | unit | покрыто |
| REQ-STATE-003 | AC-STATE-005 | close transitions | unit/component | покрыто |
| REQ-STATE-004 | AC-STATE-004 | channel ordering | contract | покрыто |
| REQ-STATE-005 | AC-STATE-006, AC-STATE-008 | recovery success + exhaustion | unit | покрыто |
| REQ-STATE-006 | AC-STATE-007 | circuit transitions | unit | покрыто |
| REQ-CONC-001 | AC-CONC-001 | same-key race | component | покрыто |
| REQ-CONC-002 | AC-CONC-002 | singleflight | component | покрыто |
| REQ-CONC-003 | AC-CONC-003 | interleaving | component | покрыто |
| REQ-CONC-004 | AC-CONC-004 | stale timer | unit | покрыто |
| REQ-CONC-005 | AC-CONC-005 | catch-up singleflight | component | покрыто |
| REQ-CONC-006 | AC-CONC-006 | activation ordering | component | покрыто |
| REQ-CONC-007 | AC-CONC-007 | lost-update prevention | unit | покрыто |
| REQ-CONC-008 | AC-CONC-008 | cross-scope isolation | component | покрыто |
| REQ-DATA-001 | AC-DATA-001 | immutable identity | contract | покрыто |
| REQ-DATA-002 | AC-DATA-002 | dedupe/merge | unit/component | покрыто |
| REQ-DATA-003 | AC-DATA-003 | monotonic/idempotent apply | component | покрыто |
| REQ-DATA-004 | AC-DATA-004, AC-DATA-005 | full + partial apply | contract/component | покрыто |
| REQ-DATA-005 | AC-DATA-006 | freshness evidence | component | покрыто |
| REQ-DATA-006 | AC-DATA-007, AC-ERR-011 | unknown outcome | component | покрыто |
| REQ-REC-001 | AC-REC-001 | local recovery | component | покрыто |
| REQ-REC-002 | AC-REC-002 | stability boundary | unit/component | покрыто |
| REQ-REC-003 | AC-REC-003 | auth recovery | component | покрыто |
| REQ-REC-004 | AC-REC-004 | catch-up orchestration | component | покрыто |
| REQ-REC-005 | AC-REC-010 | retry after apply/read failure | component | покрыто |
| REQ-REC-006 | AC-REC-006 | probe negative | component | покрыто |
| REQ-REC-007 | AC-REC-005 | production barrier | component | покрыто |
| REQ-REC-008 | AC-HAPPY-005, AC-REC-008 | cutover + in-flight placement | component | покрыто |
| REQ-REC-009 | AC-REC-007 | process restart | e2e-offline | покрыто |
| REQ-REC-010 | AC-REC-011 | generation publisher/catch-up runtime wiring | component + DI integration | новая delta; SPEC-03 pending |
| REQ-ERR-001 | AC-ERR-001 | auth classification | component | покрыто |
| REQ-ERR-002 | AC-ERR-002 | local/escalated transient | component | покрыто |
| REQ-ERR-003 | AC-ERR-003 | deadline ownership | unit | покрыто |
| REQ-ERR-004 | AC-ERR-004 | cancellation | component | покрыто |
| REQ-ERR-005 | AC-ERR-005 | non-retriable table | unit/component | покрыто |
| REQ-ERR-006 | AC-ERR-006 | unknown exhaustion | unit/component | покрыто |
| REQ-ERR-007 | AC-ERR-007, AC-ERR-013 | backoff success + exhaustion | component | покрыто |
| REQ-ERR-008 | AC-ERR-008 | consumer classification | component | покрыто |
| REQ-ERR-009 | AC-ERR-009 | schedule fail-safe | component | покрыто |
| REQ-ERR-010 | AC-ERR-012 | bounded close terminal | component | покрыто |
| REQ-CONF-001 | AC-CONF-001 | policy isolation | contract | покрыто |
| REQ-CONF-002 | AC-CONF-001 | required fields/bounds | contract | покрыто |
| REQ-CONF-003 | AC-CONF-002 | zero/negative | unit | покрыто |
| REQ-CONF-004 | AC-CONF-003 | default/backward compatibility | contract | покрыто |
| REQ-CONF-005 | AC-CONF-004 | rollout default | static/contract | покрыто |
| REQ-CONF-006 | AC-CONF-005 | queue validation | unit/contract | покрыто |
| REQ-CONF-007 | AC-CONF-006 | staleness consistency | unit/contract | покрыто |
| REQ-TIME-001 | AC-TIME-001 | `<T/==T/>T` | unit | покрыто |
| REQ-TIME-002 | AC-TIME-002 | `[start,end)` | unit | покрыто |
| REQ-TIME-003 | AC-TIME-003 | cache boundary | unit | покрыто |
| REQ-TIME-004 | AC-TIME-004 | first tick after pause | unit/component | покрыто |
| REQ-TIME-005 | AC-TIME-005 | `N-1/N/N+1` bounds | component | покрыто |
| REQ-OBS-001 | AC-OBS-001, AC-OBS-009 | recovery + exhaustion log lifecycle | component | покрыто |
| REQ-OBS-002 | AC-OBS-002 | fields/redaction | contract | покрыто |
| REQ-OBS-003 | AC-OBS-003 | gauge transition/delete | contract | покрыто |
| REQ-OBS-004 | AC-OBS-004 | attempts/generations labels | contract | покрыто |
| REQ-OBS-005 | AC-OBS-005 | receive/delivery/queue | contract/component | покрыто |
| REQ-OBS-006 | AC-OBS-006 | readiness degrade/re-arm | component | покрыто |
| REQ-OBS-007 | AC-OBS-007 | stale exposure alert | component/static | покрыто |
| REQ-OBS-008 | AC-OBS-008 | label/cardinality compatibility | contract/static | покрыто |
| REQ-REC-012/013/014/015 | AC-REC-012/013/014/015 | TTL/dedup, epoch, budget, доступная выдача и local reconciliation | contract/component | спецификация; runtime NOT_RUN |
| REQ-COMP-013 | AC-COMP-013, AC-REC-015 | late raw-only handoff без старых business effects | contract/integration | спецификация; runtime NOT_RUN |
| REQ-OBS-009/010/011/012 | AC-OBS-010/011/012/013 | client RPC, budget, stream stages и Account freshness | contract/component | спецификация; runtime NOT_RUN |
| REQ-SEC-001 | AC-SEC-001 | credentials redaction/capability | contract | покрыто |
| REQ-SEC-002 | AC-SEC-002 | account/environment fail-closed | component | покрыто |
| REQ-SEC-003 | AC-SEC-003 | payload validation | unit/component | покрыто |
| REQ-SEC-004 | AC-SEC-004 | missing/invalid credentials | component | покрыто |
| REQ-NFR-001 | AC-NFR-001 | lifecycle/resource count | component | покрыто |
| REQ-NFR-002 | AC-NFR-002 | coalescing/capacity | unit/component | покрыто |
| REQ-NFR-003 | AC-NFR-003 | non-dropping overflow | component | покрыто |
| REQ-NFR-004 | AC-NFR-004 | hot-path isolation | component | покрыто |
| REQ-NFR-005 | AC-NFR-005 | storm bounds | component | покрыто |
| REQ-NFR-006 | AC-NFR-006 | cleanup/no growth | component | покрыто |
| REQ-NFR-007 | AC-NFR-007 | bounded shutdown | component | покрыто |
| REQ-COMP-001 | AC-COMP-001 | module identity | static/contract | покрыто |
| REQ-COMP-002 | AC-COMP-002 | supported surface | static/contract | покрыто |
| REQ-COMP-003 | AC-COMP-003 | legacy boundary | contract/static | покрыто |
| REQ-COMP-004 | AC-COMP-004 | module autonomy | static | покрыто |
| REQ-COMP-005 | AC-COMP-005 | provenance/allowlist | static | покрыто |
| REQ-COMP-006 | AC-COMP-006 | independent verification | contract | покрыто |
| REQ-COMP-007 | AC-COMP-007 | live graph migration | static/component | покрыто |
| REQ-COMP-008 | AC-COMP-008 | neighboring contracts | contract/static | покрыто |
| REQ-COMP-009 | AC-COMP-009 | off-session streams | component | покрыто |
| REQ-COMP-010 | AC-HAPPY-008, AC-COMP-010 | account inventory prerequisite + no fallback/competing migration | store-integration/component + contract/static | покрыто |
| REQ-COMP-011 | AC-COMP-011 | raw/provenance boundary T-53 | contract + integration | уточнено; DEC-41-013 принято |
| REQ-COMP-012 | AC-COMP-012 | Asset facade и domain metadata T-62 | contract | уточнено |
| REQ-DOC-001 | AC-DOC-001 | operator contract | static | покрыто |
| REQ-DOC-002 | AC-DOC-002 | fork maintenance | static | покрыто |
| REQ-DOC-003 | AC-DOC-003 | skill completion gate | static | покрыто |
| REQ-DOC-004 | AC-DOC-004 | skill consistency | static | покрыто |

## 3. Основные сценарии

### AC-HAPPY-001 — Валидный managed event сохраняет identity
Требования: `REQ-FUNC-001`, `REQ-INV-005`, `REQ-DATA-001`
Уровень: contract

ДАНО managed stream с фиксированными account и тремя generations.
КОГДА Recv возвращает структурно валидный payload.
ТОГДА consumer получает один event.
ДОЛЖЕН event содержать исходный payload, время инъецированного clock после Recv и неизменные generations.
НЕ ДОЛЖЕН event читать identity из более нового mutable state.

Оракул: полное равенство event fixture и отсутствие второго event.
Детерминизм/evidence: fake Recv и fake clock.

### AC-HAPPY-002 — Transport и delivery freshness разделены
Требования: `REQ-FUNC-006`, `REQ-INV-005`
Уровень: component

ДАНО валидный bar и управляемо заблокированный consumer.
КОГДА provider принимает bar, но delivery ещё не завершена.
ТОГДА last received обновляется, а last delivered остаётся прежним.
ДОЛЖЕН после освобождения consumer обновиться только его last delivered.
НЕ ДОЛЖНА задержка consumer изменять transport freshness или другого consumer.
Дополнительно: cancellation/закрытый consumer до приёма не продвигают last delivered. Возврат текущего
void `SendPrice` не является положительным ack; доказательство delivery должно различать принятие и отказ.

Оракул: независимые timestamps до и после barrier.
Детерминизм/evidence: fake clock и delivery barrier без sleep.

### AC-HAPPY-003 — Gap-fill монотонно активирует новое price generation
Требования: `REQ-FUNC-007`, `REQ-DATA-002`
Уровень: component

ДАНО watermark завершённого бара, overlapping history и quarantined live frames нового generation.
КОГДА bounded history response полностью закрывает gap.
ТОГДА business consumer получает timestamps в монотонном порядке и generation становится активным.
ДОЛЖЕН каждый ключ `(account,symbol,timeframe,timestamp)` быть доставлен не более одного раза.
НЕ ДОЛЖНА текущая незавершённая свеча запрашиваться как history либо доставляться до activation.
Проверить двух consumers с разными подтверждёнными watermark: быстрый не получает повтор завершённых
intervals, медленный восстанавливает свой gap. Enqueue не доказывает обработку: отрицательный/отсутствующий
ack не продвигает consumer watermark. Сценарий проверяет историю/доставку, не exactly-once торговые сделки.
Ack от прежней incarnation consumer или старого generation не продвигает новый watermark. При timeout
после возможной обработки не считать событие доказанно непринятым: не повторять strategy/broker effect
только по отсутствию ack. Проверить отдельно receipt enqueue, processing/dedup и strategy error;
существующие правила cached/live candle не меняются этим AC.

Оракул: точная последовательность timestamps и открытая price readiness после merge.
Детерминизм/evidence: фиксированные fixtures history/live и barriers.

### AC-HAPPY-004 — Один auth refresh восстанавливает затронутые streams
Требования: `REQ-FUNC-009`, `REQ-REC-003`
Уровень: component

ДАНО Order/Trade/Account streams auth generation N и один `Unauthenticated`.
КОГДА общий refresh завершается новым JWT N+1.
ТОГДА затронутые streams пересоздаются с N+1 и инициируется один Order/Trade catch-up.
ДОЛЖЕН auth/catch-up state оставаться degraded до startup streams и актуального Order/Trade apply-ack;
`account_state_stale` остаётся отдельно до live Account frame apply ack.
НЕ ДОЛЖНА ни одна новая подписка использовать JWT N.

Оракул: один auth call, generations созданных RPC и один catch-up request.
Детерминизм/evidence: fake auth, stream factories и catch-up spy.

### AC-HAPPY-005 — Enabled full reconnect выполняет атомарный cutover
Требования: `REQ-INV-002`, `REQ-FUNC-011`, `REQ-REC-008`
Уровень: component

ДАНО full reconnect включён, transport N деградировал и placement отсутствует in-flight.
КОГДА N+1 проходит проверку и activation barrier.
ТОГДА новые unary/stream operations используют только N+1, а N закрывается в bounded lifecycle порядке.
ДОЛЖЕН catch-up N+1 завершиться до снятия transport/catch-up reasons.
НЕ ДОЛЖНО наблюдаться частично опубликованное N+1 или новый broker call через N.

Оракул: generation ledger, call ledger, gate transitions и закрытие ресурсов N.
Детерминизм/evidence: cutover barriers и fake clients.

### AC-HAPPY-006 — Intent определяет двойную gate-проверку
Требования: `REQ-FUNC-014`, `REQ-INV-004`
Уровень: contract/component

ДАНО open `ExecutionRequest` с явным Intent и разрешённый композиционный TradingGate.
КОГДА request проходит раннюю и финальную проверки без изменения reasons.
ТОГДА выполняется ровно один placement call.
ДОЛЖЕН type/serialization contract сохранять Intent до Executor.
НЕ ДОЛЖЕН HTTP readiness либо BUY/SELL самостоятельно подменять Intent/gate decision.

Оракул: request captured Executor-ом и один broker call.
Детерминизм/evidence: in-process fake placement и gate.

### AC-HAPPY-007 — Directional gate пропускает только доказанный close
Требования: `REQ-FUNC-015`
Уровень: component

ДАНО stale/reconciliation reason и persisted held position без close/placement in-flight и unknown outcome.
КОГДА приходит risk-reducing close для совпадающего position ID и допустимого размера.
ТОГДА directional gate разрешает дальнейший placement path.
ДОЛЖЕН тот же fixture с mismatch ID, увеличением exposure либо любым guard возвращать запрет.
НЕ ДОЛЖЕН stale reason автоматически запрещать первый доказанный risk-reducing close.

Оракул: table-driven gate decisions и отсутствие broker call в запрещённых строках.
Детерминизм/evidence: immutable position fixtures.

### AC-HAPPY-008 — Account-scoped persisted held position участвует в critical stale
Требования: `REQ-FUNC-017`, `REQ-INV-006`, `REQ-COMP-010`
Уровень: store-integration/component

ДАНО завершённый T-63 schema/store/query contract (consumed revision: t-63 constraints r10, «ГОТОВО К
ВЕРИФИКАЦИИ»; реализация принята final-verification r5 и включена в HEAD b6cecce), persisted `opening/open/closing` position account A,
отдельная held position account B, открытая сессия и stale price account A при отсутствии Runner.
КОГДА process exposure inventory account A обновляется.
ТОГДА process readiness account A деградирует и создаётся alertable stale-exposure state с account identity
позиции A.
ДОЛЖЕН fallback последнего успешного snapshot сохранять exposure при временной ошибке чтения.
НЕ ДОЛЖНЫ отсутствие Runner скрывать позицию A, а position B или global process account попадать в inventory A.

Оракул: account-labelled state/readiness на fixture каждого held status и отсутствие identity B в output A.
Детерминизм/evidence: только `*_test` через `internal/testdb.URL(t)`; component fake clock.

### AC-HAPPY-009 — Partial startup откатывает созданные ресурсы
Требования: `REQ-FUNC-020`
Уровень: component

ДАНО startup из нескольких lifecycle resources и инъецированная ошибка на выбранном шаге.
КОГДА startup завершается ошибкой.
ТОГДА все уже созданные ресурсы закрываются в обратном порядке в пределах rollback deadline.
ДОЛЖЕН admission оставаться закрытым.
НЕ ДОЛЖНЫ оставаться активные client/refresher/stream/worker либо новые RPC после rollback.

Оракул: ordered lifecycle ledger для каждой позиции отказа.
Детерминизм/evidence: table-driven failpoint на каждом startup step.

### AC-HAPPY-010 — Shutdown закрывает весь managed runtime
Требования: `REQ-FUNC-020`
Уровень: component

ДАНО полностью запущенный runtime с streams, queues, catch-up и manager.
КОГДА вызывается bounded shutdown.
ТОГДА admission закрывается, producers/consumers дренируются в пределах budget и client lifecycle завершается.
ДОЛЖЕН повторный shutdown вернуть тот же безопасный итог.
НЕ ДОЛЖЕН background reconcile начать RPC после manager drain.

Оракул: ordered lifecycle/call ledger и нулевой active-resource count.
Детерминизм/evidence: barriers на каждой lifecycle фазе.

## 4. Состояния и переходы

### AC-STATE-001 — Полная допустимая state matrix managed stream
Требования: `REQ-STATE-001`
Уровень: unit/contract

ДАНО stream по очереди в `NEW`, `RUNNING`, `TERMINAL`, `DRAINING`, `CLOSED`.
КОГДА применяется каждое опубликованное lifecycle event.
ТОГДА переход совпадает с нормативной матрицей.
ДОЛЖЕН неописанный переход вернуть стабильную lifecycle error без создания RPC/resource.
НЕ ДОЛЖЕН terminal state регрессировать в `RUNNING`.

Оракул: table `(state,event) → state,error,resource delta`.
Детерминизм/evidence: synchronous model fixture.

### AC-STATE-002 — Start и повторный Start идемпотентны
Требования: `REQ-STATE-002`
Уровень: unit

ДАНО managed stream в `NEW`.
КОГДА `Start` вызывается, а затем повторяется в `RUNNING`.
ТОГДА оба допустимых вызова возвращают nil.
ДОЛЖНА существовать ровно одна attempt goroutine/Subscribe operation.
НЕ ДОЛЖЕН повторный Start менять generation или дублировать delivery.

Оракул: один Subscribe и одна active attempt.
Детерминизм/evidence: start barrier и counters.

### AC-STATE-003 — Start после terminal/close отклоняется
Требования: `REQ-STATE-002`
Уровень: unit

ДАНО stream в каждом из `TERMINAL`, `DRAINING`, `CLOSED`.
КОГДА вызывается `Start`.
ТОГДА возвращается `ErrStreamClosed` без перехода состояния.
ДОЛЖЕН resource/call count остаться неизменным.
НЕ ДОЛЖЕН объект переиспользоваться для нового subscription generation.

Оракул: table states и нулевой Subscribe delta.
Детерминизм/evidence: synchronous state fixture.

### AC-STATE-004 — Terminal outcome и каналы имеют единый порядок
Требования: `REQ-FUNC-002`, `REQ-STATE-004`
Уровень: contract

ДАНО one-attempt stream и table причин initial Subscribe error, EOF, remote error, caller cancel, cutover, shutdown.
КОГДА возникает выбранная terminal причина.
ТОГДА events channel закрывается, затем Done выдаёт ровно одно типизированное значение и закрывается.
ДОЛЖЕН outcome содержать правильные reason/code/cause/generations.
НЕ ДОЛЖЕН payload публиковаться после terminal либо Done получить второе значение.

Оракул: упорядоченный channel ledger для каждой причины.
Детерминизм/evidence: fake Subscribe/Recv/cancel barriers.

### AC-STATE-005 — Close безопасен во всех lifecycle states
Требования: `REQ-STATE-003`
Уровень: unit/component

ДАНО stream в каждой lifecycle state, включая заблокированный Subscribe/Recv/delivery.
КОГДА несколько callers одновременно вызывают `Close` с bounded contexts.
ТОГДА attempt cancel выполняется один раз, callers получают согласованный результат.
ДОЛЖНЫ channels закрываться не более одного раза.
НЕ ДОЛЖНО возникать self-deadlock или ожидание после deadline.

Оракул: cancel/close counters и bounded completion всех callers.
Детерминизм/evidence: barriers; дополнительный `-race`.

### AC-STATE-006 — Recovery state возвращается в healthy только по evidence
Требования: `REQ-STATE-005`
Уровень: unit

ДАНО incident, проходящий `HEALTHY → DEGRADED → RECOVERING`.
КОГДА приходит подтверждение стабильности и обязательный apply/freshness ack текущего generation.
ТОГДА состояние переходит в `HEALTHY` и принадлежащий budget сбрасывается.
ДОЛЖНЫ только относящиеся к scope reasons сниматься после полного evidence.
НЕ ДОЛЖЕН промежуточный успешный RPC снять чужой gate reason.

Оракул: exact transition/reason/budget sequence.
Детерминизм/evidence: model clock и event table.

### AC-STATE-007 — Circuit cooldown блокирует повторное создание client
Требования: `REQ-STATE-006`
Уровень: unit

ДАНО transport circuit в OPEN после exhaustion и настроенный cooldown T.
КОГДА callers приходят до T и на разрешённой границе T.
ТОГДА до T они присоединяются без создания client, а в T разрешается ровно одна probe/recovery attempt.
ДОЛЖЕН её неуспех снова открыть circuit на новый cooldown.
НЕ ДОЛЖНЫ concurrent callers создать дополнительные clients.

Оракул: client/probe count на fake clock boundary.
Детерминизм/evidence: fake clock и concurrent barrier.

### AC-STATE-008 — Recovery exhaustion остаётся terminal degraded
Требования: `REQ-STATE-005`
Уровень: unit

ДАНО recovery scope в `RECOVERING` без обязательного stability/catch-up/freshness evidence.
КОГДА finite budget исчерпывается.
ТОГДА scope переходит в `EXHAUSTED` и остаётся degraded.
ДОЛЖНЫ readiness/gate reasons данного scope сохраниться до нового разрешённого re-arm action.
НЕ ДОЛЖЕН terminal exhaustion самопроизвольно регрессировать в `HEALTHY`.

Оракул: exact state/reason transition после последнего attempt.
Детерминизм/evidence: fake budget/clock.

## 5. Данные и persistence

### AC-DATA-001 — Identity event/outcome/catch-up неизменна
Требования: `REQ-DATA-001`, `REQ-FUNC-001`
Уровень: contract

ДАНО два accounts и последовательно сменяемые generations.
КОГДА event, terminal outcome и catch-up result создаются для старого generation, а current state меняется.
ТОГДА каждый объект сохраняет исходные account/generation values.
ДОЛЖНО сравнение identity однозначно определить stale object.
НЕ ДОЛЖНА сериализация/передача подменять identity текущей.

Оракул: immutable value equality до и после cutover.
Детерминизм/evidence: fixed contract fixtures.

### AC-DATA-002 — History/live duplicate применяется один раз
Требования: `REQ-DATA-002`
Уровень: unit/component

ДАНО history и live frames с одним ключом и различной степенью завершённости.
КОГДА выполняется merge.
ТОГДА итоговый завершённый bar соответствует history, а consumer effect существует один раз.
ДОЛЖЕН повтор того же fixture быть идемпотентным.
НЕ ДОЛЖНЫ возникать duplicate delivery или regression timestamp.

Оракул: один effect на ключ и ожидаемый финальный payload.
Детерминизм/evidence: fixed source-labelled fixtures.

### AC-DATA-003 — Account sources применяются монотонно и идемпотентно
Требования: `REQ-DATA-003`
Уровень: component

ДАНО table Order states/cumulative quantities и duplicate Trade IDs в live/replay порядке.
КОГДА handler применяет набор.
ТОГДА Order state/filled quantity не регрессируют, а каждый trade effect учитывается один раз.
ДОЛЖЕН повтор набора дать эквивалентный итог.
НЕ ДОЛЖЕН late weaker state изменить terminal/greater cumulative state.

Оракул: independently specified final order/trade state.
Детерминизм/evidence: table-driven permutations.

### AC-DATA-004 — Order/Trade catch-up сообщает per-source apply success
Требования: `REQ-DATA-004`
Уровень: contract/component

ДАНО Order и Trade reads и apply обоих источников успешны для одного generation.
КОГДА coordinator завершает catch-up.
ТОГДА result содержит account, все generations и success каждого catch-up source.
ДОЛЖЕН общий success появиться только после последнего Order/Trade apply ack; live Account frame ack
отслеживается отдельно и обязателен для снятия `account_state_stale`.
НЕ ДОЛЖЕН transport probe заменять source status.

Оракул: exact result fixture и ordering acknowledgements.
Детерминизм/evidence: per-source barriers.

### AC-DATA-005 — Частичный catch-up не маскируется
Требования: `REQ-DATA-004`
Уровень: component

ДАНО один Order/Trade source применился, а read либо apply второго завершился ошибкой.
КОГДА catch-up возвращает result.
ТОГДА failing source и общий result отражают failure, readiness остаётся degraded.
ДОЛЖНЫ уже применённые идемпотентные facts сохраниться для безопасного повтора.
НЕ ДОЛЖЕН частичный result снимать catch-up reason.

Оракул: per-source result и gate/readiness state.
Детерминизм/evidence: failpoint по каждому source/read/apply.

### AC-DATA-006 — Только live Account apply ack подтверждает freshness
Требования: `REQ-DATA-005`, `REQ-INV-005`
Уровень: component

Generation lock, отвержение кадра чужого поколения, apply ack/Fresh-семантика и `ReadAccountState`
проверяются RECON-AC-005 постоянного контракта account-reconciliation
(`spec/contracts/account-reconciliation/r01.md`) и здесь не дублируются.

Task-local проверка дельты после смены generation.
ДАНО новое account subscription generation и установленный `account_state_stale`; coordinator завершил успешный
Order/Trade catch-up.
КОГДА live Account frame ещё не получен и применён canonical reducer.
ТОГДА Order/Trade catch-up status успешен, но `account_state_stale` остаётся; unary `GetAccount` не вызывается
как recovery source.
КОГДА приходит валидный live frame того же generation и reducer возвращает apply ack.
ТОГДА reason снимается только после этого ack.
НЕ ДОЛЖЕН frame старого generation снять reason.

Оракул: coordinator source calls, reason sequence и reducer ack поверх проверенного RECON-AC-005 behavior.
Детерминизм/evidence: generation-labelled barriers.

### AC-DATA-007 — Неизвестный placement outcome не превращается в failure
Требования: `REQ-DATA-006`, `REQ-INV-003`
Уровень: component

ДАНО один placement RPC начат и fake broker применил side effect, но ответ потерян.
КОГДА caller получает timeout/reset/cancel.
ТОГДА outcome остаётся недоказанным и admission деградирует согласно T-41 boundary.
ДОЛЖЕН call ledger содержать ровно один `PlaceOrder`.
НЕ ДОЛЖНО создаваться `Success:false`, rollback position либо разрешение retry из одной ошибки.

Оракул: broker side-effect ledger, local outcome и placement count.
Детерминизм/evidence: fake broker barrier между effect и response.

## 6. Граничные случаи

### AC-EDGE-001 — Невалидный price payload не продлевает freshness
Требования: `REQ-FUNC-004`
Уровень: unit

ДАНО table payloads: nil/undecodable, wrong symbol/timeframe, zero timestamp, NaN/Inf/non-positive OHLC,
negative volume и один полностью валидный control.
КОГДА каждый payload поступает provider-у.
ТОГДА только control обновляет last received и допускается к delivery.
ДОЛЖЕН каждый invalid case дать диагностируемый reject.
НЕ ДОЛЖНЫ invalid cases reset idle budget/readiness.

Оракул: freshness/delivery delta на table row.
Детерминизм/evidence: fixed payload fixtures и fake clock.

### AC-EDGE-002 — Равный timestamp допустим, старый является replay
Требования: `REQ-FUNC-005`
Уровень: unit

ДАНО last broker timestamp T.
КОГДА приходят frames с `T`, `T-1 interval` и затем `T+1 interval`.
ТОГДА `T` может обновить текущую свечу, старый frame отмечается replay, новый продвигает watermark.
ДОЛЖЕН replay оставить freshness/watermark неизменными.
НЕ ДОЛЖЕН равный timestamp ошибочно считаться stale generation.

Оракул: payload/freshness/watermark после каждого шага.
Детерминизм/evidence: ordered timestamp fixtures.

### AC-EDGE-003 — Молчание Order/Trade/Account не запускает reconnect
Требования: `REQ-FUNC-010`
Уровень: component

ДАНО открытые Order/Trade/Account subscriptions без events, terminal/auth/consumer evidence.
КОГДА fake clock проходит несколько price `IdleTimeout` внутри и вне сессии.
ТОГДА subscriptions остаются теми же и reconnect count равен нулю.
ДОЛЖЕН периодический T-50 Order/Trade catch-up оставаться независимым механизмом обнаружения пропусков;
для Account отсутствие frame не считается здоровьем, а freshness должна fail-closed истекать по policy TTL.
Граница готовности: T-50 поставляет coordinator и receive/apply evidence, но не scheduler/TTL.
Владелец/поставка этих двух механизмов — OPEN DEC-41-011; до решения данный oracle не объявляется
обеспеченным зависимостью T-50 и не удаляется из приёмки. Для выбранного periodic механизма нужен
сценарий Trade после времени сборки процесса: новый GetTrades pass не использует навечно прежний end;
ограничение окна/limit не выдаётся за доказанную полноту всей account history.
НЕ ДОЛЖНА тишина публиковаться как доказательство stream health либо failure.

Оракул: нулевые Subscribe/reconnect deltas и неизменные generations.
Детерминизм/evidence: fake clock; никаких sleep.

## 7. Конкурентность и isolation

### AC-CONC-001 — Concurrent Start одного key оставляет один stream
Требования: `REQ-CONC-001`
Уровень: component

ДАНО N callers одновременно запускают один account/symbol key.
КОГДА start barrier освобождает всех callers.
ТОГДА registry содержит один активный stream и один business delivery source.
ДОЛЖНЫ все проигравшие созданные resources быть отменены/закрыты к deadline.
НЕ ДОЛЖНЫ оставаться hidden subscriptions/goroutines.

Оракул: created/active/closed counters `N`, `1`, `N-1` либо один create при coalesced startup.
Детерминизм/evidence: barriers; дополнительный `-race`.

### AC-CONC-002 — Concurrent Unauthenticated использует один refresh
Требования: `REQ-CONC-002`, `REQ-INV-001`
Уровень: component

ДАНО три streams одного auth generation одновременно завершаются `Unauthenticated`.
КОГДА callers входят в auth recovery до завершения первой операции.
ТОГДА выполняется один Auth/JwtRefresh attempt, а все waiters получают один result.
ДОЛЖЕН attempt budget уменьшиться на один network failure, не на число waiters.
НЕ ДОЛЖНЫ streams переподписаться со старым JWT.

Оракул: auth call/budget/subscription-generation ledger.
Детерминизм/evidence: singleflight entry/exit barriers.

### AC-CONC-003 — Auth refresh и transport replacement сериализованы
Требования: `REQ-CONC-003`
Уровень: component

ДАНО auth refresh уже RECOVERING и concurrent caller запрашивает full reconnect.
КОГДА оба запроса пересекаются на barrier.
ТОГДА наблюдается одна согласованная recovery transition и один итоговый generation result.
ДОЛЖЕН второй caller join/эскалировать в рамках того же incident согласно результату первого.
НЕ ДОЛЖНЫ параллельно публиковаться competing auth/transport generations.

Оракул: transition и generation ledger.
Детерминизм/evidence: controlled interleavings A→B, B→A, overlap.

### AC-CONC-004 — Старый idle timer не действует на новое generation
Требования: `REQ-CONC-004`
Уровень: unit

ДАНО timer subscription N готов сработать, а N+1 уже опубликован.
КОГДА callback N выполняется после cutover.
ТОГДА он завершается no-op.
ДОЛЖНЫ generation/readiness/budget N+1 остаться неизменными.
НЕ ДОЛЖЕН создаваться ещё один reconnect.

Оракул: нулевой reconnect delta и current-state equality.
Детерминизм/evidence: timer/cutover barriers.

### AC-CONC-005 — Catch-up одного account/generation объединяется
Требования: `REQ-CONC-005`
Уровень: component

Singleflight-поведение (одна операция на ключ `(account,generation)`, follower cancellation, отдельная
операция другого generation, bounded бюджет) проверяется RECON-AC-006 постоянного контракта
account-reconciliation (`spec/contracts/account-reconciliation/r01.md`) и здесь не дублируется.

Task-local проверка дельты: запросы идут только через coordinator T-50.
ДАНО providers и Runner одновременно запрашивают catch-up одного account/generation.
КОГДА requests пересекаются до завершения reads.
ТОГДА наблюдается один coordinator run с одним набором Order/Trade reads/apply; Account frame продолжает
идти по canonical stream/reducer path с отдельным apply ack.
НЕ ДОЛЖНЫ consumers запускать обход источников в обход coordinator.

Оракул: per-source call counts, returned identities и отсутствие direct read calls.
Детерминизм/evidence: catch-up barrier.

### AC-CONC-006 — Activation barrier исключает двойную delivery
Требования: `REQ-CONC-006`, `REQ-INV-008`
Уровень: component

ДАНО N ещё способен выдать late frame, N+1 уже получает quarantined frame, catch-up задержан.
КОГДА выполняется make-before-break cutover.
ТОГДА до activation business handler не получает N+1, после fencing не получает N.
ДОЛЖЕН quarantined N+1 слиться после Order/Trade catch-up в source ordering при закрытом open-gate.
Account frame N+1 допускается в reducer до ожидания его ack; до ack readiness/open остаются false.
Проверить сценарий, где Account ack может появиться только вследствие выпуска quarantined frame:
восстановление не зависает в цикле «нет dispatch без ack / нет ack без dispatch».
При incomplete/error Order/Trade catch-up gate остаётся закрытым, N+1 не активируется по timeout;
bounded quarantine/budget исчерпываются наблюдаемым отказом, не зависанием и не ростом памяти.
НЕ ДОЛЖЕН один business fact примениться от двух generations.

Оракул: ordered source/generation delivery ledger.
Детерминизм/evidence: barriers на N frame, N+1 frame, catch-up и activation.

### AC-CONC-007 — Независимые health/gate reasons не теряются
Требования: `REQ-CONC-007`, `REQ-FUNC-016`
Уровень: unit

ДАНО два владельца одновременно устанавливают/снимают разные fields/reason keys.
КОГДА updates пересекаются во всех трёх порядках.
ТОГДА итог содержит последнее update каждого поля независимо.
ДОЛЖЕН владелец иметь возможность снять только свой reason.
НЕ ДОЛЖНО snapshot replace терять concurrent flag.

Оракул: exact final map/health fields.
Детерминизм/evidence: barriers; дополнительный `-race`.

### AC-CONC-008 — Медленный scope не блокирует независимый
Требования: `REQ-CONC-008`, `REQ-INV-006`
Уровень: component

ДАНО заблокированный consumer account A/symbol X и готовые events account B/symbol Y.
КОГДА оба потока одновременно доставляют burst.
ТОГДА B/Y продолжает delivery и lifecycle operations в пределах собственного bound.
ДОЛЖНЫ state/metrics/reasons сохранить правильный account/symbol.
НЕ ДОЛЖЕН A/X повредить или задержать B/Y сверх общего auth/transport incident.

Оракул: delivery counts/deadlines и scoped state.
Детерминизм/evidence: per-scope barriers.

### AC-CONC-009 — Late object старого generation полностью fenced
Требования: `REQ-INV-002`, `REQ-INV-008`, `REQ-FUNC-012`
Уровень: component

ДАНО N fenced и N+1 current.
КОГДА сохранённый ClientView N, frame N, terminal N и catch-up result N поступают после cutover.
ТОГДА view возвращает `ErrGenerationDraining` до broker call, остальные inputs являются no-op.
ДОЛЖНЫ state/readiness/freshness N+1 остаться неизменными.
НЕ ДОЛЖЕН ни один late object инициировать recovery N+1.
Дополнительно приостановить настоящий Order/Trade source между read и apply, выполнить fencing,
затем отпустить source: никаких новых business state/store/gate effects старой работы после cutover.
Проверять дельту effects, а не только `Result.Stale`; committed до fencing факты не откатываются.
Отдельный случай: source N уже вошёл в write перед cutover. Publication N+1 ждёт завершения полного
effect scope N; искусственная задержка commit дольше drain deadline не даёт успешного cutover/re-arm.
Проверить отказ новой apply lease после начала drain, отсутствие глобальной блокировки счёта B и
unknown write outcome: он не выдаётся за rollback либо успешный drain.
Raw-only intake T-53 для late Trade принят DEC-41-013: допустимая raw/diagnostic дельта
проверяется AC-COMP-013 отдельно от запрещённой business/broker дельты.

Оракул: нулевой broker/effect delta и exact errors.
Детерминизм/evidence: table old-object kinds после cutover barrier.

### AC-CONC-010 — Деградация между gate checks запрещает open
Требования: `REQ-FUNC-013`
Уровень: component

ДАНО open request прошёл ранний gate.
КОГДА перед финальной проверкой устанавливается любой blocking reason.
ТОГДА Executor завершает path без `PlaceOrder`.
ДОЛЖЕН request остаться диагностируемо rejected/deferred согласно public outcome.
НЕ ДОЛЖНО раннее разрешение кэшироваться как capability.

Оракул: нулевой broker call и актуальная reason identity.
Детерминизм/evidence: barrier непосредственно перед final gate.

## 8. Restart, recovery и replay

### AC-REC-001 — Local transient recovery сохраняет transport generation
Требования: `REQ-REC-001`, `REQ-INV-001`
Уровень: component

ДАНО один stream получает channel close/допустимый transient outcome при здоровом transport.
КОГДА local retry достигает стабильной новой подписки до exhaustion.
ТОГДА меняется только subscription generation, subscribers сохраняются и delivery возобновляется.
ДОЛЖНЫ auth/transport generations и их retry counters остаться неизменными.
НЕ ДОЛЖНЫ library либо manager создать параллельный local retry.

Оракул: generation/call/subscriber ledger.
Детерминизм/evidence: fake terminal outcomes и backoff clock.

### AC-REC-002 — Accepted Subscribe не сбрасывает budget до stability
Требования: `REQ-REC-002`
Уровень: unit/component

ДАНО несколько циклов `Subscribe accepted → immediate error` и настроенный StabilityWindow.
КОГДА попытки следуют одна за другой.
ТОГДА attempt count/backoff продолжают возрастать до валидного frame либо допустимого probe+window evidence.
ДОЛЖЕН только полный evidence сбросить budget.
НЕ ДОЛЖЕН сам accepted Subscribe считаться recovery.

Оракул: exact attempt/backoff/reset sequence.
Детерминизм/evidence: fake clock и event script.

### AC-REC-003 — Auth recovery ждёт streams и catch-up
Требования: `REQ-REC-003`
Уровень: component

ДАНО успешный JWT refresh, но startup одного stream либо catch-up задержан.
КОГДА новый auth generation опубликован.
ТОГДА auth/transport readiness остаётся false до завершения обоих обязательств.
ДОЛЖЕН failure любого обязательства оставить degraded outcome.
НЕ ДОЛЖЕН один AuthService success открыть TradingGate.

Оракул: readiness/gate transition ledger.
Детерминизм/evidence: barriers на stream startup и catch-up.

### AC-REC-004 — После account stream generation запускается один catch-up
Требования: `REQ-REC-004`, `REQ-INV-001`
Уровень: component

ДАНО новое Order/Trade/Account subscription generation запущено.
КОГДА orchestration отмечает streams ready к quarantine/catch-up.
ТОГДА вызывается ровно один coordinator T-50 с полной generation identity.
ДОЛЖЕН Order/Trade catch-up reason сохраняться до обоих соответствующих apply ack; `account_state_stale`
сохраняется отдельно до live Account frame apply ack текущего generation.
НЕ ДОЛЖНЫ provider/Runner выполнять собственные reads.

Оракул: coordinator call и absence direct read calls.
Детерминизм/evidence: spies на всех read boundaries.

### AC-REC-005 — Production-off full reconnect остаётся degraded
Требования: `REQ-REC-007`, `REQ-INV-004`
Уровень: component

ДАНО `FullReconnectEnabled=false` и подтверждённое условие process-wide replacement.
КОГДА manager исчерпывает разрешённый local/auth recovery.
ТОГДА placement admission закрывается и recovery становится degraded/exhausted.
ДОЛЖНЫ старый ClientConn остаться автоматически незакрытым, local resubscribe/auth refresh — доступными.
НЕ ДОЛЖЕН создаваться transport N+1.

Оракул: client create/close count, admission и recovery state.
Детерминизм/evidence: fake manager policy fixture.

### AC-REC-006 — Probe не обновляет business freshness
Требования: `REQ-REC-006`, `REQ-INV-004`
Уровень: component

ДАНО stale price/account state и закрытый TradingGate reason.
КОГДА control unary probe успешно завершается.
ТОГДА он учитывается только как transport evidence.
ДОЛЖНЫ freshness timestamps и data-owned reasons остаться неизменными.
НЕ ДОЛЖЕН probe payload попасть в business handlers.

Оракул: before/after snapshots и нулевой handler count.
Детерминизм/evidence: probe spy.

### AC-REC-007 — Restart требует нового evidence и сохраняет persisted facts
Требования: `REQ-REC-009`
Уровень: e2e-offline

ДАНО persisted positions/orders/trades и process-local incidents/generations/timers.
КОГДА runtime закрывается и создаётся заново на тех же persisted fixtures.
ТОГДА business facts восстанавливаются, а process-local objects получают новый lifecycle.
ДОЛЖЕН open gate оставаться закрытым до нового catch-up/freshness evidence.
НЕ ДОЛЖНЫ старые timers/queues/incidents продолжить работу после restart.

Оракул: persisted state equality и новый resource/generation ledger.
Детерминизм/evidence: offline runtime fixture; test DB только при store boundary.

### AC-REC-008 — Enabled reconnect не повторяет in-flight placement
Требования: `REQ-REC-008`
Уровень: component

ДАНО full reconnect включён и placement N остановлен barrier после начала RPC.
КОГДА cutover достигает placement drain deadline.
ТОГДА manager ждёт в пределах deadline либо остаётся degraded согласно outcome boundary.
ДОЛЖЕН placement call count остаться равным одному.
НЕ ДОЛЖЕН manager отменить/повторить placement как read-only RPC.

Оракул: placement lifecycle/call ledger и cutover outcome.
Детерминизм/evidence: in-flight registry barrier.

### AC-REC-009 — Account-level overflow запускает catch-up
Требования: `REQ-FUNC-019`
Уровень: component

ДАНО bounded Order/Trade/Account queue заполнена до capacity N.
КОГДА поступает событие N+1 и admission не завершается в timeout.
ТОГДА subscription generation завершается `consumer_stall`, readiness остаётся false и вызывается catch-up.
ДОЛЖЕН transport/auth generation остаться прежним.
НЕ ДОЛЖНО событие молча исчезнуть или запустить full reconnect.

Оракул: terminal reason, queue count, catch-up/reconnect counts.
Детерминизм/evidence: queue barrier и fake clock.

### AC-REC-010 — Неуспешный catch-up можно повторить
Требования: `REQ-REC-005`
Уровень: component

ДАНО первый catch-up одного source завершился read/apply error.
КОГДА policy разрешает следующую попытку и source становится доступным.
ТОГДА повтор выполняется и может завершить актуальный generation.
ДОЛЖНЫ ранее применённые facts остаться идемпотентными.
НЕ ДОЛЖЕН первый вызов навсегда блокировать повтор либо помечать success.

Оракул: два attempts, один итоговый effect каждого fact и финальный ack.
Детерминизм/evidence: fail-once fixtures.

### AC-REC-011 — Production generation publisher интегрирован с T-50
Требования: `REQ-REC-010`, `REQ-INV-002`, `REQ-REC-004`
Уровень: DI integration

ДАНО собран production RobotProcess с fake auth/transport manager, Order/Trade/Account stream handles и T-50
coordinator.
КОГДА процесс стартует, затем происходят Order loss, Trade overflow и account recovery incident, а также
auth refresh, transport replacement и local account resubscribe.
ТОГДА начальная полная identity опубликована до открытия Account stream; каждый handle и его кадры сохраняют
свой неизменный snapshot; auth/transport/subscription components меняются только на соответствующем событии;
на каждый recovery incident обеспечивается coordinator pass с актуальным evidence, а несколько
signals одного incident coalesce. Если новый incident возник после начала уже работающего pass,
его старый success не снимает новый reason и не получает revision присоединившегося caller.
Проверить реальное повторное source чтение после завершения прежнего pass, если оно необходимо для
покрытия нового incident; финальный mapping и oracle соответствуют выбранному DEC-41-012.
ДОЛЖЕН отсутствующий publisher блокировать readiness; после cutover старый handle не меняет payload/version,
freshness, persisted event/snapshot, gate или catch-up outcome; readiness возвращается только после успешного
Order/Trade apply и live Account frame apply ack актуальной identity.
НЕ ДОЛЖНЫ default/нулевая identity, late frame или завершившийся результат старой generation считаться
актуальными; Account ack не может быть выведен из успешного Order/Trade catch-up.

Оракул: snapshots publisher/handle/coordinator/reducer, effect deltas в state/store, число coordinator calls
и readiness transitions.
Детерминизм/evidence: barriers между publication, open handle, queued old frame, cutover и catch-up completion;
проверить startup без publisher и каждую из трёх независимых смен generation.

## 9. Ошибки, retry, cancellation и escalation

### AC-ERR-001 — Повторный Unauthenticated не создаёт auth loop
Требования: `REQ-ERR-001`, `REQ-FUNC-009`
Уровень: component

ДАНО auth generation N+1 уже получен одним refresh, а новая подписка снова завершилась `Unauthenticated`.
КОГДА provider передаёт outcome manager-у.
ТОГДА возникает terminal auth incident либо единственная разрешённая transport escalation общего budget.
ДОЛЖЕН auth refresh count остаться в нормативном bound текущего incident.
НЕ ДОЛЖЕН запускаться бесконечный refresh/reconnect со старым или новым JWT.

Оракул: bounded auth/transport call counts и exact terminal state.
Детерминизм/evidence: scripted outcomes и fake backoff clock.

### AC-ERR-002 — Correlated transient failure эскалируется один раз
Требования: `REQ-ERR-002`
Уровень: component

ДАНО local budget stream исчерпан и bounded probe той же family неуспешен либо несколько families
деградировали в correlation window.
КОГДА provider сообщает failure manager-у.
ТОГДА создаётся один request process-wide reconnect или production-off degraded outcome.
ДОЛЖЕН одиночный stale price stream с успешным probe остаться local scope.
НЕ ДОЛЖНЫ независимые providers параллельно создавать transport clients.

Оракул: escalation/client-create count для table evidence cases.
Детерминизм/evidence: fake clock, family-labelled outcomes и barrier.

### AC-ERR-003 — Deadline классифицируется по владельцу
Требования: `REQ-ERR-003`
Уровень: unit

ДАНО одинаковый `DeadlineExceeded` с metadata operation deadline, caller deadline и process shutdown.
КОГДА classifier получает каждый fixture.
ТОГДА только broker/operation-owned transient получает допустимый recovery outcome.
ДОЛЖНЫ caller/shutdown cases завершиться cancellation outcome без broker-failure accounting.
НЕ ДОЛЖЕН shutdown увеличивать incident attempts или ERROR logs.

Оракул: table `(cause,owner) → class,retry,metrics/log level`.
Детерминизм/evidence: explicit context causes без реального времени.

### AC-ERR-004 — Lifecycle cancellation прекращает ожидания
Требования: `REQ-ERR-004`
Уровень: component

ДАНО stream/recovery находится в Subscribe, Recv, backoff или probe wait.
КОГДА lifecycle context отменяется с caller/cutover/shutdown cause.
ТОГДА операция завершается в bounded срок с соответствующим terminal reason.
ДОЛЖНЫ retry count и WARN/ERROR count не увеличиться.
НЕ ДОЛЖЕН после cancellation начаться новый network step.

Оракул: completion/call/log counters для каждой wait phase.
Детерминизм/evidence: cancellable barriers.

### AC-ERR-005 — Non-retriable gRPC codes завершаются сразу
Требования: `REQ-ERR-005`
Уровень: unit/component

ДАНО terminal outcome с `NotFound`, `InvalidArgument` или `PermissionDenied`.
КОГДА recovery classifier принимает outcome.
ТОГДА scope переходит в configuration/terminal incident после одной network attempt.
ДОЛЖНЫ readiness/gate оставаться degraded до нового operator/configuration action.
НЕ ДОЛЖНЫ выполняться local/auth/transport retry.

Оракул: table code → terminal class, один call, ноль retries.
Детерминизм/evidence: table-driven typed outcomes.

### AC-ERR-006 — Unknown исчерпывает только текущий budget
Требования: `REQ-ERR-006`
Уровень: unit/component

ДАНО пустой/неразобранный `Unknown` и finite max attempts N.
КОГДА N attempts завершаются тем же outcome.
ТОГДА scope получает диагностический terminal outcome на N-й ошибке.
ДОЛЖНЫ попытки/ожидания не превышать N и общий deadline.
НЕ ДОЛЖЕН Unknown запускать новый безграничный incident.

Оракул: attempts `N`, terminal class и отсутствие attempt `N+1`.
Детерминизм/evidence: fake clock и scripted errors.

### AC-ERR-007 — AuthService восстанавливается до exhaustion
Требования: `REQ-ERR-007`, `REQ-INV-007`
Уровень: component

ДАНО AuthService возвращает transient failure N-1 раз и success на N при budget не меньше N.
КОГДА один process-wide auth recovery выполняет attempts.
ТОГДА все waiters получают одно новое auth generation.
ДОЛЖНЫ backoff delays находиться в configured capped-jitter bounds и readiness оставаться false до recovery ack.
НЕ ДОЛЖНЫ отдельные streams иметь собственный auth backoff.

Оракул: attempt timestamps/bounds, один generation result и waiter results.
Детерминизм/evidence: seeded jitter source и fake clock.

### AC-ERR-008 — Consumer stall не считается transport failure
Требования: `REQ-ERR-008`
Уровень: component

ДАНО consumer handler не завершает delivery до callback timeout при здоровом stream.
КОГДА delivery budget истекает.
ТОГДА outcome имеет `consumer_stall` и деградирует только предусмотренный consumer/subscription scope.
ДОЛЖНЫ auth/transport retry/circuit counters остаться неизменными.
НЕ ДОЛЖЕН запускаться full reconnect.

Оракул: terminal class, scoped state и нулевые manager recovery calls.
Детерминизм/evidence: handler barrier и fake clock.

### AC-ERR-009 — Schedule error использует bounded fail-safe recovery
Требования: `REQ-ERR-009`
Уровень: component

ДАНО price freshness stale и schedule checker возвращает error.
КОГДА idle evaluation выполняется.
ТОГДА система рассматривает сессию как открытую, публикует schedule-unavailable reason и запускает один
bounded recovery incident.
ДОЛЖНЫ последующие timer ticks присоединяться/подчиняться тому же budget/circuit.
НЕ ДОЛЖНА ошибка schedule подавить stale recovery или создать retry storm.

Оракул: один incident, recovery attempt bounds и отдельный reason.
Детерминизм/evidence: fake checker/clock и repeated ticks.

### AC-ERR-010 — Исчерпание gap-fill оставляет `gap_unresolved`
Требования: `REQ-FUNC-008`
Уровень: component

ДАНО gap-fill достигает ровно одного из configured page/horizon/deadline/buffer limits без доказанного closure.
КОГДА recovery завершается.
ТОГДА outcome равен `gap_unresolved`, price readiness/gate остаются закрыты.
ДОЛЖЕН live transport иметь право продолжить приём в пределах buffer policy.
НЕ ДОЛЖНО generation активироваться для business delivery.

Оракул: outcome/readiness/gate/activation state для каждого limit kind.
Детерминизм/evidence: limit fixtures и fake clock.

### AC-ERR-011 — Placement errors никогда не дают второй RPC
Требования: `REQ-INV-003`, `REQ-DATA-006`
Уровень: component

ДАНО table исходов после начала `PlaceOrder`: `Unauthenticated`, timeout, `Unavailable`, cancel и reset.
КОГДА placement boundary возвращает каждый outcome вызывающему.
ТОГДА attempt завершается без автоматического повторного `PlaceOrder`.
ДОЛЖЕН последующий auth recovery влиять только на будущий новый intent после разрешения outcome policy.
НЕ ДОЛЖЕН legacy generic retry/close retry увеличить call count выше одного.

Оракул: ровно один broker call на table row.
Детерминизм/evidence: fake placement endpoint/counters.

### AC-ERR-012 — Close timeout сохраняет terminal/draining outcome
Требования: `REQ-ERR-010`
Уровень: component

ДАНО lifecycle resource не завершает собственную goroutine до Close deadline.
КОГДА bounded Close/rollback/shutdown истекает.
ТОГДА caller получает агрегированный terminal error, state остаётся наблюдаемо `DRAINING/TERMINAL`, admission закрыт.
ДОЛЖЕН поздний выход goroutine завершить cleanup не более одного раза.
НЕ ДОЛЖЕН timeout принудительно double-close channel или разрешить новый RPC.

Оракул: returned error/state/admission и close counters до/после late release.
Детерминизм/evidence: goroutine barrier и fake deadline.

### AC-ERR-013 — AuthService exhaustion создаёт один critical outcome
Требования: `REQ-ERR-007`
Уровень: component

ДАНО AuthService возвращает transient error на все N разрешённых attempts.
КОГДА общий auth budget исчерпывается.
ТОГДА recovery переходит в `EXHAUSTED`, readiness/gate остаются degraded и создаётся один critical outcome.
ДОЛЖНЫ waiters получить тот же final result.
НЕ ДОЛЖЕН stream возобновить подписку со старым JWT или начать attempt N+1.

Оракул: N auth calls, один critical outcome, одинаковые waiter results.
Детерминизм/evidence: fake clock и scripted failures.

## 10. Конфигурация и время

### AC-CONF-001 — Recovery policies изолированы и конечны
Требования: `REQ-CONF-001`, `REQ-CONF-002`
Уровень: contract

ДАНО валидная конфигурация с различными Local/Auth/Transport values.
КОГДА config загружается и каждый scope начинает recovery.
ТОГДА scope использует только свои attempts/deadline/timeouts/backoff/stability values.
ДОЛЖЕН Transport дополнительно получить correlation window и circuit cooldown.
НЕ ДОЛЖНА правка одного scope неявно менять другой.

Оракул: parsed policy equality и observed fake-clock schedules.
Детерминизм/evidence: explicit config fixture.

### AC-CONF-002 — Zero/negative values имеют однозначный outcome
Требования: `REQ-CONF-003`
Уровень: unit

ДАНО каждое numeric recovery field со значениями negative, zero и minimal valid.
КОГДА startup validation выполняется.
ТОГДА negative и недокументированный zero отклоняются, документированный disable-zero выключает только свой level.
ДОЛЖЕН minimal valid пройти validation.
НЕ ДОЛЖНО zero создавать infinite retry/wait.

Оракул: table field/value → error/disabled/value.
Детерминизм/evidence: table-driven config validation.

### AC-CONF-003 — Отсутствующие поля получают совместимые defaults
Требования: `REQ-CONF-004`
Уровень: contract

ДАНО legacy config без новых T-41 fields.
КОГДА config декодируется.
ТОГДА каждое отсутствующее новое поле получает один документированный finite safe default.
ДОЛЖЕН повторный encode/decode сохранять resolved policy.
НЕ ДОЛЖНА legacy config незаметно включить full reconnect или unbounded resource.

Оракул: resolved config snapshot.
Детерминизм/evidence: versioned legacy fixture.

### AC-CONF-004 — Production default full reconnect выключен
Требования: `REQ-CONF-005`
Уровень: static/contract

ДАНО production config defaults и deployment/config examples.
КОГДА они загружаются без explicit rollout override.
ТОГДА `FullReconnectEnabled` равен false.
ДОЛЖЕН explicit true быть отличимым configuration change и проходить только documented post-T-69 gate.
НЕ ДОЛЖЕН default/profile автоматически включать replacement.

Оракул: parsed production/default fixtures и static inventory.
Детерминизм/evidence: no environment secrets; checked config artifacts.

### AC-CONF-005 — Queue configuration запрещает unbounded capacity/wait
Требования: `REQ-CONF-006`
Уровень: unit/contract

ДАНО queue capacity/high-watermark/enqueue/callback values на invalid, minimum и maximum supported границах.
КОГДА validation выполняется.
ТОГДА согласованные finite values принимаются, zero/negative/unbounded/inconsistent отклоняются.
ДОЛЖЕН high-watermark находиться в допустимом отношении к capacity.
НЕ ДОЛЖЕН invalid config достигнуть live startup.

Оракул: table validation outcomes.
Детерминизм/evidence: pure config tests.

### AC-CONF-006 — Price idle и health threshold согласованы
Требования: `REQ-CONF-007`
Уровень: unit/contract

ДАНО equal и contradictory `IdleTimeout`/health threshold fixtures.
КОГДА config composition выполняется.
ТОГДА equal/single-source fixture принимается, contradictory — отклоняется до startup.
ДОЛЖЕН provider и health получить одно resolved значение.
НЕ ДОЛЖНЫ они классифицировать один age противоположно.

Оракул: validation result и resolved values.
Детерминизм/evidence: fake config fixtures.

### AC-TIME-001 — Idle threshold соблюдает `<T`, `==T`, `>T`
Требования: `REQ-TIME-001`, `REQ-FUNC-003`
Уровень: unit

ДАНО открытая сессия, base freshness time и `IdleTimeout=T`.
КОГДА clock устанавливается в `T-ε`, `T`, `T+ε`.
ТОГДА recovery отсутствует в первом случае и инициируется ровно один раз в двух последних.
ДОЛЖЕН equality case считаться idle.
НЕ ДОЛЖЕН timer scheduling jitter менять classification заданного `now`.

Оракул: recovery counts `[0,1,1]` на независимых fixtures.
Детерминизм/evidence: fake clock/manual timer fire.

### AC-TIME-002 — Session intervals имеют `[start,end)`
Требования: `REQ-TIME-002`
Уровень: unit

ДАНО interval в явной timezone и соседние boundaries.
КОГДА checker вызывается в `start-ε`, `start`, `end-ε`, `end`.
ТОГДА `InSession` равен `[false,true,true,false]`.
ДОЛЖЕН результат быть одинаков при другой host timezone.
НЕ ДОЛЖЕН end трактоваться inclusive.

Оракул: exact table result.
Детерминизм/evidence: fixed timezone/location fixtures.

### AC-TIME-003 — Schedule cache пересчитывается после ValidUntil
Требования: `REQ-TIME-003`
Уровень: unit

ДАНО cached intervals и result с `ActiveFrom/ValidUntil`.
КОГДА calls выполняются до, ровно в и после `ValidUntil`.
ТОГДА до границы используется валидный interval cache, на/после границы состояние пересчитывается для `now`.
ДОЛЖНЫ `ActiveFrom/ValidUntil` соответствовать текущему/следующему boundary.
НЕ ДОЛЖЕН кэшироваться старый boolean через границу.

Оракул: schedule-source calls и exact state values.
Детерминизм/evidence: fake clock/schedule source.

### AC-TIME-004 — После паузы предоставляется полный IdleTimeout
Требования: `REQ-TIME-004`, `REQ-FUNC-003`
Уровень: unit/component

ДАНО bar прошлой сессии, новая `ActiveFrom`, subscription start и отсутствие нового bar.
КОГДА сессия открывается после ночи либо внутридневной паузы.
ТОГДА первый idle recovery возможен не раньше `max(ActiveFrom,subscriptionStartedAt,lastValidReceivedAt)+T`.
ДОЛЖЕН в точной границе начаться один recovery.
НЕ ДОЛЖЕН возраст старого bar вызвать немедленный reconnect.

Оракул: next timer/recovery time для обоих видов паузы.
Детерминизм/evidence: fake clock/session intervals.

### AC-TIME-005 — Gap-fill limits соблюдают `N-1/N/N+1`
Требования: `REQ-TIME-005`
Уровень: component

ДАНО отдельно page, horizon и buffer limits N.
КОГДА gap требует `N-1`, `N` и `N+1` единиц.
ТОГДА первые два завершаются в пределах policy, а `N+1` даёт `gap_unresolved` без extra request/admission.
ДОЛЖЕН missing watermark использовать bounded bootstrap fixture.
НЕ ДОЛЖНА история запрашиваться без finite lower/upper boundary.

Оракул: request/buffer counts и outcomes.
Детерминизм/evidence: fixed history pages и fake clock.

## 11. Наблюдаемость

### AC-OBS-001 — Один incident логирует переходы без дублей
Требования: `REQ-OBS-001`
Уровень: component

ДАНО incident с несколькими internal retries и последующим подтверждённым recovery.
КОГДА полный lifecycle выполняется.
ТОГДА существует один WARN начала, промежуточные DEBUG/metrics и ровно один INFO восстановления.
ДОЛЖЕН continuing summary соблюдать configured rate limit и suppressed count.
НЕ ДОЛЖНА одна error появляться ERROR/WARN одновременно на нескольких слоях.

Оракул: structured log entries grouped by incident/scope.
Детерминизм/evidence: observer logger и fake clock.

### AC-OBS-002 — Recovery logs диагностичны и не раскрывают secrets
Требования: `REQ-OBS-002`
Уровень: contract

ДАНО errors/payloads, содержащие sentinel API key/JWT, и известный recovery context.
КОГДА все log paths incident выполняются.
ТОГДА entries содержат scope, account/symbol, code, generations, attempt, next retry, duration и outcome по применимости.
ДОЛЖНЫ sentinel secrets отсутствовать в message, fields и serialized error.
НЕ ДОЛЖНЫ secret-derived значения использоваться для correlation.

Оракул: parsed structured logs и отрицательный поиск sentinels.
Детерминизм/evidence: synthetic credentials only.

### AC-OBS-003 — One-hot recovery gauge обновляется и удаляется
Требования: `REQ-OBS-003`
Уровень: contract

ДАНО scope проходит все recovery states и затем owner удаляется.
КОГДА метрика собирается после каждого transition.
ТОГДА ровно одна state series равна 1, предыдущие равны 0; после удаления stale series отсутствуют/обнулены
согласно registry contract.
ДОЛЖЕН finite state label set оставаться фиксированным.
НЕ ДОЛЖНЫ завершённые owners накапливать active series.

Оракул: gathered Prometheus families после каждого шага.
Детерминизм/evidence: isolated registry.

### AC-OBS-004 — Attempts и generations имеют bounded labels
Требования: `REQ-OBS-004`
Уровень: contract

ДАНО local/auth/transport attempts и смены трёх generation kinds.
КОГДА metrics собираются.
ТОГДА counters/gauges отражают точные scopes/reasons/current values.
ДОЛЖЕН label order начинаться с account для dynamic Vec.
НЕ ДОЛЖНЫ labels включать incident/request/order/run IDs или error text.

Оракул: metric descriptors и sample values.
Детерминизм/evidence: isolated registry fixtures.

### AC-OBS-005 — Price metrics различают receive, delivery и queue stall
Требования: `REQ-OBS-005`, `REQ-FUNC-006`
Уровень: contract/component

ДАНО один received bar, один fast consumer и один blocked consumer.
КОГДА bar проходит dispatch.
ТОГДА received timestamp общий, fast delivered обновлён, blocked delivered остаётся старым, queue depth/age/
handler duration отражают stall.
ДОЛЖЕН idle timeout counter увеличиться только на idle event.
НЕ ДОЛЖЕН blocked consumer менять transport receive metric.

Оракул: exact gathered samples до/после release.
Детерминизм/evidence: fake clock и delivery barrier.

### AC-OBS-006 — Readiness деградирует и re-arm только по ack
Требования: `REQ-OBS-006`
Уровень: component

ДАНО active recovery либо stale held position после grace.
КОГДА degraded evidence устанавливается, затем приходит только частичный recovery и наконец полный current ack.
ТОГДА readiness false на первых двух шагах и true только после последнего при отсутствии других reasons.
ДОЛЖНЫ независимые reasons сохраняться.
НЕ ДОЛЖЕН probe/старый result выполнить re-arm.

Оракул: readiness/reason sequence.
Детерминизм/evidence: fake clock и ack barriers.

### AC-OBS-007 — Critical stale alert содержит bounded exposure identity
Требования: `REQ-OBS-007`
Уровень: component/static

ДАНО persisted held position, открытая сессия и stale age после grace.
КОГДА alert state вычисляется.
ТОГДА signal содержит account, bounded robot identity, symbol, position и age.
ДОЛЖЕН сигнал исчезнуть при fresh price/закрытой позиции/вне сессии.
НЕ ДОЛЖЕН он подменять отдельный deadline/overdue alert T-48.

Оракул: alert samples/expressions для positive и re-arm fixtures.
Детерминизм/evidence: fake clock/session; static expression check.

### AC-OBS-008 — Metric schema сохраняет cardinality compatibility
Требования: `REQ-OBS-008`
Уровень: contract/static

ДАНО inventory новых и изменяемых metrics и dashboard/alert consumers.
КОГДА descriptors сравниваются с опубликованной schema.
ТОГДА account является первым dynamic label, consumer bounded, несовместимый label set имеет новое имя и
синхронно обновлённые consumers.
ДОЛЖНЫ запрещённые high-cardinality labels отсутствовать.
НЕ ДОЛЖНА старая metric name менять label set на месте.

Оракул: descriptor snapshots и статические ссылки dashboards/alerts.
Детерминизм/evidence: repository artifacts only.

### AC-OBS-009 — Exhausted incident логирует один terminal ERROR
Требования: `REQ-OBS-001`
Уровень: component

ДАНО incident с несколькими internal retries, для которого recovery не достигнуто.
КОГДА incident достигает своего terminal outcome.
ТОГДА существует один WARN начала, промежуточные DEBUG/metrics и ровно один итоговый ERROR со stack trace.
ДОЛЖЕН continuing summary до terminal соблюдать rate limit и suppressed count.
НЕ ДОЛЖНА одна terminal error дублироваться provider/library/manager слоями.

Оракул: structured log entries grouped by incident/scope.
Детерминизм/evidence: observer logger и fake clock.

## 12. Совместимость и consumers

### AC-COMP-001 — Root использует стабильную identity local module
Требования: `REQ-COMP-001`
Уровень: static/contract

ДАНО root и nested module metadata.
КОГДА dependency graph строится offline/с разрешённым module cache.
ТОГДА root импортирует `github.com/victor-diditskiy/go-finam-grpc` и local replace указывает на nested module.
ДОЛЖЕН package name оставаться `finam`.
НЕ ДОЛЖЕН production graph содержать старый `github.com/Ruvad39/go-finam-grpc`.

Оракул: module/import graph и package compile contract.
Детерминизм/evidence: repository/module metadata.

### AC-COMP-002 — Поддерживаемая surface ограничена фактическими consumers
Требования: `REQ-COMP-002`
Уровень: static/contract

ДАНО allowlist supported Client/Auth/options/lifecycle, unary API и четырёх streams.
КОГДА public surface nested module инвентаризируется.
ТОГДА каждый фактически используемый symbol присутствует и compile-consumer проходит.
ДОЛЖНЫ неиспользуемые Quote/OrderBook/OrderTrade/examples отсутствовать из declared supported surface.
НЕ ДОЛЖНО отсутствие неиспользуемого API считаться compatibility failure.

Оракул: allowlist-to-symbol/import comparison.
Детерминизм/evidence: static inventory и compile fixture.

### AC-COMP-003 — Legacy API ограничен миграционной границей
Требования: `REQ-COMP-003`
Уровень: contract/static

ДАНО declared legacy compile consumers и managed live graph.
КОГДА оба набора проверяются.
ТОГДА legacy constructors/options сохраняют compile compatibility для заявленного списка, а live graph
использует managed constructors.
ДОЛЖНЫ deprecated legacy streams делегировать one-attempt semantics без скрытого reconnect.
НЕ ДОЛЖЕН live owner удерживать raw/generated client через legacy API.

Оракул: compile contracts и static dependency graph.
Детерминизм/evidence: repository fixtures.

### AC-COMP-004 — Nested module автономен от микросервиса
Требования: `REQ-COMP-004`
Уровень: static

ДАНО import graph и source inventory nested module.
КОГДА проводится статическая проверка boundary.
ТОГДА модуль не импортирует `finam-downloader` packages и не содержит application trading/readiness policy.
ДОЛЖЕН module path совпадать с будущим repository path.
НЕ ДОЛЖЕН гипотетический removal root workspace требовать изменения module API/imports.

Оракул: imports и forbidden dependency/policy scan.
Детерминизм/evidence: repository artifacts only.

### AC-COMP-005 — Provenance и upstream allowlist полны
Требования: `REQ-COMP-005`
Уровень: static

ДАНО содержимое nested module.
КОГДА provenance artifacts проверяются.
ТОГДА присутствуют исходная MIT license, upstream URL/base revision/last checked release, allowlist symbols/files
и fork changelog с происхождением перенесённых изменений.
ДОЛЖЕН update procedure сравнивать только allowlist.
НЕ ДОЛЖНА документация обещать автоматическое сопровождение всей upstream surface.

Оракул: cross-check metadata, source inventory и license notice.
Детерминизм/evidence: static files.

### AC-COMP-006 — Root и nested verification запускаются независимо
Требования: `REQ-COMP-006`
Уровень: contract

ДАНО CI/build definitions проекта.
КОГДА выполняются declared verification jobs.
ТОГДА root module и nested module отдельно compile/test, а lifecycle/concurrency набор nested module отдельно
доступен для race-проверки.
ДОЛЖЕН failure nested job делать общий verification unsuccessful.
НЕ ДОЛЖЕН root-only `go test ./...` считаться проверкой nested module.

Оракул: CI command inventory и controlled failing nested fixture/job dependency.
Детерминизм/evidence: offline CI configuration/commands.

### AC-COMP-007 — Live graph не содержит raw client обходов
Требования: `REQ-COMP-007`, `REQ-FUNC-012`, `REQ-FUNC-014`
Уровень: static/component

ДАНО production DI/runtime graph price, streams, placement, unary consumers и auth refresh.
КОГДА graph строится и инвентаризируется.
ТОГДА каждый live broker operation проходит через manager capability/factory и placement final gate.
ДОЛЖНЫ offline legacy entrypoints быть явно отделены от live graph.
НЕ ДОЛЖНЫ live components хранить raw Client/ClientConn/generated clients или самостоятельный refresher.

Оракул: dependency graph плюс component call path fixture.
Детерминизм/evidence: static inventory и fake manager.

### AC-COMP-008 — T-41 не присваивает contracts соседних задач
Требования: `REQ-COMP-008`
Уровень: contract/static

ДАНО interfaces/reasons T-48, T-50 и T-69.
КОГДА T-41 recovery завершает свои transitions.
ТОГДА она публикует generations/loss evidence и вызывает T-50 coordinator, но не снимает чужие reasons и не
создаёт deadline/unknown-placement policy.
ДОЛЖНЫ соседние contracts сохранить ownership и identity.
НЕ ДОЛЖЕН transport success объявлять close/net/placement outcome.

Оракул: contract inventory и reason transition fixture.
Детерминизм/evidence: interface fakes/static docs.

### AC-COMP-009 — Account streams остаются активны вне сессии
Требования: `REQ-COMP-009`
Уровень: component

ДАНО закрытая торговая сессия и активные Order/Trade/Account subscriptions.
КОГДА приходит late fill/state либо terminal/auth outcome.
ТОГДА payload доставляется, а outcome запускает ту же разрешённую recovery policy.
ДОЛЖНО простое отсутствие events оставаться no-op.
НЕ ДОЛЖЕН session close останавливать account-level streams.

Оракул: delivery/recovery/subscription counts.
Детерминизм/evidence: fake session checker и streams.

### AC-COMP-010 — Account inventory поставляется только после prerequisite T-63
Требования: `REQ-COMP-010`
Уровень: contract/static

ДАНО delivery dependency graph T-41 и подтверждённый contract ранней schema/store/query части T-63
(consumed revision: t-63 constraints r10).
КОГДА account-scoped inventory, critical stale exposure и производные gate/readiness/alert/close-authorization
effects проверяются на готовность к реализации и приёмке.
ТОГДА каждый такой effect имеет обязательную predecessor dependency на завершённый T-63 contract, а
остальной transport/fork scope T-41 не получает ложной зависимости от полного завершения T-63.
ДОЛЖЕН consumed contract предоставлять persisted account identity robots/positions, integrity/backfill
evidence и account-filtered held-position lookup.
НЕ ДОЛЖНЫ T-41 artifacts содержать competing account migration/backfill, robot-only/global-account fallback
либо допущение «один account на DB».

Оракул: однозначный dependency edge в current plan/contract inventory, отсутствие forbidden fallback/scope и
совпадение consumed T-63 revision с завершённым evidence.
Детерминизм/evidence: static specification/plan inventory и compile contract; runtime isolation отдельно
доказывает AC-HAPPY-008.


### AC-COMP-011 — T-53 raw/provenance переживают transport migration
Требования: `REQ-COMP-011`, `REQ-COMP-007`
Уровень: integration с совместимым T-53 boundary; до готовности — contract fixture

ДАНО valid-account raw Trade с отсутствующим size, malformed numeric либо price за точностью float64.
КОГДА live/GetTrades проходит managed adapter, queue и T-53 intake.
ТОГДА source strings/presence/parse outcome сохранены до legacy converter; refusal apply не выдаётся за
отсутствие raw fact, а raw success не открывает T-50 completeness. При отказе intake нет apply этого fact.
Проверить overlap handles N/N+1: событие N сохраняет source-pass N, late end N не завершает N+1;
per-pass ID не равен transport generation по требованию и не используется как fencing counter.
Оракул: raw envelope/pass/effect ledger; source-pass store stall ограничен shutdown deadline.
Политика приёма late Trade после fencing принята DEC-41-013; проверка — AC-COMP-013.

### AC-COMP-012 — T-62 не обходит transport boundary
Требования: `REQ-COMP-012`, `REQ-COMP-007`
Уровень: contract

ДАНО тестовый metadata consumer Asset facade, неизвестная instrument spec и retained facade N.
КОГДА выполнен cutover и consumer пытается новое чтение через N.
ТОГДА broker call отсутствует; актуальный facade сохраняет исходные metadata и account scope, не
подставляет units/step/minimum и не выполняет valuation. Отказ T-62 не блокирует T-53 raw intake.
Оракул: broker call count, immutable DTO/source evidence и отсутствие domain conversions.
Рабочий provider и состав классов ожидают решения T-62; этот AC не объявляет их реализованными.


## 13. Security, trust boundaries и account isolation

### AC-SEC-001 — Credentials не покидают auth/client boundary
Требования: `REQ-SEC-001`
Уровень: contract

ДАНО synthetic sentinel API key/JWT и все public ClientView/event/error/log/metric outputs.
КОГДА auth, success и failure paths выполняются.
ТОГДА credentials доступны только fake auth/client boundary.
ДОЛЖНЫ public capabilities разрешать только declared RPC без credential mutation/access.
НЕ ДОЛЖЕН sentinel присутствовать ни в одном captured output/fixture snapshot.

Оракул: exhaustive output capture и отрицательный sentinel scan.
Детерминизм/evidence: только synthetic secrets.

### AC-SEC-002 — Несовпадение account/environment запрещает side effect
Требования: `REQ-SEC-002`
Уровень: component

ДАНО capability account A/environment X и request account B либо environment Y.
КОГДА request пытается начать stream, catch-up или placement.
ТОГДА операция fail-closed до broker boundary с диагностируемой scope error.
ДОЛЖЕН matching control выполнить разрешённый fake call.
НЕ ДОЛЖНО возникнуть persistence/cache/metric изменение чужого account.

Оракул: zero broker/effect calls mismatch и one control call.
Детерминизм/evidence: account-labelled fakes.

### AC-SEC-003 — Невалидный broker payload не имеет safety effects
Требования: `REQ-SEC-003`
Уровень: unit/component

ДАНО nil, partial и domain-inconsistent Bar/Order/Trade/Account payloads.
КОГДА они проходят transport и domain validation boundary.
ТОГДА каждый отвергается для business apply с source-scoped diagnostic outcome.
ДОЛЖНЫ freshness/readiness/gate и business persistence (orders, positions и financial effects) остаться неизменными.
ДЛЯ Trade с подтверждённой account identity raw envelope может быть сохранён по AC-COMP-011/013;
это не считается business persistence или успешным apply.
НЕ ДОЛЖЕН Trade с отсутствующей/чужой account identity получить raw attribution или запись в чужой account.
НЕ ДОЛЖЕН invalid payload считаться stability/live freshness evidence.

Оракул: zero freshness/gate/business delta; для valid-account malformed Trade допускается только scoped raw delta.
Детерминизм/evidence: fixed payloads, account identity и раздельные raw/business ledgers.

### AC-SEC-004 — Missing/invalid credentials fail closed и изолированы
Требования: `REQ-SEC-004`, `REQ-INV-006`
Уровень: component

ДАНО account с empty/invalid credentials и отдельный корректный account.
КОГДА startup/auth recovery выполняется для обоих.
ТОГДА первый получает configuration/auth incident с закрытыми admission/gate, второй не повреждается.
ДОЛЖЕН пустой credential не достигнуть AuthService call.
НЕ ДОЛЖНЫ credentials/state/errors смешаться между accounts.

Оракул: scoped states и auth call arguments/counts.
Детерминизм/evidence: synthetic account fixtures.

## 14. Performance, backpressure и ресурсы

### AC-NFR-001 — Repeated recovery не накапливает goroutines/resources
Требования: `REQ-NFR-001`
Уровень: component

ДАНО N последовательных recoveries каждого stream/refresher scope.
КОГДА каждый incident завершается и runtime закрывается.
ТОГДА active resources возвращаются к baseline после каждого цикла и к нулю после Close.
ДОЛЖЕН каждый timer/worker/subscription иметь один terminal lifecycle.
НЕ ДОЛЖЕН resource count расти пропорционально завершённым incidents.

Оракул: managed-resource counters; leak detector как дополнительный evidence.
Детерминизм/evidence: controlled cycles; повторный `-race` дополнительно.

### AC-NFR-002 — Price queue coalesce только один interval
Требования: `REQ-NFR-002`, `REQ-FUNC-018`
Уровень: unit/component

ДАНО bounded price queue capacity N, updates одного interval и затем N разных intervals.
КОГДА поступает новый update при заполнении.
ТОГДА старый update того же interval может быть заменён latest value; новый distinct interval получает
bounded consumer-stall outcome при отсутствии capacity.
ДОЛЖЕН queue size не превышать N.
НЕ ДОЛЖЕН distinct interval молча вытесняться/coalesce.

Оракул: queue contents/size и terminal notification.
Детерминизм/evidence: queue admission barrier.

### AC-NFR-003 — Account queue overflow не теряет event молча
Требования: `REQ-NFR-003`, `REQ-FUNC-019`
Уровень: component

ДАНО Order/Trade/Account queue заполнена N elements.
КОГДА event N+1 достигает enqueue timeout.
ТОГДА наблюдаемы `consumer_stall`, termination generation и catch-up request.
ДОЛЖЕН queue size остаться bounded N.
НЕ ДОЛЖЕН event считаться успешно доставленным или silently dropped.

Оракул: queue/event/terminal/catch-up ledger.
Детерминизм/evidence: deterministic full queue and fake clock.

### AC-NFR-004 — Blocked consumer не блокирует reader и соседей
Требования: `REQ-NFR-004`, `REQ-FUNC-018`
Уровень: component

ДАНО один заблокированный price consumer и один быстрый consumer общего symbol stream.
КОГДА stream выдаёт burst больше queue capacity медленного consumer.
ТОГДА быстрый consumer и Recv loop продолжают принимать весь допустимый burst.
ДОЛЖЕН деградировать только медленный consumer.
НЕ ДОЛЖЕН общий stream reconnect-иться из-за его stall.

Оракул: received/fast delivery counts и zero reconnect count.
Детерминизм/evidence: consumer barrier и finite burst.

### AC-NFR-005 — Длительный отказ ограничивает request/resource storm
Требования: `REQ-NFR-005`, `REQ-INV-007`
Уровень: component

ДАНО длительный scripted transport/auth outage, M concurrent callers и finite budgets/cooldown.
КОГДА fake clock проходит весь incident interval.
ТОГДА network attempts/client creations не превышают policy bounds, callers join shared operations.
ДОЛЖНЫ delays находиться в capped-jitter bounds и cancellation остановить дальнейшие attempts.
НЕ ДОЛЖЕН count умножаться на M/число streams.

Оракул: attempts/clients/timestamps against independent bound calculation.
Детерминизм/evidence: seeded jitter и fake clock.

### AC-NFR-006 — Terminal owners очищают maps/buffers/metric series
Требования: `REQ-NFR-006`
Уровень: component

ДАНО N уникальных owners/generations/incidents последовательно создаются и завершаются.
КОГДА последний owner каждого scope удаляется.
ТОГДА registries, quarantine buffers, timers и owned metric series возвращаются к baseline.
ДОЛЖНЫ current shared resources сохраняться, пока есть хотя бы один owner.
НЕ ДОЛЖНЫ stale keys/series расти с N.

Оракул: sizes после каждого cleanup и final baseline equality.
Детерминизм/evidence: deterministic create/remove loop.

### AC-NFR-007 — Shutdown bounded при зависшем Recv/consumer
Требования: `REQ-NFR-007`, `REQ-INV-007`
Уровень: component

ДАНО Recv и consumer заблокированы на barriers, shutdown deadline равен T.
КОГДА shutdown context достигает T.
ТОГДА shutdown возвращает к T с terminal timeout outcome и закрытым admission.
ДОЛЖЕН release barriers позволить cleanup завершиться ровно один раз.
НЕ ДОЛЖЕН shared state lock удерживаться во время ожидания goroutines.

Оракул: fake-clock completion boundary и доступность concurrent state query/update.
Детерминизм/evidence: barriers/fake clock; дополнительный `-race`.

## 15. Документация и эксплуатация

### AC-DOC-001 — Runbook различает recovery outcomes
Требования: `REQ-DOC-001`
Уровень: static

ДАНО operator documentation T-41.
КОГДА проверяются local/auth/full recovery, terminal failure, consumer stall, silent hang, `gap_unresolved`,
production-off full reconnect и exhausted/configuration state.
ТОГДА для каждого описаны observable signals и допустимое operator action.
ДОЛЖЕН silent hang называться недоказанным до catch-up evidence.
НЕ ДОЛЖЕН runbook советовать unsafe placement retry или включение full reconnect до T-69.

Оракул: checklist всех states/actions против requirements.
Детерминизм/evidence: static review.

### AC-DOC-002 — Fork documentation фиксирует selective maintenance
Требования: `REQ-DOC-002`
Уровень: static

ДАНО maintenance documentation fork.
КОГДА новый consumer method и upstream update рассматриваются по процедуре.
ТОГДА описан перенос только нужного symbol/file с provenance и verification.
ДОЛЖЕН отдельный repository migration использовать тот же module path.
НЕ ДОЛЖНА процедура требовать сопровождения всех upstream streams.

Оракул: procedure checklist и согласованность с allowlist/provenance files.
Детерминизм/evidence: static review.

### AC-DOC-003 — T-41 нельзя завершить без обновления skill
Требования: `REQ-DOC-003`
Уровень: static

ДАНО реализация и final verification T-41 одобрены.
КОГДА проверяется completion checklist задачи.
ТОГДА присутствует отдельный результат skill-builder flow для `finam-grpc-client.md`.
ДОЛЖЕН skill быть сверён с фактическими interfaces/tests до статуса COMPLETE.
НЕ ДОЛЖНА задача закрыться только с предварительным текстом proposal.

Оракул: plan/status/checkpoint и skill-builder evidence.
Детерминизм/evidence: repository artifacts.

### AC-DOC-004 — Domain skill соответствует итоговому transport contract
Требования: `REQ-DOC-004`
Уровень: static

ДАНО обновлённый Finam gRPC skill и соседние domain skills.
КОГДА выполняется consistency review.
ТОГДА skill различает JWT refresh/RPC recreation/ClientConn replacement, три generations, retry ownership,
catch-up/fencing, selective fork и redaction.
ДОЛЖНЫ ссылки/API соответствовать итоговому коду и tests.
НЕ ДОЛЖЕН старый Ruvad39 client называться runtime implementation или возникать противоречие соседним skills.

Оракул: checklist и symbol/reference comparison с реализацией.
Детерминизм/evidence: static review/skill validator при наличии.

## 16. Требования к тестовой среде и безопасности

- Реальная БД: только `*_test` через `internal/testdb.URL(t)`; `shares_analyzer` запрещена.
- Live trading/broker calls: запрещены; `cmd/trading_robot` не запускается.
- Finam API, AuthService и placement проверяются только contract fixtures/fakes без реальных credentials.
- Временные сценарии используют fake clock и явно запускаемые timers; real sleep не является oracle.
- Конкурентные сценарии используют barriers/hooks; `-race` и повторные прогоны только дополняют deterministic oracle.
- Nested и root modules проверяются отдельными командами; сетевое скачивание dependencies не является частью AC.
- Synthetic secret sentinels не должны совпадать с реальными API keys/JWT.

## 17. Deferred scope и осознанные ограничения проверки

| Пункт | Почему не проверяется в этой задаче | Владелец | Текущее mitigation/evidence |
|---|---|---|---|
| Обязательное закрытие по price/wall-clock deadline | T-41 проверяет transport recovery и directional gate, но не торговую deadline-semantics. | T-48 | AC-HAPPY-007, AC-OBS-007; интеграционный close-сценарий позже в T-48. |
| AccountReconciler/read contract (T-50) и net/watermark consistency (T-73) | T-41 потребляет узкий coordinator contract, не реализует policy. | T-50/T-73 | AC-DATA-004—006, AC-REC-004/010; net gate остаётся закрытым без ack. |
| Silent half-open Order/Trade/Account detection | Silence не является failure evidence, heartbeat/planned rotation отсутствуют. | T-50/будущее improvement | AC-EDGE-003 и периодический catch-up. |
| Durable `placement_unknown` и safe retry | Требует persistence/reconciliation вне T-41. | T-69 | AC-DATA-007, AC-ERR-011; один RPC и закрытый admission. |
| Production enablement full reconnect | До durable T-69 небезопасно закрывать Conn с in-flight unknown placement. | T-69 + rollout | AC-REC-005 и production default false. |
| Гарантия close без цен | Не является transport contract. | T-48 | Critical stale alert/readiness; AC-HAPPY-008, AC-OBS-007. |
| Публикация fork в отдельный repository | Отдельный migration/release step после стабилизации. | будущая задача | AC-COMP-001/004/005 сохраняют переносимость. |
| Полная upstream API compatibility | Не нужна фактическим consumers. | N/A, осознанно исключено | AC-COMP-002/003 проверяют selective surface. |
| Реализация account identity schema/backfill/integrity и базового account-scoped position query | Это обязательный predecessor contract, но его реализация и собственная приёмка принадлежат T-63. | T-63 | AC-COMP-010 проверяет dependency/ownership; AC-HAPPY-008 потребляет завершённый contract и проверяет T-41 effect. |

## 18. Gaps входных требований

- Нет.

## 19. Профиль полноты AC

| Аспект | Применим | AC / почему N/A |
|---|---|---|
| Happy + prohibited effect | да | AC-HAPPY-001—010, отрицательные oracle во всех сценариях |
| State machine | да | AC-STATE-001—008 |
| Boundaries | да | AC-EDGE-001—003, AC-CONF-002/005, AC-TIME-001—005 |
| Concurrency/isolation | да | AC-CONC-001—010 |
| Persistence/replay/crash | да | AC-DATA-001—007, AC-REC-007/010/011 |
| Errors/retry/cancellation | да | AC-ERR-001—013, AC-REC-001—006/008/009/011 |
| Config/time | да | AC-CONF-001—006, AC-TIME-001—005 |
| Observability lifecycle | да | AC-OBS-001—009 |
| Security/trust/account isolation | да | AC-SEC-001—004, AC-CONC-008 |
| Performance/backpressure/resources | да | AC-NFR-001—007 |
| Consumers/docs | да | AC-COMP-001—010, AC-DOC-001—004 |

## Решения пользователя 2026-10-11 — r7

**DEC-41-011 ПРИНЯТО:** полноценное durable history recovery выделено в
[T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md); T-41 ограничена минимальным
runtime recovery ниже. T-82 не является условием завершения T-41.
**DEC-41-012 ПРИНЯТО простое решение:** единый account recovery epoch и пересоздание всех трёх
Order/Trade/Account handles при account recovery; новый Account apply ack обязателен.
Приняты решения постановки, не реализация и не runtime PASS. DEC-41-013 ПРИНЯТО пользователем
2026-10-11: рекомендованный raw-only intake позднего Trade с исходным provenance; последующий
актуальный resolver получает новый apply permit. Нормативная редакция — r16.

### AC-REC-012 — Граница ограниченного recovery

Проверить trade после construction reader, неизменное окно retry, overlap dedup, ответ на limit и исчезновение старых объектов за broker retention: сверка по AC-REC-015
отличает локально resolved историю от unresolved obligations; один retention gap не даёт incomplete. Проверить max_age = 86400 секунд: при 24ч − 1нс возраст допустим, при 24ч и больше — stale.
Успешный дубликат текущего поколения обновляет отсчёт без новой записи БД; дубликат старого
поколения и persisted reread его не обновляют. Проверить invalid/future time,
probe без refresh, coalescing timer/loss, budget/shutdown и прогресс другого account.
Durable restart coverage T-82 не включать в PASS T-41. Проверки используют clock/fake broker.

### AC-REC-013 — Общее account epoch

По отдельности оборвать Order, Trade, Account: каждый раз все три handles заменены один раз,
старые callbacks не меняют состояние и не запускают рекурсивную замену; open ждёт нового Account ack.
Trade incident во время pass P не закрывается результатом P: нужен актуальный pass Q нового epoch.
Проверить одновременные loss, повторный реальный loss в Q, тихий новый Account (open blocked),
неизменные auth/transport counters при локальном reconnect и price fencing при global auth refresh.

### AC-COMP-013 — Late raw fact без старых business effects

ДАНО frame N, задержанный до cutover N+1; КОГДА он приходит после fencing, ТО raw ledger сохраняет
точные поля/presence и исходный provenance, а business state/gates/freshness/readiness/broker calls
имеют нулевую дельту. Raw/diagnostic дельта допустима и проверяется отдельно от business effect oracle.
Проверить: N+1 catch-up того же trade дедуплицируется; late End N не завершает pass N+1; missing
provenance не заменяется текущим; mixed-account payload не записывается чужому account; один плохой
payload не уничтожает другие валидные. Актуальный resolver получает новый permit и соблюдает
external disposition; stale callback не запускает resolver inline. Raw error/unknown commit,
queue overflow, timeout/shutdown не превращаются в success; retry raw безопасен. Использовать fake
broker/clock и изолированную test DB; crash-safe robot apply T-79 этим PASS не заявляется.

### AC-REC-014 — Проверка cadence и бюджета

Fake clock/RNG подтверждают 30м и крайние jitter -60с/+60с, отсутствие tick backlog и parallel pass.
Один pass с joined callers и двумя sources имеет общий deadline 30с и атомарный лимит 15 attempts.
Проверить 15 успешных запросов с полным результатом; необходимость 16-го без его отправки;
retry/pages/shared-refresh wait, отмену в backoff и RPC, stale generation и unknown apply outcome.
При 30с новые вызовы/apply permits не выдаются; отсутствие полного результата не становится success.
Ни source, ни retry wrapper не сбрасывают budget. Config defaults совпадают с 30м/60с/30с/15.

### AC-OBS-010 — RPC/timing/error oracle

Fake transport и изолированный registry: unary success/error/deadline/cancel, retry из 3 attempts,
stream open error, first frame, normal EOF, Recv error, shutdown и конкурентные terminal paths.
Started/completed/errors имеют exact delta по попыткам; in-flight возвращается к нулю; каждый
terminal timing наблюдается ровно один раз. Открытый stream остаётся in-flight, его сообщения,
включая application duplicates, считаются отдельно и не расходуют RPC budget. RPC count не удваивается
между wrapper/interceptor; 16-й запрещённый вызов не попадает в started/errors. Отдельно проверить
код/причину expected cancellation, отсутствие секретов/high-cardinality labels, <=12 buckets.

### AC-OBS-011 — Budget dashboard и документация

На scripted pass success/rpc_budget/deadline/source_error/stale_generation проверить одну запись
pass metrics независимо от числа joined callers, точные duration/attempt count и ограниченные labels.
Dashboard queries разделяют unary/stream, remote errors/expected cancellations и отсутствие samples.
METRICS.md описывает единицы, счётчик attempts vs logical operations, scope budgets и terminal semantics.
Runtime проверки только fake transport/clock; никаких live broker или production DB тестов.

### AC-OBS-012 — Stream metrics: пути обработки и lifecycle

Fake stream/clock/registry проверяют raw ingress, applied, dedup, invalid account/payload, late old
frame, raw-only success/error, queue overflow и shutdown. Transport received учитывает кадр один раз;
успешная fan-out delivery не умножает ingress. Старый frame не меняет current evidence ages;
awaiting-first counters и возраст корректны до первого frame/ack, а после generation change возникают снова.
Два price handles одного scope: активный не скрывает молчащий в max age/awaiting. Slow consumer
поднимает queue age/wait/processing latency, не transport age исправного ingress.
Recoveries заканчиваются readiness ack, не созданием stream; coalesced triggers не умножают attempts.
В disposal in-flight/active/queue gauges не остаются зависшими, counter history не сбрасывается на
reconnect, closed scopes не текут. Label sets bounded, no secrets, <=12 buckets, collector без duplicate registration.

### AC-OBS-013 — Account dedup freshness и dashboard oracle

Дубликат текущего поколения увеличивает dedup, обновляет Account age без новой persisted записи.
Старый кадр/ошибка persist не обновляют age; frame ReceivedAt до длинной очереди не получает новое
время на ack. При 86400с freshness_valid=0; при новом generation awaiting_ack=1 до успешного ack.
Панели на scripted series различают silence, dedup-only, queue stall, stale frame и незавершённое
recovery, zero denominator/no samples; stream lifetime не смешивается с unary latency.
Ссылки METRICS.md/dashboard на metric names/labels проверяются; новые silence alerts не обходят
session/Account policy. Только fake transport/clock и isolated registry; live broker/DB не нужны.

### AC-REC-015 — Доступная выдача и потребление source verdict

Fake clock проверяет Trades interval [end−168ч,end], неизменный retry и пересчёт следующего pass;
GetOrders без дат. T-41 не удаляет локальные facts, отсутствующие в текущем broker ответе.
Fake domain source возвращает success/incomplete/error при тех же RPC results: T-41 уважает
именно source verdict/текущее поколение и ack, а не выводит completeness из количества строк.
Incomplete/error/stale не снимают recovery reason; успешный source снимает только свои причины
при выполнении остальных принятых gates. Ошибки бюджета не превращаются в source success.
Реальные domain-сценарии отсутствующих pending orders/targeted GetOrder переданы T-51 R2/R3;
их исправление не является AC реализации T-41. Raw handoff использует существующий T-53 port.

## История r12 — заменена уточнением r13 и REQ-REC-015; не текущая норма

Исправлено избыточное расширение T-41: raw intake/store/attribution, timeout DB-записей и Finish
при shutdown принадлежат T-53 (constraints, распределение владельцев и уточнения CON-002/006/011).
Отдельную raw-only очередь и её capacity/DB timeout/drain T-41 не проектирует и не требует как
самостоятельное открытое решение. T-41 передаёт исходный envelope/pass token в T-53, сохраняет
bounded transport handoff/shutdown и не запускает business apply старого поколения. Если интеграция
выявит недостающий API T-53, фиксируется конкретный контрактный gap у владельца, не второй intake.

Пользователь выбрал всю доступную брокерскую историю GetTrades, без искусственного lookback.
На каждом реальном pass upper bound фиксируется на старте; начало — самая ранняя доступная по
контракту брокера история. Поддерживаемое представление запроса «вся история» проверяется по API,
произвольная дата начала не подставляется. Повторное чтение дедуплицируется T-53; retry сохраняет bounds.
30с/15 RPC остаются жёстким общим бюджетом. Если API ограничивает выдачу/retention или все страницы
не получены в бюджете, coverage неполно: incomplete/degraded, не success на последней усечённой странице.
Доступная история не означает историю за пределами retention брокера. Durable cursor/progress,
продолжение между проходами/после restart и полноценное доказательство pagination boundary — T-82.
T-41 не обязана доставить полный механизм T-82: поставляет полный доступный запрос и честную оценку
его ограничений. Риск выбора: повторные большие чтения могут постоянно исчерпывать бюджет и держать
recovery incomplete до T-82; уменьшать глубину молча или открывать gate по недоказанному coverage нельзя.

Открытых числовых решений о raw intake/lookback у T-41 больше нет. Предстоят проверка API GetTrades
на выразимость полного запроса и усечение, проверка интеграционного контракта T-53 и независимый
SPEC-03 r12. Реализация/runtime tests этим уточнением не выполнялись.

## r13 — Конкретный Finam API и перекрёстная сверка, 2026-10-12

Основание: vendored FinamWeb tradeapi в основном checkout, accounts_service.pb.go TradesRequest/
TradesResponse и orders_service.pb.go OrdersRequest/OrdersResponse. GetOrders: account_id → orders;
дат, limit, cursor и pagination metadata нет. AccountsService.Trades (GetTrades в Ruvad39 wrapper):
account_id, limit, interval → trades; next_page/cursor/has_more/total нет. Wrapper всегда создаёт Interval;
структура proto сама не доказывает, что nil Interval/limit=0 означает всю доступную выдачу: точную
server semantics нужно подтвердить документацией, без предположения о «20 страницах».
Проверка go doc была недоступна, сигнатуры прочитаны из vendor основного checkout; live API не вызывался.

Принято уточнение пользователя: Finam в неопределённый момент убирает старые объекты, включая
вчерашние заявки. Catch-up читает всю доступную выдачу и перекрёстно проверяет с durable локальными
фактами; не требует восстановления календарного архива и не связывает success с датой retention.
Старые нормативные формулировки r12 о доказательстве полного временного coverage заменены этим правилом.

Перекрёстная сверка:
1. GetOrders account snapshot + AccountsService.Trades доступная выдача читаются в бюджете 30с/15 RPC;
   базовый проход — два source RPC без retries. Конкретные дополнительные запросы расходуют тот же бюджет;
   не вводить выдуманную пагинацию. Dates технического запроса, если API требует их, не evidence completeness.
2. Merge с локальными persisted orders/fills/raw facts по account и broker identity. Присутствующий
   broker object обновляет evidence по существующим монотонным правилам; dedup T-53 сохраняется.
3. Исчезновение локально terminal/resolved order или уже сохранённой сделки из API не удаляет их,
   не отменяет исполнения, не означает ошибку catch-up и не создаёт вечный degraded только из-за retention.
4. Для pending/active/ambiguous local order отсутствие в GetOrders не доказывает cancel/reject/fill.
   Сопоставить имеющиеся order/trade evidence; при необходимости доступен точечный GetOrder(account,id),
   но даже NotFound сам по себе не terminal proof. Не разрешать новые placement/retry по одному отсутствию.
5. Известный executed quantity сопоставляется с суммой сохранённых уникальных fills; unresolved missing
   fills/противоречивые evidence/неразрешённый attribution дают конкретный incomplete по контракту T-50/T-53.
   Совпадение known fills не доказывает отсутствие неизвестных external trades; raw evidence остаётся T-53.
6. Success означает успешную обработку доступной выдачи и выполнение существующих критериев сверки
   релевантного локального состояния. Это НЕ полнота всей когда-либо существовавшей истории брокера.
   Budget/read/apply errors остаются error/incomplete. Ровно limit строк — сигнал возможного ограничения,
   а не доказательство утраты истории; отсутствие cursor не выдумывает следующую страницу.
7. Account snapshot используется только в пределах существующего Account evidence/ack контракта;
   общая broker/local net reconciliation и external exposure policy остаются T-73, не переносятся в T-41.

Известный риск сохраняется: сделка, не сохранённая локально и уже удалённая из доступной broker выдачи,
не восстанавливается ни датой начала, ни cursor. T-82 также не может гарантировать её возврат; source
progress — история наблюдений, не доказательство полноты изменчивого брокерского архива.
T-41 сохраняет границу T-50/T-53; отдельный новый resolver или net engine не вводится.

## r16 — Перенос отсутствующих local orders в T-51

2026-10-12 пользователь перенёс domain-проверку отсутствующих в GetOrders локальных заявок в
[T-51, уточнение R2/R3](../backlog/t-51.%20reconciliation-protections/proposal.md).
T-51 сохраняет P1 и существующий порядок. Новое блокирующее ребро T-51 → T-41 не вводится.
В T-41 остаются вызов текущего source contract и корректное потребление его результатов с fencing.
T-41 не реализует targeted GetOrder/resolver и не обещает устранение существующего domain gap.
Прежние предложения r13…r15 о реализации этой проверки внутри T-41 заменены данным переносом.
