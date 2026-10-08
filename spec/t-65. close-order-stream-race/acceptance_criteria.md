# Критерии приёмки: Линеаризация закрытия позиции при опережающем broker stream (t-65)

Статус: ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ

Ревизия: 6

Основано на requirements revision: 3

Изменения ревизии: 2026-10-05 — зафиксирован production profile scoped на завершённом t-63 (3/3/10);
baseline остаётся только изолированной compatibility fixture. VER-001/002/004/005 — добавлены 10 AC для light-load interleavings,
trade retry, отказных open-result и transaction ownership; прежние 47 AC сохранены.
VER-006 — входной заголовок requirements нормализован editorial-only без изменения revision 1.

Дельта r5 (2026-10-07): AC-DATA-006 — catch-up входы T-50; AC-CONC-007 — SQL shared-parent
проверка; AC-ERR-008 — сохранение текущего identity-refusal routing; AC-COMP-007 — trade replay.
Это авторская актуализация, независимый 03 по дельте ещё не выполнен.

Дельта r6 (2026-10-08): AC-COMP-007 уточнён по REQ-COMP-007 r3; оракул проверяет наблюдаемые
trade/position outcomes и не предписывает внутренний механизм ordering. Независимый 03 ещё не выполнен.

## 1. Стратегия приёмки

- Главный риск доказывается детерминированными сценариями с управляемыми barriers: result-first,
  stream-first и пересечение внутри прежнего окна `read(open) → transition`.
- Бизнес-матрица status/evidence проверяется на unit-уровне; межпроцессная монотонность, атомарность
  status+audit и обычное публичное чтение — на store-integration уровне.
- Recovery проверяется на snapshot/apply boundary без живого брокера: broker reader — контролируемый fake,
  локальный apply — production path.
- Account/identity compatibility проверяется двумя профилями: baseline с непустым `close_order_id` и
  scoped-профиль t-63 с `AccountID`/`OrderRef.IdentityID`. Фактическая ветка реализации использует профиль,
  соответствующий зафиксированным consumed revisions.
- Документация, отсутствие schema/migration t-65, high-cardinality labels и межзадачные границы проверяются
  статически. Manual-only evidence не требуется.
- `-race` и повторяемый stress допускаются только как дополнительное evidence после детерминированных AC.

## 2. Матрица покрытия требований

| Requirement | Acceptance criteria | Роли сценариев | Уровень | Статус |
|---|---|---|---|---|
| REQ-INV-001 | AC-CONC-001, AC-CONC-002, AC-REC-002, AC-REC-004, AC-CONC-009 | terminal + concurrency + replay | unit, component | покрыто |
| REQ-INV-002 | AC-STATE-001, AC-STATE-002, AC-COMP-002, AC-COMP-003, AC-STATE-005 | positive + negative identity | unit, contract | покрыто |
| REQ-INV-003 | AC-HAPPY-001, AC-HAPPY-002, AC-CONC-001, AC-CONC-002 | single-author | unit | покрыто |
| REQ-INV-004 | AC-CONC-001, AC-CONC-003, AC-CONC-004, AC-CONC-005, AC-CONC-009, AC-CONC-010, AC-CONC-011 | concurrency | unit, component | покрыто |
| REQ-INV-005 | AC-CONC-008, AC-DATA-003 | cross-process | store-integration | покрыто |
| REQ-INV-006 | AC-DATA-001, AC-DATA-002, AC-CONC-008, AC-DATA-005, AC-DATA-006 | atomicity + negative | store-integration | покрыто |
| REQ-INV-007 | AC-EDGE-001, AC-REC-001, AC-REC-006, AC-CONC-010 | ownership + lifecycle | unit, component | покрыто |
| REQ-INV-008 | AC-CONC-007, AC-NFR-001 | isolation + bounded I/O | unit, component | покрыто |
| REQ-FUNC-001 | AC-HAPPY-001, AC-DATA-001 | positive transition | unit, store-integration | покрыто |
| REQ-FUNC-002 | AC-STATE-001, AC-STATE-002 | idempotent + conflict | unit | покрыто |
| REQ-FUNC-003 | AC-CONC-002, AC-STATE-002, AC-EDGE-003 | terminal cleanup + conflict | unit | покрыто |
| REQ-FUNC-004 | AC-STATE-003 | invalid states | unit | покрыто |
| REQ-FUNC-005 | AC-EDGE-002, AC-COMP-002, AC-COMP-003 | empty + scoped identity | unit, contract | покрыто |
| REQ-FUNC-006 | AC-HAPPY-001, AC-STATE-001, AC-STATE-002, AC-STATE-003, AC-CONC-002, AC-EDGE-002 | complete matrix | unit | покрыто |
| REQ-FUNC-007 | AC-HAPPY-002, AC-CONC-003, AC-EDGE-001, AC-STATE-004, AC-STATE-005 | late open result | unit | покрыто |
| REQ-FUNC-008 | AC-CONC-001, AC-CONC-002 | terminal broker fact | unit | покрыто |
| REQ-FUNC-009 | AC-CONC-001, AC-CONC-002, AC-CONC-003, AC-EDGE-003, AC-HAPPY-002, AC-STATE-004, AC-DATA-006, AC-CONC-009 | memory/persistence consistency | unit | покрыто |
| REQ-FUNC-010 | AC-EDGE-001, AC-EDGE-003 | cleanup scope + idempotency | unit | покрыто |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002 | both orders | unit | покрыто |
| REQ-CONC-002 | AC-CONC-004, AC-CONC-009, AC-CONC-010, AC-CONC-011, AC-ERR-007 | common local ordering | component | покрыто |
| REQ-CONC-003 | AC-CONC-005, AC-REC-004 | recovery revalidation | unit | покрыто |
| REQ-CONC-004 | AC-CONC-006, AC-CONC-009, AC-CONC-010 | all recovery branches | unit | покрыто |
| REQ-CONC-005 | AC-NFR-001, AC-CONC-011, AC-ERR-006 | external I/O boundary | component | покрыто |
| REQ-CONC-006 | AC-CONC-008, AC-DATA-003 | persistent concurrency | store-integration | покрыто |
| REQ-CONC-007 | AC-CONC-007 | entity isolation | unit | покрыто |
| REQ-DATA-001 | AC-DATA-001, AC-CONC-008, AC-DATA-005 | atomic mutation/audit | store-integration | покрыто |
| REQ-DATA-002 | AC-DATA-002 | same-target evidence | store-integration | покрыто |
| REQ-DATA-003 | AC-DATA-003, AC-DATA-005 | common transition contract | store-integration, static | покрыто |
| REQ-DATA-004 | AC-DATA-004 | read contract | store-integration | покрыто |
| REQ-DATA-005 | AC-SEC-001, AC-COMP-002, AC-COMP-003, AC-ERR-008 | account isolation | store-integration, contract | покрыто |
| REQ-REC-001 | AC-REC-001, AC-EDGE-001 | robot restart + stale result | component, unit | покрыто |
| REQ-REC-002 | AC-REC-002 | process restart | component | покрыто |
| REQ-REC-003 | AC-REC-003, AC-REC-004, AC-CONC-005 | compatible/incompatible replay | unit | покрыто |
| REQ-REC-004 | AC-REC-006, AC-CONC-010 | no broad prune | component | покрыто |
| REQ-REC-005 | AC-REC-005 | late process fact | component | покрыто |
| REQ-ERR-001 | AC-ERR-001, AC-ERR-002, AC-ERR-003 | post-conflict classification | unit | покрыто |
| REQ-ERR-002 | AC-ERR-004, AC-ERR-005, AC-DATA-006, AC-ERR-006, AC-ERR-007, AC-ERR-008 | infrastructure + cancellation | unit | покрыто |
| REQ-ERR-003 | AC-CONC-001, AC-CONC-002, AC-ERR-003 | false critical + real conflict | unit, component | покрыто |
| REQ-ERR-004 | AC-STATE-002, AC-STATE-003, AC-ERR-003, AC-ERR-004, AC-ERR-005, AC-STATE-004, AC-STATE-005, AC-DATA-006, AC-REC-006 | pending fail-safe | unit | покрыто |
| REQ-ERR-005 | AC-COMP-004, AC-COMP-005 | deferred placement unknown | contract, static | покрыто |
| REQ-ERR-006 | AC-COMP-005, AC-DOC-003 | deferred order apply escalation | static | покрыто |
| REQ-COMP-001 | AC-COMP-001 | baseline profile | contract | покрыто |
| REQ-COMP-002 | AC-COMP-002, AC-COMP-003, AC-COMP-007, AC-DATA-005, AC-ERR-008 | t-63 integration | contract, component | покрыто |
| REQ-COMP-003 | AC-COMP-003 | alternative integration order | contract, static | покрыто |
| REQ-COMP-004 | AC-COMP-004 | t-41 consumer boundary | contract, static | покрыто |
| REQ-COMP-005 | AC-COMP-004 | retry-neutral oracle | static | покрыто |
| REQ-COMP-006 | AC-COMP-006 | consumed revisions | static | покрыто |
| REQ-OBS-001 | AC-OBS-001 | normal no-op log | unit | покрыто |
| REQ-OBS-002 | AC-OBS-002, AC-SEC-001 | conflict log + redaction | unit | покрыто |
| REQ-OBS-003 | AC-OBS-003 | cardinality | contract, static | покрыто |
| REQ-OBS-004 | AC-OBS-004, AC-DOC-003 | residual-risk docs | static | покрыто |
| REQ-NFR-001 | AC-NFR-001, AC-CONC-011, AC-ERR-006, AC-ERR-007 | bounded apply boundary | component | покрыто |
| REQ-NFR-002 | AC-CONC-006 | deadlock freedom | unit | покрыто |
| REQ-NFR-003 | AC-CONC-007 | throughput isolation | unit | покрыто |
| REQ-NFR-004 | AC-NFR-002 | schema compatibility | static | покрыто |
| REQ-DOC-001 | AC-DOC-001 | actual flow | static | покрыто |
| REQ-DOC-002 | AC-DOC-002 | ordering/evidence docs | static | покрыто |
| REQ-DOC-003 | AC-DOC-003 | scope boundaries | static | покрыто |

