# Проверка спецификации: Внешние сделки и поздняя атрибуция (t-53)

## Актуальность после независимой проверки 2026-10-11

verification_id: SPEC-006
Статус: ГОТОВО К ПЛАНИРОВАНИЮ по исправлениям F-012…014
Входы: REQ r8 / AC r6 / CON r8 / plan r4; точный снимок и closure evidence — в SPEC-006 ниже.
Проверяющий контекст: независимый; reviewer не автор нормативной дельты.
SPEC-001…005 сохранены как история. Исторические формулировки о «действующих» r01 не подтверждают
публикацию T-80: актуальные документы T-53 используют переходные источники. F-012…014 закрыты
документарно SPEC-006; runtime WIP остаётся непроверенным и не объявляется исправленным.

После SPEC-005 пользователь объединил финансовый scope в T-77; T-81 удалена по его запросу.
Упоминания T-81 и открытого overlap в прежних результатах относятся к их историческим снимкам.
SPEC-006 подтверждает согласованность текущего владельца T-77, без расширения raw scope T-53.

## История: авторская коррекция после SPEC-005, до SPEC-006

F-012…014 исправлены в REQ r8 / AC r6 / CON r8 / plan r4; подробный разбор — proposal_review.md.
Статус новой дельты: ОЖИДАЕТ НЕЗАВИСИМОЙ ПЕРЕПРОВЕРКИ. Автор не заменяет verdict SPEC-005
на PASS и не объявляет findings независимо закрытыми. Исторические OPEN ниже относятся к r7/r5/r7.

## История проверки SPEC-001

Входы: proposal и REQ/AC/CON r1; основной checkout HEAD 4d211b4. Статус: ТРЕБУЕТ ДОРАБОТКИ.
Независимый reviewer подтвердил границы T-50/T-78 и владение T-34/T-63, но нашёл:
- F-001 Major — не задана сериализация concurrent resolver; закрывается delta COR-001.
- F-002 Major — не определена авторизация operator disposition; остаётся открытым.
- F-003 Medium — не определён generation provenance для live/catch-up/replay; остаётся открытым.
Тесты не запускались. Evidence и подробности: status.md, EVD-T53-00-001…005.

## SPEC-002 — независимая проверка delta COR-001

verification_id: SPEC-002
Статус: ГОТОВО К ПЛАНИРОВАНИЮ по delta COR-001; SPEC-003 по COR-002 ожидает независимой проверки
Проверяющий контекст: независимый
Входы: requirements.md r2, acceptance_criteria.md r2, constraints.md r2, proposal.md, COR-001, T-34 apply/recovery, T-79 proposal и upcoming_backlog.md dependency graph.

## Проверка по постоянным контрактам T-80

| Область | Владелец и источник | Результат для T-53 |
|---|---|---|
| Account/trade identity, replay, content conflict | `identity/r01`, `IDENTITY-REQ-005/006/009` | Используется как действующее предусловие; не дублируется |
| Known trade apply, aggregates, coverage | `trade-accounting/r01`, `TRADES-REQ-001/002/007` | Сохраняется текущий owner; raw intake T-53 — новая дельта |
| Order evidence | `order-management/r01`, `ORDERS-REQ-006/007` | Downstream dependency, не переносится в T-53 |
| Catch-up completeness | `account-reconciliation/r01`, `RECON-REQ-006/007` | T-53 не превращает unresolved intake в success |
| PositionBook effects | `position-lifecycle/r01`, `POSITIONS-CON-001/002` | T-53 не становится вторым владельцем robot effects |

Ключевое расхождение: T-53 REQ-001/003 требуют durable raw fact до attribution, а
`TRADES-REQ-001` описывает отказ от сохранения неразрешимого trade. Это `CODE_DIFF`/GAP и часть
будущей реализации, а не закрытый AC. Полнота проверки требует отдельно подтвердить intake,
attribution, fill coverage и PositionBook effect.

### Findings

