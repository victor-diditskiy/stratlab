# Текущий результат проверки T-65

<a id="SPEC-003"></a>
verification_id: SPEC-003
Статус: ТРЕБУЕТ ДОРАБОТКИ
Дата: 2026-10-08
Входы ревью: requirements r3, acceptance_criteria r6, constraints r7, plan r5, status от 2026-10-08;
кодовый checkout d296 HEAD `cc8453481ba51f9c663ca100d12c60127f89f4d3`.
Проверяющий контекст: независимый reviewer.

## История

SPEC-002 (2026-10-07): REQ r2 / AC r4 / CON r5, затем авторские AC r5 / CON r6 / plan r4;
вердикт «ТРЕБУЕТ ДОРАБОТКИ», SCR-65-007/008 и T-50 catch-up inventory были открыты. Проверка не
подтверждает изменённые r3/r6/r7/r5. Подробные SCR-65-006—011 и их evidence сохранены в
[proposal_review.md](proposal_review.md); исторические conclusions не являются проверкой новых revisions.

## Findings

### VER-007 — MAJOR — Не согласован статус решений SCR-65-007/008 в плане

Тип: противоречие документации плана. В CON r7 решения зафиксированы: CON-DATA-005 задаёт `FOR SHARE`
на robot/run parents, scoped `FOR UPDATE` целевой позиции, повторную проверку owner и сохранение caller
lock order; CON-CONC-006 закрепляет общий ref-counted PositionBook registry, replay до parent read/segment
creation и release/reacquire между trade attempts. Основное описание task-1.1 и task-2.1 уже планирует
эти решения. Однако `plan.yaml` в `execution_policy.start_gate` (около строки 41) всё ещё требует
«закрыть SCR-65-007/008», а artifact ownership для `internal/store/account_scope.go` (около строки 3566)
описывает только совместимость существующих locks и говорит «только после закрытия архитектурного вопроса».

Последствие: исполнитель получает две разные границы готовности и может отложить необходимое изменение
общего parent-lock helper либо трактовать уже выбранную архитектуру как неутверждённую. Это мешает
однозначно начать task-1.1. Коррекция: синхронизировать start gate и ownership/artifact responsibility с
принятыми CON r7 решениями; не открывать SCR повторно без нового противоречащего evidence.
Владелец: автор plan. Проверка: статически согласовать start gate, task-1.1, artifact ownership и CON r7.
Статус: OPEN.

### VER-008 — MAJOR — T-50 catch-up source inventory ошибочно считает код отсутствующим

Тип: противоречие исходных сведений и реализационного baseline. `plan.yaml` в `integration_baseline.t50`
(около строки 3595) говорит, что три catch-up entrypoint есть только в основном checkout и отсутствуют
локально в d296. Constraints r7 повторяют это в §22 и §5 (примерно строки 386–388, 995–997); `status.md`
также утверждает, что методы T-50 не импортированы. Но проверенный d296 HEAD совпадает с
`plan.yaml:source_checkout.head` (`cc8453481ba51f9c663ca100d12c60127f89f4d3`), и в этом checkout найдены
`PositionBook.ReconcileFromOrdersForCatchUp` и `PositionBook.ApplyOrderStateForCatchUp` в
`internal/trading_robot/position/order_apply.go`, а также `PositionBook.ReconcileFromTradesForCatchUp` в
`internal/trading_robot/position/trade_recovery.go`. Изменять эти файлы или проверять их runtime поведение
в рамках 03 не требовалось.

CON-DATA-005 и task-1.2/task-2.x уже перечисляют эти wrappers и требуют ambient-tx guards, typed outcome и
общий ordering. Поэтому неверно описан не желаемый контракт, а текущая точка интеграции: исполнитель может
планировать повторный перенос уже имеющихся методов либо исключить их из реальной caller/mutation inventory.
Коррекция: обновить source inventory в status/CON/plan по проверенному checkout, определить T-50 delta по
фактическим файлам и сохранить отдельную проверку guards каждого wrapper. Владелец: автор T-65 документов.
Проверка: повторный статический inventory public catch-up entrypoints и всех вызываемых ими mutation paths.
Статус: OPEN.

### VER-009 — MINOR — Неактуальная lineage checkout и повторная запись о prereq

