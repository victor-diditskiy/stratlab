# Исправления и обновления: T-41

## Уточнение AC по T41-R21 — 2026-10-12

По finding независимого SPEC-001 уточнён только AC-SEC-003 (AC revision 16 → 17; REQ и CON остаются
revision 16). Zero-effect oracle теперь явно относится к freshness/readiness/gate и business persistence.
Raw envelope Trade с подтверждённой account identity допускается по AC-COMP-011/013; при отсутствующей
или чужой identity raw attribution запрещён. Raw запись не является business apply и не служит freshness
evidence. Scope и DEC-41-011/012/013 не менялись.

Повторный независимый SPEC-03 по изменённой AC delta обязателен до планирования; runtime и тесты не
запускались. Reviewer SPEC-001 не редактировал.

## Цикл 2026-10-10 — приведение к модели доменных контрактов (редакционно-привязочный)

Тип: редакционные привязки и обновление evidence. Нормативный смысл ревизии 4 не изменён; ревизия
requirements/AC/constraints НЕ повышалась. По правилу refactor-task-spec повторная независимая проверка
затронутых пунктов ограничивается сверкой ссылок; прежнее evidence сохранено с указанием границ
актуальности. Повторная независимая проверка нормативных пунктов не требуется.

### 1. Замена дублей RECON-норм ссылками

- `requirements.md` REQ-CONC-005: нормативный пересказ singleflight заменён ссылкой на RECON-REQ-006/
  RECON-AC-006 (`spec/contracts/account-reconciliation/r01.md`); task-local дельта — trigger только через
  coordinator T-50.
- `requirements.md` REQ-DATA-005: generation lock/apply ack/Fresh заменены ссылкой на RECON-REQ-005/
  RECON-AC-005; task-local дельта — stale до live frame apply ack текущего generation, unary `GetAccount`
  не является catch-up source (DEC-010); production publisher остаётся в REQ-REC-010 (не тронут).
- `requirements.md` REQ-REC-005: bounded retry failed source заменён ссылкой на RECON-REQ-006/
  RECON-AC-006; task-local дельта — повтор только через coordinator, Account frame не заменяется unary read.
- `acceptance_criteria.md` AC-CONC-005: singleflight-поведение заменено ссылкой на RECON-AC-006;
  task-local проверка — отсутствие обхода coordinator.
- `acceptance_criteria.md` AC-DATA-006: generation lock/Fresh-семантика заменены ссылкой на RECON-AC-005;
  task-local проверка — reason после смены generation и отказ от unary `GetAccount`.
- Матрица покрытия (раздел 2 AC), трассировки §20 requirements и §19 constraints не изменялись: ID
  REQ/AC сохранены, ссылки теперь ведут к контракту через текст пунктов.

### 2. Зафиксированы пересечения с действующими кандидатами контрактов

- `requirements.md`, раздел 12: добавлен подраздел «Требуемые ревизии доменных контрактов» — дельта T-41
  отменяет/сужает TRANSPORT-REQ-001 (generic auth retry для mutating RPC) и ORDERS-REQ-001/L-001
  (`PlaceRetry` как поведение-дефект); оформлено как требование будущих ревизий (SPEC-03 pending),
  не как сделанное.
- `constraints.md`, раздел 1: в базис добавлены строки для
  `spec/contracts/broker-transport/r01.md`, `spec/contracts/order-management/r01.md` и
  `spec/contracts/account-reconciliation/r01.md` (потребление ссылками).

### 3. Открытые решения о владельцах

- `requirements.md` §22 и `constraints.md` §22: добавлены открытые пункты — владелец session checker
  (ADR-006) не назначен картой доменов (кандидаты: `reference-data`, `robot-lifecycle`); владелец пакета
  TradingGate (ADR-005) не определён (частичное пересечение с `risk-admission`). Решения требуются
  до/в SPEC-03; ответ не изобретался.

### 4. Обновление устаревшего baseline (evidence, не нормы)

- EVD-015: устаревшее заявление «`finam_positions`/`store.FinamPosition` не содержат `account_id`»
  заменено фактом частичной реализации пререквизита T-63 в рабочем дереве (`positionColumns` с
  `account_id`, `GetHeldPositionsByAccount` по `account_id`, вызовы из trade recovery/shared paths);
  PASS не заявлен; consumed revision — t-63 constraints r10 «ГОТОВО К ВЕРИФИКАЦИИ» (сверено чтением
  файла). Граница актуальности: срез рабочего дерева, не HEAD.