Нет блокирующих findings по проверенной delta.

### Итог

Проверено, что account/trade arbitration задаёт одного победителя, совместимый конкурент перечитывает
результат, противоречивое evidence становится conflict до apply, а два concurrent apply не запускаются.
REQ-007/AC-HAPPY-002/CON-002/CON-009 согласованно оставляют crash-safe связь attribution с PositionBook
вне гарантии T-53; T-79 фиксирует эту оставшуюся работу и не является prerequisite lossless intake.
REQ-016/AC-OBS-002 требуют логировать доступные errors, unknown outcomes, recovery retries и найденные
расхождения, не выдавая логирование за recovery guarantee. T-79 и его строка в dependency graph
согласуются с этой границей.

Статический review; тесты не запускались. Узкая повторная проверка source delta T-58 на HEAD c36f3fe подтвердила, что FilledQuantityPresent усиливает fail-closed T-50 coverage и не меняет T-34 apply ownership/crash window (EVD-T53-03-003). SPEC-002 закрывает только delta COR-001. Findings F-002
(авторизация disposition) и F-003 (source generation) из SPEC-001 остаются открытыми и блокируют
полную готовность постановки.

## SPEC-003 — независимая проверка delta COR-002

verification_id: SPEC-003
Статус: ГОТОВО К ПЛАНИРОВАНИЮ по delta COR-002 (при минорных findings F-004…F-006, см. ниже)
Проверяющий контекст: независимый
Входы: requirements.md r3, acceptance_criteria.md r3, constraints.md r3, proposal.md,
fixes-and-updates.md (COR-001/002/003), verification.md (SPEC-001/002), 6 доменных контрактов r01
(identity, trade-accounting, order-management, account-reconciliation, position-lifecycle,
observability), исходники live/catch-up/replay пути. Проверка статическим чтением; тесты и git-команды
не выполнялись (окружение сессии без shell). Evidence: EVD-T53-03-004 в status.md.

### Findings

- F-004 MINOR — CON-008 (constraints.md:98): остаток дораборочной лексики «уполномоченное operator
  external disposition» — скрытое требование авторизации без определения, AC и владельца, отменённое
  решением COR-002. Коррекция: переформулировать через ссылку на REQ-011/CON-010 (валидность =
  обязательные поля + audit; авторизация — отдельное решение). Устранить до/при реализации.
- F-005 MINOR — REQ-017/REQ-018 vs AC-EDGE-007: provenance задан per-attempt, а исходы описаны
  факт-уровнево; при единственном поле provenance на факте повтор live→catch-up либо молча перезапишет
  первую генерацию, либо будет отвергнут как конфликт. Коррекция: одна фраза в REQ-017 — provenance
  попыток фиксируется аддитивно; различие source_kind/generation само по себе не является
  content/provenance conflict.
- F-006 MINOR — REQ-017, CON-011: декларация «SPEC-003 обязан проверить…» встроена в нормативный текст
  и продублирована в трёх местах; по maintenance.md статус открытого вопроса принадлежит разделу
  открытых вопросов/verification. Редакционно перенести в одно место.

Блокирующих findings по delta нет.

### Итог

F-001 закрыт COR-001 без регрессии (REQ-015/AC-EDGE-006/CON-002 согласованы). F-002 закрыт COR-002
документарно: обязательные поля, account scope, идемпотентный disposition key, запрет замены первого
факта и эскалация в conflict присутствуют в REQ-011/AC-HAPPY-003/AC-ERR-002/CON-010; граница
audit/authorization помечена честно, AC выполнимы без авторизационного решения. F-003 закрыт COR-002:
REQ-017–020 + AC-EDGE-007/008 + CON-011 покрывают live/catch-up/replay, stale, legacy, overlap без
silent success; REQ↔AC↔CON согласованы, все 20 REQ имеют покрытие в AC в обоих направлениях.