## 3. Основные сценарии

### AC-HAPPY-001 — Принятый close-result переводит `open` только в `closing`

Требования: `REQ-INV-003`, `REQ-FUNC-001`, `REQ-FUNC-006`
Уровень: unit + store-integration

ДАНО позиция `open`, принадлежащий ей close-pending и успешный result с валидным evidence.
КОГДА result применяется без конкурентного broker fact.
ТОГДА persistent status и канон переходят в `closing`, close evidence сохраняется, pending снимается.
ДОЛЖЕН быть ровно один переход `open → closing`.
НЕ ДОЛЖЕН result устанавливать `closed` или удалять held-позицию.

Оракул: status/evidence в store fake, status в каноне, отсутствие только исходного pending.
Детерминизм/evidence: фиксированные request/position/order identity; сеть и реальное время отсутствуют.

### AC-HAPPY-002 — Late open-result сохраняет уже подтверждённый `open`

Требования: `REQ-INV-003`, `REQ-FUNC-007`, `REQ-FUNC-009`
Уровень: unit

ДАНО pending открытия той же position/request и stream уже подтвердил её как `open` с совместимым evidence.
КОГДА поздний успешный open-result применяется к позиции.
ТОГДА одна committed evidence-binding операция подтверждает совместимое open evidence и возвращает authoritative position; persistent status и канон остаются `open`, принадлежащий pending снимается.
ДОЛЖЕН сохраниться актуальный committed `open` snapshot.
НЕ ДОЛЖЕН канон регрессировать в `opening` или создаваться второй terminal fact.

Оракул: одинаковый `open` в persistence/каноне и точный cleanup pending.
Детерминизм/evidence: stream fact применяется до освобождения barrier result.

## 4. Состояния и переходы

### AC-STATE-001 — Same-evidence result для `closing` является no-op

Требования: `REQ-INV-002`, `REQ-FUNC-002`, `REQ-FUNC-006`
Уровень: unit

ДАНО позиция уже `closing` с тем же close evidence и соответствующий pending ещё существует.
КОГДА повторно применяется успешный result этой заявки.
ТОГДА result завершается без ошибки и снимает только принадлежащий pending.
ДОЛЖЕН status/evidence остаться неизменным, число audit events не увеличиться.
НЕ ДОЛЖЕН возникнуть повторный переход либо terminal `closed`.

Оракул: status/evidence до и после равны; audit count неизменен; pending отсутствует.
Детерминизм/evidence: один фиксированный evidence; integration использует только test DB.

### AC-STATE-002 — `closing|closed` с другим или отсутствующим evidence даёт conflict

Требования: `REQ-INV-002`, `REQ-FUNC-002`, `REQ-FUNC-003`, `REQ-FUNC-006`, `REQ-ERR-004`
Уровень: unit

ДАНО позиция `closing` либо `closed`, её сохранённое close evidence и pending result другой заявки либо без evidence.
КОГДА result применяется к позиции.
ТОГДА возвращается различимый state/evidence conflict.
ДОЛЖЕН сохраниться прежний status/evidence, audit и pending.
НЕ ДОЛЖЕН status-only match считаться идемпотентным успехом.

Оракул: table-driven случаи `closing/closed × different/empty`; отсутствие mutation и нового audit.
Детерминизм/evidence: фиксированные разные identities без случайных UUID.

### AC-STATE-003 — Несовместимый status либо отсутствующая позиция не маскируются

Требования: `REQ-FUNC-004`, `REQ-FUNC-006`, `REQ-ERR-004`
Уровень: unit

ДАНО успешный close-result и исходный pending, а актуальная позиция отсутствует либо имеет `draft`,
`opening` или `failed`.
КОГДА result применяется.
ТОГДА возвращается различимая ошибка состояния.
ДОЛЖЕН сохраниться pending и фактический status существующей позиции.
НЕ ДОЛЖЕН логический исход называться `already_closed` или выполнять cleanup.

Оракул: table-driven набор четырёх состояний с одинаковым error/no-mutation outcome.
Детерминизм/evidence: явный fixture для каждого состояния; отсутствие позиции задаётся отдельно.

### AC-STATE-004 — Late open-result не воскрешает отсутствующую или несовместимую позицию

Требования: `REQ-FUNC-007`, `REQ-FUNC-009`, `REQ-ERR-004`
Уровень: unit

ДАНО существующий open-pending с тем же RequestID, а его позиция отсутствует либо имеет
`draft|closing|closed|failed`; result успешен и содержит evidence исходной заявки.
КОГДА применяется этот open-result, включая порядок accepted → stream reject → failed → late result.
ТОГДА возвращается различимая ошибка состояния, а не штатный late-result success.
ДОЛЖЕН исходный pending сохраниться; при отказе initial evidence-binding persistence, audit, held-индексы и position size не меняются.
НЕ ДОЛЖНА terminal/failed позиция появиться в held, а missing — создаться.