- EVD-014: дополнен фактом существования `ReconcileFromTradesForCatchUp` без `sync.Once` (coordinator-путь
  T-50, CODE_ONLY, соответствует RECON-REQ-006).
- AC-HAPPY-008 и AC-COMP-010: consumed revision T-63 зафиксирована как r10 (не r3).
- constraints §20 (строка Account-scoped persisted inventory) и §22 (BLOCKER-001): синхронизированы
  с EVD-015/EVD-014.
- Трассировка §20 requirements (строка BLOCKER-001/EVD-015/DEC-009): статус «downstream AC/constraints
  revision 1 stale» заменён актуальным состоянием потребления r10.

### 5. Исправление битых ссылок

- `requirements.md` EVD-015: путь `spec/t-63. account-identity-scoping/...` →
  `spec/backlog/t-63. account-identity-scoping/...`.
- `constraints.md`, раздел 1: тот же путь исправлен; «revision 3» → фактическая ревизия 10 («ГОТОВО К
  ВЕРИФИКАЦИИ»), сверено чтением `spec/backlog/t-63. account-identity-scoping/constraints.md`.
- Остальные ссылки (t-48/t-49/t-50/t-73/t-69) проверены просмотром и оставлены без изменений.

### Границы актуальности

- Все обновления evidence п.4 описывают рабочее дерево на 2026-10-10; после коммита WIP T-63 или его
  отката строки EVD-014/EVD-015 требуют пересверки.
- `integration-contract-t50.md` не изменялся: противоречий с внесёнными правками нет (REQ-REC-010/
  AC-REC-011/CON-OWN-006 остаются draft до SPEC-03).
- Новые артефакты: [status.md](status.md) создан; `plan.yaml` и `verification.md` сознательно не созданы —
  появляются после независимого SPEC-03.

## Review 2026-10-11 — уточнение постановки, не execution/correction approval

