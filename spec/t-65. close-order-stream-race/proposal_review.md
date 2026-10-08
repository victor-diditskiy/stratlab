# Актуализация T-65 против текущего кода — 2026-10-07

Статус: документация обновлена; архитектурные SCR-65-007/008 OPEN, новая дельта AC/CON ожидает 03.
Область: анализ и документация по поручению пользователя; код и основная БД не изменялись.
Baseline документов/затронутого кода до edits: `/private/tmp/t65-doc-refresh-20261007-z38zgbnr/`.
Локальный HEAD `08e679c397ca379c2b3c4dee48f415ae1809d177`; основной checkout
`81fe70b740ffc831814b03db8ab670151937a97f`. Сравнивались текущие рабочие файлы, не только commits.

## Актуальные findings

### SCR-65-006 — Перенесённый implementation status не подтверждается

MEDIUM, устаревшая документация. Источник: status task-1.1 против `position_store.go` и task test artifacts.
`ApplyPositionCommitted`/`ErrPositionAmbientTransaction` отсутствуют в обоих checkout; оба заявленных
новых store test-файла отсутствуют. Все 54 именованных acceptance tests старого плана отсутствуют локально.
Из 25 task artifacts пять различаются между checkout, четыре create artifacts отсутствуют в обоих;
остальные 16 совпадают. Различающаяся дельта содержит T-50, а не доказательство выполнения T-65.

Последствие: продолжение «с середины task-1.1» теряет необходимую работу и приписывает непроверенный PASS.
Исправлено в текущем status: реализация по этому baseline NOT_STARTED, старый журнал сохранён как история.
Минимальное и достаточное решение — восстановить реальные tasks/evidence; перенос чужого кода не требуется.

### SCR-65-007 — Row lock уже есть, но общий parent lock противоречит независимости позиций

HIGH, архитектурный пробел. `internal/store/position_store.go:578–610` вызывает `lockWriteParents`,
затем повторный read; `internal/store/account_scope.go:51–122` блокирует robot → run → position
FOR UPDATE, а `withPositionRef` затем блокирует identity. Утверждение P3 «нет row lock» устарело.

Контрпример: две разные позиции одного robot/run в независимых SQL transactions. A удерживает robot row
до commit; B блокируется на этом parent, даже если её position lock свободен. Unit AC-CONC-007 с fake
не замечает этого. Простое добавление private position reader не решает shared-parent contention;
обратный порядок position → robot также нельзя вводить без анализа deadlock с остальными writers.

Исправлена baseline-документация и добавлен SQL oracle AC-CONC-007. OPEN: до task-1.1 определить режим
и порядок parent/position/identity locks, сохраняющий owner/reparent guards T-63 и независимость позиций.
Владелец — T-65 persistence при совместимости с T-63. Минимум — явное решение и два-connection oracle;
полноценная поставка включает regression всех consumers изменённого общего account_scope helper.
Нельзя ослабить независимость до разных robots/accounts или удалить parent guard ради зелёного теста.

### SCR-65-008 — Trade-план меняет существующие replay/refusal гарантии T-63

HIGH, противоречие совместимости. `trade_apply.go:91–165` распознаёт exact orphan replay до обязательного
parent read; обычный replay/refusal возвращается до Segment, а insert/backoff уже находится вне posMu.
`TestT63TradeReplayDoesNotCreateSegment` и
`TestT63ProductionBookAcceptsExactOrphanTradeReplayBeforeParentRead` фиксируют эти контракты.

Контрпример к прежнему CON-CONC-006/task-2.2: acquire через Segment до InsertOutcome создаёт segment
для replay/неуспешной записи, а обязательный parent reread до replay отвергает допустимый exact orphan.
Отдельно прежний AC-ERR-008 требовал fatal callbacks на identity/content/legacy refusal, хотя текущий
`isIdentityRefusal` путь возвращает typed error без TradePersistFail/critical/fatal.

Добавлен AC-COMP-007; AC-ERR-008 и CON-CONC-006 сохраняют baseline error routing. OPEN: определить
общую ordering registry/handle и placement replay branch без раннего segment creation; после этого
независимо сверить CON и task-2.2. Минимум — сохранить эти ветки и включить прежние oracle в regression;
полная работа не включает новый raw inbox/resolver или retry policy. Владелец — T-65 position.

### SCR-65-009 — Девять guards не покрывают интеграцию текущего T-50

HIGH для integration, пробел inventory. В основном checkout появились
`ReconcileFromOrdersForCatchUp` (`order_apply.go:53`), `ApplyOrderStateForCatchUp` (`:253`) и
`ReconcileFromTradesForCatchUp` (`trade_recovery.go:62`). Общий recovery вызывает `applyTradeOutcome`
напрямую; проверка только public ApplyTrade не покрывает этот вызов.

