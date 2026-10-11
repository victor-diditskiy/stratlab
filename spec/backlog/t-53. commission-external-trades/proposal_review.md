# Ревью T-53: постановка, реализация и межзадачные границы

Дата: 2026-10-11. Режим: spec-code-review, анализ и однозначные уточнения документов.

## Вывод

Текущий результат **не готов к приёмке**. Реализация имеется в незакоммиченном WIP основного
checkout и по поручению пользователя перенесена в текущий worktree (36 файлов, побайтовое
совпадение проверено). Обнаружены нарушения уже принятых REQ/AC/CON ; решение об исходной точности raw facts принято, но ещё не реализовано.
SCR-T53-018 закрыт последующим решением пользователя: T-77 — единый владелец, T-81 удалена по запросу пользователя как дубликат.
Упоминания прежнего разделения ниже сохранены как история review.
Наличие кода, checkpoints и исторического SPEC-004 не означает runtime PASS.

Прямой review не запускает этап 05/07 и не является независимым этапом 03. Код не исправлялся,
миграции и тесты не запускались. Перенос кода — отдельное поручение пользователя в этом треде.

## Область и evidence

- Прочитаны все 14 документов T-53: task/proposal, REQ/AC/CON, plan, status, proposal_review,
  verification, fixes-and-updates и четыре checkpoints. Старые решения сохранены ниже.
- База обоих checkout: `b6cecce439f127894cab243e1c6f4942446ee539`. В начале review локальный
  runtime был без T-53, поэтому первоначальная оценка отсутствия кода относилась только к worktree.
  После указания пользователя исследован реальный WIP основного checkout, включая untracked.
- Снимок 35 исходников/тестов/миграций основного checkout и документов до уточнения: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t53-spec-review-20261011-ywl8f8rv`.
  Полный снимок перенесённых 36 файлов и исходных локальных версий: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t53-code-transfer-w70obdll`.
  Все пути к коду ниже относительны корню; номера строк относятся к перенесённому WIP.
- Источники контрактов: `spec/contracts/README.md`, `maintenance.md`, `identity/r01.md`
  (REQ/AC-009), `trade-accounting/r01.md` (REQ-001/002/007/008, L-001/L-006),
  ссылки REQ/AC/CON T-53 на position-lifecycle/account-reconciliation/order-management.
  Карта помечает r01 кандидатами: review не объявляет их опубликованными и сохраняет
  прежние владельцы `docs/robot/broker-id-contract.md` и task-local нормы по переходному правилу.
- CodeGraph использован для основного checkout; отсутствующие в выводе участки прочитаны адресно.
  GoLand MCP недоступен. Изучение тестов — статическое; результаты выполнения не заявляются.

Сокращения путей в findings: `order_stream/`, `position/`, `raw_intake/` и
`attribution/` находятся в `internal/trading_robot/`; `finam_raw_trade.go` — в
`internal/store/`; `real_trade_streaming.go` — в `internal/trading_robot/order_stream/`.

## Карта требований и путей

| Требования | Реальный путь / место обеспечения | Проверка и результат |
|---|---|---|
| REQ-001/003/006, CON-002 | live `TradeStreamHandler.SendTrade` → Gateway/Service.Intake → RawTradeStore → T-34; catch-up `reconcileFromTrades` | SCR-T53-012: отказ intake не блокирует apply; ошибка раннего apply обрывает intake хвоста |
| REQ-004/005/007/011/015 | LateResolver → CAS+history → PositionBook.ApplyTrade; live/catch-up идут в ApplyTrade непосредственно | SCR-T53-013: единая проверка attribution обходится |
| REQ-005/006/012, AC-HAPPY-002 | catch-up → ResolvePending → UnresolvedFacts LIMIT → ResolveAttributionEvidence | SCR-T53-014: success-only запуск и голодание хвоста |
| REQ-001, payload version, price/quantity | AccountTrade → convertTrade → TradeEvent → newRawTradeFact | SCR-T53-015: исходные precision/presence уже потеряны |
| REQ-017/018/019/020 | Coordinator source passes + InsertRawTrade replay | SCR-T53-016: реестр проходов не хранит связь каждого повторного fact с проходом |
| REQ-002/013, CON-001 | raw SQL comparator и отдельный canonical TradeStore.InsertOutcome | SCR-T53-017: области raw/known comparator нельзя объявить одинаковыми |
| REQ-008/014 | account raw reads → T-52/T-73/T-76; финансовый слой T-81 | SCR-T53-018: пересечение T-77/T-81; downstream completeness не доказана raw presence |
| REQ-009/010/016 | immutable first_received_at, quarantine/report, partial/unknown logs | Есть код и тестовые сценарии; runtime evidence отсутствует. Логи не закрывают T-79 |
| Shutdown / CON-011 | Finish WithoutCancel/Background → source-pass store | SCR-T53-020: нет локального deadline для диагностической записи |

