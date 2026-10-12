# Верификация спецификации: Принадлежность счёту и изоляция процессов (t-63)

verification_id: SPEC-001
Статус: ГОТОВО К ПЛАНИРОВАНИЮ
Ревизия: 9
Дата: 2026-10-04
Входы: requirements r3 / acceptance criteria r3 / constraints r10; fixes-and-updates.md r35, §§42–43, T63-PROCESS-SCOPE-R34 / FIX-019.
Проверяющий контекст: независимый; reviewer не создавал и не менял проверяемые REQ/AC/CON.
Область: новое delta-review CON r9→r10 и затронутых связей, статическая сверка полного active coverage/inventory. Неизменённая нормативная часть использует evidence r8 §§4–6 ниже; прежний verdict не переносится на FIX-019.
Открытых findings спецификации: нет.

## Итог

**ГОТОВО К ПЛАНИРОВАНИЮ.** Обязательный чистый `ValidateAccount` у account-bound placer позволяет
проверять process scope до persisted guards, dedup и RPC. Единственный владелец account, неизменность
binding, typed refusal и обязательность метода исключают второй источник account и optional bypass.
Изменение реализуемо в заявленной области без нового продуктового решения, SQL-схемы или retry owner.

Это готовность постановки, не приёмка реализации: существующий дефект AC-SEC-005 ещё открыт,
FIX-019 не реализован. FVER r4, task-9.4 и предыдущие результаты execution данным отчётом не закрываются.
Runtime tests/build/race/DB/migrations/live/generation — **NOT_RUN**. Проверка использует чтение кода,
сравнение документов и статические скрипты; компилируемость будущей дельты должна быть доказана в execution.

## Проверенные пути и границы

| Путь / источник | Вывод независимого D |
|---|---|
| `executor/executor.go:139–174`, Place/PlaceRetry | Сейчас process guard отсутствует до seen. CON-SEC-002 r10 требует его первым в обоих entrypoints; parent/legacy refusal остаются до dedup. Только Place занимает ключ, PlaceRetry сохраняет прежнюю отдельную семантику. |
| `order_management/order_placer.go:29–82` | Bound account задаётся конструктором; публичного setter нет. Чистую проверку можно выделить без клиента/сети, повторно использовать в прямом PlaceOrderWithComment. Empty/invalid → ErrInvalidScope, nonempty foreign → ErrOwnerMismatch; корректность bound account также проверяется, wildcard исключён. |
| `executor/executor.go:175–244` | Поздняя ошибка placer сейчас теряет typed cause в ExecutionResult.Reason. Ранний отказ должен вернуть error до этого пути. После настоящего RPC прежний result/Critical и seen сохраняются; произвольный cleanup ключа запрещён. |
| `position/facade.go:243–272, 300–389` | Wrapped typed errors распознаются до close retry и выхода в AsyncBus; pending снимается, error поглощается локально, failure transition отсутствует. Post-RPC Critical идёт отдельным путём. Production facade уже имеет нужный механизм; требуется реальный process-refusal test, а не только fake executor error. |
| `store/order_store.go:55–76`, `order_identity_store.go:135` | Существующие scoped parent и legacy checks остаются после pure process check; lookup/SQL ошибки не превращаются в успех и не снимают запреты. Изменять store для FIX-019 не требуется. |
| DI builder → public OrderPlacer → narrow executor.orderPlacer | `robot_process.go:79,348` передаёт тот же placer; второй account в Executor не нужен. Account конфигурации/книги остаётся источником expected account команды, а фактический transport account — у placer. |
| Standalone strategy / recordingOrderPlacer | Широкий интерфейс обновляется атомарно; существующий PlaceOrder не требует нового поля. Validator и comment-path обязаны отказывать при unbound account, без новых credentials/client/env. |

### Доказуемость и отрицательные сценарии

- REQ-FUNC-009 / AC-SEC-005 и AC-HAPPY-003 покрывают process/request/robot/position mismatch,
  open/close и допустимый контроль. REQ-ERR-003 требует scope до no-op; CON r10 явно распространяет
  проверку на уже успешный RequestID. Отказ не занимает новый ключ, исправленная допустимая команда
  того же ID допускается; пара конкурентных допустимых Place по одному ID делает один RPC.
- `TestT63R11ExecutorScope/AC_SEC_005` уже создаёт реальные A/B parents/run и достигает process branch
  с настоящим nil-client placer. Его нынешнее ожидание неуспешного ExecutionResult отражает baseline;
  при реализации оно должно стать typed error + nil result, сохраняя 0 effects и same-ID positive oracle.
  Замена test fixture выполняется между завершёнными вызовами; production mutable setter не нужен.
- Pure guard можно тестировать с `NewOrderPlacer(nil, account)`. Spy store/RPC/metrics отдельно доказывают
  порядок и нулевые эффекты; барьер внутри fake RPC доказывает concurrent duplicate без production hook.
  Parent/legacy проверки читают БД: «0 effects» не означает запрет этих разрешённых чтений.
- `TestFacade_IdentityRefusalIsLocal` подтверждает наличие seam для worker/fatal/pending; существующего
  synthetic refusal недостаточно для closure FIX-019. Требуется process-bound отказ через настоящий
  Executor, open и close, independent valid control, отсутствие retry/apply/failure-transition/fatal.
- Broker/infrastructure controls сохраняют текущую retry policy; новый precheck не добавляет retry.
  Неопределённый исход и post-RPC persist/cancellation нельзя переклассифицировать в pre-RPC refusal.
  Повтор обычного Place по занятому ID не создаёт второй RPC; PlaceRetry не становится новым resolver.
- AC-ERR-009 относится к order post-RPC Critical; AC-ERR-010/011/012 относятся к trade retry/cancel
  и остаются регрессионными проверками. AC-CONC-003/004 — stop/register и list/count snapshot,
  а не доказательство RequestID concurrency, несмотря на сокращённую ссылку journal §42.3.
  Для последнего самостоятельный oracle уже явно задан CON r10 в разделе «FIX-019 — обязательная validation»;
  уточнение назначения ссылок на E не требует нормативной правки или нового AC.

## Покрытие, интерфейсы и change surface

STATIC PASS: 75 активных REQ / 97 AC / 35 CON. Каждый активный REQ имеет ссылку из активного AC;
неизвестных REQ в полях «Требования» нет. REQ/AC побайтно совпадают с pre-r34 snapshot и входами r8.
Сравнение CON r9→r10 ограничено заголовком/lineage, CON-SEC-002, §17 и новыми closure checks FIX-019.
Остальные нормативные ограничения неизменны; findings VER-001…007 остаются RESOLVED по r8 §4.
DEC-008/009 и FVER-001 ACCEPTED_RISK не пересматриваются.

Inventory: 143 unique существующих paths, 54 modify / 1 generate / 88 readonly. В FIX-019 входят
14 modify + 1 generate; все пути существуют, пять promotions соответствуют прежнему inventory.
Поиск PlaceOrderWithComment и NewExecutor в internal/cmd сверяет все реализации и промежуточные interfaces:

| Группа | Обязательная совместная адаптация |
|---|---|
| Production | public OrderPlacer, concrete orderPlacer, executor.orderPlacer |
| Executor / DI | fakePlacer, assemblyPlacer, task65OrderPlacer, t63OrderPlacer |
| Position | dbPlacer, e2ePlacer (включая callers в db_integration_test), t63R11EOnlyPlacer |
| Bench | executorOrderPlacer, stubPlacer, sleepPlacer; задержка остаётся только в fake RPC |
| Offline / generated | recordingOrderPlacer, MockOrderPlacer и recorder |

Новых обязательных write paths не найдено. Compile closure включает DI/position/bench и обе стороны
filtered_trend_v1 (strategy и cmd tests), хотя standalone strategy не вызывает ValidateAccount.
Source, команда и единственный output mockgen определены CON §17; установленный mockgen найден.
Генерация не запускалась; совместимость результата и отсутствие других outputs проверяются в execution.

Новый guard не берёт mutex, не создаёт горутин/таймеров/ресурсов и не вводит I/O: существующие
transaction/lock/lifecycle boundaries не меняются. Refusal не добавляет метрики высокой cardinality.
Положительные controls сохраняют decimal size, comment, OrderRef и canonical replay FIX-018.
Границы t-58 (placement-unknown), t-65 (status arbitration), миграций и live торговли не расширены.
DB tests только через testdb.URL(t) и disposable *_test; guard и ограничения CON-TEST-001/002 прочитаны.

## Evidence и следующий шаг

Baseline и результаты статических скриптов — в status, раздел «Независимый этап D — SPEC-001».
HEAD: `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb`; reviewer не присваивает чужой WIP.

| Проверенный вход | SHA-256 |
|---|---|
| REQ r3 | `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca` |
| AC r3 | `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08` |
| CON r10 | `4f249ffd9d5db6342902d364c703a9e4d20db41f74a7fd7cdcd1979ea3553f80` |
| Предыдущий VER r8, входы 3/3/9 | `de21bf3276f5cc91f41659887421a747aec01d2a954743282ed74fc36d4b46fc` |

Следующий шаг — E: актуализировать plan r13 с ссылкой на SPEC-001 и связным follow-up FIX-019
до resume task-9.4. Зависимость от завершения BLOCKED phase-9 недопустима; completed 9.1–9.3/10.1,
CP10, FIX-018 и partial tests сохраняются. Новые проверки не заменяют оставшиеся 9.4–9.7 и финальный 06.
Пользователь поручил в этом запросе этап D; E/implementation здесь не выполнялись.
Старые требования handoff §43 об отдельных approval E и независимом 06 заменены текущими
правилами task_flow §§3–4 и 07: correction approval не запрашивается повторно, 06 выполняет исполнитель.

## История предыдущих проверок

Предыдущая r8: ГОТОВО К ПЛАНИРОВАНИЮ на 3/3/9, открытых findings нет. Legacy-отчёт не имел
verification_id; SPEC-001 — первый ID по актуальному формату, а не первая проверка задачи.
Полный прежний отчёт и вложенная история сохранены ниже без изменения текста. Его runtime
описания относятся к прежнему baseline и не являются актуальной приёмкой текущего кода.

---

# Верификация спецификации: Принадлежность счёту и изоляция процессов (t-63)

Статус: ГОТОВО К ПЛАНИРОВАНИЮ
Ревизия: 8
Основано на requirements revision: 3
Основано на acceptance criteria revision: 3
Основано на constraints revision: 9
Дата: 2026-10-04
Correction input: fixes-and-updates.md r27, §§34–35, T63-C-RESET-R26, этап D.
Изменения ревизии: независимая повторная проверка входов 3/3/9; проверены полный active inventory, invalidation token, writers gate, recalc refusal, test seams и downstream impact.
Независимость: соблюдена; текущая reviewer-сессия не создавала и не изменяла проверяемые requirements/AC/constraints.
Открытых проблем: 0 BLOCKER, 0 MAJOR, 0 MINOR.

## 1. Итог и границы проверки

**ГОТОВО К ПЛАНИРОВАНИЮ.** Одобренная дельта T63-C-RESET-R26 задаёт механизм, который допускает
декомпозицию без нового выбора поведения или архитектуры: полный отсортированный active inventory
и per-symbol token снимаются под segMu, SQL выполняется вне book.mu/segMu, переход gate проверяет
оба значения под segMu. Каждый explicit reset/refusal атомарно заменяет token и пишет false, включая
повторный reset уже закрытого gate. Успех проверки, начатой после reset, разрешён прежним контрактом.
Возврат на этапы 00/01/02 не требуется.

Главный остающийся риск — обход completeness через иной writer gate или derived recalc effects при
реализации. CON r9 перечисляет эти пути и обязательные отрицательные/положительные проверки.
Это TARGET для task-9.3, а не утверждение, что существующая реализация уже обеспечивает гарантию.
Transport epoch/readiness redesign, новые DB state, lifecycle resources и продуктовые правила не добавлены.

Baseline — текущий working tree при HEAD `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb`.
Dirty/untracked изменения не объявляются принятыми, развёрнутыми или принадлежащими reviewer.
Исторические EVD и результаты прежних проверок сохранены как история, а не как runtime evidence этой сессии.
Runtime tests/build/race, DB, migrations, broker RPC и generation: **NOT_RUN**; для документарного D
достаточно inspection и статических сверок. Отчёт не закрывает FVER и не снимает execution blocker.

## 2. Входы и ревизионная цепочка

| Артефакт | Ревизия / статус | Связь и результат |
|---|---|---|
| requirements.md | 3 / ГОТОВО К ФОРМИРОВАНИЮ AC | PASS; нормативный behavior сохранён |
| acceptance_criteria.md | 3 / ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | PASS; requirements r3 |
| constraints.md | 9 / ГОТОВО К ВЕРИФИКАЦИИ | PASS; requirements/AC 3/3; пакет C одобрен в journal §35 |
| verification.md до проверки | 7 / входы 3/3/8 | STALE после CON r9; целиком сохранён ниже |
| fixes-and-updates.md | 27 | §§34–35: A/B NO_CHANGE, C APPROVED; независимый D является следующим этапом |
| plan.yaml | 11 / based_on 3/3/8/7 | STALE; актуализируется на E, не в D |
| status.md | BLOCKED; phase-9/task-9.3 BLOCKED | История сохраняется; 9.1/9.2 COMPLETE, 9.4–9.7 NOT_STARTED |
| final-verification.md | 4 / ТРЕБУЕТ ДОРАБОТКИ | 7 OPEN MAJOR: FVER-003/004/005/006/008/014/015; этим D не закрываются |

CONFIRMED / EXECUTED: diff constraints r8→r9 проверен по сохранённому snapshot: изменение заголовка/
lineage, уточнения CON-CONC-003 и CON-ERR-003, appendix с 13 paths и обязательными сценариями.
REQ/AC сохранены побайтно. Исторические подписи прежних ревизий внутри документов не заменяют
актуальные заголовки и одобренный correction package.

| Вход | SHA-256 |
|---|---|
| requirements.md | `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca` |
| acceptance_criteria.md | `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08` |
| constraints.md | `3b85b5fdaef29d80bfbfd02c3ef2271f7079b062120c1707fae951ec99f0a7d1` |
| fixes-and-updates.md | `583059b388e30997bdd10fb884a1a62907401f756a1c274ad73c764783660961` |
| verification.md r7, архив | `ed465559e37a7f5bf38b03c4459f880864c8dfd8247324ec27dd5a3b280a1a40` |

## 3. Открытые findings

Нет. Новых VER не заведено. Известные незавершённые изменения кода относятся к execution/FVER,
а stale downstream plan требует этапа E и не является stale входом requirements/AC/constraints для D.

## 4. История findings

| ID | Предыдущий статус | Текущий статус | Проверенное основание сохранения closure |
|---|---|---|---|
| VER-001 | RESOLVED | RESOLVED | DEC-009, REQ/AC r3, CON-DATA-013: unknown raw не получает угаданный тип |
| VER-002 | RESOLVED | RESOLVED | CON-DATA-013: одинаковые H1/H2 inputs дают одинаковый refusal |
| VER-003 | RESOLVED | RESOLVED | FIX-012/014: persisted fixtures, разрешённый modify path и guarded adapter сохраняются |
| VER-004 | RESOLVED | RESOLVED | CON-CONC-002/003: lookup под key locks, без нового retry owner/budget |
| VER-005 | RESOLVED | RESOLVED | Closure r7: явный key → candidate lookup → parent/row locks → identity/CAS порядок сохранён |
| VER-006 | RESOLVED | RESOLVED | Closure r7: 50 modify / 93 read-only; r9 appendix — subset существующего inventory |
| VER-007 | RESOLVED | RESOLVED | Closure r7: узкое исключение guarded adapter r8 сохраняет запрет unguarded raw bypass |

Первоначальные контрпримеры, severity и история решений сохранены дословно в архиве r7 ниже.
DEC-008/ASM-001, DEC-009/RISK-008 и FVER-001 ACCEPTED_RISK не пересматриваются этим проходом.

## 5. Трассировка и доказуемость

### 5.1. Source → requirements

PASS / INSPECTED: proposal/review и сохранённые source/decision mappings остаются согласованы с REQ r3.
Account-scoped identity, persisted ownership, unknown-history refusal и изоляция independent robot/symbol
сохранены. Новый source — journal §§34–35 — уточняет реализацию существующих completeness/reset гарантий;
не вводит новый product requirement. Исторический preimplementation baseline отделён от текущего working tree.
Механика token не приписывает broker API дополнительные гарантии и не снимает принятые residual risks.

### 5.2. REQ → AC → CON/change surface

PASS / EXECUTED (статическая сверка): **75 активных REQ, 97 AC, 35 CON**. Все REQ покрыты;
все активные AC имеют REQ, уровень и ДАНО/КОГДА/ТОГДА с положительным/запрещённым эффектом.
Individual AC mappings совпадают с полной матрицей CON §19; ссылки CON валидны.
Tombstones REQ-DATA-010, REQ-REC-002/003/006, AC-REC-001, AC-EDGE-004,
CON-DATA-011/012, ADR-008/009 исключены из active coverage, история сохранена.
Полные неизменённые матрицы доступны в CON §19 и архиве; критическая дельта показана отдельно:

| Контракт | Owner / constraints | Проверяемый oracle и seam | Вердикт |
|---|---|---|---|
| REQ-REC-008, AC-REC-008: unknown active inventory не подтверждается чужим успехом | book/segment; CON-ERR-003, CON-CONC-003 | Active unknown A + late closed C того же symbol: gate A остаётся false, source/aggregate snapshots не меняются; независимый B работает | PASS / TARGET, offline persisted fixture |
| AC-ERR-014: отказ до финансовых/quality/health effects | recalcPosition; CON-ERR-003 | CheckLegacyPosition до derived reads/writes; spies и before/after persisted metrics, errors.Is; positive control сохраняет расчёт | PASS / TARGET |
| AC-ERR-015: отказ до open/close RPC | executor Place/PlaceRetry; CON-ERR-003 | Scoped validation + CheckLegacyPosition; exact zero placer calls на refusal, valid independent control | PASS / INSPECTED seam, TARGET runtime |
| REQ-NFR-001, AC-NFR-001; изоляция и lock boundaries | CON-CONC-003 | CheckLegacyPosition блокируется channel barrier без book.mu/segMu; reset завершается до release; иной robot/symbol не блокируется | PASS / TARGET |
| Reset/refusal во время completeness, initial false/true | CON-CONC-003, CON-ERR-003 r9 | Snapshot → entered → ResetGate/ResetAllGates/facade refusal → reset complete → release: stale callback не открывает gate; следующий reconcile проходит | PASS / TARGET |
| Изменение active inventory и несколько IDs одного symbol | Те же CON, полный sorted set | Замена ID без reset отвергает stale result; каждый active ID проверяется, unknown среди нескольких запрещает success | PASS / TARGET |

INSPECTED: существующий TestT63R11CompletenessBaseline содержит три воспроизводителя для terminal C,
reset-during-check и recalc refusal. Их наличие подтверждает seams, не runtime PASS. Результаты прежнего
execution из status не переобозначаются как EXECUTED текущего D. Дополнительные сценарии r9 должны войти
в E validation: reset-all, facade refusal, initial true/false, смена/multiple IDs, refs-only, independent
scope и последующий успешный reconcile. Channel barriers задают interleaving; -race лишь дополняет oracle.

### 5.3. Потоки и реализуемость против кода

| Поток / точное место | CONFIRMED baseline (INSPECTED) | TARGET и вывод |
|---|---|---|
| position/order_apply.go: ReconcileFromOrders, ReconcileSymbol, markAllReconciled, markReconciledIfComplete | Проверки completeness существуют, SQL вне memory locks; single-ID snapshot/unguarded commit недостаточны для r9 | Полный inventory + token commit реализуется в существующем segment owner |
| position/book.go: activePositionsForCompleteness, markReconciled, markAllReconciled, resetReconciled | Snapshot сейчас map symbol→один ID; прямые writers true/false | Все writers входят в change surface; не нужен новый goroutine или DB owner |
| position/order_apply.go: applyOrderState, defer markReconciled | Успешный terminal/no-op C может подтвердить symbol | Общий completeness path проверяет active inventory, а не только ID завершённого события |
| position/facade.go: onStrategySignal, legacy refusal defer | Прямая запись false под segMu; rejected/log и err=nil предотвращают AsyncBus fatal | Общая invalidation включает token; facade.go/facade_test.go явно добавляются в task-9.3 |
| position/trade_apply.go: applyTradeOutcome → recalcPosition | Typed attribution и persisted outcome; recalc после GetPosition читает trades и обновляет metrics/quality/health без completeness guard | Guard до derived effects; refusal сохраняет причину и не меняет финансовые формулы |
| position/trade_recovery.go: recovery loop | Identity refusal не становится infra retry; independent events продолжаются, refusal возвращается | Existing policy сохраняется; refusal assertions должны охватить caller effects |
| store/order_identity_store.go: CheckLegacyPosition | Account-scoped source rows плюс open/close canonical refs и unresolved_legacy | Source-only и refs-only unknown доступны для deterministic persisted fixtures |
| executor/executor.go: Place, PlaceRetry → placer | Scoped parent validation и CheckLegacyPosition предшествуют RPC | Existing seam позволяет отдельно доказать open/close zero-RPC и valid control |

INFERRED: только сравнения IDs недостаточно при reset того же inventory; только token недостаточно
при изменении inventory без reset. Совместная проверка под segMu закрывает оба порядка при неизменном
unknown marker. Непустая структура token исключает зависимость от равенства указателей на zero-size
objects. Snapshot/check/recheck не вводит segMu→posMu или SQL под segMu, сохраняет имеющийся lock order.
Гарантия ограничена completeness; transport snapshot freshness и общий status arbitration не обещаются.

## 6. Change surface, зависимости и сквозные профили

PASS / EXECUTED: 143 конкретных существующих пути — 50 modify / 93 read-only, missing=0.
13 paths appendix r9 входят в прежние 50 modify. Новых schema/config/public interfaces, generated
артефактов и внешних компонентов для этой дельты нет. Это не разрешает молча расширить task-9.3:
E должен включить facade paths, responsibilities и обязательные validation до возобновления execution.