Generation-handoff: сверка с `account-reconciliation/r01` показала, что RECON-REQ-005 (identity/
account-frame generation, L-001 publisher отсутствует) и RECON-REQ-006 (staleness-проверка у
координатора catch-up, без per-pass идентификатора provenance) не совпадают 1:1 с «generation_id
каждого source pass» из REQ-017. Открытый пункт — реальный, оформление корректно (не выдаёт
предположение за гарантию); решение требуется до реализации generation-контракта, планирование не
блокирует.

CODE_DIFF к `TRADES-REQ-001` подтверждён по текущему дереву: attribution предшествует insert
(trade_apply.go:103), unattributed факт не сохраняется (:115-121), orphan-путь требует доказанной
identity (:122-148), схема finam_trades не допускает raw intake (finam_trade.go:21-37), ошибки apply
в stream handler только логируются. Raw intake по-прежнему не реализован.

COR-003 проверен семантическим чтением актуального текста против перечня FIX-003: расхождений
нормативного смысла не найдено; ввод открытого handoff — самоограничивающая декларация, не новая норма.

Повторно использованное evidence: EVD-T53-00-002 и EVD-T53-03-003 независимо переподтверждены
статическим чтением тех же файлов без расхождений; EVD-T53-00-001/004/005 — входы не изменились;
SPEC-002 PASS принят как история (его границы подтверждены в r3-тексте без изменений).

Прежние записи сохранены: SPEC-001 (ТРЕБУЕТ ДОРАБОТКИ, F-001…F-003) и SPEC-002 (PASS по delta
COR-001) — см. историю выше.

Применение findings SPEC-003 (2026-10-10, автор, после approval пользователя): F-004 — CON-008
переформулирован через REQ-011/CON-010, ссылка на AC-ERR-002 добавлена (редакционное, constraints
остаётся r3). F-005 — фраза аддитивного provenance внесена в REQ-017 дословно по предписанию
reviewer; requirements повышены до r4 — независимой проверкой изменившейся части является сам
SPEC-003, чьим finding'ом предписана эта формулировка; AC не изменялись (AC-EDGE-007 согласован
с аддитивной семантикой). F-006 — декларация handoff убрана из нормативного текста REQ-017/CON-011
в «Решения и открытые вопросы» (редакционное).

## SPEC-004 — независимая проверка delta r5→r6 (durable реестр source passes)

verification_id: SPEC-004
Статус: ГОТОВО К ПЛАНИРОВАНИЮ по дельте; блокирующих findings нет
Проверяющий контекст: независимый
Входы: requirements.md r6, acceptance_criteria.md r4, constraints.md r6, plan.yaml r2, verification.md
(SPEC-001…003), status.md, fixes-and-updates.md, spec/contracts/account-reconciliation/r01.md,
spec/contracts/maintenance.md. Статическое чтение; git/test-команды не выполнялись.
Evidence: EVD-T53-03-005 в status.md.

### Findings (все MINOR, применены 2026-10-10)

- F-007 — plan.yaml VAL-FINAL ссылался на устаревшие ревизии (r4/r3/r3) → заменено на r6/r4/r6.
- F-008 — «доступный отчёту» в REQ-019 не был покрыт AC → наблюдаемость реестра добавлена в оракул
  VAL-OBS (план); текст REQ-019 не изменялся.
- F-009 — retention реестра не определён → CON-011 r6: автоматическая retention не заявляется
  (по образцу RECON-REQ-003), политика принадлежит реализации/будущей дельте.
- F-010 — семантика отказа записи в реестр не оговорена → CON-011 r6: отказ записи/падение между
  проходом и фиксацией — диагностическая деградация, не отменяет effects/outcome прохода, не ослабляет
  durable raw intake (REQ-001); строгая durable-гарантия окна вне T-53.
- F-011 (редакционное) — дубль строки «Изменение r3» в шапке AC → убран.

### Итог