## Границы соседних задач

| Задача / источник | Владелец результата | Граница T-53 и зависимость |
|---|---|---|
| T-34, `spec/archive/t-34. trade-stream-metrics/` | Known fills, VWAP/gross PnL, финансовый apply | Использовать существующий apply после raw/attribution guards; его ownership не разрешает обход guards |
| T-63, `spec/backlog/t-63. account-identity-scoping/`, identity contract | Account scope, typed O/E, canonical known-order/trade identity | Предпосылка raw account keys; parent checks known facts нельзя требовать от unresolved raw факта |
| T-50, `spec/t-50. net-position-reconciliation/` | Read/catch-up coordinator, per-order coverage | Raw intake и resolver не должны ослаблять incomplete. Generation T-53 остаётся отдельным per-pass provenance, решение не переоткрывается |
| T-65, `spec/t-65. close-order-stream-race/final-verification.md` | Position ordering/terminal cleanup | Результат уже интегрирован; старые фразы T-53 о task-1.1 IN_PROGRESS устарели. T-53 использует ordering T-34 apply, не закрывает позицию самостоятельно |
| T-69, `spec/backlog/t-69. durable-placement-attempts/` | Attempt identity/outcome и безопасный retry | Evidence опционален до доступности; без него unresolved. T-53 не создаёт второй placement resolver |
| T-78, `spec/backlog/t-78. account-order-ledger/proposal.md` | Durable order observations | Дополнительное order evidence; raw trade intake не зависит от готовности T-78. Слово apply у T-78 уточнено как handoff T-34 |
| T-79, `spec/backlog/t-79. crash-safe-trade-application/proposal.md` | Durable intent/receipt и crash-safe attribution/apply recovery | Принятое исключение сохранено. Обычный обход external/conflict или отказ intake без crash — дефект T-53, не T-79 |
| T-52, `spec/backlog/t-52. account-position-lifecycle/proposal.md` | Derived lifecycle/cross-zero и incomplete history | Потребляет raw факты, а не выдаёт их наличие за полноту broker history; не требует комиссий |
| T-73, `spec/backlog/t-73. net-position-reconciliation/proposal.md` | Net-position state/gate/watermark | Отдельная сверка, не financial net PnL; не часть приёмки реализации T-53 |
| T-76, `spec/backlog/t-76. trade-derived-close-sizing/proposal.md` | Trade-derived close-size и достаточность snapshot | T-53 предоставляет факты/attribution/диагностику. T-76 сам обязан определить достаточное evidence; successful pass T-53 не доказывает отсутствие пропусков до intake |
| T-58 / T-62 / T-59 | Decimal order quantities / units / risk reservations | T-58 не исправляет float64 TradeEvent.Price и presence trade size; T-53 не владеет units или reservation accounting |
| T-41 | Transport lifecycle/reconnect | T-53 не подменяет transport generation своим per-pass ID и не обещает сохранение ещё не доставленного из очереди события |
| T-77 и T-81 | Отдельные задачи по явному решению пользователя | Сходный финансовый scope не устранён переименованием; см. SCR-T53-018 |

## Замечания

### SCR-T53-012 — durable intake не является барьером финансового эффекта

