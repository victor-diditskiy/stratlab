# Требования: Внешние сделки и поздняя атрибуция (t-53)
Статус: спецификация проверена SPEC-006; реализация и runtime evidence — status.md
Ревизия: 8
Изменение r7 (2026-10-11): пользователь выбрал полноценное сохранение raw price/quantity до
преобразования T-34; REQ-021/022. Уточнены границы intake/apply, raw comparator и прогресс resolver
по SCR-T53-012…017; изменение не является подтверждением реализации или новым approval плана.
Изменение r6: по решению пользователя (2026-10-10, полноценное решение provenance в T-53) фиксация
проходов источника сделана персистентной: coordinator ведёт durable реестр source passes — REQ-019.
Изменение r5: generation-handoff решён пользователем (2026-10-10): `generation_id` дельты T-53 —
отдельное per-pass понятие provenance, независимое от поколений RECON-REQ-005/006 (REQ-017, CON-011).
Изменение r4: по finding F-005 независимого SPEC-003 provenance попыток зафиксирован аддитивным;
различие source_kind/generation_id само по себе не является content/provenance conflict (REQ-017).
Декларация handoff убрана из нормативного текста в открытые вопросы (F-006, редакционное).
Изменение r3: F-002 закрыт минимальным disposition contract; F-003 детализирован account-scoped generation/provenance для live/catch-up/replay. Сохраняются решения r2 о concurrent resolver, logging partial/unknown outcomes и границе T-79.

## Результат и scope

Trade stream и recovery сохраняют каждый брокерский trade как account-level факт до атрибуции. Факты
с неопределённым владельцем остаются доступными для безопасной поздней атрибуции и account-level
сверки; только доказанная атрибуция разрешает эффект в robot PositionBook.

Вне scope: повтор account-scoped migration/identity T-63; order status и terminal cleanup T-65;
комиссии и financial net PnL T-77; net-position gate T-73; автоматическое распределение external trades,
корректирующие заявки и универсальный accounting ledger.

## Владение и границы контрактов

T-53 task-local требования описывают новую дельту raw intake, quarantine, late attribution,
resolver arbitration и диагностику partial/unknown apply outcomes. Статус публикации r01 в T-80
противоречив: маркер INTEGRATED не отменяет «кандидат, не опубликован» в самих редакциях.
До подтверждённой передачи нормы все ссылки на r01 и их ID в документах T-53 — навигация по
кандидатам, а не замена действующих источников. Для сохраняемых обязанностей действует таблица ниже.

| Домен / handoff | Действующий источник до публикации r01 | Сохраняемая обязанность |
|---|---|---|
| identity: account, known-trade replay | [T-63 requirements](../t-63.%20account-identity-scoping/requirements.md), REQ-INV-001, REQ-DATA-009, REQ-SEC-001; [broker identity](../../../docs/robot/broker-id-contract.md) | Доказанный account, canonical identity, отказ при конфликте; raw comparator отдельно REQ-002/021/022 |
| trade-accounting: known-trade apply | [T-34 requirements](../../archive/t-34.%20trade-stream-metrics/requirements.md), разделы «Резюме задачи» и «Уточнения»; [PositionBook](../../../docs/robot/position-book.md) | Единственный автор fills/VWAP/gross PnL, прежняя арифметика и replay semantics |
| order-management: order evidence | [broker identity](../../../docs/robot/broker-id-contract.md); [order management](../../../docs/robot/order-management.md) | Typed order identity и account-scoped evidence; order state не заменяет trade fact |
| account-reconciliation: coverage | [T-50 requirements](../../t-50.%20net-position-reconciliation/requirements.md), REQ-002/003/004 | Ошибка/неполнота не success; per-order fill predicate неизменен |
| position-lifecycle: robot effects | [PositionBook](../../../docs/robot/position-book.md); T-34 requirements выше | Существующий apply owner, без второго автора позиции |
| observability: сигналы | [observability](../../../docs/robot/observability.md); task-local REQ-010/016/019 | Раздельные outcomes и bounded labels; диагностика не доказывает recovery |

Исходники для проверки фактического поведения: `internal/store/finam_trade.go`,
`internal/trading_robot/position/trade_apply.go`, `trade_recovery.go` в том же каталоге,
`internal/di/robot_process.go`. Код — evidence реализации, не разрешение ослаблять требования.
Непокрытая опубликованным контрактом raw-дельта сохраняется в REQ/AC/CON T-53; публикация
всего T-80 не является предпосылкой T-53.

