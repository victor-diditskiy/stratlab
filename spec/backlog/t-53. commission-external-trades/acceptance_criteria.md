# Критерии приёмки: Внешние сделки и поздняя атрибуция (t-53)
Статус: спецификация проверена SPEC-006; реализация и runtime evidence — status.md
Ревизия: 6
Требования: requirements.md, ревизия 8
Изменение r4: проверка AC-EDGE-007/008 усилена оракулом durable реестра source passes (requirements
r6, REQ-019); условия сценариев не изменены.
Изменение r3: F-002 закрыт минимальным disposition contract; добавлены generation/provenance сценарии для live/catch-up/replay. Решения r2 о concurrent resolver, partial/unknown outcomes и границе T-79 сохранены.

## Контрактная область

Критерии T-53 проверяют raw-intake/attribution и междоменные handoff. Действующие источники
сохраняемых обязанностей перечислены в requirements.md, разделе «Владение и границы контрактов».
Все ID r01 ниже — навигация по неопубликованным кандидатам; они не заменяют T-34/T-50/T-63 и docs.
Raw comparator проверяется по REQ-002/021/022, known-trade guards — отдельно по источникам T-63.
Durable intake, attribution, fill coverage и PositionBook effect проверяются раздельно.

## AC-HAPPY-001 — Trade без attribution сохраняется
REQ: REQ-001, REQ-003, REQ-007
Когда: приходит trade без пригодной order/position attribution.
Тогда: account-level факт durable-сохранён со статусом unresolved, стабильным account/trade identity,
instrument/order facts, точными side/quantity/price, broker time, first receive time и source/payload
provenance; robot PositionBook, fill aggregates и PnL не меняются.
Проверка: integration — реальный store и book boundary нужны, чтобы доказать сохранение до эффекта.

## AC-HAPPY-002 — Позднее evidence разрешает trade один раз
REQ: REQ-004, REQ-005, REQ-007, REQ-014
Когда: после сохранения unresolved trade появляется совместимая canonical order identity/position,
и выполняется resolver или повторная доставка.
Тогда: attribution становится attributed с evidence и историей перехода; совместимые повторы не
дублируют уже зафиксированный T-34 apply, включая gross PnL прежнего смысла. Сбой между durable
attribution и apply не объявляется exactly-once успешным исходом: если partial/unknown outcome доступен
процессу или recovery, он логируется и остаётся диагностируемым. Строгая crash-safe exactly-once связь
вынесена в T-79. Комиссионное распределение и financial net PnL не возникают в T-53.
Проверка: integration — store, resolver и T-34 apply boundary; crash-window behavior наблюдается по AC-OBS-002, строгая recovery-гарантия проверяется в T-79.

## AC-HAPPY-003 — External требует явного подтверждения
REQ: REQ-003, REQ-004, REQ-008, REQ-011
Когда: authoritative source evidence или disposition с обязательными source/actor/time/reason
подтверждает внешнее происхождение trade.
Тогда: статус становится external, сохраняются происхождение решения, actor/source, time и reason;
fact остаётся в account ledger и не меняет robot position.
Проверка: integration — проверить сохранение disposition/audit вместе с account fact и отсутствие book effect.

## AC-EDGE-001 — Возраст не меняет attribution status
REQ: REQ-004, REQ-009, REQ-010, REQ-011
Когда: unresolved/conflict fact пересекает configured alert threshold, после чего событие replay-ится или
повторно проверяется resolver без нового evidence.
Тогда: attribution status не меняется; возраст quarantine продолжает считаться от первого durable
intake, alert/overdue indication доступен оператору, replay не сбрасывает возраст.
Проверка: component/integration — контролируемое время плюс повторная запись подтверждают разделение
состояния, таймера и дедупликации.

## AC-EDGE-002 — Противоречивое attribution evidence
REQ: REQ-002, REQ-003, REQ-004, REQ-005
Когда: comment, canonical order identity, account ownership или уже сохранённый trade content
противоречат новому evidence.
Тогда: факт не переписывается и не переносится между robot positions; статус/результат conflict
сохраняет причины и сравниваемые evidence; повторный apply не происходит.
Проверка: integration — реальные identity/store guards доказывают отсутствие persisted и PositionBook effects.

## AC-EDGE-003 — Изоляция account-scoped trade identity нового raw ledger
REQ: REQ-001, REQ-002, REQ-013
Когда: одинаковые broker trade IDs получены для разных accounts, а затем replay-ятся в каждом account.
Тогда: facts нового task-local raw ledger и их dedup/conflict outcomes изолированы account scope и
не раскрывают/изменяют факты другого account.
Проверка: integration — SQL constraints, store arbitration и scoped reads нового task-local
хранилища проверяются на общей test schema. Сама норма изоляции — `IDENTITY-AC-009`
(`identity/r01`); этот сценарий проверяет её применение в новом хранилище, а не дубль нормы.

