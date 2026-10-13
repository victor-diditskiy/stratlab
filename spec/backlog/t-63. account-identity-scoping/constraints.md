# Архитектурные ограничения: Принадлежность счёту и изоляция процессов (t-63)

Статус: ГОТОВО К ВЕРИФИКАЦИИ
Ревизия: 10
Основано на requirements revision: 3
Основано на acceptance criteria revision: 3
Дата: 2026-10-04
Изменения ревизии: T63-PROCESS-SCOPE-R34 / FIX-019 — обязательный pure bound-account guard до Executor dedup; атомарный interface/implementer/mock/test transition. Requirements/AC r3 прежние. Утверждено пользователем «одобряю» после T63-PROCESS-SCOPE-R34, 2026-10-04; обязательна независимая D входов 3/3/10.

Нормативный вход: [requirements.md](requirements.md) и [acceptance_criteria.md](acceptance_criteria.md).
Документ описывает целевую реализацию, а не выполненные изменения или результаты тестов.
BLOCKER-001 закрыт DEC-008; BLOCKER-002 закрыт выбором варианта 1 (DEC-009).
Unknown legacy raw не становится typed alias; такая история не получает гарантии автоматического
восстановления. Сохранность source/refs, scoped refusal, error propagation и operator mitigation
определены ниже. Новый источник доказательств или repair API не добавляется.
Готовность означает готовность документа к независимой проверке, не PASS реализации.

Текущая revision 10 утверждена в T63-PROCESS-SCOPE-R34 (пользователь «одобряю», 2026-10-04; журнал §43). История r9/T63-C-RESET-R26 сохранена в журнале §§34–35. После записи r10 VER r8 и plan r13 имеют stale lineage 3/3/9;  completed tasks/checkpoints не переписываются. До новой независимой D и E runtime correction запрещена.

