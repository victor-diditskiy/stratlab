# Архитектурные ограничения: Линеаризация закрытия позиции при опережающем broker stream (t-65)

Статус: ГОТОВО К ВЕРИФИКАЦИИ
Ревизия: 7
Основано на requirements revision: 3
Основано на acceptance criteria revision: 6
Дата: 2026-10-08
Изменения ревизии: 2026-10-05 — пользователь разрешил расширить test surface для исправления baseline;
добавлен shared store-test cleanup helper без изменения production scope. Обновлена lineage после COMPLETE t-63;
scoped profile является единственным production profile.
VER-005 из verification revision 2 — полный inventory девяти runtime guards,
включая ReconcileFromOrders/ReconcileSymbol, и проверка empty/nonempty recovery без эффектов до отказа.
Дельта revision 2 сохранена: LoadHeld, trade attempt/wait/re-read, interface inventory, отказные
open-result и transaction ownership; CON-DATA-001 остаётся SUPERSEDED BY CON-DATA-005.

Дельта r7 (2026-10-08): закрыты проектные решения SCR-65-007/008 на основании статического
инвентаря кода d296 и независимого review кандидатов. Для parent scope выбран совместимый shared-lock
режим с `FOR SHARE` и целевым position `FOR UPDATE`; для локального ordering — единый ref-counted
position lock registry `PositionBook`, общий для segment/result/order/recovery/trade. Авторская дельта
ожидает независимой 03 по актуальным REQ r3 / AC r6 / CON r7. Runtime SQL/concurrency evidence остаётся
обязательным и не считается подтверждённым этим решением.

Нормативный вход: [requirements.md](requirements.md) и
[acceptance_criteria.md](acceptance_criteria.md). Документ задаёт разрешённую архитектуру, а не
утверждает готовность реализации или прохождение тестов.

Фактически потреблены связанные документы: t-63 requirements/AC revision 3 и constraints revision 10;
t-41 requirements/AC/constraints revision 2. В t-41 всё ещё указана устаревшая ссылка на t-63 constraints
revision 3; исправление этой ссылки остаётся обязанностью владельца t-41 до её планирования и не является
блокером t-65.

## 1. Базис и применимые skills

| Источник | Что наследуется | Task-specific дельта / конфликт |
|---|---|---|
| [code-style](../../.claude/skills/core/code-style.md) | Go/error/context discipline, package boundaries | Domain conflict должен оставаться различимым через error chain; инфраструктурная ошибка не превращается в no-op |
| [skeleton](../../.claude/skills/core/skeleton.md) | Узкие consumer-side interfaces, DI без package globals | Transition outcome принадлежит store/position boundary; новый lifecycle-компонент и новый DI owner не создаются |
| [testing](../../.claude/skills/core/testing.md) | Unit/component/integration pyramid, deterministic fakes | Гонки проверяются barriers/channels; `-race` только дополняет детерминированный oracle |
| [store](../../.claude/skills/domain/store.md) | Context-bound transaction и атомарный audit | Проверка status/evidence и mutation получают row-level serialization внутри той же transaction |
| [trading-position](../../.claude/skills/domain/trading-position.md) | `PositionBook`/segment/facade, held-канон, recovery | Существующий per-position ordering расширяется с order/trade на result и локальную recovery apply-фазу |
| [trading-executor](../../.claude/skills/domain/trading-executor.md) | Placement result после persistence order, single-author terminal state | Result подтверждает acceptance и не становится автором `open`/`closed` |
| [order-management](../../.claude/skills/domain/order-management.md) | Broker order facts и reconciliation | Terminal fill остаётся единственным runtime-автором `closed`; broker I/O не входит в position lock |
| [robot-metrics](../../.claude/skills/domain/robot-metrics.md) | Bounded labels и lifecycle существующих collectors | Новые per-request/per-position метрики не вводятся; position size синхронизируется после canonical state |
| T-63 constraints (основной checkout; путь источника указан в status.md), revision 10 | Явный `AccountID`, `OrderRef.IdentityID`, запрет raw O/E fallback | Единственный production-профиль t-65 сравнивает canonical identity в подтверждённом account |
| [t-41 constraints](../t-41.%20price-stream-staleness-closing/constraints.md), revision 2 | Managed transport и удаление competing placement retry | T-65 не закрепляет `PlaceRetry`/число попыток и не переносит transition ownership в transport/gate |
| [этап 02](../../.claude/prompts/02-architect-constraints.md) | Delta-only constraints, полный change surface и traceability | После этого документа требуется новая независимая сессия verification |

T-63 завершена (status COMPLETE); её реализация — обязательный production integration baseline для t-65.
Нормативны ревизии документов выше. Текущая документация
`docs/robot/position-book.md` противоречит уже принятому t-43 flow: это известная документальная дельта,
исправляемая CON-DOC-001, а не альтернативный архитектурный baseline.

## 2. Архитектурное резюме

`bookSegment` остаётся process-local владельцем канона позиции и keyed ordering. Для одной позиции через
одну границу проходят четыре класса локального apply: execution result, order fact, trade fact и
position-specific recovery (включая лёгкий startup `LoadHeld`). Сетевой broker read, placement, retry/backoff и весь recovery batch остаются
за границей; после их завершения apply захватывает позицию, повторно читает authoritative scoped row и
только затем классифицирует snapshot/result.

Межпроцессная монотонность принадлежит `PositionStore`: общий transition path в одной transaction
блокирует строку `(account_id, position_id)` через `SELECT ... FOR UPDATE`, по заблокированному снимку
проверяет from-status и operation-specific evidence, выполняет mutation и добавляет ровно один audit
event. Прямой error-only store API сохраняет borrowed WithTx, а book получает outcome только через
committed API с собственной transaction; runtime-входы отвергают ambient WithTx до эффектов (ADR-006).
Same-target или terminal no-op возвращает typed outcome только при том же доказанном effect;
другое/пустое evidence возвращает domain conflict. Обычный `GetPositionByID` остаётся неблокирующим read.

Position apply получает authoritative post-transition snapshot/outcome и под коротким `segMu`
синхронизирует `byPos`, `bySymbol`, `pending`, `pendingPos` и производный position size. Cleanup использует
compare-and-delete по request, position, intent и подтверждённому evidence outcome; удаление по одному
symbol запрещено. `closed` по-прежнему пишет только order stream/reconciliation, а result может лишь
зафиксировать `open → closing` или доказанный same-effect no-op.

## 3. Архитектурные решения

### ADR-001 — Расширить существующий keyed position ordering

- Контекст: `bookSegment.posMu` уже упорядочивает order/trade, но result и recovery обходят его; новый
  глобальный mutex снизил бы изоляцию и не решил бы межпроцессную гонку.
- Варианты: глобальный book/robot lock; отдельный result lock; общий keyed position ordering.
- Решение: сохранить одну keyed границу `positionID` в `bookSegment` и включить все четыре apply-path,
  в том числе LoadHeld; trade retry захватывает её отдельно на каждую attempt (ADR-007).
- Причина: минимальная дельта к текущему owner, последовательный oracle для одной позиции и независимость
  других позиций.
- Последствия/риски: entry/locked helpers должны явно исключить nested acquisition; registry mutex-объектов
  требует lifecycle cleanup.
- Связи: `REQ-INV-004`, `REQ-INV-008`, `REQ-CONC-002`, `REQ-CONC-004`, `REQ-NFR-002`, `AC-CONC-004`, `AC-CONC-006`.

### ADR-002 — Row lock и evidence policy внутри общего store transition

- Контекст: текущий `transition` читает status без row lock, а `toStatus == current` безусловно считает
  success; два соединения могут принять решение по одному старому состоянию и смешать разные заявки.
- Варианты: optimistic CAS каждого SQL; serializable isolation всего account; row lock одной позиции в
  общей transition transaction.
- Решение: внутренний mutation path блокирует одну scoped position row `FOR UPDATE`, затем применяет
  operation-specific status/evidence policy и возвращает typed `changed|same_effect_noop|terminal_noop`
  outcome с authoritative snapshot либо typed conflict; наружу book outcome выходит только после commit
  по ADR-006, а borrowed core result остаётся внутренним до завершения caller transaction.
- Причина: сохраняет атомарность существующего audit, не сериализует account и не меняет публичные reads.
- Последствия/риски: все status writers обязаны использовать общий path; evidence-less legacy строки
  fail-safe конфликтуют там, где same effect доказать нельзя.
- Связи: `REQ-INV-002`, `REQ-INV-005`, `REQ-INV-006`, `REQ-DATA-001`—`REQ-DATA-004`, `AC-DATA-001`—`AC-DATA-004`.

### ADR-003 — Prepare → acquire/re-read → apply без повторного входа

- Контекст: recovery получает broker snapshot раньше mutation; прямое делегирование из locked recovery в
  публичный `ApplyOrderState` повторно захватило бы нерекурсивный position lock.
- Варианты: держать lock во время RPC; применять старый snapshot; разделить public entry и locked core.
- Решение: broker I/O формирует immutable snapshot вне ordering; затем для каждой позиции один owner
  захватывает lock, re-read-ит scoped row и вызывает только внутренние helpers, не захватывающие lock.
- Причина: устраняет stale apply и deadlock, сохраняя live throughput.
- Последствия/риски: recovery-ветки `open|closing|opening|draft` должны быть инвентаризированы; helper с
  суффиксом/контрактом `locked` не вызывается без outer owner.
- Связи: `REQ-CONC-003`—`REQ-CONC-005`, `REQ-NFR-001`, `REQ-NFR-002`, `AC-CONC-005`, `AC-CONC-006`, `AC-NFR-001`.

### ADR-004 — Два явных evidence-профиля без runtime fallback

- Контекст: hotfix должен быть принимаем на baseline до t-63, но текущая integration surface уже содержит
  завершённый scoped API; optional type assertion с fallback на raw ID после t-63 нарушил бы его контракт.
- Варианты: всегда ждать t-63; сохранять динамический raw fallback; собирать один из двух явных profiles.
- Решение: baseline/backport использует тот же непустой `close_order_id`; scoped integration использует
  обязательные `AccountID` и `OrderRef.IdentityID`. В одном собранном profile существует один evidence
  adapter/interface; scoped build не содержит unscoped overload или raw O/E fallback.
- Причина: hotfix-first остаётся возможным, но rebase на t-63 не ослабляет identity/account guarantees.
- Последствия/риски: planner обязан зафиксировать выбранный profile и consumed revisions; тесты выполняют
  общую state matrix для обоих contract fixtures, но production integration реализует один profile.
- Связи: `REQ-FUNC-005`, `REQ-COMP-001`—`REQ-COMP-003`, `REQ-DATA-005`, `AC-COMP-001`—`AC-COMP-003`, `AC-SEC-001`.

### ADR-005 — Authoritative snapshot управляет каноном, exact outcome управляет cleanup

- Контекст: ручная запись `in.Status = ...` и `delete(pending, symbol)` может сохранить stale snapshot или
  удалить новый request после restart/пересечения.