Тип: подтверждённое статическим чтением противоречие реализации REQ-001/003/006 и CON-002.
Приоритет: высокий; уверенность высокая. Это не перенос ответственности в T-79.

Доказательство: `order_stream/trade_stream_handler.go:78–81` игнорирует IntakeLive error;
`position/trade_recovery.go:256–259` делает то же. Вторая часть: `:275` прекращает цикл
после ordinary apply error, не пытаясь сохранить последующие trades полученного batch.
`order_stream/trade_stream_intake_test.go:85` явно ожидает apply после ошибки intake.
В source pass outcome (`trade_recovery.go:184–195`) ошибки intake также не отражаются отдельно.

Контрпример: raw INSERT A отказал, canonical INSERT A успешен → robot effect без durable raw A.
Либо raw A успешен, apply A отказал, raw B из уже полученного batch даже не вызван.
При продолжении ошибки первого события хвост может не попадать в ledger на каждом повторе.

Простое достаточное решение: успешный intake/replay — prerequisite apply именно этого fact;
ошибка не запрещает попытки intake других фактов. Обработать raw batch до stop-on-error apply
или обеспечить эквивалентное независимое сохранение хвоста. Разделить intake outcome и T-50 coverage.
Полноценное: отдельный durable intake worker с очередью обработки; необязательный дополнительный
объём, если существующие два прохода достаточно закрывают критерии.
Рекомендация: простой вариант; владелец T-53, task-2.1. AC-ERR-001/VAL-INTAKE уточнены.
Статус: документы уточнены, дефект кода и противоположный тестовый oracle НЕ исправлены.

### SCR-T53-013 — live/catch-up обходят сохранённое attribution решение

Тип: дефект реализации единого контракта REQ-004/006/011/015. Приоритет высокий;
уверенность высокая по достижимому пути, конкурентное исполнение не запускалось.

Доказательство: handler и recovery вызывают T-34 ApplyTrade напрямую. Raw store возвращает replay
без проверки attribution status (`finam_raw_trade.go:243–268`); Service.Intake не выполняет CAS.
CAS есть только у LateResolver (`late_resolver.go:258–268`).
Контрпример: raw fact уже external по disposition; приходит совместимый broker replay с появившимся
order evidence. Raw replay проходит, direct ApplyTrade может записать canonical fill и изменить книгу,
не переведя external в conflict. Даже обычный известный live trade может примениться, оставшись
raw unresolved до последующего resolver. Конкурентные live/resolver не имеют общего raw gate.

Простое решение: все live/catch-up/replay paths проверяют единое durable attribution решение перед
handoff T-34; external/conflict не получают direct apply. Старый T-34 остаётся владельцем эффекта.
Полноценное: добавить durable receipt/recovery — это T-79 и не требуется для закрытия обычного обхода.
Владелец T-53, task-2.1/3.2/4.2. Проверка: external + новый robot evidence → conflict без нового apply;
live против resolver → один совместимый победитель, никакого переноса владельца.
Статус: граница уточнена, реализация не исправлена.

### SCR-T53-014 — нет прогресса late resolver при неполном catch-up и длинной очереди

Тип: дефект реализации и неполная приёмка liveness. Приоритет высокий, уверенность высокая.
Доказательства: `trade_recovery.go:284–296` возвращает refusal до ResolvePending;
`attribution.go:144–147` выбирает только первые unresolved с LIMIT; raw store сортирует
`first_received_at,id` (`finam_raw_trade.go:364–379`). Production limit — 100.

Контрпримеры: одна постоянно неатрибутируемая внешняя сделка не даёт завершить catch-up и запустить
resolver для других raw facts. При успешном проходе первые 100 старых facts без evidence остаются
unresolved, а 101-й с достаточным evidence не рассматривается при следующих одинаковых выборках.
После restart late facts за пределами broker lookback также нуждаются в обходе raw ledger.