REQ-001/003 являются новой дельтой относительно `TRADES-REQ-001`: исходный код до T-53 не сохранял
неатрибутированный факт как account-level raw fact. Это `CODE_DIFF`, который должен быть закрыт
реализацией и отдельным evidence. Текущий прогресс закрытия — status.md; наличие требования не является runtime-доказательством.

## Требования

- REQ-001: Каждый полученный брокерский trade сохраняется в account scope до попытки определить robot
  или position. Сохранённый факт содержит account и стабильный broker trade ID, instrument identity,
  broker order identity когда она есть, side, точные quantity, price, broker transaction time, первый
  durable receive time, source generation и версию нормализованного payload — достаточно для проверки,
  поздней атрибуции и воспроизведения.
- REQ-002: Raw ledger сохраняет ключ `(account, broker trade ID)` и запрет перезаписи первого
  факта. Это применение account isolation T-63, а не перенос known-trade comparator целиком:
  raw fact не требует ещё неизвестных robot/position/run и canonical order identity. Совместимость
  raw повтора определяется broker instrument/side/order reference/time и price/quantity по REQ-021/022.
  Два корректных decimal сравниваются по значению (1.0 = 1.00), исходное представление остаётся
  audit evidence. Различие generation/source pass не является content conflict. При противоречии
  первый факт сохраняется, conflict evidence фиксируется без robot apply. Canonical parent/identity
  guards T-63 применяются отдельно при handoff в known-trade T-34, не до raw intake.
- REQ-003: Факт, который пока нельзя связать с robot position, сохраняется без robot-level эффекта.
  Противоречивые order, account или comment evidence не разрешают угадывание владельца или перенос уже
  применённого факта между позициями.
- REQ-004: Attribution status различает unresolved, attributed, external и conflict. При отсутствии
  достаточного evidence новый факт получает unresolved. Совместимое evidence может перевести его в
  attributed; противоречивое evidence переводит факт в conflict. Возраст не меняет status.
- REQ-005: Late resolver потребляет account-scoped identity/evidence по `IDENTITY-REQ-005/006` и
  `ORDERS-REQ-006`; comment может участвовать только как проверяемое evidence и не переопределяет
  противоречащую canonical identity. Новая дельта T-53 — момент и результат поздней attribution,
  а не повторная реализация identity lookup.
- REQ-006: Live stream, account catch-up и последующий replay используют одинаковую семантику сохранения,
  arbitration и применения. Результат отдельно показывает полноту durable account intake, состояние
  attribution и coverage известных robot fills. Unresolved fact может быть durable-intaken, но не может
  считаться attributed или доказывать fill coverage. Существующий per-order completeness contract T-50
  сохраняется: raw intake не превращает его incomplete outcome в success и не меняет его критерии.
  Ошибка одного fact не должна молча прекращать попытку обработки следующих независимых facts. Эта
  per-fact error isolation — часть новой task-local дельты raw intake и не изменяет действующее
  поведение T-34 recovery (кандидат `TRADES-REQ-007` — навигация), по которому текущий recovery завершает проход
  по ordinary error (`internal/trading_robot/position/trade_recovery.go:232-233`); граница: новый
  raw ledger вводит изоляцию ошибок для своих попыток обработки, действующий trade-accounting
  контракт не переписывается.
- REQ-007: Robot-level fill, VWAP, gross PnL и PositionBook обновляются только для доказанно
  атрибутированного нового факта. Совместимый повтор после уже зафиксированного T-34 apply подчиняется
  сохраняемым нормам T-63/T-34 из таблицы источников (навигация: кандидаты
  `IDENTITY-REQ-009` и `TRADES-REQ-002`)
  и не переопределяется T-53. T-53 не обещает атомарность между сохранением attribution и эффектом
  PositionBook при падении процесса между этими шагами; строгая crash-safe гарантия относится к
  отдельной T-79.
- REQ-008: Account-level trade facts, включая external/unresolved, доступны downstream lifecycle и
  net-position reconciliation. T-53 предоставляет факты; lifecycle принадлежит T-52, а сверка и gate —
  T-73.
- REQ-009: Fact хранит неизменный момент первого durable intake отдельно от broker transaction time.
  Возраст facts в unresolved/conflict quarantine считается от первого durable intake; replay, неудачный
  resolver и повторный catch-up не сбрасывают его. При выходе из quarantine сохраняется время и полная
  attribution latency; позднее contradictory evidence сохраняет первоначальную историю.
- REQ-010: Оператор может определить состояние quarantine, его возраст, причину отсутствия robot apply
  и результат поздней attribution. Порог ожидания может выдавать alert/overdue indication, но не
  переводит факт в другое attribution status. Идентификаторы broker не используются как metric labels.