| Направление / профиль | Результат и основание |
|---|---|
| Границы документов, source, REQ/AC/CON | PASS / INSPECTED + статическая coverage: behavior r3 сохранён, r9 задаёт механизм |
| State/lifecycle, terminal/empty/null | PASS / INSPECTED: late C не подтверждает A; пустой active inventory сохраняет прежнюю семантику; token живёт с segment |
| Numeric/time boundaries | PASS / INSPECTED: refusal до derived effects; формулы и точность не меняются; новый time source отсутствует |
| Concurrency/order/isolation | PASS / INSPECTED: IDs и token, атомарная invalidation, SQL вне memory locks, deterministic barriers |
| Persistence/identity/replay/crash | PASS / INSPECTED: прежние typed/scoped store и transaction contracts сохранены; token неперсистентный; restart не устраняет unknown |
| Error/retry/escalation/recovery | PASS / INSPECTED: typed legacy refusal без transient retry/global fatal; новый retry budget не вводится |
| Config/defaults/compatibility | PASS / INSPECTED: прежний guarded adapter сохраняется; конфигурационная дельта отсутствует |
| Observability | PASS / INSPECTED: guard до quality/health; rejected/log policy сохраняется, новая cardinality не вводится |
| Security/account/environment | PASS / INSPECTED: scoped checker, independent controls; offline tests, только testdb.URL(t) и *_test для integration |
| Performance/resources | PASS / INSPECTED: проверка ограничена active inventory; map/token принадлежат segment; новых timers/channels/goroutines в production нет |
| Consumers/rollout/docs | PASS / INSPECTED: inventory сохраняет consumers/mocks; docs/robot/position-book.md включён; schema rollout прежний |

Deferred ownership из CON §18 не поглощается: t-53 — raw inbox/late attribution; t-58 — placement-unknown
и полная decimal repair; t-73 — net reconciliation; t-50 — freshness; t-41/t-48 — transport generation;
t-65 — status arbitration/terminal cleanup. Дельта не требует их реализации для текущих AC и не добавляет
обратной зависимости. Нет новой операции во внешнем сервисе или новых полномочий на production DB/live.

Skill impact: применён spec-code-review и релевантные проектные core/domain инструкции. Обновление
skills на D не выполняется по ownership этапа; после реализации следует предусмотренный workflow
обновления знаний. Изменение position-book.md уже предусмотрено change surface, не объявляется выполненным.

## 7. Evidence и downstream handoff

- EXECUTED / PASS: статические REQ/AC/CON mappings и inventory counts, сравнение r8→r9,
  сохранение baseline SHA-256 для 162 exact paths перед записью отчёта.
- INSPECTED / PASS: критические production writers/callers, error/recovery paths и deterministic test seams;
  аналитический PASS относится к готовности спецификации.
- NOT_RUN: runtime/build/race/DB/migrations/live/generation; нового validation evidence реализации нет.
- Предыдущий verification r7 вместе со всей вложенной историей сохранён побайтно в архиве ниже.

Следующий шаг — **E / актуализация плана** на входах 3/3/9/8. Plan r11 на 3/3/8/7 устарел;
следует сохранить выполненные 9.1/9.2 и completed checkpoints, дополнить task-9.3 facade paths и
обязательными r9 validation, согласовать остаток phase-9 и предъявить актуальный план на approval.
Предыдущее approval C не является approval ещё не предъявленной редакции плана.
Status остаётся BLOCKED до предусмотренного correction flow; D не меняет его задним числом.

Согласно 03-verification.md §10 после записи READY этап D останавливается. E/04 не запускается
без явного подтверждения пользователя и предусмотренной процессом сессии. Независимая приёмка
реализации 06 остаётся обязательной после завершения corrections.

<details>
<summary>Архив r7 и вложенная история r1–r6, дословно</summary>

# Верификация спецификации: Принадлежность счёту и изоляция процессов (t-63)

Статус: ГОТОВО К ПЛАНИРОВАНИЮ
Ревизия: 7
Основано на requirements revision: 3
Основано на acceptance criteria revision: 3
Основано на constraints revision: 8
Дата: 2026-10-03
Изменения ревизии: редакционное закрытие VER-005/006/007 по поручению пользователя «миноры исправь сразу и продолжай»; нормативный verdict независимой r6 переиспользован по 07 §5.1/§9.8.
Открытых проблем: 0 BLOCKER, 0 MAJOR, 0 MINOR.

## Результат редакционного прохода

| Finding | Статус | Проверенный closure oracle |
|---|---|---|
| VER-005 | RESOLVED | CON-CONC-003 явно задаёт key locks → candidate lookup → parent/row locks → identity/CAS; порядок из r7 не изменён. |
| VER-006 | RESOLVED | §17 содержит 50 modify / 93 read-only; строка robot_infra_store_test.go перенесена в modify без изменения path/action/responsibility. Текущие сводки отражают r8, исторические уточнения сохранены. |
| VER-007 | RESOLVED | Уточнение CON-ARCH-002 r7 явно подчинено узкому исключению FIX-014/r8; unguarded raw bypass запрещён. |

VER-001…004 сохраняют статусы RESOLVED из r6. Все findings и исходные evidence сохранены дословно в архиве ниже.

## Evidence и границы reuse

PASS: отсортированные 143 полные строки inventory до/после побайтно равны: 50 modify и 93 read-only.
PASS: requirements/AC, plan/status и checkpoints не изменены этим редакционным проходом.
PASS: diff constraints ограничен тремя указанными closure и текущими сводками; новые policy, retry,
permissions и validation oracles не добавлены. CON revision 8 сохранена с явной причиной по 07 §9.8.

Это не новая независимая проверка нормативных изменений: автор исправлений проверил только editorial diff.
Независимый нормативный verdict r6 на 3/3/8 сохраняется; повторный D не нужен, поскольку контракт и
change surface не менялись. Runtime/build/DB/migrations/live/generation: NOT_RUN; закрытие FVER не заявляется.

Текущий SHA-256 constraints: `3368b7d2901ebdda2ae1079c868203697e6a5627d7ab2d64d22a6f6fded88aee`.
Источник исходного snapshot и полного review — архив r6 ниже. Plan r2 остаётся stale до E;
status task-6.3 остаётся BLOCKED. Пользователь разрешил перейти к подготовке E, а не одобрил ещё не показанный plan delta.

<details>
<summary>Архив r6 и вложенная история r1–r5, дословно</summary>

# Верификация спецификации: Принадлежность счёту и изоляция процессов (t-63)

Статус: ГОТОВО К ПЛАНИРОВАНИЮ
Ревизия: 6
Основано на requirements revision: 3
Основано на acceptance criteria revision: 3
Основано на constraints revision: 8
Correction input: fixes-and-updates.md revision 12, FIX-014, этап D
Дата: 2026-10-03
Изменения ревизии: независимая проверка входов 3/3/8 после одобрения FIX-014; проверены guarded adapter, callers, persisted fixtures, границы FVER-005/006 и downstream lineage. Добавлен VER-007 OPEN MINOR; прежние статусы VER-001…006 сохранены.
Независимость: соблюдена — новая reviewer-сессия не создавала и не изменяла проверяемые requirements/AC/constraints.
Открытых проблем: 0 BLOCKER, 0 MAJOR, 3 MINOR.

## 1. Итог и границы вывода

**ГОТОВО К ПЛАНИРОВАНИЮ.** Одобренный FIX-014 задаёт реализуемый переход совместимости:
прежний строковый вход означает только настоящий OrderId; adapter разрешает сохранённый scoped
OrderRef и делегирует типизированный переход в той же транзакции. Создание aliases, запись raw ID
в обход typed transition и использование ExecId вместо OrderId запрещены. Поэтому совместимость
сигнатур не ослабляет REQ-DATA-016, owner validation и отказ unknown legacy.

Проверены нормативные сценарии и их реализуемые границы, выполнена статическая сверка coverage:
75 активных REQ, 97 AC, 35 CON; 143 существующих пути, из них 50 modify и 93 read-only.
Новых необходимых paths для самого adapter не выявлено. Планировщик должен согласовать порядок
незавершённых tasks с разрешённым переходом, сохранив историю завершённых задач.

VER-005/006 остаются редакционными MINOR. VER-007 отмечает оставшийся запрет raw overload из r7:
его буквальное чтение вне контекста r8 мешает пониманию, но одобренный FIX-014, новая основная норма
CON-ARCH-002, CON-TEST-002 и точные responsibilities §17 однозначно задают узкое исключение.
Новый выбор архитектуры или продукта для планирования не требуется.

Baseline: working tree при HEAD `f7372ac837105dd6ec095d23d6e2670d5012870a`.
Dirty/untracked файлы содержат пользовательские изменения и прежнюю реализацию. Их наличие не доказывает
deployment, приёмку или происхождение каждого hunk. FVER-001 ACCEPTED_RISK сохраняется.
Реализация остаётся незавершённой: FVER-005/006 и остальные OPEN FVER не закрываются этим отчётом.
Тесты, сборка, миграции, БД, broker RPC и generation в этой сессии **NOT_RUN**.
PASS ниже означает inspection готовности спецификации либо явно описанную статическую проверку.

## 2. Входы и lineage

| Артефакт | Ревизия / статус | Проверка |
|---|---|---|
| requirements.md | 3 / ГОТОВО К ФОРМИРОВАНИЮ AC | PASS; нормативные behavior/policy, включая DEC-008/009 |
| acceptance_criteria.md | 3 / ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | PASS; based_on requirements 3 |
| constraints.md | 8 / ГОТОВО К ВЕРИФИКАЦИИ | PASS; based_on requirements/AC 3/3; FIX-014 принят |
| fixes-and-updates.md | 12 / AWAITING_VERIFICATION | PASS; §12 содержит одобренный A/B/C и handoff D; FIX-014 APPROVED, не PLANNED |
| verification.md до прохода | 5 / inputs 3/3/7 | STALE после CON r8; сохранена целиком в архиве ниже |
| plan.yaml | 2 / based_on 3/3/7/5 | STALE; заголовок READY сам по себе не разрешает execution |
| status.md | BLOCKED; phase-6/task-6.3 BLOCKED | История исполнения; tasks 6.1/6.2 COMPLETE не переисполняются и не переписываются |
| final-verification.md | 2 / ТРЕБУЕТ ДОРАБОТКИ | Источник FVER; новая приёмка реализации не выполнялась |

CONFIRMED: requirements/AC побайтно совпадают со входами r5 по SHA-256. Изменение CON является
нормативным разрешением совместимости, а не незаявленной правкой behavior. Ссылка CON на journal r11
описывает provenance решения; r12 фиксирует тот же approved package и handoff, не отменяет approval.
Исторические подписи r6 внутри CON и r1 во вводной части не переопределяют текущие заголовки/решения.

| Вход | SHA-256 |
|---|---|
| requirements.md | `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca` |
| acceptance_criteria.md | `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08` |
| constraints.md | `c51ab9f8852c81fe33bf0f4402ca4ce48191f9b6a92ec262059a31f9189a60ba` |
| fixes-and-updates.md | `4e46f7f21c4d02913790b50de6407b244a5e145d2d64b066938180715457782a` |
| verification.md r5, архивируемый файл | `5609795e49d2921cc174d56c20c8143ddf48bd6febb274ee566f8bdfe379c4bd` |

## 3. Открытые findings

### VER-005 — Неявное обозначение locks в старой фразе alias-only path

- Статус: OPEN. Severity: MINOR. Тип: ARCH_GAP. Confidence: HIGH.
- Затронуто: FIX-013; REQ-CONC-003/004/006, REQ-DATA-011/012/015; AC-CONC-005…008,
  AC-DATA-012; CON-CONC-002/003.
- Где: CON-CONC-003, фраза «Alias-only path после read разрешает parents, затем захватывает locks».
- Evidence — CONFIRMED: полный контракт требует сначала sorted typed key locks, затем candidate
  lookup, parent locks и повторную row read/CAS. Уточнение r7 запрещает pre-lock write decision,
  вложенные новые keys/нижний parent tier и новый retry при changed candidates; r8 этого не меняет.
- Контрпример: изолированное чтение слова locks как advisory создаёт ложный обратный порядок.
  Такой порядок запрещён соседними обязательными нормами, поэтому второго допустимого механизма нет.
- Последствие: редакционная неоднозначность локальной фразы; не новая policy/архитектурная развилка.
- Коррекция: уточнить parent/row locks после key locks либо сослаться на полный порядок r7.
- Возврат: необязательная редакционная правка C/02 через 07, владелец CON-CONC-003.
- Closure: локальная формулировка явно совпадает с key → lookup → parents → rows/CAS.
- Почему MINOR: порядок, owner, WithTx и отсутствие нового retry уже заданы; coverage и paths неизменны.

### VER-006 — Устаревшие группировка и сводки change surface

- Статус: OPEN. Severity: MINOR. Тип: ARCH_GAP. Confidence: HIGH.
- Затронуто: FIX-012; REQ-DATA-016, REQ-REC-007/009; AC-DATA-015, AC-REC-007,
  AC-COMP-004, AC-SEC-004; CON-ARCH-002/TEST-002 и §17/20/итог CON.
- Где: §17 говорит о 49 modify; `internal/store/robot_infra_store_test.go` с action «изменить»
  находится под общим заголовком regression без изменения; итоговые подписи ещё относятся к r6.
- Evidence — CONFIRMED: точная строка, FIX-012 и CON-TEST-002 разрешают изменение persisted fixtures.
  Повторный inventory даёт 50 modify / 93 read-only / 143 existing / 0 missing.
- Контрпример: blanket prose ошибочно воспринимается как запрет конкретного, явно разрешённого path.
- Последствие: затруднение чтения artifact gate; недостающего разрешения/path нет.
- Коррекция: синхронизировать группировку/counts/текущие сводки без расширения surface.
- Возврат: необязательная редакционная правка C/02 через 07, владелец change surface.
- Closure: точный path/action, заголовок группы и counts согласованы.
- Почему MINOR: конкретное разрешение и fixture oracle присутствуют; новый scope не требуется.

### VER-007 — Остаток безусловного запрета raw adapter из r7

- Статус: OPEN. Severity: MINOR. Тип: ARCH_GAP. Confidence: HIGH.
- Затронуто: FIX-014; REQ-DATA-016, REQ-CONC-002, REQ-ERR-003; AC-DATA-015,
  AC-EDGE-007, AC-SEC-004; CON-ARCH-002/TEST-002, §17.
- Где: CON-ARCH-002:337–342, «Уточнение correction revision 7 (FIX-012)»:
  все callers обязаны передавать OrderRef, «Raw compatibility overload не вводится».
  Основная норма r8:293–305, CON-TEST-002:1271–1276 и §17 уже разрешают guarded adapter.
- Evidence — CONFIRMED: journal r12 §12 фиксирует одобрение именно этого исключения; r8 требует
  persisted scoped lookup, ту же transaction, typed delegation и отказ до effects. Responsibilities
  position_store.go/shared.go и opening/closing tests прямо включают FIX-014.
- Контрпример: чтение прежнего r7 абзаца отдельно приводит к требованию немедленно перевести все
  string callers и повторному task-6.3 blocker, хотя одобрен source-compatible переход.
- Последствие: локальная редакционная несогласованность описания transition, не разрешение raw bypass.
- Коррекция: явно пометить прежний blanket запрет как заменённый узким исключением FIX-014;
  запрет unguarded overload сохранить. Не менять approved adapter policy или переносить owners.
- Возврат: необязательное редакционное уточнение C/02 через 07, владелец CON-ARCH-002.
- Closure: старый абзац отсылает к исключению r8, не запрещая его повторно.
- Почему MINOR: решение уже принято и записано в основном контракте, test contract и точных artifacts;
  planner не выбирает между raw bypass и typed guard. Отказ от guards не является допустимым прочтением.

## 4. История findings и сохранённые риски

| ID | Статус r6 | Основание |
|---|---|---|
| VER-001 | RESOLVED | DEC-009, REQ/AC r3, CON-DATA-013; unknown raw сохраняется без угаданного типа |
| VER-002 | RESOLVED | CON-DATA-013 явно требует одинакового refusal для одинаковых H1/H2 inputs |
| VER-003 | RESOLVED | FIX-012 path остаётся modify; persisted positive/negative fixtures обязательны; FIX-014 не разрешает обход |
| VER-004 | RESOLVED | CON-CONC-002/003 сохраняют lookup под key locks и отсутствие нового retry owner/budget |
| VER-005 | OPEN MINOR | Прежнее независимое понижение r5 сохранено; локальная фраза не исправлена |
| VER-006 | OPEN MINOR | Точные permissions присутствуют, группировка/counts остались прежними |
| VER-007 | OPEN MINOR | Новый редакционный остаток после принятого FIX-014 |

Полный предыдущий файл, включая r1–r5 history и исходные контрпримеры, сохранён дословно ниже.
Закрытие VER относится к постановке, не к FVER или runtime tests.
DEC-008/ASM-001 не переоткрываются; API-документации не приписываются гарантии, принятые от пользователя.
DEC-009/RISK-008 сохраняют операторский контроль внешнего обязательства при unknown history.
FVER-001 ACCEPTED_RISK, FVER-002 RESOLVED и OPEN FVER-003…013 не переобозначаются этим D.

## 5. Трассировка и тестовые границы

Source → REQ: R1/Review 1,9,14 → pair identity/config/history; R2/Review 6,10 → persisted owners;
R3/Review 3,7,8,15 → snapshot/bootstrap/restart; R4/Review 11,12 → count/snapshot/WithTx;
R5/Review 4/V2.3,9 → attribution/provenance; R6/Review 2,13 → maintenance/metrics;
R7/V2.1,2,7/V3.1,2 → D3/early evidence/replay. DEC-008 уточняет typed namespaces и 1:1;
DEC-009 явно ограничивает раннее обещание полной legacy recovery. FIX-014 уточняет средство
совместимости существующих callers, не добавляет нового behavior или права на запись.

EXECUTED: Python-проверка активных заголовков, `Требования:` каждого AC и §19 CON подтвердила
75 REQ / 97 AC / 35 CON, отсутствие неизвестных ссылок и непокрытых требований, равенство
REQ→AC связей со связями в CON. Каждый активный AC содержит уровень, preconditions/trigger/outcome
и запрещённый эффект. Counts и структура не заменяют семантическое чтение сценариев.

Tombstones исключены: REQ-DATA-010, REQ-REC-002/003/006; AC-REC-001, AC-EDGE-004;
CON-DATA-011/012, ADR-008/009. Номера не переиспользованы.

Матрицы REQ→AC→CON и индивидуальных AC сохранены в архивном r5 §5.2/5.3. Их активные ID/связи
повторно сверены с текущими входами; они не являются evidence исполнения. Дополнение r6 ниже
уточняет затронутые FIX-014 сценарии, не заменяя их более слабым adapter-only тестом.

| Сценарий / связи | Обязательный oracle и реализуемый seam | Inspection |
|---|---|---|
| AC-DATA-015: E-only success | Typed OrderRef проходит executor/result/position/restart; O остаётся неизвестным, E не пишется в O; store opening/closing + component fixtures | PASS; raw adapter не обслуживает E-only success |
| AC-EDGE-007: O одной заявки равен E другой | Adapter ищет только kind=order; E-only вход нельзя выдавать за O. Отдельный typed E lookup находит другую identity | PASS; существующие typed колонки/UNIQUE и lookup seam |
| AC-SEC-004: прямой position transition | Persisted account/robot/position проверяются до status no-op; foreign ref не меняет position/refs/audit; собственный persisted ref — positive control | PASS; position_store.go и разрешённые real DB tests |
| AC-DATA-009: link/owner | Обе стороны связи проверены атомарно; identity другой позиции того же account не разрешена | PASS; scope guard не сводится к AccountID из DTO |
| AC-ERR-014: unknown raw, ноль/один typed candidate | Refusal до разрешения ссылки и записи; alias/identity не создаётся, retry не обходит отказ | PASS; CON-DATA-013/ERR-003 обязательны также для adapter |
| AC-REC-007: доказанный legacy E → O/E → restart | Одна canonical identity и entry/exit классификация; raw historical ref не служит новым typed alias | PASS; KnownOrder/UUID consumers остаются обязательными |
| AC-REC-002: payloadless evidence → crash → placement | Durable UUID сохраняется, нет fabricated quantity/status; поздний payload не создаёт второй факт | PASS; adapter не заменяет read-model/recovery correction |
| AC-REC-008: unknown A и независимая B | A сохраняет aggregates и закрытый gate, B восстанавливается; snapshot/restart не открывают A | PASS; реальная book/facade/store граница, FVER-006 остаётся OPEN |
| AC-ERR-015: прямой executor | Legacy/owner refusal до open/close RPC, включая PlaceRetry; positive control независимой позиции | PASS; fake placer и persisted-scope seam |
| AC-ERR-009: уже выполненный RPC | Critical → остановка своего worker, один Place; отсутствие локальной записи не доказывает отсутствие внешнего эффекта | PASS; adapter failure после RPC не становится безопасным pre-RPC reject |
| AC-DATA-012: принятая transaction | Adapter и typed transition не создают промежуточный commit; independent reader после rollback видит исходные refs/audit | PASS; getDB/inTx/WithTx позволяют общий transaction scope |
| AC-COMP-004: decimal/revert | Canonical классификация, max fill без усечения; RevertClosing очищает оба текущих close refs, audit history неизменна | PASS; прежняя обязанность FVER-005 не снимается |

Остальные AC сохраняют конкретные oracles: регистрация/status/snapshot на независимых DB-сессиях;
source errors через ReadDir seam; immutable snapshot и cleanup в production bootstrap boundary;
конкурентные alias/trade/delete writers через barriers; diagnostics/metrics через реальные writers;
D1/D3/restore на disposable *_test fixtures. Для отрицательных сценариев обязательны работающие
positive controls, независимое чтение после transaction и проверка запрещённых effects.
Без запуска соответствующего сценария наличие имени теста не является PASS.

## 6. Checkout, механизм и change surface

| Поток / evidence в working tree | CONFIRMED / TARGET / вывод |
|---|---|
| `position/shared.go`: positionStore/scopedPositionStore/boundPositionStore | CONFIRMED: string signatures и scoped forwarding существуют; TARGET: обязательный typed contract и отдельный guarded adapter, без optional assertion bypass |
| `position/book.go`: onOpenSignal, applyOpenResult/applyCloseResult | CONFIRMED: pre-RPC MarkOpening с пустой строкой и optional ref paths; TARGET: сохранить разрешённый draft→opening без ref, остальные effects через validated ref |
| `position/order_apply.go`: MarkOpen/ClosePosition; `book_recovery.go`: restore calls | CONFIRMED: raw callers находятся в task-6.4 paths; TARGET: разрешённая совместимость позволяет отдельно выполнить store/interface unit, последующая canonical migration остаётся обязательной |
| `store/position_store.go`: transition, MarkClosingRef, SetOpenOrderRef/SetCloseOrderRef, inTx/getDB | CONFIRMED: transaction reuse уже есть, generic no-op предшествует apply; TARGET: persisted guard до no-op и atomic refs/audit, общая transaction adapter→typed transition |
| `store/order_identity_store.go`: LookupOrderIdentity, CheckLegacyIdentity/Position | CONFIRMED: typed columns и read-only lookup существуют; TARGET: полный owner/unknown/ref guard, без RecordEvidence из adapter |
| `book_recovery.go`: mergeLocalOrdersByPositionID; `trade_apply.go`: sumOrderSize | CONFIRMED: payload/raw consumers ещё есть; TARGET: canonical KnownOrder и error propagation. FIX-014 не объявляет FVER-005 исправленным |
| `order_apply.go`: ReconcileFromOrders/markAllReconciled; legacy guards | CONFIRMED: success gate path существует; TARGET: per-position completeness и запрет обхода, FVER-006 остаётся OPEN |
| `robot_config_set.go`, `di/robot_process.go`, `cmd/trading_robot/main.go` | CONFIRMED: loader/seed/start/cleanup boundaries существуют; TARGET: ReadDir, diagnostics snapshot, общий injectable builder/bootstrap по FIX-010/011 |