Простое решение: независимый bounded запуск resolver, не требующий T-50 success, и справедливое
продвижение по raw очереди (стабильный cursor/эквивалент). Ошибка resolver не превращает T-50
incomplete в complete. Полноценное: evidence-driven scheduling с persisted retry metadata;
дополнительные схема/планировщик, не обязательные для базового прогресса.
Владелец T-53, task-3.2. AC-HAPPY-002/VAL-RESOLVER уточнены тестами без нового broker event,
с incomplete catch-up и 101 facts. Статус: уточнено; код не исправлен.

### SCR-T53-015 — исходные price/quantity теряются перед raw intake

Тип: противоречие обещания точных raw данных и границы адаптера. Высокий приоритет для
достоверности ledger; уверенность высокая, финансовый инцидент не утверждается.
Доказательство: `real_trade_streaming.go:116–127` price decimal→float64, missing/invalid size→0;
`raw_intake.go:newRawTradeFact` выполняет decimal.NewFromFloat и сериализует уже преобразованный
TradeEvent. Live и GetTrades используют этот converter. Тесты Minimal_AndNil ожидают нули.

Контрпример: missing size и явный ноль неразличимы; исходная высокоточная цена не восстанавливается
из float64; два broker значения могут схлопнуться. NUMERIC колонка не возвращает утраченную информацию.
Простое решение: явно ограничить scope нормализованным TradeEvent, отказаться от исходных precision/
presence гарантий и предупредить downstream. Это изменение обещанного результата, не редакционная правка.
Полноценное: сохранить исходные строки, presence и parse outcome до conversion; корректные значения
хранить decimal, невалидные факты диагностировать без apply. Затронуты оба адаптера, payload/schema,
raw validation, replay и тесты; перевод всей T-34 арифметики на decimal не обязателен.
Рекомендация: полноценный raw путь при неизменном T-34 financial apply. Владелец T-53, boundary с T-81.
Проверки: missing/empty/invalid/zero, высокая точность, 1.0=1.00, restart/replay, live/GetTrades equivalence.
Статус: **решение принято 2026-10-11** — полноценный raw путь. REQ-021/022, AC-DATA-001/002,
CON-012 и план r3 уточнены; реализация не изменена, независимый 03 по дельте не выполнен.

### SCR-T53-016 — source-pass ledger не доказывает provenance каждого replay

Тип: дефект реализации REQ-017, не новое требование к RECON generation. Приоритет средний,
уверенность высокая по схеме/SQL.
Доказательство: `InsertRawTrade:220–237` INSERT ON CONFLICT DO NOTHING; comparator replay только
читает строку. `finam_raw_source_passes` содержит pass, но не связь broker_trade_id ↔ попытка/pass.

Контрпример: fact впервые получен live G1, повторён catch-up G2. В fact остаётся G1; реестр доказывает
наличие прохода G2, но не участие данного fact. После restart восстановить эту связь нельзя.
Простое решение: аддитивные fact-pass observations без изменения первого fact/first_received_at.
Полноценное: журнал всех processing attempts/outcomes; нужен только в согласованном объёме provenance,
не durable apply receipts T-79. Это реализация уже принятого REQ-017, а не повторный выбор generation.
Владелец T-53, task-2.2. Проверка: перечитать после restart обе связи G1/G2 для одного trade,
при одном broker fact и неизменном first_received_at. Статус: оракул уточнён; код не исправлен.

### SCR-T53-017 — raw replay нельзя делегировать known-trade comparator целиком

Тип: противоречие постановки на границе T-63/T-53, средний приоритет; высокая уверенность.
IDENTITY-REQ-009 требует position/robot/run и canonical order identity, отсутствующие у unresolved
raw fact. REQ-002 говорил «как есть», хотя R1 прямо требует сохранить факт без этих родителей.
Фактический raw comparator (`finam_raw_trade.go:246–250`) сравнивает другой набор: raw order id,
payload version/jsonb. Нельзя считать покрытие canonical replay доказательством raw replay.

