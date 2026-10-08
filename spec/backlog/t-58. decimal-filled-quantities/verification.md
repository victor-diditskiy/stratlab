# Проверка спецификации t-58

<a id="SPEC-004"></a>
verification_id: SPEC-004
Статус: PASS — delta r4 согласована с plan r3
Дата: 2026-10-08
Входы: REQ/AC/CON r4; plan r3; delta COR-001/FIX-001 по SCR-58-013.
Проверяющий контекст: независимый reviewer `/root/t58_spec004`; автор нормативной правки verdict не выставлял.

Новых блокирующих findings по delta r4 нет. Live OrderStream failure отделён от T-50 catch-up source
failure и передаётся от production callback в `RobotProcess` fatal receiver, вызывающий существующий
`StopCancel`; обычное событие не доставляется. GetOrders использует T-50 AC-ERR-001 только для catch-up;
Place/T-69 typed seam не изменён. Plan task-3.1/VAL-INGRESS проверяет оба receiver пути; новая retry,
re-arm, readiness или net-position policy не вводится. Реализация callback → StopCancel остаётся
предстоящей работой task-3.1, этот SPEC подтверждает только готовность постановки.

Неблокирующее редакционное замечание: заголовок requirements.md показывал завершение этапа 00 после
создания AC r4. Исправлено на «ГОТОВО К РЕАЛИЗАЦИИ» после независимого PASS; нормативное содержание не
менялось, повторный 03 не требуется.

Проверка статическая, тесты и БД не запускались. Повторно просмотрены документы r4/plan r3, T-50/T-69
контракты и anchors live callback, factory/provider и `RobotProcess.StopCancel`; неизменённые связи
переиспользуют SPEC-001/002 evidence.

---

<a id="SPEC-003"></a>
verification_id: SPEC-003
Статус: ТРЕБУЕТ ДОРАБОТКИ
Дата: 2026-10-08
Входы: REQ/AC/CON r3; delta correction cycle 07 по владельцу Place validation receiver.
Проверяющий контекст: независимый reviewer context `/root/t58_spec003`.

## Результат независимой проверки delta r3

Найден SCR-58-013 — HIGH, пробел интеграционной постановки: T-58 plan связывает live и GetOrders validation
failure с T-50 AC-ERR-001, но T-50 контракт описывает только read/apply outcome catch-up Orders/Trades.
Production callback `RealOrderStreaming.eventCallback` получает live quantity validation error, однако
только логирует и отбрасывает его; catch-up coordinator получает исходы только от Orders/Trades catch-up.
Следовательно, invalid GetOrders может стать source failure и закрыть readiness helper, а invalid live event
не передаётся принимающему владельцу. AC-ERR-001 для live handoff в текущей постановке не имеет применимого
receiver contract.

Коррекция должна назвать согласованный production receiver и его безопасный observable fail-closed результат
без внесения новой retry/gate policy либо сузить live AC, если такой владелец не согласован. Затем task-3.1
и VAL-INGRESS должны проверять именно названную production boundary. Place seam проверен достаточно для
запуска T-58 без T-69 prerequisite: typed result должен быть перехвачен facade до обычного rejection/retry
пути, а durable resolver остаётся будущей интеграцией T-69.

Проверенные anchors: T-58 `plan.yaml` task-3.1/VAL-INGRESS, `acceptance_criteria.md` AC-ERR-001;
T-50 `acceptance_criteria.md` AC-ERR-001; `internal/trading_robot/order_stream/real_order_streaming.go`
callback; `internal/trading_robot/account_reconciler/coordinator.go`; `internal/di/robot_process.go`.
Использовано неизменённое evidence SPEC-001/002. Ревью статическое; тесты и БД не запускались.
До устранения SCR-58-013 task-3.1 остаётся PENDING. Независимые phase-1/phase-2 не затронуты.

---