INFERRED: adapter реализуем в разрешённых position_store.go/shared.go с уже существующими
transaction/typed lookup primitives. Он не требует нового resolver, generated RPC mock или import
store→position. Проверка identity с неизменными owners и недопустимостью замены aliases совместима
с parent→identity row order; transition не вызывает evidence writer и не берёт новые advisory keys
после parent locks. DB/RPC под book/segment mutex не разрешены.

EXECUTED: inventory §17 — 143 existing, 50 modify, 93 read-only, missing=0.
Для FIX-014 явно разрешены position_store.go, shared.go, position_store_opening_test.go и
position_store_closing_test.go; robot_infra_store_test.go уже разрешён FIX-012. Helpers, DB binding
и benchmark fakes входят в тот же общий correction surface. Три consumer-файла book.go,
book_recovery.go, order_apply.go остаются ответственностью последующей canonical consumer unit.
Это достаточный механизм совместимого перехода, а не разрешение автоматически расширить task-6.3.
Точный artifact/dependency/validation delta должен быть показан и одобрен в E.

Rollout остаётся единым maintenance окном D1→D3→conservation→новый runtime, без old/new writers.
Две невыпущенные SQL разрешены к correction по записанному решению пользователя; reviewer не
проверял deployment подключением к БД. Необходимости нового deployment/repair path из FIX-014 нет.
Границы t-53 raw inbox, t-58 placement/decimal, t-59/t-36 admission, t-61 missing config и t-65
status ordering сохраняются; adapter не устраняет их риски и не вводит обратной зависимости.

## 7. Обязательные направления и профили

| Направление | Результат / основание |
|---|---|
| Границы документов | PASS: REQ behavior и AC oracles неизменны; CON определяет конкретный compatibility mechanism |
| Source → REQ | PASS: решения D1–D4/DEC-008/009 и ограничения legacy сохранены |
| REQ → AC | PASS: 75/97, неизвестных/непокрытых ссылок нет |
| Проверяемость AC | PASS: наблюдаемые effects, positive controls, реальные DB guards, barriers и offline seams; §5 |
| REQ/AC → CON | PASS: 35 активных CON, coverage совпадает; FIX-014 не ослабляет typed/unknown guarantees |
| Реализуемость | PASS: transaction, lookup, adapters и callers имеют существующие владельцы/paths; §6 |
| Change surface / rollout / dependencies | PASS: 143 existing; совместимый transition определён; plan r2 требует revision |
| Сквозные профили | PASS по нормативной готовности; runtime NOT_RUN |

Профили state/lifecycle, empty/null/numeric boundaries, concurrency/isolation, persistence/replay/crash,
error/retry/cancellation, config, observability lifecycle, security, resources и consumers/rollout
покрыты REQ/AC/CON и проверены на согласованность с FIX-014. В частности, raw adapter не открывает
нового writer/aggregate owner, не снимает gate, не добавляет очередь, retry budget или metric labels.
Новые timezone policy, числовой SLA, capacities, auth/rotation и математические формулы — N/A:
таких изменений в принятом scope нет. Сохранение decimal precision и существующих budgets обязательно.

## 8. Evidence и handoff

| Проверка | Вид | Результат / предел |
|---|---|---|
| Заголовки 3/3/8, journal r12, history/status | INSPECTED | PASS входов D; план 2 stale, execution BLOCKED |
| FIX-014, typed/raw caller flow, persisted ownership/no-op/unknown | INSPECTED | PASS реализуемости; VER-007 MINOR; исправность runtime не утверждается |
| FVER-005/006 и прежние VER | INSPECTED | Требуемые corrections сохранены; FVER не закрыты |
| Active IDs, AC→REQ, REQ→AC→CON | EXECUTED, Python | PASS: 75/97/35, unknown/uncovered=0, связи совпадают |
| §17 path/action inventory | EXECUTED, Python | PASS: 143/50/93, missing=0; VER-006 редакционный |
| SHA-256 входов, сохранение архива, output whitespace | EXECUTED | Контроль неизменности входов и дословного r5 выполняется при записи |
| Unit/integration/build/migrations/DB/broker/generation | NOT_RUN | Документарный этап D; не выдаётся за validation реализации |

Применён [spec-code-review](../../../.agents/skills/spec-code-review/SKILL.md), core code-style/skeleton/testing
и соответствующие domain contracts store/position/executor/supervisor/order-management/metrics/Finam.
Исправления skills и runtime-документов на D — N/A по ownership: reviewer меняет только verification.md;
последующая реализация обязана синхронизировать docs в approved artifacts и выполнить knowledge update.

Следующий шаг — **E: revisioned correction plan через 07/04**, после approval этого результата D.
Нужно учесть FIX-014 в незавершённых units, сохранить completed tasks 6.1/6.2, прежние checkpoints,
определить атомарную адаптацию interfaces/fakes и реальные adapter/typed oracles. Plan r2 автоматически
не разблокирован. Status/journal/checkpoints, REQ/AC/CON, код, tests и migrations в этой сессии не меняются.
После одобрения конкретного E implementation требует отдельной команды; FVER проверяет новый независимый 06.

Остановка на D обязательна по `.claude/promts/03-verification.md` §10:
«При ГОТОВО К ПЛАНИРОВАНИЮ также остановись. Не запускай 04-task-list.md без явного подтверждения пользователя».

---

<details>
<summary>Архив r1–r5: предыдущий файл целиком, не текущий verdict</summary>

Архив сохранён дословно; прежние статусы относятся к прежним входам. Текущий результат — r6 выше.


# Верификация спецификации: Принадлежность счёту и изоляция процессов (t-63)

Статус: ГОТОВО К ПЛАНИРОВАНИЮ
Ревизия: 5
Основано на requirements revision: 3
Основано на acceptance criteria revision: 3
Основано на constraints revision: 7
Correction input: fixes-and-updates.md revision 9, этап D
Дата: 2026-10-02
Изменения ревизии: независимый полный проход 3/3/7; подтверждено закрытие VER-003/004; VER-005 OPEN понижен с MAJOR до MINOR после проверки полного lock contract; VER-006 OPEN MINOR сохранён.
Независимость: соблюдена — отдельная reviewer-сессия, не участвовавшая в создании или нормативной правке проверяемых REQ/AC/CON. Предварительный r4 не является независимым D.
Открытых проблем: 0 BLOCKER, 0 MAJOR, 2 MINOR.

## 1. Итог

Независимый результат D — **ГОТОВО К ПЛАНИРОВАНИЮ**. Lineage 3/3/7 актуальна; 75 активных REQ,
97 AC и 35 CON согласованы. CON r7 уже определяет источник candidates, порядок locks и отсутствие
нового retry; нового архитектурного выбора для planner нет. VER-005/006 сохраняются как локальные
редакционные замечания. Их отсутствие влияния на semantics, coverage, architecture и plan доказано в §3.
Обязательного возврата на 00/01/02 нет; редакционные уточнения относятся к владельцу 02.

Главный остаточный риск — RISK-008/DEC-009: unknown legacy сохраняется без guessed aliases,
автоматические open/close затронутой позиции запрещены; оператор контролирует внешнее обязательство.
Это принятый предел recovery, не обещание repair. DEC-008 о broker IDs не переоткрывается.

Проверен текущий working tree при HEAD `f7372ac837105dd6ec095d23d6e2670d5012870a`.
Dirty/untracked изменения содержат реализацию t-63 и пользовательскую работу; это не доказательство
production deployment, принятой реализации или происхождения каждого hunk. Исторические EVD описывают
pre-implementation baseline. Недостающая correction в коде является TARGET для будущего исполнения,
а не новым VER лишь потому, что целевого поведения пока нет. FVER-003…013 остаются OPEN.

Проверка статическая, тесты/build/миграции/БД/live broker/generation не запускались. PASS означает
готовность спецификации по inspection либо выполненную статическую проверку, не runtime PASS.
Correction planning, реализация и изменение журнала в этой сессии не выполнялись.

## 2. Входы и ревизионная цепочка

| Артефакт | Статус | Ревизия | Ожидаемая связь | Результат |
|---|---|---:|---|---|
| requirements.md | ГОТОВО К ФОРМИРОВАНИЮ AC | 3 | A APPROVED / NO_CHANGE | PASS |
| acceptance_criteria.md | ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | 3 | requirements 3; B APPROVED / NO_CHANGE | PASS |
| constraints.md | ГОТОВО К ВЕРИФИКАЦИИ | 7 | requirements 3 / AC 3; C APPROVED FIX-012/013 | PASS |
| fixes-and-updates.md | AWAITING_INDEPENDENT_VERIFICATION | 9 | §9.6/9.7; D READY_FOR_NEW_SESSION, E NOT_STARTED | PASS: входной handoff |
| verification.md | ГОТОВО К ПЛАНИРОВАНИЮ | 5 | requirements 3 / AC 3 / constraints 7 | Текущий независимый D |
| plan.yaml / status.md / checkpoints | Историческая реализация plan r1 | 1 | based_on 3/3/5/2 | Не correction plan |
| final-verification.md | ТРЕБУЕТ ДОРАБОТКИ | 2 | 11 OPEN MAJOR FVER-003…013 | Источник correction; не закрывается этапом 03 |

CONFIRMED: journal r9 сохраняет approvals A/B/C, FIX-012 добавляет прямой test consumer,
FIX-013 уточняет no-retry preparation. Ссылка C на предшествующий журнал — provenance, не stale lineage.
Старые итоговые подписи r6 внутри CON не меняют точный заголовок r7 и явные r7 amendments; это VER-006.
Исторический plan не переопределяет correction inputs. Upstream не менялся в этой reviewer-сессии.

CONFIRMED по записанному решению пользователя: D1/D3 migrations не применялись вне тестовых БД;
разрешена коррекция двух существующих SQL до окончательного выполнения задачи. Reviewer не подключался
к БД для проверки deployment. FVER-001 ACCEPTED_RISK (неизвестная pre-t63 provenance) и FVER-002 RESOLVED
сохранены; snapshot после реализации не восстанавливает исходную пользовательскую дельту.

Tombstones исключены из active coverage: REQ-DATA-010, REQ-REC-002/003/006; AC-REC-001, AC-EDGE-004;
ADR-008/009, CON-DATA-011/012. ID не переиспользованы. ASM-001/BLOCKER-001 закрыты DEC-008,
BLOCKER-002 — DEC-009; ASM-002 о составе legacy проверяется будущим D1 preflight.

Контрольные SHA-256 входов:

| Файл | SHA-256 |
|---|---|
| requirements.md | `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca` |
| acceptance_criteria.md | `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08` |
| constraints.md | `3d41ff64aad2deb4fe2c51b7a2cb6a741ceb3cf5feac42404ef440b3bf5d6025` |
| fixes-and-updates.md | `47b2169450ec6576ad6e10891e09ab567ea05372fa0bb0c52ea43c690d67fbf4` |

## 3. Открытые findings

### VER-005 — Неявное обозначение locks в старой фразе alias-only path

- Статус: OPEN. Severity: **MINOR** (r4: MAJOR). Тип: ARCH_GAP. Confidence: HIGH.
- Затронуто: FIX-013; REQ-CONC-003/004/006, REQ-DATA-011/012/015, REQ-NFR-001;
  AC-CONC-005/006/007/008, AC-DATA-012, AC-NFR-001; CON-CONC-002/003, CON-DATA-010.
- Где: `constraints.md:925–930` (CON-CONC-003), в сопоставлении с `:903–920` и r7 `:946–956`.
- Evidence — CONFIRMED: CON-CONC-002 требует сначала полный key-lock set, затем candidate lookup,
  затем parents. Уточнение r7 явно запрещает определять candidates/write outcome по pre-lock inspection,
  задаёт prepared outer transaction для CreateOrderRef/RecordEvidence/InsertOutcome и запрещает nested
  acquisition нового key/низшего parent tier. WithTx не делает отдельный commit.
- Контрпример редакционной неясности: читатель изолированной фразы «после read разрешает parents,
  затем захватывает locks» может принять locks за advisory, а не parent/row locks. Но такой write path
  прямо запрещён двумя соседними обязательными нормами; это не второй допустимый механизм.
- Проверка контрпримера r4 — INFERRED из CON-DATA-010 и CON-CONC-002/003: перенос уже связанного alias
  от candidate A к B нарушает immutable aliases/owners/no-merge. Допустимая гонка «preflight не нашёл,
  конкурент создал, locked lookup нашёл» разрешается существующим правилом: preflight не authority,
  locked lookup определяет единственный актуальный candidate и его parents. Новый retry не нужен.
- Последствие: локальная трудность чтения CON-CONC-003; по полному контракту последовательность одна:
  keys → locked lookup → допустимый orphan no-op либо parents → rows/CAS → write. Старая фраза совместима
  с read после key locks и subsequent parent/row locks. Выбор owner, budget или иной архитектуры не нужен.
- Требуемая коррекция: редакционно уточнить, что «locks» в старой фразе — parent/row locks после key locks,
  либо заменить её ссылкой на уже записанный r7 порядок. Не вводить policy и не менять CON-ERR-002.
- Возврат: необязательное редакционное уточнение на 02, владелец CON-CONC-003.
- Проверка закрытия: локальная фраза явно совпадает с существующим обязательным порядком r7.
- Обоснование MINOR: semantics и architecture уже заданы явным запретом pre-lock write decision;
  coverage AC и change surface неизменны; planner механически реализует r7, не выбирая способ обработки гонки.
  Finding оставлен OPEN: текст upstream не исправлялся. Понижение severity — вывод независимого D,
  а не утверждение, что r4 внёс отсутствующую правку или что текущий runtime соблюдает target locks.

### VER-006 — Устаревшая группировка и сводка change surface

- Статус: OPEN. Severity: MINOR. Тип: ARCH_GAP. Confidence: HIGH.
- Затронуто: FIX-012, REQ-DATA-016, REQ-REC-007/009, REQ-COMP-003;
  AC-DATA-015, AC-REC-007, AC-COMP-004, AC-SEC-004; CON-ARCH-002, CON-TEST-002; CON §17/20.
- Где: `constraints.md:1323` (r6/49 modify), `:1385–1389` (read-only заголовок и blanket prose),
  `:1417` (robot_infra_store_test.go: изменить, FIX-012), старые итоговые подписи r6; journal r9 §9.6/9.7.
- Evidence — CONFIRMED: точная строка, CON-ARCH-002/CON-TEST-002 и утверждённый FIX-012 требуют
  scoped OrderRef и persisted positive/negative fixtures в `internal/store/robot_infra_store_test.go`.
  Текущий inventory содержит 50 modify / 93 read-only / 143 existing; ошибочен общий текст группы.
- Контрпример: чтение только blanket запрета группы создаёт ложный запрет на явно разрешённый fixture path.
- Последствие: редакционная путаница artifact gate/counts, без недостающего разрешения или неизвестного consumer.
- Требуемая коррекция: перенести modify строку в соответствующую группу либо явно исключить её из blanket
  запрета; синхронизировать counts и итоговые подписи с r7. Не расширять surface.
- Возврат: необязательное редакционное уточнение на 02, владелец change surface.
- Проверка закрытия: одно непротиворечивое action для path, согласованные r7/50/93 и FIX-012 mapping.
- Обоснование MINOR: semantics/coverage не меняются; architecture и точный path/action уже заданы и
  одобрены отдельно. Planner не выбирает между архитектурными вариантами и не запрашивает новый scope.

## 4. История findings

| ID | Предыдущий результат | Текущий статус | Закрывающая ревизия / evidence | Примечание |
|---|---|---|---|---|
| VER-001 | r1 OPEN MAJOR; r2 RESOLVED | RESOLVED | REQ/AC r3, CON r5–7; DEC-009, CON-DATA-013 | H1/H2 неразличимы, unknown не типизируется догадкой; RISK-008 принят |
| VER-002 | r2 OPEN MINOR; r3 RESOLVED | RESOLVED | CON r6/7 DATA-013 требует одинакового refusal H1/H2 | Исправление фактически присутствует |
| VER-003 | r3 OPEN MAJOR; r4 preliminary RESOLVED | RESOLVED | CON r7 ARCH-002/TEST-002/§17, FIX-012 | Независимо проверены path action, typed fixtures и direct callers |
| VER-004 | r3 OPEN MAJOR; r4 preliminary RESOLVED | RESOLVED | CON r7 CONC-002/003, FIX-013 | Ветка повторения DB operation удалена; key-locked lookup, без нового retry owner/budget |
| VER-005 | r4 OPEN MAJOR, без независимости | OPEN MINOR | Полный CON r7 CONC-002/003 и DATA-010; §3 настоящего отчёта | Прежний блокирующий контрпример не подтверждается; редакционная фраза осталась |
| VER-006 | r4 OPEN MINOR | OPEN MINOR | §17, FIX-012, journal r9; §3 настоящего отчёта | Точное разрешение уже есть; prose/counts требуют редакционной синхронизации |

Closure VER-003: direct calls MarkOpening/MarkOpen/MarkClosing/SetCloseOrderID/ClosePosition проверены
в store tests, position shared/book/order_apply/recovery, helpers/fakes и tradepath benchmark.
`robot_infra_store_test.go` с raw callers теперь явно modify. Draft→opening до RPC допускает отсутствующий
ref по контракту; положительные persisted fixtures не заменяются произвольной raw строкой.

Closure VER-004: `OrderIdentityStore.inTx:49` — одноразовый tx helper;
`position/trade_apply.go:insertTradeWithRetry` владеет отдельным bounded persistence retry.
CHANGELOG t-34 описывает именно этот loop, brokerretry относится к gRPC. CON r7 больше не ссылается
на общую несуществующую retry policy при changed candidates: подготовка и lookup сериализованы key locks,
ошибка идёт существующему caller; post-RPC persistence failure не повторяет Place и сохраняет Critical.

Полный предыдущий отчёт, включая исходные формулировки VER-001…006 и r1–r4 history, сохранён без
изменения в архиве после §10. Архивные статусы и FAIL не являются текущим результатом.

## 5. Трассировка

### 5.1. Source → requirements

Proposal/review проверены как источники; требования являются нормативным входом. Прежние обещания
legacy recovery ограничены явным DEC-009, а не молчаливым решением reviewer. Историческое содержание
proposal не превращает снятые REQ/AC в активные. DEC-008 — пользовательский контракт, не доказательство
публичного API; повторное внешнее подтверждение не требуется.

| Source/EVD/DEC/ASM | REQ/scope/risk | Статус | Вывод |
|---|---|---|---|
| R1, Review 1/9/14, DEC-001/002/006 | REQ-INV-002/003/005; REQ-DATA-001/005/006/014; REQ-CONF-001/002/003; REQ-DOC-002 | PASS | Пара account/name, неизменный UUID, фиксированный legacy account и ручной handover перенесены |
| R2, Review 6/10, V2.6 | REQ-FUNC-009; REQ-DATA-002/003/004 | PASS | Process scope не заменяет проверку robot/run/position |
| R3, Review 3/7/8/15, V2.4/5/8, DEC-004/007 | REQ-FUNC-001/002/003/004/005/006/007/008; REQ-STATE-001/002/005; REQ-ERR-001/005 | PASS | Полнота источника, snapshot, validation-before-apply; missing config остаётся t-61 |
| R4, Review 11/12 | REQ-FUNC-010; REQ-CONC-005; REQ-STATE-003; REQ-DATA-015 | PASS | Согласованный состав и принятие внешней tx; admission repair не присвоен t-63 |
| R5, Review 4, V2.3/9 | REQ-FUNC-011/012; REQ-INV-004; REQ-SEC-001/002; REQ-REC-001; REQ-ERR-002 | PASS | Чужое событие/конфликт не обходится comment fallback |
| R6, Review 2/13, DEC-003 | REQ-CONC-002; REQ-OBS-001/002/004; REQ-COMP-001/002; REQ-DOC-001 | PASS | D1 и scopes DB gauges явно обязательны |
| R7, Review 5, V2.1/2/7, V3.1/2, DEC-005 | REQ-DATA-009/016/011/012; REQ-CONC-003/004/006; REQ-REC-007/008/004/005/009; REQ-COMP-004 | PASS | D3, NULL/empty, сироты, early/restart и content conflict не отложены |
| D3 ID, DEC-008, ASM-001 CLOSED, EVD-014 | REQ-DATA-016/013 | PASS | Источник 1:1 и стабильных typed keys — пользователь; не выдан за доказательство публичного API |
| EVD-001/002/003/004 | REQ-FUNC-001/003/004/006/007/008; REQ-CONC-001/002 | PASS | Исторический baseline EVD; текущие correction gaps bootstrap перечислены FIX-010/011 |
| EVD-005/006/007/009/016 | REQ-DATA-009/016/012; REQ-REC-007/008; REQ-ERR-002 | PASS | Исторический global/raw baseline; текущие typed primitives требуют FIX-002/003/004/008; closure VER-001 — §4 |
| EVD-008/012/013 | REQ-COMP-003; REQ-ERR-004/005; REQ-REC-009 | PASS | Prereplay, bounded retry t-34/t-37 и частичный decimal baseline отделены от target |
| EVD-010/011/015 | REQ-SEC-001; REQ-OBS-001/002/003/004; REQ-DOC-003 | PASS | Provenance адаптера, DB queries и устаревшие docs требуют заявленной дельты |
| ASM-002, V3.2, DEC-001 | REQ-DATA-006/007; REQ-REC-004/005 | PASS | Количество реальных сирот неизвестно; структурный preflight D1 без расследования принадлежности |
| Границы proposal и requirements §5/19 | t-36/41/48/50/53/55/56/57/58/59/61/62/64/65; RISK-001–007 | PASS | Соседние owners сохранены; t-53 raw inbox, t-58 placement/decimal, t-59 admission, t-65 status arbitration не включены |
| VER-001, BLOCKER-002, DEC-009 | REQ-DATA-016, REQ-REC-007/008/009, REQ-ERR-006, REQ-DOC-004, RISK-008 | PASS | Unknown history без guessed aliases; scoped refusal и операторский предел явно приняты |

