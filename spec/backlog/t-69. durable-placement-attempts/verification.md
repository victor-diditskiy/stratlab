# Историческая верификация объединённой спецификации t-58 (материал для t-69)

> Проверка ниже относится к прежней объединённой постановке t-58. В VER-005 decimal parsing и monotonic
> producer fill переданы в t-58; positive quantity gate и запрет retry неизменённого invalid request относятся
> к t-69. Остальные findings — исходный материал для новой проверки t-69. Сохранённый
> verdict BLOCKED не заменяет независимую верификацию разделённых спецификаций.

Статус: ЗАБЛОКИРОВАНО
Ревизия: 2
Основано на requirements revision: 1
Основано на acceptance criteria revision: 1
Основано на constraints revision: 1
Изменения ревизии: добавлены новые production-log findings VER-005/006; входная lineage не менялась
Независимость: новая reviewer-сессия; автором проверяемых ревизий requirements/AC/constraints не являлся
Открытых проблем: 1 BLOCKER, 5 MAJOR, 0 MINOR

## 1. Итог

- Решение: спецификация не готова к планированию. Формальная цепочка входов `1/1/1` и ID-трассировка
  согласованы, однако security identity model не определяет `environment`, а production logs выявили два
  дополнительных непокрытых контракта: positive placement quantity и lifecycle повторяющегося recovery incident.
- Главный риск: буквальное выполнение `REQ-SEC-003`/`AC-SEC-001`/`CON-SEC-001` либо блокирует любой
  placement из-за невозможности доказать environment, либо вынуждает planner самостоятельно выбрать
  security boundary и persisted identity.
- Возврат на этапы: по VER-001 пользователь выбрал single-environment модель с единственным контуром `prod`,
  но решение ещё не внесено в normative inputs, поэтому требуется `00 → 01 → 02`; VER-002 — `00/02` и
  владельцы t-41/t-63/t-65; VER-003 — `02`; VER-004—006 — `00 → 01 → 02`.
- Границы проверки: проверены документы, код и call-site inventory. Build, unit/integration/race/lint,
  test DB, миграции, live broker/API и реальные credentials не запускались. Проверялись HEAD `f7372ac`
  и релевантный dirty working tree, а также `logs/process.log` за 1–2 октября. Пользовательские изменения
  не объявляются committed baseline или завершённой реализацией; журнал активно дописывался во время анализа.

## 2. Входы и ревизионная цепочка

| Артефакт | Статус | Ревизия | Ожидаемая связь | Результат |
|---|---|---:|---|---|
| requirements.md | ГОТОВО К ФОРМИРОВАНИЮ AC | 1 | — | PASS |
| acceptance_criteria.md | ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | 1 | requirements rev 1 | PASS |
| constraints.md | ГОТОВО К ВЕРИФИКАЦИИ | 1 | requirements rev 1, AC rev 1 | PASS |

Проверены 55 активных `REQ-*`, 38 активных `AC-*`, 27 `CON-*` и 5 `ADR-*`. Неизвестных ссылок,
orphan AC/CON и пропущенных активных ID формальной матрицей не найдено. Verification revision 2 основана
на тех же normative revisions `1/1/1`; upstream после revision 1 не менялся. Наличие полной ID-матрицы
не закрывает смысловые VER-001—006.

## 3. Открытые findings

### VER-001 — Environment заявлен как security boundary, но identity model отсутствует

- Статус: OPEN
- Severity: BLOCKER
- Тип: REQUIREMENT_GAP
- Confidence: HIGH
- Затронуто: `REQ-SEC-003`, `AC-SEC-001`, `CON-SEC-001`, `CON-DATA-001`, `REQ-DATA-001..004`,
  `REQ-INV-004`.
- Где: `requirements.md:351-354`; `acceptance_criteria.md:515-526`; `constraints.md:153-166,
  326-333`; `proposal.md:130-142`; `internal/events/types.go:90-102`.
- Evidence: CONFIRMED — proposal и placement schema задают account/robot/run/position/request/intent,
  но не вводят environment identity, источник истины или правило сравнения. Текущий working-tree
  `ExecutionRequest` содержит `AccountID`, но не environment; в HEAD отсутствовал и `AccountID`.
  `CON-SEC-001` при этом требует validation account/environment до query/claim/RPC.
