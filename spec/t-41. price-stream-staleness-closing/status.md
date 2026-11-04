# Статус: Восстановление потоков и транспорта Finam (T-41)

## Текущий срез — этап 05, разрешённый execution

2026-10-12 пользователь одобрил полный plan revision 1 и явно разрешил продолжить без GoLand MCP.
GoLand `go_*` tools отсутствуют; по прямому указанию пользователя Go-навигация/редактирование и
проверки выполняются стандартными локальными инструментами. Исходный код target scope чист на HEAD
`85073471ba65bb34f23560e9dcc6419e87cd9048`; `git status` по `internal/price/provider`,
`internal/trading_robot`, `internal/di`, `internal/finam`, `internal/monitoring` не показал изменений.
Реализация начинается с task-1.1; runtime evidence пока не запускался.

## Текущий срез — REQ/CON r16, AC r17; этап 04

Этап 04 подготовлен: [plan.yaml](plan.yaml) ссылается на независимый SPEC-002 и распределяет задачи,
AC и task/phase/final validations. План учитывает raw-only intake позднего Trade через T-53, сохранение
исходного SourcePass и владельцев T-50/T-51/T-63/T-82. `E41-PLAN-20261012-01`: YAML разобран;
все 118 AC имеют validation без неизвестных ID; 5 tasks, все task/validation ссылки разрешены,
граф `depends_on` без циклов; `git diff --check` — PASS. Реализация не начата; следующий gate —
одобрение плана на полный execution.

## Текущий срез — REQ/CON r16, AC r17

SPEC-001 завершился verdict **ТРЕБУЕТ ДОРАБОТКИ** из-за T41-R21. После уточнения AC-SEC-003 в r17
независимый SPEC-002 вынес verdict **ГОТОВО К ПЛАНИРОВАНИЮ ПО ПРОВЕРЕННОЙ ПОСТАНОВКЕ** без новых
findings по delta. Следующий gate task-flow — approval пользователя на переход к этапу 04.
Принятые решения не переоткрыты; runtime PASS не заявлен. Записи ниже про прежние открытые вопросы —
история своих ревизий.

## Перенос в текущий worktree — 2026-10-12

- Текущий checkout: `codex/worktrees/cd08/finam-downloader`, HEAD `85073471ba65bb34f23560e9dcc6419e87cd9048`, совпадает с локальным `master`. Из `69b7` перенесены документы T-41 r16, SPEC-001 и handoff; также перенесены связанные WIP T-36, T-50, T-51, T-53, T-82 и `upcoming_backlog.md`.
- Исторический baseline SPEC-001 остаётся HEAD `b6cecce`/основной checkout `f087a4c`. Между `b6cecce` и текущим HEAD есть существенные изменения кода в DI, store/raw intake, trade stream и position recovery (включая интеграцию T-53). Поэтому SPEC-001 сохранён как результат проверки r16 на своём исходном срезе; применимость его code evidence к текущему HEAD требует повторной проверки. Runtime PASS не заявлен.
- Содержимое T-41 в старом worktree не включало незакоммиченных изменений кода; код текущего checkout взят из `master`.
- После переноса исправлен AC-SEC-003 (r17) по finding T41-R21; его первоначальная оценка сохранена в SPEC-001 как история, не как проверка r17. Независимый delta review остаётся обязательным.
- 2026-10-12: независимый reviewer завершил SPEC-002 по REQ r16 / AC r17 / CON r16 на кодовом HEAD `8507347`; новых findings по delta нет. Runtime/tests NOT_RUN. Этап 04 ожидает approval пользователя.


## Решения пользователя 2026-10-11 — r7

**DEC-41-011 ПРИНЯТО:** полноценное durable history recovery выделено в
[T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md); T-41 ограничена минимальным
runtime recovery ниже. T-82 не является условием завершения T-41.
**DEC-41-012 ПРИНЯТО простое решение:** единый account recovery epoch и пересоздание всех трёх
Order/Trade/Account handles при account recovery; новый Account apply ack обязателен.
Приняты решения постановки, не реализация и не runtime PASS. DEC-41-013 ПРИНЯТО пользователем
2026-10-11: рекомендованный raw-only intake позднего Trade с исходным provenance; последующий
актуальный resolver получает новый apply permit. Нормативная редакция — r16.


Дата актуализации: 2026-10-11. Режим: spec-code-review с уточнением документов.
**Постановка пока не готова к планированию.** Execution не запускался, план и verification не создавались.

## Срез и фактические зависимости