Дельта согласована по существу: персистентный реестр source passes не противоречит аддитивной
семантике provenance (REQ-017 r4), stale/legacy-правилам (REQ-018/020) и не создаёт второго
владельца RECON-поколений (RECON-REQ-005/006 — account-кадры и staleness, реестр T-53 — проходы
raw intake). Покрытие REQ↔AC в обоих направлениях сохранено (REQ-019 → AC-EDGE-007/008); оракулы
усилены ровно по дельте. plan.yaml r2 согласован с обновлёнными REQ/AC/CON. Трассировка ревизий
между документами корректна. Неизменённые части r3/r4/r5 приняты по SPEC-002/SPEC-003 (EVD-T53-03-002/003/004)
без переоценки; CODE_DIFF к TRADES-REQ-001 подтверждён ранее и не переоценивался.


## SPEC-005 — независимая проверка raw precision/presence и связанной дельты

verification_id: SPEC-005
Статус: ТРЕБУЕТ ДОРАБОТКИ
Дата: 2026-10-11
Проверяющий контекст: независимый отдельный reviewer; нормативные документы не исправлялись.

### Входы и воспроизводимое основание

Проверены requirements.md r7, acceptance_criteria.md r5, constraints.md r7, plan.yaml r3,
proposal.md, proposal_review.md и status.md. Их **точные тексты до проверки** сохранены в
`/private/tmp/t53-spec005-20261011T164154/`; `SHA256SUMS` идентифицирует семь входов.
Подкаталог `sources/` сохраняет исходный verification.md, карту/методику T-80, прежний identity
contract и 12 релевантных исходников/миграцию; `SOURCES-SHA256SUMS` фиксирует состав.
HEAD `b6cecce439f127894cab243e1c6f4942446ee539` — только база: проверка учитывает перенесённый WIP,
а не приписывает ему свойства committed кода. Прочитаны task, correction history и четыре checkpoints.

Метод: статическое чтение и поиск вызывающих путей в `internal/di`, `internal/trading_robot`, `cmd`.
Live: `RealTradeStreaming.eventCallback → ValidateTradeEvent/convertTrade → TradeStreamHandler`.
Recovery: `brokerTradesReader.GetTrades → ReconcileFromTrades[ForCatchUp] → reconcileFromTrades`.
Durable replay: raw store → `LateResolver.ResolvePending/resolveFact/applyResolved`.
Проверены прямой `PositionBook.ApplyTrade`, raw/store identity guards, payload reader, SQL comparator,
provenance coordinator и DI. Наличие методов не принималось за runtime-гарантию.

Сохраняемые части SPEC-002/003/004 использованы как историческое evidence: минимальный disposition,
отдельный per-pass generation, возраст quarantine, простой concurrent arbitration и исключение
crash-safe T-79. Их границы повторно сверены с текущими REQ/AC/CON. Прежний PASS не распространён
на новую raw numeric дельту или реализацию. Тесты, БД, broker, миграции и live не запускались.

### Findings

**F-012 — MEDIUM, несогласованный статус нормативных владельцев T-80. OPEN.**

Тип: противоречие документации/переходного правила. `requirements.md`, раздел «Владение» и REQ-007/013,
`acceptance_criteria.md:12–16`, CON-001/006 адресуют r01 как действующие нормы и владельцев.
Но `spec/contracts/README.md`, колонка покрытия, помечает их «кандидат; не опубликован», тогда как
шапка той же карты заявляет INTEGRATED. `proposal_review.md`, раздел evidence, признаёт кандидатов,
но это не исправляет нормативные входы. Методика запрещает считать кандидата опубликованной нормой.

Последствие: исполнитель не может однозначно выбрать текущий источник сохраняемого обязательства;
одна ссылка на r01 не доказывает передачу владения и полноту. Особенно заметно в `plan.yaml:VAL-STORE`:
арбитраж нового raw ledger адресован прямо к IDENTITY-REQ-009, хотя REQ-002/CON-001 уже отделили
raw comparator от parent/canonical comparator известных trades.