- Контрпример: valid account-scoped request поступает в Executor. Для environment нет request field,
  persisted field и trusted process value с нормативным происхождением. Проверка «невозможность доказать
  принадлежность блокирует RPC» обязана отказать; если implementation использует текущий config, нарушается
  прямой запрет config-based rebind из `REQ-SEC-003`/`AC-SEC-001`.
- Последствие: невозможно одновременно доказать `AC-SEC-001` и выполнить обычный placement. Выбор нового
  persisted измерения или официальной single-environment модели меняет security/product contract и не
  принадлежит planner.
- Требуемая коррекция: пользователь/владелец trust model выбирает одно из двух: (1) environment становится
  отдельной явной immutable identity, проходит request/store/evidence/query contracts и миграцию; либо
  (2) сервис нормативно single-environment, а недоказуемая environment-проверка удаляется из REQ/AC/CON.
  После выбора синхронизировать этапы 00, 01 и 02.
- Возврат: пользователь, затем `00 → 01 → 02`.
- Проверка закрытия: новая независимая verification видит один однозначный источник environment identity,
  полный end-to-end flow и deterministic foreign/missing-environment oracle либо согласованное удаление
  environment из всех трёх слоёв.

### VER-002 — Связанные задачи не зафиксированы на фактически готовом baseline

- Статус: OPEN
- Severity: MAJOR
- Тип: SCOPE_DEPENDENCY
- Confidence: HIGH
- Затронуто: `REQ-COMP-002..004`, `AC-COMP-002`, `CON-COMP-002`, delivery order.
- Где: `requirements.md:375-411`; `acceptance_criteria.md:487-498`; `constraints.md:21,308-314`;
  `spec/t-41. price-stream-staleness-closing/`; `spec/t-63. account-identity-scoping/`;
  `spec/t-65. close-order-stream-race/`.
- Evidence: CONFIRMED — t-58 фиксирует t-41 `2/2`, t-63 r3 и t-65 `1/1`. Фактические normative
  revisions: t-41 `2/2/2`, но stage-03 verification отсутствует; t-63 `3/3/5`, implementation status
  `IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION`, а final verification r1 имеет статус
  `ЗАБЛОКИРОВАНО`; t-65 уже `1/2/2`, verification r2 имеет `OPEN MAJOR` и статус
  `ТРЕБУЕТ ДОРАБОТКИ`. Следовательно, t-65 ссылка stale, а остальные dependency gates не завершены.
- Контрпример: planner компилирует t-58 по заявленной t-65 AC/CON revision 1, хотя current contract уже
  revision 2 и всё ещё не готов к планированию; либо принимает dirty t-63 code как final signature,
  несмотря на остановленную final verification. `AC-COMP-002` может формально пройти против выбранной
  planner версии, но не против итоговой upstream версии.
- Последствие: возможны повторная смена interfaces/transaction boundary, обход t-65 terminal ordering и
  ложное утверждение о выполнении compile-time prerequisite.
- Требуемая коррекция: на 00 зафиксировать точные потребляемые REQ/AC/CON/verification revisions и
  execution prerequisites; на 02 синхронизировать signatures/change surface. До implementation потребовать
  независимый stage 03 t-41, закрытый stage 03 t-65 и успешный final verification либо явно принятый
  совместимый baseline t-63.
- Возврат: `00/02`; владельцы t-41/t-63/t-65 закрывают собственные gates.
- Проверка закрытия: ссылки t-58 совпадают с текущими revisions, каждый prerequisite имеет допустимый
  итоговый статус, а `AC-COMP-002` называет те же exact signatures и delivery order.

### VER-003 — Change surface и interface handoff не покрывают всех consumers

- Статус: OPEN
- Severity: MAJOR
- Тип: ARCH_GAP
- Confidence: HIGH
- Затронуто: `CON-ARCH-001`, `CON-DATA-003/004`, `CON-OWN-001`, `CON-TEST-001`, `AC-DATA-004/005`,
  `AC-COMP-002`, `AC-ERR-004`.
- Где: `constraints.md:121-133,176-190,346-366,378-430`; `internal/events/types.go:90-122,151-160`;
  `internal/trading_robot/position/shared.go:269-287`; `internal/trading_robot/executor/executor.go:45-52,
  176-187`; call-site inventory ниже.