По явному запросу `$spec-code-review t-41 уточнение и анализ` проверены main и session1/session2.
REQ/AC/CON r5 усиливают проверяемость уже заявленных activation/effect/delivery границ и сохраняют
принятые обязанности T-53/T-62 при transport migration. Подробный delta и открытые DEC-41-011…013 —
[proposal_review.md](proposal_review.md#review-20261011). Ответов на эти варианты пока нет.

Утверждения цикла 2026-10-10 о WIP T-63/T-50 — исторический неактуальный baseline: см. новые
EVD-014/015 и status. История не удалена. Изменённая r5 требует независимого SPEC-03; он не выполнен
и не заменён ссылочной проверкой. Нового одобрения execution или плана эта запись не создаёт.

## Детальная проработка 2026-10-11 — r6

Пользователь поручил детально разобрать каждую проблему и исправить однозначное. R16/R20 и ADR
уточнены без изменения владельцев соседних задач; R03/R11 дополнены точными drain/ack/timeout
outcomes, R18 — запретом выдать joined старый pass за покрытие нового incident. Новый текст
REQ/AC/CON r6 ожидает независимого SPEC-03; execution не разрешён/не запускался этим review.
В [proposal_review.md](proposal_review.md#detailed-solutions) добавлены простые/полноценные решения,
дополнительный объём, риски и сценарии по всем замечаниям. DEC-41-011/012/013 всё ещё открыты.

## Решения пользователя 2026-10-11 — r7

**DEC-41-011 ПРИНЯТО:** полноценное durable history recovery выделено в
[T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md); T-41 ограничена минимальным
runtime recovery ниже. T-82 не является условием завершения T-41.
**DEC-41-012 ПРИНЯТО простое решение:** единый account recovery epoch и пересоздание всех трёх
Order/Trade/Account handles при account recovery; новый Account apply ack обязателен.
Приняты решения постановки, не реализация и не runtime PASS. DEC-41-013 ПРИНЯТО пользователем
2026-10-11: рекомендованный raw-only intake позднего Trade с исходным provenance; последующий
актуальный resolver получает новый apply permit. Нормативная редакция — r16.

REQ/AC/CON r7: REQ/AC-REC-012/013 и CON-REC-012. Код не менялся.

## r8 — принят DEC-41-013

2026-10-11 пользователь принял рекомендованный raw-only late intake. Добавлены REQ/AC-COMP-013
и CON-DATA-006; синхронизированы review/status/handoff/backlog и локальная заметка T-53.
Реализация не выполнялась; независимый SPEC-03 r8 предстоит.

## r9 — Account freshness: 24 часа, принято пользователем

Account max_age = 24 часа (86400 секунд). Отсчёт от ReceivedAt успешно обработанного кадра
текущего поколения, включая дубликаты без записи в БД. При возрасте >= 24ч состояние stale;
смена поколения требует нового Account ack. Это не интервал periodic catch-up.
Решение пользователя не является выводом о гарантированной частоте брокерских сообщений.
Компромисс: при молчании текущего потока age-проверка может не отклонять старое состояние до 24ч;
другие recovery/gate причины продолжают действовать независимо.
Остались periodic interval/budgets и raw bounds, затем независимый SPEC-03 r9.
Код/config runtime не менялись; это уточнение постановки. Runtime/tests NOT_RUN.

## r10 — Приняты cadence/budget и метрики клиента

Пользователь принял periodic 30м, jitter ±60с, общий pass deadline 30с и максимум 15 RPC attempts,
включая повторы. Добавлены REQ/AC-REC-014, REQ-OBS-009/010, AC-OBS-010/011, CON-OBS-006:
RPC counts, latency, errors, stream lifecycle и budget exhaustion. Account freshness остаётся 24ч.
Открыты raw-only queue/timeout bounds; независимый SPEC-03 r10 ещё предстоит.
Это постановка; runtime код/config не менялись, tests/broker/DB NOT_RUN в этом проходе.

## r11 — Метрики streams, 2026-10-12

По запросу пользователя добавлены REQ-OBS-011/012, AC-OBS-012/013, CON-OBS-007: ingress vs
processing, dedup/late/raw-only, очереди, current evidence/awaiting, recovery до readiness и Account
freshness. Process-level RPC без account label явно отделены от account-scoped series (REQ-OBS-008).
Existing metrics сохраняются, новые имена только для новой семантики; новые silence policies не вводятся.
Реализация не выполнялась; runtime/tests NOT_RUN. Независимый SPEC-03 r11 предстоит; raw bounds открыты.

## r12 — Граница raw intake и вся доступная история, 2026-10-12

Исправлено избыточное расширение T-41: raw intake/store/attribution, timeout DB-записей и Finish
при shutdown принадлежат T-53 (constraints, распределение владельцев и уточнения CON-002/006/011).
Отдельную raw-only очередь и её capacity/DB timeout/drain T-41 не проектирует и не требует как
самостоятельное открытое решение. T-41 передаёт исходный envelope/pass token в T-53, сохраняет
bounded transport handoff/shutdown и не запускает business apply старого поколения. Если интеграция
выявит недостающий API T-53, фиксируется конкретный контрактный gap у владельца, не второй intake.

Пользователь выбрал всю доступную брокерскую историю GetTrades, без искусственного lookback.
На каждом реальном pass upper bound фиксируется на старте; начало — самая ранняя доступная по
контракту брокера история. Поддерживаемое представление запроса «вся история» проверяется по API,
произвольная дата начала не подставляется. Повторное чтение дедуплицируется T-53; retry сохраняет bounds.
30с/15 RPC остаются жёстким общим бюджетом. Если API ограничивает выдачу/retention или все страницы
не получены в бюджете, coverage неполно: incomplete/degraded, не success на последней усечённой странице.
Доступная история не означает историю за пределами retention брокера. Durable cursor/progress,
продолжение между проходами/после restart и полноценное доказательство pagination boundary — T-82.
T-41 не обязана доставить полный механизм T-82: поставляет полный доступный запрос и честную оценку
его ограничений. Риск выбора: повторные большие чтения могут постоянно исчерпывать бюджет и держать
recovery incomplete до T-82; уменьшать глубину молча или открывать gate по недоказанному coverage нельзя.

Открытых числовых решений о raw intake/lookback у T-41 больше нет. Предстоят проверка API GetTrades
на выразимость полного запроса и усечение, проверка интеграционного контракта T-53 и независимый
SPEC-03 r12. Реализация/runtime tests этим уточнением не выполнялись.

## r13 — Конкретный Finam API и перекрёстная сверка, 2026-10-12

Основание: vendored FinamWeb tradeapi в основном checkout, accounts_service.pb.go TradesRequest/
TradesResponse и orders_service.pb.go OrdersRequest/OrdersResponse. GetOrders: account_id → orders;
дат, limit, cursor и pagination metadata нет. AccountsService.Trades (GetTrades в Ruvad39 wrapper):
account_id, limit, interval → trades; next_page/cursor/has_more/total нет. Wrapper всегда создаёт Interval;
структура proto сама не доказывает, что nil Interval/limit=0 означает всю доступную выдачу: точную
server semantics нужно подтвердить документацией, без предположения о «20 страницах».
Проверка go doc была недоступна, сигнатуры прочитаны из vendor основного checkout; live API не вызывался.

Принято уточнение пользователя: Finam в неопределённый момент убирает старые объекты, включая
вчерашние заявки. Catch-up читает всю доступную выдачу и перекрёстно проверяет с durable локальными
фактами; не требует восстановления календарного архива и не связывает success с датой retention.
Старые нормативные формулировки r12 о доказательстве полного временного coverage заменены этим правилом.

Перекрёстная сверка:
1. GetOrders account snapshot + AccountsService.Trades доступная выдача читаются в бюджете 30с/15 RPC;
   базовый проход — два source RPC без retries. Конкретные дополнительные запросы расходуют тот же бюджет;
   не вводить выдуманную пагинацию. Dates технического запроса, если API требует их, не evidence completeness.
2. Merge с локальными persisted orders/fills/raw facts по account и broker identity. Присутствующий
   broker object обновляет evidence по существующим монотонным правилам; dedup T-53 сохраняется.
3. Исчезновение локально terminal/resolved order или уже сохранённой сделки из API не удаляет их,
   не отменяет исполнения, не означает ошибку catch-up и не создаёт вечный degraded только из-за retention.
4. Для pending/active/ambiguous local order отсутствие в GetOrders не доказывает cancel/reject/fill.
   Сопоставить имеющиеся order/trade evidence; при необходимости доступен точечный GetOrder(account,id),
   но даже NotFound сам по себе не terminal proof. Не разрешать новые placement/retry по одному отсутствию.
5. Известный executed quantity сопоставляется с суммой сохранённых уникальных fills; unresolved missing
   fills/противоречивые evidence/неразрешённый attribution дают конкретный incomplete по контракту T-50/T-53.
   Совпадение known fills не доказывает отсутствие неизвестных external trades; raw evidence остаётся T-53.
6. Success означает успешную обработку доступной выдачи и выполнение существующих критериев сверки
   релевантного локального состояния. Это НЕ полнота всей когда-либо существовавшей истории брокера.
   Budget/read/apply errors остаются error/incomplete. Ровно limit строк — сигнал возможного ограничения,
   а не доказательство утраты истории; отсутствие cursor не выдумывает следующую страницу.
7. Account snapshot используется только в пределах существующего Account evidence/ack контракта;
   общая broker/local net reconciliation и external exposure policy остаются T-73, не переносятся в T-41.

Известный риск сохраняется: сделка, не сохранённая локально и уже удалённая из доступной broker выдачи,
не восстанавливается ни датой начала, ни cursor. T-82 также не может гарантировать её возврат; source
progress — история наблюдений, не доказательство полноты изменчивого брокерского архива.
T-41 сохраняет границу T-50/T-53; отдельный новый resolver или net engine не вводится.

## E41-API-20261012-01 — Пользовательская проверка Trades

Пользователь выполнил AccountsService.Trades с limit=1000 и явным interval
[2026-10-01T00:30:38+03:00, 2026-10-12T00:30:38+03:00]; сообщил: «работает корректно».
Источник: `trades_history.json` в основном checkout. Агент прочитал файл, live RPC не выполнял.
Ответ: объект с массивом trades, 65 записей и 65 уникальных tradeId; все accountId соответствуют
запрошенному счёту, все timestamps внутри интервала. Самая ранняя сделка — 2026-10-01T07:05:00Z,
самая поздняя — 2026-10-09T12:31:05Z. Денежные значения и полный payload в spec не копируются.
Подтверждена работоспособность конкретного запроса с explicit interval и limit=1000.
Ни omission interval, ни limit=0/max server limit, ни полнота выдачи при достижении лимита этим
примером не проверены. 65<1000 само по себе не доказывает наличие всех когда-либо существовавших facts.
Не требуется повторять эти варианты ради принятия показанного рабочего запроса; даты запроса
не становятся гарантией retention. Перекрёстная сверка r13 сохраняется.
SHA-256 исходного файла: `3ccc336045f91a1f2d92b8597474815e3c7e09ab331d0de6bdec45eb0d72a440`.

## r14 — Авторский завершающий проход, 2026-10-12

Устранено противоречие REQ-REC-012/AC-REC-012 с принятым REQ-REC-015: retention сам по себе
не ошибка; критерий — доступная выдача + local obligations. История r12 явно не текущая норма.
Explicit interval/limit=1000 имеют пользовательское evidence, nil/0 не обязательны для этого режима.
Подготовлен [handoff независимого SPEC-03](spec-review-handoff.md) с конкретными рисками interval
construction, absent local pending orders, raw-only API и метрик. Это НЕ независимый verdict.
Следующий шаг — SPEC-03 в новом reviewer context, как требует task_flow §4. Runtime NOT_RUN.
Baseline: `/private/tmp/t41-handoff-_jfg49lb`. Main/session1/session2 этим проходом не менялись.

## r15 — Решения и свежий main, 2026-10-12

ПРИНЯТО пользователем: Trades interval — [фактический старт source pass −168ч, старт pass], UTC;
retry сохраняет границы, следующий pass пересчитывает. GetOrders остаётся без дат. Старые локальные
facts сохраняются; неделя не гарантирует broker retention и не разрешает unresolved obligations.

T-53 проверена в основном checkout HEAD 019c5d4: DI commit 44c99c3 и provenance-before-queue
fbf975c входят в историю. Service.Intake/PassScope.Intake/Gateway.IntakeLive отделены от ApplyStored.
Gateway.IntakeLive использует ev.SourcePass.GenerationID; CaptureLiveTrade фиксирует его до очереди.
TradeStreamHandler.SendTrade после intake вызывает ApplyStored: stale raw-only должен вызывать
только Gateway.IntakeLive, а не весь handler. Отсутствие raw-only API больше не открытый вопрос.
LiveSessionEnd текущего Gateway вызывает FinishCurrent(account); при managed overlapping handles
T-41 обязана завершать scope исходного handle через существующий PassScope.Finish, не текущий чужой.
Это адаптация transport lifecycle, не новая raw persistence/queue и не переоткрытие T-53.
Status T-53 в main содержит старую фразу «не перенесён»; git HEAD/наличие committed исходников
подтверждают фактическую интеграцию. Её runtime tests в этом проходе не повторялись.

Уточнение замечания отсутствующих orders: ReconcileFromOrdersForCatchUp → markAllReconciled →
checkCompleteness действительно проверяет legacy identity (CheckLegacyPosition); прежнее описание
«безусловно снимает всё» неточно. Но эта проверка не доказывает terminal outcome отсутствующей
локальной активной/ambiguous заявки. Это существующий риск domain reconciliation, не raw T-53.
Предлагаемое минимальное решение (не новый автоматически принятый scope): domain source строит
множество релевантных unresolved local orders и сверяет returned order/trade evidence. Если outcome
не разрешён, возвращает SourceIncomplete и не снимает соответствующий reconciled reason. При
известном OrderId допускается bounded GetOrder в общем бюджете; NotFound не terminal proof.
Resolved/terminal локальные объекты, исчезнувшие из API, не блокируют проход. Snapshot/evidence
проверяется повторно перед снятием reason, чтобы concurrent live update не создал TOCTOU.
В T-41 — только корректное потребление source verdict и отсутствие преждевременного re-arm;
проверка состояния и resolver принадлежат position/account reconciliation. Durable unknown attempt
recovery принадлежит T-69, raw order evidence — T-78, broker/local net — T-73.
Нужность точечной правки существующего source в поставке T-41 подтвердить SPEC-03; полноценный
resolver не включать молча. Риск минимального решения: unresolved может сохраняться до нового
evidence/operator resolution, зато отсутствие не порождает новый placement.

## r16 — Перенос отсутствующих local orders в T-51

2026-10-12 пользователь перенёс domain-проверку отсутствующих в GetOrders локальных заявок в
[T-51, уточнение R2/R3](../backlog/t-51.%20reconciliation-protections/proposal.md).
T-51 сохраняет P1 и существующий порядок. Новое блокирующее ребро T-51 → T-41 не вводится.
В T-41 остаются вызов текущего source contract и корректное потребление его результатов с fencing.
T-41 не реализует targeted GetOrder/resolver и не обещает устранение существующего domain gap.
Прежние предложения r13…r15 о реализации этой проверки внутри T-41 заменены данным переносом.