<a id="SPEC-002"></a>
verification_id: SPEC-002
Статус: ГОТОВО К ПЛАНИРОВАНИЮ
Дата: 2026-10-07
Входы: REQ/AC/CON r2; delta по SCR-58-009–012 относительно SPEC-001 ниже.
Проверяющий контекст: новая независимая сессия; авторские правки r2 в этой сессии не выполнялись.

## Результат повторной проверки

Новых блокирующих findings нет. SCR-58-009–012 закрыты **на уровне постановки**;
исправление кода и выполнение runtime AC этим verdict не подтверждаются.

| Finding | Независимая оценка r2 |
|---|---|
| SCR-58-009 | ЗАКРЫТ: REQ-003, AC-ERR-001/002 и CON-005 требуют production callback/Executor/wrapper/DI до принимающего owner, typed failure и response-presence. Log-and-drop, строка Reason и fake будущего receiver явно недостаточны. Запрещён выход в legacy retryable path; до реальной интеграции AC остаются PENDING. |
| SCR-58-010 | ЗАКРЫТ: REQ-006, AC-EDGE-002 и CON-003 проверяют NULL против explicit 0 через materialization, независимый read, restart/recovery и replay. Default payload не становится evidence; legacy нули не переинтерпретируются. |
| SCR-58-011 | ЗАКРЫТ: AC-ERR-003/AC-COMP-001 и CON-004 задают общий representability validator, guard публичных writers, equivalent exponent fixtures, отказ до write и отдельную migration validation обоих столбцов. Конкретные пределы обоснованно оставлены этапу 04. |
| SCR-58-012 | ЗАКРЫТ: все 15 локальных Markdown-ссылок T-58 существуют; документы T-69/T-76 доступны. Строка, граф и пояснения backlog разделяют decimal, attempts и sizing; receiver seam обозначен как совместная контрактная интеграция. |

## Проверенные связи и evidence

- HEAD `08e679c397ca379c2b3c4dee48f415ae1809d177` совпадает с SPEC-001; staged изменений нет,
  текущий WIP документарный. Неизменённые identity/account/source guards и исходная карта покрытия
  REQ-001–006 используют evidence SPEC-001. Нормативные документы reviewer не изменял.
- Повторно прочитаны Place decoder/persistence/result (`executor/executor.go:196–341`),
  close retry (`position/facade.go:324`), live callback/decoder
  (`order_stream/real_order_streaming.go:45–139`), GetOrders adapter
  (`internal/di/robot_process.go:790–830`) и event DTO (`internal/events/types.go:115–160`).
  Пути первых трёх компонентов — относительно `internal/trading_robot/`.
  Текущие int64, zero-on-error и потеря typed failure подтверждают объём будущей работы,
  но больше не являются непокрытыми контрпримерами к AC r2.
- Проверены `internal/store/order_store.go:143–306`,
  `internal/store/order_identity_store.go:20,303–480`, локальные recovery-проекции
  `internal/trading_robot/position/book_recovery.go:309–350`, общий order apply
  `internal/trading_robot/position/order_apply.go:229` и `knownOrderFill` в `position/trade_apply.go:433`.
  CON-003/AC-EDGE-001 охватывают все три writer paths, раннее evidence, existing payload,
  независимое чтение, конкурентные interleavings и rollback без частичного commit.
- Stale oracle `internal/store/order_identity_store_test.go:146–149` сохраняет исходный payload
  после большего evidence. CON-003 прямо требует содержательно обновить его под новый max-контракт,
  сохранив legacy/source guards. Фактический запуск теста не выполнялся.
- Миграции `20260917000001_t34_trades_positions.sql:10` и
  `20261001000002_t63_broker_identity.sql:21` подтверждают исходный NUMERIC(20,6).
  `go.mod:21` фиксирует shopspring/decimal v1.4.0. Поддерживаемую версию PostgreSQL и точные
  числовые пределы должен зафиксировать план; доступ к БД для этого ревью не использовался.