## AC-EDGE-004 — Catch-up раздельно показывает intake и attribution
REQ: REQ-003, REQ-006, REQ-008, REQ-012
Когда: account catch-up получает trade, который сохранён, но ещё не атрибутирован либо конфликтует.
Тогда: durable account intake отражён как сохранённый, attribution остаётся unresolved/conflict, а
наличие raw fact не считается robot fill и не доказывает coverage. Итог T-50 остаётся под его
per-order completeness contract: unresolved/unknown relation не может превратить incomplete coverage
в success; T-53 не меняет этот контракт.
Проверка: integration — account catch-up, raw ledger и T-50 per-order coverage outcome проверяются вместе.

## AC-ERR-001 — Ошибка durable intake
REQ: REQ-001, REQ-006, REQ-009
Когда: store не может сохранить broker trade, а позднее broker catch-up/replay доступен.
Тогда: система не представляет факт как durable/полностью покрытый; отказ наблюдаем; повторный
catch-up может безопасно сохранить факт, а последующие независимые trades продолжают обрабатываться.
Проверка: component/integration — fault injection на store с последующим повторным catch-up;
последующий независимый event получает отдельную попытку обработки.

## AC-ERR-002 — Неавторизованное external disposition
REQ: REQ-011
Когда: disposition не содержит обязательный source, actor, time или reason.
Тогда: команда отклонена, attribution status не меняется, и событие отказа доступно аудиту без
раскрытия лишних broker payloads. Ролевая авторизация субъекта не входит в минимальный контракт.
Проверка: component/integration — валидация обязательных полей и идемпотентная запись disposition.

## AC-OBS-001 — Оператор видит состояние и возраст quarantine
REQ: REQ-009, REQ-010
Когда: оператор запрашивает account quarantine либо мониторинг собирает метрики.
Тогда: доступны attribution status, age/latency и причина нерешённого/conflict состояния; broker IDs
не входят в labels метрик; повторное событие не создаёт новый счётчик уникальных facts.
Проверка: component/static — проверка отчёта/метрик и их label schema.

## AC-EDGE-005 — Неопределённый placement
REQ: REQ-003, REQ-005, REQ-012
Когда: trade может относиться к попытке с placement_unknown, а конкретное attempt evidence отсутствует.
Тогда: account fact сохраняется unresolved; broker net, возраст или эвристическое совпадение не
назначают robot position.
Проверка: integration — attempt evidence отсутствует/появляется поздно; проверяются оба исхода.


## AC-EDGE-006 — Конкурентный late resolver
REQ: REQ-004, REQ-007, REQ-015
Когда: два resolver одновременно обрабатывают один account/trade fact; отдельно проверяются совместимые
и несовместимые attribution evidence.
Тогда: фиксируется один победивший переход; совместимый проигравший перечитывает тот же результат,
а несовместимый исход становится conflict. Два concurrent robot apply не запускаются.
Проверка: integration — параллельные resolver на общем store и apply boundary.

## AC-OBS-002 — Логи частичного или неопределённого apply
REQ: REQ-010, REQ-016
Когда: T-34 apply возвращает ошибку, timeout/cancellation оставляет результат неизвестным, recovery
повторяет работу либо обнаруживает рассогласование между сохранённой attribution и apply.
Тогда: появляется структурированная запись с account/trade correlation, stage и outcome; полный raw
payload не логируется. Лог не утверждает успешный apply при неизвестном результате и не выдаёт
диагностическую запись за гарантию восстановления.
Проверка: component/integration — capture logs для доступного failure boundary и recovery; проверить
поля, redaction и отсутствие broker IDs в metric labels.

## AC-EDGE-007 — Provenance поколения источника
REQ: REQ-006, REQ-017, REQ-018, REQ-019
Когда: один trade приходит через live, затем через catch-up или replay в том же либо новом generation.
Тогда: source_kind, generation_id и received_at сохраняются; повтор не создаёт новый broker fact,
а старое evidence не меняет принятое attribution без arbitration result.
Проверка: integration — два overlapping source прохода с общей account/trade identity; оракул —
durable реестр source passes (REQ-019): проходы с их source_kind/generation/outcome наблюдаются в
реестре, а не только в логах.