- Варианты: продолжить field patching; полностью перечитывать book; синхронизировать только затронутую
  позицию по store outcome и CAS-cleanup.
- Решение: каждый успешный transition/no-op возвращает/читает authoritative scoped position; segment
  атомарно upsert/remove-ит только её. Pending удаляется только если текущая запись совпадает с ожидаемыми
  requestID, positionID и intent, а store outcome подтвердил evidence этого result.
- Причина: согласует persistent status, held indexes и size без широкого prune.
- Последствия/риски: terminal cleanup идемпотентен при уже пустом held; конфликт/infra/cancel сохраняют
  pending.
- Связи: `REQ-INV-007`, `REQ-FUNC-007`, `REQ-FUNC-009`, `REQ-FUNC-010`, `REQ-ERR-004`, `AC-EDGE-001`, `AC-EDGE-003`.

### ADR-006 — Разделить composable store mutation и committed book outcome

- Контекст: `PositionStore.inTx` при `GetTx(ctx)` выполняет fn без commit; t-63 revision 10
  CON-CONC-001/002 сохраняет владение transaction за caller. Нельзя публиковать её staged snapshot в book.
- Варианты: commit чужой transaction (нарушает t-63); post-commit callbacks/outbox (новый lifecycle);
  error-only composable API плюс явный committed API для runtime.
- Решение: существующие direct store методы сохраняют WithTx. Общий private transition core обслуживает
  оба API. Book использует обязательный `ApplyPositionCommitted`, который отвергает ambient transaction
  и возвращает outcome/snapshot только после собственной commit, включая no-op validation.
  Runtime guards запрещают WithTx ещё до pending/memory/store effects и broker calls, включая внешние
  ReconcileFromOrders/ReconcileSymbol; пустой snapshot или отсутствующий segment не обходят отказ.
- Причина: сохраняет t-63 и REQ-ERR-004 без второго state-machine owner или нового admission/outbox.
- Последствия/риски: ошибка guard различима, чужой tx не commit/rollback-ится и context не отвязывается;
  прямой error-only nil внутри WithTx означает staged mutation, а не durable success.
- Связи: `REQ-INV-006`, `REQ-DATA-001/003`, `REQ-FUNC-009`, `REQ-ERR-004`,
  `AC-DATA-005/006`, `CON-DATA-005`; заменяет универсальную commit-формулировку CON-DATA-001.

### ADR-007 — Retry owner с отдельной критической секцией каждой trade attempt

- Контекст: `applyTrade` держит lock во время `insertTradeWithRetry` и использует ранее прочитанный status.
  Простое вынесение insert наружу лишает order/trade общей атомарной локальной apply-границы.
- Варианты: оставить backoff под lock; вынести весь insert/recalc; разделить bounded attempt и wait.
- Решение: outer trade apply владеет прежним budget; attempt acquire → re-read/owner → один InsertOutcome →
  при inserted пересчёт по актуальному status → release. Wait вне lock, следующая attempt читает заново.
- Причина: live close проходит во время backoff; следующий trade видит closed и догоняет aggregates.
- Последствия/риски: retry распространяется только на insert failure; recalc failure не повторяет insert,
  compatible replay сохраняет baseline semantics. Persistence failure callbacks исполняются после release.
- Связи: `REQ-CONC-002/005`, `REQ-NFR-001`, `REQ-ERR-002`, `AC-CONC-011`,
  `AC-ERR-006/007/008`, `CON-CONC-006`.

## 4. Реестр ограничений

| ID | Краткое ограничение | REQ | AC | Источник/причина |
|---|---|---|---|---|
| CON-ARCH-001 | Committed typed outcome на store/position boundary | REQ-FUNC-001—007, REQ-ERR-001—004 | AC-HAPPY-001, AC-STATE-001—005, AC-DATA-006, AC-ERR-001—005 | ADR-002/006 |
| CON-ARCH-002 | Public entry и non-reentrant locked core | REQ-CONC-002—005 | AC-CONC-004—006, AC-NFR-001 | ADR-001/003 |
| CON-OWN-001 | Result не пишет terminal state | REQ-INV-003, REQ-FUNC-008 | AC-HAPPY-001, AC-CONC-001/002 | Single-author baseline |
| CON-OWN-002 | Segment синхронизирует canonical state и exact cleanup | REQ-FUNC-009/010, REQ-INV-007 | AC-CONC-001—003, AC-EDGE-001/003 | ADR-005 |
| CON-DATA-005 | Serialized core; borrowed store tx / committed runtime outcome | REQ-INV-005/006, REQ-DATA-001/003, REQ-ERR-004 | AC-DATA-001/003/005/006, AC-CONC-008 | ADR-002/006; supersedes CON-DATA-001 |
| CON-DATA-002 | Same-target/open-result только при compatible state/evidence | REQ-INV-002, REQ-DATA-002, REQ-FUNC-007 | AC-DATA-002, AC-STATE-001/002/004/005 | ADR-002 |
| CON-DATA-003 | Public read остаётся обычным read | REQ-DATA-004 | AC-DATA-004 | ADR-002 |
| CON-DATA-004 | Без schema/migration дельты | REQ-NFR-004 | AC-NFR-002 | Scope |
| CON-CONC-001 | Один local ordering для result/order/trade/recovery | REQ-INV-004, REQ-CONC-001/002 | AC-CONC-001—004 | ADR-001 |
| CON-CONC-002 | Единый lock order и запрет nested acquisition | REQ-CONC-004, REQ-NFR-002 | AC-CONC-006 | ADR-003 |
| CON-CONC-003 | Recovery re-read после I/O | REQ-CONC-003/005 | AC-CONC-005, AC-REC-004, AC-NFR-001 | ADR-003 |
| CON-CONC-005 | LoadHeld acquire/re-read/canonical sync | REQ-INV-004, REQ-CONC-002/004 | AC-CONC-009/010 | VER-001; ADR-001/003 |
| CON-CONC-006 | Trade attempt/wait/re-read без lock на backoff | REQ-CONC-002/005, REQ-NFR-001, REQ-ERR-002 | AC-CONC-011, AC-ERR-006/007/008 | VER-002; ADR-007 |
| CON-CONC-004 | Per-position isolation и bounded lock registry | REQ-CONC-007, REQ-NFR-003 | AC-CONC-007 | ADR-001 |
| CON-LIFE-001 | Restart/Stop не очищает ambiguous pending и не блокирует late facts | REQ-REC-001—005 | AC-REC-001—006 | Durable state authority |
| CON-ERR-001 | Domain conflict отделён от infra/cancel; post-check ограничен invalid transition | REQ-ERR-001—003 | AC-ERR-001—005 | Fail-safe policy |
| CON-ERR-002 | Pending очищается только после доказанного outcome | REQ-ERR-004, REQ-INV-007 | AC-STATE-002/003, AC-EDGE-001 | ADR-005 |
| CON-ERR-003 | Deferred placement/order-apply owners не поглощаются | REQ-ERR-005/006 | AC-COMP-004/005, AC-DOC-003 | t-69/t-51 |
| CON-OBS-001 | Раздельные bounded logs, без identity metric labels | REQ-OBS-001—004 | AC-OBS-001—004 | Observability baseline |
| CON-COMP-001 | Явный baseline либо scoped evidence profile | REQ-COMP-001—003 | AC-COMP-001—003, AC-SEC-001 | ADR-004 |
| CON-COMP-002 | T-41 потребляет ordering, acceptance retry-neutral | REQ-COMP-004—006 | AC-COMP-004/006 | t-41 revision 2 |
| CON-COMP-003 | Runtime-only rollout/rollback без schema dependency | REQ-NFR-004, REQ-COMP-001—003 | AC-NFR-002, AC-COMP-001—003 | Compatibility |
| CON-SEC-001 | Account/owner участвуют во всех scoped checks | REQ-DATA-005, REQ-OBS-002 | AC-SEC-001, AC-COMP-002/003 | t-63 revision 10 |
| CON-PERF-001 | Короткая bounded apply section, без external I/O | REQ-INV-008, REQ-NFR-001—003 | AC-CONC-007, AC-NFR-001 | ADR-001/003 |
| CON-TEST-001 | Deterministic local concurrency/state/retry tests | REQ-CONC-001—005, REQ-ERR-001—004 | AC-CONC-001—007/009—011, AC-STATE-004/005, AC-ERR-001—008 | testing skill |
| CON-TEST-002 | Реальная test DB доказывает row serialization/audit/tx ownership | REQ-INV-005/006, REQ-DATA-001—005 | AC-DATA-001—006, AC-CONC-008, AC-SEC-001 | store/testing skills |
| CON-TEST-003 | Profile/restart/static compatibility evidence | REQ-REC-001—005, REQ-COMP-001—006 | AC-REC-001—006, AC-COMP-001—006, AC-NFR-002 | Compatibility |
| CON-DOC-001 | Документация фактического flow, ordering и residual risks | REQ-DOC-001—003, REQ-OBS-004 | AC-DOC-001—003, AC-OBS-004 | Known docs drift |
| CON-SCOPE-001 | Запрет скрытой реализации соседних задач | REQ-ERR-005/006, REQ-NFR-004 | AC-COMP-005, AC-NFR-002, AC-DOC-003 | Scope |

## 5. Components, ownership и dependencies

### CON-ARCH-001 — Typed transition outcome на store/position boundary

ОБЯЗАН: consumer-side `positionStore` предоставлять result/apply path различимый outcome фактической
mutation, same-effect no-op и terminal same-effect no-op вместе с authoritative committed position snapshot
через обязательный ApplyPositionCommitted (CON-DATA-005), без optional assertion/raw fallback;
domain conflict должен оставаться различимым через `errors.Is`/typed error. Конкретные Go-имена могут
следовать текущему style, но caller не должен выводить outcome из повторного status-only чтения.

НЕ ДОЛЖЕН: `internal/store` импортировать `trading_robot/position`, а transport/executor — знать о
segment locks или чистить position pending.

Причина: result должен отличать доказанный success от conflict/infra failure и безопасно синхронизировать
канон. Связи: `REQ-FUNC-001`—`REQ-FUNC-006`, `REQ-ERR-001`—`REQ-ERR-004`, `AC-HAPPY-001`,
`AC-STATE-001`—`AC-STATE-003`, `ADR-002`.

### CON-ARCH-002 — Public entry и locked core

ОБЯЗАН: execution result, order и recovery (heavy и LoadHeld) иметь один outer acquisition owner на positionID;
trade имеет один outer retry owner с отдельным acquisition на каждую attempt (CON-CONC-006);
делегируемая логика внутри него оформляется как unexported core с явным контрактом «lock уже принадлежит
caller». Recovery может переиспользовать классификацию order fact только через такой core.

НЕ ДОЛЖЕН: locked core вызывать public entry той же позиции либо захватывать `posMu` повторно.