Оракул: table по всем пяти состояниям; fixtures сохраняют pending, чтобы пройти реальную ветку open apply,
а не unknown-request early return. Position берётся из pending, не из отсутствующего поля result.PositionID.
Детерминизм/evidence: reject применяется до release result; сравниваются оба held-индекса, audit и pending.

### AC-STATE-005 — Open-result с несовместимым evidence того же request отклоняется

Требования: `REQ-FUNC-007`, `REQ-INV-002`, `REQ-ERR-004`
Уровень: unit + contract

ДАНО позиция `opening|open`, исходный open-pending с тем же RequestID и успешный result;
evidence result пусто, относится к другой заявке, позиции либо account.
КОГДА open-result проходит атомарную committed evidence-binding проверку.
ТОГДА возвращается различимая evidence/scope ошибка до любой мутации.
ДОЛЖНЫ сохраниться текущие status/evidence, audit, канон, position size и исходный pending; отдельная предварительная запись identity запрещена.
НЕ ДОЛЖЕН совпавший RequestID или status заменять доказательство той же заявки.

Оракул: matrix `opening/open × empty/different-order/different-position/different-account`;
baseline использует применимые raw fixtures, scoped — AccountID/OrderRef.IdentityID без fallback.
Детерминизм/evidence: разные synthetic identities, position mismatch задаётся владельцем order evidence;
unknown-request fixture не считается покрытием этого AC.

## 5. Данные и persistence

### AC-DATA-001 — Реальный переход и audit фиксируются атомарно

Требования: `REQ-INV-006`, `REQ-FUNC-001`, `REQ-DATA-001`
Уровень: store-integration

ДАНО сохранённая `open` позиция и валидное close evidence.
КОГДА выполняется допустимый переход в `closing`.
ТОГДА после commit одновременно видны новый status/evidence и ровно один audit `open → closing`.
ДОЛЖЕН audit ссылаться на то же evidence, что позиция.
НЕ ДОЛЖНО наблюдаться состояние «status изменён без event» либо «event есть без status» после ошибки операции.

Оракул: чтение позиции и audit после success; отдельный инъецированный fail до commit оставляет оба без изменения.
Детерминизм/evidence: уникальные test-only IDs; `internal/testdb.URL(t)`.

### AC-DATA-002 — Same-target store transition проверяет evidence

Требования: `REQ-INV-006`, `REQ-DATA-002`
Уровень: store-integration

ДАНО позиция уже находится в target status с сохранённым close evidence A.
КОГДА операция повторяется сначала с A, затем с evidence B.
ТОГДА повтор A является no-op, а B возвращает различимый conflict.
ДОЛЖЕН audit count остаться неизменным в обоих повторах.
НЕ ДОЛЖЕН B перезаписать сохранённое evidence.

Оракул: status/evidence и audit count после каждого вызова.
Детерминизм/evidence: A и B — фиксированные разные evidence одной test-позиции.

### AC-DATA-003 — Общий transition contract не допускает lost update

Требования: `REQ-INV-005`, `REQ-DATA-003`, `REQ-CONC-006`
Уровень: store-integration + static

ДАНО пары конкурирующих допустимого и terminal переходов для close и одного не-close status path.
КОГДА операции стартуют из независимых соединений по одной позиции.
ТОГДА итог эквивалентен одному допустимому последовательному порядку.
ДОЛЖЕН каждый фактически применённый переход иметь один audit event, а отклонённый — ни одного.
НЕ ДОЛЖЕН поздний writer сохранять решение по устаревшему status.

Оракул: table-driven пары, final status/evidence и полная последовательность audit.
Детерминизм/evidence: координированный старт; static inventory подтверждает отсутствие обходного status writer.

### AC-DATA-004 — Публичное чтение сохраняет обычную read-семантику

Требования: `REQ-DATA-004`
Уровень: store-integration

ДАНО одна незавершённая mutation-операция позиции и отдельный публичный read той же позиции.
КОГДА read выполняется до завершения mutation.
ТОГДА он завершается в ограниченный тестовый deadline и возвращает последний committed snapshot.
ДОЛЖЕН read оставаться без status/audit side effect.
НЕ ДОЛЖЕН публичный read приобретать mutation-only ожидание или изменять переход.

Оракул: завершение read по управляемому barrier, committed snapshot и неизменный audit.
Детерминизм/evidence: две test DB connections, bounded context; без sleep как oracle.

### AC-DATA-005 — Внешняя store-транзакция сохраняет атомарность и владение commit

Требования: `REQ-INV-006`, `REQ-DATA-001`, `REQ-DATA-003`, `REQ-COMP-002`
Уровень: store-integration

ДАНО caller открыл транзакцию и передал её существующему публичному store transition;
независимый reader видит исходную позицию.
КОГДА transition завершился без ошибки, но caller затем выполняет rollback.
ТОГДА позиция и audit остаются исходными.
ДОЛЖНЫ промежуточные mutation/audit быть видны внутри caller transaction, но не независимому reader.
НЕ ДОЛЖЕН store самостоятельно commit/rollback чужую transaction или трактовать nil как durable outcome.

Оракул: caller может завершить свою всё ещё открытую transaction; rollback убирает обе записи.
Контрольный прогон с caller commit публикует status/evidence и ровно один audit вместе.
Детерминизм/evidence: две connections, barriers до caller commit/rollback; только test DB.

### AC-DATA-006 — Незакоммиченный исход не публикуется в PositionBook

Требования: `REQ-INV-006`, `REQ-FUNC-009`, `REQ-ERR-002`, `REQ-ERR-004`
Уровень: component + store-integration

ДАНО существующий pending и согласованные committed store/canon snapshots;
runtime apply передан context внешней ещё не завершённой transaction.
КОГДА такой apply пытается подтвердить результат и caller затем откатывает transaction.
ТОГДА apply не сообщает подтверждённый успех; канон, pending, held и position size остаются исходными.
ДОЛЖЕН отказ быть различим, а transaction оставаться под управлением caller.
НЕ ДОЛЖНА последующая отмена внешней transaction оставлять память с несуществующим durable effect.

Оракул: результат/error и snapshots до/после rollback; fake фиксирует отсутствие публикации.
Store-integration доказывает отсутствие hidden commit; обычный вызов без внешней transaction
по AC-DATA-001 подтверждает outcome только после commit. Commit error покрывает AC-ERR-004.
Детерминизм/evidence: явная caller transaction и bounded contexts, без live broker.

Дополнение AC-DATA-006 для integration baseline с T-50: проверить также ReconcileFromOrdersForCatchUp,
ApplyOrderStateForCatchUp и ReconcileFromTradesForCatchUp. Ambient tx отклоняется до первого reader,
apply/attribution/coverage, metrics и успешного early return. Матрица включает empty/nonempty snapshot,
missing reader, unattributed fact и обычный context без tx. Ошибка остаётся различимой внутри typed
ReconciliationError; SourceApplied не публикуется. На локальном baseline без этих методов эта часть
PENDING до интеграции, а не SKIP/PASS.

## 6. Граничные случаи

### AC-EDGE-001 — Старый result не снимает новый pending

Требования: `REQ-INV-007`, `REQ-FUNC-007`, `REQ-FUNC-010`, `REQ-REC-001`
Уровень: unit

ДАНО поздний result старого request и новый pending того же symbol с другим request либо position.
КОГДА старый result достигает cleanup path.
ТОГДА новый pending остаётся без изменения.
ДОЛЖЕН cleanup затронуть только полное совпадение request+position+evidence.
НЕ ДОЛЖЕН один symbol считаться достаточным ключом владения.

Оракул: содержимое pending до/после и отсутствие mutation новой position.
Детерминизм/evidence: два фиксированных request и две явные position identities.