### 5.2. Requirements → AC → constraints → change surface

Матрица независимо сверена с `Требования:` каждого активного AC; различий с constraints §19 нет.
PASS означает согласованность цепочки и архитектурную готовность на inputs 3/3/7.
Все 75 строк независимо сверены с AC §2, требованиями каждого активного AC и CON §19;
множества связей совпадают. 35 активных CON представлены в матрице, orphan/unknown CON нет.
Группы S1–S8 раскрыты в §7: 143 paths, 50 modify / 93 read-only. Cross-cutting CON-OWN/TEST/PERF/SCOPE
связаны с REQ/AC и skills; VER-005/006 не меняют эти связи.

| Requirement | Acceptance criteria | Constraints | Change surface | Статус |
|---|---|---|---|---|
| REQ-INV-001 | AC-HAPPY-002, AC-HAPPY-005, AC-EDGE-008, AC-REC-003, AC-OBS-001, AC-COMP-005, AC-SEC-004 | CON-ARCH-001, CON-LIFE-002, CON-SEC-001, CON-OBS-001 | S2, S3, S5, S8 | PASS |
| REQ-INV-002 | AC-HAPPY-001, AC-STATE-005, AC-EDGE-006, AC-CONC-001, AC-CONC-002, AC-CONF-002 | CON-DATA-001, CON-CONF-001 | S2, S3, S5, S8 | PASS |
| REQ-INV-003 | AC-HAPPY-003, AC-STATE-005, AC-DATA-016 | CON-DATA-001, CON-DATA-002 | S2, S3, S5, S8 | PASS |
| REQ-INV-004 | AC-HAPPY-004, AC-DATA-006, AC-DATA-009, AC-ERR-006, AC-ERR-015, AC-SEC-001, AC-SEC-003, AC-SEC-005, AC-SEC-006 | CON-CONC-001, CON-SEC-001, CON-SEC-002, CON-DATA-003, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S2, S3, S5, S8 | PASS |
| REQ-INV-005 | AC-STATE-005, AC-DATA-010, AC-DATA-016, AC-CONC-009, AC-COMP-003 | CON-DATA-005, CON-COMP-001 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-001 | AC-HAPPY-002, AC-EDGE-002, AC-ERR-001 | CON-CONF-002 | S1, S8 | PASS |
| REQ-FUNC-002 | AC-EDGE-001, AC-ERR-001 | CON-CONF-002, CON-LIFE-001 | S1, S8 | PASS |
| REQ-FUNC-003 | AC-HAPPY-002, AC-ERR-002 | CON-CONF-002 | S1, S8 | PASS |
| REQ-FUNC-004 | AC-HAPPY-002, AC-ERR-004, AC-ERR-013 | CON-CONF-002, CON-LIFE-001 | S1, S8 | PASS |
| REQ-FUNC-005 | AC-HAPPY-002, AC-ERR-003 | CON-CONF-002 | S1, S8 | PASS |
| REQ-FUNC-006 | AC-HAPPY-001, AC-STATE-001, AC-EDGE-008, AC-CONC-001 | CON-DATA-001, CON-ARCH-001 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-007 | AC-HAPPY-005, AC-STATE-004 | CON-DATA-009, CON-LIFE-002 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-008 | AC-STATE-004, AC-COMP-005, AC-SEC-003, AC-SEC-004 | CON-CONC-001, CON-LIFE-002 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-009 | AC-HAPPY-003, AC-SEC-005 | CON-SEC-002 | S3, S4, S8 | PASS |
| REQ-FUNC-010 | AC-HAPPY-005, AC-STATE-006, AC-DATA-011, AC-EDGE-003, AC-CONC-004 | CON-DATA-009 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-011 | AC-HAPPY-004, AC-SEC-006, AC-NFR-002 | CON-SEC-001, CON-OWN-001, CON-DATA-007, CON-PERF-001 | S3, S4, S5, S8 | PASS |
| REQ-FUNC-012 | AC-HAPPY-004, AC-EDGE-005, AC-ERR-006, AC-ERR-008 | CON-DATA-007, CON-ERR-001 | S3, S4, S5, S8 | PASS |
| REQ-STATE-001 | AC-STATE-001, AC-STATE-002, AC-CONC-003 | CON-DATA-001 | S2, S3, S5, S8 | PASS |
| REQ-STATE-002 | AC-STATE-003, AC-STATE-004, AC-ERR-005 | CON-LIFE-002, CON-ERR-001 | S2, S3, S5, S8 | PASS |
| REQ-STATE-003 | AC-STATE-006, AC-DATA-011, AC-CONC-004 | CON-DATA-009 | S2, S3, S5, S8 | PASS |
| REQ-STATE-004 | AC-STATE-005, AC-DOC-002 | CON-DATA-001, CON-DOC-001 | S2, S3, S5, S8 | PASS |
| REQ-STATE-005 | AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-DOC-002 | CON-CONF-002, CON-LIFE-002, CON-DOC-001 | S2, S3, S5, S8 | PASS |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002, AC-CONC-003 | CON-DATA-001 | S2, S3, S5, S8 | PASS |
| REQ-CONC-002 | AC-DATA-006, AC-DATA-009, AC-DATA-012, AC-CONC-009, AC-SEC-003 | CON-CONC-001, CON-DATA-005 | S2, S3, S5, S8 | PASS |
| REQ-CONC-003 | AC-CONC-005, AC-CONC-006, AC-CONC-010 | CON-CONC-002, CON-DATA-007, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-CONC-004 | AC-CONC-005, AC-CONC-006, AC-CONC-010, AC-ERR-007 | CON-CONC-002, CON-ERR-001, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-CONC-005 | AC-CONC-004 | CON-DATA-009 | S2, S3, S5, S8 | PASS |
| REQ-CONC-006 | AC-CONC-007, AC-CONC-008 | CON-DATA-008, CON-CONC-002 | S3, S4, S5, S8 | PASS |
| REQ-DATA-001 | AC-HAPPY-001, AC-DATA-001, AC-DATA-016, AC-DATA-017, AC-CONF-004 | CON-DATA-001, CON-DATA-004 | S2, S3, S5, S8 | PASS |
| REQ-DATA-002 | AC-HAPPY-003, AC-DATA-005, AC-DATA-008, AC-REC-003, AC-CONF-001 | CON-ARCH-001, CON-DATA-002, CON-DATA-003 | S3, S4, S5, S8 | PASS |
| REQ-DATA-003 | AC-DATA-006, AC-DATA-007, AC-DATA-016 | CON-DATA-002 | S2, S3, S5, S8 | PASS |
| REQ-DATA-004 | AC-DATA-007, AC-DATA-009, AC-REC-006 | CON-DATA-003, CON-CONC-001 | S3, S4, S5, S8 | PASS |
| REQ-DATA-005 | AC-DATA-001, AC-DATA-002 | CON-DATA-004 | S3, S4, S5, S8 | PASS |
| REQ-DATA-006 | AC-DATA-001, AC-DATA-002, AC-EDGE-009, AC-REC-004 | CON-DATA-004, CON-DATA-003, CON-DATA-013 | S3, S4, S5, S8 | PASS |
| REQ-DATA-007 | AC-DATA-003, AC-COMP-002 | CON-DATA-004, CON-DATA-013 | S3, S4, S5, S8 | PASS |
| REQ-DATA-008 | AC-DATA-004, AC-DATA-017 | CON-DATA-004, CON-DATA-001 | S3, S4, S5, S8 | PASS |
| REQ-DATA-009 | AC-DATA-008, AC-EDGE-007, AC-COMP-005, AC-SEC-004 | CON-ARCH-001, CON-DATA-006, CON-DATA-007, CON-DATA-008, CON-DATA-010 | S3, S4, S5, S8 | PASS |
| REQ-DATA-016 | AC-DATA-015, AC-EDGE-009, AC-EDGE-007, AC-CONC-005, AC-REC-007, AC-REC-002, AC-ERR-007, AC-ERR-014 | CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ARCH-002, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-DATA-011 | AC-CONC-005, AC-REC-002 | CON-DATA-007, CON-CONC-002, CON-DATA-010 | S3, S4, S5, S8 | PASS |
| REQ-DATA-012 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-CONC-008 | CON-DATA-008, CON-CONC-002, CON-DATA-010 | S3, S4, S5, S8 | PASS |
| REQ-DATA-013 | AC-DATA-015 | CON-DATA-006 | S3, S4, S5, S8 | PASS |
| REQ-DATA-014 | AC-DATA-010, AC-DATA-011, AC-CONC-009 | CON-DATA-005 | S2, S3, S5, S8 | PASS |
| REQ-DATA-015 | AC-DATA-012 | CON-CONC-001 | S3, S4, S5, S8 | PASS |
| REQ-REC-001 | AC-REC-003, AC-COMP-005, AC-SEC-001, AC-SEC-002 | CON-SEC-001, CON-ARCH-001 | S3, S4, S8 | PASS |
| REQ-REC-007 | AC-REC-007, AC-REC-002 | CON-DATA-007, CON-ARCH-002, CON-DATA-010, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-REC-008 | AC-EDGE-009, AC-EDGE-005, AC-REC-008, AC-ERR-014, AC-DOC-004 | CON-DATA-007, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-REC-004 | AC-REC-004, AC-REC-005 | CON-DATA-003, CON-DATA-008, CON-DATA-013 | S3, S4, S5, S8 | PASS |
| REQ-REC-005 | AC-REC-005, AC-REC-006 | CON-DATA-003, CON-ERR-001 | S3, S4, S5, S8 | PASS |
| REQ-REC-009 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-REC-007, AC-REC-004, AC-REC-008, AC-COMP-004 | CON-DATA-008, CON-ARCH-002, CON-DATA-010, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-ERR-001 | AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013 | CON-CONF-002, CON-LIFE-001 | S1, S8 | PASS |
| REQ-ERR-002 | AC-DATA-014, AC-EDGE-007, AC-CONC-006, AC-CONC-008, AC-REC-005, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-014, AC-SEC-006 | CON-ERR-001, CON-DATA-007, CON-DATA-008 | S3, S4, S5, S8 | PASS |
| REQ-ERR-003 | AC-DATA-013, AC-ERR-008, AC-SEC-004 | CON-CONC-001, CON-ERR-001 | S3, S4, S5, S8 | PASS |
| REQ-ERR-004 | AC-ERR-009, AC-ERR-010, AC-ERR-011, AC-ERR-012 | CON-ERR-002 | S3, S4, S5, S8 | PASS |
| REQ-ERR-005 | AC-ERR-005, AC-ERR-012, AC-ERR-013 | CON-LIFE-001, CON-LIFE-002, CON-ERR-002 | S1, S8 | PASS |
| REQ-ERR-006 | AC-CONC-010, AC-REC-008, AC-ERR-014, AC-ERR-015, AC-DOC-004 | CON-ERR-003, CON-DATA-013, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-CONF-001 | AC-DATA-005, AC-ERR-002, AC-CONF-001, AC-CONF-006 | CON-CONF-001, CON-CONF-002 | S1, S8 | PASS |
| REQ-CONF-002 | AC-DATA-005, AC-CONF-002, AC-CONF-003 | CON-CONF-001 | S1, S8 | PASS |
| REQ-CONF-003 | AC-EDGE-006, AC-CONF-004, AC-CONF-005 | CON-CONF-001, CON-DATA-001 | S1, S8 | PASS |
| REQ-CONF-004 | AC-HAPPY-002, AC-EDGE-002, AC-CONF-001, AC-SEC-003, AC-SEC-005 | CON-CONF-002, CON-SEC-002, CON-LIFE-002 | S1, S8 | PASS |
| REQ-CONF-005 | AC-CONF-006 | CON-CONF-001, CON-DOC-001 | S1, S8 | PASS |
| REQ-OBS-001 | AC-OBS-001, AC-OBS-002 | CON-OBS-001 | S6, S8 | PASS |
| REQ-OBS-002 | AC-OBS-003, AC-OBS-005 | CON-OBS-001 | S6, S8 | PASS |
| REQ-OBS-003 | AC-EDGE-001, AC-OBS-004, AC-SEC-007 | CON-OBS-002 | S6, S8 | PASS |
| REQ-OBS-004 | AC-OBS-001, AC-OBS-002, AC-OBS-005, AC-SEC-007, AC-DOC-003 | CON-OBS-001, CON-OBS-002, CON-DOC-001 | S6, S8 | PASS |
| REQ-SEC-001 | AC-SEC-001, AC-SEC-002 | CON-SEC-001 | S3, S4, S8 | PASS |
| REQ-SEC-002 | AC-OBS-004, AC-SEC-003, AC-SEC-004, AC-SEC-005, AC-SEC-007 | CON-SEC-002, CON-CONC-001, CON-OBS-002 | S3, S4, S8 | PASS |
| REQ-NFR-001 | AC-HAPPY-005, AC-SEC-006, AC-NFR-001, AC-NFR-002 | CON-PERF-001, CON-CONC-003 | S3, S4, S5, S8 | PASS |
| REQ-COMP-001 | AC-DATA-001, AC-DATA-003, AC-COMP-001, AC-COMP-002, AC-DOC-001 | CON-COMP-001, CON-DATA-004 | S3, S4, S5, S7, S8 | PASS |
| REQ-COMP-002 | AC-COMP-003, AC-DOC-001 | CON-COMP-001 | S3, S4, S5, S7, S8 | PASS |
| REQ-COMP-003 | AC-HAPPY-003, AC-STATE-002, AC-ERR-009, AC-OBS-005, AC-COMP-004 | CON-SCOPE-001, CON-DATA-008, CON-ERR-002, CON-ARCH-002 | S3, S4, S5, S7, S8 | PASS |
| REQ-COMP-004 | AC-COMP-005, AC-DOC-003 | CON-TEST-001, CON-SEC-001, CON-SCOPE-001 | S3, S4, S5, S7, S8 | PASS |
| REQ-DOC-001 | AC-COMP-001, AC-COMP-002, AC-DOC-001 | CON-DOC-001, CON-COMP-001 | S7, S8 | PASS |
| REQ-DOC-002 | AC-DOC-002 | CON-DOC-001, CON-LIFE-002 | S7, S8 | PASS |
| REQ-DOC-003 | AC-CONF-006, AC-DOC-003 | CON-DOC-001, CON-SCOPE-001 | S7, S8 | PASS |
| REQ-DOC-004 | AC-DOC-004 | CON-DOC-001, CON-ERR-003 | S7, S8 | PASS |

### 5.3. Проверяемость AC

У каждого активного AC есть preconditions, trigger, положительный и запрещённый эффект.
Oracle — его «ТОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН», а не существование названного метода. Негативные fixtures имеют
валидную контрольную операцию; migration fixtures строятся до новых ограничений. Снимки проверяются
после commit/rollback; перезапуск создаёт новые компоненты. Barriers/clock задают порядок, timeout —
страховка, `-race` не заменяет oracle. Counts вычисляются из fixture, decimal equality/max проверяются
независимо от SQL; новые формулы/точность цены не вводятся. Runtime-тесты этой reviewer-сессии NOT_RUN. FIX-001 и CON-TEST-002 r7 задают реальный
production assembly/dependency bundle, controlled waits и проверку effects; старые имена тестов
не считаются evidence. VER-003/004 закрыты по фактически внесённым r7 правилам (§4).

| AC | Уровень | Достижимый seam / evidence будущего теста | Готовность |
|---|---|---|---|
| AC-HAPPY-001 — Повторная регистрация пары | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-HAPPY-002 — Bootstrap применяет выбранный проверенный набор | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-HAPPY-003 — Явный account команды открытия и закрытия | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-HAPPY-004 — Ранний известный факт до runner | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-HAPPY-005 — Scoped реестр и число роботов | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-STATE-001 — Seed сохраняет запрет запуска | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-STATE-002 — Восстановление terminated сохраняется | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-STATE-003 — Исчезнувший UUID не стартует из intent | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-STATE-004 — Актуальный запрет отменяет отложенный запуск | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-STATE-005 — Смена account/name создаёт отдельную identity | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-STATE-006 — Статус не меняет членство | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-001 — Backfill четырёх таблиц | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-002 — Миграция сохраняет сирот | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-003 — Противоречащие существующие связи блокируют миграцию | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-004 — Повтор мигратора не переназначает новые данные | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-005 — Обязательный account без default | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-006 — Прямая запись позиции с неверным владельцем | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-007 — Свой старый run допустим | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-008 — Account сохраняется при записи и чтении фактов | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-009 — Прямой order/trade write не обходит владельцев | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-010 — Удаление робота с историей запрещено | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-011 — Удаление пустого своего робота | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-012 — Rollback принятой внешней транзакции | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-013 — Совместимый повтор сделки | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-DATA-014 — Противоречащий повтор сделки | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-DATA-015 — Принятый контракт broker IDs | static, contract | DTO/validator/adapter, точный outcome и запрет эффекта; сверка документа/config/schema с нормативным контрактом | PASS |
| AC-DATA-016 — Сохранённый account неизменен | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-017 — Уникальность пары сохраняется при смене схемы | store-integration, static | testdb: реальные ограничения, commit/rollback, независимый reader; сверка документа/config/schema с нормативным контрактом | PASS |
| AC-EDGE-001 — Достоверно пустой источник | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-EDGE-002 — Источник содержит только чужие конфиги | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-EDGE-003 — Пустой счёт | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-EDGE-009 — Legacy NULL/empty сохраняется без присвоения типа | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; pre-exec_id writer H1/H2; настоящие SQL NULL/empty | PASS |
| AC-EDGE-005 — Событие без обоих ID | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-EDGE-006 — Совпадающее отображение не объединяет пары | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-EDGE-007 — Равные строки разных типов broker ID | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-EDGE-008 — Имя есть только на другом счёте | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-CONC-001 — Одновременная регистрация одной пары | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-002 — Одно имя на разных счетах | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-003 — Stop между чтением и регистрацией | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-004 — Список и count одного снимка | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-005 — Совместимые IDs из live/recovery/create | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-006 — Конкурентные противоречащие связи | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-007 — Конкурентные совместимые trade replay | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-008 — Конкурентные trade content conflicts | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-009 — Delete пересекается с появлением истории | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-010 — Конкурентные вызовы не обходят unknown legacy guard | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-REC-007 — Legacy с доказанным E, stream(O,E), restart | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup; durable boundary; новый экземпляр без maps | PASS |
| AC-REC-002 — Ранняя связь переживает crash до persistOrder | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup; durable boundary; новый экземпляр без maps | PASS |
| AC-REC-003 — Light/heavy recovery ограничены счётом | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-REC-004 — Чтение и точный replay сироты | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-REC-005 — Изменённая сирота не является точным повтором | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-REC-006 — Новый INSERT не получает legacy привилегию | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-REC-008 — Unknown legacy не снимает гейт восстановления | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup; повтор snapshot/restart; A blocked/B proceeds; aggregates неизменны | PASS |
| AC-ERR-001 — Ошибки источника блокируют bootstrap | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-002 — Полная проверка выбранных конфигов до записи | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-003 — Конфликт двух определений одной пары | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-004 — Ошибка регистрации после валидации | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-005 — Ошибка чтения не доказывает удаление | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-ERR-006 — Comment противоречит локальной заявке | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-007 — Неоднозначный ID не обходится fallback | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-008 — Lookup outage не подменяется not-found | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-009 — Order persistence падает после успешного RPC | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-010 — Transient trade persist восстанавливается в бюджете | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-011 — Исчерпание trade persistence вызывает реальный stop | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-012 — Cancellation во время retry | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-013 — Исправленный набор проходит новую полную проверку | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-014 — Совпадение typed ID с unknown raw не доказывает связь | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup; 0/1 typed candidate; no fallback/no insert/no retry | PASS |
| AC-ERR-015 — Прямой executor не обходит unknown legacy | component | fake dependencies и реальные callers; spies effects/cleanup; прямой executor open/close; RPC count=0 | PASS |
| AC-CONF-001 — Нет неявного account | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-002 — Account остаётся непрозрачной строкой | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-003 — Пробельный account запрещён | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-004 — Границы локального name | contract, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-005 — Невалидное name отклоняется | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-006 — Обновление поставляемых robot YAML | static, contract | DTO/validator/adapter, точный outcome и запрет эффекта; сверка документа/config/schema с нормативным контрактом | PASS |
| AC-OBS-001 — Раздельные DB gauges | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-OBS-002 — Исчезнувшее состояние не остаётся в gauge | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-OBS-003 — Ошибка сбора и восстановление db_up | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-OBS-004 — Диагностика не подменяет исход | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-OBS-005 — Опубликованный metric contract и очистка | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-COMP-001 — Репетиция окна внедрения D1 | e2e-offline | изолированная test DB, fake broker, offline assembly/runbook | PASS |
| AC-COMP-002 — Неуспешная проверка запрещает запуск | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-COMP-003 — Небезопасный rollback отклоняется | store-integration, static | testdb: реальные ограничения, commit/rollback, независимый reader; сверка документа/config/schema с нормативным контрактом | PASS |
| AC-COMP-004 — Decimal и trade-агрегаты не регрессируют | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-COMP-005 — Два одноаккаунтных процесса с общей БД | e2e-offline | изолированная test DB, fake broker, offline assembly/runbook | PASS |
| AC-SEC-001 — Чужой account в broker payload | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-SEC-002 — Account отсутствует в допустимой форме события | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-SEC-003 — Поддельный read-model не даёт право на acquire | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-SEC-004 — Все прямые записи ограничены account | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-SEC-005 — Несогласованная команда не доходит до брокера | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-SEC-006 — Отвергнутое событие не создаёт состояние | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-SEC-007 — Секреты не попадают в диагностику account | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-NFR-001 — Ожидание одного робота не вводит глобальную очередь | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-NFR-002 — Поток отвергнутых событий не плодит сегменты | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-DOC-001 — Полный runbook D1 | static | сверка документа/config/schema с нормативным контрактом | PASS |
| AC-DOC-002 — Ручной перенос по D4 и граница t-61 | static | сверка документа/config/schema с нормативным контрактом | PASS |
| AC-DOC-003 — Документы соответствуют новой identity | static | сверка документа/config/schema с нормативным контрактом | PASS |
| AC-DOC-004 — Runbook объясняет неполноту legacy recovery | static | сверка документа/config/schema с нормативным контрактом | PASS |


## 6. Проверка baseline и реализуемости

Ниже CONFIRMED относится к inspected checkout, TARGET — к correction r7. PASS не закрывает FVER.