Простое решение: отдельно описать task-local comparator исходного raw fact, сохранив account/trade
key и запрет перезаписи; проверять canonical identity при handoff владельцу known facts.
Полноценное: единый versioned identity envelope для raw/order/known ledgers — больший объём,
не требуется ради приёмки T-53. Точная equivalence raw полей зависит от решения SCR-T53-015;
в этой проверке уточнена область делегирования, comparator не выбран за пользователя.
Владелец T-53 совместно с identity contract. AC: unresolved без родителей сохраняется;
изменённый существенный raw content даёт conflict; late canonical links не переписывают raw факт.
Статус: ошибочная декларация «как есть» исправлена; raw equivalence уточнён принятой дельтой REQ-002/021/022; реализация и проверки ещё нужны.

### SCR-T53-018 — разные номера T-77/T-81 не устранили дублирование финансового scope

Тип: межзадачное противоречие. Средний приоритет; высокая уверенность по обеим постановкам.
T-77 R1/R2/R3 и T-81 R4/R5/R6 описывают одинаковые источники комиссий, allocation, gross/net
completeness. Пользователь явно запретил объединять задачи и назначил новой T-81 отдельный номер.
Эта авторизация соблюдена; старую T-77 нельзя объявлять SUPERSEDED по предположению.

Риск: два schema/commission writers либо двойной учёт и разные условия публикации net.
Простое решение: T-81 — владелец перенесённых из T-53 B–C; отдельно определить непересекающийся
результат T-77. Полноценное: согласовать общий financial contract и разделить ingest/allocation/reporting
с отдельной приёмкой, если обе задачи нужны. Дополнительный объём зависит от выбора пользователя.
Рекомендация: не добавлять второй финансовый writer; до решения сохранять обе задачи отдельными,
а overlap явно открытым. Приёмку raw T-53 это не блокирует. Источник решения — пользователь.
Проверка закрытия: одна обязанность → один writer/owner, ясные зависимости и непересекающаяся приёмка.
Статус: **CLOSED** — 2026-10-11 пользователь разрешил объединение в обоих checkout.
T-77 приняла уточнения T-81; T-81 удалена по запросу пользователя как дубликат, отдельный writer не планируется.

### SCR-T53-019 — перенесённая история исполнения выдаётся за актуальное состояние

Тип: документарная несогласованность. Средний приоритет, высокая уверенность.
Status одновременно заявляет 05 завершён, tasks не COMPLETE и runtime ещё не реализован;
FIX-002 OPEN/SPEC-003 pending противоречит уже записанному SPEC-003 PASS. Proposal/CON называют
T-65 IN_PROGRESS, хотя final verification и текущий код имеют интегрированный ordering.
Shell в этом треде работает; прежний E2BIG нельзя объявлять текущим blocker.

Простое/достаточное решение: явно отделить исторические WIP/NOT_RUN записи от текущего review;
зафиксировать перенос кода и новые findings, закрыть только уже доказанно закрытый документарный цикл.
Повторно выполнять независимые исторические проверки не требуется лишь ради редакции статусов.
Владелец документов T-53. Проверка: шапка/история/checkpoints различают реализацию, перенос и PASS.
Статус: однозначные уточнения внесены, runtime validations остаются NOT_RUN.

### SCR-T53-020 — диагностическая запись может задержать shutdown без deadline

Тип: риск/дефект реализации ограничения времени. Приоритет средний, высокая уверенность в отсутствии
локального ограничения; зависание конкретного драйвера не воспроизводилось.
Доказательство: `trade_recovery.go:194` Finish(WithoutCancel(ctx));
`raw_intake/coordinator.go:173,202` WithoutCancel/Background; FinishSourcePass использует переданный
context без собственного deadline. Диагностика не должна бесконечно удерживать завершение процесса.
Простое решение: bounded timeout для finish/registry DB calls, отказ остаётся разрешённой
CON-011 диагностической деградацией. Полноценное: фоновый reconciliation незавершённых passes;
это дополнительный объём, не требуется для bounded shutdown и не T-79 apply recovery.
Владелец T-53 с сохранением transport lifecycle T-41. AC: зависший fake store не держит stop дольше
бюджета; лог отказа не утверждает успешную фиксацию pass. Статус: зарегистрировано; код не исправлен.

## Решения пользователя