- Evidence: CONFIRMED — constraints меняет `ExecutionResult.FilledQuantity`,
  `OrderStateEvent.FilledQuantity` и `BrokerOrder.FilledQuantity` с `int64` на `decimal.Decimal`, добавляет
  client ID/attempt flow и меняет placer contract. Заявленный surface не включает найденные direct
  literals/fakes/implementers как минимум в `position/db_integration_test.go`, `trade_apply_e2e_test.go`,
  `book_reconciled_test.go`, `book_recovery_fallback_test.go`, `book_recovery_retry_test.go`,
  `helpers_test.go`, order-stream handler/provider tests, `bench/tradepath_bench_test.go` и
  `di/account_identity_integration_test.go`. Контракт передачи durable client ID из Executor в
  single-shot placer также не закреплён точной сигнатурой/DTO.
- Контрпример: planner меняет только перечисленные файлы и сигнатуру `PlaceOrderWithComment`; benchmark и
  integration fakes перестают реализовывать interface, а часть test literals сохраняет integer semantics.
  Альтернативно client ID остаётся только внутри comment, хотя `CON-DATA-003` требует отдельный API/query
  flow.
- Последствие: plan не является механической декомпозицией, compile/contract coverage неполон, а client-ID
  correlation может не дойти до broker DTO и resolver.
- Требуемая коррекция: на 02 зафиксировать точный Executor→placer handoff (параметр или request DTO), полный
  inventory implementers/mocks/consumers/direct literals и соответствующие production/test artifacts.
  Generated policy должна следовать фактическому source interface.
- Возврат: этап `02`.
- Проверка закрытия: повторный `rg`/compile inventory показывает каждый implementer и consumer в change
  surface либо обоснованном `NO-DELTA`; client ID проходит отдельным typed полем от persisted attempt до
  Finam request и read DTO.

### VER-004 — Safe explicit broker reject не имеет доказанного allowlist

- Статус: OPEN
- Severity: MAJOR
- Тип: SOURCE_GAP
- Confidence: HIGH
- Затронуто: `REQ-FUNC-003/004`, `REQ-INV-005`, `AC-HAPPY-002/003`, `CON-ERR-001`, `DEC-001`,
  `EXT-58-001/002`.
- Где: `proposal.md:100-121`; `requirements.md:125-133,157-165`; `acceptance_criteria.md:91-102`;
  `constraints.md:236-242`; `internal/trading_robot/executor/executor.go:190-201`;
  `internal/trading_robot/order_management/order_placer.go:86-101`.
- Evidence: CONFIRMED — документы разрешают `dispatching → rejected` по explicit broker reject и требуют
  allowlist classifier, но не называют Finam status/error codes, response shape, dispatch boundary или
  внешний источник, доказывающий отсутствие принятой заявки/fill. `EXT-58-001/002` относятся к client ID
  и terminal history, не к reject semantics. Current adapter возвращает raw error, а Executor любой error
  преобразует в `Success:false`.
- Контрпример: `PlaceOrder` возвращает broker error после server-side принятия либо reject/cancel status
  одновременно с identity/ранним fill. Без точной mapping таблицы один implementer классифицирует error
  как rejected, другой как unknown; AC-HAPPY-002 fake может моделировать выбранное поведение и не доказать
  реальный API contract.
- Последствие: ложный `rejected` разрешает новую attempt и повторный mutating RPC; консервативный implementer
  не сможет доказать обязательную happy-path ветку из AC без изменения спецификации.
- Требуемая коррекция: на 00 зарегистрировать versioned external evidence и точный safe-reject allowlist
  либо нормативно принять fail-safe baseline: после durable dispatch все неподтверждённые errors остаются
  unknown. Затем на 01 задать table fixtures/oracle, на 02 — typed classifier input и adapter mapping.
- Возврат: `00 → 01 → 02`.
- Проверка закрытия: evidence register содержит источник/версию/дату и exact mappings; AC проверяет каждый
  allowlisted и соседний ambiguous case, а constraints не оставляет raw-error policy planner.

### VER-005 — Нулевая quantity доходит до broker и без изменения повторяется

- Статус: OPEN (NEW в revision 2)
- Severity: MAJOR
- Тип: REQUIREMENT_GAP
- Confidence: HIGH
- Затронуто: `REQ-INV-003`, `REQ-FUNC-008`, `REQ-DATA-006`, `REQ-REC-004`, `REQ-ERR-001/003/005`,
  `AC-HAPPY-004`, `AC-DATA-005`, `AC-ERR-001/004`, `CON-ERR-*`, `CON-DATA-004`.