- T-69 остаётся незавершённой зависимостью принимающего контракта, а не готовым runtime owner.
  CON-005 не разрешает признать T-58 завершённой без этой поставки. Совместное проектирование
  seam не требует полного завершения T-69 и не создаёт цикла ожидания целых задач.
  Политики retry/gate, Trade ledger и close sizing остаются вне T-58.

## Выход этапа 03

ГОТОВО К ПЛАНИРОВАНИЮ. На этапе 04 необходимо назначить владельцев проверок SQL atomicity,
optional round-trip, numeric boundaries/migration и реальной consumer-boundary интеграции;
указать принимающие контракты как prerequisites, не подменяя их fake-приёмкой.
Перед 04 требуется первое согласование перехода по task_flow §4; в текущем status его нет.

Baseline до записи отчёта и статуса: `/private/tmp/t58-spec002-20261007/`.
Проверки: статическая трассировка и локальные ссылки; тесты, сборка, БД, broker RPC и миграции
не запускались. Исторический SPEC-001 и авторский ответ сохранены ниже.

---

# Повторное ревью документации против кода: t-58

verification_id: SPEC-001
Статус: ТРЕБУЕТ ДОРАБОТКИ
Актуальность: исторический verdict для r1; текущий verdict r2 — SPEC-002 выше.
Findings ниже сохранены в исходном состоянии SPEC-001; их закрытие отражено в SPEC-002.
Дата: 2026-10-07
Входы: REQ/AC/CON r1; полная независимая проверка этапа 03, повторный проход после авторского proposal review.
Проверяющий контекст: session3, не автор проверяемых REQ/AC/CON.

Проверены все семь исходных Markdown-документов T-58, относящиеся к ним ingress/store/recovery/consumer
пути, миграции как исходный код, тестовые oracle, ссылки и запись задачи в backlog. Код и зависимости:
HEAD `08e679c397ca379c2b3c4dee48f415ae1809d177`, без Go WIP. Снимок документов до ревью:
`/private/tmp/t58-session3-review-20261007/input/`; рядом сохранён прочитанный backlog. WIP T-75 не затронут.
Нормативные документы не исправлялись reviewer-ом. Ниже различаются дефекты текущей реализации и пробелы
спецификации; наличие ещё не реализованного требования само по себе не блокирует планирование.

## Существенные findings

### SCR-58-009 — Приёмка ошибки заканчивается раньше реального consumer handoff

Приоритет: HIGH. Тип: пробел интеграционной приёмки и совместимости. Статус: OPEN.

Источники: REQ-003, CON-005, AC-ERR-001/002; `real_order_streaming.go:82,123`,
`executor/executor.go:196,215`, `position/facade.go:324`, `events/types.go:115`.
Пути указаны относительно `internal/trading_robot/`, кроме `internal/events/types.go`.

- Live: `validateAndConvertOrderState` возвращает error, но `RealOrderStreaming.eventCallback` только
  логирует ошибку и возвращается. `NewOrderStream` отдаёт канал только обычных событий. Отдельный
  `convertOrderState` вообще отбрасывает error. Добавление decimal validation в decoder само по себе
  не передаёт отказ владельцу reconciliation, как обещает proposal. AC допускает проверку одного converter.
- Place: `persistOrder`-ошибка превращается в `Critical` и строку `Reason`, а ошибка placer — в обычный
  `Success:false`. `ExecutionResult` не сохраняет typed field failure/response-presence; текущий close
  consumer повторяет RPC при обычном error или неcritical failure. T-69 ещё не встроена в этот путь.
  Нельзя считать факт возврата ошибки из нового helper доказательством передачи информации потребителю.

Контрпример: converter unit test получает ожидаемый typed error; production callback поглощает его.
Для Place fake-decoder различает ошибку поля и transport error, но следующий слой стирает это различие.
При неосторожном выводе field failure в общий error возможен уже существующий retry-путь facade.
Это риск будущей интеграции, а не утверждение, что сейчас decimal validation уже возвращает такую ошибку.