Причина: Go mutex нерекурсивен; completeness recovery не должна создавать self-deadlock. Связи:
`REQ-CONC-002`—`REQ-CONC-005`, `AC-CONC-004`—`AC-CONC-006`, `ADR-003`.

### CON-OWN-001 — Единственный автор terminal state

ОБЯЗАН: order stream или эквивалентная reconciliation оставаться единственным runtime-автором `open` и
`closed`; placement result подтверждает только transient acceptance (`opening` сохраняется, `open → closing`)
либо возвращает same-effect no-op.

НЕ ДОЛЖЕН: result устанавливать `closed` по `Success`/quantity, а t-41 transport/gate становиться вторым
transition owner.

Причина: сохранение single-author t-32/t-43. Связи: `REQ-INV-003`, `REQ-FUNC-008`, `AC-HAPPY-001/002`,
`AC-CONC-001/002`, `ADR-004`.

### CON-OWN-002 — Canonical state и cleanup принадлежат segment

ОБЯЗАН: `bookSegment` после store outcome обновить одну позицию в `byPos/bySymbol`, удалить terminal из held,
синхронизировать position size и выполнить exact pending cleanup. Уже отсутствующая held-позиция является
идемпотентным cleanup, а не поводом создавать новый state fact.

НЕ ДОЛЖЕН: caller патчить status из старого локального snapshot или очищать pending/held только по symbol.

Причина: memory — производное состояние persistence, pending — корреляционное состояние request. Связи:
`REQ-FUNC-009/010`, `REQ-INV-007`, `AC-CONC-001`—`AC-CONC-003`, `AC-EDGE-001/003`, `ADR-005`.

## 6. Data, store и migrations

### CON-DATA-001 — Сериализованный общий transition

SUPERSEDED BY CON-DATA-005 в revision 2 (VER-005). Revision 1 требовала commit перед каждым
`changed` outcome, не различая собственную и borrowed transaction; это противоречило WithTx t-63.
ID сохранён как tombstone, не является активным ограничением и исключён из активного coverage.
Row serialization и atomic audit перенесены без ослабления в CON-DATA-005.

### CON-DATA-002 — Evidence-aware same-target и terminal no-op

ОБЯЗАН: transition policy сравнивать evidence до любого no-op:

- baseline: оба значения непусты и равны как `close_order_id`;
- scoped: `OrderRef.AccountID` равен operation account и сохранённому owner, а
  `OrderRef.IdentityID` ненулевой и равен persisted identity;
- raw `OrderID` и `ExecID` разных типов не взаимозаменяются и не заменяют `IdentityID`;
- `MarkClosing` для `closing|closed` и `ClosePosition` для `closed` допускают no-op только для того же
  effect; другое/nil evidence даёт typed evidence conflict;
- успешный open-result допускается только для `opening|open`: segment повторно сверяет pending
  request/position/intent, store — owner и open evidence, не регрессируя `open`;
- missing, `draft|closing|closed|failed` для open-result дают state error; empty/different identity,
  wrong position/account дают evidence/scope error при том же pending. Никаких held-upsert, size update,
  audit/evidence mutation или pending cleanup в отказной ветке (AC-STATE-004/005);
- recovery rollback/confirm применяет expected snapshot evidence к актуальному row и конфликтует при
  несовместимом новом effect.

НЕ ДОЛЖЕН: общий `p.Status == toStatus { return nil }` обходить evidence policy; `SetCloseOrderID`/typed
replacement не должен перезаписывать evidence другой заявки или terminal row.

Причина: одинаковый status не доказывает одинаковый внешний effect. Связи: `REQ-INV-002`,
`REQ-FUNC-002`—`REQ-FUNC-007`, `REQ-DATA-002/005`, `AC-STATE-001/002`, `AC-DATA-002`,
`AC-COMP-002/003`, `ADR-002/004`.

### CON-DATA-003 — Обычное чтение не блокирует transition row

ОБЯЗАН: публичный `GetPositionByID` сохранить текущую read-семантику без `FOR UPDATE`; отдельный private
locked reader используется только внутри mutation transaction.

НЕ ДОЛЖЕН: read-only caller или канонический lookup удерживать row lock до внешнего I/O.

Причина: serialization — свойство mutation, а не всех readers. Связи: `REQ-DATA-004`, `AC-DATA-004`,
`ADR-002`.

### CON-DATA-004 — Schema/migration N/A

ОБЯЗАН: t-65 использовать существующие `finam_positions` и `position_events`; scoped profile потребляет
колонки/identity t-63 как внешний контракт.

НЕ ДОЛЖЕН: t-65 создавать migration, таблицу, колонку, backfill, index либо persistence entity.

Причина: runtime transaction/ordering fix не требует schema delta. Связи: `REQ-NFR-004`, `AC-NFR-002`.

### CON-DATA-005 — Общий serialized core с явным transaction owner

Текущий baseline `lockWriteParents` (`account_scope.go`) сериализует robot, run и position через
`FOR UPDATE`, поэтому независимые позиции одного robot/run блокируют друг друга. Для SCR-65-007 выбран
совместимый protocol: robot и run parents блокируются в отсортированном порядке через `FOR SHARE`,
целевая position — через scoped `FOR UPDATE`; после захвата locks повторно читаются и проверяются
account/robot/run owner и связь с ожидаемой позицией. Identity/payload locks сохраняют текущий порядок
конкретного caller; изменение parent lock mode не переставляет advisory identity locks относительно
родительских locks. `FOR SHARE` нужен для конфликтности с обновлением/удалением owner parents; одного
`FOR KEY SHARE` недостаточно для защиты изменений non-key owner fields.

Изменение распространяется на общий helper и его consumers: `PositionStore.withPositionRef/transition`,
`OrderStore`, `OrderIdentityStore.RecordEvidence`, `TradeStore.InsertOutcome/validateTradeCanonicalRef`
и прямой `lockRobotScope` consumer в `RobotRunStore`. Regression покрывает owner/reparent refusal и
параллельные writes этих путей. AC-CONC-007 требует двух SQL connections: пока A удерживает locks своей
позиции, B для другой позиции того же account/robot/run обязана завершить transition до release A.
Fake независимых позиций не заменяет этот SQL oracle.

ОБЯЗАН: все status writers (`MarkOpening`, `MarkOpen`, `MarkClosing`, `ClosePosition`,
`RevertClosing`, `MarkFailed` и typed replacements) делить один private transition core:

1. проверить account/robot owner, operation input и evidence;
2. прочитать одну scoped row `(account_id,id) FOR UPDATE` внутри transaction;
3. проверить status/preconditions и evidence на заблокированном row; для no-op тоже проверить evidence;
4. при изменении выполнить scoped UPDATE с RowsAffected=1, записать ровно один audit в той же transaction;
5. получить authoritative post-state; no-op/conflict не меняет updated_at и не создаёт audit.

Два публичных контракта используют этот core, не дублируя state machine:

| Boundary | Transaction owner | Значение результата |
|---|---|---|
| Существующие error-only store методы без WithTx | PositionStore | nil только после собственной commit |
| Те же методы с WithTx | Caller; store не commit/rollback-ит её | nil означает staged mutation; snapshot/outcome для book не выдаётся |
| Новый обязательный ApplyPositionCommitted | Только PositionStore; ambient WithTx отклоняется до SQL | typed outcome + snapshot только после собственной commit, включая no-op |

ОБЯЗАН: `PositionTransitionResult` и command/operation types жить в `position_store.go`, без импорта
position в store. Scoped store signature:
`ApplyPositionCommitted(ctx, accountID, command) (PositionTransitionResult, error)`; account-bound
consumer method в `shared.go` принимает ctx/command и передаёт явный bound account. Command содержит
PositionID, ожидаемый RobotID, operation и её evidence/timestamps/reason; scoped evidence — OrderRef,
а не raw fallback. Operations соответствуют существующим transitions плюс проверке успешного open-result
(`accept_open_result`: только opening/open, без присвоения terminal state). Для rollback используется
expected evidence текущего effect. Unknown operation отклоняется до mutation. RequestID остаётся
корреляцией segment, не новым DB-полем. Result содержит kind `changed|same_effect_noop|terminal_noop`
и snapshot; ошибочный/commit-неопределённый исход не возвращает usable result.

Evidence setters `SetOpenOrderRef/SetCloseOrderRef/SetCloseOrderID` используют тот же row-lock/precondition
порядок, не переписывают чужой effect или terminal row; самостоятельная установка evidence не выдаётся
за status transition и не добавляет фиктивный audit. Result apply не выполняет раздельные
`set evidence → transition` транзакции: binding/classification входит в committed operation.

ОБЯЗАН: общий runtime guard через `store.GetTx(ctx)` возвращать различимый
`store.ErrPositionAmbientTransaction` до эффектов. Guard вызывается в
`HandleStrategySignal`, `HandleExecutionResult`, `ApplyOrderState`, `ApplyTrade`,
`RestorePositions`, `LoadHeld`, `ReconcileFromTrades`, `ReconcileFromOrders`, `ReconcileSymbol`.
Во всех перечисленных входах guard предшествует любому store/broker вызову, изменению памяти/метрик и
успешному early return, в том числе при nil trade reader, завершённом once или отсутствующем segment.

| Runtime entry | Точка guard и защищаемые effects |
|---|---|
| HandleStrategySignal | До dispatch/risk/store и создания draft/pending; nil request + error |
| HandleExecutionResult | До поиска/применения result, canonical sync и pending cleanup |
| ApplyOrderState | До attribution/RecordEvidence/write-through, segment creation и status/canon/reconciled sync |
| ApplyTrade | До attribution/segment creation, insert/retry/recalc и trade metrics |
| RestorePositions | До DB inventory, GetOrders/backoff и recovery apply |
| LoadHeld | До held/draft list reads и canonical/pendingPos sync |
| ReconcileFromTrades | До reader-nil early return, tradeRecoveryOnce, GetTrades и recovery metrics |
| ReconcileFromOrders | До первого GetOrders, retry/backoff и markAllReconciled; не полагаться на guard вложенного ApplyOrderState |
| ReconcileSymbol | До segment lookup/early return и RestorePositions; markReconciled возможен только после допустимой успешной сверки |
| ReconcileFromOrdersForCatchUp (T-50 integration) | До GetOrders, snapshot validation/application и markAllReconciled |
| ApplyOrderStateForCatchUp (T-50 integration) | До общего applyOrderState, attribution/evidence и applied=true |
| ReconcileFromTradesForCatchUp (T-50 integration) | До reader/reconcileFromTrades, coverage/read и typed source success |

В d296 HEAD `cc8453481ba51f9c663ca100d12c60127f89f4d3` присутствуют все перечисленные runtime
entrypoints, включая три catch-up wrapper T-50. Их код не нужно переносить; для каждого применимого
входа сохраняется guard contract и тестируется фактическая граница до effects. Число entrypoints не
является критерием полноты: private `applyTradeOutcome` вызывается recovery напрямую, поэтому guard
только в public ApplyTrade недостаточен. Private `applyTradeOutcome` вызывается
recovery напрямую, поэтому guard только в public ApplyTrade недостаточен: защищается общий boundary
либо каждый вызывающий путь до effects. Typed `ReconciliationError` не должен скрывать sentinel
ambient transaction. Новая gate/retry policy не вводится.