- Где: `logs/process.log:58259-58263,59577-59583,59701-59707`;
  `internal/trading_robot/position/book.go:465-478,691-737`;
  `internal/trading_robot/position/facade.go:295-349`.
- Evidence: CONFIRMED — для позиции `048575ef-...` trade пришёл до materialization и был ignored
  (`58259`), stream затем подтвердил position как open (`58261`), а placement materialized позднее
  (`58262-58263`). Для позиций `c0ed955a-...` и `048575ef-...` close сформирован с `size=0`; Finam вернул
  deterministic `InvalidArgument: Wrong quantity`, после чего неизменённый request был отправлен трижды
  (`59577-59583`, `59701-59707`). `remainingOfLocked` допускает `<=0`, `onCloseSignal` без positive guard
  переносит его в `ExecutionRequest.Size`, а facade повторяет любой `!Success && !Critical`.
- Контрпример: ранний fill подтверждает open до полного materialization; локальный fill breakdown возвращает
  `0`; initial close выполняет mutating RPC с quantity `0`; broker детерминированно отклоняет request, но
  facade дважды повторяет те же данные без нового evidence или перерасчёта.
- Последствие: позиция не закрывается, выполняются заведомо невалидные внешние вызовы, исчерпывается retry
  budget и робот останавливается как critical, хотя transport исправен. Сценарий воспроизвёлся для двух
  отдельных позиций, поэтому существующее правило zero только для нового close после reject/cancel недостаточно.
- Требуемая коррекция: на 00 распространить invariant `placement quantity > 0` на initial и повторный
  placement; zero/negative блокировать до RPC. На 01 задать table fixtures initial/retry с RPC=0 и запрет
  повтора deterministic invalid request без изменившегося validated evidence/recalculation. На 02 определить
  общий pre-dispatch validation seam и classifier, не повторяющий неизменённый invalid request.
- Возврат: `00 → 01 → 02`.
- Проверка закрытия: новая verification видит общий positive-quantity contract, deterministic initial/retry
  AC с отрицательным oracle RPC=0 и один owner validation/classification до claim/dispatch.

### VER-006 — Неизменный recovery incident создаёт неограниченный WARN storm

- Статус: OPEN (NEW в revision 2)
- Severity: MAJOR
- Тип: REQUIREMENT_GAP
- Confidence: HIGH
- Затронуто: `REQ-OBS-001..004`, `AC-OBS-001/002`, `CON-OBS-001/002`, observability lifecycle.
- Где: `logs/process.log:58319-58328,60791-60800`;
  `internal/trading_robot/position/book_recovery.go:519-536`.
- Evidence: CONFIRMED — неизменное состояние двух позиций пишет сообщение
  `position has active open order without effective close order; kept held` примерно каждые 30 секунд.
  На момент инспекции журнал содержал не менее 1817 таких WARN и продолжал дописываться.
  `restoreOpenActiveWarn` пишет WARN при каждом recovery tick без проверки изменения incident и rate limit.
- Контрпример: active open order и отсутствие effective close не меняются часами; каждый read-only recovery
  tick снова создаёт идентичный WARN, хотя state, severity и operator action не изменились.
- Последствие: safety-поведение остаётся консервативным — позиция held, — но неограниченный шум расходует
  storage, создаёт alert fatigue и скрывает новые critical события. Текущий `REQ-OBS-*` описывает lifecycle
  placement unknown, но не задаёт lifecycle этого recovery incident.
- Требуемая коррекция: на 00 определить incident lifecycle: первый вход или изменение — один WARN,
  неизменное продолжение — rate-limited summary либо metric с suppressed count/age, resolution — один INFO.
  На 01 задать deterministic fake-clock AC; на 02 назначить owner suppression state, bounds и lifecycle writer.
- Возврат: `00 → 01 → 02`.
- Проверка закрытия: fake-clock сценарий доказывает один WARN на вход/изменение, bounded diagnostics при
  неизменном состоянии, один resolution event и cleanup suppression state при завершении owner lifecycle.

## 4. История findings

| ID | Предыдущий статус | Текущий статус | Закрывающая ревизия/evidence | Примечание |
|---|---|---|---|---|
| VER-001—004 | OPEN | OPEN | normative inputs по-прежнему `1/1/1` | Findings revision 1 сохранены; закрывающей upstream revision нет. |
| VER-005 | — | OPEN (NEW) | `logs/process.log` за 1–2 октября | Новый production case revision 2. |
| VER-006 | — | OPEN (NEW) | `logs/process.log` за 2 октября | Новый production case revision 2. |