| ID | Решение | Риск без закрытия | Простое | Полноценное | Рекомендация / компромисс |
|---|---|---|---|---|---|
| SCR-T53-015 — ПРИНЯТО | Полноценный raw до converter | Невосстановимые precision/presence | Ограничить нормализованным событием | Lossless raw envelope до converter | Полный raw, прежний apply; больше адаптеров/проверок |
| SCR-T53-018 | Непересечение T-77 и T-81 | Два владельца financial facts | T-81 B–C, T-77 уточнить отдельно | Общий финансовый контракт и разделение поставок | Сохранить разные задачи, не реализовывать дублирующий writer |

## Завершающие документарные проверки

- Все 36 исходных перенесённых файлов совпадают с source snapshot: review их не исправлял.
- Ссылки T-53 ↔ T-81 разрешаются; в текущих proposal/REQ/CON/plan владелец финансовых B–C — T-81.
- Проверены 65 рёбер backlog, индексы linkStyle и красная блокирующая T-53 → T-81.
- `git diff --check` — PASS. YAML parser недоступен (NOT_RUN); структура плана и назначение
  VAL-RAW-DATA проверены статически, парсинг не объявляется пройденным.

## Ограничения проверки и следующий шаг

Static review подтверждает контрпримеры по исходникам; ни один новый runtime PASS не выдан.
Точечные/DB tests, миграции, live broker, production DB, deployment, commit/push не выполнялись.
Уже существующие FK/triggers в перенесённых миграциях противоречат действующим developer-ограничениям
на такую DB-логику; перенос сохраняет исходный WIP, но не одобряет применение этих миграций.
Перед разрешённой реализацией требуется устранить расхождение с этими ограничениями.

Исторические F-002/F-003 не переоткрываются: минимальный disposition и отдельное provenance generation
остаются принятыми. Crash-safe apply намеренно остаётся T-79. Полнота broker history/pagination и
достаточность close snapshot не объявляются решёнными фактом successful source pass.

## Проверка кода на принадлежность фазам B–C

Проверены все 36 перенесённых файлов по manifest переноса: новые packages raw_intake/attribution,
raw store/schema, source passes, quarantine metrics, DI, live/catch-up wiring и тесты. В изменённых
tracked-файлах также сверена дельта к HEAD; финансовая арифметика T-34 не менялась.
Комиссионного API/transaction ingestion, commission facts/allocation, net PnL и gross/net
completeness в этой дельте НЕТ. `FixedAllocationRisk` — риск-менеджер, не распределение комиссий;
комментарий ClosePosition о commission/pnl существовал до переноса. Метрики относятся к raw intake.
Поэтому переносить исполняемые изменения B–C в T-81 из этого набора нечего. Документарная постановка
передана в T-81; её реализация не заявляется. Утверждение, что перенесённые файлы реализуют B–C,
проверкой не подтверждено. Source/backup сохранены, файлы кода не удалялись и не перемещались в spec.

## Предыдущее ревью — сохранённая история 2026-10-10

# Ревью постановки T-53 против кода и постоянных контрактов

Дата: 2026-10-10
Режим: повторный `spec-code-review` с разрешёнными уточнениями документации
Область: `proposal.md`, `requirements.md`, `acceptance_criteria.md`, `constraints.md`,
`verification.md`, `status.md`, `fixes-and-updates.md`, текущий runtime source baseline и T-80 contracts

## Вывод

Постановка не готова к планированию полного результата. Delta COR-001 по concurrent resolver
согласована и проверена в SPEC-002; correction cycle закрыт. Остаются два прежних блокера:

- F-002 — не определена авторизация operator external disposition;
- F-003 — не определён provenance generation для live/catch-up/replay.

T-53 затрагивает несколько доменов, но новая нормативная дельта принадлежит связке
`trade-accounting` raw intake → attribution. Identity, order evidence, catch-up completeness,
PositionBook effects и общие observability rules остаются у своих владельцев.

## Карта прослеживания