### AC-EDGE-002 — Пустое baseline evidence отклоняется

Требования: `REQ-FUNC-005`, `REQ-FUNC-006`
Уровень: unit

ДАНО `open`, `closing` и `closed` fixtures и успешный close-result без обязательного baseline order ID.
КОГДА result применяется к каждому fixture.
ТОГДА возвращается недостоверный-success/evidence error.
ДОЛЖЕН status, audit и pending остаться без terminal cleanup.
НЕ ДОЛЖЕН пустой ID быть сохранён либо принят как same effect.

Оракул: table-driven status matrix, error class, отсутствие mutation.
Детерминизм/evidence: пустая строка задаётся явно.

### AC-EDGE-003 — Terminal cleanup повторяем при уже пустом held-каноне

Требования: `REQ-FUNC-003`, `REQ-FUNC-009`, `REQ-FUNC-010`
Уровень: unit

ДАНО same-evidence `closed` позиция, уже отсутствующая в held-индексах, и принадлежащий pending.
КОГДА terminal cleanup выполняется повторно.
ТОГДА операция завершается без ошибки и снимает pending.
ДОЛЖЕН position-size остаться terminal-значением, status/audit — неизменными.
НЕ ДОЛЖЕН повтор создавать held entry или новый event.

Оракул: пустые held-индексы, terminal metric, audit count и pending.
Детерминизм/evidence: фиксированный closed snapshot без предварительного held add.

## 7. Конкурентность и isolation

### AC-CONC-001 — Result-first пересечение завершается `closing → closed`

Требования: `REQ-INV-001`, `REQ-INV-004`, `REQ-FUNC-008`, `REQ-CONC-001`, `REQ-ERR-003`
Уровень: unit/component

ДАНО `open` позиция, pending и same-evidence close result; result остановлен после актуального чтения,
а terminal order fact запущен конкурентно.
КОГДА barrier разрешает result завершить apply первым.
ТОГДА result фиксирует `closing`, затем order fact фиксирует `closed`.
ДОЛЖЕН итог в persistence/каноне быть `closed`, pending отсутствовать, false critical callback не вызываться.
НЕ ДОЛЖЕН возникнуть `closed → closing` либо остаться held/ненулевая terminal metric.

Оракул: упорядоченный trace операций, final state, audit `open→closing→closed`, callbacks и pending.
Детерминизм/evidence: barrier внутри целевого окна; stress/`-race` только дополнительно.

### AC-CONC-002 — Stream-first пересечение завершается terminal no-op result

Требования: `REQ-INV-001`, `REQ-FUNC-003`, `REQ-FUNC-008`, `REQ-CONC-001`, `REQ-ERR-003`
Уровень: unit/component

ДАНО `open` позиция, pending и terminal order fact той же close-заявки.
КОГДА barrier разрешает order fact выполнить `open → closed` до apply result.
ТОГДА поздний result выполняет same-evidence terminal cleanup без status transition.
ДОЛЖЕН итог быть `closed`, audit содержать только реальный `open → closed`, pending/held отсутствовать.
НЕ ДОЛЖЕН возникнуть false critical или audit `closed → closing`.

Оракул: final state, audit trace, callback count, pending/held/metric.
Детерминизм/evidence: точный stream-first barrier; повтор под `-race` — дополнительный evidence.

### AC-CONC-003 — Open-result и open-fill не регрессируют канон

Требования: `REQ-INV-004`, `REQ-FUNC-007`, `REQ-FUNC-009`
Уровень: unit

ДАНО `opening` позиция и совместимые open result/fill для одной заявки.
КОГДА два источника пересекаются в обоих управляемых порядках, включая гонку initial evidence binding и active order stream.
ТОГДА committed evidence binding линеаризуется атомарно; несовместимый проигравший результат отклоняется без побочных эффектов, а итоговый persistent status и канон равны `open`.
ДОЛЖЕН pending результата быть снят только после применения актуального snapshot.
НЕ ДОЛЖЕН канон остаться `opening` после подтверждённого `open`.

Оракул: два table-driven schedule, final DB/canon/pending.
Детерминизм/evidence: barriers; без probabilistic stress как единственного oracle.

### AC-CONC-004 — Result/order/trade одной позиции эквивалентны последовательному порядку

Требования: `REQ-INV-004`, `REQ-CONC-002`
Уровень: component

ДАНО одна позиция и совместимые result, order fact и trade fact.
КОГДА три apply-операции запускаются конкурентно с контролируемой перестановкой.
ТОГДА final status/canon и сохранённый trade соответствуют одному допустимому последовательному порядку.
ДОЛЖЕН каждый fact примениться не более одного раза.
НЕ ДОЛЖНЫ потеряться status update, trade либо cleanup.

Оракул: заранее перечисленные допустимые final traces и отсутствие double effect.
Детерминизм/evidence: ограниченный набор управляемых schedules; `-race` дополнительно.

### AC-CONC-005 — Recovery revalidates snapshot после live terminal fact

Требования: `REQ-CONC-003`, `REQ-INV-004`, `REQ-REC-003`
Уровень: unit/component

ДАНО recovery получил snapshot для `open|closing`, затем остановлен до локального apply, а live stream
перевёл ту же позицию в `closed`.
КОГДА recovery продолжает apply старого snapshot.
ТОГДА он использует актуальный `closed` и не применяет обратный переход.
ДОЛЖЕН status/audit/canon остаться terminal.
НЕ ДОЛЖЕН предварительно прочитанный snapshot стать основанием `closed → closing|open`.

Оракул: snapshot trace, повторное наблюдаемое чтение и final state.
Детерминизм/evidence: barrier между snapshot и apply; table `open/closing`.

### AC-CONC-006 — Recovery ветки завершаются без повторного входа и deadlock

Требования: `REQ-CONC-004`, `REQ-NFR-002`
Уровень: unit

ДАНО recovery fixtures `open`, `closing`, `opening`, `draft`, включая ветку делегирования opening.
КОГДА каждая position-specific apply пересекается с совместимым live fact.
ТОГДА операция завершается в bounded test deadline и применяет актуальный допустимый исход.
ДОЛЖЕН каждый fixture завершиться ровно одним final/no-op result.
НЕ ДОЛЖНО быть зависания, двойного apply или terminal regression.

Оракул: completion channels, final status/audit/canon для table-driven fixtures.
Детерминизм/evidence: controlled barriers и context deadline; sleep не используется как oracle.

### AC-CONC-007 — Независимая позиция продолжает apply

Требования: `REQ-INV-008`, `REQ-CONC-007`, `REQ-NFR-003`
Уровень: unit/component + store-integration

ДАНО apply позиции A остановлен в локальной persistence-фазе, а позиция B принадлежит тому же robot/account.
КОГДА для B приходит совместимый broker fact.
ТОГДА B завершает apply до освобождения A.
ДОЛЖЕН state B измениться независимо и только в её scope.
НЕ ДОЛЖНА одна позиция создавать robot/account/batch-wide блокировку.

Оракул: completion B до release A и отсутствие mutation A со стороны B.
Детерминизм/evidence: два position ID и отдельные barriers. Дополнительно store-integration на двух
соединениях: позиции одного robot/run/account, A остановлена после захвата своих transition locks,
B должна завершиться до release A. Эта проверка обнаруживает общий parent row lock, который fake
не моделирует; отдельный account или robot для B не удовлетворяет oracle.

### AC-CONC-008 — Два процесса не сохраняют `closed → closing`

Требования: `REQ-INV-005`, `REQ-INV-006`, `REQ-CONC-006`, `REQ-DATA-001`
Уровень: store-integration