Тип: устаревшая документация baseline. `constraints.md` §5 (примерно строки 386–388) называет локальный
HEAD `08e679c` и противопоставляет ему основной checkout `81fe70b`; §22 повторно говорит, что T-50 код
отсутствует. `status.md` в «Рабочая область» сохраняет те же старые HEAD и утверждение, что T-50 методы
не импортированы, хотя plan r5 уже содержит отдельный `source_checkout` с актуальным d296 HEAD
`cc8453481ba51f9c663ca100d12c60127f89f4d3`. Этот же конфликт является частью VER-008 по поведению
catch-up inventory; здесь фиксируется узкая проблема достоверности source metadata/history.

Последствие: последующие reviewers/исполнители не могут понять, какой checkout и набор файлов были
фактически проверены, а результаты прежнего diff могут быть ошибочно приняты за актуальные. Коррекция:
обновить текущие baseline-поля status/CON и явно сохранить старые значения как историю, если они нужны.
Владелец: автор документов. Проверка: сверить все текущие HEAD/path claims с plan source_checkout и
`git rev-parse HEAD`; исторические записи должны быть помечены датой/статусом.
Статус: OPEN.

## Итог

Проверена цепочка REQ r3 → AC r6 → CON r7 → plan r5 и затронутые реализации в d296. Содержательные
контракты по SQL serialization, общему parent-lock consumer surface, result/order/trade/recovery ordering,
registry refcount/lifecycle, exact orphan replay до parent/segment effects, retry/backoff, отказам и
T-50 ambient guard inventory в целом отражены в AC/CON/plan; AC-COMP-007 r6 проверяет наблюдаемые scoped
trade replay/refusal outcomes, а не навязывает внутренний механизм. Матрицы REQ→AC и task AC coverage
согласованы по статическому чтению. План не готов к переходу на реализацию до устранения VER-007—009 и
повторного статического согласования затронутых документов.

Статическая проверка: `git rev-parse HEAD`, `git status --short`, чтение перечисленных файлов и поиск
символов/entrypoints; тесты, сборка, SQL/БД, broker RPC, миграции и runtime concurrency не запускались.
AC и архитектурные гарантии здесь не получают runtime PASS. Наличие T-50 методов проверено в указанном
локальном source checkout; поведение их guards и полнота фактических вызывающих путей не запускались и
остаются будущей проверкой реализации.

---

<a id="SPEC-002"></a>
## Исторический SPEC-002 и предыдущие evidence

Статус: ТРЕБУЕТ ДОРАБОТКИ. Дата: 2026-10-07. Входы: REQ r2 / AC r4 / CON r5 / plan r3; затем авторская
актуализация AC r5 / CON r6 / plan r4. SCR-65-007/008 и T-50 catch-up inventory оставались открытыми;
ранее исправленные findings и evidence подробно описаны в [proposal_review.md](proposal_review.md), SCR-65-006—011.
SPEC-002 не подтверждает r3/r6/r7/r5; её исторические conclusions не переносятся на новые входы.


<a id="SPEC-004"></a>
## Delta 03 — SPEC-004

verification_id: SPEC-004
Статус: ТРЕБУЕТ ДОРАБОТКИ
Дата: 2026-10-08
Входы: REQ r3, AC r6, CON r7, plan r7, status от 2026-10-08; code checkout d296 HEAD `cc8453481ba51f9c663ca100d12c60127f89f4d3`.
Проверяющий контекст: независимая delta-проверка коррекций VER-007—010; неизменённая цепочка требований повторно не проходилась.

### Результаты прежних findings

- VER-007 — ЗАКРЫТ: start gate признаёт решения SCR-65-007/008 в CON r7, ownership `account_scope.go` назначает изменение общего parent-lock helper и regression его consumers.
- VER-008 — ЗАКРЫТ: `plan.yaml` фиксирует наличие трёх T-50 catch-up entrypoints в общем d296/main HEAD; validation требует проверить фактические wrappers, guard-before-effects и typed source outcome. Это статический inventory, не runtime evidence.
- VER-009 — ЗАКРЫТ: актуальные source path/HEAD согласованы в status и plan; прежний worktree 482/HEAD `08e679c` явно помечен исторической lineage.
- VER-010 — ОТКРЫТ: SPEC-003 ссылается на подробные SCR findings в `proposal_review.md`, но формулировка «история ниже» в SPEC-002 обрывает трассировку: файл содержит лишь краткую историю, а не полную запись и evidence. Локальная резервная копия вне checkout не является устойчивой ссылкой из документа. Исправить текст SPEC-003/002, сославшись на существующий review для полного evidence и маркировав нижний раздел только кратким резюме.