| Поток / предпосылка | Code evidence | Вид вывода | Результат |
|---|---|---|---|
| Source → immutable snapshot → seed → start → cleanup/diagnostics | `robot_config_set.go`, `di/robot_process.go:SeedRobots/Start/Close`, `cmd/trading_robot/main.go` | CONFIRMED: boundaries уже существуют; TARGET ReadDir/error seam, diagnostics в snapshot до empty return | PASS: CON-CONF-002/LIFE-001/OBS-002 и FIX-010/011 задают owner, effect order и fake source |
| Live/snapshot → account validation → attribution → evidence → segment/apply | `position/order_apply.go:applyOrderEvent`, `trade_apply.go:attributeTrade/applyTrade`, `order_identity_store.go:LookupOrderRef/RecordEvidence` | CONFIRMED: текущие comment-first/log-and-drop и ранний segment объясняют FIX-002; TARGET все независимые O/E/local/comment evidence до эффектов | PASS: r7 задаёт общий outcome и caller handling; не объявлено уже исправленным |
| Command → pre-RPC guard → RPC → persist → result → position transition/audit | `executor/executor.go`, `position/facade.go`, `store/position_store.go:MarkOpen/ClosePosition/MarkClosingRef` | CONFIRMED: raw transitions и отдельный ref path; TARGET обязательный typed ref и атомарная запись | PASS: обязательный scoped ref и direct fixture consumer включены r7/FIX-012 |
| Early evidence без payload → KnownOrder → restart → canonical close/fills | `order_identity_store.go:KnownOrder/ListKnownOrders`, `order_store.go:GetOrderByID/GetOrdersByPositionID`, `book_recovery.go:mergeLocalOrdersByPositionID`, `trade_apply.go:computeTradeLens` | CONFIRMED: payload-centric reads и raw consumers; TARGET nullable metadata, decimal fill и UUID comparisons без синтетических финансовых полей | PASS: FIX-003 и r7/FIX-012 задают reads, consumers и fixtures |
| Unknown source/refs → refusal → facade/recovery → gate → direct executor | `CheckLegacyIdentity/CheckLegacyPosition`, `book_recovery.go:RestorePositions/LoadHeld`, `facade.go`, `order_apply.go:ReconcileFromOrders`, `trade_apply.go` | TARGET: source marker + refs-only guard, per-position incomplete outcome, gate не снимается account snapshot, refusal не вызывает process fatal | PASS: CON-DATA-013/ERR-003 указывает реальных callers и точку classification до retry/AsyncBus |
| Trade → exact/source replay → content arbitration → retry/apply → recalc | `finam_trade.go:InsertOutcome`, `trade_apply.go:insertTradeWithRetry/recalcPosition` | CONFIRMED: parent validation до exact replay и переписывание symbol; TARGET source replay до новых parents, immutable comparison, single apply, canonical lens | PASS: FIX-002/003/006 задают механизм; r7/FIX-013 устраняет неоговорённый retry |
| Concurrent early/create/trade → key locks → parents → identity/payload/trade → commit/recovery | `account_scope.go:lockRobotScope`, `order_identity_store.go:inTx/recordEvidenceDB`, `order_store.go:CreateOrderRef`, `finam_trade.go:InsertOutcome` | CONFIRMED: разные lock entrypoints; TARGET общая preparation и единый порядок, без nested acquisition/commit | PASS: r7/FIX-013 задаёт key-locked lookup и outer preparation без нового retry; VER-005 редакционный |
| D1 graph validation → D3 evidence groups → source/primary/ref preservation → guards → rollout | `migrations/20261001000001_t63_account_identity.sql`, `20261001000002_t63_broker_identity.sql` | CONFIRMED: D1 неполные parent edges, D3 DISTINCT ON primary до полного evidence; TARGET FIX-007/008, per-source unknown marker, max fill и true O отдельно от source | PASS: r7 задаёт full group arbitration и preflight/refusal до writes; modification разрешена для невыпущенных migrations |
| Direct SetPositionID/ref transition → owner check → atomic refs/audit | `order_store.go:SetPositionID`, `position_store.go:transition/MarkClosingRef/RevertClosing` | TARGET persisted account/robot/position guards, текущий ref очищается целиком, audit history неизменна | PASS: FIX-009 и r7/FIX-012 включают полный caller surface |
| Registry/snapshot/restart/metrics → scoped query → empty/error → cleanup/re-arm | `robot_store.go`, `robot_run_store.go`, `supervisor/supervisor.go`, `monitoring/metrics.go` | TARGET сохраняет существующие account guards и неизменные metric names/types/labels | PASS: correction не вводит иной owner, labels или redesign; проверка реализации остаётся новому 06 |

Store integration использует только `internal/testdb.URL(t)` и изолированные `*_test` БД. Offline assembly
по CON-LIFE-001 получает dependency bundle вместо production Container с live feeds. Реальные book,
executor, bus, reducer, supervisor/runner/run-manager остаются в assembly; fake ставится на внешний
источник. Callback exhaustion должен завершать реальный loop, а ручной cancel не подменяет oracle.
Этот seam достижим через разрешённые DI/main/provider/test paths; создание второго orchestration
сценария, не используемого production, не соответствует FIX-001.

## 7. Аудит change surface и зависимостей

EXECUTED статический inventory CON §17: **143 существующих пути, 50 modify, 93 read-only, 0 missing**.
Прямые consumers проверены отдельно от наличия файлов. Новые dependencies/generated interfaces не нужны;
manual store/book fakes входят в разрешённые tests. Общий `make generate` не запускается.

| Группа / paths | Изменение и consumers | Итог |
|---|---|---|
| S1: internal/trading_robot/robot_config_set.go, internal/di/robot_process.go, cmd/trading_robot/main.go, tests | ReadDir/error seam, immutable diagnostics, production bootstrap assembly, publication до empty return | PASS: FIX-001/010/011 |
| S2: store robot/run, supervisor, registry и tests §17 | Scoped membership/status/acquire/cleanup; lifecycle semantics сохраняются | PASS |
| S3: internal/store/position_store.go, position shared/book/facade, executor, tests/fakes/bench | OrderRef API, persisted fixtures, direct robot_infra_store_test consumer | PASS: FIX-012; VER-006 не меняет разрешённый action |
| S4: internal/store/account_scope.go, order_identity_store.go, order_store.go, finam_trade.go; position apply/recovery | Attribution, canonical identity/fill, exact orphan replay, scoped refusal; единая outer preparation | PASS: FIX-002…006/009/013; VER-005 редакционный |
| S5: migrations/20261001000001_t63_account_identity.sql, migrations/20261001000002_t63_broker_identity.sql | D1 полный граф owners; D3 evidence до primary, per-source marker/ref preservation; D1→D3→conservation | PASS: невыпущенные SQL, maintenance/no rolling; runtime не проверялся |
| S6: monitoring metrics, alerts и четыре dashboards из §17 | Account scope, atomic gauges/cleanup/db_up; metric names/types/labels сохраняются | PASS: PromQL/runtime NOT_RUN |
| S7: docs/robot и config/robot/README.md, YAML из §17 | Только перечисленные modify, остальные regression; runbooks D1/D4/DEC-009 | PASS |
| S8: store/position/executor/DI/main/provider tests, helpers, bench | Настоящие production paths, independent reader, fresh instances, deterministic barriers и controlled waits | PASS: CON-TEST-001/002/003 и FIX-012/013 |

Связанные proposals t-53/58/59/61/65 и CON-SCOPE-001 сохраняют владельцев: raw inbox/late attribution — t-53,
placement unknown/full decimal — t-58, admission/account locks — t-59/t-36, missing-config semantics — t-61,
terminal/status arbitration — t-65. Identity/scoping t-63 не требует завершения этих механизмов для своих AC;
обязательной обратной или циклической зависимости не выявлено. Внешние сервисы не меняются.
Cross-account handover/history repair не входит в correction. Backfill/Down/crash contract и operator
refusal определены CON-DATA-004/013, CON-COMP-001/ADR-007; rolling compatibility не обещается.

## 8. Профиль полноты и обязательные направления

| Аспект | Requirements / AC | Constraints | Итог |
|---|---|---|---|
| State/lifecycle | REQ-STATE-001–005, ERR-001/005; AC-STATE-001–006, ERR-001/004/005/013 | CON-LIFE-001/002, DATA-001/009 | PASS: empty/error, stale restart, owner и cleanup |
| Boundaries/time/NULL | REQ-CONF-001–005, REC-008; AC-CONF-001–006, EDGE-001–003/005–009 | CON-CONF-001/002, DATA-013 | PASS: typed/unknown, NULL/empty и limits различены |
| Concurrency/isolation | REQ-CONC-001–006; AC-CONC-001–010 | CON-CONC-001–003 | PASS: r7 locks/lookup/parents; no new retry |
| Persistence/replay/crash | REQ-DATA-006/011/016, REC-004/005/007/008/009; AC-REC-002–008, DATA-015 | CON-DATA-003/007/008/010/013, ARCH-002 | PASS: owner, atomicity, typed recovery и unknown refusal |
| Errors/retry/cancellation | REQ-ERR-001–006; AC-ERR-001–015 | CON-ERR-001–003 | PASS: scoped refusal до retry/AsyncBus, post-RPC Critical |
| Config/compatibility | REQ-CONF-001–005, COMP-001/002; AC-CONF-001–006, COMP-001–003 | CON-CONF-001/002, COMP-001 | PASS: snapshot, maintenance, downgrade refusal |
| Observability lifecycle | REQ-OBS-001–004; AC-OBS-001–005, DOC-004 | CON-OBS-001/002, ERR-003 | PASS: producer/publication, reset/delete/db_up; labels прежние |
| Security/trust/account | REQ-INV-004, SEC-001/002; AC-SEC-001–007 | CON-SEC-001/002, DATA-013 | PASS: broker boundary, store direct calls, no credential diagnostics |
| Performance/resources | REQ-NFR-001; AC-NFR-001/002 | CON-PERF-001, CON-CONC-003 | PASS: нет global queue, no RPC under locks, rejected events не создают segments |
| Consumers/rollout/docs | REQ-COMP-003/004, DOC-001–004; AC-COMP-004/005, DOC-001–004 | CON-ARCH-002, TEST-002, DOC-001 | PASS: FIX-012, D1/D3, operator и deferred owners |

| Обязательное направление 03 | Итог | Основание |
|---|---|---|
| Границы документов | PASS | REQ policy, AC oracle, CON mechanism разделены; planner не принимает новые решения |
| Source → REQ | PASS | §5.1: DEC-008/009, evidence и residual risks сохранены |
| REQ → AC | PASS | 75/97, три матрицы отношений совпадают |
| Проверяемость AC | PASS | §5.3: каждый AC отдельно, seams/fixtures/barriers/offline assembly достижимы |
| REQ/AC → CON | PASS | 35 CON без orphan/unknown, обязательные mechanisms r7 присутствуют |
| Реализуемость против checkout | PASS | §6: interfaces/callers и transaction/retry owners; target не выдан за implementation |
| Change surface/rollout/dependencies | PASS | §7: 143 existing paths, FIX-012, no rolling, границы соседних owners |
| Сквозные профили | PASS | Все применимые профили согласованы на трёх слоях |

N/A для новой time/timezone policy, новых математических формул, latency SLA/capacity limits,
authentication/rotation и runtime multi-account: таких дельт нет в принятом scope. Существующие
cancel/bounds, decimal preservation, isolation и lifecycle при этом проверены. Manual не является
единственным доказательством safety-critical AC; runtime evidence будущей реализации обязателен на 06.

## 9. Проверки и evidence

| Проверка | INSPECTED / EXECUTED | Результат | Ограничение |
|---|---|---|---|
| Proposal/review, REQ/AC/CON, journal r9, прежняя verification, FVER | INSPECTED | PASS readiness 3/3/7; два OPEN MINOR | FVER не пересматривается |
| VER-001…006, FIX-012/013 и approved surface | INSPECTED | §3/4; 003/004 RESOLVED; 005 MINOR; 006 MINOR | Без upstream правок |
| Critical callers/transactions/SQL/fakes/DI/retry/recovery | INSPECTED | §6/7; mechanisms реализуемы | Текущий код ещё требует correction; не runtime PASS |
| Active ID / AC links / AC matrix / CON §19 | EXECUTED, Python | PASS: 75 REQ, 97 AC; множества связей равны; 35 CON, orphan/unknown 0 | Tombstones исключены, counts не заменяют semantic review |
| CON §17 path/action inventory | EXECUTED, Python | PASS: 143 existing, 50 modify / 93 read-only, missing 0 | Локальный prose дефект VER-006 |
| Targeted rg/sed, git HEAD/status/diff | EXECUTED | Checkout/callers подтверждены; пользовательская dirty работа сохранена | Provenance каждого hunk не устанавливается |
| SHA-256 inputs и контроль output | EXECUTED, Python; git diff --check | PASS: меняется только verification среди task artifacts; архив r4 сохранён, whitespace/coverage проверены | verification untracked, дополнительно проверено содержимое |
| Unit/store/component/e2e, build/lint, SQL migration, DB/live broker/generation/PromQL | NOT_RUN | Не выполнялись | Этап 03; тесты не нужны для решения документарного вопроса |

Применён [.agents/skills/spec-code-review/SKILL.md](../../../.agents/skills/spec-code-review/SKILL.md),
core code-style/skeleton/testing и domain store/robot-supervisor/trading-position/trading-executor/
order-management/finam-grpc-client/robot-metrics. CON задаёт явную target-дельту к историческим skills,
не разрешает вторую production orchestration или bypass guard. Старые записи runtime PASS из архивных
отчётов не выданы за новые прогоны. Store integration будущего исполнения — только testdb.URL(t), *_test.

## 10. Downstream impact и остановка

D завершён результатом **ГОТОВО К ПЛАНИРОВАНИЮ** на 3/3/7, verification r5.
Plan r1 (3/3/5/2) остаётся историческим: его COMPLETE history/checkpoints не разрешают correction execution.
Следующий отдельный шаг после предусмотренного approval D — E/04 с текущей lineage и correction artifacts.
В этой сессии planning не начат; plan, status, checkpoints, journal и upstream не менялись.

VER-005/006 допускают необязательную редакционную правку владельцем 02. Если upstream будет нормативно
изменён, потребуется новая независимая verification; текущая готовность не основана на обещании такой правки.
FVER-003…013 остаются OPEN до correction и нового независимого 06. Commit/push не выполнялись.
На результате D работа остановлена согласно запросу пользователя и протоколу 03.

---

<details>
<summary>Архив r1–r4: предыдущий файл целиком, не текущий verdict</summary>

Архив сохранён дословно. Его заголовки, FAIL/OPEN и ограничения независимости описывают прежние проходы;
действует только результат r5 выше.

# Верификация спецификации: Принадлежность счёту и изоляция процессов (t-63)

Статус: ТРЕБУЕТ ДОРАБОТКИ
Ревизия: 4
Основано на requirements revision: 3
Основано на acceptance criteria revision: 3
Основано на constraints revision: 7
Correction input: fixes-and-updates.md revision 9, этап D
Дата: 2026-10-02
Изменения ревизии: повторный проход по correction inputs 3/3/7; VER-003/004 технически закрыты при inspection; выявлены VER-005 OPEN MAJOR и VER-006 OPEN MINOR.
Независимость: НЕ СОБЛЮДЕНА — эта сессия ранее внесла constraints r7; пользователь явно попросил продолжить здесь. Результат не является независимым verdict.
Открытых проблем: 0 BLOCKER, 1 MAJOR, 1 MINOR.

> **Текущий результат — revision 4:** см. §11 в конце файла. Sections 1–10 ниже сохранены как полный исторический отчёт revision 3 на inputs 3/3/6; их выводы и статусы не являются текущим verdict.

## 1. Итог

Спецификация требует доработки на этапе C/02 correction flow. Два пробела не позволяют механически
составить follow-up plan: change surface исключает прямой test consumer меняемого API, а ветка
повторной DB-операции после revalidation ссылается на несуществующую общую bounded policy.
Новый продуктовый выбор не требуется; DEC-008/009 и requirements/AC revision 3 не переоткрываются.

Проверены 75 активных REQ, 97 AC и 35 CON. Трассировка идентификаторов полна; FAIL ниже означает
недостаточность архитектуры/change surface для реализации, а не отсутствие нормативного oracle.
VER-001 остаётся RESOLVED. VER-002 закрыт фактически внесённой правкой CON-DATA-013 в revision 6.
RISK-008 сохраняется: unknown legacy блокирует автоматические open/close затронутой активной позиции;
оператор отдельно контролирует внешнее обязательство. Repair API не входит в задачу.

Baseline — текущий working tree после plan r1 и final verification r2 при HEAD
`f7372ac837105dd6ec095d23d6e2670d5012870a`. Dirty/untracked изменения не являются доказательством
production deployment или приёмки. Исторические EVD из requirements и verification r2 описывают
pre-implementation состояние; текущий код уже содержит account/identity primitives, но FVER нашёл
дефекты реализации. Эти дефекты не переизданы как VER только из-за отсутствия target correction.

Проверка статическая: код, fixtures, SQL, нормативные документы и correction mechanisms.
Тесты/build, migrations, production DB, broker RPC и generation не запускались. PASS означает
INSPECTED готовность либо явно указанную выполненную статическую проверку, не runtime evidence.

## 2. Входы и ревизионная цепочка

| Артефакт | Статус | Ревизия | Ожидаемая связь | Результат |
|---|---|---:|---|---|
| requirements.md | ГОТОВО К ФОРМИРОВАНИЮ AC | 3 | A: APPROVED / NO_CHANGE | PASS |
| acceptance_criteria.md | ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | 3 | requirements 3; B: APPROVED / NO_CHANGE | PASS |
| constraints.md | ГОТОВО К ВЕРИФИКАЦИИ | 6 | requirements 3 / AC 3; C: APPROVED | PASS |
| fixes-and-updates.md | AWAITING_INDEPENDENT_VERIFICATION | 5 | handoff D, FIX-001…011 | PASS |
| verification.md | ТРЕБУЕТ ДОРАБОТКИ | 3 | requirements 3 / AC 3 / constraints 6 | Текущий результат D |
| plan.yaml / status.md | Исторический execution plan и завершённая реализация | 1 | based_on 3/3/5/2 | История; непригодны как correction plan |
| final-verification.md | ТРЕБУЕТ ДОРАБОТКИ | 2 | FVER-003…013 OPEN | Источник correction, не пересматривается на 03 |

CONFIRMED по журналу r5: A/B/C одобрены; обе D1/D3 migrations не применялись вне тестовых БД,
поэтому correction допускает изменение двух существующих SQL. Это recorded решение пользователя,
не результат подключения reviewer к БД. Новая forward migration по умолчанию не требуется.
Ссылка constraints r6 на журнал r4 — provenance утверждённого C; r5 фиксирует handoff и не меняет его.

Pre-correction snapshot записан в журнале: `/tmp/t63-corrections-baseline-qdueif4r/`, 139 файлов;
это snapshot после реализации, он не восстанавливает отсутствующую pre-t63 user delta.
FVER-001 ACCEPTED_RISK и FVER-002 RESOLVED сохраняются; approval FVER-001 не закрывает дефекты кода.
Пять checkpoint approvals и completed history остаются историей plan r1, не evidence correction.

Неактивные ID сохранены и исключены из coverage: REQ-DATA-010, REQ-REC-002/003/006;
AC-REC-001, AC-EDGE-004; ADR-008/009, CON-DATA-011/012. DEC-008 закрывает ASM-001/BLOCKER-001;
DEC-009 закрывает BLOCKER-002. ASM-002 о реальном составе legacy остаётся предметом D1 preflight.

Контрольные SHA-256 входов:

| Файл | SHA-256 |
|---|---|
| requirements.md | `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca` |
| acceptance_criteria.md | `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08` |
| constraints.md | `c515ff510c832d89e53699ebff1eac341fa06b062c051dd0deec1b01f1c8d7a7` |
| fixes-and-updates.md | `91574575cf513d3d2c9b729a28a307dd52c118d712c66bb66e5e8e1f32eeaf15` |

## 3. Открытые findings

### VER-003 — Read-only test consumer несовместим с обязательным OrderRef API

- Статус: OPEN.
- Severity: MAJOR.
- Тип: ARCH_GAP.
- Confidence: HIGH.
- Затронуто: FIX-003/009/001; REQ-DATA-016, REQ-REC-007/009, REQ-COMP-003;
  AC-HAPPY-003, AC-DATA-015, AC-REC-007, AC-COMP-004, AC-SEC-004;
  CON-ARCH-002, CON-TEST-002, constraints §17.
- Где: `constraints.md:295` требует scoped OrderRef для MarkOpening/MarkOpen/MarkClosing/
  SetCloseOrderID/ClosePosition; `constraints.md:1395` разрешает для
  `internal/store/robot_infra_store_test.go` только «проверить без изменения».
- Evidence — CONFIRMED: `internal/store/position_store.go:271,339` пока принимает string;
  `internal/store/robot_infra_store_test.go:217,251,296,306` передаёт строковые литералы
  `order-2`, `order-9`, `order-open`, `order-close`. Тесты создают robot/position, но не соответствующие
  persisted order identities. Аналогичные вызовы находятся в том же файле на строках 352–389.
- Контрпример — INFERRED: исполнение обязательного CON-ARCH-002 меняет аргумент MarkOpen/ClosePosition
  на OrderRef, и эти вызовы перестают компилироваться. Сохранение raw wrapper с полноценным lookup
  само по себе не спасает fixture: identity для предъявленного O отсутствует. Прежний успешный raw write
  без identity не доказывает canonical transition/audit и сохраняет обход обязательного контракта.
- Последствие: follow-up plan либо не проходит regression/compile, либо вынужден нарушить read-only
  artifact gate/сам выбрать неописанный compatibility transition. Это пробел постановки correction,
  а не требование уже иметь исправленные тесты на этапе 03.
- Требуемая коррекция: согласовать §17 и correction impact с фактическими прямыми callers и fixtures
  выбранного OrderRef API. Явно включить необходимые consumer paths в modify surface либо нормативно
  определить совместимый переход, который удовлетворяет identity/owner/audit guards и существующим
  fixtures. Не оставлять выбор способа обхода несовместимости planner; проверить остальные direct callers.
- Возврат: C/02, владелец constraints и correction change surface.
- Проверка закрытия: signatures/implementers/callers/fixtures согласованы, каждый необходимый path
  разрешён; valid control создаёт доказанную identity, negative control не обходит owner checks.
  На повторном 03 достаточно непротиворечивого контракта и inventory; compile/test — на execution.

### VER-004 — Повтор после revalidation не имеет определённого владельца и бюджета