ДАНО одна `open` позиция и независимые соединения для terminal close и `MarkClosing`.
КОГДА операции стартуют конкурентно.
ТОГДА итог эквивалентен `open→closed` либо `open→closing→closed`.
ДОЛЖЕН final status быть `closed`, а audit — ровно одной из этих последовательностей.
НЕ ДОЛЖНЫ появиться final `closing`, `closed→closing`, потерянный или лишний audit event.

Оракул: final row и ordered audit events после завершения обеих операций.
Детерминизм/evidence: управляемый конкурентный старт на test DB; повтор — дополнительный stress.

### AC-CONC-009 — LoadHeld не возвращает stale held snapshot после live close

Требования: `REQ-INV-001`, `REQ-INV-004`, `REQ-FUNC-009`, `REQ-CONC-002`, `REQ-CONC-004`
Уровень: component

ДАНО лёгкий startup LoadHeld прочитал held-кандидата `open|closing|opening` и остановлен до записи в канон.
КОГДА live facts доводят позицию до `closed`, а loader продолжает работу со старым списком.
ТОГДА позиция остаётся `closed` и отсутствует в обоих held-индексах.
ДОЛЖЕН position size отражать terminal state, audit остаться равным trace live facts.
НЕ ДОЛЖЕН LoadHeld создавать broker RPC, status transition или воскрешать старый snapshot.

Оракул: table held states; для opening live trace сначала подтверждает open, затем закрывает позицию;
loader перечитывает актуальную позицию. Другой candidate/новый pending не затрагивается.
Детерминизм/evidence: barrier после list read до per-position sync; этот AC не заменяется heavy RestorePositions.

### AC-CONC-010 — LoadHeld не восстанавливает pendingPos по stale draft

Требования: `REQ-INV-004`, `REQ-INV-007`, `REQ-CONC-002`, `REQ-CONC-004`, `REQ-REC-004`
Уровень: component

ДАНО LoadHeld прочитал draft D и остановлен до локальной синхронизации; существующий новый pending
того же symbol принадлежит другому request/position.
КОГДА live apply выводит D из draft в `opening|open|failed`, затем loader продолжает старый список.
ТОГДА draft-marker D в pendingPos отсутствует, а held соответствует актуальному status D.
ДОЛЖНЫ pending нового request и записи других positions сохраниться.
НЕ ДОЛЖЕН loader добавлять устаревший pendingPos, заменять новый request либо делать broad prune.

Оракул: table актуальных состояний, точное содержимое pendingPos/pending/byPos/bySymbol, неизменный audit loader.
Детерминизм/evidence: barrier между draft list read и локальным apply, без broker I/O.

### AC-CONC-011 — Live close проходит во время trade backoff, повтор учитывает closed

Требования: `REQ-INV-004`, `REQ-CONC-002`, `REQ-CONC-005`, `REQ-NFR-001`
Уровень: component

ДАНО первая вставка атрибутированного trade для open-позиции вернула retriable DB error;
trade apply остановлен на контролируемом backoff.
КОГДА order fact той же позиции закрывает её до release backoff, после чего повторная вставка успешна.
ТОГДА close завершается до release ожидания, а завершённый trade apply учитывает текущий closed.
ДОЛЖНЫ final aggregates включать новый trade ровно один раз и совпасть с последовательным close → trade;
held отсутствует, final status closed.
НЕ ДОЛЖНЫ ожидание retry блокировать close, старый open snapshot пропустить recalc либо retry создать дубль.

Оракул: completion close до release wait; fixture с известными суммами/ценами и достаточными entry/exit trades,
final metrics и один trade row. Контрольный compatible replay не создаёт второй insert/effect.
Детерминизм/evidence: управляемое ожидание вместо sleep; число placement retry не является assertion.

## 8. Restart, recovery и replay

### AC-REC-001 — Рестарт робота после terminal cleanup не наследует `in_flight`

Требования: `REQ-INV-007`, `REQ-REC-001`
Уровень: component

ДАНО segment переживает Stop старого facade, позиция доказанно `closed`, поздний same-evidence result применён.
КОГДА запускается новый facade/run и приходит допустимый open signal того же symbol.
ТОГДА сигнал не отклоняется как `in_flight` старого request.
ДОЛЖЕН старый pending отсутствовать, новый request иметь собственную корреляцию.
НЕ ДОЛЖЕН restart очищать или подменять pending нового request.

Оракул: SignalOutcome нового request и содержимое segment pending.
Детерминизм/evidence: тот же segment, последовательно созданные facade/run без живого broker.

### AC-REC-002 — Process restart и replay сохраняют `closed`

Требования: `REQ-INV-001`, `REQ-REC-002`
Уровень: component

ДАНО persistent `closed` с evidence/audit и новый пустой in-memory PositionBook после имитации restart.
КОГДА replay/recovery приносит тот же либо более старый совместимый broker snapshot.
ТОГДА позиция остаётся `closed` и не возвращается в held.
ДОЛЖЕН audit остаться неизменным, process-local pending отсутствовать.
НЕ ДОЛЖЕН restart создавать новый transition или восстанавливать terminal позицию как held.

Оракул: новый book instance, persistent state, held/pending и audit count.
Детерминизм/evidence: новый in-memory graph над тем же test fixture; без реального процесса.

### AC-REC-003 — Повтор совместимого recovery fact идемпотентен

Требования: `REQ-REC-003`
Уровень: unit + store-integration

ДАНО один broker fact уже применён к позиции.
КОГДА тот же fact повторно приходит через recovery.
ТОГДА результат является no-op.
ДОЛЖЕН status/evidence/canon и audit count остаться прежними.
НЕ ДОЛЖЕН повтор создать второй effect или held entry.

Оракул: snapshot всех наблюдаемых фактов до/после второго apply.
Детерминизм/evidence: один и тот же immutable event fixture.

### AC-REC-004 — Старый или несовместимый recovery snapshot не регрессирует terminal state

Требования: `REQ-INV-001`, `REQ-CONC-003`, `REQ-REC-003`
Уровень: unit

ДАНО актуальная `closed` позиция и recovery snapshot с более ранним status либо другим close evidence.
КОГДА snapshot применяется после revalidation.
ТОГДА получается no-op или различимый conflict согласно state/evidence matrix.
ДОЛЖЕН `closed` и его evidence сохраниться.
НЕ ДОЛЖЕН recovery применять `closed → closing|open` или очищать чужой pending.

Оракул: table `stale-compatible/stale-conflicting`, final state и error classification.
Детерминизм/evidence: фиксированные snapshot/evidence.

### AC-REC-005 — Late process-level broker fact действует после Stop facade

Требования: `REQ-REC-005`
Уровень: component

ДАНО runner/facade остановлен, segment и process-level book живы, позиция `open|closing`.
КОГДА приходит terminal broker fact этой позиции.
ТОГДА общий apply path переводит позицию в `closed` и удаляет её из held.
ДОЛЖЕН terminal status сохраниться независимо от отсутствия активного facade.
НЕ ДОЛЖЕН Stop runner отключать process-level status ordering.

Оракул: persistent/canon state до и после fact.
Детерминизм/evidence: in-process provider fake; live transport не используется.

### AC-REC-006 — Lifecycle boundary не очищает неоднозначный pending

Требования: `REQ-REC-004`, `REQ-ERR-004`
Уровень: component

ДАНО pending без доказанного terminal outcome.
КОГДА выполняется Stop, SetRunID либо startup нового facade над тем же segment.
ТОГДА pending остаётся fail-safe блокировкой до отдельного доказанного результата.
ДОЛЖЕН повторный конфликтующий signal получить существующий in-flight guard.
НЕ ДОЛЖНА lifecycle операция выполнять broad prune по symbol/status.