- REQ-011: External означает подтверждённое отсутствие robot attribution. Его можно установить только
  по авторитетному source evidence или явному disposition с обязательными `source`, `actor`, `time`
  и `reason`. Отсутствие order/comment, истечение времени или пустой catch-up результат недостаточны.
  Минимальный contract не задаёт ролевую модель; disposition и audit record должны быть account-scoped,
  идемпотентны по стабильному disposition key, а конфликтующее решение не заменяет ранее сохранённое.
  Несовместимое позднее robot evidence после external disposition переводит факт в conflict до
  аудированного разрешения.
- REQ-012: Неизвестный исход placement не разрешается только по времени или агрегатному net snapshot.
  Attempt evidence T-69 используется, когда доступно; до этого факт остаётся неразрешённым.
- REQ-013: T-53 использует завершённые account-scoped keys, identity и replay contracts
  T-63 из таблицы источников (кандидат `identity/r01` — навигация) без дублирования миграции и без ослабления отказа при конфликте. Любое изменение
  identity semantics требует отдельной дельты владельца `identity`.
- REQ-014: Фактические комиссии, их распределение и financial net PnL не входят в T-53 и не меняют
  смысл gross PnL; ими владеет T-77.
- REQ-015: Параллельные resolver для одного account/trade fact не могут независимо зафиксировать
  несовместимые attribution или запустить два concurrent robot apply. Решение арбитрируется атомарно
  в account/trade scope. Проигравший обработчик перечитывает сохранённый результат; совместимый
  результат считается повтором, несовместимое evidence фиксируется как conflict и не применяется.
- REQ-016: Для обнаружимых partial и unknown outcomes между durable attribution и T-34 apply система
  пишет структурированные логи начала/результата apply, отказа или неизвестного исхода, повторного
  recovery и обнаруженного расхождения. Логи содержат correlation keys и stage/outcome, но не полный raw
  payload; broker IDs допустимы в логах и запрещены в metric labels. Логирование помогает диагностике,
  но не заменяет durable apply/recovery гарантию T-79.
- REQ-017: Каждый raw fact и каждая попытка обработки получают provenance `source_kind` (`live`,
  `catch-up` или `replay`) и account-scoped `generation_id`, сформированный локальным coordinator.
  Provenance сохраняется вместе с durable fact и не заменяет account/trade identity или broker trade ID.
  `received_at`, broker transaction time и generation являются разными полями. Provenance попыток
  обработки фиксируется аддитивно: различие `source_kind`/`generation_id` между попытками одного
  факта само по себе не является content/provenance conflict — конфликт означает противоречие
  identity или содержимого (REQ-018, AC-EDGE-007). По решению пользователя (r5) этот `generation_id`
  — отдельное per-pass понятие provenance локального coordinator, независимое от поколений
  координатора account catch-up (`account-reconciliation/r01`, `RECON-REQ-005/006`); связывание
  не требуется (см. «Решения и открытые вопросы»).
- REQ-018: Catch-up/replay сохраняют связь с generation, в рамках которого они выполнялись. Новый
  generation не делает старый fact новым broker fact и не разрешает старому evidence молча изменить
  уже принятое attribution. Повторное событие с той же account/trade identity проходит identity
  arbitration; конфликт provenance или содержимого остаётся диагностируемым conflict.
- REQ-019: Overlapping generations и reconnect не дают silent success: coordinator фиксирует источник,
  generation и outcome каждого прохода. Фиксация персистентна (r6): coordinator ведёт durable реестр
  source passes — account, source_kind, generation_id, границы и outcome каждого прохода — доступный
  отчёту и проверке; логи не являются единственным носителем этой фиксации. Stale generation может быть
  прочитан для дедупликации и восстановления, но не применяет более старое attribution поверх нового
  без явного arbitration result.
- REQ-020: Legacy event без generation не получает выдуманный идентификатор. Он принимается только по
  явно заданному compatibility policy, помечается отсутствующим provenance и не доказывает полноту
  live/catch-up/replay coverage.

## Уточнения исполнения принятых требований

- REQ-001/003/006: ошибка raw persistence или content conflict запрещает attribution/apply именно
  этого fact; независимые facts продолжают получать попытку durable intake. Ошибка T-34 apply раннего
  fact не должна лишать intake хвост уже полученного batch; stop-on-error старого apply сохраняется.
  Intake outcome, attribution и T-50 coverage остаются разными результатами.
- REQ-004/006/011/015: live/catch-up/replay и late resolver соблюдают одно durable attribution
  решение; external/conflict не обходятся прямым ApplyTrade. T-34 остаётся владельцем robot effect.