Контрпример: WithTx → catch-up → reader/application/coverage без входа в один из прежних девяти guards;
staged effect мог бы стать source success. Исправлены CON-DATA-005, AC-DATA-006 и task-1.2:
полный применимый inventory, отказ до effects, сохранение sentinel через typed ReconciliationError.
Статус: исправлено автором, независимая delta verification и runtime PENDING.
Локально T-50 код отсутствует; не выдавать отсутствие метода за successful acceptance и не переносить
его автоматически. Coordinator/retry/readiness policies остаются у владельца T-50.

### SCR-65-010 — Границы соседних задач и flow устарели

MEDIUM, документация. T-69 уже владеет durable placement, T-58 — decimal fill, T-76 — close sizing.
Старые owner ссылки в нормативных документах/плане исправлены; исторические review оставлены историей.
Убраны обязательные phase approval/new-session/artifact allowlist gates, конфликтующие с task_flow §4–5.
Новый status не переносит старое разрешение на execution на изменённую архитектуру.
Закрыто редакционно; это не приёмка соседних задач и не изменение их приоритетов.

### SCR-65-011 — Исторический DB blocker и команда проверки не описывают нынешнюю среду

MEDIUM, evidence/среда. `robot_infra_store_test.go:58–94` уже содержит scoped account fixtures T-71,
адресный cleanup и проверку SQL/Close ошибок. Старый global cleanup preflight больше не основание
блокировать runtime tests по наличию чужой legacy history. Готовность тестовой БД здесь не проверялась.

Фактический `go vet ./internal/store` сейчас не достигает analysis из-за неполного vendor.
`GOPROXY=off GOSUMDB=off go vet -mod=readonly ./internal/store` достигает анализа и FAIL на duplicate
JSON tag в `report.go:152,173`. В основном checkout этот tag отличается; его исправление не переносилось.
Обновлены validation commands на -mod=readonly без правки зависимостей; vet finding сохранён как
локальный внешний blocker соответствующей проверки. Нельзя объявить compile/ветку DB suite PASS.

## Граница вывода и следующий шаг

Наблюдаемый success-result race остаётся актуальным: HandleExecutionResult не берёт posMu,
applyCloseResult делает read→MarkClosingRef и принимает любой status!=open как no-op с широким cleanup.
Recovery/LoadHeld не имеют целевой общей revalidation, committed API отсутствует. Store parent locking
частично решает старую проблему сериализации, но не operation-specific evidence/commit/memory contract.

Документы актуализированы, не реализация. До исполнения закрыть технические SCR-65-007/008,
выполнить независимый 03 по AC r5/CON r6 и завершить актуализацию/согласование плана.
БД, broker, миграции, runtime tests, commit и push не выполнялись. Vet запущен только для проверки
актуальности исторического диагностического finding; это не runtime evidence.

---

## Историческое proposal review (до актуализации 2026-10-07)

# Детальное code review спецификации: t-65 close-order-stream-race

Статус: READY FOR REQUIREMENTS AFTER CLARIFICATIONS.
Дата: 2026-10-01.

## 1. Итог

Proposal правильно выделяет наблюдаемый `read(open) → stream closes → MarkClosing` race, не смешивает
его с потерей trade-before-order и выбирает достаточный двухуровневый механизм: process-local ordering
плюс DB row lock. После внесённых уточнений открытых product/safety решений для перехода к requirements
нет.

До review оставались три существенных specification gap: terminal no-op не требовал доказательства той
же заявки, recovery-lock был сформулирован с возможным self-deadlock и неполным охватом веток, а
функциональная независимость от t-63 ошибочно выглядела как независимость реализации. Все три исправлены
в `proposal.md`. Отдельно фактически зарегистрирован deferred log-and-drop дефект order apply в t-51.

## 2. Границы и evidence

Проверено read-only:

- `HEAD=f7372ac` и рабочее дерево основного checkout; незакоммиченные изменения пользователя в
  `book.go`/`book_recovery.go` по position-size metrics учтены как WIP, но не объявлены baseline t-65;
- `t-63`: requirements revision 3, AC revision 3, constraints revision 5, verification revision 2;
- `t-41`: requirements/AC/constraints revision 2/2/2;
- `book.go`, `order_apply.go`, `trade_apply.go`, `book_recovery.go`, `facade.go`, `shared.go`,
  `position_store.go`, `order_stream_handler.go` и относящиеся tests/fakes;
- skills `code-style`, `skeleton`, `testing`, `trading-position`, `store`, `async-bus`,
  `order-management` и project memory по flow inventory/test DB/generation.

Не выполнялись runtime-тесты, broker RPC, миграции и обращения к БД. Review проверяет достаточность
постановки, а не наличие реализации.