Оракул: pending identity и SignalOutcome после каждой lifecycle boundary.
Детерминизм/evidence: table `Stop/SetRunID/startup`, один segment.

## 9. Ошибки, retry, cancellation и escalation

### AC-ERR-001 — Invalid transition с последующим same-evidence `closed` разрешается

Требования: `REQ-ERR-001`
Уровень: unit

ДАНО переход result возвращает wrapped invalid-transition, а повторная классификация видит `closed`
с тем же evidence.
КОГДА result завершает защитную классификацию.
ТОГДА применяется terminal cleanup и возвращается nil.
ДОЛЖЕН pending/held быть очищен, status/audit не измениться.
НЕ ДОЛЖЕН wrapped sentinel вызвать false critical.

Оракул: error outcome, exact read sequence, pending/held/status/audit.
Детерминизм/evidence: programmable store fake с заданной последовательностью ответов.

### AC-ERR-002 — Invalid transition с последующим same-evidence `closing` разрешается

Требования: `REQ-ERR-001`
Уровень: unit

ДАНО переход result возвращает wrapped invalid-transition, а повторная классификация видит `closing`
с тем же evidence.
КОГДА result завершает защитную классификацию.
ТОГДА получается идемпотентный success и снимается принадлежащий pending.
ДОЛЖЕН held `closing` и audit остаться неизменными.
НЕ ДОЛЖЕН result ставить `closed` либо создавать второй event.

Оракул: error outcome, status/canon/pending/audit.
Детерминизм/evidence: programmable store fake.

### AC-ERR-003 — Post-check несовместимого состояния сохраняет ошибку

Требования: `REQ-ERR-001`, `REQ-ERR-003`, `REQ-ERR-004`
Уровень: unit/component

ДАНО wrapped invalid-transition, а повторная классификация видит missing, `draft`, `opening`, `failed`
либо `closing|closed` с другим evidence.
КОГДА result завершает post-check.
ТОГДА возвращается исходная ошибка с диагностическим контекстом.
ДОЛЖЕН pending и фактическое состояние сохраниться; chain error остаётся доступен для fail-safe escalation.
НЕ ДОЛЖЕН конфликт превращаться в success/cleanup.

Оракул: table-driven error class, pending/state, отсутствие audit.
Детерминизм/evidence: заданные ответы fake; проверка системного callback без живого worker transport.

### AC-ERR-004 — Infrastructure error не маскируется terminal no-op

Требования: `REQ-ERR-002`, `REQ-ERR-004`
Уровень: unit

ДАНО ошибка чтения, mutation либо transaction, не являющаяся domain invalid-transition.
КОГДА result/recovery apply получает её.
ТОГДА ошибка возвращается с контекстом без защитного success.
ДОЛЖЕН pending и последний подтверждённый status сохраниться.
НЕ ДОЛЖЕН выполняться terminal cleanup или дополнительный transition.

Оракул: error chain, число mutation/read после ошибки и state/pending.
Детерминизм/evidence: table по классам store error.

### AC-ERR-005 — Cancellation не преобразуется в terminal исход

Требования: `REQ-ERR-002`, `REQ-ERR-004`
Уровень: unit

ДАНО отменённый context до завершения локального apply и недоказанный terminal outcome.
КОГДА apply наблюдает cancellation.
ТОГДА возвращается cancellation/error согласно действующему контракту.
ДОЛЖЕН pending и последний подтверждённый status остаться fail-safe.
НЕ ДОЛЖНА cancellation называться `already_closed` либо снимать pending.

Оракул: error classification и отсутствие state/cleanup effect.
Детерминизм/evidence: заранее отменённый context; без timer/sleep.

### AC-ERR-006 — Cancellation trade retry не вызывает ложный fatal

Требования: `REQ-ERR-002`, `REQ-CONC-005`, `REQ-NFR-001`
Уровень: unit/component

ДАНО trade insert завершился retriable error и apply находится в backoff.
КОГДА отменяется context до следующей попытки.
ТОГДА возвращается cancellation и новая insert attempt не начинается.
ДОЛЖНЫ отсутствовать новые trade/state effects и fatal/readiness callbacks от отмены.
НЕ ДОЛЖНА отмена превращаться в success или trade-persist failure живого процесса.

Оракул: error chain, счётчики insert/TradePersistFail/critical/fatal и освобождённая позиция.
Детерминизм/evidence: wait barrier + cancel; deadline только страховочный.

### AC-ERR-007 — Исчерпание существующего trade retry сохраняет terminal error effect

Требования: `REQ-ERR-002`, `REQ-CONC-002`, `REQ-NFR-001`
Уровень: component

ДАНО каждая trade insert attempt завершается retriable error при живом context.
КОГДА исчерпан существующий настроенный trade recovery budget.
ТОГДА apply возвращает persist error и вызывает существующие TradePersistFail, critical/readiness и fatal
callbacks по одному разу.
ДОЛЖНЫ trade row и его aggregates отсутствовать; тестовый fatal receiver наблюдает запрос остановки.
НЕ ДОЛЖНЫ появиться новый retry owner, новый budget либо только log-and-drop вместо прежней эскалации.

Оракул: число insert равно настроенному trade budget, callbacks и root-cancel probe;
callback probe может выполнить apply той же позиции после выхода не зависая.
Детерминизм/evidence: programmable insert/wait fakes; правило не относится к placement retry.

### AC-ERR-008 — Non-retriable trade conflict не повторяется

Требования: `REQ-ERR-002`, `REQ-COMP-002`, `REQ-DATA-005`
Уровень: unit/contract

ДАНО trade insert возвращает content conflict, identity conflict либо legacy identity unresolved.
КОГДА apply классифицирует ошибку.
ТОГДА типизированный отказ возвращается после одной попытки согласно текущему isIdentityRefusal routing.
ДОЛЖНЫ существующая строка, state и aggregates остаться неизменными.
НЕ ДОЛЖНЫ выполняться backoff, новая insert attempt или маскировка conflict как compatible replay.

Оракул: table error classes; insert=1, wait=0, TradePersistFail/critical/fatal=0 для identity/content/legacy
refusal; error доступен через chain, сегмент не создаётся. Persistence exhaustion проверяется отдельно
AC-ERR-007 и сохраняет свои callbacks после release. Отказ identity не становится инфраструктурной аварией.
Детерминизм/evidence: scoped synthetic identities, без реальных credentials.

## 10. Конфигурация и время

N/A: t-65 не вводит configuration fields, retry budgets, clocks или календарные границы.

## 11. Наблюдаемость

### AC-OBS-001 — Штатный late result имеет отдельный структурированный лог

Требования: `REQ-OBS-001`
Уровень: unit

ДАНО same-evidence `closing` либо `closed` no-op.
КОГДА result завершается штатно.
ТОГДА появляется ровно одна запись штатного outcome с фактическим status.
ДОЛЖЕН лог содержать robot, run, request, position, order identity и account в scoped-профиле.
НЕ ДОЛЖЕН этот исход логироваться как state conflict/critical.

Оракул: zap observer, уровень, message/outcome и обязательные поля.
Детерминизм/evidence: table `closing/closed`.

### AC-OBS-002 — Конфликт evidence наблюдаем отдельно и безопасно

Требования: `REQ-OBS-002`
Уровень: unit