### VER-011 — MINOR — Plan r7 ссылается на ещё не существующий SPEC-004

Тип: несогласованная verification lineage. В `plan.yaml` r7 поле `based_on` указывает `verification.md#SPEC-004`, но при проверке якоря и записи SPEC-004 ещё нет. Это создаёт ссылку на будущий результат и переворачивает последовательность: SPEC-004 проверяет именно plan r7. После записи текущего review следует выпустить следующую редакцию плана, где `based_on` указывает на SPEC-004, а r7 остаётся входной revision, подтверждённой этой delta.

Последствие: revision и approval lineage плана невозможно однозначно восстановить; читатель может принять проверяемый план за результат review. Коррекция: в следующей редакции plan зафиксировать `based_on: verification.md#SPEC-004`, новый номер revision и актуальный статус review; до этой синхронизации SPEC-004 не даёт planning approval. Проверка: якорь существует, плановая revision старше/новее входной прозрачно, status совпадает.

### Итог

Исправления VER-007—009 подтверждены статически. VER-010 и VER-011 остаются открытыми; пакет пока не готов к переходу на planning. После исправления только ссылок/lineage повторить узкую delta 03. Implementation, tests, build, SQL/БД, broker RPC, migrations не запускались; runtime guarantees не проверялись.

<a id="SPEC-005"></a>
## Повторная delta 03 — SPEC-005

verification_id: SPEC-005
Статус: ТРЕБУЕТ ДОРАБОТКИ (VER-012 пока OPEN)
Дата: 2026-10-08
Входы: plan r8, status и verification после коррекции VER-010/011; code checkout d296 HEAD `cc8453481ba51f9c663ca100d12c60127f89f4d3`.

- VER-010 — закрыт: текущая и историческая записи явно направляют к `proposal_review.md` за полным evidence.
- VER-011 — закрыт: plan r8 ссылается на существующий SPEC-004; статус плана ожидает независимую delta.
- VER-012 — finding повторной delta: устаревший пункт следующего шага в status расходился с верхним статусом. Предыдущая коррекция не попала в указанные строки status.md; повторный текст внесён после reviewer finding и требует независимого подтверждения.

Повторную проверку истории и lineage выполнил независимый reviewer; после коррекции VER-012 требуется узкая delta 03. Tests, build, DB/SQL, broker RPC и runtime AC не запускались.

<a id="SPEC-006"></a>
## Финальная delta 03 — SPEC-006

verification_id: SPEC-006
Статус: PASS ПО ДОКУМЕНТАРНОЙ DELTA; ОЖИДАЕТ APPROVAL ПЛАНИРОВАНИЯ
Дата: 2026-10-08
Входы: plan r8, status после correction VER-012, SPEC-004 и SPEC-005; code checkout d296 HEAD `cc8453481ba51f9c663ca100d12c60127f89f4d3`.

- VER-010 — закрыт: полный SCR evidence доступен через `proposal_review.md`; краткая история SPEC-002 помечена как краткая.
- VER-011 — закрыт: plan r8 указывает на существующий SPEC-004; lineage проверена.
- VER-012 — закрыт: `status.md` назначает следующую независимую delta 03, согласованную с текущим статусом.
- Новых findings нет.

Граница: проверены только коррекции истории, ссылок, lineage и status. Runtime AC, tests, build, SQL/БД, broker RPC и migrations не запускались. Этот PASS завершает документарную delta 03, но не является approval planning и не доказывает runtime guarantees.

### Постпроверка синхронизации plan r9

После обновления плана до r9 независимая узкая delta подтвердила: `based_on` указывает на SPEC-006, `start_gate` требует только отдельный approval planning, а plan/status согласованы. Verdict: PASS, новых findings нет. Runtime AC этой постпроверкой не затрагивались.