## 5. Трассировка

### 5.1. Source → requirements

| Source/EVD/DEC/ASM | REQ/scope/risk | Статус | Вывод |
|---|---|---|---|
| Proposal R1—R5, SCR-58-001/002/004/005/006 | outcome, one RPC, durable attempt, recovery, decimal | PASS | Основные baseline problems и target перенесены с различением TARGET/CONFIRMED. |
| SCR-58-003, ASM-001/002, EXT-58-001/002 | client ID, history, absence proof | PASS | Неизвестные broker guarantees оставлены fail-safe risk; automatic absence proof запрещён. |
| Account isolation / t-63 | `REQ-INV-004`, `REQ-COMP-002`, `REQ-SEC-001..003` | FAIL | Account перенесён; environment добавлен без source identity model — VER-001. |
| Explicit reject policy | `REQ-FUNC-003`, `REQ-INV-005` | FAIL | Требуемая allowlist semantics не имеет внешнего evidence — VER-004. |
| Production: early fill → zero close | `REQ-INV-003`, `REQ-FUNC-008`, `REQ-DATA-006`, `REQ-ERR-003` | FAIL | Общий positive-quantity invariant и retry policy отсутствуют — VER-005. |
| Production: repeated unchanged recovery incident | `REQ-OBS-001..004` | FAIL | Lifecycle/rate limit для recovery incident не определён — VER-006. |
| Deferred t-36/t-59/t-73/t-51/t-53/t-54 | scope/residual risk | PASS | Reservation, net reconciliation и compensating actions не присвоены t-58. |

### 5.2. Requirements → AC → constraints

| Requirement | Acceptance criteria | Constraints / NO-DELTA | Change surface | Статус |
|---|---|---|---|---|
| `REQ-INV-001/002/005`, `REQ-FUNC-001..008` | `AC-HAPPY-001..004`, `AC-EDGE-001/002`, `AC-ERR-001` | `CON-OWN-*`, `CON-ERR-*`, `CON-CONC-003` | executor/placer/resolver/position | FAIL: reject oracle/source и initial quantity guard, VER-004/005 |
| `REQ-STATE-*`, `REQ-DATA-001..006`, `REQ-REC-*` | `AC-STATE-*`, `AC-DATA-*`, `AC-REC-*` | `CON-DATA-*`, `CON-LIFE-001`, `CON-OBS-002` | migration/store/events/recovery | FAIL: early-fill path не гарантирует positive initial close, VER-005 |
| `REQ-CONC-*`, `REQ-ERR-001..006` | `AC-CONC-*`, `AC-ERR-*` | `CON-CONC-*`, `CON-ERR-*`, `CON-TEST-*` | executor/store/order apply | FAIL: unchanged deterministic invalid request повторяется, VER-005 |
| `REQ-CONF-*`, `REQ-OBS-*`, `REQ-NFR-*` | `AC-CONF-*`, `AC-OBS-*`, `AC-NFR-*` | `CON-CONF-001`, `CON-OBS-*`, `CON-PERF-001` | config/monitoring/resolver/recovery | FAIL: lifecycle unchanged recovery incident отсутствует, VER-006 |
| `REQ-COMP-001/005`, `REQ-DOC-*` | `AC-COMP-001/003`, `AC-DOC-*` | `CON-COMP-001/003`, `CON-DOC-001` | parsers/read model/docs | PASS |
| `REQ-COMP-002..004` | `AC-COMP-002`, `AC-CONC-004` | `CON-COMP-002` | DI/interfaces/upstream | FAIL: dependency revisions/gates, VER-002 |
| `REQ-SEC-001/002` | `AC-SEC-001/002` | `CON-SEC-001` | adapters/store/telemetry | PASS для account/malformed/secrets |
| `REQ-SEC-003` environment branch | `AC-SEC-001` | `CON-SEC-001` | request/schema/adapter/store отсутствуют | FAIL: VER-001 |
| Decimal/client-ID interface ripple | `AC-DATA-002/004/005`, `AC-COMP-002`, `AC-ERR-004` | `CON-ARCH-001`, `CON-DATA-003/004` | заявленный список неполон | FAIL: VER-003 |
| Positive quantity initial/retry | частично `AC-HAPPY-004`, `AC-DATA-005`, `AC-ERR-004` | частично `CON-DATA-004`, `CON-ERR-*` | book/facade/executor/placer | FAIL: initial guard и invalid-request retry oracle отсутствуют, VER-005 |
| Recovery incident lifecycle | `AC-OBS-001/002` не покрывают unchanged recovery WARN | `CON-OBS-001/002` не назначают suppression owner | recovery/logging/metrics | FAIL: VER-006 |