ДАНО different/nil evidence либо несовместимый status.
КОГДА result завершается конфликтом.
ТОГДА log содержит current status, outcome/reason и bounded identity context.
ДОЛЖЕН лог отличаться от штатного already-terminal outcome.
НЕ ДОЛЖНЫ лог содержать credentials, полный broker payload или другие секреты.

Оракул: zap observer и allowlist/denylist полей.
Детерминизм/evidence: фиксированный conflict fixture с synthetic non-secret IDs.

### AC-OBS-003 — Метрики не получают high-cardinality identity labels

Требования: `REQ-OBS-003`
Уровень: contract + static

ДАНО итоговый metric registry и изменения t-65.
КОГДА анализируются descriptors и места записи метрик.
ТОГДА request/position/OrderId/ExecId/IdentityID отсутствуют среди labels.
ДОЛЖЕН существующий bounded label contract сохраниться.
НЕ ДОЛЖЕН t-65 требовать или регистрировать counter на каждый штатный fast fill.

Оракул: gathered descriptors и статический diff metric declarations.
Детерминизм/evidence: isolated registry; production Prometheus не используется.

### AC-OBS-004 — Документация сохраняет residual trade-before-order risk

Требования: `REQ-OBS-004`
Уровень: static

ДАНО operator/robot documentation после t-65 и до раннего среза t-53.
КОГДА проверяется описание `external trade ignored` рядом с новым order.
ТОГДА оно обозначено как возможная потеря attribution.
ДОЛЖЕН быть указан владелец durable решения t-53.
НЕ ДОЛЖНО сообщение трактоваться как доказательство внешней сделки или исправленный lossless intake.

Оракул: точный раздел документации и ссылка на t-53/residual scope.
Детерминизм/evidence: static inspection.

## 12. Совместимость и consumers

### AC-COMP-001 — Baseline-профиль принимает непустой совпавший `close_order_id`

Требования: `REQ-COMP-001`
Уровень: contract/unit

ДАНО изолированный baseline compatibility fixture и same-evidence baseline fixtures.
КОГДА выполняются основные state/concurrency AC t-65.
ТОГДА доказательством заявки служит тот же непустой persisted `close_order_id`.
ДОЛЖНЫ AC-HAPPY-001, AC-STATE-001, AC-CONC-001 и AC-CONC-002 подтверждаться изолированными baseline
compatibility fixtures без сборки второго production runtime API.
НЕ ДОЛЖЕН baseline объявляться типизированной межсчётной identity.

Оракул: профиль verification evidence и результаты перечисленных AC.
Детерминизм/evidence: synthetic baseline IDs; реальный broker не используется.

### AC-COMP-002 — Scoped-профиль сравнивает `OrderRef.IdentityID`

Требования: `REQ-INV-002`, `REQ-FUNC-005`, `REQ-COMP-002`
Уровень: contract/component

ДАНО один AccountID и два представления OrderRef с тем же IdentityID, но неполными/разными доступными O/E aliases.
КОГДА same-effect no-op проверяется после t-63.
ТОГДА identity считается совпавшей по IdentityID в подтверждённом account.
ДОЛЖЕН допустимый late result завершиться no-op/cleanup согласно status matrix.
НЕ ДОЛЖНА доступность одного сырого alias менять outcome доказанной identity.

Оракул: scoped DTO/store fixture и no-op outcome.
Детерминизм/evidence: фиксированный IdentityID и typed aliases.

### AC-COMP-003 — Raw-ID collision и чужой account не являются same effect

Требования: `REQ-FUNC-005`, `REQ-DATA-005`, `REQ-COMP-002`, `REQ-COMP-003`
Уровень: contract/component

ДАНО одинаковая raw-строка в разных ID types либо accounts, но разные IdentityID/owner.
КОГДА result/recovery пытается использовать её как evidence текущей позиции.
ТОГДА получается scope/identity conflict.
ДОЛЖЕН state/audit/pending текущего account остаться без cleanup.
НЕ ДОЛЖЕН существовать unscoped или raw-string fallback.

Оракул: table `OrderID-vs-ExecID collision` и `account A-vs-B`.
Детерминизм/evidence: synthetic scoped identities без credentials.

### AC-COMP-004 — T-41 не меняет oracle t-65 и число retry не закрепляется

Требования: `REQ-ERR-005`, `REQ-COMP-004`, `REQ-COMP-005`
Уровень: contract + static

ДАНО integration revision с пересекающимися изменениями t-41 position/facade.
КОГДА повторно выполняются state/concurrency/restart AC t-65.
ТОГДА их outcomes остаются прежними независимо от наличия или числа placement retry.
ДОЛЖЕН test oracle начинаться с уже полученного result/broker fact, а не считать вызовы `PlaceRetry`.
НЕ ДОЛЖНА t-41 становиться вторым автором status transition.

Оракул: post-rebase AC results и static inspection assertions.
Детерминизм/evidence: fake placement только подготавливает result; retry count не является assertion.

### AC-COMP-005 — Deferred owners не реализуются скрыто в t-65

Требования: `REQ-ERR-005`, `REQ-ERR-006`
Уровень: static + contract

ДАНО итоговый change set t-65.
КОГДА инвентаризируются новые state, persistence entities и error outcomes.
ТОГДА отсутствуют raw trade inbox/resolver t-53, durable placement_unknown resolver t-69 и новый
order-apply escalation owner t-51.
ДОЛЖНЫ их residual risks и owners остаться явно документированы.
НЕ ДОЛЖЕН общий ordering выдаваться за реализацию этих контрактов.

Оракул: change-surface inventory и deferred-scope table.
Детерминизм/evidence: static inspection.

### AC-COMP-006 — Downstream документы фиксируют consumed revisions

Требования: `REQ-COMP-006`
Уровень: static

ДАНО будущие constraints/verification/plan t-65 и актуальные документы t-41/t-63.
КОГДА выполняется их revision gate.
ТОГДА зафиксированы фактически потреблённые revisions и выбранный baseline/scoped profile.
ДОЛЖЕН stale reference t-41 на старую constraints t-63 быть отмечен владельцу t-41 до её планирования.
НЕ ДОЛЖЕН t-65 считать этот deferred t-41 fix собственным функциональным blocker.

Оракул: based_on/consumed revision fields и явная downstream-impact запись.
Детерминизм/evidence: static document comparison.

### AC-COMP-007 — Scoped trade replay сохраняет T-63 семантику

Требования: `REQ-COMP-002`, `REQ-COMP-007`, `REQ-DATA-005`
Уровень: component + store-integration

ДАНО точный persisted trade, включая случай, когда его parent position уже отсутствует; отдельно
предъявлены trade с тем же ID и изменённым содержимым/identity, новый trade без parent и ошибка записи.
КОГДА каждый вариант проходит применимые trade entrypoints.
ТОГДА точный replay распознаётся как no-op без повторного финансового пересчёта и изменения position,
status, audit или pending. Несовместимый replay сохраняет typed identity/content refusal и не считается
persist failure; новый trade без parent не сохраняется. Ошибка записи сохраняется как ошибка и не
изменяет позиционные данные.

Оракул: T-63 replay/refusal fixtures, persisted trade content, финансовые агрегаты, status/audit/pending
и callbacks; настоящий store проверяет parent-absent replay. SQL tests используют только подготовленную *_test.

## 13. Security, trust boundaries и account isolation

### AC-SEC-001 — Чужой account/owner не изменяет позицию

Требования: `REQ-DATA-005`, `REQ-OBS-002`
Уровень: store-integration + unit