- Статус: OPEN.
- Severity: MAJOR.
- Тип: ARCH_GAP.
- Confidence: HIGH. Конкурентный контрпример — INFERRED; отсутствие общей baseline policy — CONFIRMED.
- Затронуто: FIX-005; REQ-CONC-003/004/006, REQ-DATA-011/015, REQ-ERR-004;
  AC-CONC-005/006/007/008, AC-DATA-012, AC-ERR-009;
  CON-CONC-001/002/003, CON-ERR-002, CON-TEST-002.
- Где: `constraints.md:934–940` задаёт общую writer preparation для CreateOrderRef/RecordEvidence/
  InsertOutcome и при изменившемся наборе candidates требует отменить transaction и повторить
  DB-операцию «в прежнем bounded policy». `constraints.md:1022–1029` различает post-RPC Critical
  и bounded trade insert retry; recovery не создаёт вторую retry петлю.
- Evidence — CONFIRMED: `internal/store/order_identity_store.go:49` (`inTx`) выполняет fn один раз
  и использует внешний GetTx без владения его lifecycle. `OrderStore.CreateOrderRef` использует этот
  inTx; `TradeStore.InsertOutcome` также не содержит собственного bounded loop.
  Реальный bounded insert retry находится у consumer в
  `internal/trading_robot/position/trade_apply.go:191` (`insertTradeWithRetry`), с attempts/base/cap
  из существующего recovery config. Он не является общей policy для RecordEvidence/CreateOrderRef.
  CHANGELOG t-34/task-9.6 явно отличает этот loop от gRPC-only brokerretry.
- Контрпример — INFERRED: разрешённый pre-lock resolution у writer A видит прежний набор;
  writer B сохраняет совместимое evidence до acquisition A; revalidation A обнаруживает новый набор.
  Требуется rollback/retry. Для самостоятельного RecordEvidence и post-RPC CreateOrderRef не указано,
  какой caller повторяет операцию, сколько раз и какой outcome получает при исчерпании. Для WithTx
  внешний caller мог уже выполнить другие записи: store не может независимо перезапустить только
  свой фрагмент, сохранив атомарность всей принятой transaction.
- Последствие: planner выбирает новый retry owner/budget, смешивает его с trade retry или трактует
  «повторяет» как обычную ошибку без повтора. Результаты при contention и владение rollback становятся
  неоднозначными; независимый commit прямо запрещён, повтор broker RPC также недопустим.
- Требуемая коррекция: определить исход именно этой ветки для own tx и WithTx, её владельца,
  источник/границы допустимого budget, cancellation/exhaustion и post-RPC classification, согласовав
  с неизменной CON-ERR-002. Если выбранный механизм исключает pre-lock candidate resolution/restart,
  явно зафиксировать этот механизм и убрать неприменимую ссылку на отсутствующую policy.
  Reviewer не назначает число попыток и не расширяет retry scope.
- Возврат: C/02, владелец transaction/error mechanism. Product semantics сохраняются.
- Проверка закрытия: детерминированный barrier seam покрывает изменение candidates; понятно,
  кто откатывает/повторяет всю операцию при own/accepted tx, какой итог видит caller и почему RPC
  не повторяется. Ветку можно декомпозировать без выбора policy на этапе E/04.

## 4. История findings

| ID | Предыдущий статус | Текущий статус | Закрывающая ревизия/evidence | Примечание |
|---|---|---|---|---|
| VER-001 | OPEN MAJOR в r1; RESOLVED в r2 | RESOLVED | REQ 3 / AC 3 / CON 5, сохранено CON 6; DEC-009 | Unknown raw не получает вымышленный typed alias; RISK-008 сохранён |
| VER-002 | OPEN MINOR в r2 | RESOLVED | CON 6, CON-DATA-013:813–825 | Обе неразличимые H1/H2 получают одинаковый refusal; совпадает с AC-ERR-014 |
| VER-003 | — | OPEN MAJOR | Текущая r3, inputs 3/3/6 | Change surface прямого test consumer |
| VER-004 | — | OPEN MAJOR | Текущая r3, inputs 3/3/6 | Owner/budget revalidation retry |

### 4.1. Сохранённая история r1/r2

Записи ниже сохранены из r2 как историческое evidence; старые line numbers, OPEN, READY и условия
проверок не являются текущим verdict. Актуальные статусы указаны выше. Закрытие VER-001 относится
к контракту DEC-009, не к успешной реализации unknown guards. Закрытие VER-002 подтверждено r6.

<details>
<summary>VER-002: исходная запись r2</summary>

### VER-002 — Устаревшая фраза об oracle H1/H2 в CON-DATA-013

- Статус: OPEN.
- Severity: MINOR.
- Тип: AC_GAP.
- Confidence: HIGH.
- Затронуто: DEC-009; REQ-REC-008, REQ-ERR-006; AC-EDGE-009, AC-ERR-014;
  CON-DATA-013, CON-TEST-003.
- Где: `constraints.md:699`, внутри активного CON-DATA-013: «поздняя пара O=Y/E=X должна
  различаться по допустимому эффекту».
- Evidence — CONFIRMED: `constraints.md:705` прямо предписывает одинаковый отказ для одинаковых
  сохранённых inputs H1/H2; то же задают REQ-ERR-006, AC-ERR-014 и CON-TEST-003. В старом
  CON-DATA-012 фраза относилась к ещё не разрешённому BLOCKER-002.
- Контрпример: автор теста копирует только старую фразу и ожидает разные outcomes от одинаковых
  raw=X/NULL и входного O=Y/E=X, хотя происхождение raw после старого writer неразличимо.
- Последствие: локально вводящее в заблуждение описание fixture. Семантика и архитектура не остаются
  на выбор: по действующим REQ/AC, ADR-010 и явному уточнению CON-DATA-013 обе истории получают
  `ErrLegacyIdentityUnresolved`, без linking, нового факта и apply. Coverage присутствует в AC-ERR-014.
- Почему не блокирует plan: oracle не требуется изобретать или выбирать между допустимыми продуктовымии
  вариантами; разные эффекты запрещены утверждённым DEC-009 и явно исключены следующим абзацем.
  Изменение — удаление остатка прежнего тестового описания, без дельты semantics/owner/seam/artifacts.
- Требуемая коррекция: заменить устаревшую фразу указанием одинакового отказа H1/H2; различие с
  восстановимым typed E оставить отдельной fixture AC-REC-007. Исторический tombstone не переписывать.
- Возврат: этап 02, владелец constraints; редакционная правка, не обязательный возврат до планирования.
- Проверка закрытия: активный CON-DATA-013 больше не требует разных outcomes H1/H2; его oracle
  совпадает с AC-ERR-014 и CON-TEST-003. Проверяемый контракт остаётся неизменным.


</details>

### 4.2. VER-001: evidence и исходная запись


CONFIRMED: исторический `41f7a98:internal/trading_robot/executor/executor.go:persistOrder/orderIDOf`
писал O либо fallback E в одно поле. Историческая migration exec_id добавляла nullable TEXT без backfill.
Fixture `order_store_exec_id_test.go:TestOrderStore_GetOrderByID_MatchesEitherID` также моделирует
старый fallback. Эти факты не отменены DEC-009; они объясняют необходимость ограничения.

TARGET, проверка согласованности новых документов:

| Контрпример / путь | Действующий контракт и seam | Результат |
|---|---|---|
| H1: Place(E=X); H2: Place(O=X,E=Z); сохранено одинаковое raw=X/NULL | CON-DATA-013 сохраняет source и отдельную identity с обоими aliases NULL; AC-EDGE-009 воспроизводит writer → nullable migration → D3 | PASS; редакционная фраза — VER-002 |
| Тот же raw с empty вместо SQL NULL | Отдельная fixture, source NULL/empty сохраняются без ложного grouping | PASS |
| Поздняя O/E пара при нуле либо одном typed candidate | CheckLegacyIdentity до lookup/not-found/comment/evidence/CreateOrder/trade; AC-ERR-014 | PASS |
| Попытка создать второй факт двумя соединениями | Immutable marker, проверки в write transaction, AC-CONC-010 и свежий reader после завершения | PASS |
| Restart и успешный broker snapshot при unknown истории активной позиции | CheckLegacyPosition, закрытый существующий reconciled, запрет all-success обхода и пересчёта неполных sums; AC-REC-008 | PASS |
| Прямой executor в обход facade | Persisted account/parents, CheckLegacyPosition до Place/PlaceRetry RPC; AC-ERR-015 | PASS |
| Уже состоявшийся RPC и отказ persistence | Сохраняется Critical → остановка своего робота, без нового Place; CON-ERR-002/003 и AC-ERR-009 | PASS |
| Доказанный legacy E/E, поздняя O/E, restart, O-only trade | AC-REC-007, OrderRef/KnownOrder, canonical UUID для entry/exit; неизвестный raw не подменяет эту fixture | PASS |
| Сироты и независимые позиции/accounts | Source-history доступна; exact replay не атрибутирует/не применяет; чужой account и независимая активная позиция не блокируются | PASS |
| Эксплуатационное последствие отказа | DEC-009/RISK-008 и AC-DOC-004; операторский preflight и контроль внешних обязательств, без force-ready/repair API | PASS |

Статус RESOLVED относится к дефекту спецификации, не к реализации. Нет утверждения, что unknown legacy
теперь можно автоматически восстановить: именно эта прежняя гарантия нормативно ограничена пользователем.

### 4.2. Исходная запись VER-001 из verification revision 1

Ниже сохранена исходная запись OPEN на входах 2/2/3 для истории evidence и прежних условий закрытия.
Её старые ссылки/статус не входят в текущие active coverage и счётчик OPEN. Текущий статус — в §4.

<details>
<summary>Историческое замечание VER-001, revision 1</summary>

### VER-001 — Отсутствие exec_id не доказывает тип legacy order_id

- Статус: OPEN.
- Severity: MAJOR.
- Тип: CODE_MISMATCH.
- Confidence: HIGH.
- Затронуто: EVD-006, EVD-009, EVD-016; DEC-008; REQ-DATA-006, REQ-DATA-010,
  REQ-REC-002, REQ-REC-003, REQ-REC-006; AC-REC-001, AC-EDGE-004, AC-EDGE-007,
  AC-DATA-015, AC-COMP-004; ADR-004, ADR-008; CON-DATA-007, CON-DATA-010,
  CON-DATA-011, CON-CONC-002, CON-ARCH-002, CON-TEST-002.
- Где: `constraints.md:468`, первая строка таблицы CON-DATA-011:
  `Непустой raw O, exec_id NULL/empty → kind=order, O=raw; неизвестен только E`.
  Название raw O уже предполагает тип, который сохранённое поле не доказывает.
- Evidence — CONFIRMED:
  1. `internal/store/order_store_exec_id_test.go:60–90`,
     `TestOrderStore_GetOrderByID_MatchesEitherID`, явно моделирует сохранение
     `order_id="exec-fallback-1"` при пустом exec_id; событие содержит настоящий
     O=`real-order-1`, E=`exec-fallback-1`. Fixture прочитана, не выполнена.
  2. В ancestor commit `41f7a98`, `internal/trading_robot/executor/executor.go`,
     `persistOrder` записывает `OrderID: orderIDOf(state)`; `orderIDOf` возвращает ExecId,
     если OrderId отсутствует. Исторические `finam_order.go` и `order_store.go` ещё не имеют exec_id.
     Это подтверждает происхождение fallback без опоры только на название теста.
  3. `migrations/20260916000001_add_finam_orders_exec_id.sql:7` добавляет
     `exec_id TEXT` без DEFAULT/backfill. У строки, записанной таким writer до миграции,
     появляется настоящий SQL NULL. Случай не ограничен пустой строкой из Go fixture.
- Контрпример — INFERRED из этих фактов и целевых алгоритмов:
  1. Старый Place возвращает только E=`exec-fallback-1`; writer сохраняет его в order_id.
  2. Добавление exec_id оставляет NULL. Строка имеет корректные существующие parents и исторические refs.
  3. По CON-DATA-011 новая миграция создаёт identity I1 с typed O=`exec-fallback-1`, без E.
  4. После миграции приходит доказанная пара O=`real-order-1`, E=`exec-fallback-1` той же заявки.
     Typed lookup не находит I1: у неё записан другой тип. По ветке «0 кандидатов» CON-CONC-002
     при валидной атрибуции получается I2, а без независимой атрибуции прежняя заявка не находится.
  5. После restart O-only trade находит I2, тогда как исторический entry/exit ref остался на I1.
     Истинный OrderId другой заявки, равный старому E, дополнительно создаёт ложного typed-кандидата.
- Последствие: при допустимой истории pre-exec_id writer migration сохраняет raw bytes, но приписывает
  им недоказанный тип; дальнейшая корреляция может раздвоить identity, потерять классификацию известных
  fills или дать ложный conflict/совпадение. CON-DATA-010 запрещает runtime lookup по source columns,
  а CON-CONC-002 не разрешает произвольное слияние различных canonical candidates. Поэтому последующее
  событие само по себе не исправляет ошибку. Это доказуемый контрпример, не заявление о production-инциденте.
- Требуемая коррекция: на этапе 02 пересмотреть доказательность legacy mapping, включая строки от writer
  до nullable-column migration; определить сохранение неизвестного типа и дальнейшую доказанную корреляцию
  с единой identity, сохранёнными source/ref и без автоматической атрибуции сирот. Согласовать migration,
  typed read-model, recovery и test seams. Конкретный механизм должен выбрать архитектор, не planner/reviewer.
  Одной заменой SQL NULL на empty или переименованием raw O проблема не закрывается.
- Возврат: этап 02, владелец constraints/архитектуры. Новый продуктовый выбор не нужен: сохранность legacy
  и запрет угадывать тип уже установлены requirements. Если коррекция меняет нормативный oracle AC,
  необходим возврат также на 01; добавление fixture для существующего сценария само по себе этого не требует.
- Проверка закрытия: новая constraints revision должна провести fixture старого writer через добавление
  nullable exec_id и D3 mapping, затем доказанную O/E пару, restart и O-only trade без comment.
  Отдельно проверить SQL NULL и empty, сохранность UUID/raw/refs, одну identity и корректную entry/exit
  classification; проверить cross-kind collision и отсутствие нового права применить orphan.
  На повторном этапе 03 достаточно доказуемого согласованного механизма/seam; запуск новых тестов относится
  к реализации. Закрытие — только после независимого чтения фактически исправленной ревизии.

</details>

## 5. Трассировка

### 5.1. Source → requirements

Proposal/review проверены как источники; требования являются нормативным входом. Прежние обещания
legacy recovery ограничены явным DEC-009, а не молчаливым решением reviewer. Историческое содержание
proposal не превращает снятые REQ/AC в активные. DEC-008 — пользовательский контракт, не доказательство
публичного API; повторное внешнее подтверждение не требуется.

| Source/EVD/DEC/ASM | REQ/scope/risk | Статус | Вывод |
|---|---|---|---|
| R1, Review 1/9/14, DEC-001/002/006 | REQ-INV-002/003/005; REQ-DATA-001/005/006/014; REQ-CONF-001/002/003; REQ-DOC-002 | PASS | Пара account/name, неизменный UUID, фиксированный legacy account и ручной handover перенесены |
| R2, Review 6/10, V2.6 | REQ-FUNC-009; REQ-DATA-002/003/004 | PASS | Process scope не заменяет проверку robot/run/position |
| R3, Review 3/7/8/15, V2.4/5/8, DEC-004/007 | REQ-FUNC-001/002/003/004/005/006/007/008; REQ-STATE-001/002/005; REQ-ERR-001/005 | PASS | Полнота источника, snapshot, validation-before-apply; missing config остаётся t-61 |
| R4, Review 11/12 | REQ-FUNC-010; REQ-CONC-005; REQ-STATE-003; REQ-DATA-015 | PASS | Согласованный состав и принятие внешней tx; admission repair не присвоен t-63 |
| R5, Review 4, V2.3/9 | REQ-FUNC-011/012; REQ-INV-004; REQ-SEC-001/002; REQ-REC-001; REQ-ERR-002 | PASS | Чужое событие/конфликт не обходится comment fallback |
| R6, Review 2/13, DEC-003 | REQ-CONC-002; REQ-OBS-001/002/004; REQ-COMP-001/002; REQ-DOC-001 | PASS | D1 и scopes DB gauges явно обязательны |
| R7, Review 5, V2.1/2/7, V3.1/2, DEC-005 | REQ-DATA-009/016/011/012; REQ-CONC-003/004/006; REQ-REC-007/008/004/005/009; REQ-COMP-004 | PASS | D3, NULL/empty, сироты, early/restart и content conflict не отложены |
| D3 ID, DEC-008, ASM-001 CLOSED, EVD-014 | REQ-DATA-016/013 | PASS | Источник 1:1 и стабильных typed keys — пользователь; не выдан за доказательство публичного API |
| EVD-001/002/003/004 | REQ-FUNC-001/003/004/006/007/008; REQ-CONC-001/002 | PASS | Исторический baseline EVD; текущие correction gaps bootstrap перечислены FIX-010/011 |
| EVD-005/006/007/009/016 | REQ-DATA-009/016/012; REQ-REC-007/008; REQ-ERR-002 | PASS | Исторический global/raw baseline; текущие typed primitives требуют FIX-002/003/004/008; closure VER-001 — §4 |
| EVD-008/012/013 | REQ-COMP-003; REQ-ERR-004/005; REQ-REC-009 | PASS | Prereplay, bounded retry t-34/t-37 и частичный decimal baseline отделены от target |
| EVD-010/011/015 | REQ-SEC-001; REQ-OBS-001/002/003/004; REQ-DOC-003 | PASS | Provenance адаптера, DB queries и устаревшие docs требуют заявленной дельты |
| ASM-002, V3.2, DEC-001 | REQ-DATA-006/007; REQ-REC-004/005 | PASS | Количество реальных сирот неизвестно; структурный preflight D1 без расследования принадлежности |
| Границы proposal и requirements §5/19 | t-36/41/48/50/53/55/56/57/58/59/61/62/64/65; RISK-001–007 | PASS | Соседние owners сохранены; t-53 raw inbox, t-58 placement/decimal, t-59 admission, t-65 status arbitration не включены |
| VER-001, BLOCKER-002, DEC-009 | REQ-DATA-016, REQ-REC-007/008/009, REQ-ERR-006, REQ-DOC-004, RISK-008 | PASS | Unknown history без guessed aliases; scoped refusal и операторский предел явно приняты |

### 5.2. Requirements → AC → constraints → change surface

Матрица независимо сверена с `Требования:` каждого активного AC; различий с constraints §19 нет.
PASS означает согласованность цепочки и архитектурную готовность вне найденных контрпримеров.
FAIL отмечает затронутую часть по VER-003/004, без изменения AC oracle. Группы S1–S8 раскрыты в §7;
143 inventory paths: 49 modify / 94 read-only в constraints §17 revision 6. Cross-cutting CON-OWN/TEST/PERF/SCOPE связаны с REQ/AC/skills.