Простое достаточное решение: в T-53 явно сохранить domain ownership, но использовать переходный
fallback с адресными прежними источниками (`docs/robot/broker-id-contract.md`, task-local T-34/T-50/T-63
и соответствующий код); r01 обозначить кандидатом/навигацией до подтверждённой публикации.
VAL-STORE должен проверять REQ-002/021/022 raw comparator и отдельно сохраняемые account guards.
Полное решение статуса публикации карты относится к владельцу T-80 и не требует публикации всех
контрактов ради raw T-53. Приёмка: из каждого сохраняемого handoff однозначно видны владелец,
доступная версия и нормативный источник; кандидат не заменяет прежнюю норму без evidence.
Нового продуктового решения не требуется.

**F-013 — MEDIUM, неполное покрытие новой границы numeric validation/conversion. OPEN.**

Тип: пробел AC. REQ-022 обещает сохранение domain-invalid raw факта без apply и наблюдаемый отказ
невозможного преобразования в T-34. AC-DATA-001/002 проверяют precision, missing/empty/bad/zero,
числовой replay и legacy, но не задают сценарий domain-invalid корректного decimal или overflow
на границе float64; `VAL-RAW-DATA` объявляет PASS только по этим двум AC.

Конкретные разные границы: `internal/types/order_quantity.go:ValidateQuantityDomain` запрещает
отрицательные числа и значения вне PostgreSQL NUMERIC; `internal/store/finam_raw_trade.go:validateRawTrade`
сейчас отвергает их до INSERT. Цена `1e400` помещается в NUMERIC, но не в float64;
`order_stream/real_trade_streaming.go:convertTrade` игнорирует результат точности Float64.
Исправление только `bad`/nil и decimal storage позволяет пройти текущие AC, всё ещё потеряв
сырой domain-invalid fact или передав недопустимый результат в legacy apply.
Это не требование переписать арифметику T-34 и не новый дефект, выдаваемый за отсутствие REQ.

Минимальное и достаточное решение: дополнить AC/validation независимыми оракулами domain-invalid
числа (например, `-1`), SQL-domain overflow и raw-valid/float64-overflow (`1e400`): исходная строка,
presence и причина отказа доступны после restart, некорректное значение не подменено нулём,
robot effect отсутствует, соседний валидный факт получает intake. Для допустимых чисел оставить
прежний T-34 financial oracle. Владелец: автор AC T-53; схема хранения invalid evidence — деталь
реализации. Полная decimal финансовая переработка не требуется и не включается в finding.

**F-014 — MEDIUM, per-fact isolation не проверяется на входном batch до raw intake. OPEN.**

Тип: пробел сквозного AC и границы T-63/T-53. REQ-006 и его уточнение обещают отдельный intake
независимых полученных facts; AC-ERR-001 конкретизирует только raw persistence/apply failure.
`internal/di/robot_process.go:1050–1077`, `brokerTradesReader.GetTrades`, при первом
`ValidateTradeEvent` error возвращает `nil, verr`, отбрасывая весь уже полученный RPC batch.
`internal/trading_robot/position/trade_recovery.go:241–246` также прекращает цикл при чужом account.

Контрпример: GetTrades(A) вернул строки X с пустым/чужим account и Y с доказанным account A,
стабильным trade ID и корректными числами. X правильно отклоняется T-63, но Y не достигает raw
store вообще. Текущие новые AC могут пройти, поскольку inject делают после адаптера; ошибка
перед intake остаётся вне проверки обещания «каждый полученный независимый fact».
Статически доказана достижимая ветка, инцидент брокера не утверждается.

Минимальное решение: адресно уточнить AC-ERR-001/VAL-INTAKE для mixed batch на настоящей
adapter boundary: invalid-scope X не получает подставленный account, raw/robot effects для X
отсутствуют, валидный Y получает durable intake, частичный/ошибочный результат наблюдаем и не
открывает T-50 coverage. Применить тот же оракул к альтернативному recovery-входу.
Сохранить account rejection T-63; выбор представления partial batch/error — деталь реализации.
Полное решение с отдельной очередью не обязательно. Владелец: T-53 adapter/intake handoff,
не T-79 и не финансовая T-81.