Минимальная коррекция: явно закрепить границу поставки T-58 — ошибка и факт ответа доходят до реального
вызывающего owner через production adapters/wrappers. Добавить component-проверку callback→receiver и
Executor→consumer boundary с сохранением типа/причины и отсутствием обычного quantity-события.
Указать совместимый промежуточный adapter либо обязательную зависимость подключения от контракта T-69;
fake будущего receiver не доказывает готовность runtime wiring.

Рекомендация: оставить реакцию gate/retry у T-50/T-73/T-69, а в T-58 доказать доставку ошибки до этой границы.
Не включать durable resolver или новую retry policy. Полноценная реакция на доставленный отказ проверяется
смежными задачами. Дополнительный объём относительно decoder-only проверки: production wiring и два
consumer-boundary сценария. Владелец: автор T-58 совместно с принимающими контрактами.

### SCR-58-010 — Отсутствие наблюдения не проверяется через materialization/read/recovery

Приоритет: MEDIUM. Тип: пробел приёмки принятого DEC-58-001. Статус: OPEN.

Источники: REQ-006, CON-003, AC-EDGE-001/002; `internal/store/order_store.go:166`,
`internal/store/order_identity_store.go:20,399,473`, `position/book_recovery.go:309,337`,
`position/trade_apply.go:433`, `position/order_apply.go:229`.

`CreateOrderRef` всегда формирует `Filled: &filled` из обязательного Decimal payload. Оба identity reader
используют `COALESCE(observed_filled_quantity,0)` и необязательность теряется в `KnownOrder`.
Local recovery синтезирует числовой BrokerOrder, а live/general apply всегда передаёт числовое evidence.
Поэтому исправить только optional ingress DTO недостаточно.

Контрпример: первый Place имеет absent quantity; converter сохраняет отсутствие, но materialization
создаёт нулевое observation. Другой обход: identity с SQL NULL читается как 0, и повторная передача этого
числа writer-у регистрирует наблюдение, которого брокер не сообщал. Семантика max над положительными
числами при этом проходит все проверки. AC-EDGE-001 упоминает новый absent identity, но его рестартный
оракул сформулирован как max semantics; AC-EDGE-002 ограничивает проверку converter/consumer DTO.

Минимальная коррекция: дополнить AC явной цепочкой absent → materialization → независимый read/restart
→ recovery/replay → evidence и парным explicit-zero случаем. Проверять SQL NULL против numeric 0 и
признак presence в read models, а не только числовой максимум. Уточнить, как числовой default payload
сосуществует с optional canonical observation, не объявляя default доказательством broker fill.
Конкретный pointer/NullDecimal/presence flag остаётся решением реализации.

Рекомендация: провести optional observation по всем read/write seams одного order, не добавляя вторую
систему fill. Legacy нули нельзя автоматически переклассифицировать в отсутствие без доказательств.
Полноценное решение совпадает с минимальным по scope; дополнительный объём — store/recovery oracle
и адаптация существующих DTO/readers, уже относящихся к T-58. Владелец: T-58.

### SCR-58-011 — Ограничение numeric domain не имеет отказной приёмки

Приоритет: MEDIUM. Тип: пробел полноты verification. Статус: OPEN.

CON-004 требует validation error до write для значения за пределами поддерживаемого numeric domain.
AC-HAPPY-001 проверяет семь дробных знаков, AC-ERR-001 — только malformed/negative input. Синтаксически
корректное положительное число за пределом storage domain не является ни одним из этих случаев.
Текущие adapters вызывают только `decimal.NewFromString`, а миграции
`20260917000001_t34_trades_positions.sql:10` и `20261001000002_t63_broker_identity.sql:21` задают scale 6.
Снятие fixed scale не делает диапазон SQL бесконечным.

Контрпример при будущей реализации: decoder принимает корректную decimal-строку вне выбранного SQL domain,
store отказывает уже при INSERT вместо обещанного validation failure до write; malformed/negative tests
и `0.1234567` проходят. Это непокрытая ветка контракта, а не результат выполненного SQL эксперимента.