Наличие/размер broker snapshot не влияет на refusal: при WithTx ReconcileFromOrders вообще не вызывает
GetOrders. Для обычного context сохраняется прежний порядок GetOrders → ApplyOrderState каждого факта →
markAllReconciled только при успехе; новая transaction policy не меняет reconciliation semantics.
Private helpers наследуют checked context; тестовый прямой вход не обходит guard.
Strategy refusal возвращает nil request + error с нейтральным SignalOutcome, не создаёт draft/pending.
Guard не меняет facade lifecycle или существующий caller error routing.

Граница запрета effects — PositionBook/bookSegment apply. Facade LoadHeld/Restore делегируют в guarded
segment и по-прежнему возвращают ошибку, измеряют длительность и вызывают свою прежнюю эскалацию.
Эти caller-side реакции на отказ не являются подтверждённым apply и не запрещаются; facade.go остаётся
NO-DELTA. Post-loss callback в robot_process.go передаёт context.WithoutCancel без удаления values,
получает guard error и сохраняет прежний error routing, не открывая gate сам. Direct store/bound adapter
WithTx API остаётся composable по таблице transaction owner, а не отдельным runtime entry.

НЕ ДОЛЖЕН: book использовать staged nil/снимок для sync/cleanup; committed API принимать чужой tx,
делать implicit commit/rollback, detached context/скрытую независимую запись внутри caller tx либо
требовать новую post-commit subscription/outbox. Commit error возвращается fail-safe без cleanup;
unknown commit effect остаётся неизвестным, не превращается через post-read в success.

Причина: единая атомарная операция и межпроцессное ordering совместимы с t-63 WithTx только при явном owner.
Связи: `REQ-INV-005/006`, `REQ-DATA-001/003`, `REQ-CONC-006`, `REQ-FUNC-009`,
`REQ-ERR-002/004`, `AC-DATA-001/003/005/006`, `AC-CONC-008`, `ADR-002/006`.

## 7. Concurrency, ordering и external I/O

### CON-CONC-001 — Общий process-local ordering одной позиции

ОБЯЗАН: `HandleExecutionResult` после точной корреляции pending захватить тот же keyed position lock, что
`ApplyOrderState` и каждая bounded attempt `ApplyTrade`; position-specific recovery apply, включая
лёгкий `LoadHeld`, использует его же. Под lock выполняются
authoritative re-read, store mutation/no-op classification и memory synchronization.

НЕ ДОЛЖЕН: отдельный result mutex, facade worker FIFO или `segMu` объявляться эквивалентом этой границы.

Причина: источники работают в независимых goroutine. Связи: `REQ-INV-004`, `REQ-CONC-001/002`,
`AC-CONC-001`—`AC-CONC-004`, `ADR-001`.

### CON-CONC-002 — Lock order и отсутствие re-entry

ОБЯЗАН: acquisition следовать порядку `registry section(segMu) → release segMu → position mutex → short
segMu sections`; SQL выполняется под position mutex, но без `segMu`. Release registry ref выполняется
после освобождения position mutex. Внутренний recovery/order helper не захватывает position mutex.

НЕ ДОЛЖЕН: код ждать position mutex, удерживая `segMu`; выполнять SQL/network под `segMu`; захватывать
position mutex второй раз из того же apply.

Причина: единый acyclic order и сохранение короткого memory lock. Связи: `REQ-CONC-004`,
`REQ-NFR-002`, `AC-CONC-006`, `ADR-001/003`.

### CON-CONC-003 — Recovery revalidation и I/O boundary

ОБЯЗАН: `GetOrders`/`GetTrades`, reconnect и backoff завершаться до position lock. Для каждого snapshot
candidate recovery затем захватывает position ordering, повторно читает scoped row и owner, проверяет
status/evidence и применяет только совместимый факт. Все `open|closing|opening|draft` ветки следуют этому
шаблону.

НЕ ДОЛЖЕН: snapshot position, прочитанный до broker I/O, служить разрешением mutation; один lock не должен
охватывать recovery batch.

Причина: snapshot может устареть до apply, а broker wait не должен блокировать live fact. Связи:
`REQ-CONC-003`—`REQ-CONC-005`, `REQ-NFR-001`, `AC-CONC-005`, `AC-REC-004`, `AC-NFR-001`, `ADR-003`.

### CON-CONC-004 — Изоляция и lifecycle keyed locks

ОБЯЗАН: lock registry быть keyed по stable scoped position identity; параллельные разные positionID не
сериализуются. Entry увеличивает ref/waiter count до ожидания mutex, release уменьшает и удаляет registry
entry при нуле; Stop/restart facade не создаёт второй registry для переживающего segment.

НЕ ДОЛЖЕН: registry бесконечно расти по историческим positionID или деградировать в account/robot/global
mutex.

Причина: долгоживущий process обрабатывает неограниченную историю позиций. Связи: `REQ-CONC-007`,
`REQ-NFR-003`, `AC-CONC-007`, `ADR-001`.

### CON-CONC-005 — LoadHeld: список кандидатов не является каноном

ОБЯЗАН: `book_recovery.go:LoadHeld` оставить лёгким DB-only startup path.
`GetHeldPositionsByRobot/GetDraftPositionsByRobot` вне position lock дают только IDs кандидатов.
Для каждого ID отдельно: acquire общего keyed lock → GetPositionByID с scope/owner check →
классификация актуального status → короткая segMu canonical sync → release.
Между re-read и sync этой позиции нет окна для live apply того же process.

- Актуальный `open|closing|opening` upsert-ится из нового row в byPos/bySymbol, а не из list snapshot.
- Только актуальный draft может восстановить pendingPos; нельзя заменить запись другой позиции того же
  symbol. Недостаток correlation не разрешает очищать ambiguous request pending.
- При переходе из draft/held в иное состояние убрать только marker/held entry того же positionID
  (compare-and-delete), не чужой/new pending. Missing/closed/failed не возвращаются в held;
  missing не доказывает завершение request и не разрешает его cleanup.
- Size синхронизируется после канона по актуальным entries; load counters описывают применённые rows,
  а не размер старых списков. Повторный ID безопасен; batch-wide prune/reset запрещён.

НЕ ДОЛЖЕН: LoadHeld вызывать брокера, применять status transitions, удерживать batch lock или
делегировать в уже locking public method. Heavy RestorePositions сохраняет отдельный RPC prepare этап.

Причина: startup runner → facade → LoadHeld пересекается с process stream независимо от heavy recovery.
Связи: `REQ-INV-001/004/007`, `REQ-CONC-002/004`, `REQ-FUNC-009`, `REQ-REC-004`,
`AC-CONC-009/010`, `ADR-001/003/005`.

### CON-CONC-006 — Trade insert attempt, unlock, wait, re-read

Текущий baseline делает trade insert/retry вне segment position lock; exact replay и identity refusal
завершаются до создания segment. Exact orphan replay проходит через `InsertOutcome` до обязательного
parent read. Для SCR-65-008 выбран единый ref-counted keyed position lock registry, принадлежащий
`PositionBook` и общий для segment, result, order/evidence, recovery и trade apply. Существующий
`bookSegment.lockPosition` делегирует этому registry; второй независимый lock domain запрещён. Acquire
order lock ставится до `RecordEvidence` и `SetOpenOrderRef/SetCloseOrderRef`. Registry удерживает entry,
пока есть holder или waiter; отпускание/удаление entry синхронизируется refcount под registry mutex.

`ApplyTrade` получает key из canonical `att.positionID` без создания segment и acquire до первого
`InsertOutcome`. Exact orphan replay/refusal остаётся до parent reread и возвращается без segment. Для
нового факта parent owner проверяется store contract; parent reread под lock предшествует новой insert
attempt, а segment и financial recalc создаются только после committed inserted outcome. Каждый
retriable insert failure отпускает lock на cancellable wait; следующая attempt повторно acquire-ит общий
lock и перечитывает position/owner. Read/owner/recalc errors не становятся insert retry. Иные status,
result и recovery apply используют тот же lock до первого persistent/memory effect. Эти правила
сохраняют AC-COMP-007 и AC-CONC-004/009–011; runtime tests остаются обязательными.

ОБЯЗАН: outer `applyTrade` сохранить единственного владельца bounded retry с параметрами
`tradeRecoveryBudgetOrDef`. Каждая попытка:

1. Проверить ctx, acquire общего position lock, повторно прочитать scoped position и owner.
2. Собрать insert input по свежему row и неизменному event; один вызов InsertOutcome.
3. При inserted и актуальном closed выполнить recalc под тем же lock; status до ожидания не используется.
   При compatible duplicate сохранить существующий TradeReplayed/no-second-effect путь.
4. Release lock на любой ветке. Только retriable insert error позволяет cancellable wait и новую attempt.
   Read/owner/recalc errors не становятся insert retry; ошибка recalc возвращается без повторной вставки.

`insertTradeWithRetry` рефакторится в единый outer retry helper, принимающий bounded attempt callable
и wait callable; helper не владеет position lock. Attempt различает insert failure от read/recalc failure.
Нельзя оставить второй nested insert retry внутри attempt. Production wait использует cancellable timer
с освобождением ресурса, тест — управляемый channel; dependency передаётся через unexported helper,
не package global/test-mode branch, новый DI component или публичный constructor argument.
Прямые тесты старого helper в account_identity_test.go адаптируются к новому callable contract.

ОБЯЗАН: non-retriable `ErrContentConflict/ErrIdentityConflict/ErrLegacyIdentityUnresolved`
возвращаться без wait/повтора, создания segment и TradePersistFail/critical/fatal callbacks, как
текущий isIdentityRefusal path. После release при живом ctx инфраструктурное insert exhaustion вызывает
прежние TradePersistFail → escalateCritical → escalateFatalPersist по одному разу. Cancellation возвращается
без этих callbacks. Persist-error callbacks не могут удерживать position lock; reentrant test probe это
проверяет. Recalc mismatch/healthy policy, dedup и metric semantics остаются baseline, без нового owner.

НЕ ДОЛЖЕН: backoff удерживать position/segMu, успешный insert повторяться из-за ошибки recalc,
budget сбрасываться при reacquire либо fresh closed пропускаться по старому open snapshot.
Никакого изменения placement retry, attribution/resolver или t-53 intake.

Причина: запрет backoff в critical section требует revalidation следующей attempt, а не простого unlock
после устаревшего read. Связи: `REQ-INV-004/008`, `REQ-CONC-002/005`, `REQ-NFR-001`,
`REQ-ERR-002`, `REQ-COMP-002`, `AC-CONC-011`, `AC-ERR-006/007/008`, `AC-COMP-007`, `ADR-007`.