### Проверенные границы и итог

Принятое полноценное raw precision/presence решение не переоткрывается. REQ-021/022 и CON-012
согласованно сохраняют evidence до conversion, отделяют validity от attribution, читают старую
версию без выдуманной точности и сохраняют прежнюю арифметику T-34. Числовой comparator
`1.0 = 1.00`, отсутствие ≠ ноль, запрет перезаписи первого evidence и legacy replay определены.
F-013 касается доказательной приёмки оставшихся явно обещанных границ.

Новые уточнения AC адресуют известные SCR-T53-012…017: intake error не разрешает apply, хвост
batch не зависит от apply failure, общий attribution guard охватывает live/catch-up/resolver,
external + robot evidence даёт conflict, pending проходит без T-50 success и без голодания 101-го
факта, после restart наблюдаемы обе fact→pass связи. CON-011 требует bounded DB writes на shutdown.
Открытые дефекты перенесённого runtime сохранены в proposal_review.md; они не дублируются как
новые дефекты постановки и не объявлены исправленными этим review.

Границы T-34/T-50/T-63/T-65 сохранены: один financial apply owner, прежние account/identity guards,
per-order completeness без подмены raw presence, position ordering/cleanup вне raw слоя.
T-69 остаётся необязательным будущим attempt evidence, без него unresolved; T-78 — дополнительный
order evidence, не prerequisite. T-73 владеет net-position gate, T-76 — достаточностью close snapshot;
успешный source pass T-53 не доказывает полноту broker history. T-79 сохраняет crash-safe окно.
T-81 владеет комиссиями/allocation/financial net PnL; открытый overlap T-77/T-81 не блокирует raw T-53.
Соседние proposals и актуальные итоги T-63/T-65 прочитаны как источники границ, не runtime PASS T-53.

Соответствие методике T-80 **частичное**: task-local дельта, разделение intake/attribution/coverage,
сохранение истории и различение NOT_RUN/PASS выполнены; F-012 и неполнота сквозных AC F-013/014
не позволяют подтвердить полное соответствие. Все REQ имеют номинальные ссылки в AC, но одной
ID-трассировки недостаточно. Требуются адресные правки владельцами документов и независимая
перепроверка изменившейся части. Reviewer не вносил нормативные правки и не утверждал план r3.


## SPEC-006 — независимая перепроверка исправлений F-012…014

verification_id: SPEC-006
Статус: ГОТОВО К ПЛАНИРОВАНИЮ по проверенной дельте; блокирующих findings нет
Дата: 2026-10-11
Проверяющий контекст: независимый; авторские REQ/AC/CON/plan не менялись reviewer'ом.

### Входы, метод и предел вывода

Входы: requirements.md r8, acceptance_criteria.md r6, constraints.md r8, plan.yaml r4,
proposal.md, proposal_review.md, status.md и исходный verification.md. До проверки их точные
тексты сохранены в `/private/tmp/t53-spec006-20261011T191407/`, manifest — `SHA256SUMS`.
`sources/` и `SOURCES-SHA256SUMS` сохраняют доступные версии fallback-источников T-34/T-50/T-63,
четырёх docs, карты/методики T-80, proposal T-77 и пяти исходников numeric/adapter/store/recovery.
HEAD остаётся `b6cecce439f127894cab243e1c6f4942446ee539`; WIP учтён снимком, не только SHA.

Выполнены сравнение с входным снимком SPEC-005, адресное чтение нормативных источников,
статическая сверка граничных чисел с `internal/types/order_quantity.go:ValidateQuantityDomain`,
повторная проверка входов `brokerTradesReader.GetTrades` и альтернативного recovery-пути.
Ссылки в проверенных нормативных документах разрешаются. Пять проверенных runtime-файлов
побайтово совпадают со снимком SPEC-005: исправление документации не является исправлением кода.