Минимальная коррекция: назначить единый representability contract и добавить значения на границе/за
границей, включая exponent notation, с проверкой typed отказа до writer. Точные пределы можно определить
при планировании по поддерживаемой PostgreSQL/decimal версии; это не торговый шаг и не новый scope T-62.
Миграционная проверка на изолированной тестовой схеме должна доказать точность обоих столбцов и сохранение
старых значений. Рекомендация и полноценное решение совпадают: один validator и общие boundary fixtures,
без произвольного округления. Владелец: T-58.

### SCR-58-012 — Документальный комплект текущего worktree неполон после split

Приоритет: LOW. Тип: рассинхронизация документации/ссылок. Статус: OPEN.

`proposal.md` и `proposal_review.md` ссылаются на отсутствующие здесь T-69 proposal/review и T-76 proposal
(три broken links). `spec/upcoming_backlog.md:23` всё ещё называет T-58 `placement unknown` и направляет
на отсутствующий старый каталог; ниже приписывает ей durable attempts/retry. Это противоречит текущим
REQ и статусу, который утверждает, что backlog уже синхронизирован.

Следствие: восстановление по этому checkout даёт неверные владельцы/зависимости. Это не доказательство
отсутствия документов в других worktrees: соответствующие материалы ранее найдены в основном checkout.
Минимальное решение — адресно согласовать комплект/ссылки и запись T-58 с уже принятым разделением.
Полноценное — перенести актуальный согласованный dependency graph вместе с документами-владельцами;
массово заменять чужой backlog без сверки не требуется. Приёмка: ссылки разрешаются, T-69 владеет attempts,
T-76 — close sizing. Владелец: документация T-58/backlog, без изменения продуктовых решений.

## Повторная оценка прежних findings

| ID | Результат проверки постановки | Что подтверждено в текущем коде |
|---|---|---|
| SCR-58-005 | Place/live/GetOrders, negative/malformed и decimal DTO теперь явно входят в REQ/AC/CON. Уточнение scope принято; не переоткрывается как отсутствие этих требований. Consumer handoff остаётся отдельным SCR-58-009. | `real_order_streaming.go:108`, `robot_process.go:821`, `executor.go:328,341` сохраняют прежние усечения/zero-on-error; `events/types.go:122,157`, `shared.go:309` — int64. Реализация не завершена. |
| SCR-58-007 | REQ-004/005 и CON-003 задают max и атомарную согласованность; пробел нормативной цели закрыт. | `CreateOrderRef` вставляет исходный fill; при existing payload повышает evidence и возвращает без обновления row. `RecordEvidence` также не синхронизирует payload. `GetOrderByID/GetOrdersByPositionID` читают payload, `ListKnownOrders` накладывает max. |
| SCR-58-008 | Перенос в T-76 сохранён; не включать close sizing в T-58. | `book.go` по-прежнему использует order-based remaining; trade apply отдельно владеет позиционными агрегатами. Исправление sizing не доказано; ссылка на постановку отсутствует здесь — SCR-58-012. |
| DEC-58-001 | Решение принято, повторный вопрос пользователю не нужен. | Сквозное сохранение absence пока не обеспечено — SCR-58-010. |
| DEC-58-002 | Остаётся у reconciliation/gate owners. | Ошибку необходимо довести до owner, но выбор re-arm scope не делается этим review. |

Для SCR-58-007 недостаточно исправить только INSERT: AC-EDGE-001/CON-003 должны быть разложены в плане
на все действующие writers, в том числе `RecordEvidence`, повторный `CreateOrderRef` и fill update.
`order_apply.go:230` пишет evidence отдельным шагом до последующего fill write-through; после ошибки
следующего шага прямое чтение не должно нарушать принятый инвариант. Нужны rollback/fault и конкурентные
store проверки, а не только fake. `order_identity_store_test.go:146–149` сейчас явно ожидает неизменный
payload после большего observed fill: этот oracle требует содержательной актуализации под новый CON-003,
с сохранением legacy/source immutability и account isolation, а не ослабления до проверки одного reader.