## 3. Карта критического потока

| Гарантия | Текущий путь | Пробел baseline | Целевой механизм t-65 |
|---|---|---|---|
| Late close result не регрессирует terminal | `Facade.placeCloseWithRetry → HandleExecutionResult → applyCloseResult` | read и `MarkClosing` разделены | один `posMu`, evidence-aware terminal no-op, defensive post-check |
| Stream применяет terminal fill | `OrderStreamHandler → ApplyOrderState → applyCloseFilled` | result не участвует в `posMu` | единый ordering result/order/trade/recovery apply |
| Межпроцессная монотонность | `PositionStore.transition` | обычный SELECT + unconditional UPDATE | private scoped `SELECT FOR UPDATE` до audit commit |
| In-memory status не устаревает | success result и order stream обновляют `byPos` | open-result пишет snapshot без `posMu` | success-result status matrix под тем же lock |
| Recovery не обходит ordering | `ReconcileFromOrders → RestorePositions` | snapshot и apply не сериализованы | broker I/O вне lock; один lock и scoped re-read на position apply |
| Terminal pending снимается безопасно | `pending[symbol]` переживает robot restart | error path оставляет запись | cleanup только для совпавших request/position/order evidence |

## 4. Findings

### SCR-65-001 — Terminal status без совпавшей заявки маскирует другой external effect

- Статус: RESOLVED IN PROPOSAL.
- Severity: MAJOR.
- Тип: пробел постановки / риск изменения.
- Confidence: HIGH.
- Где: прежние R2/R3; baseline `book.go:824-855`, `position_store.go:398-412`.
- Evidence: текущий guard принимает любой `status != open`; общий `transition` считает одинаковый target
  idempotent только по status. T-63 переводит позиционные ссылки на scoped `OrderRef` и отдельно запрещает
  смешивать OrderId/ExecId.
- Контрпример: close-result заявки A задержан; другой процесс/заявка B закрывает position; A видит
  `closed` и без проверки evidence снимает pending как штатный повтор, хотя результат относится не к B.
- Последствие: duplicate/placement conflict скрыт, audit и фактический внешний effect нельзя связать.
- Минимальная коррекция: принимать `closed/closing` как no-op только при совпавшем persisted close evidence;
  mismatch/nil — fail-safe error без cleanup.
- Полное решение: после t-63 сравнивать `OrderRef.IdentityID`; неизвестный placement разрешает t-58.
- Проверка закрытия: same-ref и different/nil-ref — отдельные deterministic cases до и после
  `ErrPositionInvalidTransition` post-check.

### SCR-65-002 — Recovery-lock был неполным и мог стать нерекурсивным self-deadlock

- Статус: RESOLVED IN PROPOSAL.
- Severity: MAJOR.
- Тип: пробел постановки / риск изменения.
- Confidence: HIGH.
- Где: прежний R1.1; `book_recovery.go:384-425`, `644-659`, `141-148`, `207-230`.
- Evidence: `reconcileOpenClosing` непосредственно вызывает `reconcileOpening`; требование каждому брать
  `sync.Mutex` повторно блокирует ту же goroutine. Draft apply-ветки тоже меняют DB/canon, но прежний текст
  их не включал. `ReconcileFromOrders` вызывает `RestorePositions` в живом runtime.
- Контрпример: opening position попадает в `reconcileOpenClosing`, outer берет `posMu`, inner пытается
  взять тот же mutex и зависает; либо draft snapshot пересекается с live result вне ordering.
- Последствие: зависание recovery или статусная гонка сохраняются после формального выполнения R1.1.
- Коррекция: ровно один lock на position-specific apply, повторный scoped read после lock, locked-helper
  precondition и охват draft branches; broker I/O/backoff остаются вне lock.
- Проверка закрытия: barrier между snapshot и apply; live stream/result пересекается с recovery без
  self-deadlock и terminal regression.

### SCR-65-003 — T-63/T-41 меняют ту же поверхность, хотя behavioral dependency отсутствует

- Статус: RESOLVED IN PROPOSAL.
- Severity: MAJOR.
- Тип: риск изменения / межзадачная зависимость.
- Confidence: HIGH.
- Где: прежние формулировки «t-65 от t-63 не зависит»; t-63 constraints §5, §7, §17; t-41
  requirements §19 и constraints change surface.
- Evidence: t-63 меняет `position_store.go`, `shared.go`, `book.go`, `book_recovery.go`, events и tests,
  вводя account scope/OrderRef. T-41 меняет `book.go`/`facade.go` и удаляет собственный placement retry.
- Контрпример: t-65 реализован по raw `OrderID`, затем rebase t-63 меняет signature и случайно теряет
  row lock/evidence check; либо t-65 tests закрепляют retry, который t-41 обязана удалить.