| Дельта/обязанность | Кодовый путь | Владелец | Результат |
|---|---|---|---|
| Live trade ingress и attribution до insert | `internal/trading_robot/position/trade_apply.go:applyTradeOutcomeClassified`, `resolveAttribution` | `trade-accounting` для новой raw-intake дельты; `identity` для identity guards | `CODE_DIFF`: текущий код сначала резолвит attribution и при `p == nil` возвращает `unattributed` без raw ledger insert |
| Известный trade insert/replay/conflict | `internal/store/finam_trade.go:InsertOutcome`, `trade_apply.go` | `identity` + `trade-accounting` | Действующее покрытие `IDENTITY-REQ-009`, `TRADES-REQ-002`; T-53 не создаёт второй arbitration contract |
| Catch-up и coverage | `internal/trading_robot/position/trade_recovery.go:ReconcileFromTradesForCatchUp`, `tradeCatchUpCoverage` | `account-reconciliation` + `trade-accounting` | Действующий результат разделяет apply и coverage; unresolved не может стать success автоматически |
| PositionBook effect | `trade_apply.go` после committed insert и `recalcPosition` | `position-lifecycle`/`trade-accounting` | T-53 не владеет существующим effect; новый AC должен проверять отсутствие эффекта до доказанной attribution |
| Order evidence | `resolveAttribution`, order identity store и order apply | `identity`/`order-management` | Используется как downstream evidence; comment не заменяет canonical identity |
| Partial/unknown outcome logging | error paths и recovery/apply boundaries | `observability` для общего формата, T-53 для task-specific event | Норма T-53 допустима как новая дельта, но logging не доказывает recovery |

## Findings

### F-004 — рассинхронизация correction cycle

Тип: документарная несогласованность. Статус: исправлено.

`verification.md` уже указывал SPEC-002 как готовый к планированию и без blocking findings, а
`fixes-and-updates.md` оставлял `FIX-001` в `OPEN` с `SPEC-002 pending`. Cycle переведён в `CLOSED`;
открытые F-002/F-003 сохранены отдельно.

### F-005 — дублирование identity/replay обязанности

Тип: нарушение владения контрактом. Статус: исправлено документарно.

T-53 повторяла account/trade identity, replay и content conflict в REQ-002, REQ-005 и REQ-013,
хотя действующие нормы находятся в `spec/contracts/identity/r01.md`:
`IDENTITY-REQ-005/006/009`, `IDENTITY-AC-009`. Формулировки уточнены как delegated boundary.

Риск до исправления: изменение identity semantics в T-53 могло незаметно расходиться с typed
identity и account isolation. Реализацию identity T-53 не должна дублировать.

### F-006 — raw intake противоречит текущему trade-accounting поведению

Тип: `CODE_DIFF`, существенная дельта. Статус: зафиксировано, реализация отсутствует.

`trade_apply.go:applyTradeOutcomeClassified` выполняет `resolveAttribution` до вставки. При отсутствии
позиции и пригодной identity ветка `p == nil` увеличивает `TradeRejectedExternal` и возвращает
`unattributed`; новый account-level raw fact не сохраняется. `trade_recovery.go` применяет тот же путь
в catch-up. Это расходится с T-53 REQ-001/003 и AC-HAPPY-001.

Следствие: T-53 не может быть отмечена реализованной до появления durable raw intake, отдельного
attribution status и соответствующего recovery/read path. Документарный PASS фиксирует только точность
описания дельты.

### F-007 — отсутствие durable boundary между attribution и apply

Тип: риск реализации. Статус: открытая дельта T-53/T-79.

Сейчас `InsertOutcome` и последующий `recalcPosition` связаны одним процессным путём; падение между
attribution persistence и robot effect не даёт exactly-once гарантии. T-53 это явно не обещает и
ссылается на T-79. При реализации необходимо сохранить partial/unknown outcome и recovery marker,
а не выдавать логирование за durable recovery.

### F-008 — не определена авторизация external disposition

Тип: пробел постановки. Статус: BLOCKER F-002.

REQ-011 и AC-HAPPY-003 требуют уполномоченного operator disposition с actor/source/time/reason, но
не определяют, кто является уполномоченным субъектом, какие источники доверенны и как отклонённое или
повторное disposition арбитрируется. До решения нельзя корректно определить AC-ERR-002 и audit owner.