- REQ-005/006: обработка raw pending не зависит от успешного T-50 coverage. Новое доказанное evidence
  может разрешить сохранённый fact без нового broker event, включая restart; ограниченный batch
  resolver не должен навсегда оставлять готовый хвост за старыми facts без evidence.
- REQ-017: source pass ledger не заменяет аддитивную связь каждого fact с его попытками/pass.
  После restart видны оба участия live G1/catch-up G2 при одном broker fact и неизменном intake time.

## REQ-021 — исходная точность и присутствие raw price/quantity

При доказанном account scope и стабильном broker trade ID live и GetTrades сохраняют исходные
price/quantity до преобразования в прежний TradeEvent/T-34: наличие поля, исходную строку и исход
разбора. Отсутствующее поле, пустая строка, невалидная строка и явно переданный ноль различаются.
Корректный decimal сохраняется без float64/IntPart/округления; исходная строка остаётся evidence.
Повтор не создаёт второй broker fact; численно равные корректные представления совместимы.
Отсутствующее/невалидное значение не приравнивается к корректному нулю и не исправляется молча
последующим конфликтующим сообщением. Первое evidence и факт конфликта остаются доступны аудиту.

## REQ-022 — валидация raw и совместимость финансового apply

Ошибка разбора/presence или domain validation остаётся диагностируемым raw fact без robot apply;
она не обрывает обработку независимых facts. Состояние валидности чисел отделено от attribution:
само по себе наличие robot evidence не делает невалидный raw факт применимым. Нулевое значение
сохраняется как явный ноль; допустимость для apply проверяется отдельно существующими domain guards.

Для валидного факта совместимое представление T-34 строится только после durable intake и
доказанного attribution. Прежняя float64 арифметика финансового apply не изменяется этой задачей:
потенциальная потеря точности на этой границе не меняет исходное raw evidence. Если преобразование
невозможно (например, переполнение), отказ наблюдаем и не выдаётся за успешный apply.

Исторический нормализованный payload без исходных строк/presence не получает выдуманную точность:
он помечается как legacy-normalized и не доказывает raw completeness. Он не создаёт второй
финансовый эффект при replay. Различие версии payload само по себе не является broker correction;
сопоставление возможно только при доказанной совместимости, иначе явный unresolved/conflict.
Обратная совместимость требует явного чтения старой версии и теста, без автоматического
пересчёта прежнего gross PnL. Комиссии/allocation/net PnL остаются T-77.

## Решения и открытые вопросы

- Решение пользователя: разделить attribution status и возраст. Возраст старейшего unresolved fact
  наблюдаем независимо, может запускать alert/overdue indication, но не подтверждает внешнее
  происхождение. External требует положительного source evidence либо аудированного operator disposition.
- Решение пользователя (2026-10-10, сняло открытый handoff, подтверждённый SPEC-003): `generation_id`
  дельты T-53 (REQ-017, CON-011) — отдельное per-pass понятие provenance, независимое от поколений
  координатора account catch-up (`RECON-REQ-005/006`, `account-reconciliation/r01`): RECON-поколения
  обслуживают staleness-проверку account-кадров и имеют другой жизненный цикл; связывание не требуется.
  Дельта к account-reconciliation контракту не нужна.
- Решение пользователя (2026-10-10, полноценное решение provenance в T-53): фиксация проходов
  персистентна — durable реестр source passes (REQ-019), а не только логи; реестр создаётся миграцией
  phase-1 и заполняется coordinator'ом (task-2.2).

- 2026-10-11: решение пользователя «применяй полноценное решение, уточни требования» закрывает
  выбор SCR-T53-015: lossless raw до converter, прежняя T-34 арифметика сохраняется.

## Уточнения r8 по SPEC-005

REQ-006: изоляция независимых facts начинается с уже полученного ответа broker adapter, до
batch validation/conversion. Для GetTrades(A) строка с отсутствующим/чужим account отклоняется
без подстановки A и без raw/robot effects; другая доказанная строка A получает отдельный durable
intake независимо от порядка строк. Частичный результат и отказ наблюдаемы, общий проход
не объявляется complete. Это не разрешает приём facts с недоказанным account и не ослабляет T-50.

REQ-022: исходная строка и причина domain/storage/conversion отказа сохраняются даже когда
значение нельзя поместить в typed NUMERIC колонку. Нельзя требовать успешной записи невалидного
decimal в эту колонку как условия сохранения evidence. SQL-domain overflow и float64 overflow —
разные исходы; ни один не разрешает zero substitution или robot apply. Представление evidence
выбирается при реализации, без изменения прежней финансовой арифметики T-34.