## 6. Проверка baseline и реализуемости

| Поток/предпосылка | Code evidence | Вид вывода | Результат |
|---|---|---|---|
| Request → Executor dedup → retry | HEAD `executor.go:132-157`; working tree `executor.go:135-170` | CONFIRMED | FAIL baseline: `PlaceRetry` обходит `seen`; target t-58 нужен и согласован. |
| Executor → mutating adapter → Finam | `executor.go:176-201`; `order_placer.go:86-101` | CONFIRMED | FAIL baseline: raw error становится failure, `RetryUnauthenticated` может replay mutating closure. |
| Decimal stream/query → events/recovery | `events/types.go:115-123,151-160`; `real_order_streaming.go:118-121`; `robot_process.go:715-720` | CONFIRMED | FAIL baseline: `int64`, silent parse failure и `IntPart`; target/AC существуют. |
| Evidence store → materialized order | `order_store.go:115-136` | CONFIRMED | FAIL baseline: identity evidence может стать monotonic, но insert использует исходный меньший fill; target покрыт. |
| Empty recovery snapshot → opening state | `book_recovery.go:644-658,709-718` | CONFIRMED | FAIL baseline: отсутствие order переводит opening в failed; attempt-aware target покрыт. |
| Early fill → materialization → close quantity | `logs/process.log:58259-58263,59577-59583,59701-59707`; `book.go:465-478,691-737`; `facade.go:295-349` | CONFIRMED | FAIL target completeness: initial quantity `0` достигает broker и неизменно повторяется — VER-005. |
| Unchanged active-open recovery incident → WARN | `logs/process.log:58319-58328,60791-60800`; `book_recovery.go:519-536` | CONFIRMED | FAIL target completeness: WARN создаётся на каждом tick без state-change/rate limit — VER-006. |
| Account/environment validation | `events/types.go:90-102`; `order_placer.go:69-78`; `CON-SEC-001` | CONFIRMED | FAIL target completeness: account есть в dirty WIP, environment source отсутствует — VER-001. |
| Typed state/CAS/resolver/lock lifecycle | ADR-001/002/005, `CON-DATA-002`, `CON-CONC-*`, `CON-LIFE-001` | TARGET | PASS: owner, transaction, lock/I/O и lifecycle заданы без требования готового кода. |
| AC test seams | fake broker/store, barriers, injectable clock, `internal/testdb.URL(t)` | TARGET | FAIL completeness: отсутствуют quantity initial/retry и recovery incident lifecycle scenarios — VER-005/006; также исключения VER-001/004. |

## 7. Аудит change surface

| Путь/группа | Заявленное изменение | Найденные consumers/ripple | Результат |
|---|---|---|---|
| migration/store/identity | attempts, audit, CAS, client ID, monotonic fill | новые store files и существующие identity/order stores | PASS |
| executor/placer/interface | typed outcome, single-shot call, client ID | executor, source interface, generated mock перечислены; точный client-ID handoff не задан | FAIL: VER-003 |
| event/position DTO decimal | `ExecutionResult`, `OrderStateEvent`, `BrokerOrder` | production paths перечислены | PASS для production inventory |
| direct tests/fakes/literals | interface и decimal ripple | db/e2e/reconciled/recovery/helper, stream handler/provider, bench и DI integration tests | FAIL: отсутствуют в §17, VER-003 |
| resolver/config/DI/lifecycle | process-wide bounded resolver | create/start/stop/config/test artifacts перечислены | PASS |
| metrics/logs/health | gauge/counters/age/degrade/re-arm | `metrics.go/test`, book/DI paths | FAIL для recovery incident lifecycle — VER-006; остальной placement-unknown surface покрыт |
| pre-RPC quantity validation/retry classifier | positive quantity для любого placement; deterministic invalid без blind retry | общий validation seam и classifier не заданы | FAIL: VER-005 |
| recovery incident logging | entry/change/continuation/resolution lifecycle | suppression owner/state, rate limit и cleanup не заданы | FAIL: VER-006 |
| docs/runbook/evidence | execution/order/position docs, runbook, evidence register | exact paths перечислены | PASS |
| generated/vendor | один mock; vendored proto запрещён | source interface имеет дополнительные external fakes | FAIL не из-за vendor, а из-за неполного consumer inventory — VER-003 |
| rollout/dependencies | t-63 schema → t-58 schema/runtime; forward-fix | upstream readiness/revisions не совпадают | FAIL: VER-002 |