### F-009 — не определён provenance generation

Тип: пробел постановки. Статус: BLOCKER F-003.

REQ-001 требует `source generation`, а live stream, GetTrades catch-up и replay могут иметь разные
поколения и порядок. Документы не задают источник generation, границу его валидности, поведение при
старом generation и правила дедупликации между поколениями. Нельзя подменять это timestamp или
наличием reconnect counter без решения владельца.

### F-010 — catch-up completeness не подменяет raw intake

Тип: граница ответственности. Статус: исправлено в документации.

`tradeCatchUpCoverage` проверяет известные held positions, known orders и суммы trades. Он не является
доказательством сохранности всех account-level facts. T-53 AC-EDGE-004 теперь явно разделяет durable
intake, attribution и fill coverage; действующий `RECON-REQ-006/007` не переписывается.

## Решения, необходимые пользователю

| ID | Решение | Риск без решения | Рекомендация |
|---|---|---|---|
| F-002 | Кто и по какому источнику может установить `external`, как аудируются повторы и отмена disposition | Нельзя безопасно принимать external trade и закрыть AC-ERR-002 | Выбрать actor/source contract и владельца audit persistence до планирования |
| F-003 | Как формируется и проверяется generation для live/catch-up/replay | Старое событие может изменить attribution или замаскировать неполный catch-up | Определить generation source, ordering/expiry и conflict rule до планирования |

## Выполненные уточнения

- Добавлена карта владельцев и ссылок на T-80 contracts в task documents.
- Действующие identity/order/reconciliation/position нормы перестали выглядеть как новые владельцы T-53.
- Raw intake отмечен как `CODE_DIFF` к `TRADES-REQ-001`.
- `FIX-001` синхронизирован с фактическим PASS SPEC-002 и закрыт.
- Runtime source code не изменялся; тесты, build, race, БД, HTTP и broker не запускались.

## Границы проверки

Проверка основана на статическом чтении текущего runtime baseline, T-80 contracts и task documents.
Она подтверждает достижимый текущий путь и документарные противоречия, но не доказывает runtime
гарантии будущего raw ledger, resolver, audit disposition или generation handling. До закрытия F-002
и F-003 планирование полного implementation scope преждевременно.

## Разбор и исправление F-012…014 SPEC-005 — 2026-10-11

Все три исправления следуют из принятых требований; новых продуктовых решений не требуется.
Статус: исправлено в REQ r8 / AC r6 / CON r8 / plan r4; независимый SPEC-006 закрыл
F-012…014 документарно, новых findings по дельте нет. Код не исправлен.

| Finding | Проблема и риск | Простое достаточное решение (внесено) | Расширенный вариант и рекомендация |
|---|---|---|---|
| F-012 | Кандидаты T-80 выдавались за действующие нормы; raw comparator смешивался с known-trade | Таблица прежних нормативных источников и отдельных handoff, r01 только навигация; VAL-STORE адресует raw REQ | Полная публикация/сверка T-80 — отдельная работа; не делать её prerequisite T-53 |
| F-013 | Тесты bad/nil не ловили domain/SQL/float64 overflow, возможна потеря evidence | AC-DATA-003: -1, 1e131072, 1e-16384, price 1e400; durable evidence после restart, без apply, соседний fact сохранён | Decimal financial rewrite значительно расширяет scope; сохранить прежнюю арифметику T-34 |
| F-014 | Adapter возвращает nil,error при первой чужой строке и теряет валидного соседа | Сквозной mixed-account oracle до ValidateTradeEvent, два порядка, replay, альтернативный recovery; строгий отказ X и intake Y, общий incomplete | Отдельная durable queue не обязательна; partial-result representation выбрать при реализации |

Исправлена постановка, не реализация: существующие adapter/store/apply пути ещё требуют изменений.
Проверки runtime, тест-БД и live не запускались. Ни одно из этих уточнений не разрешает рабочую БД,
миграции, второй финансовый writer или ослабление T-50/T-63.