ДАНО позиция/evidence account A и mutation/result с account либо owner B.
КОГДА операция достигает store/apply boundary scoped-профиля.
ТОГДА возвращается scope conflict/not-found согласно публичному контракту.
ДОЛЖЕН status/evidence/audit/pending account A остаться неизменным, лог — не раскрывать payload/credentials.
НЕ ДОЛЖНА подстановка ожидаемого AccountID превратить чужой объект в свой.

Оракул: данные обоих accounts до/после и безопасный structured log.
Детерминизм/evidence: synthetic accounts в test DB; реальные credentials запрещены.

## 14. Performance, backpressure и ресурсы

### AC-NFR-001 — Зависший broker read не удерживает position apply

Требования: `REQ-CONC-005`, `REQ-NFR-001`
Уровень: component

ДАНО recovery broker read остановлен контролируемым fake до возврата snapshot.
КОГДА live result/order fact той же позиции применяется в это время.
ТОГДА live apply завершается до освобождения broker read.
ДОЛЖЕН возвращённый позднее snapshot пройти обычную revalidation.
НЕ ДОЛЖНЫ network wait/backoff удерживать локальный ordering либо весь recovery batch.

Оракул: completion live apply до release reader и final state после recovery continuation.
Детерминизм/evidence: channels/barriers и bounded context; без реального RPC/sleep.

### AC-NFR-002 — T-65 не изменяет persistence schema

Требования: `REQ-NFR-004`
Уровень: static

ДАНО итоговый change set t-65 и migration/schema inventory до задачи.
КОГДА сравниваются migration files и persistence entities.
ТОГДА новых таблиц, колонок, backfill либо t-65 migration нет.
ДОЛЖНЫ schema-изменения t-63 оставаться отдельно атрибутированными t-63.
НЕ ДОЛЖЕН t-65 получать скрытую migration dependency.

Оракул: scoped git diff и migration inventory.
Детерминизм/evidence: static inspection.

## 15. Документация и эксплуатация

### AC-DOC-001 — Документация показывает фактический close flow

Требования: `REQ-DOC-001`
Уровень: static

ДАНО обновлённая документация PositionBook.
КОГДА проверяется close sequence/state diagram.
ТОГДА close signal оставляет `open`, успешный сохранённый result устанавливает `closing`, terminal
stream/reconciliation устанавливает `closed`.
ДОЛЖЕН порядок соответствовать t-43/t-65 и single-author contract.
НЕ ДОЛЖНА документация сохранять отменённый порядок t-27 `MarkClosing` до placement.

Оракул: диаграмма и текст close flow.
Детерминизм/evidence: static inspection.

### AC-DOC-002 — Документация различает два уровня ordering и evidence

Требования: `REQ-DOC-002`
Уровень: static

ДАНО обновлённое описание concurrency/status transitions.
КОГДА проверяется описание идемпотентности.
ТОГДА отдельно названы process-local ordering, cross-process serialization и same-effect evidence.
ДОЛЖЕН terminal no-op требовать совпадения заявки, а не только status.
НЕ ДОЛЖНА локальная синхронизация объявляться достаточной межпроцессной защитой.

Оракул: явные определения и state/evidence matrix в документации.
Детерминизм/evidence: static inspection.

### AC-DOC-003 — Документация сохраняет границы t-53/t-69/t-51

Требования: `REQ-DOC-003`, `REQ-ERR-006`, `REQ-OBS-004`
Уровень: static

ДАНО документация и итоговый отчёт t-65.
КОГДА проверяется список исправленных и остаточных рисков.
ТОГДА status race отмечен исправленным, а trade-before-order, placement_unknown и order-apply escalation
остаются соответственно у t-53, t-69 и t-51.
ДОЛЖНЫ быть описаны текущие fail-safe/operator mitigations.
НЕ ДОЛЖНА t-65 объявлять весь исходный инцидент lossless-закрытым.

Оракул: таблица deferred scope с owner и mitigation.
Детерминизм/evidence: static inspection.

## 16. Требования к тестовой среде и безопасности

- Store-integration запускается только через `internal/testdb.URL(t)` и БД с суффиксом `*_test`.
- `shares_analyzer`, другие рабочие/data DB и реальные broker credentials запрещены.
- Live `cmd/trading_robot`, реальные placement/GetOrders/stream вызовы не запускаются.
- Broker behavior моделируется fakes/contract fixtures; account/order IDs — synthetic.
- Concurrency-сценарии используют barriers/channels/контролируемые contexts; `time.Sleep` не является oracle.
- `-race` — дополнительное evidence для position package после прохождения deterministic AC.
- `make generate` запрещён; необходимость mock generation должна быть отдельно разрешена будущим plan.

## 17. Deferred scope и осознанные ограничения проверки

| Пункт | Почему не проверяется как функциональность t-65 | Владелец | Текущее mitigation/evidence |
|---|---|---|---|
| Durable raw trade inbox и late attribution | Отдельный lossless ledger scope | t-53 | AC-OBS-004, AC-DOC-003; operator residual warning |
| Durable `placement_unknown` и безопасный повтор | Требует attempt identity/resolver | t-69 | pending остаётся fail-safe; AC-COMP-004/005 не закрепляют retry |
| Order-apply fail-closed escalation | Новый error owner/gate contract вне status race | t-51 | AC-COMP-005, AC-DOC-003; риск не скрывается |
| Net-position reconciliation | Account-level business merge не входит в t-65 | t-73/t-51 | status/order facts не выдаются за net consistency |
| Transport generations/reconnect | Владелец transport lifecycle | t-41 | t-65 AC начинаются с result/fact, не с транспорта |
| Полнота/свежесть broker snapshot | Нужен evidence/resolver соседних задач | t-51/t-69 | AC-CONC-005 и AC-REC-004 запрещают regression по stale snapshot |

## 18. Gaps входных требований

- Нет. VER-006 устранён editorial-only нормализацией заголовка requirements; revision 1 и нормативные REQ сохранены.
- Новые AC раскрывают существующие ordering/atomicity/fail-safe гарантии и сохраняют baseline trade retry,
  не добавляя продуктовых состояний или нового retry/escalation owner.

## 19. Профиль полноты AC

| Аспект | Применим | AC / почему N/A |
|---|---|---|
| Happy + prohibited effect | да | AC-HAPPY-001/002, AC-CONC-001/002 |
| State machine | да | AC-STATE-001—005, AC-EDGE-002/003 |
| Boundaries | да | AC-EDGE-001—003 |
| Concurrency/isolation | да | AC-CONC-001—011, AC-NFR-001 |
| Persistence/replay/crash | да | AC-DATA-001—006, AC-REC-001—006 |
| Errors/retry/cancellation | да | AC-ERR-001—008, AC-CONC-011; placement retry остаётся deferred в AC-COMP-004/005 |
| Config/time | нет | Новые config/time contracts отсутствуют |
| Observability lifecycle | да | AC-OBS-001—004 |
| Security/trust/account isolation | да | AC-SEC-001, AC-COMP-002/003 |
| Performance/backpressure/resources | да | AC-CONC-006/007, AC-NFR-001/002 |
| Consumers/docs | да | AC-COMP-001—006, AC-DOC-001—003 |

## 20. Downstream impact

- Constraints revision 1 и verification revision 1 (входы 1/1/1) устарели относительно AC revision 2.
- Следующий authoring stage 02 должен выпустить constraints revision 2 на REQ1/AC2 и задать механизмы,
  test seams и полный change surface по VER-001—005. План отсутствует, implementation не начата.
- Verification revision 1 сохраняет историю findings; коррекция AC не означает их независимого закрытия.
  Повторная 03 выполняется в новой сессии после 02.
- После rebase t-63/t-41 повторить profile/revision gate AC-COMP-002—006 и concurrency AC.