| Requirement | Acceptance criteria | Constraints | Change surface | Статус |
|---|---|---|---|---|
| REQ-INV-001 | AC-HAPPY-002, AC-HAPPY-005, AC-EDGE-008, AC-REC-003, AC-OBS-001, AC-COMP-005, AC-SEC-004 | CON-ARCH-001, CON-LIFE-002, CON-SEC-001, CON-OBS-001 | S2, S3, S5, S8 | FAIL: VER-003 |
| REQ-INV-002 | AC-HAPPY-001, AC-STATE-005, AC-EDGE-006, AC-CONC-001, AC-CONC-002, AC-CONF-002 | CON-DATA-001, CON-CONF-001 | S2, S3, S5, S8 | PASS |
| REQ-INV-003 | AC-HAPPY-003, AC-STATE-005, AC-DATA-016 | CON-DATA-001, CON-DATA-002 | S2, S3, S5, S8 | FAIL: VER-003 |
| REQ-INV-004 | AC-HAPPY-004, AC-DATA-006, AC-DATA-009, AC-ERR-006, AC-ERR-015, AC-SEC-001, AC-SEC-003, AC-SEC-005, AC-SEC-006 | CON-CONC-001, CON-SEC-001, CON-SEC-002, CON-DATA-003, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S2, S3, S5, S8 | PASS |
| REQ-INV-005 | AC-STATE-005, AC-DATA-010, AC-DATA-016, AC-CONC-009, AC-COMP-003 | CON-DATA-005, CON-COMP-001 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-001 | AC-HAPPY-002, AC-EDGE-002, AC-ERR-001 | CON-CONF-002 | S1, S8 | PASS |
| REQ-FUNC-002 | AC-EDGE-001, AC-ERR-001 | CON-CONF-002, CON-LIFE-001 | S1, S8 | PASS |
| REQ-FUNC-003 | AC-HAPPY-002, AC-ERR-002 | CON-CONF-002 | S1, S8 | PASS |
| REQ-FUNC-004 | AC-HAPPY-002, AC-ERR-004, AC-ERR-013 | CON-CONF-002, CON-LIFE-001 | S1, S8 | PASS |
| REQ-FUNC-005 | AC-HAPPY-002, AC-ERR-003 | CON-CONF-002 | S1, S8 | PASS |
| REQ-FUNC-006 | AC-HAPPY-001, AC-STATE-001, AC-EDGE-008, AC-CONC-001 | CON-DATA-001, CON-ARCH-001 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-007 | AC-HAPPY-005, AC-STATE-004 | CON-DATA-009, CON-LIFE-002 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-008 | AC-STATE-004, AC-COMP-005, AC-SEC-003, AC-SEC-004 | CON-CONC-001, CON-LIFE-002 | S2, S3, S5, S8 | FAIL: VER-003 |
| REQ-FUNC-009 | AC-HAPPY-003, AC-SEC-005 | CON-SEC-002 | S3, S4, S8 | FAIL: VER-003 |
| REQ-FUNC-010 | AC-HAPPY-005, AC-STATE-006, AC-DATA-011, AC-EDGE-003, AC-CONC-004 | CON-DATA-009 | S2, S3, S5, S8 | PASS |
| REQ-FUNC-011 | AC-HAPPY-004, AC-SEC-006, AC-NFR-002 | CON-SEC-001, CON-OWN-001, CON-DATA-007, CON-PERF-001 | S3, S4, S5, S8 | PASS |
| REQ-FUNC-012 | AC-HAPPY-004, AC-EDGE-005, AC-ERR-006, AC-ERR-008 | CON-DATA-007, CON-ERR-001 | S3, S4, S5, S8 | PASS |
| REQ-STATE-001 | AC-STATE-001, AC-STATE-002, AC-CONC-003 | CON-DATA-001 | S2, S3, S5, S8 | PASS |
| REQ-STATE-002 | AC-STATE-003, AC-STATE-004, AC-ERR-005 | CON-LIFE-002, CON-ERR-001 | S2, S3, S5, S8 | PASS |
| REQ-STATE-003 | AC-STATE-006, AC-DATA-011, AC-CONC-004 | CON-DATA-009 | S2, S3, S5, S8 | PASS |
| REQ-STATE-004 | AC-STATE-005, AC-DOC-002 | CON-DATA-001, CON-DOC-001 | S2, S3, S5, S8 | PASS |
| REQ-STATE-005 | AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-DOC-002 | CON-CONF-002, CON-LIFE-002, CON-DOC-001 | S2, S3, S5, S8 | PASS |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002, AC-CONC-003 | CON-DATA-001 | S2, S3, S5, S8 | PASS |
| REQ-CONC-002 | AC-DATA-006, AC-DATA-009, AC-DATA-012, AC-CONC-009, AC-SEC-003 | CON-CONC-001, CON-DATA-005 | S2, S3, S5, S8 | FAIL: VER-004 |
| REQ-CONC-003 | AC-CONC-005, AC-CONC-006, AC-CONC-010 | CON-CONC-002, CON-DATA-007, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | FAIL: VER-004 |
| REQ-CONC-004 | AC-CONC-005, AC-CONC-006, AC-CONC-010, AC-ERR-007 | CON-CONC-002, CON-ERR-001, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | FAIL: VER-004 |
| REQ-CONC-005 | AC-CONC-004 | CON-DATA-009 | S2, S3, S5, S8 | PASS |
| REQ-CONC-006 | AC-CONC-007, AC-CONC-008 | CON-DATA-008, CON-CONC-002 | S3, S4, S5, S8 | FAIL: VER-004 |
| REQ-DATA-001 | AC-HAPPY-001, AC-DATA-001, AC-DATA-016, AC-DATA-017, AC-CONF-004 | CON-DATA-001, CON-DATA-004 | S2, S3, S5, S8 | PASS |
| REQ-DATA-002 | AC-HAPPY-003, AC-DATA-005, AC-DATA-008, AC-REC-003, AC-CONF-001 | CON-ARCH-001, CON-DATA-002, CON-DATA-003 | S3, S4, S5, S8 | FAIL: VER-003 |
| REQ-DATA-003 | AC-DATA-006, AC-DATA-007, AC-DATA-016 | CON-DATA-002 | S2, S3, S5, S8 | PASS |
| REQ-DATA-004 | AC-DATA-007, AC-DATA-009, AC-REC-006 | CON-DATA-003, CON-CONC-001 | S3, S4, S5, S8 | PASS |
| REQ-DATA-005 | AC-DATA-001, AC-DATA-002 | CON-DATA-004 | S3, S4, S5, S8 | PASS |
| REQ-DATA-006 | AC-DATA-001, AC-DATA-002, AC-EDGE-009, AC-REC-004 | CON-DATA-004, CON-DATA-003, CON-DATA-013 | S3, S4, S5, S8 | PASS |
| REQ-DATA-007 | AC-DATA-003, AC-COMP-002 | CON-DATA-004, CON-DATA-013 | S3, S4, S5, S8 | PASS |
| REQ-DATA-008 | AC-DATA-004, AC-DATA-017 | CON-DATA-004, CON-DATA-001 | S3, S4, S5, S8 | PASS |
| REQ-DATA-009 | AC-DATA-008, AC-EDGE-007, AC-COMP-005, AC-SEC-004 | CON-ARCH-001, CON-DATA-006, CON-DATA-007, CON-DATA-008, CON-DATA-010 | S3, S4, S5, S8 | FAIL: VER-003 |
| REQ-DATA-016 | AC-DATA-015, AC-EDGE-009, AC-EDGE-007, AC-CONC-005, AC-REC-007, AC-REC-002, AC-ERR-007, AC-ERR-014 | CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ARCH-002, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | FAIL: VER-003, VER-004 |
| REQ-DATA-011 | AC-CONC-005, AC-REC-002 | CON-DATA-007, CON-CONC-002, CON-DATA-010 | S3, S4, S5, S8 | FAIL: VER-004 |
| REQ-DATA-012 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-CONC-008 | CON-DATA-008, CON-CONC-002, CON-DATA-010 | S3, S4, S5, S8 | FAIL: VER-004 |
| REQ-DATA-013 | AC-DATA-015 | CON-DATA-006 | S3, S4, S5, S8 | FAIL: VER-003 |
| REQ-DATA-014 | AC-DATA-010, AC-DATA-011, AC-CONC-009 | CON-DATA-005 | S2, S3, S5, S8 | PASS |
| REQ-DATA-015 | AC-DATA-012 | CON-CONC-001 | S3, S4, S5, S8 | FAIL: VER-004 |
| REQ-REC-001 | AC-REC-003, AC-COMP-005, AC-SEC-001, AC-SEC-002 | CON-SEC-001, CON-ARCH-001 | S3, S4, S8 | PASS |
| REQ-REC-007 | AC-REC-007, AC-REC-002 | CON-DATA-007, CON-ARCH-002, CON-DATA-010, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | FAIL: VER-003 |
| REQ-REC-008 | AC-EDGE-009, AC-EDGE-005, AC-REC-008, AC-ERR-014, AC-DOC-004 | CON-DATA-007, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-REC-004 | AC-REC-004, AC-REC-005 | CON-DATA-003, CON-DATA-008, CON-DATA-013 | S3, S4, S5, S8 | PASS |
| REQ-REC-005 | AC-REC-005, AC-REC-006 | CON-DATA-003, CON-ERR-001 | S3, S4, S5, S8 | PASS |
| REQ-REC-009 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-REC-007, AC-REC-004, AC-REC-008, AC-COMP-004 | CON-DATA-008, CON-ARCH-002, CON-DATA-010, CON-DATA-013, CON-ERR-003, CON-TEST-003 | S3, S4, S5, S8 | FAIL: VER-003, VER-004 |
| REQ-ERR-001 | AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013 | CON-CONF-002, CON-LIFE-001 | S1, S8 | PASS |
| REQ-ERR-002 | AC-DATA-014, AC-EDGE-007, AC-CONC-006, AC-CONC-008, AC-REC-005, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-014, AC-SEC-006 | CON-ERR-001, CON-DATA-007, CON-DATA-008 | S3, S4, S5, S8 | FAIL: VER-004 |
| REQ-ERR-003 | AC-DATA-013, AC-ERR-008, AC-SEC-004 | CON-CONC-001, CON-ERR-001 | S3, S4, S5, S8 | FAIL: VER-003 |
| REQ-ERR-004 | AC-ERR-009, AC-ERR-010, AC-ERR-011, AC-ERR-012 | CON-ERR-002 | S3, S4, S5, S8 | FAIL: VER-004 |
| REQ-ERR-005 | AC-ERR-005, AC-ERR-012, AC-ERR-013 | CON-LIFE-001, CON-LIFE-002, CON-ERR-002 | S1, S8 | PASS |
| REQ-ERR-006 | AC-CONC-010, AC-REC-008, AC-ERR-014, AC-ERR-015, AC-DOC-004 | CON-ERR-003, CON-DATA-013, CON-TEST-003 | S3, S4, S5, S8 | PASS |
| REQ-CONF-001 | AC-DATA-005, AC-ERR-002, AC-CONF-001, AC-CONF-006 | CON-CONF-001, CON-CONF-002 | S1, S8 | PASS |
| REQ-CONF-002 | AC-DATA-005, AC-CONF-002, AC-CONF-003 | CON-CONF-001 | S1, S8 | PASS |
| REQ-CONF-003 | AC-EDGE-006, AC-CONF-004, AC-CONF-005 | CON-CONF-001, CON-DATA-001 | S1, S8 | PASS |
| REQ-CONF-004 | AC-HAPPY-002, AC-EDGE-002, AC-CONF-001, AC-SEC-003, AC-SEC-005 | CON-CONF-002, CON-SEC-002, CON-LIFE-002 | S1, S8 | PASS |
| REQ-CONF-005 | AC-CONF-006 | CON-CONF-001, CON-DOC-001 | S1, S8 | PASS |
| REQ-OBS-001 | AC-OBS-001, AC-OBS-002 | CON-OBS-001 | S6, S8 | PASS |
| REQ-OBS-002 | AC-OBS-003, AC-OBS-005 | CON-OBS-001 | S6, S8 | PASS |
| REQ-OBS-003 | AC-EDGE-001, AC-OBS-004, AC-SEC-007 | CON-OBS-002 | S6, S8 | PASS |
| REQ-OBS-004 | AC-OBS-001, AC-OBS-002, AC-OBS-005, AC-SEC-007, AC-DOC-003 | CON-OBS-001, CON-OBS-002, CON-DOC-001 | S6, S8 | PASS |
| REQ-SEC-001 | AC-SEC-001, AC-SEC-002 | CON-SEC-001 | S3, S4, S8 | PASS |
| REQ-SEC-002 | AC-OBS-004, AC-SEC-003, AC-SEC-004, AC-SEC-005, AC-SEC-007 | CON-SEC-002, CON-CONC-001, CON-OBS-002 | S3, S4, S8 | FAIL: VER-003 |
| REQ-NFR-001 | AC-HAPPY-005, AC-SEC-006, AC-NFR-001, AC-NFR-002 | CON-PERF-001, CON-CONC-003 | S3, S4, S5, S8 | PASS |
| REQ-COMP-001 | AC-DATA-001, AC-DATA-003, AC-COMP-001, AC-COMP-002, AC-DOC-001 | CON-COMP-001, CON-DATA-004 | S3, S4, S5, S7, S8 | PASS |
| REQ-COMP-002 | AC-COMP-003, AC-DOC-001 | CON-COMP-001 | S3, S4, S5, S7, S8 | PASS |
| REQ-COMP-003 | AC-HAPPY-003, AC-STATE-002, AC-ERR-009, AC-OBS-005, AC-COMP-004 | CON-SCOPE-001, CON-DATA-008, CON-ERR-002, CON-ARCH-002 | S3, S4, S5, S7, S8 | FAIL: VER-003, VER-004 |
| REQ-COMP-004 | AC-COMP-005, AC-DOC-003 | CON-TEST-001, CON-SEC-001, CON-SCOPE-001 | S3, S4, S5, S7, S8 | PASS |
| REQ-DOC-001 | AC-COMP-001, AC-COMP-002, AC-DOC-001 | CON-DOC-001, CON-COMP-001 | S7, S8 | PASS |
| REQ-DOC-002 | AC-DOC-002 | CON-DOC-001, CON-LIFE-002 | S7, S8 | PASS |
| REQ-DOC-003 | AC-CONF-006, AC-DOC-003 | CON-DOC-001, CON-SCOPE-001 | S7, S8 | PASS |
| REQ-DOC-004 | AC-DOC-004 | CON-DOC-001, CON-ERR-003 | S7, S8 | PASS |

### 5.3. Проверяемость AC

У каждого активного AC есть preconditions, trigger, положительный и запрещённый эффект.
Oracle — его «ТОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН», а не существование названного метода. Негативные fixtures имеют
валидную контрольную операцию; migration fixtures строятся до новых ограничений. Снимки проверяются
после commit/rollback; перезапуск создаёт новые компоненты. Barriers/clock задают порядок, timeout —
страховка, `-race` не заменяет oracle. Counts вычисляются из fixture, decimal equality/max проверяются
независимо от SQL; новые формулы/точность цены не вводятся. Runtime-тесты этой reviewer-сессии NOT_RUN. FIX-001 и CON-TEST-002 r6 задают реальный
production assembly/dependency bundle, controlled waits и проверку effects; старые имена тестов
не считаются evidence. FAIL готовности отдельных строк относится к §3, а не к новому AC_GAP.

| AC | Уровень | Достижимый seam / evidence будущего теста | Готовность |
|---|---|---|---|
| AC-HAPPY-001 — Повторная регистрация пары | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-HAPPY-002 — Bootstrap применяет выбранный проверенный набор | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-HAPPY-003 — Явный account команды открытия и закрытия | component | fake dependencies и реальные callers; spies effects/cleanup | FAIL: VER-003 |
| AC-HAPPY-004 — Ранний известный факт до runner | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-HAPPY-005 — Scoped реестр и число роботов | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-STATE-001 — Seed сохраняет запрет запуска | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-STATE-002 — Восстановление terminated сохраняется | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-STATE-003 — Исчезнувший UUID не стартует из intent | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-STATE-004 — Актуальный запрет отменяет отложенный запуск | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-STATE-005 — Смена account/name создаёт отдельную identity | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-STATE-006 — Статус не меняет членство | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-001 — Backfill четырёх таблиц | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-002 — Миграция сохраняет сирот | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-003 — Противоречащие существующие связи блокируют миграцию | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-004 — Повтор мигратора не переназначает новые данные | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-005 — Обязательный account без default | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-006 — Прямая запись позиции с неверным владельцем | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-007 — Свой старый run допустим | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-008 — Account сохраняется при записи и чтении фактов | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-009 — Прямой order/trade write не обходит владельцев | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-010 — Удаление робота с историей запрещено | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-011 — Удаление пустого своего робота | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-012 — Rollback принятой внешней транзакции | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | FAIL: VER-004 |
| AC-DATA-013 — Совместимый повтор сделки | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-DATA-014 — Противоречащий повтор сделки | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-DATA-015 — Принятый контракт broker IDs | static, contract | DTO/validator/adapter, точный outcome и запрет эффекта; сверка документа/config/schema с нормативным контрактом | FAIL: VER-003 |
| AC-DATA-016 — Сохранённый account неизменен | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-DATA-017 — Уникальность пары сохраняется при смене схемы | store-integration, static | testdb: реальные ограничения, commit/rollback, независимый reader; сверка документа/config/schema с нормативным контрактом | PASS |
| AC-EDGE-001 — Достоверно пустой источник | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-EDGE-002 — Источник содержит только чужие конфиги | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-EDGE-003 — Пустой счёт | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-EDGE-009 — Legacy NULL/empty сохраняется без присвоения типа | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; pre-exec_id writer H1/H2; настоящие SQL NULL/empty | PASS |
| AC-EDGE-005 — Событие без обоих ID | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-EDGE-006 — Совпадающее отображение не объединяет пары | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-EDGE-007 — Равные строки разных типов broker ID | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-EDGE-008 — Имя есть только на другом счёте | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-CONC-001 — Одновременная регистрация одной пары | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-002 — Одно имя на разных счетах | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-003 — Stop между чтением и регистрацией | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-004 — Список и count одного снимка | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-005 — Совместимые IDs из live/recovery/create | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | FAIL: VER-004 |
| AC-CONC-006 — Конкурентные противоречащие связи | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | FAIL: VER-004 |
| AC-CONC-007 — Конкурентные совместимые trade replay | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | FAIL: VER-004 |
| AC-CONC-008 — Конкурентные trade content conflicts | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | FAIL: VER-004 |
| AC-CONC-009 — Delete пересекается с появлением истории | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-CONC-010 — Конкурентные вызовы не обходят unknown legacy guard | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; barriers независимых соединений; оба порядка | PASS |
| AC-REC-007 — Legacy с доказанным E, stream(O,E), restart | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup; durable boundary; новый экземпляр без maps | FAIL: VER-003 |
| AC-REC-002 — Ранняя связь переживает crash до persistOrder | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup; durable boundary; новый экземпляр без maps | PASS |
| AC-REC-003 — Light/heavy recovery ограничены счётом | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-REC-004 — Чтение и точный replay сироты | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-REC-005 — Изменённая сирота не является точным повтором | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-REC-006 — Новый INSERT не получает legacy привилегию | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-REC-008 — Unknown legacy не снимает гейт восстановления | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup; повтор snapshot/restart; A blocked/B proceeds; aggregates неизменны | PASS |
| AC-ERR-001 — Ошибки источника блокируют bootstrap | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-002 — Полная проверка выбранных конфигов до записи | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-003 — Конфликт двух определений одной пары | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-004 — Ошибка регистрации после валидации | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-005 — Ошибка чтения не доказывает удаление | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-ERR-006 — Comment противоречит локальной заявке | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-007 — Неоднозначный ID не обходится fallback | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-008 — Lookup outage не подменяется not-found | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-009 — Order persistence падает после успешного RPC | component | fake dependencies и реальные callers; spies effects/cleanup | FAIL: VER-004 |
| AC-ERR-010 — Transient trade persist восстанавливается в бюджете | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-011 — Исчерпание trade persistence вызывает реальный stop | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-012 — Cancellation во время retry | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-013 — Исправленный набор проходит новую полную проверку | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-ERR-014 — Совпадение typed ID с unknown raw не доказывает связь | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup; 0/1 typed candidate; no fallback/no insert/no retry | PASS |
| AC-ERR-015 — Прямой executor не обходит unknown legacy | component | fake dependencies и реальные callers; spies effects/cleanup; прямой executor open/close; RPC count=0 | PASS |
| AC-CONF-001 — Нет неявного account | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-002 — Account остаётся непрозрачной строкой | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-003 — Пробельный account запрещён | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-004 — Границы локального name | contract, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-005 — Невалидное name отклоняется | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-CONF-006 — Обновление поставляемых robot YAML | static, contract | DTO/validator/adapter, точный outcome и запрет эффекта; сверка документа/config/schema с нормативным контрактом | PASS |
| AC-OBS-001 — Раздельные DB gauges | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | PASS |
| AC-OBS-002 — Исчезнувшее состояние не остаётся в gauge | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-OBS-003 — Ошибка сбора и восстановление db_up | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-OBS-004 — Диагностика не подменяет исход | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-OBS-005 — Опубликованный metric contract и очистка | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-COMP-001 — Репетиция окна внедрения D1 | e2e-offline | изолированная test DB, fake broker, offline assembly/runbook | PASS |
| AC-COMP-002 — Неуспешная проверка запрещает запуск | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-COMP-003 — Небезопасный rollback отклоняется | store-integration, static | testdb: реальные ограничения, commit/rollback, независимый reader; сверка документа/config/schema с нормативным контрактом | PASS |
| AC-COMP-004 — Decimal и trade-агрегаты не регрессируют | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup | FAIL: VER-003 |
| AC-COMP-005 — Два одноаккаунтных процесса с общей БД | e2e-offline | изолированная test DB, fake broker, offline assembly/runbook | PASS |
| AC-SEC-001 — Чужой account в broker payload | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-SEC-002 — Account отсутствует в допустимой форме события | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-SEC-003 — Поддельный read-model не даёт право на acquire | component, store-integration | testdb: реальные ограничения, commit/rollback, независимый reader; fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-SEC-004 — Все прямые записи ограничены account | store-integration | testdb: реальные ограничения, commit/rollback, независимый reader | FAIL: VER-003 |
| AC-SEC-005 — Несогласованная команда не доходит до брокера | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-SEC-006 — Отвергнутое событие не создаёт состояние | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-SEC-007 — Секреты не попадают в диагностику account | contract | DTO/validator/adapter, точный outcome и запрет эффекта | PASS |
| AC-NFR-001 — Ожидание одного робота не вводит глобальную очередь | component | fake dependencies и реальные callers; spies effects/cleanup | PASS |
| AC-NFR-002 — Поток отвергнутых событий не плодит сегменты | unit | локальный fake/clock, наблюдаемое состояние | PASS |
| AC-DOC-001 — Полный runbook D1 | static | сверка документа/config/schema с нормативным контрактом | PASS |
| AC-DOC-002 — Ручной перенос по D4 и граница t-61 | static | сверка документа/config/schema с нормативным контрактом | PASS |
| AC-DOC-003 — Документы соответствуют новой identity | static | сверка документа/config/schema с нормативным контрактом | PASS |
| AC-DOC-004 — Runbook объясняет неполноту legacy recovery | static | сверка документа/config/schema с нормативным контрактом | PASS |


## 6. Проверка baseline и реализуемости

Ниже CONFIRMED относится к inspected checkout, TARGET — к correction r6. PASS не закрывает FVER.

| Поток / предпосылка | Code evidence | Вид вывода | Результат |
|---|---|---|---|
| Source → immutable snapshot → seed → start → cleanup/diagnostics | `robot_config_set.go`, `di/robot_process.go:SeedRobots/Start/Close`, `cmd/trading_robot/main.go` | CONFIRMED: boundaries уже существуют; TARGET ReadDir/error seam, diagnostics в snapshot до empty return | PASS: CON-CONF-002/LIFE-001/OBS-002 и FIX-010/011 задают owner, effect order и fake source |
| Live/snapshot → account validation → attribution → evidence → segment/apply | `position/order_apply.go:applyOrderEvent`, `trade_apply.go:attributeTrade/applyTrade`, `order_identity_store.go:LookupOrderRef/RecordEvidence` | CONFIRMED: текущие comment-first/log-and-drop и ранний segment объясняют FIX-002; TARGET все независимые O/E/local/comment evidence до эффектов | PASS: r6 задаёт общий outcome и caller handling; не объявлено уже исправленным |
| Command → pre-RPC guard → RPC → persist → result → position transition/audit | `executor/executor.go`, `position/facade.go`, `store/position_store.go:MarkOpen/ClosePosition/MarkClosingRef` | CONFIRMED: raw transitions и отдельный ref path; TARGET обязательный typed ref и атомарная запись | FAIL: нормативный контракт понятен, но fixture consumer исключён из modify — VER-003 |
| Early evidence без payload → KnownOrder → restart → canonical close/fills | `order_identity_store.go:KnownOrder/ListKnownOrders`, `order_store.go:GetOrderByID/GetOrdersByPositionID`, `book_recovery.go:mergeLocalOrdersByPositionID`, `trade_apply.go:computeTradeLens` | CONFIRMED: payload-centric reads и raw consumers; TARGET nullable metadata, decimal fill и UUID comparisons без синтетических финансовых полей | PASS по механизму FIX-003; совместимость переходов отдельно FAIL VER-003 |
| Unknown source/refs → refusal → facade/recovery → gate → direct executor | `CheckLegacyIdentity/CheckLegacyPosition`, `book_recovery.go:RestorePositions/LoadHeld`, `facade.go`, `order_apply.go:ReconcileFromOrders`, `trade_apply.go` | TARGET: source marker + refs-only guard, per-position incomplete outcome, gate не снимается account snapshot, refusal не вызывает process fatal | PASS: CON-DATA-013/ERR-003 указывает реальных callers и точку classification до retry/AsyncBus |
| Trade → exact/source replay → content arbitration → retry/apply → recalc | `finam_trade.go:InsertOutcome`, `trade_apply.go:insertTradeWithRetry/recalcPosition` | CONFIRMED: parent validation до exact replay и переписывание symbol; TARGET source replay до новых parents, immutable comparison, single apply, canonical lens | PASS: FIX-002/003/006 задают механизм; DB revalidation policy отдельно FAIL VER-004 |
| Concurrent early/create/trade → key locks → parents → identity/payload/trade → commit/recovery | `account_scope.go:lockRobotScope`, `order_identity_store.go:inTx/recordEvidenceDB`, `order_store.go:CreateOrderRef`, `finam_trade.go:InsertOutcome` | CONFIRMED: разные lock entrypoints; TARGET общая preparation и единый порядок, без nested acquisition/commit | FAIL: порядок определён, ветка changed candidates не имеет полного retry owner/budget — VER-004 |
| D1 graph validation → D3 evidence groups → source/primary/ref preservation → guards → rollout | `migrations/20261001000001_t63_account_identity.sql`, `20261001000002_t63_broker_identity.sql` | CONFIRMED: D1 неполные parent edges, D3 DISTINCT ON primary до полного evidence; TARGET FIX-007/008, per-source unknown marker, max fill и true O отдельно от source | PASS: r6 задаёт full group arbitration и preflight/refusal до writes; modification разрешена для невыпущенных migrations |
| Direct SetPositionID/ref transition → owner check → atomic refs/audit | `order_store.go:SetPositionID`, `position_store.go:transition/MarkClosingRef/RevertClosing` | TARGET persisted account/robot/position guards, текущий ref очищается целиком, audit history неизменна | PASS механизма FIX-009; полный caller surface FAIL VER-003 |
| Registry/snapshot/restart/metrics → scoped query → empty/error → cleanup/re-arm | `robot_store.go`, `robot_run_store.go`, `supervisor/supervisor.go`, `monitoring/metrics.go` | TARGET сохраняет существующие account guards и неизменные metric names/types/labels | PASS: correction не вводит иной owner, labels или redesign; проверка реализации остаётся новому 06 |