Неизменённые raw/replay/attribution/progress/error-barrier границы используются по SPEC-005,
сохраняемые ранние решения — по указанному там SPEC-002/003/004. Это узкая перепроверка,
не повторная полная инвентаризация микросервиса, не публикация T-80 и не runtime-приёмка.
Тесты, БД, broker и миграции не запускались; runtime validations остаются NOT_RUN.

### Закрытие findings

- **F-012 — CLOSED, документарно.** Раздел REQ «Владение и границы контрактов» теперь явно
  признаёт противоречивый publication status и делает все r01/ID навигацией по кандидатам.
  Таблица сохраняет прежние T-34/T-50/T-63/docs источники и самостоятельных владельцев;
  AC/CON ссылаются на ту же таблицу. T-63 REQ-INV-001/DATA-009/SEC-001 подтверждают account
  guard; broker identity описывает known-trade replay/content conflict. T-50 REQ-002/003/004
  сохраняют completeness и единственного apply owner. T-34 и PositionBook сохраняют
  financial apply; историческая float64 граница не превращена в обещание точной арифметики.
  `VAL-STORE` проверяет raw comparator по REQ-002/021/022 отдельно от T-63 known-trade guards.
  Отсутствие подтверждённой публикации r01 больше не подменяет нормативный источник и не
  становится prerequisite raw T-53. Состояние самой карты T-80 этим review не исправлено.

- **F-013 — CLOSED, документарно.** AC-DATA-003 имеет независимые входы и точные результаты:
  quantity `-1` — negative domain; `1e131072` — 131073 integer digits при пределе 131072;
  `1e-16384` — 16384 fractional digits при пределе 16383; price `1e400` — допустимый NUMERIC,
  но не finite float64. REQ-022/CON-012 отделяют сохранение исходного evidence от возможности
  записи числа в typed колонку; для `1e400` требуется exact raw decimal. После restart
  исходная строка/presence/причина доступны, zero substitution и apply запрещены даже при
  attribution; валидный сосед сохраняется. `VAL-RAW-DATA` включает новый AC-DATA-003.
  Невозможное требование записать SQL-overflow в NUMERIC не поставлено; финансовая арифметика
  T-34 и прежние положительные oracles сохранены.

- **F-014 — CLOSED, документарно.** REQ-006/CON-006 начинают isolation с полученного broker
  batch до conversion. Дополнение AC-ERR-001 и VAL-INTAKE вводит fake AccountService response
  до ValidateTradeEvent, оба порядка X,Y/Y,X, replay/restart и альтернативный recovery-вход.
  Пустой/чужой account X не подменяется A и не даёт raw/robot effects; доказанный Y получает
  durable intake один раз. Общий incomplete/error не подтверждает T-50 coverage. RPC failure
  без batch отличён от частичного полученного ответа. T-63 account rejection не ослаблен;
  способ передачи partial result остаётся деталью реализации.

### Итог

Новых findings по проверенной дельте нет. Исправления достаточны для продолжения процесса;
самостоятельный продуктовый выбор или новая финансовая реализация не добавлены. Текущие
REQ/CON/VAL-FINAL и proposal T-77 согласованно оставляют комиссии/allocation/net PnL у T-77,
raw precision/presence — у T-53, crash-safe apply — у T-79.

Методика T-80 применена к исправлениям F-012…014: восстановлены нормативные источники до
публикации, raw и known-trade обязанности разделены, приёмка охватывает реальные supplier
boundaries и запрещённые эффекты, evidence не выдаёт NOT_RUN за PASS. Это не означает,
что все дефекты перенесённой реализации устранены, весь план утверждён или T-53 готова к приёмке.
Исторический verdict SPEC-005 сохранён; новые входы получают отдельный результат SPEC-006.