## 8. Профиль полноты

| Аспект | Requirements | AC | Constraints | Итог |
|---|---|---|---|---|
| State/lifecycle | durable state/gate | transition/crash oracles | CAS, owners, resolver lifecycle | PASS |
| Boundaries/time | decimal, empty, length, timeout; нет общего quantity>0 | нет initial/retry zero/negative fixtures | strict parser, finite config/clock; нет pre-RPC quantity seam | FAIL: VER-005 |
| Concurrency/isolation | one RPC, monotonic evidence | barriers/permutations/takeover | DB claim, lock order, one writer | PASS |
| Persistence/replay/crash | pre-dispatch journal/evidence | controlled crash/store fixtures | atomic audit/CAS/forward-fix | PASS |
| Errors/retry/cancellation | unknown/reject/suppression; invalid quantity неполно | нет запрета unchanged InvalidArgument retry | single-shot/read retry; classifier неполон | FAIL: VER-004/005 |
| Config/compatibility | finite bounds/legacy | boundary and legacy fixtures | typed defaults/parser/rollout | FAIL: upstream revisions, VER-002 |
| Observability lifecycle | outcome/age/degrade; recovery incident не описан | нет entry/change/suppress/resolve oracle | нет suppression owner/rate limit/cleanup | FAIL: VER-006 |
| Security/trust/account isolation | account/environment/secrets | foreign/malformed/RPC=0 | account/environment validation | FAIL: environment model, VER-001 |
| Performance/backpressure/resources | bounded isolation | cap/exhaustion/cancel fixtures | worker/page/query bounds and cleanup | PASS |
| Consumers/rollout/docs | typed consumers/runbook | contract/static/component | change surface/delivery order | FAIL: VER-002/003 |

## 9. Проверки и evidence

| Проверка | INSPECTED/EXECUTED | Результат | Ограничение |
|---|---|---|---|
| requirements/AC/constraints statuses, revisions и ID links | INSPECTED | PASS lineage; 55 REQ / 38 AC / 27 CON / 5 ADR | Семантические findings перечислены отдельно. |
| Proposal/review/external assumptions и deferred scope | INSPECTED | FAIL по environment/reject evidence | Внешний Finam contract не вызывался. |
| HEAD `f7372ac` и релевантный dirty working tree | INSPECTED | FAIL readiness по VER-001..006 | Dirty user work не считается завершённой upstream implementation. |
| Critical code flows, interfaces, implementers и consumers | INSPECTED | FAIL по VER-003; baseline defects подтверждены | Static inspection, не compile proof. |
| Upstream t-41/t-63/t-65 revisions/statuses | INSPECTED | FAIL | t-41 stage 03 отсутствует; t-63 final blocked; t-65 open MAJOR. |
| `logs/process.log` за 1–2 октября | INSPECTED | FAIL: VER-005/006 | Журнал активно дописывался; count WARN — нижняя граница на момент inspection. |

EXECUTED-проверок нет: build/unit/integration/race/lint, test DB, миграции и live broker/API не
запускались. Stage 03 не требует runtime PASS; checkout содержит смешанный dirty WIP, а production/live
effects запрещены.

## 10. Downstream impact

- Plan: отсутствует; формировать этап 04 нельзя до закрытия VER-001—006 и новой независимой verification.
- Реализация: t-58 не проверялась и не начиналась в рамках этого этапа; релевантный dirty WIP принадлежит
  пользователю/смежным задачам и не считается t-58 implementation.
- Требуемый следующий шаг: в authoring-сессии `00 → 01 → 02` нормативно внести уже выбранную
  single-environment `prod` модель и контракты VER-004—006; параллельно закрыть dependency gates и обновить
  полный change surface. После новых revisions — повторить этап 03 в новой независимой сессии. Этап 04 не запускать.