- Последствие: обе спецификации формально выполнены отдельно, но интеграция возвращает race или ломает
  принятый identity contract.
- Коррекция: hotfix-first delivery contract; t-63 обязана сохранить guarantees с `IdentityID`/account;
  t-41 position/facade slice потребляет t-65 и не является владельцем status arbitration.
- Проверка закрытия: plan фиксирует predecessor/consumed revisions; post-rebase tests доказывают t-65 на
  итоговых scoped signatures без raw-ID fallback.

### SCR-65-004 — Deferred ошибка order apply была описана, но не зарегистрирована у владельца

- Статус: RESOLVED IN RELATED SPEC.
- Severity: MINOR для готовности t-65; высокий самостоятельный runtime risk.
- Тип: пробел постановки / deferred ownership.
- Confidence: HIGH.
- Где: `order_stream_handler.go:42-53`, proposal R8, backlog t-51.
- Evidence: `SendOrderState` имеет void contract и только логирует `ApplyOrderState` error; комментарий о
  facade escalation не соответствует потоку. До review t-51 не содержала этого обязательства.
- Контрпример: store transition order stream падает, subscriber worker продолжает работу, робот/gate не
  получает terminal effect.
- Последствие: ошибка статуса может остаться только в логе. Это не корень наблюдаемого t-65 incident,
  где stream transition был успешен.
- Коррекция: R6 и критерии добавлены в t-51; t-41 managed transport не считается неявным решением.
- Проверка закрытия: fake applier error приводит к наблюдаемому fail-closed/escalation effect, а не только log.

### SCR-65-005 — T-41 ссылается на устаревшую ревизию prerequisite t-63

- Статус: DEFERRED TO T-41; не блокирует t-65.
- Severity: MINOR для t-65 / MAJOR для готовности t-41 к планированию.
- Тип: межзадачная stale-input зависимость.
- Confidence: HIGH.
- Где: t-41 `constraints.md` §1 указывает t-63 constraints revision 3; фактический проверенный вход t-63 —
  requirements 3 / AC 3 / constraints 5 / verification 2.
- Evidence: revisions 4–5 t-63 уточняют `OrderRef`, DB arbitration, unknown legacy и change surface,
  которые затрагивают потребляемый t-41 store/interface contract.
- Последствие: verification/plan t-41 не может считать старую ссылку подтверждённым consumed contract.
- Коррекция: перед verification t-41 повторно сверить prerequisite с t-63 revision 5, обновить source link/
  downstream impact; не переносить schema/store ownership в t-41.
- Проверка закрытия: новая revision t-41 constraints явно фиксирует consumed t-63 revision 5 и сохраняет
  границы t-65/t-41 без competing position state owner.

## 5. Принятые уточнения proposal

1. Terminal cleanup связан с той же заявкой; status-only idempotency недостаточна.
2. После t-63 evidence сравнивается через scoped `OrderRef.IdentityID`, private row-lock read включает account.
3. Recovery берет один position lock только на apply-фазе, перечитывает current state и покрывает draft.
4. Зафиксирован hotfix-first порядок интеграции и альтернативный rebase contract, если t-63 попадёт раньше.
5. T-41 transport work может идти параллельно, но не переопределяет owner status ordering и deferred apply errors.
6. Добавлены recovery/different-evidence тестовые сценарии и уточнён change surface.
7. Для t-41 зарегистрирована stale ссылка на t-63 revision 3; исправление остаётся в её следующем проходе.

## 6. Остаточные риски вне t-65

- Trade-before-order остаётся lossless-проблемой t-53; t-65 не создаёт raw inbox.
- Success:false при фактически принятой/исполненной заявке остаётся `placement_unknown` t-58.
- На baseline до t-63 пустой/неоднозначный O/E не позволяет доказать same close order и потому остаётся
  fail-safe error, а не разрешается status-only эвристикой; typed late identity поставляет t-63.
- Свежесть broker snapshot/watermark и доказательное разрешение неоднозначных recovery facts остаются
  t-51/t-58; t-65 гарантирует локальную сериализацию и запрет terminal regression, а не полноту evidence.
- Ошибка order apply до реализации t-51 всё ещё может быть log-and-drop; она не объявлена исправленной t-41.
- Dirty position-size metrics WIP должен быть сохранён при rebase; terminal cleanup использует
  `removeFromHeld`/единый metric helper, а не прямое удаление maps.

## 7. Готовность и следующий шаг

Proposal готов к этапу `00-proposal-to-requirements`. Requirements должны разложить R1–R6 на стабильные
REQ-ID и явно сохранить межзадачный delivery/compatibility contract. Переход к этапу 00 требует отдельного
подтверждения по `task_flow.md`; в этой review-сессии requirements не создаются.