## 8. Lifecycle, DI и background work

### CON-LIFE-001 — Restart, Stop и late facts

ОБЯЗАН: keyed ordering жить с `bookSegment`; переживающий restart робота использует тот же segment, а
process restart восстанавливает авторитетное состояние из DB. Process-level order/trade/recovery apply
остаётся работоспособным без активного facade. Stop/SetRunID/startup не очищают ambiguous pending;
доказанный late result может очистить только свою запись.

НЕ ДОЛЖЕН: t-65 добавлять goroutine/ticker, менять `RobotPositionFacade.Start/Stop`, очищать всю pending map
или делать facade lifecycle условием применения broker fact.

Причина: durable status/evidence переживает process, pending/locks — нет; robot stop не останавливает
process stream. Связи: `REQ-REC-001`—`REQ-REC-005`, `AC-REC-001`—`AC-REC-006`.

DI/background delta: N/A — новых constructors, providers, goroutines и shutdown hooks нет.

## 9. Error propagation, retry и recovery

### CON-ERR-001 — Классификация transition errors

ОБЯЗАН: invalid status, evidence conflict, not-found/owner mismatch, infrastructure failure и cancellation
оставаться различимыми. Защитный post-check выполняется только после typed invalid-transition/conflict:
под принадлежащим position lock повторно читается scoped row; same-evidence `closing|closed` становится
соответствующим no-op, остальные состояния возвращают исходную ошибку с контекстом. Если store сразу
возвращает evidence-aware no-op outcome из заблокированной transaction, это является основным путём;
post-check остаётся защитой совместимости/fake race seam.

НЕ ДОЛЖЕН: arbitrary DB/read/commit error, context cancellation, empty/different evidence или missing
position превращаться в `already_closed`/success.

Причина: допустимое TOCTOU не должно останавливать robot, но неизвестный outcome остаётся fail-safe.
Связи: `REQ-ERR-001`—`REQ-ERR-003`, `AC-ERR-001`—`AC-ERR-005`.

### CON-ERR-002 — Exact pending cleanup

ОБЯЗАН: cleanup под `segMu` повторно сравнить текущий `pending[symbol]` с ожидаемыми requestID,
positionID и intent; store outcome должен подтвердить transition либо same-effect no-op по evidence result.
При terminal state held removal и size sync повторяемы.

НЕ ДОЛЖЕН: conflict, infra error, cancellation, недостоверный success или новый/чужой pending снимать
gate. В частности, success с пустым baseline ID сохраняет pending, а не очищает его перед error.

Причина: gate — fail-safe при неизвестном внешнем эффекте. Связи: `REQ-INV-007`, `REQ-FUNC-010`,
`REQ-ERR-004`, `AC-STATE-002/003`, `AC-EDGE-001/002`, `AC-ERR-003`—`AC-ERR-005`, `ADR-005`.

### CON-ERR-003 — Deferred error owners

ОБЯЗАН: t-65 сохранить текущие external contracts и явно оставить владельцам: durable
`placement_unknown`/safe retry — t-69 (и transport boundary t-41), order-apply fail-closed escalation —
t-51, raw trade replay — t-53.

НЕ ДОЛЖЕН: общий ordering объявляться resolver-ом внешнего effect, добавлять retry budget либо новый
fatal/readiness owner. Ошибка order apply до t-51 остаётся документированным residual risk.

Причина: это независимые terminal policies и persistence scope. Связи: `REQ-ERR-005/006`,
`AC-COMP-004/005`, `AC-DOC-003`.

## 10. Configuration и time

N/A: t-65 не вводит config fields, retry budgets, clocks, ticker, timezone или calendar. Существующие
timestamps передаются как сейчас; concurrency tests не используют wall-clock sleep как oracle.

## 11. Observability

### CON-OBS-001 — Bounded outcome logs и неизменная cardinality

ОБЯЗАН: result path логировать ровно один итог: normal `same_effect_closing|same_effect_closed` на Info/Debug
либо отдельный conflict/error outcome. Поля: robot, run, request, position, current status и bounded order
identity; scoped profile добавляет account. Лог не содержит credentials/full broker payload. Existing
position-size metric обновляется после canonical sync.

НЕ ДОЛЖЕН: requestID, positionID, OrderID, ExecID или IdentityID становиться Prometheus label; t-65 не
регистрирует новую fast-fill metric без writer/lifecycle.

Причина: отличить штатный fast fill от настоящего конфликта без high-cardinality state. Связи:
`REQ-OBS-001`—`REQ-OBS-003`, `AC-OBS-001`—`AC-OBS-003`, `AC-SEC-001`.

Residual trade warning реализуется документацией CON-DOC-001, а не новой metric/error classification.

## 12. Compatibility, rollout и rollback

### CON-COMP-001 — Evidence profile выбран явно

ОБЯЗАН: production implementation использовать scoped profile с обязательными `AccountID` и
`OrderRef.IdentityID`; baseline с непустым совпадающим `close_order_id` допускается только как изолированная
compatibility fixture, не как второй runtime API.

НЕ ДОЛЖЕН: scoped код использовать optional type assertion и raw fallback при отсутствии typed method;
одинаковая строка O/E либо другой account не доказывает same effect.

Причина: порядок t-65→t-63 и t-63→t-65 должен давать одинаковую safety guarantee. Связи:
`REQ-COMP-001`—`REQ-COMP-003`, `REQ-DATA-005`, `AC-COMP-001`—`AC-COMP-003`, `AC-SEC-001`, `ADR-004`.

### CON-COMP-002 — T-41 boundary и consumed revisions

ОБЯЗАН: пересекающиеся изменения t-41 в `position/facade` потребить result/store ordering t-65 и scoped
identity t-63. Acceptance t-65 начинается с уже полученного result/fact; число placement calls и наличие
`PlaceRetry` не входят в oracle. Planner фиксирует t-63 3/3/10 и t-41 2/2/2 либо более новые фактически
потреблённые revisions и повторяет revision gate.

НЕ ДОЛЖЕН: t-41 transport/gate выполнять competing status arbitration; t-65 не изменяет файлы t-41 и не
исправляет её stale документальную ссылку.

Причина: retry/lifecycle меняются независимо от state result. Связи: `REQ-COMP-004`—`REQ-COMP-006`,
`AC-COMP-004/006`.

### CON-COMP-003 — Runtime-only rollout и rollback

ОБЯЗАН: rollout не иметь schema ordering; deploy содержит совместимые runtime/store changes и tests одним
логическим release. Rollback к старому runtime не требует data down и читает те же rows, но возвращает
известный status-race risk; при уже включённом t-63 rollback следует её отдельному maintenance/forward-fix
contract.

НЕ ДОЛЖЕН: t-65 зависеть от скрытой migration или переписывать t-63 identity data.

Причина: t-65 меняет arbitration, не persistent shape. Связи: `REQ-NFR-004`, `REQ-COMP-001`—`REQ-COMP-003`,
`AC-NFR-002`.

## 13. Security, trust boundaries и account isolation

### CON-SEC-001 — Scoped owner не подставляется

ОБЯЗАН: scoped profile проводить `AccountID` через result/event/store/lock/evidence boundary и проверять
persisted position/robot/order owner до effect. Lock key не заменяет SQL account predicate. Synthetic
cross-account collision возвращает not-found/owner/evidence conflict и не меняет state/audit/pending.

НЕ ДОЛЖЕН: caller дописывать ожидаемый account в прочитанный чужой DTO, использовать process-default
account или логировать payload/credentials.

Причина: position ID или raw broker string сами по себе не задают tenant scope. Связи: `REQ-DATA-005`,
`REQ-OBS-002`, `AC-SEC-001`, `AC-COMP-002/003`, `ADR-004`.

Credentials/auth/live authorization: N/A — t-65 не меняет secret boundary и не выполняет broker RPC в
новых местах.

## 14. Performance, backpressure и resources

### CON-PERF-001 — Bounded apply и resources

ОБЯЗАН: position critical section содержать только local re-read, bounded order/store lookups, одну
transition transaction (либо одну trade insert attempt с необходимым recalc) и short canonical sync; context cancellation проходит во все DB calls. Keyed lock
entry удаляется при отсутствии holder/waiter. Разные positions и recovery batch items продолжают apply
независимо.

НЕ ДОЛЖЕН: broker/network wait, retry backoff, subscription receive, весь batch, unbounded goroutine/timer
или account-global queue попадать в section.

Причина: hotfix не должен превращать incident isolation в throughput outage. Связи: `REQ-INV-008`,
`REQ-NFR-001`—`REQ-NFR-003`, `AC-CONC-007`, `AC-NFR-001`, `ADR-001/003`.

## 15. Test architecture

### CON-TEST-001 — Deterministic local state/concurrency seams

ОБЯЗАН: package `position` использовать thread-safe fake store с controllable hooks/barriers до transition,
после row outcome и перед canonical cleanup. Table-driven tests покрывают обе result/stream очередности,
точное окно `result pre-read → stream closes → result apply`, open-result/open-fill, result/order/trade
serialization, все recovery branches, light LoadHeld held/draft schedules, independent position progress, exact pending CAS
и отказные open-result при сохранённом исходном pending (не unknown request). Trade attempt/wait seam
доказывает close progress, fresh recalc и сохранение cancellation/exhaustion/non-retriable effects.

НЕ ДОЛЖЕН: `time.Sleep` быть oracle, live broker/worker transport вызываться, а один `go test -race`
заменять barriers. `-race` запускается дополнительно после deterministic PASS.

Причина: дефект — конкретный interleaving, а не вероятностная data race. Связи: `REQ-CONC-001`—`REQ-CONC-005`,
`REQ-ERR-001`—`REQ-ERR-004`, `AC-CONC-001`—`AC-CONC-007`, `AC-ERR-001`—`AC-ERR-005`.

### CON-TEST-002 — Store integration для serialization и audit

ОБЯЗАН: store tests использовать только `internal/testdb.URL(t)` и DB с suffix `*_test`; два независимых
`*sql.DB`/transactions синхронизируются barriers и доказывают, что поздний writer видит committed
status/evidence первого. Проверяются same/different/empty evidence, один audit на real transition, ноль на
no-op/conflict, все status writers через общий row-lock path, обычный read без transition lock и
cross-account isolation. WithTx tests проверяют staged visibility и caller commit/rollback;
committed API — own commit/no-op и отказ ambient tx до SQL. Runtime component matrix с borrowed context
покрывает полный применимый inventory guards из таблицы CON-DATA-005, отсутствие pending/canon/reconciled/metric/store/RPC
effects внутри book boundary и once consumption. Утверждение не относится к прежним error callbacks/
duration metrics внешнего facade: их контракт не меняется.