- HEAD session3, main, session1 T-53 (`e276`) и session2 T-62 (`689f`) совпадает: `b6cecce`.
- Снимок входных документов/существенных исходников всех четырёх деревьев перед правками:
  `/private/tmp/t41-review-20261011-ux16vykx/`. В том числе сохранён импортированный WIP spec session3.
- T-50 COMPLETE, её coordinator/typed reader уже в HEAD; production generation publisher и эффектный
  barrier T-41 отсутствуют. Scheduler/TTL нельзя вывести из поставки T-50.
- T-63 COMPLETE по final-verification r5; account schema/store/query уже в HEAD. Прежние записи
  2026-10-10 о «частичной WIP-реализации» неактуальны. Работа с основной БД этим не подтверждается.
- T-53: код WIP main/session1 совпал на проверенном срезе; свежие REQ r8/AC r6/CON r8 и findings
  находятся в session1. Runtime NOT_RUN, готовность не заявлена. T-62: актуальный review в session2,
  решения о provider/classes/TTL/completeness открыты. Соседние деревья не менялись.

## Результат review

REQ/AC/CON r6: уточнены activation vs readiness, source effect fencing, delivery ack/per-consumer
watermark и сохранение T-53 raw/provenance/T-62 Asset boundary. Подробности, контрпримеры, scope,
риски и сравненные worktrees — [proposal_review.md](proposal_review.md#review-20261011).
Исторические T41-R01…R15 сохранены; R03/R11 дополнены новым evidence, R16…R20 — новые замечания.

История r6: DEC-41-011/012/013 были открыты до ответа пользователя. Нормативный выбор
не подменён рекомендацией. ADR-005/006 больше не блокируют работу: task-local helper owner уже T-41,
постоянные доменные нормы автоматически не передаются. D1/D2/D3 и DEC-001…010 сохранены. Независимый SPEC-03 по r6 и runtime publisher остаётся
обязательным последующим шагом после устранения открытых неопределённостей.

## Evidence

- E41-REVIEW-20261011-01: статическое сопоставление source snapshots, WIP, production paths и
  REQ/AC/CON; подтверждает findings, не runtime гарантии. Снимок указан выше.
- EVD-013/014/015 актуализированы к HEAD и завершённым соседним задачам; EVD-001…012 сохраняют свои
  исходные границы (включая историческое upstream review), не считаются повторным прогоном.
- Тесты/build/race, broker, БД и migrations: NOT_RUN. Review не выдаётся за независимый SPEC-03.
- E41-DOC-20261011-02: `git diff --check` по затронутым документам — PASS; все локальные Markdown
  ссылки T-41 существуют; Mermaid имеет 66 рёбер, все индексы/типы стилей согласованы, новые связи
  64/65 контрактные. REQ/AC/CON r5 и новые REQ/AC-COMP-011/012 согласованы. Это document PASS.
- Повторное побайтовое сравнение сохранённых входов main/session1/session2: изменений за время review
  нет. Собственная дельта относительно импортированного spec baseline — `review.patch` в каталоге
  снимка; итоговые изменённые файлы — `result/`. Код не менялся.

## Следующий шаг по историческому срезу r5

Проверить API GetTrades и handoff T-53, провести независимый SPEC-03 r12. Затем обычные gates выбранного flow.
Текущий запрос review сам по себе не разрешает реализацию, коммит или перенос WIP в соседние checkout.

## Детальная проработка 2026-10-11

По дополнительному запросу пользователя все R01…R20 разобраны с простым/полноценным решением,
рисками, scope и приёмкой: [детальный разбор](proposal_review.md#detailed-solutions).
Нормативная r6 уточняет apply/drain до publication, incomplete catch-up, различие ack и unknown
outcome, coverage нового incident. ADR-005/006 освобождены от искусственного approval gate.
Выбор DEC-41-011/012/013 не сделан за пользователя; код и соседние checkout не менялись.

Свежие входы: main T-53 уже содержит SPEC-006 «ГОТОВО К ПЛАНИРОВАНИЮ» по F-012…014,
plan r4 не одобрен и runtime NOT_RUN. Session1 пока сохраняет прежний status. В session2 T-62
начат полный flow, черновик requirements r1; этап 00 ждёт DEC-62-001/002/003. Эти изменения
не перенесены поверх локальных копий автоматически. Исходный обзор четырёх деревьев выше исторический.
Baseline этого прохода — `/private/tmp/t41-detail-baseline-c4p105e8/`.
E41-DOC-20261011-03: документарные проверки r6 — PASS. `git diff --check`, существование локальных
ссылок, согласованность ревизий REQ/AC/CON, наличие разбора R01…R20 и граф 66 рёбер/стили проверены.
Собственная дельта второго прохода — `detail.patch`, итоговые документы — `result/` в baseline каталоге. E41-DOC-20261011-02 относится к r5,
не является повторным evidence r6. Тесты/build/race/БД/broker — NOT_RUN.

## Решения r7: поставка документов

T-82 создана в основном checkout `/Users/vdiditskiy/go/src/github.com/victor-diditskiy/finam-downloader`
и скопирована в session3 для целостности ссылок. Main backlog изменён точечно с проверкой отсутствия
конкурентной правки; чужие WIP не заменялись. DEC-41-011/012 ПРИНЯТЫ пользователем; REQ/AC/CON r7
содержат ограниченную поставку recovery и общий account epoch. На этапе r7 DEC-41-013 ещё не было принято: анализ
отказа записан в review. Независимый SPEC-03 r7 и выбор числовых настроек ещё предстоят.
E41-DOC-20261011-04: diff whitespace, локальные ссылки, ревизии r7 и Mermaid edge/style coverage — PASS
(69 рёбер session3, 67 main); новая задача в двух checkout совпадает побайтово. Baseline и
подготовленная main дельта: `/private/tmp/t41-decisions-rymnzxyr`. Код не менялся; runtime/tests — NOT_RUN.

## r8 — DEC-41-013 принято

Пользователь принял рекомендованный raw-only late Trade. Все DEC-41-011/012/013 приняты;
REQ/AC/CON r8 синхронизированы. Следующие шаги: числовые настройки REQ-REC-012 и raw bounds,
независимый SPEC-03 r8. Код не менялся; runtime/tests NOT_RUN.
E41-DOC-20261011-05: diff whitespace, существование локальных Markdown ссылок и ревизии — PASS.
Baseline: `/private/tmp/t41-r8-4urgjrn1`. Соседние checkout этим уточнением не менялись.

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

E41-DOC-r10: согласованность ревизий, уникальность нормативных IDs, существование локальных
ссылок и `git diff --check` — PASS. Runtime/tests NOT_RUN.

## r11 — Метрики streams, 2026-10-12

По запросу пользователя добавлены REQ-OBS-011/012, AC-OBS-012/013, CON-OBS-007: ingress vs
processing, dedup/late/raw-only, очереди, current evidence/awaiting, recovery до readiness и Account
freshness. Process-level RPC без account label явно отделены от account-scoped series (REQ-OBS-008).
Existing metrics сохраняются, новые имена только для новой семантики; новые silence policies не вводятся.
Реализация не выполнялась; runtime/tests NOT_RUN. Независимый SPEC-03 r11 предстоит; raw bounds открыты.

E41-DOC-r11: ревизии, уникальность нормативных IDs, локальные ссылки и whitespace diff — PASS.
Это документарная проверка, не runtime evidence.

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

E41-DOC-r14: local links, revisions, unique normative IDs, Mermaid edge/style coverage и
`git diff --check` — PASS. Тесты/build/runtime в этом проходе NOT_RUN.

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

E41-DOC-r15: ссылки, согласованность ревизий и diff whitespace — PASS.
Проверка main T-53 — статическая; новые tests/broker/DB NOT_RUN.

## r16 — Перенос отсутствующих local orders в T-51

2026-10-12 пользователь перенёс domain-проверку отсутствующих в GetOrders локальных заявок в
[T-51, уточнение R2/R3](../backlog/t-51.%20reconciliation-protections/proposal.md).
T-51 сохраняет P1 и существующий порядок. Новое блокирующее ребро T-51 → T-41 не вводится.
В T-41 остаются вызов текущего source contract и корректное потребление его результатов с fencing.
T-41 не реализует targeted GetOrder/resolver и не обещает устранение существующего domain gap.
Прежние предложения r13…r15 о реализации этой проверки внутри T-41 заменены данным переносом.

E41-DOC-r16: ссылки, ревизии, сохранение T-51 P1 и diff whitespace — PASS.
Перенос выполнен в session3 spec; основной checkout этим проходом не изменялся. Runtime NOT_RUN.

## Независимый SPEC-001 — 2026-10-12

REQ/AC/CON r16 проверены независимым агентом: [ТРЕБУЕТ ДОРАБОТКИ](verification.md).
Открыт T41-R21: общий zero-persistence oracle AC-SEC-003 противоречит обязательному сохранению
valid-account malformed/missing raw Trade по AC-COMP-011. Требуется узкое уточнение AC владельцем
и независимая delta-проверка; новый scope T-51/T-82 не требуется. Reviewer нормы не менял.
Снимок входов и status до записи: `/private/tmp/t41-spec001-dfdxlkc3/`.
Source review использовал свежий main `f087a4c` с интегрированной T-53 и T-62 session2 COMPLETE.
Document checks: входы r16 неизменны, local report links/ID и diff whitespace — PASS.
Tests/build/race/БД/live broker — NOT_RUN. Этапы 04/05 не запускались.

## SPEC-002 и восстановление исполнения — 2026-10-13

Независимый SPEC-002 завершён: уточнение AC-SEC-003 r17 устранило T41-R21, новых findings по
дельте нет. Отдельно подтверждено требование AC-COMP-013: fenced late Trade использует raw-only
intake с исходным SourcePass и не вызывает `ApplyStored`/resolver inline. Итог находится в
[verification.md](verification.md); runtime/build/tests этим review не выполнялись.

Этап 05: phase-1/task-1.1 — IN_PROGRESS. Перед продолжением сохранён baseline пересекающегося
WIP: `/private/tmp/t41-task1.1-before-manager.diff` и
`/private/tmp/t41-task1.1-before-manager-third-party.tar`. Предшествующая дельта уже вводила
selective nested module, one-attempt managed stream и перевод stream adapters на typed attempts.
Добавлен `internal/finam/client.AuthManager`: поколения credentials, coalescing refresh по
наблюдённой generation, публикация обновления и bounded close с отменой refresh. DI и live unary
consumers пока не используют этот manager; полный transport/client-view boundary и переход в
phase-2 ещё не готовы.

Проверки этой итерации: nested `go test -mod=mod ./...` и `go vet -mod=mod ./...` — PASS;
root `go vet` затронутых пакетов — PASS; root unit packages `account_stream`, `finam/client`,
`price/provider`, `order_management`, `order_stream` — PASS; DI compile-only — PASS. AuthManager
tests с `-count=25` и `-race -count=10` — PASS; `gofmt`, `git diff --check` — PASS. Root запуск
с DI тестами завершился FAIL в `TestTask65RegressionSuite`. Его дочерний `go test` не наследует
`-mod=mod` и останавливается на устаревшем `vendor/modules.txt`. Временная локальная правка
harness позволила выполнить дочерний suite на отдельной уникальной `*_test` БД, но он завершился
ошибкой `TestT63R11StoreContracts`: `invalid position status transition` при проверке `set close
evidence for draft`. Правка harness отозвана, поскольку этот T-63 oracle лежит вне области T-41;
сбой не классифицирован как pre-existing без baseline evidence. FAIL не является PASS и целевую
проверку transport manager не заменяет. Production DB и live broker не использовались; миграция
временной тестовой схемы выполнялась самим предусмотренным T-63 test harness.


## Перенос в основной checkout — 2026-10-14

В основной checkout перенесены документы T-41 и незакоммиченная runtime-дельта из worktree `cd08`.
Runtime-дельта включает selective transport fork, auth refresh, managed stream adapters и связанные
DI/import changes; она остаётся WIP и не означает завершения tasks или phase.

План и SPEC-002 привязаны к execution baseline `85073471`. До переноса затронутые Go-файлы в основном
checkout соответствовали исходной базе изменений; текущий целевой HEAD — `a9db772`. Перенос не
переаттестует review evidence на целевом HEAD. После переноса Go test/build/vet и runtime проверки не
запускались; до продолжения этапа 05 нужно сверить изменившиеся входы плана и записать актуальные
validations.


## Фиксация накопленного WIP — 2026-11-04

По явному запросу пользователя сохраняется текущая дельта в master отдельными коммитами
постановки/checkpoint и phase-1/task-1.1. Это фиксация промежуточной реализации, а не
завершение задачи, фазы или повторная аттестация всей постановки.

Проверки текущего рабочего дерева: целевые `go test -mod=mod` пакетов finam/client,
account_stream, price/provider, order_management и order_stream — PASS;
`go test -mod=mod ./...` вложенного fork — PASS. `go vet -mod=mod` тех же пяти
корневых пакетов — PASS. DI проверен только компиляцией (`-run '^$'`), не поведением.
Race-проверки AuthManager и вложенного fork — PASS, по одному прогону.
Полный VAL-TRANSPORT-LOCAL, phase/final validations и DB-интеграционные гарантии
этими проверками не подтверждены. Live broker и основная БД не использовались.

T-41 остаётся IN_PROGRESS; незавершённость transport/client-view boundary, wiring и
следующих фаз, описанная в предыдущем checkpoint, сохраняется.