## Полнота путей и границы вывода

- Все REQ-001–006 имеют ссылки из AC; точные положительные значения, перестановки и max покрыты целью
  критериев. Недостатки касаются доказательства реальных границ, перечисленного выше, а не отсутствия плана.
- Place: `OrderPlacer` → Executor decoder/persist → canonical identity + payload → ExecutionResult →
  facade. Live: protobuf → callback → provider queue → handler → PositionBook → evidence/ref/fill/state.
  GetOrders: brokerOrderReader → BrokerOrder → ReconcileFromOrders либо RestorePositions → общий apply
  или recovery helpers. Сопоставлены как внешние ответы, так и локальная синтетическая recovery-проекция.
- `BrokerOrder.FilledDecimal` уже спасает часть локального recovery от усечения; перевод только нового
  sidecar недостаточен: CON-002 требует единую точную representation без int64-дубля во всём пути.
- Account-scoped identity, OrderId-only live/recovery и source-scoped ExecId после T-74 сохраняются.
  Новое decimal поведение не должно обходить identity checks, создавать alias из operation ExecId или
  восстанавливать пока запрещённый missing-OrderId fallback. Это совместимость, не новая задача T-58.
- Текущие store max/transaction/legacy тесты изучены как oracle, не объявлены выполненными. Nil/empty,
  явный 0, отрицательное, malformed, дробное, replay, материализация, restart и ошибка consumer разобраны
  статически. SQL precision/migration, межсоединительная атомарность и runtime wiring не подтверждены запуском.
- Тесты/сборка/БД/broker RPC/миграции не запускались: для найденных контрпримеров достаточно исходников
  и явного отсутствия соответствующих acceptance scenarios. Доступ к основной БД не запрашивался.
- Не расширяются sizing/Trade ledger, retry/outcome, gate policy, units и финансовые агрегаты. Устаревшие
  комментарии/domain skills об int64 и fill как размере позиции не имеют приоритета над принятыми REQ.

## Итог

SPEC-001: ТРЕБУЕТ ДОРАБОТКИ. Перед планированием автору уточнить AC/CON по SCR-58-009–011 и восстановить
согласованность ссылок по SCR-58-012, затем передать delta на независимый 03. После успешного verdict —
обычное согласование перехода к планированию по task-flow. Это ревью не является приёмкой реализации.

## Авторский ответ на SPEC-001 — 2026-10-07

По явному поручению пользователя внесены доработки; этот раздел не является независимой проверкой.

| Finding | Внесённая коррекция | Состояние |
|---|---|---|
| SCR-58-009 | REQ-003; AC-ERR-001/002; CON-005: настоящий callback/Executor/DI до receiver, сохранение typed failure и response-presence, запрет legacy retryable handoff; совместный контракт без зависимости от полного завершения T-69 | Исправлено автором, ожидает SPEC-002 |
| SCR-58-010 | REQ-006; AC-EDGE-002; CON-003: absence/0 через SQL, materialization, независимый read и recovery/replay; numeric default не является evidence | Исправлено автором, ожидает SPEC-002 |
| SCR-58-011 | REQ-002; AC-ERR-003/AC-COMP-001; CON-004: единый storage domain, до-write guard, exponent/boundary fixtures и отдельная migration validation | Исправлено автором, ожидает SPEC-002 |
| SCR-58-012 | Восстановлены T-69/T-76 из основного checkout; запись, граф и текст backlog разделяют decimal T-58, attempts T-69 и sizing T-76 | Ссылки проверены автором; независимое закрытие ожидает SPEC-002 |

Дополнительно AC-EDGE-001/CON-003 охватывают все fill writers, concurrent/fault сценарии и отсутствие
частичного commit. REQ/AC/CON r2 согласованы по ссылкам. Код и runtime evidence не менялись.