Для ReconcileFromOrders ОБЯЗАТЕЛЬНЫ два fixtures с fake reader, настроенным на empty и nonempty snapshot:
с WithTx оба получают ErrPositionAmbientTransaction, reader calls=0, retry wait calls=0,
reconciled/canon/pending/position metrics неизменны; caller затем сам rollback-ит transaction.
Seed включает held/draft symbols с reconciled=false, чтобы обнаружить обход markAllReconciled.
Контрольные вызовы без WithTx проверяют прежний empty-success и nonempty apply-before-gate порядок,
а также отсутствие открытия gate при ошибке apply. Проверяется внешний public method, не его helper.
ReconcileSymbol проверяется с существующим и отсутствующим segment; ReconcileFromTrades — с nil reader
и consumed once. При WithTx ни один early return не маскирует отказ. Это конкретизация AC-DATA-006,
не новый AC и не новая reconciliation policy.
Store integration подтверждает, что rollback не оставляет ни status/audit, ни published book effect.

Scoped setup из T-71 уже использует уникальный account на test/run, адресный FK-safe cleanup и
проверяет cleanup/Close failures. Сохранять его; не возвращать прежние global cleanup или preflight
по чужой legacy history. Наличие чужих immutable fixtures само по себе не блокирует scoped runtime
suite. Подготовленная *_test schema и реальные SQL checks всё ещё обязательны; миграции T-65 не запускает.

НЕ ДОЛЖЕН: integration тест обращаться к production/data DB, `shares_analyzer`, реальным credentials или
полагаться на timing race.

Причина: process-local fake не доказывает isolation независимых соединений. Связи: `REQ-INV-005/006`,
`REQ-DATA-001`—`REQ-DATA-005`, `AC-DATA-001`—`AC-DATA-004`, `AC-CONC-008`, `AC-SEC-001`.

### CON-TEST-003 — Restart/profile/static evidence

ОБЯЗАН: component fixtures пересоздавать facade и whole book отдельно, проверять replay/late facts/no broad
prune; contract fixtures прогоняют baseline и scoped evidence matrix; static checks подтверждают отсутствие
migration, hidden deferred owners, retry-count assertions и high-cardinality labels. Docs assertions
проверяют flow/residual owners.

НЕ ДОЛЖЕН: test profile подменять raw O/E на canonical identity или автоматически очищать ambiguous
pending на lifecycle boundary.

Причина: restart и integration-order guarantees не выводятся из одного unit transition. Связи:
`REQ-REC-001`—`REQ-REC-005`, `REQ-COMP-001`—`REQ-COMP-006`, `AC-REC-001`—`AC-REC-006`,
`AC-COMP-001`—`AC-COMP-006`, `AC-NFR-002`.

## 16. Документация и эксплуатация

### CON-DOC-001 — Фактический close flow и границы исправления

ОБЯЗАН: `docs/robot/position-book.md` показать:

- close signal сохраняет position `open` во время placement;
- успешный persisted result выполняет `open → closing`;
- terminal order stream/reconciliation выполняет `open|closing → closed`;
- process-local position ordering отличается от DB row serialization;
- same-effect no-op требует evidence, а не одного terminal status;
- LoadHeld перечитывает каждый candidate внутри position ordering, не восстанавливает stale held/draft;
- trade insert retry отпускает position на wait и перечитывает её перед следующей attempt;
- direct store WithTx — staged contract, book committed API — own commit; ambient runtime tx запрещён;
- trade-before-order остаётся t-53, `placement_unknown` — t-69, order-apply escalation — t-51;
- `external trade ignored` до t-53 может означать потерю attribution и требует operator investigation.

НЕ ДОЛЖЕН: документ сохранять t-27 flow `MarkClosing` до placement или объявлять весь исходный incident
lossless-исправленным.

Причина: operator/developer contract сейчас устарел относительно t-43. Связи: `REQ-DOC-001`—`REQ-DOC-003`,
`REQ-OBS-004`, `AC-DOC-001`—`AC-DOC-003`, `AC-OBS-004`.

## 17. Change surface

| Путь | Действие | Ответственность изменения | Связи |
|---|---|---|---|
| `internal/store/account_scope.go` | изменить | Shared `FOR SHARE` robot/run parent locks и target-position `FOR UPDATE`; сохранить owner/reparent guards и регрессию всех consumers | CON-DATA-005, CON-SEC-001 |
| `internal/store/position_store.go` | изменить | Private `FOR UPDATE` reader, evidence-aware common transition/outcome, все status writers, ApplyPositionCommitted/command/result, ambient-tx sentinel, общий borrowed/owned core | CON-DATA-002/003/005, CON-ERR-001, CON-SEC-001 |
| `internal/store/robot_infra_store_test.go` | изменить | Shared integration setup удаляет тестовые данные в FK-safe порядке и не подавляет ошибки cleanup | CON-TEST-002 |
| `internal/store/position_store_closing_test.go` | изменить | Same/different/empty close evidence, no-op/audit/error matrix | CON-TEST-002, AC-DATA-001/002 |
| `internal/store/position_store_transition_concurrency_test.go` | создать | Два соединения, row serialization всех transition families, public read semantics | CON-TEST-002, AC-CONC-008, AC-DATA-003/004 |
| `internal/trading_robot/position/shared.go` | изменить | Обязательный ApplyPositionCommitted в обоих consumer interfaces/bound adapter; scoped command/evidence без fallback | CON-ARCH-001, CON-COMP-001, CON-SEC-001 |
| `internal/trading_robot/position/book.go` | изменить | Result входит в ordering; ref-counted registry; committed outcome/canonical sync/exact cleanup; runtime tx guards strategy/result | CON-CONC-001/002/004, CON-OWN-002, CON-ERR-002 |
| `internal/trading_robot/position/order_apply.go` | изменить | Public/locked split, committed transitions, terminal sync; guards ApplyOrderState/ReconcileFromOrders/ReconcileSymbol до RPC/early return/gate | CON-ARCH-002, CON-CONC-001/002, CON-OWN-001/002, CON-DATA-005 |
| `internal/trading_robot/position/trade_apply.go` | изменить | Outer retry + bounded attempt/re-read/recalc + wait callable; guard; прежние dedup/budget/escalation | CON-CONC-001/002/006, CON-OWN-001, CON-DATA-005 |
| `internal/trading_robot/position/book_recovery.go` | изменить | Heavy snapshot и light held/draft lists вне lock; per-position re-read/sync; committed transitions; guards | CON-CONC-002/003/005, CON-LIFE-001, CON-DATA-005 |
| `internal/trading_robot/position/helpers_test.go` | изменить | Thread-safe fake committed API, copy snapshots и deterministic list/read/transition barriers | CON-TEST-001 |
| `internal/trading_robot/position/book_closing_test.go` | изменить | Close и отказная open-result matrix при том же pending, exact cleanup, structured outcome logs | CON-TEST-001, AC-HAPPY-001, AC-STATE-001—005, AC-OBS-001/002 |
| `internal/trading_robot/position/order_apply_test.go` | изменить | Stream-first/result-first и canonical terminal cleanup | CON-TEST-001, AC-CONC-001/002/004 |
| `internal/trading_robot/position/trade_apply_test.go` | изменить | Ordering + wait/live-close/fresh recalc; cancellation/exhaustion/conflict callbacks | CON-TEST-001, AC-CONC-011, AC-ERR-006/007/008 |
| `internal/trading_robot/position/book_recovery_closing_test.go` | изменить | Stale snapshot, same/different evidence и terminal replay | CON-TEST-001/003, AC-CONC-005/006, AC-REC-002—004 |
| `internal/trading_robot/position/book_recovery_confirm_test.go` | изменить | `open|closing` revalidation и canonical sync | CON-TEST-001, AC-CONC-005/006 |
| `internal/trading_robot/position/book_recovery_fallback_test.go` | изменить | `opening|draft` locked apply без re-entry | CON-TEST-001, AC-CONC-006 |
| `internal/trading_robot/position/book_recovery_retry_test.go` | изменить | Broker read/backoff не удерживает position ordering | CON-TEST-001, AC-NFR-001 |
| `internal/trading_robot/position/book_ordering_test.go` | создать | Barrier-driven result/order/trade/recovery interleavings, LoadHeld held/draft и independent progress | CON-TEST-001, AC-CONC-001—007/009/010 |
| `internal/trading_robot/position/trade_recovery.go` | изменить | Ambient-tx guard до tradeRecoveryOnce/GetTrades; сохранить lifecycle/retry владельца | CON-DATA-005 |
| `internal/trading_robot/position/account_identity_test.go` | изменить | Прямые calls insertTradeWithRetry адаптировать к attempt/wait helper; сохранить scoped conflict/replay checks | CON-CONC-006, AC-ERR-008 |
| `internal/trading_robot/position/book_transaction_test.go` | создать | Matrix девяти runtime guards; ReconcileFromOrders empty/nonempty и контроль без WithTx; early-return ветви; отсутствие effects/once consumption/RPC, сохранение reconciled/pending/canon | CON-DATA-005, CON-TEST-002, AC-DATA-006 |
| `internal/trading_robot/position/db_integration_test.go` | изменить | Runtime borrowed-tx refusal + rollback/committed book consistency с реальным store | CON-DATA-005, AC-DATA-006 |
| `internal/store/position_store_transaction_test.go` | создать | Direct borrowed commit/rollback; committed API rejection/commit error/no-op, ownership и audit atomicity | CON-DATA-005, AC-DATA-005/006 |
| `internal/trading_robot/bench/tradepath_bench_test.go` | изменить | Самостоятельный benchPositionStore реализует обязательный committed API и faithful state/evidence snapshots | CON-ARCH-001, CON-COMP-001, VER-003 |
| `docs/robot/position-book.md` | изменить | Актуальный t-43/t-65 flow, два ordering level, evidence и residual scope | CON-DOC-001 |
| `internal/trading_robot/position/facade.go` | не трогать в t-65 | Placement retry/lifecycle пересекается с t-41; result oracle не зависит от retry count | CON-COMP-002, CON-SCOPE-001 |
| `internal/types/order_ref.go` | не трогать в t-65 | Scoped identity поставляет t-63; t-65 только потребляет | CON-COMP-001, CON-SEC-001 |
| `internal/di/factory.go`, `internal/di/robot_process.go` | не трогать в t-65 | Нет нового component/config/lifecycle wiring | CON-SCOPE-001 |
| `internal/monitoring/position_metrics.go`, `internal/monitoring/order_stream_metrics.go` | не трогать в t-65 | Нового collector/writer нет; existing labels не меняются | CON-OBS-001, CON-SCOPE-001 |
| `migrations/20261001000001_t63_account_identity.sql`, `migrations/20261001000002_t63_broker_identity.sql` | не трогать в t-65 | Scoped schema принадлежит t-63; новая migration t-65 запрещена | CON-DATA-004, CON-COMP-003 |
| `spec/t-41. price-stream-staleness-closing/constraints.md` | не трогать в t-65 | Stale t-63 revision исправляет владелец t-41 до planning | CON-COMP-002 |
| `spec/t-63. account-identity-scoping/constraints.md` | не трогать в t-65 | Нормативный scoped contract потребляется без переписывания | CON-COMP-001 |

