# Контракт интеграции t-41 с t-50

## Решения пользователя 2026-10-11 — r7

**DEC-41-011 ПРИНЯТО:** полноценное durable history recovery выделено в
[T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md); T-41 ограничена минимальным
runtime recovery ниже. T-82 не является условием завершения T-41.
**DEC-41-012 ПРИНЯТО простое решение:** единый account recovery epoch и пересоздание всех трёх
Order/Trade/Account handles при account recovery; новый Account apply ack обязателен.
Приняты решения постановки, не реализация и не runtime PASS. DEC-41-013 ПРИНЯТО пользователем
2026-10-11: рекомендованный raw-only intake позднего Trade с исходным provenance; последующий
актуальный resolver получает новый apply permit. Нормативная редакция — r10.


Назначение: связь между нормативными requirements/AC t-41 и контрактом t-50; новые пункты ожидают независимого SPEC-03.

## Граница поставки

T-50 уже принята и включена в HEAD b6cecce: см. её status/final-verification. Компонентная проверка
потребителя использует test double generation publisher, передающий immutable identity и смену
subscription generation без transport cutover. Это evidence границы потребителя T-50, не реализации
runtime owner T-41. Историческое упоминание plan r3 больше не задаёт текущий статус T-50.

t-41 отдельно реализует и проверяет фактическое создание/публикацию auth, transport и subscription generations, привязку identity к каждому stream handle и вызов t-50 catch-up после account stream cutover. При интеграционной приёмке t-41 должны быть подтверждены AC-DATA-004—006, AC-CONC-009 и AC-REC-004/010/011 по реальному production graph.

## Контракт потребителя t-50

- t-50 принимает полную identity от внешнего владельца и не создаёт поколения самостоятельно.
- Production publisher начинает все три generation counter с ненулевого значения; default/нулевая identity означает, что runtime ещё не готов.
- Изменение любой части identity отзывает freshness старого Account frame и делает результат catch-up старой identity непригодным для readiness.
- Readiness требует одновременно успешного Order/Trade apply результата и live Account frame apply ack текущей полной identity.
- Unary `GetAccount`, успешный transport probe и тестовая подстановка identity не доказывают production generation lifecycle.

Нормативная дельта runtime wiring описана в `REQ-REC-010` и `AC-REC-011`; до независимого SPEC-03 она остаётся draft.

## Порядок приёмки

Контракт t-50 может быть принят раньше runtime t-41. После реализации t-41 остаётся обязательной интеграционная проверка фактического owner→stream handle→t-50 consumer пути; её результат относится к t-41 и не переписывает evidence компонентной приёмки t-50.

## Уточнение интеграции 2026-10-11

T-41 r6 различает publication/fencing, dispatch и readiness: quarantined Account frame допускается
в reducer после Order/Trade catch-up при закрытом open-gate, иначе ожидание его ack создаёт цикл.
Source callbacks T-50 выполняют read+apply; coordinator проверяет identity вокруг вызова и не откатывает
committed effects. T-41 должна доказать fencing на business effect boundary (AC-CONC-009), а не только
`Result.Stale`. T-50 не переобъявляется владельцем нового transport barrier.

Scheduler/TTL и общее account epoch приняты в DEC-41-011/012, REQ-REC-012/013;
late raw-only Trade — DEC-41-013. Варианты описаны в [review](proposal_review.md#decisions-20261011).
T-53 per-pass generation не подменяет RECON identity, raw success не подтверждает fill coverage.

Уточнение r6: уже начатые business apply N должны завершить полный effect scope до успешной
publication N+1. Timeout/unknown write outcome сохраняет degraded, а не доказывает drain.
Новый incident при занятом coordinator не получает старый Result как своё подтверждение:
нужен pass, реально покрывающий его входы. Mapping-модель DEC-41-012 принята: общее account epoch и замена трёх handles.
При incomplete/error catch-up quarantine имеет конечный budget/capacity и наблюдаемый отказ;
T-41 не вводит неоговорённый режим bypass dispatch ради ложного completion.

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