Исторический источник revision 8: [утверждённый correction impact C по FIX-014](fixes-and-updates.md#12-fix-014-guarded-orderref-compatibility-adapter),
журнал r11; предыдущие FIX-001…013 и approvals сохранены в истории. Дата решения: 2026-10-03.
FVER-003…013 остаются OPEN до нового независимого 06. Requirements/AC не меняются.
Независимая verification r6 проверила входы 3/3/8; редакционное закрытие её MINOR отражено в r7.
Plan r2 (входы 3/3/7/5) устарел; прежние revisions сохраняются как история.
Реализация corrections требует утверждённого актуального follow-up plan.

## 1. Базис и применимые skills

| Источник | Что наследуется | Task-specific дельта / конфликт |
|---|---|---|
| [code-style](../../../.claude/skills/core/code-style.md), [skeleton](../../../.claude/skills/core/skeleton.md) | Стиль, слои, узкие consumer interfaces | Общая валидация identity без зависимости store от trading_robot/DI |
| [testing](../../../.claude/skills/core/testing.md) | Fakes, integration, проверка отказов | DSN только через internal/testdb.URL(t); старые примеры прямого DSN и make generate не применять |
| [store](../../../.claude/skills/domain/store.md) | Squirrel/SQL, context transaction, migrations | Account predicates, составные связи, сохранение orphan history, запрет destructive Down |
| [supervisor](../../../.claude/skills/domain/robot-supervisor.md) | Lease/owner, restart policy, shutdown | Глобальные list/sweep заменяются scoped; seed-error теперь блокирует bootstrap |
| [position](../../../.claude/skills/domain/trading-position.md) | Book/segment/facade, recovery, per-robot worker | Проверка до segment/gate; единая доказанная identity для lookup и fill classification |
| [executor](../../../.claude/skills/domain/trading-executor.md) | RPC → persist, Critical result, локальный dedup | Account и persisted owner проверяются до RPC; persist-before-RPC не вводится |
| [order-management](../../../.claude/skills/domain/order-management.md), [Finam](../../../.claude/skills/domain/finam-grpc-client.md) | Adapters, transport и retry owners | Payload account проверяется до конвертации; описание поля не доказывает уникальность ID |
| [robot-metrics](../../../.claude/skills/domain/robot-metrics.md) | Имена/типы/labels, lifecycle series, db_up | Фильтрация DB counts в SQL; label не заменяет scope |
| [task flow](../../../.claude/prompts/task_flow.md), [этап 02](../../../.claude/prompts/02-architect-constraints.md) | Только constraints, остановка; legacy stage-журнал не обновляется | При непройденном technical gate — ЗАБЛОКИРОВАНО |

Незакоммиченные изменения main/DI/book/monitoring изучены как текущий checkout, но не объявлены
утверждённой реализацией t-63. Изменения skills не входят в этот этап; устаревшие global keys,
comment-first attribution и продолжение после seed-error заменяются принятыми REQ. Follow-up
синхронизации skills выполняется после реализации по проектному протоколу. Старый code-style
также описывает отсутствие interfaces/mockgen; фактический код, skeleton и domain skills используют
consumer-side interfaces и targeted mockgen. Для t-63 принят этот действующий baseline; общий запрет
interfaces/моков из устаревшего описания не применяется. Это follow-up skills, не дополнительный scope.

## 2. Архитектурное резюме

Один trading process получает один проверенный account при bootstrap. Он передаётся явно в сервисы,
supervisor, book, executor, recovery и monitoring. Store получает обязательный account в каждой
операции над торговыми сущностями; UUID и входной DTO не заменяют проверку сохранённого владельца.
Реестр хранит отдельные account/name и UUID истории. Runs наследуют scope через сохранённого robot.

Потоки:

1. Источник YAML → проверенный снимок выбранного набора → регистрация пар → запуск процессных
   producers/recovery → supervisor → повторная проверка UUID/scope → acquire → runner.
2. Сигнал → facade/segment → проверенная позиция и risk input → ExecutionRequest → executor
   проверяет persisted identity → account-bound placer → RPC → scoped persistence → результат фасаду.
3. Stream/GetOrders/GetTrades → проверка payload/request account → read-only attribution всех
   доступных источников → durable evidence/known fact → segment/apply → scoped aggregates/gates.
4. Registry/store → account predicates → согласованный состав/count и DB gauges.

Владельцы status transitions и retry сохраняются. D3 не получает отдельного retry daemon,
raw inbox или placement resolver. Доказанная связь IDs должна переживать restart до финального
order persist; broker keys определены DEC-008, физическая схема — CON-DATA-010, CON-DATA-013, внутренний OrderRef — CON-ARCH-002.

## 3. Архитектурные решения

### ADR-001 — Явный account в API хранения и неизменный scope процесса

- Контекст: глобальные stores используются общим контейнером, в том числе вне trading process.
- Варианты: env внутри store; mutable account на общем store; явный обязательный аргумент.
- Решение: обязательный account в store operations, read-only account в process components;
  общие pure validators в `internal/types/account_identity.go`, поля DTO остаются строками.
- Причина: проверяемый scope без глобального состояния, скрытого fallback и зависимости offline DI от env.
- Последствия: меняются consumer interfaces/fakes; пустой account никогда не означает «все счета».
- Связи: REQ-INV-001, REQ-DATA-002, REQ-CONF-002, AC-SEC-003, AC-SEC-004.

### ADR-002 — Identity и история защищены БД

- Контекст: отдельное чтение перед upsert/write допускает race; каскады уничтожают историю.
- Варианты: только проверка в RobotService; SQL constraints + атомарные store operations.
- Решение: UNIQUE(account_id,name), immutable account/robot ownership, составные FK positions;
  guarded writes/parent checks и отказ удаления при истории, включая ссылки без FK.
- Причина: AC включают прямую запись позиции и независимые соединения.
- Последствия: legacy orders/trades нельзя просто включить в валидируемые FK с обязательным parent.
  Точный orphan replay не выполняет UPDATE; новые facts проверяются полностью.
- Связи: REQ-INV-005, REQ-DATA-003, REQ-DATA-006, REQ-DATA-014, AC-CONC-009.

### ADR-003 — Проверенный набор до writers и runners

- Контекст: SeedRobots пропускает ошибки, а BuildRobotProcess уже запускает subscriptions.
- Варианты: сохранить best-effort seed; транзакционный package apply; snapshot/validate/apply с fail-fast.
- Решение: последний вариант D2; чистую валидацию отделить от регистрации и старта producers.
- Причина: невалидный набор не должен запускать старый robots.config. Пакетная атомарность — t-56.
- Последствия: ранее успешные регистрации при DB failure сохраняются; cleanup нужен и до Supervisor.Run.
- Связи: REQ-FUNC-002, REQ-FUNC-003, REQ-FUNC-004, REQ-ERR-001, AC-ERR-004, AC-ERR-013.

### ADR-004 — Типизированная корреляция 1:1 и отдельная durable identity

- Контекст: DEC-008 подтверждает стабильные O/trade keys и 1:1 O/E; ранний stream может прийти
  до order payload, а Place — вернуть только E. Исторический executor смешивал типы в order_id.
- Варианты: один нетипизированный ключ; запись неполной заявки с фиктивными quantity/status;
  отдельная identity с nullable typed O/E и необязательным материализованным payload.
- Решение: третий вариант. `finam_order_identities` владеет внутренним UUID, account и раздельными
  O/E; UNIQUE(account,order_id) и UNIQUE(account,exec_id) действуют независимо для непустых значений.
  `finam_orders` хранит фактически полученный payload; ранняя identity не создаёт фиктивный payload.
  `finam_trades` дедуплицируется UNIQUE(account,trade_id), дата не входит в ключ.
- Причина: подтверждённая пара может содержать O=E; разные заявки также могут иметь равные строки
  разных типов. Только typed lookup и проверенная пара разрешают корреляцию.
- Последствия: обычный lookup становится read-only, запись evidence отдельной transaction;
  материализация возвращает внутренний OrderRef. Два разных доказанных кандидата дают conflict,
  не автоматическое слияние runtime history. CON-DATA-010, CON-DATA-013 и CON-CONC-002 определяют механизм.
- Связи: REQ-DATA-009, REQ-DATA-016, REQ-DATA-011, REQ-DATA-013, AC-DATA-015.

### ADR-005 — Store outcomes отделены от инфраструктурных сбоев

- Контекст: lookup сейчас имеет побочную запись, trade retry повторяет любой error, fallback скрывает отказ.
- Варианты: bool/nil без причины; различимые scope/identity/content errors и replay outcome.
- Решение: второй вариант; общий vocabulary ошибок в `internal/types/account_identity.go`,
  outcome persistence отличает inserted, compatible replay и legacy replay; SQL error сохраняет cause.
- Причина: conflict нельзя лечить fallback/retry; сбой после RPC не даёт права повторить Place.
- Последствия: callers сначала классифицируют, затем применяют существующий retry/fatal policy.
- Связи: REQ-ERR-002, REQ-ERR-003, REQ-ERR-004, AC-ERR-007, AC-ERR-010.

### ADR-006 — Снимок состава без нового version counter

- Контекст: требования допускают версию, но не требуют её; отдельные list/count расходятся.
- Варианты: persisted membership version; read snapshot со списком и len(list).
- Решение: scoped SELECT списка всех статусов и count=len возвращённого списка;
  отдельный CountByAccount для потребителей, которым нужен только count.
- Причина: одна statement snapshot достаточна; не нужен новый writer/version lifecycle.
- Последствия: два отдельно вызванных API не считаются одним снимком; status не меняет membership.
- Связи: REQ-FUNC-010, REQ-STATE-003, REQ-CONC-005, AC-DATA-011, AC-CONC-004.

### ADR-007 — Maintenance deployment и forward-fix после новых данных

- Контекст: старый binary не знает account, прежние UNIQUE несовместимы с новой историей.
- Варианты: rolling; offline migration и restore/forward-fix.
- Решение: D1, второй вариант; Down обязан отказать без изменений, если не доказана совместимость.
  Основной путь отката — проверенное восстановление backup до возобновления writes; после новых фактов — forward-fix.
- Причина: удаление/слияние истории ради старой схемы не разрешено.
- Последствия: отдельно принимаются schema validation и D3 до допуска общей multi-account DB.
- Связи: REQ-COMP-001, REQ-COMP-002, AC-COMP-001, AC-COMP-003.

### ADR-008 — SUPERSEDED BY ADR-009

Неактивная историческая запись revision 3. Причина замены: VER-001, неверная предпосылка
legacy mapping при отсутствии exec_id. Не участвует в active coverage. Прежнее решение:

Сохранить source history и отделить её от typed read-model

- Контекст: исправить смысл старого order_id одним UPDATE невозможно: E/E может быть fallback
  либо реальной парой с равными строками. Удалять исходные UUID/IDs/refs запрещено.
- Варианты: угадать O по равенству строк; переписать историю; сохранить source columns и добавить
  отдельную типизированную identity и внутренние refs.
- Решение: последний вариант. Старые order_id/exec_id заявки сохраняются без изменения значений
  как source_order_id/source_exec_id; canonical O/E читаются из identity. Исторические position/event
  refs остаются на месте, к ним добавляются внутренние UUID refs. Новый код не пишет E в поля O.
- Причина: это сохраняет факты, допускает неизвестный O и не требует расследования historical account.
- Последствия: migration строит только доказанные typed aliases; E/E даёт E, но не выдуманный O.
  Legacy source rows читаются отдельно; runtime projections не считают их разными заявками при
  доказанной общей identity. Новый retry не создаёт вторую materialization одной identity.
- Связи: REQ-DATA-006, REQ-DATA-010, REQ-REC-004, REQ-COMP-003, AC-REC-001, AC-DATA-015.

### ADR-009 — SUPERSEDED BY ADR-010

Неактивная запись revision 4: ожидала решения BLOCKER-002. Прежний текст:

Source history с неизвестным типом legacy ID

- Контекст: исторический `orderIDOf` сохранял OrderId, а при его отсутствии ExecId ещё до появления
  exec_id. NULL/empty этой колонки не различает два происхождения. DEC-008 допускает одинаковую
  строку O одной заявки и E другой; account/position/comment сами по себе не доказывают одну заявку.
- Варианты: угадать тип по названию поля; считать raw одновременно O и E; сохранить raw отдельно
  без typed aliases до доказательства. Первые два варианта нарушают REQ-DATA-016/AC-EDGE-007.
- Решение в доказанной части: третий вариант. Исходные UUID/поля/refs сохраняются; неизвестный
  тип не становится ни O, ни E. Identity имеет оба aliases NULL, исторические refs могут ссылаться
  на её UUID по единственному исходному source, но это не broker lookup и не доказательство типа.
- Причина: сохранение истории реализуемо без выдумывания недостающего знания. Состав исторического
  account по DEC-001 не меняется и не требует расследования.
- Последствия: обычный typed resolver не может гарантированно присоединить такую identity к O/E.
  Нельзя выдать отсутствие typed candidate за доказательство отсутствия legacy source этой заявки.
  Механизм гарантированного восстановления остаётся BLOCKER-002, а не задачей будущего planner.
- Связи: REQ-DATA-006, REQ-DATA-016, REQ-REC-007, REQ-REC-008, REQ-REC-009;
  AC-REC-007, AC-EDGE-009, AC-EDGE-007, AC-DATA-015; CON-DATA-012.

### ADR-010 — Unknown legacy как история с отказом автоматической корреляции

- Контекст: одинаковые raw/NULL могут происходить от настоящего O или fallback E; DEC-008 допускает
  cross-kind collision. Пользователь выбрал вариант 1 BLOCKER-002, зафиксированный DEC-009.
- Варианты: угадать тип; добавить внешний источник доказательств; сохранить unknown и ограничить recovery.
- Решение: последний вариант. Migration фиксирует immutable признак неопределённости, сохраняет
  source/UUID/refs без typed aliases. Runtime не исправляет тип и не использует raw как broker alias.
- Механизм: indexed refusal guard по account/raw и по account/position; он только запрещает эффект,
  не выбирает identity. Guard выполняется до not-found/early evidence/materialization/trade apply,
  в recovery до успешного reconciled и в прямом executor до RPC. Исход — CON-ERR-003.
- Последствия: unknown legacy не группируется с typed facts и не участвует в автоматических sums.
  Если она относится к восстанавливаемой позиции, неполнота не подменяется нулевыми aggregates/успехом;
  гейт её robot/symbol закрыт, независимая позиция продолжает обычный flow. Repair источника вне t-63.
- Связи: DEC-009, REQ-DATA-016, REQ-REC-007/008/009, REQ-ERR-006, REQ-DOC-004;
  AC-EDGE-009, AC-REC-008, AC-ERR-014/015, AC-CONC-010, AC-DOC-004.

#### Уточнения ADR-001/003/004/005/007/010 в correction revision 6

Продуктовые решения ADR сохраняются. Их уточнённые механизмы — CON-ARCH-002, CON-DATA-003/004/007/010/013,
CON-CONC-003, CON-ERR-003, CON-CONF-002, CON-OBS-002, CON-LIFE-001 и CON-TEST-002/003.
Источник: утверждённый C, FIX-001…011; требования и AC не меняются.

| Альтернатива | Почему отклонена | Сохранённый риск / контроль |
|---|---|---|
| Local attribution имеет безусловный приоритет над comment | Теряется независимое противоречие, разрешается чужой финансовый факт | Совместная проверка + negative effects assertions |
| Optional typed interfaces/raw fallback | Тесты и runtime незаметно обходят identity contract | Обязательные interfaces, атомарная адаптация ручных fakes |
| Создать segment, затем откатить при refusal | Cache/metrics/gates уже наблюдаемы; rollback не доказан | Persisted accepted outcome до segment, exact replay не apply |
| Любой error retry/fatal | Refusal превращается в PlaceRetry/глобальную остановку | Typed classification до caller effects; post-RPC Critical сохраняется |
| Raw/source ID как broker index | Снова угадывается тип, смешиваются namespaces | Отдельный immutable source-history API |
| Glob + Stat или chmod-only тест | Stat не доказывает enumeration, chmod зависит от прав | os.ReadDir и error injection в OS boundary |
| Logger внутри pure loader или повторное чтение для diagnostics | Смешение владельцев, snapshot уже не единственный источник | Immutable diagnostic outcomes, публикация bootstrap |
| Fake весь процесс либо вручную StopCancel | Не проверяет production callback wiring и scope isolation | Общий builder и реальные core components |
| Переписать migration без сведений о применении | Уже развёрнутая БД не получает исправление, history расходится | Получено подтверждение отсутствия применения; modify только двух невыпущенных t-63 SQL |


## 4. Реестр ограничений

Краткие записи ниже раскрываются в разделах 5–18. Каждая ОБЯЗЫВАЕТ указанный компонент;
слово «заблокировано» относится к готовности механизма, не отменяет REQ/AC.

| ID | Краткое ограничение | REQ | AC | Источник/причина |
|---|---|---|---|---|
| CON-ARCH-001 | Явный scope, validators и направления зависимостей | REQ-INV-001 | AC-SEC-004 | ADR-001 |
| CON-ARCH-002 | OrderRef вместо подстановки E в O | REQ-DATA-016 | AC-DATA-015 | ADR-004/008 |
| CON-OWN-001 | Единственный owner каждого effect | REQ-FUNC-011 | AC-HAPPY-004 | position/executor skills |
| CON-DATA-001 | Pair identity и status-safe upsert | REQ-DATA-001 | AC-CONC-003 | ADR-002 |
| CON-DATA-002 | Position/account/robot/run integrity | REQ-DATA-003 | AC-DATA-006 | ADR-002 |
| CON-DATA-003 | Parent checks без разрушения orphan history | REQ-DATA-004 | AC-REC-004 | ADR-002 |
| CON-DATA-004 | Однократный backfill всех четырёх таблиц | REQ-DATA-005 | AC-DATA-001 | D1 |
| CON-DATA-005 | История блокирует удаление | REQ-DATA-014 | AC-CONC-009 | ADR-002 |
| CON-DATA-006 | Запрет недоказанной broker key schema | REQ-DATA-013 | AC-DATA-015 | ADR-004; контракт принят |
| CON-DATA-007 | Durable evidence и read без side effects | REQ-DATA-011 | AC-REC-002 | ADR-004; CON-DATA-010 |
| CON-DATA-008 | Content-aware dedup и единая fill identity | REQ-DATA-012 | AC-DATA-014 | ADR-004/005; key принят |
| CON-DATA-009 | Count всех статусов и statement snapshot | REQ-FUNC-010 | AC-CONC-004 | ADR-006 |
| CON-DATA-010 | Физическая схема identity/payload/refs | REQ-DATA-011 | AC-REC-002 | ADR-004 |
| CON-DATA-013 | Доказательная legacy migration без потери source history | REQ-DATA-006 | AC-DATA-001 | ADR-010 |
| CON-CONC-001 | Scope и write в одной атомарной операции | REQ-CONC-002 | AC-SEC-003 | store skill |
| CON-CONC-002 | DB arbitration alias/trade, проверка результата | REQ-CONC-003 | AC-CONC-005 | ADR-004; DB arbitration |
| CON-CONC-003 | Lock order, короткие sections, без RPC под lock | REQ-NFR-001 | AC-NFR-001 | executor/position skills |
| CON-LIFE-001 | Bootstrap fail-fast и cleanup всех стадий | REQ-ERR-001 | AC-ERR-004 | ADR-003 |
| CON-LIFE-002 | Scope registry, restart, run и runner | REQ-FUNC-008 | AC-STATE-004 | supervisor skill |
| CON-ERR-001 | Различимые отказы, без fallback через conflict | REQ-ERR-002 | AC-ERR-008 | ADR-005 |
| CON-ERR-002 | Сохранить post-RPC/retry/fatal/cancel semantics | REQ-ERR-004 | AC-ERR-009 | executor/position skills |
| CON-CONF-001 | Единые account/name правила | REQ-CONF-002 | AC-CONF-003 | ADR-001 |
| CON-CONF-002 | Полностью проверенный snapshot YAML | REQ-FUNC-005 | AC-ERR-003 | ADR-003 |
| CON-OBS-001 | Scoped collect → gauges и db_up | REQ-OBS-001 | AC-OBS-001 | metrics skill |
| CON-OBS-002 | Structured identity diagnostics | REQ-OBS-003 | AC-OBS-004 | REQ-SEC-002 |
| CON-COMP-001 | Offline rollout и безопасный rollback | REQ-COMP-002 | AC-COMP-003 | ADR-007 |
| CON-SEC-001 | Проверять payload до конвертации | REQ-SEC-001 | AC-SEC-001 | Finam skill |
| CON-SEC-002 | Persisted identity до open/close RPC | REQ-FUNC-009 | AC-SEC-005 | ADR-001 |
| CON-PERF-001 | SQL filtering, bounded temporary state | REQ-NFR-001 | AC-NFR-002 | position skill |
| CON-TEST-001 | Изолированная БД, fake broker, реальные constraints | REQ-COMP-004 | AC-COMP-005 | testing + memory |
| CON-TEST-002 | Детерминированные seams и call-site regression | REQ-CONC-006 | AC-CONC-008 | testing skill |
| CON-ERR-003 | Unknown legacy refusal до эффекта и закрытый existing gate | REQ-ERR-006 | AC-ERR-014, AC-REC-008 | ADR-010 |
| CON-TEST-003 | Unknown legacy fixtures и caller effects | REQ-REC-008 | AC-EDGE-009, AC-CONC-010 | ADR-010 |
| CON-DOC-001 | Контракты и runbook вместе с реализацией | REQ-DOC-001 | AC-DOC-001 | ADR-007 |
| CON-SCOPE-001 | Не поглощать соседние задачи | REQ-DOC-003 | AC-DOC-003 | requirements §5 |

## 5. Components, ownership и dependencies

### CON-ARCH-001 — Явный scope

ОБЯЗАН: `RobotProcessConfig` получает проверенный AccountID на entrypoint; BuildRobotProcess передаёт
его в RobotService, RunManager, SupervisorDeps/RunnerDeps, PositionBook, Executor и monitoring.
Store API чтения/записи robots/runs/positions/orders/trades получает обязательный account; операции
по UUID включают account predicate, операции runs — join/EXISTS сохранённого robot. Пустой account
возвращает validation error. DTO тоже содержит AccountID, и write сравнивает DTO со scope аргумента.

ОБЯЗАН: pure validators и общие sentinel/type errors размещать в `internal/types/account_identity.go`;
`types` не импортирует store/trading_robot/DI. Consumer interfaces принадлежат position/executor/supervisor;
DI связывает конкретные stores. НЕ ДОЛЖЕН общий BuildContainer требовать trading account для offline команд:
account-bound RobotService/RunManager собираются на trading boundary; их container accessors принимают scope.
Сохранять рядом unscoped runtime overload/fallback запрещено. Причина: ADR-001.
Связи: REQ-INV-001, REQ-DATA-002, AC-SEC-004.

### CON-ARCH-002 — OrderRef в DTO и позиционных ссылках

ОБЯЗАН: `internal/types/order_ref.go` определяет value object OrderRef с AccountID, IdentityID (UUID),
OrderID и ExecID (неизвестные значения отсутствуют, не заменяются другим типом). IdentityID — локальный
ключ, не broker OrderId. FinamOrder read-model, ExecutionResult и локальный BrokerOrder несут его явно;
broker DTO по-прежнему сохраняет раздельные исходные O/E. Consumer не объявляет response.AccountID
доказанным без проверок CON-SEC-001, CON-SEC-002.

ОБЯЗАН: Executor.persistOrder возвращает сохранённый OrderRef; Success возможен только после
материализации payload. E-only success содержит IdentityID+ExecID и неизвестный OrderID. Существующие
applyOpenResult/applyCloseResult проверяют scope/identity, а не только `res.OrderID != ""`.
Основные typed entrypoints `MarkOpening`/`MarkOpen`/`MarkClosing`/`SetCloseOrderID`/`ClosePosition`
принимают scoped OrderRef и атомарно сохраняют соответствующий open/close identity UUID вместе с
переходом/audit. Для source-compatible callers допускается отдельный raw-signature adapter, который
трактует аргумент строго как OrderId и в той же DB-транзакции находит ровно один persisted,
не-unresolved OrderRef в заданном account. Он только делегирует typed entrypoint: не вызывает
RecordEvidence, не создаёт identity/alias, не обновляет aliases и не пишет raw order string напрямую.
Нет результата, неоднозначность, unresolved legacy, несовпадение scope или owner дают отказ до
изменения позиции, refs или audit. ExecId нельзя передавать этому adapter как OrderId; E-only caller
передаёт typed OrderRef либо получает отказ. Проверка persisted account/robot/position выполняется
до idempotent no-op. Первичный draft→opening до RPC допускает отсутствующий ref по прежнему lifecycle;
UUID заявки заранее не выдаётся за broker факт.
Успех размещения без обоих broker IDs не превращается в fabricated identity или retriable Place:
это ошибочный post-RPC результат, обрабатываемый как Critical по CON-ERR-002.

ОБЯЗАН: open_order_id/close_order_id и audit.order_id для новых записей содержат только настоящий O
либо NULL; E остаётся в identity. При допустимой поздней паре обновляются typed read-model/refs, но
не position status: t-65 не поглощается. Удаление/замена close ref при RevertClosing использует прежний
lifecycle и очищает оба представления этой текущей ссылки; исторический audit не переписывается.
Book recovery dedup, localOrderToBrokerOrder, restoreDraft, closeSize, fillBreakdown, sumOrderSize,
computeTradeLens и syncMismatch сравнивают IdentityID. Чтение каждого такого UUID ограничено account
и сохранённой position/robot. Broker RPC GetOrder/Cancel никогда не получает IdentityID или E вместо O.
При неизвестном O и доказанном typed E применимы существующие account GetOrders/stream пути, не новая resolver петля.
Отсутствие обоих typed aliases у legacy source рассматривается отдельно в CON-DATA-013/BLOCKER-002.
Причина: устранение fallback во всех consumers, не только в SQL. Связи: REQ-DATA-016, REQ-REC-007,
REQ-REC-009, REQ-COMP-003, AC-DATA-015, AC-REC-007, AC-COMP-004.

**Уточнение correction revision 6.**

Recovery merge/dedup, close sizing, fill breakdown, mismatch и trade lens используют account+IdentityID,
включая E-only и payloadless evidence; raw IDs не служат альтернативным ключом. Read errors возвращаются
caller-у. Неполный legacy set не допускается к финансовому recalc или открытию reconciled gate.

Position store проверяет persisted identity account/robot/position и parents в transaction **до**
idempotent status return. Поздний close run того же robot допустим; равенство close run и opening run
не требуется. Scoped ref transitions атомарно обновляют canonical UUID, настоящий O либо NULL и audit.
RevertClosing очищает обе текущие close ссылки; исторические события сохраняются. SetPositionID
проверяет обе стороны связи и не переносит уже принадлежащую другой позиции identity.

Consumer interfaces и adapters обязательны по CON-DATA-007; nullable KnownOrder metadata — CON-DATA-010.
Связи: FIX-003/FIX-009, AC-DATA-009, AC-DATA-015, AC-SEC-004.

**Уточнение correction revision 7 (FIX-012).**

Все прямые callers `MarkOpening`, `MarkOpen`, `MarkClosing`, `SetCloseOrderID` и `ClosePosition`, включая
тестовые callers, используют scoped `OrderRef` и входят в атомарную миграцию интерфейса. Успешный
transition fixture заранее создаёт persisted identity с тем же account/position; чужая identity остаётся
negative control. Draft→opening без broker identity сохраняет прежний lifecycle.
Запрет raw compatibility overload из r7 заменён в r8 узким исключением FIX-014, описанным
в основной норме CON-ARCH-002 выше: guarded adapter разрешает persisted scoped OrderRef
и делегирует typed transition в той же транзакции. Unguarded raw bypass остаётся запрещённым.
Это исключение также определяет совместимый переход callers до завершения их typed миграции.

### CON-OWN-001 — Владельцы

ОБЯЗАН сохранить следующий ownership; проверки на соседних границах не создают второго автора состояния.

| Состояние/effect | Owner | Граница |
|---|---|---|
| Проверенный набор конфигов | bootstrap loader | Один immutable snapshot до регистрации |
| Robot registration/status/config | RobotService → RobotStore | Scope и SQL lifecycle guard |
| Runs/lease | RunManager → RobotRunStore | Owner guard + scope в acquire/renew/sweep/finish |
| Pending restart/runner lifecycle | Supervisor | Актуальный scoped registry; cached robot не authoritative |
| Order RPC | Executor → account-bound OrderPlacer | Facade не отправляет самостоятельный RPC |
| Canonical order evidence | OrderStore | Live/recovery/executor вызывают один persistence contract |
| Trade факт | TradeStore | Один dedup/content outcome |
| Position/cache/gates и trade aggregates | PositionBook/segment | Store защищает persistence, не запускает новый apply owner |
| Runtime terminal escalation | Facade/runner либо root cancellation | Существующее различие order Critical и trade fatal |
| Process streams/recovery/cleanup | RobotProcess и main | Один account на весь lifecycle |
| DB gauges/db_up | Metrics.Collect | Scoped readers, публикация только результата своего account |
| D1/D4 | Operator runbook | Технический deployment/ручной перенос запуска |

НЕ ДОЛЖЕН новый resolver самостоятельно менять position status или снимать gates.
Причина: сохранение t-34/t-42 owners без внедрения t-65. Связи: REQ-FUNC-011, REQ-REC-009, AC-HAPPY-004.

## 6. Data, store и migrations

### CON-DATA-001 — Robot identity

ОБЯЗАН: robots.account_id — отдельный TEXT NOT NULL CHECK(account_id <> ''), без постоянного default;
UNIQUE(account_id,name) создаётся до снятия global name UNIQUE в одной migration transaction.
UUID и local name сохраняются. Updates account запрещены DB guard; runtime изменение пары означает
регистрацию новой пары, а не UPDATE name/account старого UUID. JSON стратегии account не заменяет.

ОБЯЗАН: pair upsert обновляет status атомарно с учётом текущей строки в ON CONFLICT: stopped/error/
pending_stop сохраняются, terminated допускает прежнее running. Read-before-upsert не даёт гарантии.
Lookup по name требует account; по UUID — тот же scope. Причина: ADR-002.
Связи: REQ-INV-002, REQ-INV-003, REQ-STATE-001, REQ-CONC-001, AC-DATA-016, AC-DATA-017.

### CON-DATA-002 — Position и run

ОБЯЗАН: finam_positions.account_id имеет тот же NOT NULL/nonempty контракт. Составной FK
(robot_id,account_id) → robots(id,account_id), backed UNIQUE(id,account_id), обеспечивает прямую SQL-защиту.
Nullable run проверяется FK (run_id,robot_id) → robot_runs(id,robot_id), backed UNIQUE(id,robot_id);
NULL допускается, другой run того же robot допустим. Нельзя использовать независимые FK, не доказывающие пару.
Account/robot сохранённой позиции не переносятся через Update; DB guard запрещает такую подмену.
Все переходы/update metrics и position_events читают scope позиции и остаются одной transaction с audit.
Причина: атомарность сохранённого владельца, включая прямую SQL-запись.
Связи: REQ-DATA-002, REQ-DATA-003, REQ-INV-003, AC-DATA-006, AC-DATA-007, AC-DATA-016.

### CON-DATA-003 — Новые parents и legacy-сироты

ОБЯЗАН: OrderStore/TradeStore в той же transaction, что INSERT/link/attribution change, проверяет
сохранённые robot/position/run. Account родителей совпадает, position.robot_id равен robot,
непустой run принадлежит robot; run закрытия не обязан равняться position.run_id.
Parent rows удерживаются до commit против конкурентного delete. Новый факт без нужного parent отклоняется.

ОБЯЗАН: account-scoped чтение сохранённой сироты не использует обязательный INNER JOIN к отсутствующему parent.
Совместимый повтор сначала сравнивает сохранённые ссылки/содержимое и возвращает отдельный legacy no-op,
без UPDATE, связывания, сегмента, fill и gate. Отсутствие родителей проверяется по БД, не по входному legacy flag.
Изменение attribution требует полной parent validation; лечить старые ссылки нельзя.
НЕ ДОЛЖЕН migration добавлять обычные валидируемые parent FK на всю orphan history; даже NOT VALID FK
не освобождает последующие UPDATE от проверки. String position_id старого order, включая пустую строку,
сохраняется без cast/backfill в вымышленный UUID. Причина: ADR-002.
Связи: REQ-DATA-004, REQ-REC-004, REQ-REC-005, AC-REC-004, AC-REC-005, AC-REC-006.

**Уточнение correction revision 6.**

ОБЯЗАН: persisted immutable source membership проверяется до ветки новых parent requirements: точный повтор
существующей orphan history возвращает no-op без parent создания, alias/ref enrichment, segment/recalc/gate.
Входной legacy_source не даёт такого права. Обычный trade replay сравнивает существенные
robot/position/canonical order/symbol/side/size/price; receive/created timestamps не меняют финансовый факт.
Отдельный source-history read/replay contract хранит исходные IDs отдельно от typed OrderRef.
Read/no-op branch не захватывает trade row lock перед будущими parent locks; изменяющий путь начинает
общую preparation заново и revalidates сохранённый факт. Конкурентные тесты используют две SQL-сессии,
барьер на удержании реального lock и ограниченный deadline, а не scheduler sleeps.

Прямые link/ref entrypoints проверяют владельцев атомарно по CON-ARCH-002.
Связи: FIX-006/FIX-009, AC-REC-004, AC-REC-005, AC-DATA-009.

### CON-DATA-004 — Legacy migration

ОБЯЗАН: новая goose migration в maintenance transaction добавляет account всем четырём таблицам,
назначает всем исходным строкам ровно `1993176`, затем ставит NOT NULL/nonempty, без постоянного DEFAULT.
Отсутствующие parents orders/trades допускаются; существующие проверяются на согласованность всех
известных robot/position/run связей. Конфликт останавливает transaction, не исправляется переносом.
UUID, names, statuses, JSON, IDs, refs и строки сохраняются. Ранее выпущенные migration files не переписываются;
исключение для двух невыпущенных t-63 SQL определено ниже подтверждённым deployment input.

ОБЯЗАН: повтор мигратора проверять через goose version ledger; не выполнять повторный безусловный UPDATE
account после появления новых строк. Прерванная transaction откатывается целиком. Preflight и after-check
сверяют counts, идентичности и ссылки, включая сирот; проверка состава account не равна расследованию provenance.
Причина: принятый D1 и REQ-DATA-005, REQ-DATA-006, REQ-DATA-007, REQ-DATA-008. Связи: AC-DATA-001, AC-DATA-002, AC-DATA-003, AC-DATA-004.

**Уточнение correction revision 6.**

ОБЯЗАН: исправлять только невыпущенные t-63 migrations:
`migrations/20261001000001_t63_account_identity.sql` (D1) и
`migrations/20261001000002_t63_broker_identity.sql` (D3), действие `modify`.
Pre-t63 migrations и ранее выпущенная migration history неизменяемы. Основание исключения для этих
двух файлов — явное подтверждение пользователя об отсутствии применения вне тестовых БД.
Новая repair migration и перенос уже выпущенных canonical UUID в этот correction scope не входят.

ОБЯЗАН: тестировать полную цепочку от historical schema/source fixtures на disposable *_test БД
через internal/testdb.URL(t), без исполнения Down/пересоздания пользовательских БД. Исторические
fixtures включают writer до exec_id и nullable-column переход по CON-TEST-003. Уже мигрированная
тестовая схема сама по себе не доказывает исправление D1/D3: тест создаёт изолированный исходный
schema fixture и применяет изменённые SQL заново. Тестовые names/schema isolation задаются планом
в пределах действующего testdb contract; production schema не участвует.

Oracle D1: every existing parent edge согласован либо вся D1 transaction откатывается; для допустимых
orphan исходные rows/UUID/refs сохранены. Oracle D3: `(O,E)+(E,E)` в обеих очередностях сохраняет одну
доказанную identity, полный source history и max fill; owner/1:1 conflict откатывает всю D3 transaction.
При отказе D3 уже завершённая D1 не объявляется откатившейся: процессы остаются остановлены,
причина исправляется по maintenance runbook, D3 повторяется до conservation PASS.

Выкладка после окончательного выполнения задачи остаётся одним maintenance окном: остановленные
writers → backup/preflight → D1 → D3 → conservation/refs/guards checks → новый runtime.
Между D1 и D3 runtime не запускается. Автоматический destructive Down не используется для устранения
отказа. Для Down сохраняются исходные safe-refusal preconditions ADR-007/CON-DATA-004; тесты должны
проверить отказ без потери истории при недоказанных preconditions. Исправления после реального выпуска
идут forward-fix путём, исходные выпущенные SQL после этого не переписываются.


Связи: FIX-007/FIX-008; AC-DATA-001, AC-DATA-003, AC-COMP-001, AC-COMP-003.
Migration corrections применяются только в утверждённом follow-up execution; не на этапе 02.

### CON-DATA-005 — Защита истории от удаления

ОБЯЗАН: RobotStore.Delete ограничивает account, блокирует целевой robot и проверяет отсутствие всех
фактов в одной transaction: robot_runs, finam_positions, finam_orders, finam_trades, position_events,
strategy_snapshots и раннего durable order evidence после утверждения D3; учитывать прямой robot_id
и ссылки через существующие run/position/order.
Заменить robot→run/position/order/snapshot CASCADE на запрещающие удаление ограничения;
ссылки run SET NULL, разрушающие сохранённые связи при удалении run, также не дают путь обхода защиты.
Позиция с историей не удаляется ради удаления robot. Защищаемые inserts/link/audit получают lock robot
до проверки parent; delete получает конфликтующий lock, затем читает историю отдельным SQL statement
после ожидания (READ COMMITTED), чтобы увидеть commit конкурента. Тест включает обе очередности.

ОБЯЗАН: DB delete guard учитывает имеющиеся references без FK, а store не вызывает прямой DELETE
до этой проверки; новый migration не делает fake FK parents для старых сирот. Обновление/удаление
вне разрешённых store APIs не является способом очистки истории. Пустой робот удаляется штатно.
Причина: каскады и факты без FK нельзя покрыть одной проверкой positions. Связи: REQ-INV-005,
REQ-DATA-014, REQ-CONC-002, AC-DATA-010, AC-DATA-011, AC-CONC-009.

### CON-DATA-006 — Принятые broker keys

ОБЯЗАН: использовать (account_id, OrderId) для заявок и (account_id, trade_id) для сделок без даты
или искусственного session discriminator. OrderId и ExecId имеют разные namespaces и связь 1:1;
значения разных типов могут быть равны без отождествления заявок. Новый ExecId для уже доказанного
OrderId при отличающемся известном ExecId — conflict. Новый fallback E → OrderId запрещён.
НЕ ДОЛЖЕН приписывать пользовательское подтверждение публичному API или требовать повторного
подтверждения этих свойств. Вместимость/формат физических колонок остаётся технической проверкой;
исходные IDs не усекать. Причина: ADR-004, DEC-008, BLOCKER-001 CLOSED.
Связи: REQ-DATA-013, REQ-DATA-016, AC-DATA-015. Контракт принят; физическая схема определена CON-DATA-010, CON-DATA-013.

### CON-DATA-007 — Read/resolve/evidence

ОБЯЗАН: lookup только читает, не заполняет exec_id и не обновляет произвольный OR match.
Отдельная evidence operation получает проверенный account, typed IDs и согласованные position/robot
источники, сохраняет доказанную связь до финального order row. Не создаёт фиктивные status/quantity.
Результат ранней корреляции — отдельный identity outcome, а не FinamOrder с выдуманными нулевыми полями;
его тип и store contract находятся в `internal/store/order_identity_store.go`.
Late placement сливается с durable evidence; canonical identity применяется и к legacy Place(E).
Исходные ID сохраняются; NULL/пустой alias не является ключом; разные типы с одинаковой строкой не равны.
Противоречие local order/comment выявляется до evidence write и apply. Early segment разрешён по
подтверждённой позиции своего robot/account; отсутствие final order само по себе не запрет.

НЕ ДОЛЖЕН current `order_id=exec_id` считаться доказательством типа ID без проверенного происхождения.
Для новых данных неизвестный OrderId не заполняется ExecId; это правило распространяется на
execution result и позиционные ссылки. Схема миграции legacy формы и место canonical reference
определены CON-DATA-010, CON-DATA-013 и CON-ARCH-002; дополнительное подтверждение API не требуется.
Причина: durable t-42 behavior и отсутствие raw inbox. Связи: REQ-FUNC-012, REQ-DATA-016,
REQ-DATA-011, REQ-REC-007, REQ-REC-008, AC-REC-007, AC-REC-002, AC-EDGE-009, AC-EDGE-007.

**Уточнение correction revision 6.**

ОБЯЗАН: order/trade/live/recovery используют один порядок проверки: account payload → typed local
lookup → сопоставление всех предъявленных O/E и независимого comment attribution → сохранённый
parent graph → evidence/persist outcome → in-memory apply. Lookup error не считается отсутствием
заявки и не разрешает fallback по comment. При наличии обоих источников robot/position/side/symbol
должны быть совместимы; отсутствующий источник не выдумывается. Trade сохраняет фактический
symbol/side/size/price события и проверяет их против owner graph, а не подменяет symbol из позиции.
Один найденный alias не разрешает проигнорировать противоречащий второй alias.

Consumer interfaces position требуют typed lookup/evidence/list/ref операции явно; type assertions
не могут отключать обязательную проверку. Bound adapters и все ручные fakes меняются атомарно.
Отказ не создаёт segment, payload, identity aliases, audit или финансовые изменения. Store transaction
возвращает принятое событие/ref; только после commit создаётся segment и выполняется apply через
существующего владельца PositionBook. Exact replay не вызывает apply. In-memory cache не является
доказательством persisted owner. Никакие DB/RPC не выполняются под book/segment/executor mutex.

### CON-DATA-008 — Trade dedup и fill classification

ОБЯЗАН: TradeStore после конкурентного conflict читает существующий fact и сравнивает robot/position,
canonical order, symbol, side, size и price. Decimal size сравнивается численно; текущие price-типы
и NUMERIC precision не меняются. CreatedAt/receive time не ключ. Совместимый replay — no-op,
несовместимый — content conflict без rewrite/apply. Classification открытия/закрытия, sumOrderSize,
closeOrderFilled, trade lens и recovery используют одну canonical identity, не равенство сырых aliases.
Монотонный fill update сохраняет существующий max semantics и точность. Raw trade до доказанной
атрибуции не становится новой обязанностью t-63. Причина: REQ-DATA-012, REQ-REC-009;
ссылки: AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-CONC-008, AC-COMP-004.
Trade key — (account_id, trade_id) без даты, согласно DEC-008 и CON-DATA-006; content checks сохраняются.

### CON-DATA-009 — Состав и count

ОБЯЗАН: RobotStore предоставляет CountByAccount без status filter и snapshot всех строк account
одним SELECT + count=len(rows). Snapshot возвращается только после успешного чтения всех rows;
ошибка/rows.Err не возвращает частичный успешный состав. Empty → пустой список/0. Отдельные list/count
не маркируются согласованным snapshot. Новая membership version не вводится. Причина: ADR-006.
Связи: REQ-FUNC-007, REQ-FUNC-010, REQ-STATE-003, REQ-CONC-005, AC-HAPPY-005, AC-CONC-004.

### CON-DATA-010 — Физическая схема D3

ОБЯЗАН: новая migration создаёт следующие связи; новые persistent сущности принадлежат OrderStore,
а не независимому resolver/background owner. Все account columns — TEXT NOT NULL/nonempty, без default.

| Объект | Поля/ограничения | Назначение |
|---|---|---|
| finam_order_identities | id UUID PK; account_id; order_id TEXT NULL; exec_id TEXT NULL; UNIQUE(account_id,id); отдельные partial UNIQUE(account_id,order_id) и UNIQUE(account_id,exec_id) WHERE соответствующий ID IS NOT NULL | Раздельные namespaces и стабильная внутренняя identity; O=E допустимо в одной или разных строках по разным типам |
| Та же identity | robot_id UUID NULL, position_id TEXT NULL, run_id UUID NULL; symbol/side nullable, если источник не сообщает; observed_filled_quantity NUMERIC(20,6) NULL; primary_order_row_id UUID NULL | Проверенная атрибуция, реально наблюдённый fill и указатель на материализацию; неизвестные поля не заполняются выдуманными фактами |
| finam_orders | Существующий id UUID сохраняется; account_id; identity_id UUID; source_order_id/source_exec_id — прежние order_id/exec_id с сохранением значений; остальные payload/status/quantity/timestamps/refs без потерь | История полученного payload, не таблица placeholder orders |
| finam_trades | UNIQUE(account_id,trade_id) вместо global UNIQUE; nullable order_identity_id; исходный order_id и все поля факта сохраняются | Дедуп по T и типизированная корреляция с известной заявкой |
| finam_positions | nullable open_order_identity_id / close_order_identity_id | Локальные ссылки при неизвестном O; старые open_order_id/close_order_id сохраняются |
| position_events | nullable order_identity_id | Audit новой ссылки без подстановки E в order_id |

ОБЯЗАН: finam_orders.(account_id,identity_id) ссылается на identity.(account_id,id); identity pointer
primary_order_row_id ссылается только на payload своей identity/account: composite FK
identity.(account_id,id,primary_order_row_id) → finam_orders.(account_id,identity_id,id),
DEFERRABLE INITIALLY DEFERRED для первой материализации; referenced tuple обеспечивается
неотложенным UNIQUE(account_id,identity_id,id) на finam_orders.
Position/trade UUID refs также ссылаются на identity того же account;
у position_events account проверяется через сохранённую позицию в atomic transition, обязательный
parent FK на старые orphan events не вводится. Typed ID columns запрещают пустую строку; отсутствие
нормализуется в NULL, source columns сохраняют реальные legacy NULL/empty. У source_order_id снимаются
прежние NOT NULL/global UNIQUE: новый E-only payload имеет NULL source_order_id. Ни index, ни lookup
по source columns не используются для новой broker identity. Отказные partial indexes/EXISTS
CON-DATA-013 не разрешают identity lookup, linking или upsert по raw. Legacy provenance фиксируется полем
legacy_source BOOLEAN NOT NULL DEFAULT false у orders/trades: migration помечает исходные строки,
затем DB guard запрещает INSERT с true и изменение этой отметки. Это не параметр runtime API;
exact replay всё равно сравнивает сохранённые ссылки, account и содержимое, одного флага недостаточно.
Identity без обоих aliases
разрешена только для сохранения старой строки без доказанного ID, не для нового брокерского факта.

ОБЯЗАН: known-owner/side/symbol identity согласовываются до записи с parent graph. Поля owner,
доказанные O/E и account нельзя заменить при upsert; неизвестный alias допускает только однократное
доказанное заполнение. Read API LookupOrderIdentity(ctx,account,O,E) не пишет; Evidence API и
CreateOrder возвращают один сохранённый OrderRef/outcome после CON-CONC-002. Два разных кандидата
при совместной подаче O/E — identity conflict без merge/delete, даже если их position совпадает.
Comment не доказывает равенство двух заявок одной позиции.

ОБЯЗАН: ранний event со своей подтверждённой позицией сохраняет identity и только фактически
полученные поля; primary_order_row_id остаётся NULL до настоящего placement payload. Реальный early fill
пишется как nullable observed_filled_quantity с max semantics, не как вымышленная quantity/status.
Поздний placement находит ту же identity и материализует payload один раз, сохраняет накопленный fill;
полный FinamOrder read-model содержит typed O/E из identity и max подтверждённых filled quantities.
Операции без payload возвращают identity outcome, не FinamOrder с ложными финансовыми полями.
Для position readers вводится KnownOrder (identity, observed fill, nullable Payload *FinamOrder)
в order_identity_store.go. Scoped list по позиции перечисляет canonical identities, включая ранние;
close-size/fill sums используют известный fill один раз. Recovery синтезирует BrokerOrder из payload
только при его наличии; неизвестные quantity/status не превращаются в нули или NEW. FinamOrder
остаётся моделью реально материализованного payload, ListKnownOrders — отдельной read-model границей.

ОБЯЗАН: первую materialization арбитрировать lock identity row и CAS primary_order_row_id IS NULL;
payload INSERT и установка pointer — одна transaction. DB INSERT guard не разрешает новую payload
строку, если identity уже материализована; повтор проходит сравнение и возвращает существующий
payload. Guard устанавливается после миграционного переноса исходных строк. Наследованные несколько
source rows одной доказанной identity сохраняются; runtime enumeration возвращает одну canonical
заявку, raw history reader — все исходные строки. Новых history duplicates runtime не создаёт.

ОБЯЗАН: новые известные trades с доказанным O получают order_identity_id после scope/parent validation;
lookup по TradeEvent.OrderID означает только kind=order. Если broker ID отсутствует, но независимая
подтверждённая метка допускает существующий known-position intake, нельзя выдумывать order identity:
сохраняется допустимый факт с nullable ref и прежним unclassified outcome. Это не raw inbox и не право
обработать неподтверждённый comment; к orphan исключение не расширяется. Совместимый повтор сравнивает canonical UUID и исходные
существенные поля; уже принятые fills не применяются повторно. Старая nullable связь дочитывается через
typed lookup при recovery, без фиктивного parent и без изменения атрибуции orphan; если O/E доказан
позднее, пересчёт известных сделок использует ту же identity, а не raw string equality.

ОБЯЗАН: runtime fill updates затрагивают одну identity/canonical payload, используют max, не сумму
копий source history. Исторические nullable refs допускаются; новый store write не использует это как
обход родительской проверки. Indexes: identity typed UNIQUE, (account,robot_id,position_id), orders
(account,identity_id)/(account,position_id), trades (account,position_id,transact_at)/(account,order_identity_id).
Raw source_order_id не становится runtime lookup key или новым conflict target.
Причина: ADR-004, ADR-010. Связи: REQ-DATA-002, REQ-DATA-009, REQ-DATA-016, REQ-DATA-011,
REQ-DATA-012, REQ-REC-007, REQ-REC-009, AC-DATA-015, AC-REC-002, AC-CONC-005.

**Уточнение correction revision 6.**

ОБЯЗАН: KnownOrder содержит OrderRef, observed fill и отдельно nullable сохранённые attribution
metadata (robot/run/position/symbol/side), даже когда Payload=nil. Неизвестный status, quantity или side
не синтезируется. Для materialized read filled=max(payload filled, observed filled). Early факт не
маскируется под полноценный broker snapshot; decimal fill сохраняется в локальном read-model.
Это не расширяет задачу до общей починки broker quantity DTO (t-58).

Связи: FIX-003, AC-REC-002, AC-REC-007, AC-COMP-004; canonical consumers — CON-ARCH-002.

### CON-DATA-011 — SUPERSEDED BY CON-DATA-012

Неактивная историческая запись revision 3. VER-001 опроверг seed raw→O при NULL/empty exec_id.
Прежний текст сохранён для истории; его правила не действуют и исключены из active coverage:

Legacy mapping и проверка сохранности

ОБЯЗАН: выполнить CON-DATA-004 для account и структурной целостности, затем в том же maintenance
окне перенести типизированную identity без удаления/переприсвоения исходных facts. Source column
rename order_id→source_order_id и exec_id→source_exec_id сохраняет точные значения, NULL и ссылки;
DTO OrderID/ExecID после migration читаются из identity. Не переписывать старые position/event refs
и не выводить истинный O из даты, comment или равенства строк разных типов.

| Исходные поля order row | Доказанный typed seed | Что остаётся неизвестным |
|---|---|---|
| Непустой raw O, exec_id NULL/empty | kind=order, O=raw | E |
| raw NULL/empty, E непустой | Только kind=exec, E=exec_id | O |
| Непустые raw и E, raw != E | Пара O=raw, E=exec_id | Ничего по IDs; parent graph проверяется отдельно |
| raw=E, оба непустые | Только kind=exec, E=exec_id | O: fallback и реальная O=E не различимы без дополнительной пары |
| Оба ID отсутствуют | Identity для исходной строки без aliases | Оба ID; не угадывать и не использовать empty как ключ |

ОБЯЗАН: grouped migration использует только доказанные равенства одного типа и доказанные O/E пары;
разные типы с одинаковой строкой не группируются. Если несколько source rows доказанно обозначают
одну заявку, сохранить каждый исходный id/payload/refs, назначить общую identity и один primary payload.
Canonical UUID выбирается детерминированно из исходных UUID группы; primary payload — первая
по transact_at DESC NULLS LAST, затем created_at DESC, затем UUID ASC строка; все другие исходные строки
остаются raw history. Это правило выбора сохранённого order snapshot, не новое правило position status.
Observed fill группы — max фактически сохранённых filled_quantity, не сумма. Все варианты исходных
quantity/status сохраняются в source rows; выбор snapshot не переписывает старые финансовые факты.
Доказанное нарушение 1:1 или противоречащие существующие parents останавливают migration,
не чинятся слиянием. Неоднозначная атрибуция source row не становится правом runtime apply.

ОБЯЗАН: если order/trade orphan, сохранить его account/строку/ссылки; отсутствующий parent не блокирует
migration. Canonical identity такой группы не даёт права на runtime apply: без согласованного существующего
parent graph доступен только raw/scoped history и exact replay no-op. Отсутствующий parent не создаётся,
его предполагаемый owner не подставляется из другой строки. Mixed группа с orphan source не даёт
права переатрибутировать orphan по соседнему валидному source. Runtime проверяет eligibility конкретного
источника до enrichment/apply; legacy membership фиксируется migration, не входным флагом запроса.

ОБЯЗАН: historical position/event ref связывать с внутренним UUID только при единственном согласованном
order source того же account/position/robot; match здесь — восстановление старой сохранённой ссылки,
не нетипизированный broker lookup. Если source отсутствует, оставить nullable ref и исходную ссылку.
Trade.order_id трактуется как O из TradeEvent; backfill canonical ref выполняется только по доказанному
O и согласованным существующим parents. Для orphan не дописывать новые ссылки. Дополнение отсутствующего
O подтверждённой парой после restart проходит обычный evidence contract для согласованных известных
фактов; exact orphan replay не дополняет aliases/refs и не вызывает recalc/gate.

ОБЯЗАН: после migration сверить исходные UUID/count/поля/refs всех четырёх таблиц и position_events;
сравнение order IDs учитывает переименование source columns, а не трактует NULL canonical O как потерю
исходного E. Проверить группы, typed uniqueness, cross-account collisions, настоящие SQL NULL, E/E,
реальную доказанную пару O=E и последовательность E-only → O/E → restart → O-only.
Две несовместимые identity, обнаруженные после migration, дают runtime conflict, не скрытую миграцию
или repair истории. Исторический счёт по-прежнему безусловно 1993176; происхождение не расследуется.
Причина: ADR-008. Связи: REQ-DATA-005, REQ-DATA-006, REQ-DATA-007, REQ-REC-003,
REQ-REC-004, REQ-REC-005, AC-DATA-001, AC-DATA-003, AC-REC-001, AC-REC-004, AC-EDGE-007.

### CON-DATA-012 — SUPERSEDED BY CON-DATA-013

Неактивный контракт revision 4: безопасный seed без выбранной recovery policy. Прежний текст:

Legacy mapping без недоказанной типизации

ОБЯЗАН: выполнить CON-DATA-004 для account и структурной целостности, затем в том же maintenance
окне перенести типизированную identity без удаления/переприсвоения исходных facts. Source column
rename order_id→source_order_id и exec_id→source_exec_id сохраняет точные значения, NULL и ссылки;
DTO OrderID/ExecID после migration читаются из identity; для неизвестного типа оба NULL/отсутствуют.
Scoped source-history reader возвращает исходные значения отдельно, не под видом typed DTO.
Не переписывать старые position/event refs
и не выводить истинный O из даты, comment или равенства строк разных типов.

| Исходные поля order row | Доказанный typed seed | Что остаётся неизвестным |
|---|---|---|
| Непустой raw, exec_id NULL/empty | Нет доказанного типа: отдельная legacy identity, O=NULL, E=NULL; raw сохраняется только в source | И тип raw, и пара O/E |
| raw NULL/empty, E непустой | Только kind=exec, E=exec_id | O |
| Непустые raw и E, raw != E | Пара O=raw, E=exec_id | Ничего по IDs; parent graph проверяется отдельно |
| raw=E, оба непустые | Только kind=exec, E=exec_id | O: fallback и реальная O=E не различимы без дополнительной пары |
| Оба ID отсутствуют | Identity для исходной строки без aliases | Оба ID; не угадывать и не использовать empty как ключ |

ОБЯЗАН: grouped migration использует только доказанные равенства одного типа и доказанные O/E пары;
разные типы с одинаковой строкой не группируются. Если несколько source rows доказанно обозначают
одну заявку, сохранить каждый исходный id/payload/refs, назначить общую identity и один primary payload.
Canonical UUID выбирается детерминированно из исходных UUID группы; primary payload — первая
по transact_at DESC NULLS LAST, затем created_at DESC, затем UUID ASC строка; все другие исходные строки
остаются raw history. Это правило выбора сохранённого order snapshot, не новое правило position status.
Observed fill группы — max фактически сохранённых filled_quantity, не сумма. Все варианты исходных
quantity/status сохраняются в source rows; выбор snapshot не переписывает старые финансовые факты.
Доказанное нарушение 1:1 или противоречащие существующие parents останавливают migration,
не чинятся слиянием. Неоднозначная атрибуция source row не становится правом runtime apply.

ОБЯЗАН: если order/trade orphan, сохранить его account/строку/ссылки; отсутствующий parent не блокирует
migration. Canonical identity такой группы не даёт права на runtime apply: без согласованного существующего
parent graph доступен только raw/scoped history и exact replay no-op. Отсутствующий parent не создаётся,
его предполагаемый owner не подставляется из другой строки. Mixed группа с orphan source не даёт
права переатрибутировать orphan по соседнему валидному source. Runtime проверяет eligibility конкретного
источника до enrichment/apply; legacy membership фиксируется migration, не входным флагом запроса.

ОБЯЗАН: historical position/event ref связывать с внутренним UUID только при единственном согласованном
order source того же account/position/robot; match здесь — восстановление старой сохранённой ссылки,
не нетипизированный broker lookup. Если source отсутствует, оставить nullable ref и исходную ссылку.
Trade.order_id трактуется как O из TradeEvent; backfill canonical ref выполняется только по доказанному
O и согласованным существующим parents. Для orphan не дописывать новые ссылки. Дополнение отсутствующего
O подтверждённой парой после restart проходит обычный evidence contract, только если уже имеется
доказанный typed E той же identity. Для строки с неизвестным типом raw этого основания нет
(BLOCKER-002); exact orphan replay не дополняет aliases/refs и не вызывает recalc/gate.

ОБЯЗАН: после migration сверить исходные UUID/count/поля/refs всех четырёх таблиц и position_events;
сравнение order IDs учитывает переименование source columns, а не трактует NULL canonical O как потерю
исходного E. Проверить группы, typed uniqueness, cross-account collisions, настоящие SQL NULL, empty, E/E,
реальную доказанную пару O=E и последовательность E-only → O/E → restart → O-only.
Две несовместимые identity, обнаруженные после migration, дают runtime conflict, не скрытую миграцию
или repair истории. Исторический счёт по-прежнему безусловно 1993176; происхождение не расследуется.
Причина: ADR-009. Связи: REQ-DATA-005, REQ-DATA-006, REQ-DATA-007, REQ-REC-008,
REQ-REC-004, REQ-REC-005, AC-DATA-001, AC-DATA-003, AC-REC-007, AC-REC-004, AC-EDGE-007.

ОБЯЗАН: строки с неизвестным типом сохранять независимо, без группировки по совпадению raw с O/E
другой identity. Ни совпадение account/position/robot/comment, ни отсутствие второго кандидата,
ни одинаковые symbol/side/quantity/time не являются доказательством типа или тождественности заявки.
Не превращать source columns в альтернативный нетипизированный broker index. Сохранённый UUID ref
доказывает историческую ссылку на source, но не происхождение находящейся в нём строки ID.

ОБЯЗАН: test seam включает writer до добавления exec_id (`41f7a98:executor.go:orderIDOf`), затем
историческую nullable-column migration и D3 mapping. Проверяются обе истории одинакового raw/NULL:
Place без O с E=X и Place с O=X/E=Z; для одинаковых сохранённых raw/NULL inputs поздняя пара
O=Y/E=X даёт одинаковый отказ по DEC-009, без угадывания различной реальной истории.
Повторить для empty; проверить SQL NULL без подмены Go empty, исходные UUID/raw/refs, cross-kind
collision, orphan eligibility и отсутствие новых aliases в результате одного rename/backfill.

Граница готовности: эти запреты исправляют недоказанный seed, но не закрывают AC-REC-007/REQ-REC-007.
Нельзя объявлять автоматическую корреляцию этой legacy-категории реализуемой, создавать второй fact
по правилу «ноль typed candidates» или выбирать новый terminal outcome без решения BLOCKER-002.
Политика read-only/отказа/ручного доказательства ниже является вариантом, не принятой заменой REQ.
Связи дополнительно: REQ-REC-007, REQ-REC-009, AC-REC-007, AC-EDGE-009, AC-COMP-004.

### CON-DATA-013 — Legacy mapping без недоказанной типизации

ОБЯЗАН: выполнить CON-DATA-004 для account и структурной целостности, затем в том же maintenance
окне перенести типизированную identity без удаления/переприсвоения исходных facts. Source column
rename order_id→source_order_id и exec_id→source_exec_id сохраняет точные значения, NULL и ссылки;
DTO OrderID/ExecID после migration читаются из identity; для неизвестного типа оба NULL/отсутствуют.
Scoped source-history reader возвращает исходные значения отдельно, не под видом typed DTO.
Не переписывать старые position/event refs
и не выводить истинный O из даты, comment или равенства строк разных типов.

| Исходные поля order row | Доказанный typed seed | Что остаётся неизвестным |
|---|---|---|
| Непустой raw, exec_id NULL/empty | Нет доказанного типа: отдельная legacy identity, O=NULL, E=NULL; raw сохраняется только в source | И тип raw, и пара O/E |
| raw NULL/empty, E непустой | Только kind=exec, E=exec_id | O |
| Непустые raw и E, raw != E | Пара O=raw, E=exec_id | Ничего по IDs; parent graph проверяется отдельно |
| raw=E, оба непустые | Только kind=exec, E=exec_id | O: fallback и реальная O=E не различимы без дополнительной пары |
| Оба ID отсутствуют | Identity для исходной строки без aliases | Оба ID; не угадывать и не использовать empty как ключ |

ОБЯЗАН: grouped migration использует только доказанные равенства одного типа и доказанные O/E пары;
разные типы с одинаковой строкой не группируются. Если несколько source rows доказанно обозначают
одну заявку, сохранить каждый исходный id/payload/refs, назначить общую identity и один primary payload.
Canonical UUID выбирается детерминированно из исходных UUID группы; primary payload — первая
по transact_at DESC NULLS LAST, затем created_at DESC, затем UUID ASC строка; все другие исходные строки
остаются raw history. Это правило выбора сохранённого order snapshot, не новое правило position status.
Observed fill группы — max фактически сохранённых filled_quantity, не сумма. Все варианты исходных
quantity/status сохраняются в source rows; выбор snapshot не переписывает старые финансовые факты.
Доказанное нарушение 1:1 или противоречащие существующие parents останавливают migration,
не чинятся слиянием. Неоднозначная атрибуция source row не становится правом runtime apply.

ОБЯЗАН: если order/trade orphan, сохранить его account/строку/ссылки; отсутствующий parent не блокирует
migration. Canonical identity такой группы не даёт права на runtime apply: без согласованного существующего
parent graph доступен только raw/scoped history и exact replay no-op. Отсутствующий parent не создаётся,
его предполагаемый owner не подставляется из другой строки. Mixed группа с orphan source не даёт
права переатрибутировать orphan по соседнему валидному source. Runtime проверяет eligibility конкретного
источника до enrichment/apply; legacy membership фиксируется migration, не входным флагом запроса.

ОБЯЗАН: historical position/event ref связывать с внутренним UUID только при единственном согласованном
order source того же account/position/robot; match здесь — восстановление старой сохранённой ссылки,
не нетипизированный broker lookup. Если source отсутствует, оставить nullable ref и исходную ссылку.
Trade.order_id трактуется как O из TradeEvent; backfill canonical ref выполняется только по доказанному
O и согласованным существующим parents. Для orphan не дописывать новые ссылки. Дополнение отсутствующего
O подтверждённой парой после restart проходит обычный evidence contract, только если уже имеется
доказанный typed E той же identity. Для unknown legacy корреляция запрещена по DEC-009; exact orphan replay не дополняет aliases/refs и не вызывает recalc/gate.

ОБЯЗАН: после migration сверить исходные UUID/count/поля/refs всех четырёх таблиц и position_events;
сравнение order IDs учитывает переименование source columns, а не трактует NULL canonical O как потерю
исходного E. Проверить группы, typed uniqueness, cross-account collisions, настоящие SQL NULL, empty, E/E,
реальную доказанную пару O=E и последовательность E-only → O/E → restart → O-only.
Две несовместимые identity, обнаруженные после migration, дают runtime conflict, не скрытую миграцию
или repair истории. Исторический счёт по-прежнему безусловно 1993176; происхождение не расследуется.
Причина: ADR-010. Связи: REQ-DATA-005, REQ-DATA-006, REQ-DATA-007, REQ-REC-008,
REQ-REC-004, REQ-REC-005, AC-DATA-001, AC-DATA-003, AC-REC-007, AC-REC-004, AC-EDGE-007.

ОБЯЗАН: строки с неизвестным типом сохранять независимо, без группировки по совпадению raw с O/E
другой identity. Ни совпадение account/position/robot/comment, ни отсутствие второго кандидата,
ни одинаковые symbol/side/quantity/time не являются доказательством типа или тождественности заявки.
Не превращать source columns в альтернативный нетипизированный broker index. Сохранённый UUID ref
доказывает историческую ссылку на source, но не происхождение находящейся в нём строки ID.

ОБЯЗАН: test seam включает writer до добавления exec_id (`41f7a98:executor.go:orderIDOf`), затем
историческую nullable-column migration и D3 mapping. Проверяются обе истории одинакового raw/NULL:
Place без O с E=X и Place с O=X/E=Z; для одинаковых сохранённых raw/NULL inputs поздняя пара
O=Y/E=X даёт одинаковый отказ по DEC-009, без угадывания различной реальной истории.
Повторить для empty; проверить SQL NULL без подмены Go empty, исходные UUID/raw/refs, cross-kind
collision, orphan eligibility и отсутствие новых aliases в результате одного rename/backfill.

По DEC-009 unknown legacy сохраняется как история без гарантии automatic linking; отказ имеет
точный контракт CON-ERR-003. AC-REC-007 относится к source с доказанным E; unknown проверяется
AC-EDGE-009/AC-REC-008/AC-ERR-014. Одинаковые сохранённые inputs H1/H2 получают одинаковый отказ,
а не разные угаданные эффекты. Это принятая граница гарантии, а не отложенный выбор planner.

ОБЯЗАН: migration добавляет в finam_orders `legacy_identity_unresolved BOOLEAN NOT NULL DEFAULT false`.
Признак устанавливается только для исходных строк без доказанных typed aliases (в том числе без обоих IDs);
DB guard запрещает новый INSERT с true и изменение признака/исходных ID таких строк runtime writers.
Значение задаёт migration по исходным полям, не caller. Source UUID, refs и history не удаляются.
Не группировать unknown source с typed группой или другим unknown source по совпадению raw.
Отдельный immutable marker нужен для отказа и диагностики после restart, не для нового resolver.

ОБЯЗАН: partial B-tree indexes `(account_id,source_order_id)` и `(account_id,position_id)`
WHERE legacy_identity_unresolved обслуживают два bounded EXISTS-запроса OrderIdentityStore:
1. `CheckLegacyIdentity(ctx,account,O,E)` — совпадает ли непустой предъявленный O или E с unknown raw;
2. `CheckLegacyPosition(ctx,account,positionID)` — есть ли unknown source или unresolved identity ref
   у сохранённой целевой позиции. Проверка position refs включает open/close identity из finam_positions,
   даже если source parent отсутствует; history reader не переатрибутирует orphan.
Пустые input IDs не участвуют в raw comparison. Account проверяется до обоих запросов;
неизвестный raw другого account не вызывает отказ. Parents не используются для угадывания типа.
Это exception к запрету source lookup CON-DATA-010 только для отказа: raw никогда не возвращает
broker identity, разрешение apply или ключ insert/upsert. SQL error распространяется как infra error.

ОБЯЗАН: guard одинаков для read lookup, evidence, CreateOrder, fill updates и trade attribution;
он выполняется даже при единственном уже существующем typed candidate, до ветки «0 кандидатов»
и до comment fallback. Trade.OrderID проверяется как входной O; для E-only/O-only выполняется
соответствующая непустая проверка. Все writes повторяют guard в той же transaction до effects.
Unknown rows immutable после D1 и защищены history delete guard: новый runtime не может создать,
убрать или переопределить препятствие между read-check и write. Advisory/parent/identity locks
для остальных typed фактов остаются CON-CONC-002/003; нового account-wide lock нет.

ОБЯЗАН: до получения полного known-orders набора позиции и до любого связанного recalc проверять
CheckLegacyPosition. Source-history API по UUID возвращает сохранённые данные независимо от guard;
ListKnownOrders не выдаёт unknown как полностью восстановленный typed набор. Raw чтение не включает
fill apply/recalc, а exact source replay не выводится из входной пары O/E и не снимает гейт.
При query collision и при unknown в целевой позиции действует CON-ERR-003. Закрытая history позиция
не блокирует другую активную позицию лишь из-за общего robot/symbol; совпадение входного broker ID
с её unknown raw по-прежнему не даёт права угадать связь.
Связи: REQ-DATA-006, REQ-DATA-016, REQ-REC-007/008/009, REQ-ERR-006;
AC-EDGE-009, AC-REC-007/008, AC-ERR-014/015, AC-CONC-010.

**Уточнение correction revision 6.**

ОБЯЗАН: evidence aliases всей typed группы вычислять до выбора primary payload; `(O,E)` и более
новый `(E,E)` сохраняют доказанный O. Проверка 1:1 и существующих owners применяется ко всей группе;
обе очередности source timestamps проверяются fixtures. Identity.unresolved_legacy не заменяет
нормативный per-source marker finam_orders.legacy_identity_unresolved и его immutable source guards.
Replay eligibility проверяется по конкретному сохранённому источнику, не соседней строке группы.
Связи: FIX-006/FIX-008, AC-REC-007, AC-REC-004, AC-DATA-015; rollout — CON-DATA-004.

## 7. Concurrency, ordering и external I/O

### CON-CONC-001 — Atomic scope

ОБЯЗАН: обязательные writes ограничиваются account и сохранённым owner в том же SQL/transaction;
zero RowsAffected классифицируется через scoped re-read как допустимый replay, not-found или refusal,
но не как успех несохранённого изменения. AcquireRun проверяет/блокирует robot до cleanup runs;
heartbeat/sweep/finish/balance/status/config/error updates включают scope вместе с прежним owner predicate.
Sweep не обновляет глобальную таблицу с последующим отбором. Position transition+audit остаются атомарными.
Существующий WithTx contract использует принятую transaction и не commit-ит её самостоятельно;
внешний admission contract PositionStore не расширяется в t-63. Если нужно отличить чужой UUID
от отсутствующего, store проверяет predicate принадлежности и возвращает только refusal outcome;
строка чужого владельца не выдаётся сервису/книге. Один scoped not-found не доказывает допустимый replay.
Причина: REQ-CONC-002,
REQ-CONC-004, REQ-DATA-015. Связи: AC-SEC-003, AC-SEC-004, AC-DATA-012, AC-ERR-007.

### CON-CONC-002 — DB arbitration identity и materialization

ОБЯЗАН: OrderIdentityStore/OrderStore/TradeStore используют PostgreSQL transaction advisory locks
для предъявленных typed keys (account,kind,value), включая trade_id при insert/replay. Ключ кодируется
однозначным tuple, а не конкатенацией через ':': JSON-массив строк ["t63",account,kind,value],
SHA-256 его UTF-8 bytes, первые 8 bytes big-endian как signed bigint. Формат один для всех writers. Все полученные lock IDs сортируются по числу, дубли убираются; захват только в этом
порядке через pg_advisory_xact_lock. Hash collision вызывает лишнее ожидание, но не совпадение identity:
SQL сравнивает исходные account/kind/value. Глобального или account-wide торгового lock нет.

ОБЯЗАН: сначала валидировать input и собрать все предъявленные typed keys, затем в write transaction взять
key locks, выполнить read-only attribution/candidate lookup и получить parent locks по CON-CONC-003.
Exact допустимый orphan replay завершается no-op до parent validation. Для mutation после parent locks
повторно читаются rows/CAS перед записью. После успешного отказного guard CON-DATA-013 ноль typed кандидатов — новая identity после
полной parent validation; один — проверка соответствия и заполнение только неизвестного alias;
два разных — conflict/rollback без изменения какой-либо строки. Тот же O с другим E и тот же E с
другим O — conflict. O=E не особый случай: это два разных lock namespaces/column predicates.
После row lock повторно читать сохранённую пару; CAS и RowsAffected не подменять локальным объектом. Unknown legacy guard
даёт отказ CON-ERR-003 до этой ветки и не участвует как candidate для merge.

ОБЯЗАН: early pair и late CreateOrder используют тот же протокол. Identity+observed fill, первая
materialization+primary pointer и новая trade insertion+content arbitration атомарны в соответствующей
transaction. Trade-key lock входит в общий отсортированный набор до parent/identity locks; совместимый
повтор не обновляет row и не применяется повторно. SQL UNIQUE/FK остаются окончательной защитой,
serialization/deadlock error откатывает всю операцию и идёт по текущей infra policy без повторного RPC.
Для принятой внешней transaction callers соблюдают этот же порядок и не ждут broker I/O под locks;
store не делает отдельного commit. Process-local mutex эти гарантии не заменяет.
Причина: REQ-CONC-003, REQ-CONC-004, REQ-CONC-006, REQ-DATA-015.
Связи: AC-CONC-005, AC-CONC-006, AC-CONC-007, AC-CONC-008, AC-DATA-012, AC-ERR-007.

### CON-CONC-003 — Lock order и I/O

**Уточнение revision 9 — T63-C-RESET-R26, APPROVED 2026-10-04.**

Проверка completeness снимает существующий reconciled gate только для того же active inventory
robot/symbol и при отсутствии invalidation с момента начала этой проверки. Под segMu снимаются
полный отсортированный набор active position IDs символа и непрозрачный in-memory token проверки;
CheckLegacyPosition для каждого ID выполняется вне book.mu/segMu. Перед локальным false→true
под segMu повторно сравниваются полный набор IDs и token. Любой несовпадающий результат не даёт
права открыть gate. Новый SQL retry, lock через I/O и transport/readiness epoch policy не вводятся.

ОБЯЗАН: для write операций порядок typed advisory keys (если меняется broker identity/fact) → robot → run → position → identity → order payload → trade;
несколько однотипных ключей блокируются в стабильном порядке. Alias-only path после typed key locks
выполняет candidate lookup, разрешает parents, затем захватывает parent/row locks и повторно проверяет
identity/CAS по уточнению r7 ниже; при изменении результата не инвертирует порядок.
Удаление и вставка фактов используют совместимый parent-lock protocol из CON-DATA-005.
Evidence разрешается до position transition transaction. Сам transition не захватывает typed advisory
locks после parent locks: он проверяет неизменный OrderRef и owners в уже установленном порядке.
Delete проверяет наличие истории, но не вызывает evidence writer под robot lock. Это устраняет
обратное ожидание advisory→parent и parent→advisory. Несколько identity rows блокируются по UUID.

НЕ ДОЛЖЕН broker RPC проходить внутри DB transaction или под book.mu/segMu/executor.mu.
Book.mu используется для map операций, не для вызова segment/SQL; segMu защищает локальную память,
executor.mu — dedup map. Scoped reads/validation выполняются вне этих mutex; затем локальный state
повторно проверяется перед эффектом. Новые вложенные порядки mutex не вводятся.
Сохранённая immutable identity не меняется между pre-RPC check и RPC; lifecycle fencing не расширяется.
Причина: изоляция независимых роботов и сохранение existing executor contract.
Связи: REQ-CONC-002, REQ-NFR-001, AC-NFR-001, AC-CONC-009.

**Уточнение correction revision 6.**

**Уточнение correction revision 7 (FIX-013).**

ОБЯЗАН: общая writer preparation в account_scope/order_identity_store собирает все предъявленные advisory
keys (включая trade и order keys), сортирует по CON-CONC-002 и получает их до parent row locks.
Candidate lookup для write decision выполняется только после этих locks и без row lock; exact допустимый
orphan replay возвращает no-op до parent validation. Для любой mutation после key locks берутся parents
в порядке robot → run → position, затем identity → payload → trade; выполняются повторная row read/CAS и
запись. CreateOrderRef, RecordEvidence и InsertOutcome используют подготовленную outer transaction и полный
набор keys/parents; вложенный вызов не приобретает новые keys или более низкий parent tier после position.
WithTx не создаёт независимый commit. Pre-lock read-only inspection не определяет candidates/write outcome.
Изменившийся candidate set не вызывает retry операции: общий key lock сериализует всех writers одного
предъявленного alias. Ошибка возвращается по существующей policy; broker RPC под locks запрещён. Delete/history
writers сохраняют тот же порядок; новый lock manager/глобальный mutex не вводится.

Связи: FIX-005, AC-CONC-006, AC-CONC-007, AC-CONC-008; exact replay — CON-DATA-003.

## 8. Lifecycle, DI и background work

### CON-LIFE-001 — Bootstrap и cleanup

ОБЯЗАН: main сначала формирует process account/config и полностью проверенный набор, затем выполняет
регистрацию, и только после успеха разрешает producers/recovery/Supervisor.Run. BuildRobotProcess
отделяет создание dependencies от запуска background work, либо получает уже готовый snapshot и
гарантирует тот же порядок внутри; публичный seed не перечитывает YAML после validation.
Nil/неполные trading dependencies дают ошибку до эффекта, не fallback на global account.

ОБЯЗАН: тестируемая функция startup/run возвращает error/exit result в main; os.Exit/Fatal располагаются
после cleanup, а не обходят defers. При ошибке сборки/регистрации/старта закрываются уже созданные
ресурсы. RobotProcess владеет идемпотентным cleanup: остановить producers, дождаться consumers/drain,
закрыть async bus/процессные ресурсы в соответствии с текущим shutdown; account producer раньше reducer.
Обычный shutdown сохраняет supervisor drain до остановки торговых streams. StopCancel провязан до
запуска producers, поэтому ранний fatal не теряется. DB/client, которыми владеет общий Container,
не закрываются как чужие зависимости без определения их owner в entrypoint.
Причина: ADR-003. Связи: REQ-FUNC-004, REQ-ERR-001, REQ-ERR-005, AC-ERR-004, AC-ERR-012, AC-ERR-013.

**Уточнение correction revision 6.**

ОБЯЗАН: RobotProcessConfig.AccountID задаётся и проверяется на entrypoint. Общий внутренний builder
получает cfg и явный dependency bundle; production wrapper формирует bundle из Container, тесты —
из fake внешних источников. Builder не читает account из env. В bundle: logger, store dependencies,
OrderPlacer, broker order/trade readers, конкретные order/trade/account providers с fake underlying feeds,
price provider, asset/schedule/latest dependencies. Book/executor/bus/reducer/supervisor/runner/run-manager,
metrics и callbacks собираются одним и тем же кодом. Нельзя заменить весь runner/book заглушкой и
считать это проверкой end-to-end. Новые external client interfaces/generated mocks не нужны.

В main выделяется вызываемая bootstrap function с injected loader/build/listener boundaries;
production run и тесты используют её общий control flow. Root cancel связывается до Start, cleanup
проверяется при каждом отказе частичного старта. Не требуется запуск live main или настоящий listener.
Две независимые сборки в одной *_test БД проверяют одинаковые names/symbols/O/E, scoped reads/writes,
metrics и остановку A при живом B. Fatal test инициирует реальный persist failure через штатный callback,
а не вручную вызывает StopCancel. Recovery/stream order delivery направляется в реальные handlers.

Связи: FIX-001, AC-COMP-005, AC-ERR-010, AC-ERR-013; safety — CON-TEST-001.

### CON-LIFE-002 — Supervisor и runs

ОБЯЗАН: RobotService.List для reconcile возвращает весь account registry, не только running.
Pending restart хранит intent по UUID, но перед запуском заново использует текущую строку registry
и допустимый status; отсутствие в успешно прочитанном registry удаляет intent, read error — нет.
RunManager scope повторно проверяется до AcquireRun и на границе SQL; runner factory сравнивает
robot.AccountID с process account непосредственно перед созданием runner. Mismatch — invariant error,
без cleanup чужого run/RPC. Heartbeat/sweep/finish и count runs используют тот же account.
Достоверный пустой seed не равен пустой БД: текущая политика своего реестра сохраняется до t-61.
Причина: stale cached intent и account не являются ownership evidence. Связи: REQ-FUNC-007,
REQ-FUNC-008, REQ-STATE-002, REQ-STATE-005, AC-STATE-003, AC-STATE-004, AC-ERR-005, AC-SEC-003.

## 9. Error propagation, retry и recovery

### CON-ERR-001 — Классификация до fallback

ОБЯЗАН различать invalid scope/owner mismatch, identity ambiguity/conflict, content conflict,
not-found, compatible/legacy replay и infrastructure error. Wrapped errors сохраняют классификацию.
Read API не скрывает SQL error как nil record. `attributeTrade` возвращает outcome/error, а не bool,
теряющий причину. Local order и валидная comment проверяются совместно до linking/apply.

| Источник → caller | Системный эффект | Recovery owner |
|---|---|---|
| Loader/seed → startup/main | Nonzero, cleanup, no supervisor/runners | Следующий полный bootstrap |
| Store scope → supervisor/run manager | Отказ до acquire/cleanup, invariant log | Следующий authoritative reconcile |
| Pre-RPC identity → executor/facade | Отказ без RPC и без выдачи ошибки за broker failure | Существующий caller policy, без Place retry этого отказа |
| Payload mismatch → adapter | Не конвертировать/не доставлять чужой факт | Текущий stream lifecycle, диагностика |
| Identity/content conflict → book/facade | Нет link/apply/gate, no fallback/no persist retry | Диагностируемый отказ факта, без нового daemon |
| Not-found + доказанная позиция/comment → book | Разрешён early known fact | Единый attribution path |
| Lookup DB failure → book/recovery | Не считать not-found; в t-63 вернуть ошибку до apply | Существующий recovery/retry |
| Compatible replay → book | No second apply; legacy также no segment/gate | Persistence outcome |

При DB lookup failure выбран отказ текущей операции: независимого подтверждения отсутствующего
противоречия в нынешнем comment fallback нет. Это допустимый fail-closed вариант REQ-ERR-002,
не новая quarantine/readiness policy. Причина: ADR-005. Связи: REQ-FUNC-012, REQ-ERR-002,
REQ-ERR-003, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-SEC-006.

### CON-ERR-002 — Persistence, retry, cancellation

ОБЯЗАН: order persistence failure после RPC сохраняет Critical result → facade/runner stop;
post-RPC конфликт тоже не обозначает «заявки нет». Trade infrastructure failure использует существующий
bounded insert retry, затем fatal callback → root cancellation → process shutdown. Budget/backoff имеют
нынешний config source. Identity/content refusal не попадает в этот retry как transient DB error.
Ошибка эскалации логируется как критическая, но не превращает persist в success; production wiring
фатального callback обязательно до старта. Cancel проверяется до retry/fatal classification, штатный
shutdown не вызывает новый fatal и не снимает запреты. Recovery обрабатывает тот же scope/outcome,
не создаёт вторую retry петлю и не переотправляет Place из-за локального сбоя.
Причина: сохранение t-34/executor semantics. Связи: REQ-ERR-004, REQ-ERR-005,
AC-ERR-009, AC-ERR-010, AC-ERR-011, AC-ERR-012.

### CON-ERR-003 — Unknown legacy refusal и reconciled без обходов

**Уточнение revision 9 — T63-C-RESET-R26, APPROVED 2026-10-04.**

Каждый явный reset/refusal gate инвалидирует уже начатые проверки соответствующего robot/symbol,
даже если reconciled уже false и active inventory не изменился. Invalidation и запись false атомарны
под segMu. Book хранит per-symbol непрозрачный token (отдельный непустой объект, сравнение identity);
reset заменяет token, callback начатой проверки вправе открыть gate только при совпадении token.
Token не хранится в БД, не является transport generation, не создаёт новой стадии readiness и
не блокирует другие robot/symbol. Reconcile, начатый после reset, сохраняет штатное право повторной
проверки. При изменении inventory без reset прежний check также не открывает gate.

Техническая форма token фиксирована: ненулевой `*gateCheckToken` с непустой структурой, чтобы не
зависеть от Go equality указателей на zero-size objects. Map/token живут с segment; доступ только
под segMu; новый token создаётся при invalidation. Нет goroutine/channel/timer на проверку,
нет внешнего lifecycle resource. Сравнение inventory остаётся обязательным отдельно от token.
Область гарантии — completeness check; новая политика invalidation broker snapshot по transport epoch
в эту дельту не включена.

ОБЯЗАН: `ErrLegacyIdentityUnresolved` — различимая разновидность identity ambiguity в общем
`internal/types/account_identity.go`. Это не not-found/replay/SQL error; caller не запускает
transient persist retry, comment fallback, новый repair daemon или глобальный fatal по одному отказу.
Read-only history остаётся доступной. Причина: DEC-009, REQ-ERR-006.

| Граница | Обязательный эффект |
|---|---|
| Store identity/trade lookup/write → book | Отказ до новых aliases/payload/trade, fill apply/status/recalc; не log-and-continue |
| ListKnownOrders/CheckLegacyPosition → active position recovery | До обработки snapshot пометить существующий reconciled[robot,symbol]=false, вернуть неполноту; не подставлять empty orders/нулевые sums |
| Recover/LightRestore/stream → markReconciled / markAllReconciled | Reconcile success требует отсутствия unknown source/refs для каждой активной позиции robot/symbol; all-success не переписывает false для проблемного символа |
| Facade/segment signals | Существующий not_reconciled guard отклоняет open и close без нового RPC |
| Direct executor → placer | Account/parent validation, затем CheckLegacyPosition для целевой позиции; отказ до open/close RPC даже при обходе facade |
| Persistence после уже выполненного RPC | Сохраняется CON-ERR-002: Critical result, без утверждения «заявки нет» и без повторного Place |

ОБЯЗАН: каждый путь снятия гейта получает проверенный результат для своего robot/symbol, включая
успешный broker snapshot и prereplay; успех других позиций/счетов не снимает проблемный гейт.
DB I/O остаётся вне book/segment mutex, сам переход гейта — под существующим mutex; immutable unknown
marker не меняется runtime, поэтому успешный check не инвалидируется новым unknown INSERT.
Re-arm возможен только после доказанного устранения данных вне автоматического t-63 repair,
затем обычного полного recovery; рестарт/новый snapshot сами по себе evidence не создают.
Закрытые позиции не входят в active recovery и не блокируют другие позиции без спорных IDs/refs.

ОБЯЗАН: диагностика включает reason=legacy_identity_unresolved, доступные account/robot/position/source UUID
по существующей safe-log политике CON-OBS-002, без raw payload/секретов и новых high-cardinality labels.
Оператор получает неполноту и необходимость отдельно контролировать внешнее обязательство по REQ-DOC-004.
Связи: REQ-ERR-006, REQ-REC-008/009, REQ-DOC-004; AC-REC-008, AC-ERR-014/015, AC-DOC-004.

**Уточнение correction revision 6.**

ОБЯЗАН: existing typed identity/legacy/content errors сохраняются через wrapping до book/facade/recovery.
Executor возвращает typed error до RPC, а facade распознаёт его до retry и до передачи ошибки AsyncBus:
локальная диагностика, отсутствие apply/failure-transition и отсутствие fatal callback. В close loop такой
отказ не является broker rejection и не вызывает PlaceRetry. Временный pending завершённого запроса
снимается, но reconciled/legacy guard не открывается. Post-RPC persist failure по-прежнему Critical;
не превращать его в безопасный pre-RPC refusal и не повторять Place.

Trade refusal не вызывает TradePersistFail/escalateFatalPersist; инфраструктурный сбой сохраняет прежний
bounded retry и fatal policy. Recovery обрабатывает refusal по позиции и продолжает допустимые позиции;
отказ не учитывается как replayed/applied. LoadHeld/Restore/ReconcileSymbol/ReconcileFromOrders и
all-reconciled проверяют legacy sources **и open/close canonical refs**, включая отсутствие source parent.
Закрытая unrelated history не блокирует активную допустимую позицию. Финансовый recalc имеет ту же
проверку полноты, а не только входной guard. Тест проходит до реального facade/worker callback boundary.

## 10. Configuration и time

### CON-CONF-001 — Account/name validation

ОБЯЗАН: общий validator account проверяет непустую строку и отсутствие Unicode whitespace,
без TrimSpace/числовой конверсии/case fold. YAML account_id обязателен на верхнем уровне и имеет
строковый scalar type; число без кавычек не получает неявную нормализацию. Name непустое,
без внешнего whitespace, ≤255 символов (не bytes); display `account:name` не сохраняется/не разбирается.
Loader/service/store применяют один контракт; DB минимум NOT NULL/nonempty. Nil config запрещён.
Account TEXT не получает придуманного business max; реальные ограничения длины ключей/индексов
PostgreSQL проверяются schema tests, ошибка хранения не маскируется усечением значения.
Все десять текущих YAML получают строковое `account_id: "1993176"`, names сохраняются.
Причина: REQ-CONF-001, REQ-CONF-002, REQ-CONF-003, REQ-CONF-005. Связи: AC-CONF-001, AC-CONF-002, AC-CONF-003,
AC-CONF-004, AC-CONF-005, AC-CONF-006.

### CON-CONF-002 — Загрузка полного набора

ОБЯЗАН: loader проверяет доступность исходного каталога и ошибки обхода отдельно от no matches glob;
читает каждый файл в snapshot с проверкой ошибки/изменения за время чтения. Для поддержанного
flat glob определён один base directory; недопустимый pattern/source — error, не пустой список.
Проверяет YAML структуру/достоверный account прежде отбора; если account определить нельзя, блокирует
bootstrap. Полная strategy validation применяется ко всему выбранному набору, чужой достоверный
конфиг не регистрируется. StrategyType проверяется по тому же supported set, что factory;
FuturesSimpleConfig.Validate вызывается без создания стратегии и внешних клиентов. Supported type
constant/чистая проверка размещаются в trading_robot/robot_config.go, а supervisor strategy factory
использует их; импорт supervisor из trading_robot запрещён как обратная зависимость.

ОБЯЗАН: дубли пары сравнивать по нормализованным typed effective fields, включая exchange default,
а не YAML bytes/map order; идентичные сворачиваются, противоречащие возвращают ошибку всего набора.
Не вводить файловый watcher/manifest/versioned package atomicity. После validation применяется
snapshot in memory, не повторное чтение. Причина: ADR-003. Связи: REQ-FUNC-001, REQ-FUNC-002, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005,
AC-HAPPY-002, AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-ERR-002, AC-ERR-003.

Time: NO-DELTA — supervisor/position/order-management skills; интервалы, timezone, окна, clock/retry
источники сохраняются. Новых таймеров и числовых budgets t-63 не вводит.

**Уточнение correction revision 6.**

ОБЯЗАН: RobotConfigSource предоставляет Stat, ReadDir, ReadFile. OS adapter делегирует ReadDir в
os.ReadDir; loader применяет существующую flat-glob validation, filepath.Match к именам и сортировку.
Ошибка ReadDir после успешного Stat доходит до main до регистрации/producer/runner. Успешный пустой
каталог либо отсутствие matches остаются отдельным допустимым результатом. Recursive glob не добавляется.

ОБЯЗАН: RobotConfigSet содержит immutable diagnostics по CON-OBS-002, source не перечитывается.
Связи: FIX-010/FIX-011, AC-ERR-001, AC-OBS-004.

## 11. Observability

### CON-OBS-001 — DB collectors

ОБЯЗАН: Metrics.Collect использует scoped RobotStore snapshot/count, scoped RunStore.CountByStatus
и PositionStore.CountByStatus. Все SQL predicates применяются до чтения в runtime. Результаты сбора
сначала собираются во временные значения, затем успешный сбор обновляет gauges/reset исчезнувших
series; ошибка не публикует fabricated zero. Existing db_up=0/collect_errors++ при failure,
следующий успешный сбор db_up=1, успешный пустой account публикует 0. Existing account-label контракт,
имена/типы и lifecycle owner сохраняются. Supervisor/run/position metrics writers и cleanup остаются
привязаны к тому же account. Dashboard/alert expressions не меняются, если имена/labels неизменны;
их соответствие проверяется, новая dashboard не вводится. Причина: REQ-OBS-001, REQ-OBS-002, REQ-OBS-004.
Связи: AC-OBS-001, AC-OBS-002, AC-OBS-003, AC-OBS-005.

### CON-OBS-002 — Диагностика

ОБЯЗАН: bootstrap/supervisor/book/store boundaries логируют различимые skip/empty/validation/source/
scope/conflict outcomes. Account, name, UUID — отдельные поля, если известны. Supervisor mismatch —
structured error, не success-start. IDs допустимы в диагностике, но не в новых metric labels;
не логировать credentials, полный config/payload или секретные значения в error wrapping.
Shared logger не мутируется per-robot fields: использовать child logger. Новые health flags и counters
не обязательны. Причина: REQ-OBS-003, REQ-SEC-002. Связи: AC-OBS-004, AC-SEC-007.

**Уточнение correction revision 6.**

ОБЯЗАН: RobotConfigSet хранит private immutable diagnostics вместе с configs, getters возвращают копии.
Запись содержит reason (foreign_account/identical_duplicate/empty_selected), source path и только известные
account/local name; неизвестный UUID не синтезируется. applyRobotConfigs публикует записи один раз
на применение до раннего возврата для empty; ошибку загрузки публикует bootstrap. Повторное чтение
source запрещено. Config/payload/секреты в лог не попадают, metric labels не расширяются.
Тест OS adapter передаёт ошибку через внедрённую функцию ReadDir с production default os.ReadDir;
отдельный test с temp directory проверяет реальные matching/sorting/empty semantics.

Связи: FIX-010/FIX-011, AC-OBS-004, AC-SEC-007; loader seam — CON-CONF-002.

## 12. Compatibility, rollout и rollback

### CON-COMP-001 — Maintenance contract

ОБЯЗАН: runbook D1 предписывает stop всех старых writers и autorestart, проверяемый backup/recovery,
новые migrations, after-check, YAML, новый binary и только затем запуск. Нет rolling old/new writers.
Ошибка migration/check не разрешает новый runtime. T-63 принимается целиком для общей БД нескольких
account только после отдельного D3 gate; один добавленный account column не даёт этого допуска.

ОБЯЗАН: Down по умолчанию отказывает до изменения данных; совместимый возврат возможен только после
явной проверки preconditions и без утраты account/history. После новых межсчётных коллизий старый
binary не запускается; применяется forward-fix. Restore snapshot допустим в исходном maintenance окне,
не как способ стереть новые broker facts. Schema contract проверяется на legacy fixture и новом binary
offline. Причина: ADR-007. Связи: REQ-COMP-001, REQ-COMP-002, AC-COMP-001, AC-COMP-002, AC-COMP-003.

## 13. Security, trust boundaries и account isolation

### CON-SEC-001 — Payload/request identity

ОБЯЗАН: real_order_streaming/real_trade_streaming и DI broker readers сопоставляют предусмотренное
payload поле AccountId с неизменным scope подписки/запроса до DTO conversion. Пустое обязательное поле
или чужое значение — refusal, присвоение expected account это не исправляет. BrokerOrder сохраняет
проверенный AccountID. Для форм протокола без account допускается scope конкретного проверенного
request/subscription; форма и причина задокументированы в адаптере и contract test. Recovery request
account совпадает с book и исходной позицией; чужой успешный ответ не снимает gate.
Причина: REQ-REC-001, REQ-SEC-001. Связи: AC-SEC-001, AC-SEC-002, AC-REC-003.

### CON-SEC-002 — Команда перед RPC

ОБЯЗАН: AccountID проходит через draft FinamPosition, SizeRequest, ExecutionRequest, Executor и
account-bound placer. Закрытие берёт account сохранённой позиции. Executor через узкий reader
проверяет robot/position/run persisted identity даже при прямом Place/PlaceRetry; полагаться лишь
на facade или входной DTO нельзя. Request/process/robot/position account совпадают, иначе нет RPC.
PlaceOrderWithComment принимает expected account и сравнивает со scope placer до network call;
старый независимый PlaceOrder без comment не меняет сигнатуру и использует собственный bound account.
GetOrders отвергает запрос другого account, adapters проверяют response отдельно.
Scope check предшествует dedup success-path, чтобы reused RequestID не скрывал неверный account.
Account не берётся из env внутри домена. Новая auth/fencing policy не вводится.

**Уточнение correction revision 10, FIX-019.**

Account-bound placer остаётся единственным владельцем process account. Public OrderPlacer и узкий
executor.orderPlacer ОБЯЗАНЫ включать `ValidateAccount(expectedAccount string) error`. Метод чистый:
проверяет корректность account и равенство неизменному bound account, возвращает существующие typed
ErrInvalidScope/ErrOwnerMismatch; не выполняет DB/RPC, не меняет state/dedup/metrics. Optional type
assertion/fallback, global account и второй независимый process account в Executor запрещены.

Place и PlaceRetry вызывают ValidateAccount до ValidatePositionScope/CheckLegacyPosition, до
executor.mu/seen и до execution metrics. Затем прежние persisted parent/legacy guards, и только для
Place — атомарная запись RequestID перед RPC. Отказ возвращается typed error; RequestID не занят,
исправленный допустимый запрос того же ID выполняется один раз. Отказ не превращается в broker rejection.
PlaceOrderWithComment самостоятельно вызывает тот же pure guard до buildOrder/RPC, сохраняя защиту
прямых callers. Legacy PlaceOrder без comment и GetOrders signatures/behavior этим FIX не меняются.

Обязательный interface и все implementers/narrow interfaces/mocks/tests из §17 меняются атомарно.
Тестовые placers имеют явно заданный account и реально проверяют его; no-op validator и неявный wildcard
не заменяют contract. Offline recordingOrderPlacer сохраняет прежний standalone PlaceOrder сценарий;
его добавленный метод проверяет отдельное явно заданное поле account; при незаданном bound account отказывает (ErrInvalidScope), не использует wildcard/default/env. Прежний standalone PlaceOrder этого поля не требует и не вызывает ValidateAccount.

Нет удаления seen по произвольному failed Place, автоматического повторного размещения или новой
попытки после post-RPC persistence/cancel. Успешные и неопределённые RPC сохраняют прежний dedup и
CON-ERR-002; retry/recovery policy вне этого исправления. Scope refusal через facade остаётся локальным
по CON-ERR-003: без apply/failure-transition/PlaceRetry/fatal, pending завершается прежним способом.

Причина: REQ-INV-004, REQ-FUNC-009, REQ-SEC-002. Связи: AC-HAPPY-003, AC-SEC-003, AC-SEC-005.

## 14. Performance, backpressure и resources

### CON-PERF-001 — Изоляция hot path

ОБЯЗАН: runtime читает только выбранный account; indexes соответствуют pair lookup, account registry,
run robot join, (account,robot,status) positions и (account,position) orders/trades. Broker ID indexes
определены CON-DATA-010; прежние global/source-ID conflict targets в runtime запрещены. Для run joins сохраняется robot_id index; в проверках удаления
используются существующие indexes ссылок либо точечно добавляются недостающие в новой migration.
Отвергнутый event не создаёт segment, cache, subscription или goroutine; durable evidence хранится
в БД, не в неограниченной карте. Temporary bootstrap snapshot освобождается после применения;
новые ephemeral structures живут в process/robot owner и очищаются на stop. Независимые robots/accounts
не получают общей торговой очереди или account-wide lock. Existing queues/retry bounds не расширяются.
Причина: REQ-NFR-001. Связи: AC-NFR-001, AC-NFR-002, AC-SEC-006.

## 15. Test architecture

### CON-TEST-001 — Среда и schema evidence

ОБЯЗАН: integration helpers получают DSN только через internal/testdb.URL(t), разрешая лишь *_test;
не запускать cmd/trading_robot или live endpoints. Migration tests поднимают legacy schema в изолированном
test namespace, создают настоящие orphan/NULL fixtures до migration, проверяют фактические FK/UNIQUE/
CHECK/immutability/delete guards и повтор goose. New-schema fixtures создают полный parent graph.
При запрещающем delete cleanup тестов удаляет facts в обратном dependency порядке в тестовой БД,
не ослабляет production constraints. E2e two-account использует реальные stores + fake broker,
две независимые process assemblies и одинаковые names/IDs. AC-DATA-015 использует принятый DEC-008:
fake broker проверяет реализацию, источником контракта остаётся подтверждение пользователя. Причина: testing/memory, REQ-COMP-004.
Связи: AC-DATA-001, AC-DATA-015, AC-DATA-016, AC-DATA-017, AC-COMP-005.

### CON-TEST-002 — Seams и наблюдаемые эффекты

ОБЯЗАН: bootstrap выделяет loader/apply/start/cleanup boundaries с injected source и fake starters;
тест main проверяет nonzero без os.Exit тестового процесса. Snapshot mutation и регистрацию
с failure задают barriers. Supervisor fake registry различает empty и error, acquire spy считает
cleanup/runner calls. Executor fake placer/identity reader фиксирует отсутствие open/close RPC.
Book tests используют реальные typed outcomes, а не bool-заглушки, скрывающие conflict.

ОБЯЗАН: для pair upsert/delete/acquire/alias/trade races использовать отдельные DB connections и
barriers; oracle читает commit/rollback результат независимым reader. Crash/restart создаёт новую
книгу/сервисы без старых maps. SQL NULL проверяется как NULL. Existing clocks/контексты управляют
retry/cancel; sleep/race-run не единственное доказательство. Mocks/fakes/fixtures всех изменённых
interfaces синхронизируются; unaffected financial/strategy behavior проверяется существующими regressions.
ОБЯЗАН дополнить существующие seams по AC-DATA-015/AC-REC-007, AC-REC-002: E-only success проходит
executor→result→position ref→restart без O; fake success с одним raw OrderID без подтверждённого
OrderRef не обходит scope; KnownOrder без payload не синтезирует финансовые поля. Migration fixture
с E/E, истинной O=E, cross-kind collision, несколькими совместимыми source rows и orphan сохраняет
оригинальные UUID/refs. DB concurrency проверяет ранний pair vs late materialization, одинаковый E
при разных O, false materialization success, external transaction rollback и независимые accounts.
DB-ожидание задаётся барьером/lock timeout как страховкой, не случайным sleep.
Точный набор assertions задают AC; новые AC на этапе 02 не вводятся.

Для typed transition migration все успешные прямые переходы опираются на persisted scoped `OrderRef`:
новые callers передают его явно; прежние source-compatible callers проходят только через описанный
guarded adapter. Тесты отдельно доказывают, что adapter не материализует identity и не обходит typed
owner/ref guards. В `robot_infra_store_test.go` создаются валидные order fixtures, а owner mismatch
остаётся negative control.
Writer arbitration проверяется детерминированным двухconnection barrier для обоих порядков конкурентных
writers с пересекающимися aliases: ожидающий writer после commit/rollback читает финальный candidate set
под locks; независимый reader проверяет конечный result. Exact orphan replay и rollback внешнего `WithTx`
сохраняются. Retry count для устранённой ветки changed-candidate не является assertion.
Причина: REQ-CONC-001, REQ-CONC-002, REQ-CONC-003, REQ-CONC-004, REQ-CONC-005, REQ-CONC-006, REQ-ERR-005. Связи: AC-CONC-001, AC-CONC-008, AC-ERR-012.

**Уточнение correction revision 6.**

Wait primitive retry inject-ится на consumer boundary в position с production timer/context default;
тест управляет барьером и считает попытки. Бюджеты/времена retry и RPC policy не меняются. DB concurrency
проверяется реальными locks; fake repository не считается доказательством SQL atomicity. Fixtures
проверяют конечные записи/aliases/refs/audit/gates/callbacks, включая отсутствие побочных effects.
Все 97 AC сохраняют собственные oracles §3.4/3.5; один тест может доказывать несколько AC.

Матрица evidence/oracles: fixes-and-updates.md §3.4/3.5 (97 активных AC, исходные verdicts FVER r2).
Ссылка §3.4/3.5 в этом уточнении относится к correction journal. Общая assembly — CON-LIFE-001,
OS enumeration boundary — CON-OBS-002/CON-CONF-002. Связи: FIX-001/FIX-010, AC-COMP-005, AC-CONC-008.

### CON-TEST-003 — Доказательство принятого ограничения legacy

ОБЯЗАН: migration fixture воспроизводит pre-exec_id writer H1/H2, SQL NULL и empty; ни один результат
не получает typed raw key. AC-REC-007 отдельно использует доказанный source_exec_id=E.
AC-ERR-014/AC-CONC-010 используют реальные stores/отдельные connections: known candidate и zero candidate,
O-only/E-only/O+E, одинаковый raw разных типов, другой account, отсутствие новых aliases/фактов после отказа.
Проверять DB guard запрета runtime INSERT/change unknown marker; malformed user DTO не создаёт legacy privilege.

ОБЯЗАН: component seams проверяют реальные caller outcomes: recovery A отказал, B прошёл, aggregate A
не переписан; open/close spies ноль после snapshot/prereplay/markAllReconciled/restart.
Direct executor проверяется отдельно, post-RPC Critical regression сохраняется. Store error не подменяется
legacy refusal. Негативный setup имеет валидную контрольную операцию без unknown. Новые live RPC не нужны.
Файлы: существующие order identity/migration/account isolation tests, position/account_identity_test.go,
book_recovery/closing tests и executor_test.go из §17; новые пути не требуются.
Связи: REQ-REC-008, REQ-ERR-006; AC-EDGE-009, AC-REC-007/008, AC-ERR-014/015, AC-CONC-010.

**Уточнение correction revision 6.**

ОБЯЗАН: refusal проверяется до реального facade/worker callback boundary, включая close retry,
LoadHeld/Restore и trade recovery counters по CON-ERR-003. Прямая проверка store error недостаточна;
post-RPC Critical и допустимая позиция другого robot/account служат positive controls.
Связи: FIX-004, AC-ERR-014, AC-ERR-015, AC-REC-008.

## 16. Документация и эксплуатация

### CON-DOC-001 — Контракты и runbook

ОБЯЗАН: docs/robot и config/robot/README описывают обязательный account, pair identity, scoped APIs,
count всех статусов, bootstrap failure, D1/D3/D4, невозможность lossless/recovery гарантий сверх t-63.
Отдельный `docs/robot/account-identity-rollout.md` содержит preflight/after-check/rollback/runbook;
`docs/robot/broker-id-contract.md` хранит проверяемое evidence ASM-001 и пределы выбранной схемы
с указанием DEC-008 и пределов источника, а не выдуманную гарантию публичной документации. Указать связь t-61: authoritative bootstrap/apply
старого счёта может остановить missing config после реализации t-61; это не watcher и не эффект регистрации B.
До t-61 оператор выполняет stop/check/start, учитывая restart и открытые обязательства A.
Runtime docs не обещают persist-before-RPC или перенос истории по config change.
ОБЯЗАН: account-identity-rollout.md включает DEC-009/RISK-008, scoped preflight списка unknown source UUID
и связанных позиций до старта, проверку сохранности raw/refs, ожидаемый отказ recovery/open/close,
отдельный контроль оператором внешнего обязательства. Нельзя рекомендовать guessed mapping, удаление
истории, force-ready или повтор Place. Repair API/источник доказательств не входит в t-63.
Связи дополнительно: REQ-DOC-004, AC-DOC-004; source list не требует чтения реальной БД на этапе спецификации.
Причина: REQ-DOC-001, REQ-DOC-002, REQ-DOC-003. Связи: AC-DOC-001, AC-DOC-002, AC-DOC-003.

## 17. Change surface

Revision 10 задаёт correction surface: **54 существующих файла с действием modify, 1 generate и 88 read-only**
(143 пути всего; r8/r9: 50 modify и 93 read-only). Пять прежних read-only paths переведены в write surface FIX-019; новых paths нет. История completed tasks/approved checkpoints не переписывается. Исходные create paths
уже существуют; follow-up не создаёт их заново. Перенос строки robot_infra_store_test.go ниже
синхронизирует группировку с ранее одобренным FIX-012; разрешения paths не меняются.
Новая task требует точного artifact и validation по будущему утверждённому плану.

| Путь | Действие | Ответственность изменения | Связи / consumers / tests |
|---|---|---|---|
| `cmd/trading_robot/main.go` | изменить | Общий injectable bootstrap, explicit account, error/cleanup boundaries | CON-LIFE-001, CON-ARCH-001; FIX 001/010/011; run и main_test.go |
| `cmd/trading_robot/main_test.go` | изменить | Loader/build/start failure → ноль следующих effects, cleanup и возврат ошибки | CON-LIFE-001, CON-TEST-002; FIX 001/010/011; production bootstrap |
| `docs/robot/account-identity-rollout.md` | изменить | D1/D3 conservation, guards и применение исправленных невыпущенных SQL после окончательного выполнения задачи | CON-DOC-001, CON-COMP-001, CON-DATA-006, CON-DATA-013, CON-ERR-003; FIX 001–011; соответствующий production contract; AC-DOC matrix |
| `docs/robot/architecture.md` | изменить | Общий DI builder и границы подмены внешних dependencies | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
| `docs/robot/executor.md` | изменить | Pre-RPC refusal против post-RPC Critical, без повторного Place; FIX-019: Порядок process→parents→legacy→dedup→RPC, local typed refusal, без освобождения ключа после неопределённого RPC. | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `docs/robot/position-book.md` | изменить | Canonical reads/early facts/attribution и position-specific gates | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
| `docs/robot/position-facade.md` | изменить | Refusal в close/recovery до worker escalation | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
| `docs/robot/store.md` | изменить | Writer lock order, typed refs, KnownOrder и source replay | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
| `internal/di/account_identity_integration_test.go` | изменить | Две реальные сборки A/B, stop isolation, scoped DB и metrics; FIX-019: assemblyPlacer/task65OrderPlacer: явный bound account, валидирующий pure method; сохранить независимые process и post-RPC/cancel oracles. | CON-TEST-001, AC-COMP-005; FIX 001/004; общий builder; internal/testdb.URL; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/di/container.go` | изменить | Bundle accessors для внешних dependencies без trading env в offline container | CON-ARCH-001, CON-LIFE-001; FIX 001; factory.go, robot_process.go |
| `internal/di/factory.go` | изменить | Production adapters общего dependency bundle | CON-ARCH-001, CON-LIFE-001; FIX 001; container.go, robot_process.go |
| `internal/di/robot_process.go` | изменить | Общий builder, cfg.AccountID, callbacks, diagnostics до empty return | CON-ARCH-001, CON-LIFE-001; FIX 001/010/011; main.go; оба di tests |
| `internal/di/robot_process_test.go` | изменить | Lifecycle failure stages, настоящие callbacks, snapshot diagnostics; FIX-019: t63OrderPlacer реализует обязательный bound guard; fixture process account задан явно. | CON-LIFE-001, CON-SEC-001, CON-TEST-002; FIX 001/010/011; robot_process.go; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/store/account_identity_integration_test.go` | изменить | Parent/delete/writer races, scoped positive controls | CON-TEST-001, CON-TEST-002; FIX 001/005/009; store APIs, реальные transaction barriers |
| `internal/store/account_identity_migration_test.go` | изменить | Historical fixtures, owner/group conflicts, conservation и rollback | CON-TEST-001, CON-TEST-002; FIX 001/006/007/008; исправленные D1/D3; clean historical schema → Up/guards/conservation |
| `internal/store/account_scope.go` | изменить | Общая transaction preparation и parent owner checks | CON-DATA-003, CON-CONC-001; FIX 005/009; order/evidence/trade/position writers; integration tests |
| `internal/store/finam_trade.go` | изменить | Typed outcomes, replay before missing parents, единый lock order | CON-DATA-001, CON-DATA-002, CON-DATA-008; FIX 005/006; position trade apply/recovery; identity tests |
| `internal/store/order_identity_store.go` | изменить | KnownOrder metadata, lookup/evidence, legacy refs/source history и replay | CON-DATA-006, CON-DATA-007, CON-CONC-002, CON-DATA-013, CON-ERR-003; FIX 002/003/004/005/006/009; order/trade stores, book, executor; identity tests |
| `internal/store/order_identity_store_test.go` | изменить | Alias/metadata/ref/replay matrix, реальные lock races | CON-TEST-001, CON-TEST-002; FIX 001/002/003/005/006/008/009; order/evidence/trade/position APIs |
| `internal/store/order_store.go` | изменить | Materialization, scoped source readers, atomic links, writer preparation | CON-ARCH-001, CON-CONC-001, CON-DATA-005, CON-DATA-009; FIX 003/005/006/009; executor и bound localOrders; store tests |
| `internal/store/position_store.go` | изменить | Typed transitions и source-compatible adapters, разрешающие persisted OrderRef; owner checks до no-op, refs/audit/RevertClosing | CON-ARCH-001/002, CON-CONC-001, CON-DATA-005/009; FIX 003/009/014; bound positionStore/book; opening/closing tests |
| `internal/store/position_store_closing_test.go` | изменить | Typed close/revert refs и adapter controls: valid O, unresolved/E-only/foreign refusal, refs/audit preservation | CON-TEST-001/002; FIX 003/009/014; position_store.go |
| `internal/store/position_store_opening_test.go` | изменить | Typed opening refs/audit, nil pre-RPC lifecycle control, guarded adapter owner-negative и idempotency | CON-TEST-001/002; FIX 003/009/014; position_store.go |
| `internal/store/robot_infra_store_test.go` | изменить | Typed `OrderRef` fixtures для open/close/replay transitions; сохранить price/PnL/audit и owner-boundary oracles | CON-ARCH-002, CON-TEST-001, CON-TEST-002; FIX-012 |
| `internal/trading_robot/bench/tradepath_bench_test.go` | изменить | Обязательные typed методы benchmark fakes; сценарий прежний; FIX-019: executorOrderPlacer, stubPlacer/sleepPlacer согласованы с pure guard; задержка только RPC, benchmark scenario прежний. | CON-TEST-002; FIX 001/003; shared.go, trade path compile; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/executor/executor.go` | изменить | Typed pre-RPC refusal и canonical validation, post-RPC Critical сохранён; FIX-019: Обязательный pure ValidateAccount перед parent/legacy guards и seen в Place/PlaceRetry; typed refusal до metrics/RPC. | CON-SEC-002, CON-ERR-002, CON-DATA-013, CON-ERR-003; FIX 004; facade, executor_test.go; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/executor/executor_test.go` | изменить | Прямой Place/PlaceRetry: refs/legacy guards до RPC, no retry after RPC; FIX-019: Bound recording placer и matrix request/process/robot/position × open/close × Place/PlaceRetry; rejected RequestID reusable, valid duplicate single RPC, post-RPC/infrastructure controls. | CON-SEC-002, CON-TEST-002; FIX 001/004; executor.go и recording placer; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/position/account_identity_test.go` | изменить | Матрица live/recovery/refusal/early facts, effects и scoped gates; FIX-019: t63R11EOnlyPlacer с явным bound account, сохранить typed placement и весь partial attribution ledger. | CON-SEC-001, CON-DATA-007, CON-TEST-002; FIX 001/002/003/004/006; book/facade/adapters; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/position/book.go` | изменить | Canonical execution results/financial inputs, position-specific completeness gate | CON-ARCH-001, CON-OWN-001, CON-SEC-002, CON-DATA-013, CON-ERR-003; FIX 003/004; facade; account_identity/book tests |
| `internal/trading_robot/position/book_closing_test.go` | изменить | Canonical close/revert refs и обновлённые interface fixtures | CON-TEST-001, CON-TEST-002; FIX 001/003; book/shared.go |
| `internal/trading_robot/position/book_reconciled_test.go` | изменить | Ни all-reconciled, ни symbol recovery не открывают refused position | CON-TEST-001, CON-TEST-002; FIX 001/004; book/order/recovery |
| `internal/trading_robot/position/book_recovery.go` | изменить | Canonical merge и early evidence, error propagation, guarded readiness | CON-DATA-007, CON-DATA-008, CON-ERR-001, CON-SEC-001, CON-DATA-013, CON-ERR-003; FIX 003/004; facade/runner; recovery и account_identity tests |
| `internal/trading_robot/position/db_integration_test.go` | изменить | Адаптация real store binding к обязательным typed APIs; FIX-019: dbPlacer и e2ePlacer callsites задают bound account; сохранить реальные persisted fixtures. | CON-TEST-001, CON-TEST-002; FIX 001/003; book/shared.go; testdb; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/position/facade.go` | изменить | Refusal до close retry/AsyncBus escalation, LoadHeld/Restore classification | CON-ARCH-001, CON-OWN-001, CON-SEC-002; FIX 004; runner/worker; facade/account_identity tests |
| `internal/trading_robot/position/facade_test.go` | изменить | Refusal не PlaceRetry/fatal; post-RPC critical control; FIX-019: Process-account typed refusal до PlaceRetry/failure transition/fatal; positive control и post-RPC Critical без изменений. | CON-TEST-001, CON-TEST-002; FIX 001/004; реальная worker/facade граница; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/position/helpers_test.go` | изменить | Общие fakes обязательных typed interfaces без silent bypass | CON-TEST-001, CON-TEST-002; FIX 001/003; все position tests |
| `internal/trading_robot/position/order_apply.go` | изменить | Совместная attribution до segment; canonical refs; per-position reconcile | CON-DATA-007, CON-DATA-008, CON-ERR-001, CON-SEC-001, CON-DATA-013, CON-ERR-003; FIX 002/003/004; live handler и recovery; order_apply tests |
| `internal/trading_robot/position/order_apply_test.go` | изменить | Comment/local conflict, read errors, order canonical/gate effects | CON-TEST-001, CON-TEST-002; FIX 001/002/003/004; order_apply.go; helpers |
| `internal/trading_robot/position/shared.go` | изменить | Narrow typed interfaces plus explicitly guarded source-compatible adapters; nullable local read-model | CON-ARCH-001/002, CON-OWN-001, CON-SEC-002; FIX 002/003/004/014; book/order/trade/recovery и ручные fakes |
| `internal/trading_robot/position/trade_apply.go` | изменить | Attribution/persist до segment, typed refusal/retry, canonical recalc | CON-DATA-007, CON-DATA-008, CON-ERR-001, CON-SEC-001, CON-DATA-013, CON-ERR-003; FIX 002/003/004; trade handler/recovery; trade и identity tests |
| `internal/trading_robot/position/trade_apply_db_test.go` | изменить | Canonical financial effects и refusal на persisted legacy | CON-TEST-001, CON-TEST-002; FIX 001/003/004; trade_apply/store; testdb |
| `internal/trading_robot/position/trade_apply_e2e_test.go` | изменить | Live/recovery одна identity и один финансовый эффект; FIX-019: e2ePlacer имеет pure guard и явный bound account, прежние financial assertions. | CON-TEST-001, CON-TEST-002; FIX 001/002/003/004; handlers/book/store; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/position/trade_apply_test.go` | изменить | Trade attribution, exact replay, retry/fatal classification | CON-TEST-001, CON-TEST-002; FIX 001/002/003/004; trade_apply.go; ручной store |
| `internal/trading_robot/position/trade_recovery.go` | изменить | Typed per-position refusal без applied/fatal, продолжение других позиций | CON-DATA-007, CON-DATA-008, CON-ERR-001, CON-SEC-001; FIX 003/004; DI recovery; trade_recovery tests |
| `internal/trading_robot/position/trade_recovery_db_test.go` | изменить | Recovery guards/refs и сохранённые financial facts | CON-TEST-001, CON-TEST-002; FIX 001/003/004; trade_recovery/store; testdb |
| `internal/trading_robot/position/trade_recovery_test.go` | изменить | Per-position outcomes и корректный replay counter | CON-TEST-001, CON-TEST-002; FIX 001/003/004; trade_recovery.go |
| `internal/trading_robot/robot_config_set.go` | изменить | ReadDir boundary, immutable diagnostic DTO/snapshot | CON-CONF-002, CON-TEST-002; FIX 010/011; di apply; loader/main tests |
| `internal/trading_robot/robot_config_set_test.go` | изменить | OS enumeration failure, matching и копии diagnostics | CON-CONF-002, CON-TEST-002; FIX 001/010/011; OS adapter и loader |
| `migrations/20261001000001_t63_account_identity.sql` | изменить | Проверка same-account существующих order/trade position/run owners | CON-DATA-001, CON-DATA-002, CON-DATA-004, CON-DATA-005; FIX 007; migration tests/runbook; невыпущенная D1 |
| `migrations/20261001000002_t63_broker_identity.sql` | изменить | Group evidence, source eligibility, нормативный source marker/guards | CON-DATA-006, CON-DATA-007, CON-DATA-008; FIX 008/006; migration tests/store readers; невыпущенная D3 |

| `internal/trading_robot/order_management/order_placer.go` | изменить | Expected account на PlaceOrderWithComment, bound account check; FIX-019: ValidateAccount в public OrderPlacer и concrete orderPlacer; общий pure guard с прямым PlaceOrderWithComment. | CON-SEC-002; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/order_management/order_placer_test.go` | изменить | Bound scope contract без live RPC; FIX-019: Реальный bound guard без transport: own/foreign/empty account, отсутствие I/O и согласованность прямого PlaceOrderWithComment. | CON-SEC-002, CON-TEST-002; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `internal/trading_robot/order_management/mock/order_placer_mock.go` | сгенерировать | Generated expected-account метод; FIX-019: Регенерация MockOrderPlacer из объявленного source interface, новый ValidateAccount и recorder. | CON-SEC-002; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` | изменить | RecordingOrderPlacer: сигнатура совместно с интерфейсом; FIX-019: recordingOrderPlacer дополняется pure ValidateAccount для совместимости широкого OrderPlacer; исходный offline PlaceOrder сценарий не меняется. | CON-SEC-002; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
| `docs/robot/order-management.md` | изменить | Синхронизация identity/scoping/lifecycle без соседнего scope; FIX-019: Pure bound-account contract и повторная проверка прямого PlaceOrderWithComment; independent PlaceOrder прежний. | CON-DOC-001; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |

### Остальной baseline: regression без изменения

ОБЯЗАН: сохранить следующие файлы за пределами correction write surface. Их исходная ответственность
сохранена для regression проверки; запись требует нового impact/approval, а не расширения task молча.
Прежний inventory r5 сохранён в истории документа и baseline журнала corrections.

| Путь | Действие | Ответственность baseline | Связи |
|---|---|---|---|
| `internal/types/account_identity.go` | проверить без изменения | Pure validators и identity errors | CON-ARCH-001, CON-ERR-001 |
| `internal/types/account_identity_test.go` | проверить без изменения | Pure validators и identity errors | CON-ARCH-001, CON-ERR-001 |
| `internal/types/order_ref.go` | проверить без изменения | Typed OrderRef с локальным UUID отдельно от broker O/E | CON-ARCH-002 |
| `internal/types/order_ref_test.go` | проверить без изменения | Неизвестный O, O=E и раздельные namespaces без подстановки | CON-ARCH-002, AC-DATA-015 |
| `internal/store/robot.go` | проверить без изменения | Account fields, scan/persistence contracts | CON-DATA-001, CON-DATA-002, CON-DATA-008 |
| `internal/store/finam_position.go` | проверить без изменения | Account, open/close identity refs и PositionEvent.order_identity_id | CON-DATA-002, CON-ARCH-002, CON-DATA-010 |
| `internal/store/finam_order.go` | проверить без изменения | Account fields, scan/persistence contracts | CON-DATA-001, CON-DATA-002, CON-DATA-008 |
| `internal/store/robot_store.go` | проверить без изменения | Scoped reads/writes, guarded transitions, history protection | CON-ARCH-001, CON-CONC-001, CON-DATA-005, CON-DATA-009 |
| `internal/store/robot_run_store.go` | проверить без изменения | Scoped reads/writes, guarded transitions, history protection | CON-ARCH-001, CON-CONC-001, CON-DATA-005, CON-DATA-009 |
| `internal/trading_robot/robot_config.go` | проверить без изменения | Account-aware service/config/run boundary | CON-ARCH-001, CON-CONF-001, CON-LIFE-002 |
| `internal/trading_robot/robot_service.go` | проверить без изменения | Account-aware service/config/run boundary | CON-ARCH-001, CON-CONF-001, CON-LIFE-002 |
| `internal/trading_robot/run_manager.go` | проверить без изменения | Account-aware service/config/run boundary | CON-ARCH-001, CON-CONF-001, CON-LIFE-002 |
| `internal/trading_robot/robot_config_test.go` | проверить без изменения | Snapshot loader/pure validation, injected source и contract tests | CON-CONF-002, CON-TEST-002 |
| `internal/trading_robot/supervisor/supervisor.go` | проверить без изменения | Scope registry/stale intent/acquire/runner и wiring | CON-LIFE-002, CON-CONC-001 |
| `internal/trading_robot/supervisor/supervisor_wiring.go` | проверить без изменения | Scope registry/stale intent/acquire/runner и wiring | CON-LIFE-002, CON-CONC-001 |
| `internal/trading_robot/supervisor/runner.go` | проверить без изменения | Scope registry/stale intent/acquire/runner и wiring | CON-LIFE-002, CON-CONC-001 |
| `internal/trading_robot/supervisor/runner_wiring.go` | проверить без изменения | Scope registry/stale intent/acquire/runner и wiring | CON-LIFE-002, CON-CONC-001 |
| `internal/trading_robot/supervisor/strategy_factory.go` | проверить без изменения | Supported set совместно с pure validator, без import cycle | CON-CONF-002 |
| `internal/events/types.go` | проверить без изменения | AccountID и OrderRef в ExecutionResult без E→O fallback | CON-SEC-002, CON-ARCH-002 |
| `internal/trading_robot/risk_management/risk.go` | проверить без изменения | AccountID в SizeRequest без изменения формулы | CON-SEC-002 |
| `internal/trading_robot/order_stream/real_order_streaming.go` | проверить без изменения | Payload account validation до conversion | CON-SEC-001 |
| `internal/trading_robot/order_stream/real_trade_streaming.go` | проверить без изменения | Payload account validation до conversion | CON-SEC-001 |
| `internal/monitoring/metrics.go` | проверить без изменения | Scoped collection и publish успешного результата | CON-OBS-001 |
| `internal/store/robot_run_store_test.go` | проверить без изменения | Scoped APIs, parent fixtures/scan/cleanup, regression | CON-TEST-001, CON-TEST-002 |
| `internal/store/robot_store_update_last_error_test.go` | проверить без изменения | Scoped APIs, parent fixtures/scan/cleanup, regression | CON-TEST-001, CON-TEST-002 |
| `internal/store/trading_robot_stores_integration_test.go` | проверить без изменения | Scoped APIs, parent fixtures/scan/cleanup, regression | CON-TEST-001, CON-TEST-002 |
| `internal/store/position_store_scan_test.go` | проверить без изменения | Scoped APIs, parent fixtures/scan/cleanup, regression | CON-TEST-001, CON-TEST-002 |
| `internal/store/order_store_exec_id_test.go` | проверить без изменения | Scoped APIs, parent fixtures/scan/cleanup, regression | CON-TEST-001, CON-TEST-002 |
| `internal/store/order_store_filled_test.go` | проверить без изменения | Scoped APIs, parent fixtures/scan/cleanup, regression | CON-TEST-001, CON-TEST-002 |
| `internal/store/finam_trade_store_test.go` | проверить без изменения | Scoped APIs, parent fixtures/scan/cleanup, regression | CON-TEST-001, CON-TEST-002 |
| `internal/trading_robot/robot_service_test.go` | проверить без изменения | Сервисные fixtures, lifecycle и run scope | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/robot_lifecycle_test.go` | проверить без изменения | Сервисные fixtures, lifecycle и run scope | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/run_manager_integration_test.go` | проверить без изменения | Сервисные fixtures, lifecycle и run scope | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/supervisor/supervisor_test.go` | проверить без изменения | Scope fixtures, stale robot/acquire/runner refusal | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/supervisor/supervisor_lease_test.go` | проверить без изменения | Scope fixtures, stale robot/acquire/runner refusal | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/supervisor/runner_test.go` | проверить без изменения | Scope fixtures, stale robot/acquire/runner refusal | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/supervisor/strategy_factory_test.go` | проверить без изменения | Scope fixtures, stale robot/acquire/runner refusal | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/supervisor/health_test.go` | проверить без изменения | Scope fixtures, stale robot/acquire/runner refusal | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/supervisor/controlplane_metrics_test.go` | проверить без изменения | Scope fixtures, stale robot/acquire/runner refusal | CON-LIFE-002, CON-TEST-002 |
| `internal/trading_robot/position/book_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
| `internal/trading_robot/position/book_recovery_closing_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
| `internal/trading_robot/position/book_recovery_confirm_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
| `internal/trading_robot/position/book_recovery_fallback_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
| `internal/trading_robot/position/book_recovery_retry_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
| `internal/trading_robot/position/async_worker_integration_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
| `internal/trading_robot/position/signal_price_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
| `internal/trading_robot/order_stream/real_order_streaming_test.go` | проверить без изменения | Payload/request mismatch, допустимые формы протокола | CON-SEC-001, CON-TEST-002 |
| `internal/trading_robot/order_stream/real_trade_streaming_test.go` | проверить без изменения | Payload/request mismatch, допустимые формы протокола | CON-SEC-001, CON-TEST-002 |
| `internal/monitoring/metrics_test.go` | проверить без изменения | A/B counts, successful zero, failure/re-arm | CON-OBS-001, CON-TEST-001 |
| `config/robot/futures_universal_classic_630-870-871-605.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_600-930-931-690.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_615-930-931-750.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_605-810-811-630.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_660-870-871-690.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_615-1050-1051-605.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_615-930-931-660.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_630-1050-1051-605.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_705-870-871-690.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/futures_universal_classic_615-930-931-690.yaml` | проверить без изменения | Явная строка account_id=1993176, names сохранены | CON-CONF-001, AC-CONF-006 |
| `config/robot/README.md` | проверить без изменения | Обязательный account и config validation | CON-DOC-001 |
| `docs/robot/README.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
| `docs/robot/robot-service.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
| `docs/robot/run-manager.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
| `docs/robot/runner.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
| `docs/robot/lifecycle.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
| `docs/robot/event-bus.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
| `docs/robot/risk-management.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
| `docs/robot/observability.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
| `docs/robot/broker-id-contract.md` | проверить без изменения | D1/D4 runbook, t-61 и provenance DEC-008 без повторного внешнего gate | CON-DOC-001, CON-COMP-001, CON-DATA-006 |
| `deploy/observability/prometheus/alerts.yml` | проверить без изменения | Имена/labels неизменны; сверить queries | CON-OBS-001 |
| `deploy/observability/grafana/dashboards/robots-health.json` | проверить без изменения | Сверить запросы с production metrics | CON-OBS-001 |
| `deploy/observability/grafana/dashboards/robots-overview.json` | проверить без изменения | Сверить запросы с production metrics | CON-OBS-001 |
| `deploy/observability/grafana/dashboards/t-34-trade-stream-metrics.json` | проверить без изменения | Сверить запросы с production metrics | CON-OBS-001 |
| `deploy/grafana/dashboards/t-34-trade-stream-metrics.json` | проверить без изменения | Сверить дублированный dashboard contract | CON-OBS-001 |
| `internal/monitoring/supervisor_metrics.go` | проверить без изменения | Проверить account publishers/cleanup | CON-OBS-001 |
| `internal/monitoring/supervisor_metrics_test.go` | проверить без изменения | Проверить account publishers/cleanup | CON-OBS-001 |
| `internal/trading_system/strategies/filtered_trend_v1/strategy.go` | проверить без изменения | Независимый PlaceOrder не меняется, compile regression mock | CON-SEC-002, CON-SCOPE-001 |
| `internal/trading_system/strategies/filtered_trend_v1/strategy_test.go` | проверить без изменения | Независимый PlaceOrder не меняется, compile regression mock | CON-SEC-002, CON-SCOPE-001 |
| `cmd/trading_robot_deprecated/main.go` | проверить без изменения | Независимый bound PlaceOrder, без расширения legacy runtime | CON-SEC-002, CON-SCOPE-001 |
| `cmd/strategy_comparison_tests/filtered_trend_v1/main_test.go` | проверить без изменения | Compile regression recording placer, сценарий неизменен | CON-SEC-002 |
| `internal/finam/client/services.go` | проверить без изменения | Не менять transport/client interfaces | CON-SCOPE-001 |
| `internal/finam/client/mock/services_mock.go` | проверить без изменения | Не менять transport/client interfaces | CON-SCOPE-001 |
| `internal/events/async_bus.go` | проверить без изменения | DTO передаётся без новой очереди | CON-PERF-001 |
| `internal/trading_robot/risk_management/risk_test.go` | проверить без изменения | Нет новой size formula | CON-SCOPE-001 |
| `internal/testdb/guard.go` | проверить без изменения | Использовать существующий guard | CON-TEST-001 |
| `Makefile` | проверить без изменения | Нет новых dependencies/general generation workflow | CON-SCOPE-001 |
| `go.mod` | проверить без изменения | Нет новых dependencies/general generation workflow | CON-SCOPE-001 |
| `go.sum` | проверить без изменения | Нет новых dependencies/general generation workflow | CON-SCOPE-001 |

### Generated/mocks

FIX-019 добавляет pure ValidateAccount в OrderPlacer. Generated source:
`internal/trading_robot/order_management/order_placer.go`; единственный output:
`internal/trading_robot/order_management/mock/order_placer_mock.go`.
Разрешённая targeted команда после approval execution:
`mockgen -destination=internal/trading_robot/order_management/mock/order_placer_mock.go -package=mock -source=internal/trading_robot/order_management/order_placer.go`.
Использовать совместимый установленный mockgen из прежнего workflow; dependency/tool installation не включена.
Generated broker clients и ExecutionResult/PlaceOrder signatures не меняются. Manual fakes/narrow interfaces
адаптируются атомарно по inventory. Полный `make generate` и незаявленные generated outputs запрещены.

### Миграции и порядок выкладки

Изменяются две существующие невыпущенные t-63 migrations, не pre-t63 SQL. Пользователь подтвердил
отсутствие применения вне тестовых БД и отложил применение до окончательного выполнения задачи.
Точный D1/D3/transaction failure/Down contract — CON-DATA-004 и CON-DATA-013; maintenance — ADR-007.
Новый SQL path, repair migration или deploy в текущей сессии не требуется.

## 18. Явно запрещённые изменения

### CON-SCOPE-001 — Границы t-63

НЕ ДОЛЖЕН scope этой задачи включать:

| Изменение | Владелец / причина |
|---|---|
| Missing-config terminal transition, file watcher | t-61; t-63 даёт достоверный выбранный набор, не lifecycle semantics |
| Raw inbox/late attribution/комиссии/external trades | t-53; evidence известного order не означает raw lossless |
| Placement-unknown resolver/client attempts/full decimal repair | t-58; сохранение текущей точности обязательно |
| Reserve/account lock/admission transaction | t-59/t-36; t-63 не меняет риск-формулы |
| Net reconciliation/account freshness/evaluator | t-50/t-62 |
| Transport generation/reconnect/deadline | t-41/t-48 |
| Versioned package apply, desired state, общий config refactoring | t-56/t-57/t-64 |
| Position status arbitration/terminal cleanup | t-65; scope проверяется, гонка статусов не объявляется исправленной |
| Cross-account handover, history reassignment/deletion, provenance investigation | D4 и принятые исключения |
| Runtime multi-account, новая auth/readiness/коррекция финансовых facts | Не приняты требованиями |

ОБЯЗАН сохранить существующие retries, decimal storage и account-label contracts, меняя только
identity/scoping границы. Причина: REQ-COMP-003, REQ-COMP-004, REQ-DOC-003, AC-COMP-004, AC-DOC-003.

## 19. Трассировка REQ/AC → constraints

Одна строка на каждый REQ, список AC совпадает с входной матрицей revision 3.
«Описано» означает наличие архитектурного механизма, а не PASS реализации. ASM-001 закрыт;
DEC-009 задаёт отказ вместо недоказанного восстановления unknown legacy; BLOCKER-002 CLOSED. Все runtime проверки выполняются
через CON-TEST-001, CON-TEST-002, а независимая оценка согласованности документа — на этапе 03.

| Requirement | Acceptance criteria | Constraints / baseline | Статус |
|---|---|---|---|
| REQ-INV-001 | AC-HAPPY-002, AC-HAPPY-005, AC-EDGE-008, AC-REC-003, AC-OBS-001, AC-COMP-005, AC-SEC-004 | CON-ARCH-001, CON-LIFE-002, CON-SEC-001, CON-OBS-001 | Описано |
| REQ-INV-002 | AC-HAPPY-001, AC-STATE-005, AC-EDGE-006, AC-CONC-001, AC-CONC-002, AC-CONF-002 | CON-DATA-001, CON-CONF-001 | Описано |
| REQ-INV-003 | AC-HAPPY-003, AC-STATE-005, AC-DATA-016 | CON-DATA-001, CON-DATA-002 | Описано |
| REQ-INV-004 | AC-HAPPY-004, AC-DATA-006, AC-DATA-009, AC-ERR-006, AC-ERR-015, AC-SEC-001, AC-SEC-003, AC-SEC-005, AC-SEC-006 | CON-CONC-001, CON-SEC-001, CON-SEC-002, CON-DATA-003, CON-DATA-013, CON-ERR-003, CON-TEST-003 | Описано |
| REQ-INV-005 | AC-STATE-005, AC-DATA-010, AC-DATA-016, AC-CONC-009, AC-COMP-003 | CON-DATA-005, CON-COMP-001 | Описано |
| REQ-FUNC-001 | AC-HAPPY-002, AC-EDGE-002, AC-ERR-001 | CON-CONF-002 | Описано |
| REQ-FUNC-002 | AC-EDGE-001, AC-ERR-001 | CON-CONF-002, CON-LIFE-001 | Описано |
| REQ-FUNC-003 | AC-HAPPY-002, AC-ERR-002 | CON-CONF-002 | Описано |
| REQ-FUNC-004 | AC-HAPPY-002, AC-ERR-004, AC-ERR-013 | CON-CONF-002, CON-LIFE-001 | Описано |
| REQ-FUNC-005 | AC-HAPPY-002, AC-ERR-003 | CON-CONF-002 | Описано |
| REQ-FUNC-006 | AC-HAPPY-001, AC-STATE-001, AC-EDGE-008, AC-CONC-001 | CON-DATA-001, CON-ARCH-001 | Описано |
| REQ-FUNC-007 | AC-HAPPY-005, AC-STATE-004 | CON-DATA-009, CON-LIFE-002 | Описано |
| REQ-FUNC-008 | AC-STATE-004, AC-COMP-005, AC-SEC-003, AC-SEC-004 | CON-CONC-001, CON-LIFE-002 | Описано |
| REQ-FUNC-009 | AC-HAPPY-003, AC-SEC-005 | CON-SEC-002 | Описано |
| REQ-FUNC-010 | AC-HAPPY-005, AC-STATE-006, AC-DATA-011, AC-EDGE-003, AC-CONC-004 | CON-DATA-009 | Описано |
| REQ-FUNC-011 | AC-HAPPY-004, AC-SEC-006, AC-NFR-002 | CON-SEC-001, CON-OWN-001, CON-DATA-007, CON-PERF-001 | Описано |
| REQ-FUNC-012 | AC-HAPPY-004, AC-EDGE-005, AC-ERR-006, AC-ERR-008 | CON-DATA-007, CON-ERR-001 | Описано |
| REQ-STATE-001 | AC-STATE-001, AC-STATE-002, AC-CONC-003 | CON-DATA-001 | Описано |
| REQ-STATE-002 | AC-STATE-003, AC-STATE-004, AC-ERR-005 | CON-LIFE-002, CON-ERR-001 | Описано |
| REQ-STATE-003 | AC-STATE-006, AC-DATA-011, AC-CONC-004 | CON-DATA-009 | Описано |
| REQ-STATE-004 | AC-STATE-005, AC-DOC-002 | CON-DATA-001, CON-DOC-001 | Описано |
| REQ-STATE-005 | AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-DOC-002 | CON-CONF-002, CON-LIFE-002, CON-DOC-001 | Описано |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002, AC-CONC-003 | CON-DATA-001 | Описано |
| REQ-CONC-002 | AC-DATA-006, AC-DATA-009, AC-DATA-012, AC-CONC-009, AC-SEC-003 | CON-CONC-001, CON-DATA-005 | Описано |
| REQ-CONC-003 | AC-CONC-005, AC-CONC-006, AC-CONC-010 | CON-CONC-002, CON-DATA-007, CON-DATA-013, CON-ERR-003, CON-TEST-003 | Описано |
| REQ-CONC-004 | AC-CONC-005, AC-CONC-006, AC-CONC-010, AC-ERR-007 | CON-CONC-002, CON-ERR-001, CON-DATA-013, CON-ERR-003, CON-TEST-003 | Описано |
| REQ-CONC-005 | AC-CONC-004 | CON-DATA-009 | Описано |
| REQ-CONC-006 | AC-CONC-007, AC-CONC-008 | CON-DATA-008, CON-CONC-002 | Описано |
| REQ-DATA-001 | AC-HAPPY-001, AC-DATA-001, AC-DATA-016, AC-DATA-017, AC-CONF-004 | CON-DATA-001, CON-DATA-004 | Описано |
| REQ-DATA-002 | AC-HAPPY-003, AC-DATA-005, AC-DATA-008, AC-REC-003, AC-CONF-001 | CON-ARCH-001, CON-DATA-002, CON-DATA-003 | Описано |
| REQ-DATA-003 | AC-DATA-006, AC-DATA-007, AC-DATA-016 | CON-DATA-002 | Описано |
| REQ-DATA-004 | AC-DATA-007, AC-DATA-009, AC-REC-006 | CON-DATA-003, CON-CONC-001 | Описано |
| REQ-DATA-005 | AC-DATA-001, AC-DATA-002 | CON-DATA-004 | Описано |
| REQ-DATA-006 | AC-DATA-001, AC-DATA-002, AC-EDGE-009, AC-REC-004 | CON-DATA-004, CON-DATA-003, CON-DATA-013 | Описано |
| REQ-DATA-007 | AC-DATA-003, AC-COMP-002 | CON-DATA-004, CON-DATA-013 | Описано |
| REQ-DATA-008 | AC-DATA-004, AC-DATA-017 | CON-DATA-004, CON-DATA-001 | Описано |
| REQ-DATA-009 | AC-DATA-008, AC-EDGE-007, AC-COMP-005, AC-SEC-004 | CON-ARCH-001, CON-DATA-006, CON-DATA-007, CON-DATA-008, CON-DATA-010 | Описано |
| REQ-DATA-016 | AC-DATA-015, AC-EDGE-009, AC-EDGE-007, AC-CONC-005, AC-REC-007, AC-REC-002, AC-ERR-007, AC-ERR-014 | CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ARCH-002, CON-ERR-003, CON-TEST-003 | Описано |
| REQ-DATA-011 | AC-CONC-005, AC-REC-002 | CON-DATA-007, CON-CONC-002, CON-DATA-010 | Описано |
| REQ-DATA-012 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-CONC-008 | CON-DATA-008, CON-CONC-002, CON-DATA-010 | Описано |
| REQ-DATA-013 | AC-DATA-015 | CON-DATA-006 | Описано |
| REQ-DATA-014 | AC-DATA-010, AC-DATA-011, AC-CONC-009 | CON-DATA-005 | Описано |
| REQ-DATA-015 | AC-DATA-012 | CON-CONC-001 | Описано |
| REQ-REC-001 | AC-REC-003, AC-COMP-005, AC-SEC-001, AC-SEC-002 | CON-SEC-001, CON-ARCH-001 | Описано |
| REQ-REC-007 | AC-REC-007, AC-REC-002 | CON-DATA-007, CON-ARCH-002, CON-DATA-010, CON-DATA-013, CON-ERR-003, CON-TEST-003 | Описано |
| REQ-REC-008 | AC-EDGE-009, AC-EDGE-005, AC-REC-008, AC-ERR-014, AC-DOC-004 | CON-DATA-007, CON-DATA-013, CON-ERR-003, CON-TEST-003 | Описано |
| REQ-REC-004 | AC-REC-004, AC-REC-005 | CON-DATA-003, CON-DATA-008, CON-DATA-013 | Описано |
| REQ-REC-005 | AC-REC-005, AC-REC-006 | CON-DATA-003, CON-ERR-001 | Описано |
| REQ-REC-009 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-REC-007, AC-REC-004, AC-REC-008, AC-COMP-004 | CON-DATA-008, CON-ARCH-002, CON-DATA-010, CON-DATA-013, CON-ERR-003, CON-TEST-003 | Описано |
| REQ-ERR-001 | AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013 | CON-CONF-002, CON-LIFE-001 | Описано |
| REQ-ERR-002 | AC-DATA-014, AC-EDGE-007, AC-CONC-006, AC-CONC-008, AC-REC-005, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-014, AC-SEC-006 | CON-ERR-001, CON-DATA-007, CON-DATA-008 | Описано |
| REQ-ERR-003 | AC-DATA-013, AC-ERR-008, AC-SEC-004 | CON-CONC-001, CON-ERR-001 | Описано |
| REQ-ERR-004 | AC-ERR-009, AC-ERR-010, AC-ERR-011, AC-ERR-012 | CON-ERR-002 | Описано |
| REQ-ERR-005 | AC-ERR-005, AC-ERR-012, AC-ERR-013 | CON-LIFE-001, CON-LIFE-002, CON-ERR-002 | Описано |
| REQ-ERR-006 | AC-CONC-010, AC-REC-008, AC-ERR-014, AC-ERR-015, AC-DOC-004 | CON-ERR-003, CON-DATA-013, CON-TEST-003 | Описано |
| REQ-CONF-001 | AC-DATA-005, AC-ERR-002, AC-CONF-001, AC-CONF-006 | CON-CONF-001, CON-CONF-002 | Описано |
| REQ-CONF-002 | AC-DATA-005, AC-CONF-002, AC-CONF-003 | CON-CONF-001 | Описано |
| REQ-CONF-003 | AC-EDGE-006, AC-CONF-004, AC-CONF-005 | CON-CONF-001, CON-DATA-001 | Описано |
| REQ-CONF-004 | AC-HAPPY-002, AC-EDGE-002, AC-CONF-001, AC-SEC-003, AC-SEC-005 | CON-CONF-002, CON-SEC-002, CON-LIFE-002 | Описано |
| REQ-CONF-005 | AC-CONF-006 | CON-CONF-001, CON-DOC-001 | Описано |
| REQ-OBS-001 | AC-OBS-001, AC-OBS-002 | CON-OBS-001 | Описано |
| REQ-OBS-002 | AC-OBS-003, AC-OBS-005 | CON-OBS-001 | Описано |
| REQ-OBS-003 | AC-EDGE-001, AC-OBS-004, AC-SEC-007 | CON-OBS-002 | Описано |
| REQ-OBS-004 | AC-OBS-001, AC-OBS-002, AC-OBS-005, AC-SEC-007, AC-DOC-003 | CON-OBS-001, CON-OBS-002, CON-DOC-001 | Описано |
| REQ-SEC-001 | AC-SEC-001, AC-SEC-002 | CON-SEC-001 | Описано |
| REQ-SEC-002 | AC-OBS-004, AC-SEC-003, AC-SEC-004, AC-SEC-005, AC-SEC-007 | CON-SEC-002, CON-CONC-001, CON-OBS-002 | Описано |
| REQ-NFR-001 | AC-HAPPY-005, AC-SEC-006, AC-NFR-001, AC-NFR-002 | CON-PERF-001, CON-CONC-003 | Описано |
| REQ-COMP-001 | AC-DATA-001, AC-DATA-003, AC-COMP-001, AC-COMP-002, AC-DOC-001 | CON-COMP-001, CON-DATA-004 | Описано |
| REQ-COMP-002 | AC-COMP-003, AC-DOC-001 | CON-COMP-001 | Описано |
| REQ-COMP-003 | AC-HAPPY-003, AC-STATE-002, AC-ERR-009, AC-OBS-005, AC-COMP-004 | CON-SCOPE-001, CON-DATA-008, CON-ERR-002, CON-ARCH-002 | Описано |
| REQ-COMP-004 | AC-COMP-005, AC-DOC-003 | CON-TEST-001, CON-SEC-001, CON-SCOPE-001 | Описано |
| REQ-DOC-001 | AC-COMP-001, AC-COMP-002, AC-DOC-001 | CON-DOC-001, CON-COMP-001 | Описано |
| REQ-DOC-002 | AC-DOC-002 | CON-DOC-001, CON-LIFE-002 | Описано |
| REQ-DOC-003 | AC-CONF-006, AC-DOC-003 | CON-DOC-001, CON-SCOPE-001 | Описано |
| REQ-DOC-004 | AC-DOC-004 | CON-DOC-001, CON-ERR-003 | Описано |

Только активные REQ/AC; заменённые ID/tombstones не участвуют в coverage.

## 20. Реализуемость и зависимости

| Зависимость/риск | Проверка | Результат | Влияние |
|---|---|---|---|
| Input revisions | requirements=3, AC=3 на requirements=3; оба READY | DEC-009 отражён во входах | Revision 8 проверена независимой verification r6; editorial closure — r7 |
| Pair/position schema | Текущие UUID, name VARCHAR(255), run FK и status upsert | Реализуемо составными constraints и atomic upsert | ADR-002, без переписывания history |
| Legacy orders/trades | Orders.position_id VARCHAR(100), trades без parent FK; writer до exec_id смешивал O/E | Raw сохранён, но его тип может быть неизвестен | CON-DATA-003/013; DEC-009: принято ограничение recovery |
| Delete surface | CASCADE в runs/positions/orders/snapshots; events/trades вне FK | Одних runs/positions checks недостаточно | CON-DATA-005, общая блокировка parent/delete |
| Bootstrap | После plan r1 остаются env account в builder и недостаточные offline assemblies | Общий builder с явными dependencies, общий bootstrap control flow | CON-LIFE-001/CON-TEST-002, FIX-001 |
| WithTx | Order/trade getDB уважает context; PositionStore открывает свой tx | Сохранять принятые контракты; не обещать admission atomicity | t-59/t-36 отдельно |
| Payload scope | Order.AccountId, AccountTrade.AccountId в используемом proto | Поле есть; проверка до stamping необходима | CON-SEC-001 |
| Broker IDs | Подтверждение пользователя DEC-008; публичный API ниже — отдельный источник | OrderId/trade_id не переиспользуются; O/E раздельны и 1:1 | BLOCKER-001 CLOSED |
| Numerical baseline | NUMERIC(20,6) orders/trades size; int64 в части Order DTO | Сохранить уже доступную точность; не засчитать full decimal | t-58 residual risk |
| Metrics/DI WIP | Рабочие изменения пользователя не закоммичены | Конкретные call sites учтены, совместимость не проверена запуском | Повторить inventory при смене baseline |
| Deployment | D1/D3 не применялись вне тестовых БД, подтверждено пользователем | Modify обоих невыпущенных SQL; D1 → D3 → conservation, no rolling | CON-DATA-004, CON-COMP-001 |

Evidence ASM-001 — CLOSED по DEC-008. Пользователь подтвердил непереиспользование OrderId,
стабильность между датами, раздельные O/E и 1:1; отдельно подтвердил непереиспользование trade_id
внутри account независимо от даты. Ручная проверка Д1/Д2 относится к наблюдавшейся заявке;
общие свойства принимаются из явного утверждения пользователя.

Прежняя проверка публичных страниц 2026-10-01 сохранена для provenance. Перечисленные ниже пробелы
этих страниц не отменяют принятый пользовательский контракт:

| Источник | Что действительно подтверждено | Чего не подтверждает |
|---|---|---|
| [PlaceOrder](https://tradeapi.finam.ru/docs/grpc/placeorder.md) | Поля order_id/exec_id и account; client_order_id описан как уникальный, до 20 символов | Уникальность client_order_id не переносится на broker IDs; lifetime/reuse и O↔E cardinality не определены |
| [GetOrders](https://tradeapi.finam.ru/docs/grpc/getorders.md), [GetOrder](https://tradeapi.finam.ru/docs/grpc/getorder.md) | Запросы account, order_id; «Идентификатор заявки», «Идентификатор исполнения» | Адресация текущего GetOrder не доказывает неизменность ключа на весь исторический срок |
| [Trades](https://tradeapi.finam.ru/docs/grpc/trades.md) | AccountTrade и «Идентификатор сделки» | Trade lifetime/reuse/session scope не определены |
| [SubscribeOrders](https://tradeapi.finam.ru/docs/grpc/subscribeorders.md), [SubscribeTrades](https://tradeapi.finam.ru/docs/grpc/subscribetrades.md) | Подписки и поля фактов | Cardinality IDs при partial fills и гарантии reuse не определены |
| [go.mod](../../../go.mod), API proto v0.0.0-20260813094515-ac0abddcd07d | Наличие/типы Order.AccountId, AccountTrade.AccountId, OrderState.OrderId/ExecId | Proto string сам по себе не устанавливает lifetime или uniqueness |

Отсутствие описания гарантии на публичных страницах не доказывает reuse и больше не является
блокером t-63: достаточный для задачи контракт принят от пользователя как DEC-008.

## 21. Профиль полноты архитектуры

| Аспект | Применим | CON / результат |
|---|---|---|
| Components/ownership | Да | CON-ARCH-001, CON-ARCH-002, CON-OWN-001 |
| Data/migrations | Да | CON-DATA-001–010, CON-DATA-013; CON-DATA-011/012 неактивны; DEC-009: history без guessed aliases |
| Concurrency/I/O | Да | CON-CONC-001–003; advisory keys + parent/row locks + SQL constraints |
| Lifecycle/DI/background | Да | CON-LIFE-001, CON-LIFE-002; новые loops не вводятся |
| Errors/recovery | Да | CON-ERR-001/002/003; refusal, existing gate, без нового global fatal |
| Config/time | Да / N/A новой time policy | CON-CONF-001, CON-CONF-002, existing clocks/retries |
| Observability | Да | CON-OBS-001, CON-OBS-002; новая readiness N/A |
| Security/trust/account isolation | Да | CON-SEC-001, CON-SEC-002, CON-ARCH-001 |
| Performance/backpressure/resources | Да | CON-PERF-001, CON-CONC-003; новые capacity/SLA N/A |
| Test architecture | Да | CON-TEST-001/002/003; typed recovery и unknown refusal проверяются раздельно |
| Compatibility/rollout/docs | Да | CON-COMP-001, CON-DOC-001, CON-SCOPE-001 |

## 22. Открытые вопросы и блокеры

### BLOCKER-001 — CLOSED: контракт IDs подтверждён пользователем

Прежний тип: ТЕХНИЧЕСКИЙ — ASM-001, REQ-DATA-013, AC-DATA-015.
Закрыт 2026-10-01 на основании DEC-008, включая отдельное подтверждение trade_id.
Идентификатор сохранён как историческая запись, повторно не используется.

Подтверждены: непереиспользование OrderId/trade_id, стабильность независимо от даты, раздельные
пространства OrderId/ExecId с допустимым равенством строк, связь 1:1. Повторный ответ Finam не требуется.
Прежние варианты с session discriminator или несколькими ExecId на OrderId больше не рассматриваются.

Revision 3 ранее считалась завершённой; независимая verification revision 1 открыла VER-001.
Это не переоткрывает BLOCKER-001: новый вопрос относится к утрате типа в локальной истории,
а не к гарантиям broker API.

### BLOCKER-002 — CLOSED: принят вариант 1 (DEC-009)

Был открыт в constraints revision 4 по VER-001: старый writer до exec_id мог записать raw=X
из O=X или E=X. Для одинаковой строки raw=X/NULL поздняя пара Y/X не различает H1 (та же заявка)
и H2 (другая заявка X/Z); cross-kind equality не доказывает identity. Этот факт остаётся верным.

Пользователь выбрал вариант 1, зафиксированный requirements revision 3 / DEC-009:
unknown legacy сохраняется как история, автоматическое восстановление только при доказанной связи.
Принят RISK-008: активная позиция с такой историей не допускает automatic open/close, требует отдельного
операторского контроля внешнего обязательства. Не добавлены источник evidence, guessed mapping или repair API.

Архитектурное закрытие: ADR-010, CON-DATA-013 сохраняют unknown source без typed aliases и добавляют
immutable/indexed refusal guard; CON-ERR-003 защищает существующий reconciled и прямой execution path;
CON-TEST-003/AC-EDGE-009/AC-REC-008/AC-ERR-014/015/AC-CONC-010 проверяют эффект, не только error.
Обе неразличимые истории теперь получают одинаковый допустимый отказ по принятому REQ, противоречия нет.

VER-001 в verification revision 1 не помечается RESOLVED автором: окончательное закрытие относится
к новой независимой проверке входов 3/3/5. Продуктовый BLOCKER-002 закрыт, исходный baseline не отрицается.

## Результат актуализации этапа 02

ГОТОВО К ВЕРИФИКАЦИИ: requirements revision 3 / AC revision 3 / constraints revision 8.
Утверждённый correction impact C перенесён в нормативные CON и change surface: 50 modify / 93 read-only paths.
Активных ADR — 8, CON — 35; ADR-008/009 и CON-DATA-011/012 сохранены как tombstones.
Новые IDs не добавлены: уточнены механизмы исполнения прежних обязательств, исходный scope сохранён.
Редакционное противоречие VER-002 о H1/H2 устранено по DEC-009; verification verdict автор не меняет.

Независимая verification revision 6 на входах 3/3/8 дала ГОТОВО К ПЛАНИРОВАНИЮ;
revision 7 фиксирует только редакционное закрытие VER-005/006/007. Plan revision 2 на входах
3/3/7/5 устарел; завершённые tasks/status/checkpoints сохраняются как история исполнения.
Новый follow-up plan допустим только после актуального ГОТОВО К ПЛАНИРОВАНИЮ и gate D/E.
Код, migrations, tests, generated artifacts и БД на этом этапе не изменялись/не запускались.
FVER revision 2 и findings остаются прежними до нового независимого 06 после corrections.
Источник решений/approval/closure checks — fixes-and-updates.md; открытых upstream blockers нет.
Этап 03 выполняется в новой независимой reviewer-сессии; автор constraints не принимает собственную работу.

Редакционная синхронизация 2026-10-03 по команде пользователя «миноры исправь сразу и продолжай»:
VER-005/006/007 устранены без изменения нормативного контракта, coverage и path/action/responsibility.
Revision 8 сохранена по 07 §9.8; provenance r6/r7 и исторические решения не переписаны.


## Дополнение change surface revision 9 — T63-C-RESET-R26

Уточняет прежний inventory только для task-9.3; все actions — modify. Facade paths уже были
в общем inventory, но должны дополнить task-9.3 при следующем планировании. История completed
tasks 9.1/9.2 и остальных phases сохраняется. Execution только после независимого D и актуального плана.

| Path | Responsibility |
|---|---|
| internal/trading_robot/position/book.go | Snapshot полного active inventory, per-symbol token, атомарная invalidation и guarded gate commit под segMu |
| internal/trading_robot/position/order_apply.go | Единая completeness операция для stream/symbol/all paths, snapshot/check/recheck; terminal C не подтверждает A |
| internal/trading_robot/position/trade_apply.go | CheckLegacyPosition до derived reads/writes/quality/health; сохранение причины refusal |
| internal/trading_robot/position/facade.go | **Дополнительный path:** прямую запись false при legacy refusal заменить общей invalidation, чтобы in-flight check не обходил отказ |
| internal/trading_robot/position/book_reconciled_test.go | Barrier reset/inventory-change tests; full A/B/C и ref-only scenarios, independent B, новые restart/snapshot checks |
| internal/trading_robot/position/facade_test.go | **Дополнительный path:** refusal facade инвалидирует in-flight check без RPC/fatal |
| internal/trading_robot/position/helpers_test.go | Управляемые check/effect spies без weakening existing fakes |
| internal/trading_robot/position/order_apply_test.go | Terminal/no-op stream paths и propagation ошибок completeness |
| internal/trading_robot/position/trade_apply_test.go | Refusal до финансовых/quality/health effects и positive control |
| internal/trading_robot/position/trade_recovery_db_test.go | Persisted source/aggregates/refs до/после отказа и fresh restart |
| internal/trading_robot/position/trade_recovery_test.go | Caller refusal без transient retry/fatal и independent recovery |
| internal/trading_robot/executor/executor_test.go | Existing assigned AC-ERR-015: open/close pre-RPC guards и independent positive control |
| docs/robot/position-book.md | Actual invalidation/completeness contract и границы readiness policy |

Обязательные проверки: initial false/true + reset во время check; reset-all; facade refusal;
смена active ID и несколько active IDs одного symbol; независимые robot/symbol; late closed C;
ref-only unknown; recalc refusal до UPDATE/quality/health/fatal; следующий успешный reconcile после reset.
Channel barriers доказывают interleaving, -race дополняет их. Исходные AC и mandatory regression
suite сохраняются. Новые schema/config/public interfaces, transport epochs и DB/live полномочия не добавлены.


## 20. FIX-019 — обязательная validation границы process account

- Реальный pure bound placer: valid/foreign/empty expected account; guard не обращается к client.
- BUY/open и SELL/close × process/request/robot/position mismatch × Place/PlaceRetry: typed refusal,
  RPC/persistence/side-effect calls = 0; исправленный допустимый запрос того же RequestID проходит.
- Повтор уже успешного RequestID с неверным process account получает refusal до dedup no-op;
  валидный повтор и конкурентные валидные Place по одному ID по-прежнему дают один RPC.
- Facade: process mismatch не вызывает PlaceRetry/failure transition/fatal; независимый valid control проходит.
- Infrastructure/broker failure и post-RPC persist failure/cancellation: прежний dedup, Critical и
  отсутствие нового автоматического Place сохраняются. Ошибка после RPC не объявляется pre-RPC отказом.
- Compile/test inventory охватывает все implementers, DI, position, bench и offline strategy consumers.
  Реальный broker/robot не запускается; Store integration только через testdb.URL(t), disposable *_test.
- Partial tests task-9.4 и completed 9.1–9.3/10.1, canonical FIX-018 и checkpoint-10 сохраняются.
  Новая независимая D обязательна для изменённого interface/change surface; прежняя VER r8 не reused.