## AC-EDGE-008 — Stale и legacy provenance
REQ: REQ-019, REQ-020
Когда: событие приходит из stale generation либо legacy payload не содержит generation_id.
Тогда: stale событие может участвовать в dedup/recovery, но не даёт silent success и не применяет
старое attribution поверх нового; legacy событие получает явную отметку отсутствующего provenance
и не доказывает coverage.
Проверка: component/integration — reconnect, overlapping catch-up и payload без generation; исходы
проходов сверяются с durable реестром source passes (REQ-019).

## AC-DATA-001 — исходные значения до conversion
REQ: REQ-001, REQ-021, REQ-022
Когда: одна сделка поступает через live/GetTrades с price `123.456789012345678901` и quantity
`0.000000000000000001`; отдельно поля отсутствуют, пусты, содержат `bad` или явный `0`.
Тогда: durable raw сохраняет точные корректные значения и исходные строки; четыре остальных
состояния различимы. Невалидное/отсутствующее значение не становится нулём и не вызывает apply.
Проверка: adapter → intake → настоящий store → чтение после пересоздания сервисов; сравнить live
и GetTrades. Проверяется raw evidence, а не точность прежней float64 арифметики T-34.

## AC-DATA-002 — числовая совместимость replay и legacy
REQ: REQ-002, REQ-021, REQ-022
Когда: fact повторён как `1.0`/`1.00`, с новым generation, после restart; отдельно повторяется
с реально иной точной ценой, missing→zero и старым normalized payload без исходных полей.
Тогда: численно равные корректные значения совместимы, без нового broker fact/apply; изменение
содержимого не перезаписывает первый факт и фиксируется как conflict. Legacy явно помечен,
не объявлен точным raw и не получает повторный финансовый эффект; неоднозначность не скрывается.
Проверка: adapter/store/replay integration, независимые connections и чтение обеих версий payload.

## Уточнения существующих сценариев по review 2026-10-11

- AC-ERR-001: raw persistence failure A → apply A не вызывается; B получает отдельный intake.
  Apply error A после успешного intake также не лишает B durable intake из полученного batch.
- AC-HAPPY-002/AC-EDGE-006: одновременно live/catch-up/resolver используют общий attribution guard;
  external + robot evidence → conflict без нового apply; direct T-34 вызов не обходит raw решение.
- AC-HAPPY-002: incomplete catch-up не препятствует resolver другого fact; после 100 unresolved
  без evidence 101-й с доказанной связью обрабатывается последующими bounded проходами.
- AC-EDGE-007: после restart видны fact→G1 и fact→G2, один broker fact и прежний first_received_at.
  Наличие строк G1/G2 в реестре без связи с fact не проходит этот оракул.

## AC-DATA-003 — domain, storage и conversion границы
REQ: REQ-006, REQ-021, REQ-022
Когда: live и GetTrades получают facts с доказанным account/trade ID: quantity `-1`,
quantity `1e131072` (131073 целых цифры), quantity `1e-16384` (16384 дробных разряда),
отдельно price `1e400` при корректной quantity; рядом поступает обычный валидный fact.
Тогда: после restart доступны исходная строка, presence и причина отказа: negative quantity,
выход за SQL NUMERIC domain либо невозможность finite float64 conversion. Price `1e400` сохраняет
точный raw decimal, но не передаётся в T-34 как Infinity. Typed storage отказ не уничтожает raw
строковое evidence; не подставляются ноль или округлённая замена. Robot apply для этих facts
не вызывается даже при доказанной attribution; валидный сосед получает durable intake.
Проверка: adapter → реальный test store → restart/read → apply spy для live/GetTrades;
ожидаемые строки и причины заданы fixture, не вычислены production converter. Обычные допустимые
значения продолжают проверяться прежним T-34 financial oracle; lossless float64 не требуется.

## Дополнение AC-ERR-001 — mixed-account batch до intake
REQ: REQ-001, REQ-006, REQ-013
Когда: настоящий GetTrades adapter для A получает X с пустым/чужим account и Y с доказанным A,
стабильным trade ID и корректными числами; проверяются порядки X,Y и Y,X, затем replay/restart.
Тогда: X не получает подставленный A, raw insert и robot apply X отсутствуют; Y durable-сохранён
один раз. Отказ X наблюдаем, итог прохода incomplete/error и не подтверждает T-50 coverage.
Проверка начинается с fake AccountService ответа до ValidateTradeEvent, а не с готового TradeEvent
после адаптера. Тот же oracle проверяется на альтернативном recovery-входе. Transport/RPC failure
без полученного batch не выдаётся за обработанные строки; live сохраняет такой же account guard.