### Полнота interface/call-site surface (VER-003)

`NewPositionBook` сохраняет constructor signature. Consumer `positionStore`, scopedPositionStore и
boundPositionStore в shared.go получают обязательный committed method; runtime status/evidence
apply в book.go/order_apply.go/book_recovery.go переводится на него. Старые direct store методы остаются
для composable callers, но не служат fallback у runtime. CreatePosition и metrics setters сохраняют
signature; runtime guard исключает их участие в caller tx перед публикацией memory effect.

| Implementer/consumer | Адаптация или причина NO-DELTA |
|---|---|
| store.PositionStore | Реализует scoped committed API в position_store.go |
| boundPositionStore | Передаёт bound AccountID, не подставляя его в чужой прочитанный DTO |
| fakePositions в helpers_test.go и wrappers с embedding | Общая реализация нового метода; wrappers, меняющие transition behavior, перехватывают committed entry, а не старый MarkClosing |
| benchPositionStore в bench/tradepath_bench_test.go | Независимый implementer, не наследует fakePositions; обязательная отдельная адаптация, не пустой nil-stub |
| DI robot_process.go: NewPositionBook + BindPositionStore | NO-DELTA constructor: конкретный store удовлетворяет обновлённому adapter interface |
| book_test.go, facade_test.go, signal_price_test.go, async_worker_integration_test.go | NO-DELTA constructors: используют общий fakePositions; существующие тесты входят в compile/regression check |
| book_recovery_confirm_test.go, order_apply_test.go | Используют общий fake; hooks/transition expectations адаптируются в уже указанных artifacts |
| db_integration_test.go, trade_apply_db_test.go, trade_apply_e2e_test.go, trade_recovery_db_test.go | Тот же BindPositionStore над конкретным PositionStore; signature не меняется, NO-DELTA кроме выделенного transaction test в db_integration_test.go |
| account_identity_test.go | Прямой consumer insertTradeWithRetry, меняется вместе с helper contract |

ОБЯЗАН: после implementation выполнить compile-only
`go test -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/...`;
он включает test/benchmark implementers и не запускает benchmarks/integration tests. Это только compile
evidence, не замена behavioral AC. Если test initializer требует БД, применяются testdb guard и *_test,
а SKIP не считается behavioral PASS. Targeted deterministic tests запускаются отдельно,
`go test -race ./internal/trading_robot/position` — только дополнительная проверка; DB tests — через
internal/testdb.URL(t). Прямые store WithTx callers не переводятся на committed API: их contract сохранён.
Перед реализацией сверить caller/implementer inventory с завершённой t-63 surface; новый путь
маршрутизировать в архитектурное уточнение, а не молча расширять implementation artifacts.

### Generated/mocks

- N/A: generated/mock artifacts не требуются; test doubles остаются hand-written consumer-side fakes.
- На этапе реализации `make generate` запрещён; `make mock` не нужен для указанной surface.

### Миграции и порядок выкладки

- T-65 schema migration отсутствует.
- Baseline hotfix может поставляться самостоятельно.
- При наличии t-63 сначала применяется её собственный maintenance/schema contract, затем t-65 собирается
  только со scoped API; смешанный runtime fallback запрещён.
- Пересекающаяся position/facade часть t-41 интегрируется после t-65+t-63 revision gate.

## 18. Явно запрещённые изменения

### CON-SCOPE-001 — Границы t-65

НЕ ДОЛЖЕН scope включать:

| Изменение | Владелец / причина |
|---|---|
| Raw trade inbox, quarantine, late attribution/replay | t-53; ordering не восстанавливает потерянный input |
| Durable placement attempt/`placement_unknown`, safe retry | t-69; нужен отдельный persistent resolver |
| Новый order-apply fatal/readiness/gate owner | t-51; текущий log-and-drop остаётся residual risk |
| Account net-position reconciliation | t-73/t-51; это account aggregate, не row ordering |
| Transport generations/reconnect/fork, удаление retry | t-41; t-65 только совместима с её будущим result path |
| Strategy/side/quantity/risk/close-price semantics | Поведение не относится к наблюдаемой status race |
| Новая schema/migration/identity resolver | REQ-NFR-004 и t-63 |
| Новый metric collector/dashboard/alert | Нет нормативной metric delta; logs/tests дают evidence |

ОБЯЗАН: итоговый diff быть ограничен change surface раздела 17. Любое новое production file или interface
вне него требует новой revision constraints.

Связи: `REQ-ERR-005/006`, `REQ-NFR-004`, `AC-COMP-005`, `AC-NFR-002`, `AC-DOC-003`.

## 19. Трассировка REQ/AC → constraints

| Requirement | Acceptance criteria | Constraints / baseline | Статус |
|---|---|---|---|
| REQ-INV-001 | AC-CONC-001, AC-CONC-002, AC-REC-002, AC-REC-004, AC-CONC-009 | CON-DATA-002/005, CON-CONC-001/003, CON-CONC-005 | покрыто |
| REQ-INV-002 | AC-STATE-001, AC-STATE-002, AC-COMP-002, AC-COMP-003, AC-STATE-005 | CON-DATA-002, CON-COMP-001 | покрыто |
| REQ-INV-003 | AC-HAPPY-001, AC-HAPPY-002, AC-CONC-001, AC-CONC-002 | CON-OWN-001 | покрыто |
| REQ-INV-004 | AC-CONC-001, AC-CONC-003, AC-CONC-004, AC-CONC-005, AC-CONC-009, AC-CONC-010, AC-CONC-011 | CON-CONC-001, CON-CONC-005, CON-CONC-006 | покрыто |
| REQ-INV-005 | AC-CONC-008, AC-DATA-003 | CON-DATA-005 | покрыто |
| REQ-INV-006 | AC-DATA-001, AC-DATA-002, AC-CONC-008, AC-DATA-005, AC-DATA-006 | CON-DATA-002/005, CON-DATA-005 | покрыто |
| REQ-INV-007 | AC-EDGE-001, AC-REC-001, AC-REC-006, AC-CONC-010 | CON-OWN-002, CON-ERR-002, CON-LIFE-001, CON-CONC-005 | покрыто |
| REQ-INV-008 | AC-CONC-007, AC-NFR-001 | CON-CONC-003/004, CON-PERF-001 | покрыто |
| REQ-FUNC-001 | AC-HAPPY-001, AC-DATA-001 | CON-ARCH-001, CON-DATA-002/005 | покрыто |
| REQ-FUNC-002 | AC-STATE-001, AC-STATE-002 | CON-DATA-002, CON-ERR-002 | покрыто |
| REQ-FUNC-003 | AC-CONC-002, AC-STATE-002, AC-EDGE-003 | CON-DATA-002, CON-OWN-002 | покрыто |
| REQ-FUNC-004 | AC-STATE-003 | CON-ARCH-001, CON-ERR-001/002 | покрыто |
| REQ-FUNC-005 | AC-EDGE-002, AC-COMP-002, AC-COMP-003 | CON-DATA-002, CON-COMP-001 | покрыто |
| REQ-FUNC-006 | AC-HAPPY-001, AC-STATE-001, AC-STATE-002, AC-STATE-003, AC-CONC-002, AC-EDGE-002 | CON-ARCH-001, CON-DATA-002, CON-CONC-001 | покрыто |
| REQ-FUNC-007 | AC-HAPPY-002, AC-CONC-003, AC-EDGE-001, AC-STATE-004, AC-STATE-005 | CON-CONC-001, CON-OWN-002, CON-DATA-002, CON-ERR-002 | покрыто |
| REQ-FUNC-008 | AC-CONC-001, AC-CONC-002 | CON-OWN-001, CON-CONC-001 | покрыто |
| REQ-FUNC-009 | AC-CONC-001, AC-CONC-002, AC-CONC-003, AC-EDGE-003, AC-HAPPY-002, AC-STATE-004, AC-DATA-006, AC-CONC-009 | CON-OWN-002, CON-CONC-005, CON-DATA-005 | покрыто |
| REQ-FUNC-010 | AC-EDGE-001, AC-EDGE-003 | CON-OWN-002, CON-ERR-002 | покрыто |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002 | CON-CONC-001, CON-DATA-002/005 | покрыто |
| REQ-CONC-002 | AC-CONC-004, AC-CONC-009, AC-CONC-010, AC-CONC-011, AC-ERR-007 | CON-ARCH-002, CON-CONC-001/002, CON-CONC-005, CON-CONC-006 | покрыто |
| REQ-CONC-003 | AC-CONC-005, AC-REC-004 | CON-CONC-003 | покрыто |
| REQ-CONC-004 | AC-CONC-006, AC-CONC-009, AC-CONC-010 | CON-ARCH-002, CON-CONC-002/003, CON-CONC-005 | покрыто |
| REQ-CONC-005 | AC-NFR-001, AC-CONC-011, AC-ERR-006 | CON-CONC-003, CON-PERF-001, CON-CONC-006 | покрыто |
| REQ-CONC-006 | AC-CONC-008, AC-DATA-003 | CON-DATA-005 | покрыто |
| REQ-CONC-007 | AC-CONC-007 | CON-CONC-004, CON-PERF-001 | покрыто |
| REQ-DATA-001 | AC-DATA-001, AC-CONC-008, AC-DATA-005 | CON-DATA-005 | покрыто |
| REQ-DATA-002 | AC-DATA-002 | CON-DATA-002 | покрыто |
| REQ-DATA-003 | AC-DATA-003, AC-DATA-005 | CON-DATA-005 | покрыто |
| REQ-DATA-004 | AC-DATA-004 | CON-DATA-003 | покрыто |
| REQ-DATA-005 | AC-SEC-001, AC-COMP-002, AC-COMP-003, AC-ERR-008 | CON-COMP-001, CON-SEC-001, CON-CONC-006 | покрыто |
| REQ-REC-001 | AC-REC-001, AC-EDGE-001 | CON-LIFE-001, CON-ERR-002 | покрыто |
| REQ-REC-002 | AC-REC-002 | CON-LIFE-001, CON-DATA-002/005 | покрыто |
| REQ-REC-003 | AC-REC-003, AC-REC-004, AC-CONC-005 | CON-CONC-003, CON-DATA-002 | покрыто |
| REQ-REC-004 | AC-REC-006, AC-CONC-010 | CON-LIFE-001, CON-ERR-002, CON-CONC-005 | покрыто |
| REQ-REC-005 | AC-REC-005 | CON-LIFE-001, CON-CONC-001 | покрыто |
| REQ-ERR-001 | AC-ERR-001, AC-ERR-002, AC-ERR-003 | CON-ERR-001 | покрыто |
| REQ-ERR-002 | AC-ERR-004, AC-ERR-005, AC-DATA-006, AC-ERR-006, AC-ERR-007, AC-ERR-008 | CON-ERR-001/002, CON-DATA-005, CON-CONC-006 | покрыто |
| REQ-ERR-003 | AC-CONC-001, AC-CONC-002, AC-ERR-003 | CON-ERR-001, CON-DATA-002 | покрыто |
| REQ-ERR-004 | AC-STATE-002, AC-STATE-003, AC-ERR-003, AC-ERR-004, AC-ERR-005, AC-STATE-004, AC-STATE-005, AC-DATA-006, AC-REC-006 | CON-ERR-002, CON-DATA-002, CON-DATA-005 | покрыто |
| REQ-ERR-005 | AC-COMP-004, AC-COMP-005 | CON-ERR-003, CON-COMP-002, CON-SCOPE-001 | покрыто |
| REQ-ERR-006 | AC-COMP-005, AC-DOC-003 | CON-ERR-003, CON-DOC-001, CON-SCOPE-001 | покрыто |
| REQ-COMP-001 | AC-COMP-001 | CON-COMP-001/003 | покрыто |
| REQ-COMP-002 | AC-COMP-002, AC-COMP-003, AC-DATA-005, AC-ERR-008 | CON-COMP-001/003, CON-SEC-001, CON-DATA-005, CON-CONC-006 | покрыто |
| REQ-COMP-003 | AC-COMP-003 | CON-COMP-001/003 | покрыто |
| REQ-COMP-004 | AC-COMP-004 | CON-COMP-002 | покрыто |
| REQ-COMP-005 | AC-COMP-004 | CON-COMP-002, CON-ERR-003 | покрыто |
| REQ-COMP-006 | AC-COMP-006 | CON-COMP-002 | покрыто |
| REQ-OBS-001 | AC-OBS-001 | CON-OBS-001 | покрыто |
| REQ-OBS-002 | AC-OBS-002, AC-SEC-001 | CON-OBS-001, CON-SEC-001 | покрыто |
| REQ-OBS-003 | AC-OBS-003 | CON-OBS-001 | покрыто |
| REQ-OBS-004 | AC-OBS-004, AC-DOC-003 | CON-DOC-001 | покрыто |
| REQ-NFR-001 | AC-NFR-001, AC-CONC-011, AC-ERR-006, AC-ERR-007 | CON-CONC-003, CON-PERF-001, CON-CONC-006 | покрыто |
| REQ-NFR-002 | AC-CONC-006 | CON-CONC-002 | покрыто |
| REQ-NFR-003 | AC-CONC-007 | CON-CONC-004, CON-PERF-001 | покрыто |
| REQ-NFR-004 | AC-NFR-002 | CON-DATA-004, CON-COMP-003, CON-SCOPE-001 | покрыто |
| REQ-DOC-001 | AC-DOC-001 | CON-DOC-001 | покрыто |
| REQ-DOC-002 | AC-DOC-002 | CON-DOC-001 | покрыто |
| REQ-DOC-003 | AC-DOC-003 | CON-DOC-001, CON-SCOPE-001 | покрыто |