Store integration использует только `internal/testdb.URL(t)` и изолированные `*_test` БД. Offline assembly
по CON-LIFE-001 получает dependency bundle вместо production Container с live feeds. Реальные book,
executor, bus, reducer, supervisor/runner/run-manager остаются в assembly; fake ставится на внешний
источник. Callback exhaustion должен завершать реальный loop, а ручной cancel не подменяет oracle.
Этот seam достижим через разрешённые DI/main/provider/test paths; создание второго orchestration
сценария, не используемого production, не соответствует FIX-001.

## 11. Текущий повторный проход r4 (inputs 3/3/7)

### 11.1. Итог и границы

Повторная проверка подтверждает, что r7 устраняет две причины исходных findings: direct test consumer
теперь включён в `modify` surface с требованиями к persisted `OrderRef` fixture, а ветка
«candidate set changed → повтор DB operation» удалена. Однако в CON-CONC-003 осталось предшествующее
правило о разрешении parents до захвата locks; оно не согласовано с новым обязательным порядком
candidate lookup под advisory locks → parent locks. До разрешения этой неоднозначности нельзя механически
планировать writer preparation. Есть также локальное противоречие заголовка read-only части §17 с одной
строкой, переведённой в `modify`.

Формальный независимый verdict не выносится: по просьбе пользователя повторный анализ выполнен в той же
сессии, которая редактировала constraints r7. Технические closure notes по VER-003/004 являются
предварительной inspection, не заменяют независимую проверку. Итоговый статус `ТРЕБУЕТ ДОРАБОТКИ`
определяется открытым VER-005; планирование E/04 не готово.

### 11.2. Входы и ревизионная цепочка

| Артефакт | Статус | Ревизия | Результат |
|---|---|---:|---|
| requirements.md | ГОТОВО К ФОРМИРОВАНИЮ AC | 3 | PASS; SHA-256 совпадает с r3: `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca` |
| acceptance_criteria.md | ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | 3 | PASS; based_on requirements 3; SHA-256 совпадает с r3: `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08` |
| constraints.md | ГОТОВО К ВЕРИФИКАЦИИ | 7 | FAIL по VER-005; based_on requirements/AC 3/3 |
| fixes-and-updates.md | AWAITING_INDEPENDENT_VERIFICATION | 9 | A/B/C для FIX-012/013 записаны APPROVED; C указывает CON r7 и новый D |
| verification.md | ТРЕБУЕТ ДОРАБОТКИ | 4 | Текущий повторный проход; не независимый |

Активные ID пересчитаны по заголовкам: 75 REQ, 97 AC и 35 CON; tombstones остаются неактивными
(4 REQ, 2 AC, 2 CON) и не включены. Requirements/AC не изменились относительно принятого snapshot.
Plan/status/checkpoints и FVER остаются историей реализации/приёмки; новый correction plan отсутствует.

### 11.3. Текущие findings и closure прежних

| ID | Предыдущий статус | Текущий статус | Severity | Основание |
|---|---|---|---|---|
| VER-001 | RESOLVED | RESOLVED | — | DEC-009 и unknown legacy contract не менялись |
| VER-002 | RESOLVED | RESOLVED | — | CON-DATA-013 не менялся после r6 |
| VER-003 | OPEN | RESOLVED (inspection) | — | CON-ARCH-002/CON-TEST-002 и §17 теперь требуют typed refs/fixture и включают `robot_infra_store_test.go`; см. minor VER-006 |
| VER-004 | OPEN | RESOLVED (inspection) | — | CON-CONC-002/003 r7 запрещают retry по changed-candidate branch; обычная trade retry policy и post-RPC Critical сохранены |
| VER-005 | — | OPEN | MAJOR | CON-CONC-003 содержит неразрешённые активные формулировки о pre-lock разрешении parents и post-lock candidate lookup |
| VER-006 | — | OPEN | MINOR | В §17 action строки `robot_infra_store_test.go` конфликтует с вводным запретом modify для всей последующей read-only группы |

### VER-005 — Не согласован источник parent lock set для alias-only write

- Статус: OPEN; Severity: MAJOR; Тип: ARCH_GAP; Confidence: HIGH.
- Затронуто: FIX-013; REQ-CONC-003/004/006, REQ-DATA-011/015; AC-CONC-005/006/007/008, AC-DATA-012;
  CON-CONC-002/003, CON-ERR-002, CON-TEST-002.
- Где: `constraints.md:925–930` и `:946–956`; решение C описано в
  `fixes-and-updates.md:1138–1162`.
- Evidence — CONFIRMED: активный общий порядок `CON-CONC-003` говорит, что alias-only path сначала
  «после read разрешает parents», затем «захватывает locks и повторно проверяет identity». Новое правило
  r7 предписывает собрать typed keys, захватить их, выполнить candidate lookup под locks, а затем
  блокировать parents по `robot → run → position`; pre-lock inspection не определяет locked candidates.
- Контрпример — INFERRED: preflight видит identity/parent A; до захвата ключа другая транзакция
  меняет связь того же предъявленного alias; locked lookup возвращает другой candidate/parent B.
  Текст не говорит, запрещено ли использовать parent set из preflight, как вычисляется parent set после
  locked lookup и какое действие допустимо при несовпадении preflight/locked результата. Одновременно
  утверждение о стабильности candidate set начинает действовать только после захвата общего key lock.
- Последствие: planner может построить разные lock sets или использовать parent из незалоченного
  preflight, оставив writer без определённого безопасного пути при расхождении. Это повторно открывает
  часть VER-004 — не неопределённость retry budget, а порядок выбора/блокировки родителей.
- Требуемая коррекция: в 02 явно заменить/ограничить прежнюю фразу alias-only path. Зафиксировать, что
  для write decision и parent lock set используется только lookup после полного key-lock set; уточнить
  роль допустимого preflight и поведение при его расхождении с locked lookup в рамках выбранного r7
  no-retry механизма. Не вводить новый retry budget и не менять CON-ERR-002.
- Возврат: этап 02, владелец CON-CONC-002/003.
- Проверка закрытия: нет активного write-path, где pre-lock candidate/parent определяет lock set или
  остаётся неоговорённое расхождение; последовательность key locks → locked candidate lookup → exact
  orphan no-op либо parent locks → final row read/CAS однозначна для собственного tx и `WithTx`.

### VER-006 — Противоречие в §17 для FIX-012 path

- Статус: OPEN; Severity: MINOR; Тип: ARCH_GAP; Confidence: HIGH.
- Затронуто: FIX-012; CON-ARCH-002, CON-TEST-002; `constraints.md` §17.
- Где: вводный текст `constraints.md:1387–1389` требует сохранить все последующие paths за пределами
  correction write surface; строка `:1417` для `internal/store/robot_infra_store_test.go` одновременно
  задаёт action `изменить` и ссылается на FIX-012.
- Evidence — CONFIRMED: точная строка включена в инвентарь как modify, и counts сходятся к 50 modify /
  93 read-only; тот же path прямо назван обязательным modify в FIX-012 и в approval C.
- Контрпример: исполнитель следует вводному предложению раздела и считает запись файла запрещённой,
  хотя табличная строка и FIX-012 разрешают typed fixture migration.
- Последствие: локальная путаница при применении artifact gate; intended path/action и итоговые counts
  сами по себе однозначно показывают намерение C, поэтому finding не блокирует архитектурную декомпозицию.
- Требуемая коррекция: переместить строку в modify inventory либо явно оформить исключение в вводном
  тексте read-only группы.
- Возврат: этап 02, редактор change surface.
- Проверка закрытия: path находится только в одном разделе с непротиворечивым action; 50/93 inventory
  и FIX-012 mapping сохраняются.

### 11.4. Трассировка correction A/B/C и baseline

| Correction | REQ → AC | Изменение CON/surface | Проверка текущего результата |
|---|---|---|---|
| FIX-012 | REQ-DATA-016/REC-007/009/COMP-003/FUNC-008/DATA-009/ERR-003/INV-001/SEC-002 → AC-DATA-015/REC-007/COMP-004/SEC-004/HAPPY-003 | CON-ARCH-002/CON-TEST-002; §17 direct consumer | PASS на specification level: typed reference и persisted positive fixture заданы; path action есть. Исключение к общему read-only prose отмечено VER-006. |
| FIX-013 | REQ-CONC-003/004/006, DATA-011/012/015, ERR-004, NFR-001 → AC-CONC-005…008, DATA-012/013/014, ERR-009…012, NFR-001 | CON-CONC-002/003, CON-TEST-002; CON-ERR-002 NO_CHANGE | Частично PASS: retry budget ambiguity устранена, existing retry/RPC owner сохранены; parent lock source остаётся VER-005. |

Previous r3 inspection установила полное REQ→AC покрытие, отсутствие неизвестных AC и связь CON matrix;
текущий проход подтвердил неизменность requirements/AC по hashes и не нашёл новых ID/перенумерации.
Профили unaffected от C (lifecycle, config, observability, security, resource lifecycle, documentation)
сохранены как PASS inspection из r3; эта дельта их не меняет. Concurrency/persistence — FAIL по VER-005;
consumer/change surface — PASS по FIX-012 с редакционным VER-006. Это не runtime evidence.

Текущий checkout имеет HEAD `f7372ac837105dd6ec095d23d6e2670d5012870a` и большое число dirty/untracked
изменений. Ключевые symbols и call sites inspected в working tree, но он не принимается как утверждённая
реализация. Например, текущие `OrderIdentityStore.recordEvidenceDB`, `OrderStore.CreateOrderRef` и
`TradeStore.InsertOutcome` пока не реализуют общий r7 preparation/lock order; это TARGET для последующей
коррекции, а не finding отсутствия уже поставляемого поведения. Store tests/build, миграции, DB, broker
RPC и code generation не запускались.

### 11.5. Проверки и downstream impact

| Проверка | Результат | Граница |
|---|---|---|
| Revision/status/hash chain 3/3/7; journal r9 | INSPECTED PASS | Verification r3 устарела после CON r7 |
| Active ID/tombstone counts; FIX-012/013 mapping | INSPECTED PASS с findings | Counts не заменяют semantic review |
| §17 path/action count | 50 modify / 93 read-only; VER-006 MINOR | Всего 143 paths; missing path не выявлен в заявленном delta |
| Caller, transaction, key-lock и retry-owner inspection | INSPECTED; VER-005 MAJOR | Working tree dirty; не объявлен accepted implementation |
| Runtime validation, DB/migration/build/tests/live APIs | NOT_RUN | Этап 03; production DB/live broker запрещены |

Возврат: VER-005 → 02; VER-006 → 02 (редакционное уточнение). После фактической правки constraints требуется
новая независимая 03 с input 3/3/8 и отдельный approval перед E/04. Текущий отчёт r4 не является
независимым D и не даёт разрешения на plan/implementation. Plan r1, status/checkpoints, upstream docs,
код и journal в этом проходе не изменялись; записан только `verification.md`.

## 7. Аудит change surface и зависимостей

Статический inventory: **143 существующих пути: 49 modify, 94 read-only; отсутствующих 0**.
Это исправление существующей реализации: прежние create actions r5 не переносятся на r6.
Наличие файла не доказывает полноту consumers; именно отдельный caller audit выявил VER-003.

| Группа / опорные paths | Correction и consumers/ripple | Итог |
|---|---|---|
| S1: `internal/trading_robot/robot_config_set.go`, `internal/di/robot_process.go`, `cmd/trading_robot/main.go` и соответствующие tests | FIX-010/011 и offline builder: filesystem enumeration, snapshot diagnostics, apply/start/cleanup; config YAML уже существуют | PASS |
| S2: registry/run/supervisor и их tests из §17 | Существующие scoped membership/status/acquire/snapshot guards сохраняются, regression inspection без новой admission архитектуры | PASS |
| S3: `internal/store/position_store.go`, `position/{shared,book,facade}.go`, executor и fakes | Typed transitions/refs, обязательные interfaces; helpers/bench fakes включены | FAIL: direct caller `internal/store/robot_infra_store_test.go` остался read-only, VER-003 |
| S4: `internal/store/{account_scope,order_identity_store,order_store,finam_trade}.go`, `position/{order_apply,trade_apply,book_recovery,trade_recovery}.go` | Общая attribution/preparation, payloadless KnownOrder, canonical calculations, exact orphan replay/refusal propagation | Paths представлены; FAIL механизма retry по VER-004 |
| S5: две `migrations/2026100100000{1,2}_t63_*.sql` (точные paths в §6/constraints §17) | D1 all-owner preflight; D3 group evidence до primary selection, source marker/guards; без новых migration artifacts | PASS с записанным подтверждением отсутствия deployment вне test DB |
| S6: monitoring/metrics, alerts и четыре dashboards из inventory | Metric contract сохраняется; диагностика loader публикуется без новых high-cardinality labels | PASS нормативного scope; PromQL/runtime gauges не исполнялись |
| S7: docs/robot и config/robot/README из §17 | Modify только перечисленных correction docs, остальные read-only; D1/D4/DEC-009 и соседние owners сохраняются | PASS |
| S8: store/position/executor/DI/main/provider tests | Истинные production paths, barriers/controlled waits, full parents, independent reader, fresh instances; неизменные 97 AC | FAIL в части VER-003; retry seam требует VER-004; остальные seams определены CON-TEST-001/002/003 |

Создание new dependencies, generated RPC mocks или изменение внешнего сервиса не требуется.
Cross-account перенос, repair неизвестной истории, raw inbox/late attribution (t-53), placement attempts
и полный decimal repair (t-58), admission/account lock (t-59/t-36), missing-config policy (t-61),
status ordering (t-65) остаются у своих владельцев. Релевантные границы связанных proposals и
constraints §18 согласованы: t-63 предоставляет identity/scoping, но не объявляет завершёнными
эти механизмы. VER-004 относится к собственной DB-operation t-63, не требует включать t-59 admission.
Доказательств обязательной обратной зависимости от завершения соседних задач не найдено.

## 8. Профиль полноты и обязательные направления

| Аспект | Requirements / AC | Constraints | Итог |
|---|---|---|---|
| State/lifecycle | REQ-STATE-001–005, REQ-ERR-001/005; AC-STATE-001–006, AC-ERR-001/004/005/013 | CON-LIFE-001/002, CON-DATA-001/009 | PASS: owner/cleanup/empty-error и stale restart определены |
| Boundaries/time/NULL | REQ-CONF-001–005, REQ-REC-008; AC-CONF-001–006, AC-EDGE-001–003/005–009 | CON-CONF-001/002, CON-DATA-013 | PASS: unknown H1/H2, typed E, NULL/empty разделены |
| Concurrency/isolation | REQ-CONC-001–006; AC-CONC-001–010 | CON-CONC-001–003 | FAIL: VER-004; общий lock order сам по себе определён |
| Persistence/replay/crash | REQ-DATA-006/011/016, REQ-REC-004/005/007/008/009; AC-REC-002–008, AC-DATA-015 | CON-DATA-003/007/008/010/013, CON-ARCH-002 | FAIL: VER-003/004; migration/source and canonical ownership определены |
| Errors/retry/cancellation | REQ-ERR-001–006; AC-ERR-001–015 | CON-ERR-001–003 | FAIL: VER-004; scoped refusal и post-RPC Critical не смешиваются |
| Config/compatibility | REQ-CONF-001–005, REQ-COMP-001/002; AC-CONF-001–006, AC-COMP-001–003 | CON-CONF-001/002, CON-COMP-001 | PASS: immutable snapshot, D1/D3 maintenance order и safe downgrade refusal |
| Observability lifecycle | REQ-OBS-001–004; AC-OBS-001–005, AC-DOC-004 | CON-OBS-001/002, CON-ERR-003 | PASS: diagnostics имеют producer и publication до empty return; labels неизменны |
| Security/trust/account | REQ-INV-004, REQ-SEC-001/002; AC-SEC-001–007 | CON-SEC-001/002, CON-DATA-013 | PASS механизма guards; regression surface AC-SEC-004 ограничен VER-003 |
| Performance/resources | REQ-NFR-001; AC-NFR-001/002 | CON-PERF-001, CON-CONC-003 | FAIL в retry bounds VER-004; глобальная очередь и RPC под locks запрещены |
| Consumers/rollout/docs | REQ-COMP-003/004, REQ-DOC-001–004; AC-COMP-004/005, AC-DOC-001–004 | CON-ARCH-002, CON-TEST-002, CON-DOC-001 | FAIL: VER-003; rollout ownership определён |

| Обязательное направление 03 | Итог | Основание |
|---|---|---|
| Границы документов | FAIL | Два архитектурных решения пока остаются planner; requirements/AC не требуют нового поведения |
| Source → REQ | PASS | DEC-008/009 и accepted risk не потеряны; correction FIX связан с существующими REQ |
| REQ → AC | PASS | 75 активных REQ покрыты 97 AC, tombstones исключены |
| Проверяемость AC | FAIL по достижимости полного seam | Oracles определены; VER-003/004 мешают однозначной реализации отдельных строк §5.3 |
| REQ/AC → CON | FAIL по достаточности | Синтаксическая трассировка полна, mechanisms/surface — VER-003/004 |
| Реализуемость против checkout | FAIL | Конкретные direct calls и отсутствие общей bounded DB policy |
| Change surface/rollout/dependencies | FAIL по surface | VER-003; migration modification и границы соседних owners согласованы |
| Сквозные профили | FAIL | Независимые пробелы concurrency/retry и consumer compatibility |

N/A: новые timezones/latency SLA, capacity limits, authentication/rotation, runtime multi-account и
новые математические формулы — таких дельт нет в scope. Это не исключает проверку существующих
cancel/bounds, decimal preservation, isolation и lifecycle. Evidence «есть тест с нужным именем»
не признаётся oracle ни в одном профиле.

## 9. Проверки и evidence

| Проверка | INSPECTED / EXECUTED | Результат | Граница вывода |
|---|---|---|---|
| REQ/AC/CON, proposal/review, correction r5, прежняя verification | INSPECTED | Lineage PASS; два OPEN MAJOR | Независимая readiness, не новый final verification |
| VER-001/002 closure | INSPECTED | Оба RESOLVED | VER-001 — DEC-009, VER-002 — одинаковый H1/H2 refusal в r6 |
| Critical flow callers, store transaction helpers, SQL, tests/fakes | INSPECTED | §6; VER-003/004 подтверждены | Контрпримеры INFERRED, production-инцидент не утверждается |
| Active IDs / REQ→AC / constraints matrix | EXECUTED, Python | 75 REQ, 97 AC, 35 CON; нет пропусков REQ→AC и неизвестных AC→REQ, матрицы связей совпадают | Синтаксическая полнота не отменяет semantic FAIL |
| Path/action inventory | EXECUTED, Python | 143 существующих, 49 modify / 94 read-only, 0 missing | Полнота разрешённого surface FAIL VER-003 |
| Targeted `rg`, `sed`, HEAD/status | EXECUTED | Direct raw callers, inTx one-shot и consumer retry установлены | Без checkout/reset, тестов, доступа к БД или live RPC |
| SHA-256 входов и self-check отчёта | EXECUTED | Upstream/plan/status/checkpoints/FVER сохранены; report coverage и whitespace проверены | Untracked verification проверен по содержимому, не только git diff |
| Go unit/store/component/e2e, build/lint, migrations, generation, PromQL | NOT_RUN | Не выполнялись | Этап 03 не доказывает runtime PASS и не закрывает FVER |

Применён `.agents/skills/spec-code-review/SKILL.md` вместе с прочитанными core code-style/skeleton/testing
и domain store/robot-supervisor/trading-position/trading-executor/order-management/finam-grpc-client/
robot-metrics. Исторические skill/docs описания не переопределяют явную correction target-дельту.
CHANGELOG t-34 подтверждает consumer-owned persistence retry; будущая общая DB retry policy из него
не следует. Заявления старой verification r2 о выполненных тогда командах не выданы за новые прогоны.

## 10. Downstream impact и остановка

Возврат: **C/02 в correction flow по VER-003 и VER-004**, затем повторный D/03 в новой независимой
сессии на фактически исправленных ревизиях. Requirements/AC r3 не изменены; если архитектору потребуется
нормативная дельта поведения/oracle, её нельзя внести скрыто — нужен соответствующий impact A/B.

Plan r1 с based_on 3/3/5/2 и его COMPLETE tasks/checkpoints не переписываются. Он не разрешает
correction execution на constraints r6 / verification r3. После успешного нового D понадобится
follow-up plan E/04 с новой lineage и явными correction artifacts; сейчас переход к нему не готов.
Журнал r5 остаётся входным handoff: запись результата D и последующий impact — следующий шаг 07,
этот reviewer его не редактирует. FVER-003…013 остаются OPEN до исправлений и нового независимого 06.

Изменён только `verification.md`; код, тесты, migrations, upstream, журнал, plan/status/checkpoints
и пользовательская работа сохранены. Commit/push нет. Этапы 04/05 автоматически не запускались.

</details>

</details>

</details>

</details>