Все общие Go formatting/error wrapping/test naming правила: `NO-DELTA` к применимым skills раздела 1.

## 20. Реализуемость и зависимости

| Зависимость/риск | Проверка | Результат | Влияние |
|---|---|---|---|
| Existing local owner | `bookSegment.posMu` уже используется order/trade | Реализуемо расширением, не новым component | ADR-001; result/recovery входят в тот же owner |
| Cross-process serialization | `transition` уже объединяет mutation+audit, но не lock row | Реализуемо private `FOR UPDATE` reader | ADR-002; schema не нужна |
| Recovery external I/O | `RestorePositions` получает broker snapshot до per-position helpers | Реализуемо public/locked split и re-read | ADR-003; RPC остаётся вне lock |
| Result TOCTOU | `applyCloseResult` делает `GetPositionByID` до `MarkClosing` | Подтверждённый defect seam | Удалить status-only pre-check как решение |
| Open-result regression | `applyOpenResult` пишет snapshot в канон без общего ordering | Подтверждено | Result должен захватывать position lock |
| Pending ownership | `delete(pending, symbol)` используется без CAS | Реализуем exact helper без schema | ADR-005 |
| T-63 identity | Constraints revision 10 задаёт AccountID/IdentityID; t-63 COMPLETE | Scoped interface обязателен в production | CON-COMP-001 |
| T-41 overlap | Constraints revision 2 меняет facade retry и потребляет t-63 | Функционально независимо; пересечение требует rebase gate | CON-COMP-002 |
| t-41 stale revision | T-41 ссылается на t-63 constraints revision 3 вместо 10 | Не блокирует t-65 | Владелец t-41 исправляет до planning |
| Docs drift | `position-book.md` показывает pre-placement `MarkClosing` | Явная change surface | CON-DOC-001 |
| Light startup | runner → facade → LoadHeld не проходит heavy recovery | Явный per-candidate acquire/re-read/sync | CON-CONC-005; AC-CONC-009/010 |
| Trade retry | insertTradeWithRetry ожидает под lock; pre-retry p.Status устаревает | Attempt/wait helper + fresh read на каждой попытке | CON-CONC-006; AC-CONC-011, AC-ERR-006—008 |
| Borrowed tx | inTx использует GetTx без commit; t-63 требует сохранить это | Composable error-only API + обязательный committed runtime API | CON-DATA-005; AC-DATA-005/006 |
| Внешние recovery wrappers | ReconcileFromOrders вызывает markAllReconciled даже при пустом resp; ReconcileSymbol имеет early return без segment | Полный применимый inventory guards до RPC/early return, включая T-50 catch-up; для wrappers не полагаться на вложенный apply | CON-DATA-005, CON-TEST-002; VER-005 повторного прохода |
| Interface surface | benchPositionStore — отдельный implementer; account_identity_test вызывает retry helper | Добавлены точные artifacts и compile gate | Раздел 17; VER-003 |
| Dirty checkout | Checkout содержит несвязанные пользовательские изменения; t-63 завершена | Исходные изменения сохраняются; они не считаются t-65 delta | Implementation сверяет фактическую change surface с baseline |

## 21. Профиль полноты архитектуры

| Аспект | Применим | CON / почему N/A |
|---|---|---|
| Components/ownership | да | CON-ARCH-001/002, CON-OWN-001/002 |
| Data/migrations | да | CON-DATA-002—005; CON-DATA-001 SUPERSEDED; migrations N/A с явным запретом |
| Concurrency/I/O | да | CON-CONC-001—006 |
| Lifecycle/DI/background | да | CON-LIFE-001; новые DI/background components N/A |
| Errors/recovery | да | CON-ERR-001—003, CON-CONC-003/006, CON-DATA-005 |
| Config/time | нет | Новых параметров/clock/calendar нет |
| Observability | да | CON-OBS-001, CON-DOC-001 |
| Security/trust/account isolation | да | CON-SEC-001 |
| Performance/backpressure/resources | да | CON-PERF-001, CON-CONC-004 |
| Test architecture | да | CON-TEST-001—003 |
| Compatibility/rollout/docs | да | CON-COMP-001—003, CON-DOC-001 |

## 22. Решения и оставшаяся verification

- SCR-65-007: проектное решение зафиксировано в CON-DATA-005: `FOR SHARE` на robot/run parents,
  scoped `FOR UPDATE` на целевую position, owner revalidation и неизменный caller lock order.
  Исполнение ещё должно доказать AC-CONC-007 на двух SQL connections и regression общих helper consumers.
- SCR-65-008: проектное решение зафиксировано в CON-CONC-006: общий ref-counted PositionBook lock
  registry, exact orphan replay до parent read/segment creation, release/reacquire между retry attempts.
  Исполнение должно доказать полное покрытие mutation entrypoints, корректный refcount lifecycle и
  AC-COMP-007/AC-CONC-004/009–011.
- Актуальная спецификация r3/r6/r7 получила SPEC-003: исправить VER-007—009 и выполнить независимую
  delta review. T-50 catch-up entrypoints присутствуют в d296 HEAD; обязательны static caller/guard
  inventory и будущие behavior tests, но отдельный перенос кода не нужен.

### Исторические решения прежней ревизии

- Нет. Product semantics, evidence profiles, terminal owner и deferred scope определены requirements/AC.
- T-63 COMPLETE и не блокирует t-65. Production runtime использует scoped profile; baseline raw-ID
  semantics допустимы только в изолированной compatibility fixture и не образуют второй runtime API.

## 23. Коррекция verification revisions 1/2 и downstream impact

| Finding | Внесённая коррекция | Статус |
|---|---|---|
| VER-001 | AC-CONC-009/010; CON-CONC-005; light LoadHeld change/test surface | Внесено автором, ожидает независимой 03 |
| VER-002 | AC-CONC-011, AC-ERR-006—008; ADR-007, CON-CONC-006; attempt/wait/owner/recalc/error effects | Внесено автором, ожидает независимой 03 |
| VER-003 | benchPositionStore и direct helper tests в разделе 17, compile gate всех consumers | Внесено автором, ожидает независимой 03 |
| VER-004 | AC-STATE-004/005; CON-DATA-002, отказ без mutation/held/cleanup при том же pending | Внесено автором, ожидает независимой 03 |
| VER-005 | Revision 2: owned/borrowed API и tombstone CON-DATA-001; revision 3: девять runtime guards, внешние order recovery wrappers, empty/nonempty/early-return matrix и граница caller callbacks | Коррекция остатка из verification revision 2 внесена, ожидает повторной 03 |
| VER-006 | Requirements header нормализован editorial-only; REQ revision 1 сохранена | Внесено автором, ожидает независимой 03 |

История: verification revision 1 проверял 1/1/1; verification revision 2 проверил 1/2/2 и закрыл
VER-001—004/006, оставив VER-005 OPEN в части внешнего recovery guard. Второй проход по явному указанию
пользователя выполнен в авторской сессии; он не заявлен независимым. Строки таблицы для прежних исправлений
сохраняют историю authoring, актуальные verdicts принадлежат verification.md.

Текущая lineage: REQ1 → AC2 → CON3. Verification revision 2 теперь STALE; его finding/status здесь
не переопределяется и VER-005 не объявляется RESOLVED автором. Следующая 03 проверяет полную текущую
спецификацию и закрытие empty-snapshot обхода. По умолчанию требуется новая независимая сессия;
предыдущее исключение не выдаётся за выполненный gate независимости. Plan/status отсутствуют,
implementation не начата; переход в planning до current verification/approval запрещён.

## 24. Documentation/knowledge impact

- Production docs artifact: docs/robot/position-book.md включён в раздел 17 (CON-DOC-001).
- После реализации по knowledge-update gate проверить существующие domain skills
  trading-position.md (LoadHeld/ordering и trade retry), store.md (borrowed/committed transaction boundary)
  и trading-executor.md (result только acceptance, evidence-aware cleanup).
- Сейчас skills не переписываются по проектному решению до implementation evidence и approval diff;
  новый domain skill не требуется. Core/metrics/transport contracts — NO-DELTA.
- Constraints учитывают store/testing skills: borrowed transaction не присваивается book,
  interleavings доказываются deterministic seams, а compile-only не выдаётся за выполненные AC.
