# Повторное ревью T-41: границы, код и параллельные worktrees

## Решения пользователя 2026-10-11 — r7

**DEC-41-011 ПРИНЯТО:** полноценное durable history recovery выделено в
[T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md); T-41 ограничена минимальным
runtime recovery ниже. T-82 не является условием завершения T-41.
**DEC-41-012 ПРИНЯТО простое решение:** единый account recovery epoch и пересоздание всех трёх
Order/Trade/Account handles при account recovery; новый Account apply ack обязателен.
Приняты решения постановки, не реализация и не runtime PASS. DEC-41-013 ПРИНЯТО пользователем
2026-10-11: рекомендованный raw-only intake позднего Trade с исходным provenance; последующий
актуальный resolver получает новый apply permit. Нормативная редакция — r16.


<a id="review-20261011"></a>

Дата: 2026-10-11. Режим: `$spec-code-review`, анализ и уточнение документов, без реализации.
**Вердикт: постановка пока не готова к планированию.** Принятые D1/D2/D3 и DEC-001…010 сохранены;
DEC-41-011/012 приняты в r7; DEC-41-013 принят в r8. Детальная проработка всех замечаний — [ниже](#detailed-solutions). Текущая дельта REQ/AC/CON r8 требует независимого SPEC-03;
этот авторский проход с правками не выдаётся за него. История предыдущего review сохранена ниже.

## Проверенные срезы и конфликтующие файлы

Все актуальные checkout имеют HEAD `b6cecce439f127894cab243e1c6f4942446ee539`. До правок сохранён
читаемый снимок документов и существенных исходников каждого дерева:
`/private/tmp/t41-review-20261011-ux16vykx/` (`main`, `session1-t53`, `session2-t62`, `session3`).
Это текстовое основание статического review, не runtime evidence. Исходники T-53 в session3 отсутствуют:
анализировать только эту копию означало бы пропустить реальное пересечение.

| Дерево | Фактическое состояние | Вывод |
|---|---|---|
| Основной `/Users/vdiditskiy/go/src/github.com/victor-diditskiy/finam-downloader` | master b6cecce + незакоммиченный T-53 code WIP | Это не чистый runtime HEAD; WIP не считать завершённым контрактом |
| session1 / `/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/e276/finam-downloader` | T-53 REQ r8 / AC r6 / CON r8; новая независимая проверка pending; код совпадает с main в проверенных DI/order_stream/position/raw-intake путях | Изменения постановки опережают реализацию; SCR-T53-012…020 не закрыты одним переносом |
| session2 / `/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/689f/finam-downloader` | T-62 расширенный proposal/review, открыты DEC-62-001/002/003; runtime provider не реализован | Свежий текст отличается от main и session3; старую копию proposal нельзя переносить поверх него |
| session3 / исходный `69b7` (срез до переноса) | Код HEAD без T-53 WIP, spec ранее скопирован из main | Документы T-41 r16 и связанные материалы перенесены в текущий `cd08`; его кодовый HEAD совпадает с локальным master |
| Старый `.claude/worktrees/session1` | чистый `ee66173`, прежняя ветка | Не является актуальной session1 T-53; не использовать как её источник |

Прямые текстовые пересечения будущей T-41 с T-53: `internal/di/{container,factory,robot_process}.go`,
`internal/trading_robot/order_stream/{trade_stream_provider,trade_stream_handler}.go`,
`internal/trading_robot/position/{book,shared,trade_recovery}.go`. Дополнительное семантическое
пересечение — `real_trade_streaming.go`, `events.TradeEvent`/новый raw envelope и GetTrades adapter:
T-53 намерена убрать потерю исходных чисел до raw intake; отсутствие diff в файле ещё не отсутствие работы.
Никакое слияние/пробное разрешение конфликтов не выполнялось: перечислены реальные WIP-пересечения
и будущие change surfaces, а не заявлены наблюдавшиеся Git merge conflicts.

Документарные пересечения: `spec/upcoming_backlog.md`, T-53 REQ/AC/CON, T-62 proposal/review и
связанные T-72/T-73 постановки. Соседние деревья не изменялись. Для включения брать дельту T-41,
а не копировать весь `spec` обратно: это затёрло бы более новые решения session1/session2.

## Карта существенных путей и владельцев

| Гарантия | Путь / место обеспечения | Проверка и пробел |
|---|---|---|
| Bar receive → delivery → обработка | adapter → realtime provider → subscriber queue → Engine.SendPrice → engine loop | R11: void send не подтверждает delivery/обработку; shared stream требует per-consumer watermark |
| Account freshness | handle-bound AccountFrame → reducer generation lock → store/dedup → ack → AccountRecoveryReady | T-50 применяет frame под lock, но нет TTL в ReadAccountState и нет production publisher |
| Order/Trade recovery | RobotProcess → Coordinator → PositionBook read/apply → store/position effects → Result | R03: post-check Result.Stale не отменяет уже совершённые effects |
| Trade raw/live/recovery | vendor AccountTrade → adapter → T-53 raw intake → attribution → T-34 apply | R19: сохранить raw precision и provenance; stale business apply отделить от raw-only intake |
| Placement | PositionBook → facade → executor → orderPlacer.PlaceOrder | R02 сохранён: RetryUnauthenticated + PlaceRetry в HEAD; T-41 убирает hidden retry, T-69 владеет durable outcome |
| Metadata | AssetService → будущий T-62 provider → T-72/T-73 | R20: T-41 предоставляет facade, не units/valuation; AllAssets не добавлять без consumer |
| Lifecycle | DI → RobotProcess.Start/Close → provider handles/queues → source-pass hooks | Сохранить T-53 hooks; bounded source-pass DB completion не доказывается текущим WithoutCancel |
| Inventory | scoped PositionStore.GetHeldPositionsByAccount → health/gate consumer T-41 | R16: T-63 уже включена; повторная migration не нужна, consumer acceptance остаётся |

Переходное правило T-80 применено: кандидаты broker-transport, account-reconciliation,
order-management, trade-accounting, reference-data, position-lifecycle, robot-lifecycle и risk-admission
не объявлены опубликованными. RECON-REQ-006 прямо допускает committed effects до проверки Stale;
его нельзя цитировать как доказательство более строгого REQ-INV-002 T-41. Непокрытые будущие
raw/metadata/gate обязанности остаются task-local. Старые domain skills с описанием vendor callbacks
и bool-sessionizer используются как навигация, не как evidence будущих гарантий.

## Существенные замечания

### T41-R16 — baseline ошибочно возвращал завершённые T-50/T-63 в незавершённое состояние

- Тип: противоречие документации; приоритет средний, высокая уверенность. Влияет на порядок работ,
  а не доказывает текущий торговый инцидент.
- Доказательство: прежние EVD-014/015 и status T-41 называют `GetHeldPositionsByAccount` WIP;
  на b6cecce метод находится в `internal/store/position_store.go:405`, coordinator path —
  `internal/trading_robot/position/trade_recovery.go:65`. T-63 final-verification r5 — готово;
  T-50 status — COMPLETE, integration описана коммитами `705fc88`/`c34b4a3`.
- Контрпример: план начинает заново migration/backfill либо ждёт «реализации T-50», хотя consumer API
  уже доступно. Обратная ошибка — принять наличие T-50 за готовый T-41 publisher.
- Простое достаточное решение: исправить source snapshot/статусы, сохранить consumer tests T-41.
  Полное: переисполнить соседние suites только при изменении их влияющих входов; сейчас не требуется.
- Владелец/приёмка: T-41 documentation; читатель отличает включённый API от непроверенного нового wiring.
- **Статус: SPEC CLARIFIED.** EVD/status/handoff обновлены; новый runtime PASS не заявлен.

### T41-R17 — D1 ссылается на scheduler и TTL, которых T-50 не поставила

- Тип: пробел границы/зависимости; высокий риск, высокая уверенность по коду и контракту.
- Доказательство: proposal строки 11–12, REQ RISK-001 и AC-EDGE-003 обещают periodic T-50 catch-up и
  «t-50 TTL». `internal/di/robot_process.go:599–639` вызывает catch-up на startup/order/trade loss;
  `:670` проверяет boolean Fresh без возраста. `internal/account_stream/reducer.go:232` возвращает
  сохранённый Fresh; account-reconciliation L-001 явно описывает отсутствие TTL. T-36 R1 владеет
  `account_state_max_age` и admission-age check. Legacy Runner reconciliation не доказывает единый
  периодический coordinator: T-41 как раз запрещает самостоятельные обходы.
  Дополнительно `internal/di/container.go:43` вычисляет `tradesRecoveryWindow` при сборке;
  `robot_process.go:957` повторно читает те же start/end. Это подтверждённый существующий предел
  источника (TRADES L-006), а не дефект ещё не написанного scheduler.
- Контрпример: после единственного Account ack поток молчит, Order/Trade channel не закрылся;
  время проходит, а ни новый coordinator call, ни отзыв Fresh из проверенного wiring не следуют.
  Положительный TTL gate из названия поля не появляется. Если добавить только timer, сделка после
  construction-time end не попадёт ни в один новый GetTrades проход. Limit без доказанного полного
  чтения также нельзя считать account-wide completeness.
- Без решения обещанная mitigation D1 не обеспечена; ослаблять AC или объявлять T-50 неисправленной нельзя.
- Простое: оставить scheduler/TTL соседям и честно блокировать соответствующие AC/integration до их
  поставки. Полное: T-41 добавляет periodic trigger существующего coordinator и возрастной check,
  policy source/default/startup validation согласованы с T-36; T-50 второй scheduler не получает.
- Рекомендация: второй вариант, без net-сверки, reservations и instrument TTL. Дополнительный объём —
  process timer/config, актуальное bounded read window на проход, lifecycle/cancellation/coalescing
  и clock/DI tests сверх уже нужных event triggers. Полнота всей истории/новый cursor protocol не
  добавлены; при недоказанном coverage сохраняется incomplete. Исправление source-window следует
  согласовать на DI boundary T-50/T-53, без второго reader/coordinator.
- Приёмка: тихий канал вызывает bounded periodic catch-up; возраст `<T`, `==T`, `>T` проверяется по
  исходному ReceivedAt, dedup live ack обновляет evidence, probe/dequeue не освежают; GetTrades
  следующего прохода включает сделку после старта процесса и не подтверждает усечённую историю.
- **Статус: ПРИНЯТО DEC-41-011 в r7; ниже история исходного review.** Вариант запрошен пользователю, прежний D1 не переоткрыт по существу.

### T41-R18 — у независимых streams нет однозначного отображения в одну RECON identity

- Тип: архитектурный пробел; высокий риск недоступности и неправильного fencing, высокая уверенность
  в неоднозначности, это не наблюдавшийся runtime incident новой реализации.
- Доказательство: REQ-REC-010 обещает новое subscription поколение каждого handle;
  `internal/di/robot_process.go:643–685` хранит один triple на account;
  `internal/account_stream/account_streaming.go:83–104` фиксирует triple при открытии;
  reducer `:359–365` отвергает несовпадающий triple. REQ-FUNC-009 и INV-002 требуют auth fencing,
  но price после refresh предлагается пересоздавать лишь «при необходимости».
- Контрпример: local Trade reconnect повышает общий subscription counter с 1 до 2; здоровый Account
  handle навсегда несёт 1. Catch-up успешен, но каждый его новый Account frame отвергается. Если же
  ничего не повысить, без отдельного incident token late Trade completion может принять новый incident
  за уже подтверждённый. Аналогично global auth++ делает старый price handle stale, даже если он не idle.
- Простое: общий recovery epoch, пересоздание всех account handles и повторный ack; цена — churn и
  ожидание редкого Account frame после любого Trade/Order отказа. Полное/рекомендуемое: per-handle
  identity, RECON subscription означает Account handle; Order/Trade incident token отдельно fencing
  results/reasons, чтобы тот же RECON key не позволял старому success снять новый incident.
- Дополнительный объём: explicit scope/mapping + независимые local-reconnect DI tests; не T-53 pass ID,
  не новый durable registry. При любом варианте auth-affected handles согласованы с INV-002;
  здоровый price старой auth identity нельзя молча перестамповать.
- Владелец: T-41 publisher/providers, T-50 consumer contract. Приёмка: только Trade reconnect при
  живом Account, затем late callback старого Trade; новый recovery reason не снимается старым success.
- **Статус: ПРИНЯТО DEC-41-012: общий epoch; ниже альтернативы сохранены как история.**

### T41-R03 — повторно открыт по новым evidence effect boundary и activation ordering

Прежнее исключение unary GetAccount (D3) сохранено; новое основание — уже реализованный coordinator
и позднейший CON-CONC-003, а не повтор старого предложения.

- Тип: противоречие REQ/CON и недостаточное место обеспечения; высокий риск, высокая уверенность.
- Доказательство: `account_reconciler/coordinator.go:113–153` проверяет generation вокруг opaque source;
  `position/order_apply.go:56–80` внутри source вызывает Apply и markAllReconciled;
  `position/trade_recovery.go:180–233` читает и применяет trades без generation capability.
  `TestCatchUpFencesChangedGeneration` (`coordinator_test.go:46`) проверяет только Stale/Successful.
  RECON-REQ-006 прямо не обещает rollback effects. Прежний CON-CONC-003 ждал required ack до activation,
  тогда как REQ-CONC-006 держал N+1 events в quarantine, а D3 требует live reducer ack.
- Контрпримеры: read N задержан → cutover N+1 → source N пишет order/position/gate → Result.Stale;
  либо N+1 frame уже в quarantine, но dispatch ждёт его ack и ack ждёт dispatch.
- Простое достаточное решение: linearized source effect admission/drain относительно fencing;
  отдельно publication/fencing → Order/Trade catch-up → merge/dispatch N+1 → Account ack → readiness.
  Cancellation или post-check не заменяют этот барьер. Committed до cutover данные не откатывать.
- Полное: durable transactional multi-source snapshot не нужен и был бы новым объёмом; не включён.
- Владелец: T-41 integration поверх T-50. Дополнительны source/DI barriers и effect-ledger tests,
  не реализация второго coordinator. AC-CONC-006/009 и REQ-REC-010/CON-CONC-003 уточнены.
- **Статус: SPEC CLARIFIED; IMPLEMENTATION NOT_RUN.** Raw-only exception принято DEC-41-013 в r8.

### T41-R11 — повторно открыт по реальному consumer ack и разным watermark

- Тип: пробел исполнимой приёмки; высокий риск пропуска gap, уверенность высокая по API.
- Доказательство: `realtime_provider.go:665–684` вызывает void subscriber.SendPrice;
  `engine/engine.go:496–527` возвращает и при отмене/закрытии, и после enqueue. Обработка в loop
  (`:327–383`) отдельная; даже lastProcessed ставится до HandleCandle. REQ-DATA-002 говорит
  «подтверждённо обработанный interval», AC-HAPPY-003 использует один watermark shared stream.
- Контрпример: consumer A принял бар, B отменён до приёма; producer считает оба void return успехом
  и продолжает gap-fill после watermark A. B лишается интервала. Enqueue перед остановкой engine
  также не доказывает обработку.
- Простое достаточное: различимый delivery outcome и per-consumer watermark; при обещании processed
  нужен отдельный ack соответствующего этапа. Граница private API определяется исполнителем.
- Полное: durable exactly-once strategy effects не требуются, в T-41 не добавлены. Объём к уже
  запланированному queue/gap-fill — изменение subscriber/engine seam и negative ack fixtures.
- Владелец: T-41 price provider/engine integration. Приёмка: два watermark, отмена, closed consumer,
  queued-but-not-processed frame; один быстрый consumer не подтверждает gap медленного.
- **Статус: SPEC CLARIFIED** через AC-HAPPY-002/003 и constraints §23; runtime NOT_RUN.

### T41-R19 — T-53 raw/provenance не переживают перенос transport автоматически

- Тип: риск интеграции и открытая семантическая граница; высокий риск потери facts/precision,
  высокая уверенность в пересечении, будущий конфликт runtime не объявляется инцидентом.
- Доказательство: session1 CON-012/REQ-021/022 требуют envelope до conversion;
  `order_stream/real_trade_streaming.go:103–133` теряет price precision/size presence ещё до handler,
  тот же converter используется GetTrades. В T-53 WIP `raw_intake/coordinator.go:247–252` выбирает
  `CurrentOrBegin(account)` во время intake; `:195–203` завершает текущий pass по account.
  Provider `:317/569` начинает pass после запуска reader/handle. T-53 CON-011 уже отделил per-pass ID
  от RECON identity: это принятое решение, не вопрос для повторного согласования.
- Контрпример: event N стоит в queue, N+1 меняет keeper, затем event N получает provenance N+1;
  поздний end N закрывает current N+1. Другой сценарий: переписанный T-41 adapter пропускает только
  TradeEvent, и raw ledger получает float64/zero вместо исходных чисел. Наконец, буквальный no-op
  старого frame T-41 конфликтует с возможностью сохранить уже полученный broker fact в T-53.
- Простое сохранение контрактов: transport и source-pass immutable identity раздельны; start/end hooks
  связаны с handle; raw envelope перед legacy converter, bounded hooks. Это уже REQ-COMP-011/AC-COMP-011.
- Принятый выбор DEC-41-013: raw-only сохранение без robot effects/readiness.
  Рекомендовано raw-only и apply через актуальный recovery/resolver; durable source payload — T-53,
  guard live/catch-up — T-41. Это не отменяет account validation, attribution CAS или T-79 crash boundary.
- Полное: durable ingest-before-any-queue/drop и end-to-end delivery guarantee расширили бы scope;
  T-53 не обещает сохранение ещё не доставленного из transport queue, поэтому это не добавлено.
- Приёмка: raw precision/presence, overlap pass start/end, stale live/catch-up, отказ intake без apply;
  fake pass store stall не задерживает Close сверх deadline. При совместной поставке contract fake
  дополняется реальным T-53 graph, текущий WIP не считать PASS.
- **Статус: PRESERVATION CLARIFIED; ПРИНЯТО DEC-41-013 для late raw-only.** Findings SCR-T53-012…020
  остаются у T-53, повторная реализация их исправлений в T-41 не предлагается.

### T41-R20 — граница T-62 требует совместимого facade, но не нового блокирующего ребра

- Тип: риск изменения/ownership, средний приоритет, высокая уверенность по proposal session2.
- Доказательство: session2 R3/R5 оставляет DEC-62-001 (provider/классы) открытым; R4 определяет
  metadata version/freshness, DEC-62-003 разделяет полноту net/sizing. T-41 REQ-COMP-007 требует всех
  live consumers за manager, а selective allowlist задаётся фактическими потребителями.
- Контрпример: будущий T-62 provider сохраняет raw Asset client до T-41 cutover; либо T-41 начинает
  самостоятельно требовать готовый InstrumentRiskSpec до raw Trade intake/price transport validation.
- Простое достаточное: bounded generation-bound Asset facade и task-local provider contract tests;
  T-62 отвечает за units/provenance/metadata validation, T-41 — transport generations и retries.
- Полное: совместная real-provider integration после выбора DEC-62-001, если provider войдёт в scope.
  Включать AllAssets/catalog/storage или valuation в T-41 заранее не требуется.
- Владелец/приёмка: T-41/T-62; stale facade не вызывает RPC, исходные metadata не преобразуются в
  guessed units, отказ instrument validator не уничтожает raw trade.
- **Статус: SPEC CLARIFIED** через REQ/AC-COMP-012; DEC-62-* сохраняются у session2.

<a id="decisions-20261011"></a>

## Решения пользователя

| ID | Решение | Риск без закрытия | Простое решение | Полноценное решение | Рекомендация и компромисс |
|---|---|---|---|---|---|
| DEC-41-011 | ПРИНЯТО: минимальный runtime recovery в T-41, durable coverage в T-82 | Неполнота history | REQ-REC-012 | T-82 | Раздельная поставка, T-82 не блокирует T-41 |
| DEC-41-012 | ПРИНЯТО простое решение | Ложный recovery success | Общее account epoch, заменить три handles | Независимые handles — не выбрано | Дополнительный churn и ожидание Account ack |
| DEC-41-013 | ПРИНЯТО: raw-only late Trade после fencing | Потеря raw fact либо запрещённые business effects | Drop всего stale frame до raw intake | Raw-only intake с исходным provenance, business apply только актуальным recovery | Второе; требует явного разделения effect classes |

Историческая рекомендация первого прохода по ADR-005/006 (блокер снят в детальной проработке ниже): физический helper остаётся T-41, нормы intervals — reference-data, использование health —
robot-lifecycle, admission policy — risk-admission, reason keys — у producers. Передача доменной нормы
не принята автоматически; описание выбора физического пакета само по себе её не совершает.

## Порядок работ без циклов

1. Уже включённые T-50/T-63/T-65 сохраняются как выполненные входы; T-41 проверяет своих consumers.
2. T-41 transport/fork/publisher можно разрабатывать независимо от полного T-53/T-62/T-73.
3. T-53 и T-41 координируют raw envelope, hooks, fencing и общий DI/recovery diff; это контрактная
   связь, не ожидание полного T-53 до начала T-41. T-53 raw precision ещё не реализована.
4. T-62 и T-41 координируют Asset facade; не создавать цикл через T-72/T-73. T-62 choices не решать здесь.
5. T-69 блокирует именно production enablement full reconnect. Механизм и его fake tests T-41 допустимы
   раньше; approved D2 не снимается. T-48 владеет deadline, T-76 — trade-derived close sizing.
6. Net/watermark и risk admission T-73/T-36 не объявлять реализованными из успешного transport recovery.

## Проверки и ограничения

Статически прослежены production entrypoints/alternatives, consumers, callback/queue и source apply,
повторы/cutover/cancel, account scoping и WIP соседей. Existing generation tests прочитаны как evidence
своего oracle; тесты, broker, рабочая БД, миграции и кодогенерация не запускались. Build/race/runtime —
NOT_RUN, не PASS. Upstream implementation v0.8.1 повторно не исследовалась: прежние R06/R09 сохраняются
историческим evidence, новый review не заявляет проверки новых версий API. Отдельная полноценная проверка
всех AC T-41 относится к SPEC-03/реализации, не подменяется данным отчётом.

Изменения r5 — уточнения перечисленных границ; открытые варианты не внедрены, план/status execution не
создавались. Итоговые документарные проверки и состояние соседних файлов фиксируются в status.md.

<a id="detailed-solutions"></a>

## Детальная проработка по запросу пользователя

Продолжение 2026-10-11: «проработай детально каждую проблему, либо исправь сам, либо опиши проблему
подробнее, предложи простое и полноценное решение и подсвети риски». Это продолжение review документов,
не выбор всех предложенных вариантов и не запуск implementation flow. Новая нормативная редакция — r6.

### Обновившиеся входы

Main теперь содержит более свежий T-53 status: SPEC-006 — ГОТОВО К ПЛАНИРОВАНИЮ по F-012…014,
без runtime PASS и без одобрения plan r4. Session1 всё ещё содержит предыдущий статус. Исправления
реализации не внесены; examined runtime files не изменились. Это смена источника свежей документации,
не повод копировать старый session1 status назад в main.
В session2 начат task-flow T-62: task/status и requirements r1, этап 00 ждёт DEC-62-001/002/003;
provider всё ещё не реализован. T-41 этот flow не запускает и его решения не подменяет.
Baseline собственных документов до данного прохода: `/private/tmp/t41-detail-baseline-c4p105e8/`.

### R16. Уже поставленные зависимости — исправлено самостоятельно

**Проблема:** слово «есть в дереве» раньше смешивалось с тремя разными состояниями: реализация в HEAD,
непринятый WIP и работающая схема БД. Это могло привести к повторной миграции или ложному ожиданию.
**Простое решение:** T-50/T-63/T-65 остаются выполненными входами; T-41 проверяет только свою новую
проводку и потребление API. Оно уже внесено в baseline/requirements/status/handoff/backlog.
**Полноценное решение при будущей интеграции:** сравнить влияющие входы с зафиксированным evidence,
запустить затронутые consumer/source suites на итоговом коде. Не перепроходить весь соседний flow и
не выполнять миграции основной БД ради проверки документов.
**Риски:** исторический PASS не доказывает совместимость нового transport; импорт всего каталога spec
может затереть свежие решения session1/session2. Отдельное evidence новой интеграции остаётся обязательным.
**Приёмка:** существующее API вызвано из T-41 с account scope; отсутствуют competing migration/backfill.
**Статус:** документарный дефект закрыт. Никакой новой runtime готовности этим не заявлено.

### R17. Периодическое восстановление, окно GetTrades и TTL — DEC-41-011

Это три связанные, но не взаимозаменяемые функции:

| Функция | Что уже есть | Чего не хватает |
|---|---|---|
| Запуск догона | Coordinator T-50, startup/loss triggers | Process-level periodic trigger и координация с incident triggers |
| Чтение пропущенных trades | GetTrades через `brokerTradesReader` | Новый end на каждый source pass; предел покрытия окна/limit |
| Свежесть account для допуска | ReceivedAt/AppliedAt/identity/ack T-50 | Проверка возраста и policy; boolean Fresh сам не истекает |

**Последовательность отказа:** процесс стартовал в 10:00; reader хранит end=10:00. В 10:10 потерян Trade,
канал не закрыт. В 10:15 простой timer вызывает прежний reader и снова получает только данные до 10:00.
При этом Account frame от 10:01 всё ещё имеет Fresh=true. Ни число успешных RPC, ни timer не доказывают
восстановление Trade или свежесть счёта. При длинном outage фиксированный lookback дополнительно теряет
начало разрыва, даже если end обновлён.

**Простое безопасное решение, если не расширять поставку T-41:** явно оставить эти AC заблокированными
до согласованной поставки scheduler/age check соседним владельцем. Закрытый gate и alert сохраняются;
D1 нельзя объявить выполненным. Цена — T-41 не принимается полностью. Это честная остановка, не исправление.

**Минимальное исполнимое решение в T-41, рекомендовано:**

1. Один account-local runtime trigger вызывает существующий T-50 coordinator; timer задаётся конфигом,
   имеет process context, конечный budget, jitter и coalescing. Timer не создаёт второй reader/retry owner.
   Startup/loss/periodic запросы проходят одну оркестрацию; busy период не создаёт очередь из M проходов.
2. Окно вычисляется при начале каждого реального source pass, фиксируется до его завершения и входит
   в provenance. Его end не берётся из времени construction процесса. Overlap допускается и дедуплицируется
   по broker fact identity. Retry текущего pass не меняет его окно незаметно для completeness.
3. Конечный horizon и limit не доказывают полноту всей истории. Если recovery выходит за доказанный
   интервал или источник может быть усечён, gate не открывается на «пустом успешном ответе»; сохраняются
   incomplete/диагностика. Known-order fill coverage T-50 не подменяет полноту внешних raw trades T-53.
4. Возраст считается от ReceivedAt успешно применённого текущего Account frame; enqueue/dequeue/probe
   и повторное чтение persisted snapshot не освежают его. При `<max_age` допустимо fresh evidence,
   при `>=max_age` — stale. Нулевая/будущая недостоверная отметка не даёт случайного fresh.
5. Не делать T-41 зависимой от работающего T-36 ради TTL: это создало бы цепь T-41 → T-73/T-59/T-36 →
   T-41. Один валидированный policy/config contract можно потреблять уже сейчас, а runtime admission
   T-36 подключить позже. T-41 не выбирает финансовые лимиты; числовой TTL/default должен быть явно
   определён в выбранной поставке, здесь значение не выдумывается.

**Полноценное дальнейшее решение:** устойчивый source cursor/coverage с restart recovery, bounded
pagination и доказанной обработкой границ брокерского API. Это расширяет source/ledger слой и требует
контракта T-50/T-53; не равно broker/local net watermark T-73. Не включать его автоматически ради timer.
**Риски минимального:** длительный разрыв может потребовать ручного recovery и оставить open blocked;
слишком короткий TTL блокирует законно молчащий Account stream, слишком длинный допускает старые данные;
слишком частый timer расходует лимит API. **Риски полного:** ложный cursor при incomplete, потеря пограничных
facts, отдельная persistence/retention и больше SQL/restart проверок.
**Объём:** минимальный — DI/reader window/runtime trigger/age predicate/config/clock tests;
полный — source persistence и API pagination сверх этого. Новая risk-policy/strategy не нужна.
**Приёмка:** trade после старта, повтор overlap, interval beyond horizon, exact TTL, shutdown во время
pass, несколько loss во время timer, account A slow при прогрессе B. Тестовый limit-hit не объявляется
полным покрытием без отдельного доказательства. **Статус:** разделение T-41/T-82 принято; ложное «это уже T-50» исправлено.

### R18. Поколения и новый incident при уже работающем catch-up — DEC-41-012

**Проблема:** scalar subscription в RECON triple не описывает три независимо сменяемых handle.
Присваивать новый scalar всему счёту при смене только Trade ломает живой Account frame; оставить scalar
без дополнительной защиты позволяет старому recovery result снять новый reason.

**Простое решение:** единый account recovery epoch. При любом Order/Trade/Account reconnect
пересоздаются все три account handles, RECON identity отзывается целиком, новый Account ack обязателен.
Существующий coordinator key различает epochs без изменения. **Риски:** лишние Subscribe/catch-up,
очереди и API quota; частый Trade flap постоянно сбрасывает Account freshness, даже если Account был здоров.
Долгое молчание нового Account — длительная безопасная блокировка open. Price/auth всё равно требуют
собственной явной области поколений; account epoch не решает global auth сам по себе.

**Полноценное решение, не выбрано пользователем:**

- `auth` и `transport` принадлежат process manager; subscription counter принадлежит конкретному
  `(account, stream kind, symbol/timeframe при наличии)` handle. Каждый frame содержит immutable snapshot.
- RECON subscription scalar относится к Account handle. Order/Trade reconnect не перестамповывает
  этот handle, но повышает account recovery incident revision, закрывает свой reason и требует новый pass.
- Для result сохраняется revision, **с которой реально начался общий pass**, а не revision присоединившегося
  caller. Успех снимает reason лишь при совпадении required revision и актуальности всех входов.
- Критическая деталь: `Coordinator.CatchUp` объединяет одинаковый key, а не знает incident revision.
  Поэтому новый incident во время pass помечает demand dirty; старый pass завершается и удаляется из
  coordinator, затем выполняется ещё один реальный pass, покрывающий накопленные incidents.
  Просто обернуть возвращённый старый Result новым incident ID недопустимо.
- Оркестратор сериализует/coalesce calls, но не дублирует source retry T-50. Один trailing pass на
  накопленную demand, дальнейшие changes снова dirty; всё ограничено общим budget, без рекурсивных goroutines.
- Только stale-generation post-check недостаточен: sources используют effect boundary R03. Identity
  setter/reducer/handle открываются под publication barrier, frames запрещены во время несовпадения snapshots.
- При global auth++ все handles, подпадающие под auth fencing, пересоздаются, включая здоровый price.
  «Оставить старый handle и дать ему новый auth label» запрещено. Исключение потребовало бы новой нормы.

**Полная альтернатива:** расширить RECON key вектором Order/Trade/Account generations и incident revision.
Это меняет потребляемый T-50 API и его tests; не требуется, если достаточна корректная trailing-pass orchestration.
**Риски полноценного:** lost wakeup при очистке dirty, неверное присвоение revision joined result,
неограниченный storm при частых incidents. Нужны deterministic barriers, а не только `-race`.
**Приёмка:** pass P начал чтение → Trade loss I → запрос присоединился → P success не снимает I →
после P запускается Q с новым read → только Q может снять I. Затем проверить второй incident во время Q,
late callback N, живой Account при Trade reconnect и global auth при свежем price.
**Объём:** publisher, per-handle identity и bounded orchestration вокруг прежнего coordinator; durable
реестр не нужен. **Статус:** выбран простой общий epoch; недостаточность «одного incident token» исправлена в рекомендации.

### R03. Эффекты старого поколения и порядок активации — уточнено самостоятельно

**Проблема A:** source уже выполняет SQL/in-memory/gate effects, а `Result.Stale` возникает лишь потом.
**Проблема B:** ожидание Account ack при quarantined Account frame замыкает процесс.

**Простое достаточное решение:** lease/permit на business apply, сериализованный с cutover. Нельзя
поставить один `if generation == current` перед SQL: между проверкой и commit останется TOCTOU.

1. Начало cutover закрывает new placement и новые apply permits N. Старые reads могут закончиться,
   но без permit не входят в business apply. N+1 пока готовится в bounded quarantine.
2. Уже выданные permits N охватывают **полный** effect scope: commit, применение committed snapshot
   в память, metrics и gate update. Эти effects считаются предыдущими относительно публикации N+1.
3. Cutover ждёт их завершения с deadline. При timeout/unknown write outcome N+1 не объявляется current
   успешным поколением, open остаётся blocked. Нельзя обещать одновременно мгновенную публикацию,
   отсутствие post-cutover effects и произвольно зависший старый writer.
4. После drain атомарно публикуется identity N+1 на admission/reducer boundaries. Никакой network call
   не выполняется под DB transaction; shared map mutex не держится в ожидании. Account-local guard
   не блокирует другой account, кроме осознанного process-wide transport change.
5. Order/Trade catch-up N+1 → merge/dispatch → Account reducer ack → снять только свои reasons.
   Business admission всё это время закрыт; dispatch и разрешение новой торговли — разные границы.

**Неуспешная ветка:** incomplete source оставляет quarantine до finite deadline/capacity, затем recovery
возвращает degraded, а не ждёт бесконечно. «Пустить live, чтобы healed catch-up завершился» — отдельный
вариант source ordering, не тихое ослабление прежнего barrier. Если источник неполон из-за attribution,
прогресс resolver принадлежит T-53, а не подделанному success T-41.

**Полноценное решение:** типизированные generation-bound apply capabilities на всех live/catch-up входах
и короткая commit/publication arbitration для каждой операции. Оно уменьшает время широкого drain,
но требует адаптации handlers/source adapters. Durable multi-source transaction/rollback прошлых фактов
не нужны; unknown commit нельзя исправить локальным lock.
**Риски простого:** долгий/непрерываемый consumer задерживает cutover, зато fail-closed. **Риски полного:**
пропущенный прямой entrypoint или release permit до последнего gate update создаёт обход. Требуется
проверка всех callers, включая live, catch-up, late resolver и сохранённые callbacks.
**Приёмка:** old read до permit; old SQL после permit; timeout drain; commit unknown; late metrics/gate;
Account ack только после dispatch; incomplete catch-up; независимый account B.
**Статус:** r6 уточняет REQ-REC-010/CON-CONC-003 и AC-CONC-006/009. Код не исправлен этим review.

### R11. Подтверждение цены — что именно означает ack

**Проблема:** три разные стадии были названы «доставлено/обработано»: enqueue, consumer processing и
торговое решение. В `engine.go:337` handledMinute продвигается до `HandleCandle`; возврат SendPrice
вообще ничего не сообщает. Повтор после потери ack может повторить уже выполненный side effect.

**Простое достаточное решение в прежнем scope:** typed delivery receipt с разными исходами
`accepted/rejected` и отдельным processing/dedup ack для watermark. Имена illustrative, не новый API.
Ack связан с consumer incarnation, generation и interval; текущий forming-bar update не закрывает
completed-bar watermark. Новый consumer не наследует processed progress старого только по robot ID.
Provider продвигает только соответствующий consumer watermark; глобальный максимум запрещён.

**Ack timeout — unknown:** consumer мог принять и обработать bar, но не вернуть ack. Timeout не даёт
права повторно вызвать стратегию или брокера. Медленный consumer деградирует, producer сохраняет
неподтверждённый gap; late актуальный ack может завершить receipt по правилам lifecycle, stale ack не
переписывает нового consumer. Bounded количество outstanding receipts и cancellation обязательны.
Гарантия T-41 — доказанный progress delivery/history, не exactly-once денежных effects.

**Полноценное решение:** отдельная history merge API/receipt ledger в пределах incarnation, позволяющая
дополнить историю без повторного вызова trading decision, и отдельно live processing ack. Это затрагивает
engine/provider/strategy boundary заметнее. Текущая `cachedCandle` определяется относительно startup
brokerTime (`engine.go:327`), поэтому новые gap-fill bars после старта не становятся безопасной историей
автоматически. Исторические close-пути также могут обрабатывать cached candles: нельзя молча заменить
их общей политикой «history никогда не делает close». Такая смена поведения потребует отдельного решения;
минимальная рекомендация сохраняет существующие правила и не обещает exactly-once через restart.

**Риски простого:** больше degraded случаев при unknown ack; нужен безопасный recovery consumer,
не слепая повторная отправка. **Риски полного:** изменение порядка history/strategy и T-48 close behavior;
это нельзя спрятать внутри transport refactor.
**Приёмка:** A processed/B canceled, enqueue без processing, duplicate/dedup, strategy error после
частичного effect, lost ack, поздний ack старой incarnation; отсутствует повтор broker call только из-за
timeout доставки. **Объём:** простой — provider/subscriber/engine ack seam и fixtures; полный — отдельный
history merge interface. **Статус:** минимальные запреты/границы уточнены r6; полный history redesign не принят.

### R19. Raw Trade, provenance и late event — DEC-41-013

**Проблемы сохранения контрактов исправляются без нового выбора:** raw envelope должен попасть в T-53
до Float64/zero normalization; account проверяется по payload и подписке до stamping; каждый event
несёт свой pass. `End(account)` нельзя применять к N+1 из callback N — нужен end конкретного pass/handle.
Generation ID T-53 — непрозрачный per-pass provenance, не больше/меньше transport generation.

**Простое решение для спорного late Trade:** полностью отклонять N после fencing, учитывать rejected
событие и требовать catch-up. **Риски:** source window/limit может не вернуть факт, особенно external;
T-53 не гарантирует intake факта, который transport не передал. Readiness не должна утверждать полноту
лишь из успешного drop. Этот вариант сохраняет буквальный старый no-op T-41, но хуже для сохранности facts.

**Рекомендованный вариант ПРИНЯТ пользователем (DEC-41-013):** разрешить N raw-only intake:

- Только payload с доказанным account и исходным pass; отсутствие provenance отражается явно,
  не подставляется current N+1. Presence/числовые строки сохраняются без coercion.
- Разрешены insert/dedup raw immutable fact и provenance/diagnostic outcome. Запрещены position/order
  mutation, financial recalc, freshness/gate update и inline resolver/ApplyTrade от старого callback.
- Durable raw insert не вызывает автоматически бизнес-эффекты. Позже актуальный resolver/catch-up
  проверяет attribution/external disposition и получает **новую** apply capability R03; transport ID
  исходного доказательства сохраняется, но не даёт бессрочного разрешения на apply.
- Ack raw durable success не равен business success. Ошибка intake не разрешает apply этого факта;
  другая валидная запись batch не теряется из-за одного плохого payload.
- Raw-only drain имеет отдельные finite очередь/timeout и redaction; shutdown не ждёт бесконечно.
  Уже полученный факт не означает гарантированную сохранность всех broker facts при падении до intake.

**Риски полноценного:** случайный inline apply в общем handler/resolver и замаскированный current pass;
дополнительные raw writes от старых handles, требующие bounds. Дубли арбитрируются T-53, а не Drop по
generation. Сохранение raw ledger не исправляет crash window attribution→T-34 apply (T-79).
**Полное end-to-end решение сверх рекомендации:** ingest до любой volatile queue с durable receipt,
restart/replay и broker coverage protocol. Это новая значительная работа T-53/T-79, не T-41 автоматически.
**Приёмка:** N raw сохраняется, zero business effect; N+1 catch-up безопасно dedup; external disposition
не обходится; late End N не завершает N+1; restart/unknown intake не выдают ложный apply success.
**Статус:** preservation описано REQ/AC-COMP-011; исключение принято DEC-41-013 и закреплено REQ/AC-COMP-013, CON-DATA-006.

### R20. T-62 и transport facade — исправлено в границах, решения T-62 сохранены

**Простое достаточное:** T-62 зависит от узкого Asset interface, T-41 подставляет manager-backed facade.
Facade получает разрешение текущего поколения на каждый вызов; retained capability N отказывает после
cutover, вместо хранения raw generated client. Timeout относится к RPC; instrument TTL к metadata.
T-62 provider имеет собственную refresh revision для публикации snapshot; это не transport generation.

**Полноценное:** при реализации выбранного provider провести совместные tests на несколько Asset RPC,
stale/cancel response, account-scoped metadata и publication freshness. Transport response N, поздно
возвращённый после cutover, не становится «новым metadata success» только по времени завершения; facade
и provider проверяют свои независимые tokens. Повтор read-only разрешается общим transport budget,
не вторым бесконечным retry T-62. GetAsset/GetAssetParams freshness не склеивается датой последнего RPC.

**Риски простого:** fake facade доказывает контракт, но не фактическую проводку будущего provider.
**Риски полного:** дополнительные API могут быть недоступны, scope класса/полнота ещё не согласованы;
не включать AllAssets/full catalog заранее. Неверные units не компенсируются свежим JWT.
**Приёмка:** вызов старой capability без RPC; поздний metadata refresh не переписывает актуальный snapshot;
неизвестные units остаются отказом T-62, но raw Trade сохраняется по T-53.
**Статус:** REQ/AC-COMP-012 достаточно для T-41; DEC-62-* не блокируют transport. Runtime consumer,
если появится до приёмки T-41, включается в обязательный inventory. Другого metadata writer не создавать.

### ADR-005/006. Владельцы helpers — лишний blocker снят самостоятельно

**Проблема:** вопрос физического пакета был смешан с публикацией постоянного domain contract.
ADR уже выбрали `tradinggate`/`session` и owner T-41, поэтому повторное согласование пакетов не нужно.
**Простое решение:** сохранить эти task-local owners и reason/policy boundaries, сослаться на нормы
соседей. Внесено в requirements/constraints/status; вопрос больше не блокирует планирование T-41.
**Полноценное:** позднее передать подтверждённые нормы постоянному владельцу по maintenance.md,
обновив coverage и pointers. Это документарная поставка после подтверждения, не новый runtime.
**Риск:** автоматически отдать schedule reference-data неверно — текущий r01 явно исключает realtime
broker schedule. Новое распределение нормы здесь не объявляется принятым.

### Контроль остальных прежних замечаний

Прежние принятые решения не переоткрываются без нового evidence. Ни одно исправление текста ниже
не является исправлением работающего кода; runtime T-41 ещё не реализован.

| ID | Простое решение в принятом scope | Полноценное / предел | Остаточный риск и проверка |
|---|---|---|---|
| R01 | Intent + ранний и финальный gate + обязательная broker boundary | Capability admission с сериализацией относительно drain | Проверка до вызова без admission arbitration оставляет TOCTOU; zero calls после revoke |
| R02 | Один mutating RPC на attempt, убрать оба retry, unknown не превращать в failure | Durable outcome/resolver — T-69 | Production full reconnect off не лечит timeout обычного Place; проверить facade→executor→placer и late response |
| R04 | Interval checker `[start,end)`, ActiveFrom/ValidUntil | Общий provider для health/price | Ошибка schedule — bounded fail-safe, не ежедневный reconnect storm |
| R05 | Принятый D1: silence не failure, periodic catch-up/age check | Heartbeat/rotation вне scope | R17 обязан закрыть реальную mitigation; не считать тихий stream доказанно healthy |
| R06 | One-attempt managed stream, один buffered terminal outcome | Общий lifecycle core четырёх streams | concurrent Start/Close/EOF/Subscribe error; не ждать собственной goroutine |
| R07 | Узкие facades без raw clients, guard каждого вызова | Lease registry/drain | Retained view и late unary response N проверяются после cutover; правило только в комментарии не защита |
| R08 | RobotProcess owner + rollback + общий shutdown deadline | Полный resource ledger startup steps | Bounded возврат Close не значит насильственное завершение произвольной goroutine; terminal draining видим |
| R09 | Selective module + local replace + две проверки модулей | Отдельный repo/tag позже | Root test не покрывает nested module; migration imports и licensing отдельно проверяются |
| R10 | Bounded per-consumer queue, same-interval coalesce, detach stall | Reattach с per-consumer gap/receipt R11 | Нельзя лечить зависший handler goroutine на каждый callback: resource bound и cooperative cancel нужны |
| R12 | Один budget owner каждого уровня | Process-wide incident/circuit/coalescing | Проверить сумму сетевых attempts, не только счётчик одного wrapper; periodic trigger не новый retry |
| R13 | Field-level reasons и persisted account inventory | Consumer integration поверх завершённой T-63 | Stored stale fallback не является доказательством безопасного close; ошибки inventory fail-closed |
| R14 | Bounded one-hot state и consumer identity | Dashboard/alert migration | Ack/received/delivered метрики не взаимозаменяемы; series cleanup при detach/restart |
| R15 | Обновить skill после реализации | Связанный reference/runbook по проверенному API | Сейчас runtime skill не переписывается обещаниями будущего fork; финальная проверка — обязательна |

### Итог решений и рисков

| Пункт | Исправлено сейчас | Рекомендация для оставшегося | Нужен выбор поведения |
|---|---|---|---|
| R16 | Baseline/статусы/границы evidence | Потреблять готовые API, проверить новую интеграцию | Нет |
| R03 | Publication/drain/ack ordering и отказные AC | Apply permit + bounded drain полного effect scope | Нет; техническая реализация в T-41 |
| R11 | Раздельные ack, per-consumer progress, unknown timeout | Минимальный receipt protocol без автоматического strategy retry | Нет для этих гарантий; history redesign отдельно |
| R17 | Убрано ложное владение T-50; разложены window/TTL/trigger | Минимальная исполнимая поставка в T-41 без зависимости от runtime T-36 | DEC-41-011 |
| R18 | Рекомендация дополнена обязательным trailing pass | Per-handle identity + Account RECON identity + incident demand | DEC-41-012 |
| R19 | Сохранены raw envelope/pass hooks и границы владельцев | Raw-only late intake, позже актуальный guarded apply | DEC-41-013 |
| R20 | Transport/metadata/version/retry разделены | Узкий Asset facade сейчас, real-provider tests при поставке | Только существующие DEC-62 у владельца |
| ADR-005/006 | Искусственный approval blocker снят | Task-local owner, domain transfer позднее | Нет |

Три DEC-41 остаются единственными выборами поведения данного review; ответ пользователя не получен.
Рекомендованный пакет не включает source cursor store, общий instrument catalog, net risk manager,
heartbeat/rotation, history strategy redesign, durable placement или crash-safe apply T-79.


---

## История review до 2026-10-11

# Ревью proposal t-41 против исходного кода

Дата: 2026-10-01

Режим: повторный цикл, анализ и однозначные уточнения спецификации

Проверено: текущий proposal, production wiring, четыре stream provider, price delivery,
order placement, health/readiness, upstream go-finam-grpc v0.8.1, связанные t-48/t-50/t-69/t-49.

## Итог

После внесённых уточнений и выбора простых вариантов D1/D2 proposal готов для следующего шага проектирования
requirements/AC. Открытых продуктовых решений по результатам этого review не осталось. Локальный selective
fork технически реализуем, реально используемые интерфейсы можно сохранить на миграционный период. Полную
совместимость upstream поддерживать не нужно. Production full reconnect при этом является осознанно
отложенным rollout: механизм реализуется и тестируется в T-41, но включается только после durable-фазы t-69.

Критические гарантии теперь сформулированы на правильных границах: terminal outcome managed stream,
три generation, hard fencing старого клиента, финальная проверка TradingGate перед PlaceOrder, отсутствие
автоматического повтора mutating RPC, activation barrier make-before-break и отдельный live freshness ack t-50.

## Карта существенных путей

| Гарантия | Текущий путь | Существующее место | Пробел / целевое место |
|---|---|---|---|
| Price delivery | Finam BarStream → adapter → RealtimeProvider → subscriber queue → Engine | adapter.go, realtime_provider.go | terminal outcome, valid received-at, idle/session timer, gap-fill, per-consumer backpressure |
| Order facts | OrderStream → provider → OrderStreamHandler → PositionBook | real_order_streaming.go, order_stream_provider.go | скрытый vendor retry, нет generation/outcome, blocking queue |
| Trade facts | TradeStream → provider → TradeStreamHandler → store/book | real_trade_streaming.go, trade_stream_provider.go | те же lifecycle-пробелы; recovery замаскирован sync.Once |
| Account facts | AccountStream → provider → reducer → event/snapshot store | account_streaming.go, account_stream_provider.go, reducer.go | нет causal sequence stream↔GetAccount; freshness нельзя восстанавливать unary probe |
| Placement | signal → PositionBook → Executor → OrderPlacer → PlaceOrder | book.go, facade.go, executor.go, order_placer.go | gate TOCTOU; generic auth retry и close retry могут повторить неизвестный исход |
| Client lifecycle | BuildContainer → raw client/service clients → main shutdown | factory.go, container.go, robot_process.go, main.go | raw client утечка из manager boundary; client/refresher не закрываются |

## Замечания

### T41-R01 — TradingGate не имел исполнимой финальной границы

- Тип: пробел постановки + риск изменения. Приоритет: критический.
- Доказательство: PositionBook проверяет только локальный reconciled до подготовки запроса
  (internal/trading_robot/position/book.go:520 и :654), затем Executor вызывает брокера
  (internal/trading_robot/executor/executor.go:160) без проверки общего gate.
  ExecutionRequest не содержит intent (internal/events/types.go:89), а BUY/SELL не различает open/close.
- Контрпример: open прошёл ранний gate; до Executor.Place transport/catch-up деградировал; старый запрос
  всё равно вызывает PlaceOrder.
- Риск без закрытия: новый open во время неизвестного account/transport state; HTTP readiness защиты не даёт.
- Простое решение: добавить Intent в ExecutionRequest, повторно проверить композиционный gate в Executor.
  Ограничение: необходимо перечислить и закрыть прямые live-вызовы OrderPlacer.
- Полноценное решение: ранняя проверка в PositionBook + обязательная финальная capability-check в Executor/
  transport manager; reason keys принадлежат отдельным доменам.
- Рекомендация/владелец: T-41, совместно с t-50/t-69 для их reason keys.
- Приёмка: деградация между HandleStrategySignal и Executor.Place даёт zero broker calls для open,
  а доказанный risk-reducing close проходит directional policy.
- Статус: уточнено в proposal §2.1 и тестовых сценариях.

### T41-R02 — Текущий код уже повторяет mutating RPC при недоказанном исходе

- Тип: существующий дефект кода, обязательный для безопасного rollout. Приоритет: критический.
- Доказательство: orderPlacer.place оборачивает PlaceOrder в RetryUnauthenticated(..., 1, ...)
  (internal/trading_robot/order_management/order_placer.go:79); close-path имеет отдельный
  PlaceRetry (internal/trading_robot/position/facade.go:295, internal/trading_robot/executor/executor.go:148).
- Контрпример: брокер принял заявку, ответ потерян/timeout; generic retry или close retry отправляет вторую.
- Риск без закрытия: двойное открытие/закрытие и смена знака позиции.
- Простое решение: один сетевой PlaceOrder на attempt, любой недоказанный сетевой исход без retry;
  до t-69 процесс остаётся degraded.
- Полноценное решение: durable attempt/placement_unknown и targeted reconciliation t-69.
- Рекомендация/владелец: удалить generic mutating retry в T-41; full reconnect держать выключенным в
  production до durable-фазы t-69.
- Приёмка: Unauthenticated, timeout и reset после начала RPC не создают второй вызов.
- Статус: закрыто решением D2 — принят простой rollout barrier.

### T41-R03 — Catch-up и make-before-break не имели causal activation barrier

- Тип: пробел постановки + межзадачное противоречие. Приоритет: высокий.
- Доказательство: прежний текст разрешал вернуть readiness после GetAccount; t-50 требует, чтобы unary
  probe/catch-up не продлевал account freshness и после generation change ожидался новый live frame
  (spec/backlog/t-50.../proposal.md:111 и :123-128). У account payload нет broker sequence.
- Контрпример: N+1 stream уже выдаёт кадр, затем применяется более старый GetAccount response; gate
  открывается на регрессировавшем состоянии.
- Риск без закрытия: ложная свежесть и открытие по несогласованному account state.
- Простое решение: quarantine N+1, catch-up, idempotent merge; account gate ждать первого успешно
  применённого live frame N+1.
- Полноценное решение: broker causal sequence/watermark, если API когда-либо его предоставит.
- Рекомендация/владелец: activation orchestration — T-41; применение/ack/freshness — ранний t-50.
- Приёмка: старый catch-up игнорируется; GetAccount без live frame не снимает account_state_stale.
- Статус: уточнено в proposal §2.

### T41-R04 — Граница сессии давала ложный reconnect на открытии

- Тип: corner case постановки + подтверждённое ограничение кода. Приоритет: высокий.
- Доказательство: текущий sessionizer кэширует готовый bool (health.go:26-29, :48-53).
  Старый last bar ночью значительно старше IdleTimeout; простая проверка в момент открытия немедленно
  классифицирует stream как idle.
- Риск без закрытия: ежедневный reconnect storm на открытии и при внутридневных перерывах.
- Простое решение: кэшировать интервалы, вне сессии ставить timer на ближайшую границу, после открытия
  считать age от ActiveFrom.
- Полноценное решение: общий interval-based checker для health/provider с calendar edge cases.
- Рекомендация/владелец: T-41; текущий sessionizer не переиспользовать без рефакторинга.
- Приёмка: ночь/перерыв не создают reconnect; первый timeout не раньше ActiveFrom + IdleTimeout.
- Статус: уточнено в proposal §1.

### T41-R05 — Silent half-open Order/Trade/Account нельзя вывести из отсутствия событий

- Тип: непроверенное протокольное допущение / продуктовый выбор. Приоритет: высокий.
- Доказательство: providers реагируют на закрытие application channel (order_stream_provider.go:420-440
  и аналоги), а для Order/Trade отсутствие событий нормально. Unary probe доказывает доступность сервиса,
  но не delivery конкретной подписки.
- Риск без закрытия: спецификация обещает восстановить зависший stream, который не умеет обнаружить;
  потерянные Order/Trade facts проявятся только catch-up, а Account freshness станет stale по TTL.
- Простое решение: честно не считать молчание отказом; Order/Trade correctness закрывать periodic catch-up t-50,
  Account admission — fail-closed по freshness до нового live apply ack.
- Полноценное решение: heartbeat от брокера либо planned rotation с jitter + catch-up.
- Рекомендация/владелец: не вводить idle-эвристику; Order/Trade correctness обеспечивает периодический catch-up
  t-50, Account freshness — t-50 typed read contract и live apply ack.
- Приёмка: формулировка и alert различают terminal failure, freshness degradation и недоказанный silent hang.
- Статус: закрыто решением D1 — принят простой вариант.

### T41-R06 — ManagedStream lifecycle был неоднозначен

- Тип: пробел постановки. Приоритет: высокий.
- Доказательство: upstream вызывает Close из собственной subscribeAndListen при ошибке Subscribe
  (bar_stream.go:149-157, order_stream.go:110-118), а Close ждёт done той же goroutine
  (bar_stream.go:105-114) — self-deadlock. В прежнем интерфейсе было неясно, где возвращается initial error,
  кто и в каком порядке закрывает channels.
- Риск без закрытия: дедлок, double-close, потерянный terminal outcome, повторный Start создаёт goroutine.
- Простое решение: формальная state machine и buffered one-value Done.
- Полноценное решение: единый generic core четырёх streams с race/leak contract tests.
- Рекомендация/владелец: локальный модуль T-41.
- Приёмка: Subscribe error/EOF/cancel/Close публикуют один outcome; concurrent Start/Close проходит -race.
- Статус: уточнено в proposal §1.3.

### T41-R07 — Callback ClientView сам по себе не обеспечивает fencing

- Тип: архитектурный риск. Приоритет: высокий.
- Доказательство: текущие адаптеры сохраняют raw client/generated clients
  (adapter.go:19-27, order_placer.go:30-39, robot_process.go:300-304 и :435-449).
  В Go соглашение «не сохранять interface из callback» технически не запрещает retention.
- Риск без закрытия: после cutover старый consumer начинает новый RPC на N.
- Простое решение: narrow method view без выдачи raw/generated client; view проверяет generation на каждый call.
- Полноценное решение: generation-bound in-flight registry, drain/reject и hard close old Conn.
- Рекомендация/владелец: T-41 transport manager + миграция всех перечисленных consumers.
- Приёмка: сохранённый старый view после cutover возвращает ErrGenerationDraining, broker call отсутствует.
- Статус: уточнено в proposal §1.2 и migration inventory.

### T41-R08 — Startup/shutdown не владели client lifecycle

- Тип: существующий lifecycle-дефект. Приоритет: высокий.
- Доказательство: client создаётся с context.Background() (internal/di/factory.go:238); main останавливает
  account streams (cmd/trading_robot/main.go:102-121), но не price provider и не Client.Close.
- Риск без закрытия: JWT refresher, Recv/backoff goroutine и ClientConn переживают shutdown/частичный startup.
- Простое решение: идемпотентный RobotProcess.Close(ctx) с manager в конце.
- Полноценное решение: transactional startup rollback + единый runtime owner всех providers/reconciler/client.
- Рекомендация/владелец: T-41 composition root.
- Приёмка: сбой на каждом startup step и cancel в каждой lifecycle фазе не оставляют goroutine/Conn.
- Статус: уточнено в proposal §4.1.

### T41-R09 — Подключение nested local module было недоопределено

- Тип: пробел build/release постановки. Приоритет: средний.
- Доказательство: root сейчас требует старый module path; все production импорты указывают
  github.com/Ruvad39/go-finam-grpc. Root go test ./... не обходит отдельный nested module.
- Риск без закрытия: fork собран не тем path, случайно продолжает использовать upstream либо его тесты не идут.
- Простое решение: новый require v0.0.0 + local replace, миграция импортов, две CI working directories.
- Полноценное решение: после стабилизации отдельный repo/tag и удаление replace.
- Рекомендация/владелец: T-41; публикация — отдельная будущая задача.
- Приёмка: root graph содержит только новый module path; оба модуля отдельно проходят test/race.
- Статус: уточнено в proposal §1.3.

### T41-R10 — Price backpressure не определял исход очереди из разных минут

- Тип: пробел delivery policy + существующий дефект кода. Приоритет: высокий.
- Доказательство: dispatchBar блокируется на send (realtime_provider.go:652-659), а worker синхронно
  вызывает consumer (:662-678). Coalesce только той же минуты не помогает, если queue полна разными минутами.
- Риск без закрытия: один зависший робот ослепляет всех подписчиков символа и сам reader; transport idle
  ошибочно диагностируется поверх consumer stall.
- Простое решение: bounded enqueue; при невозможности coalesce деградировать/отцепить только subscriber.
- Полноценное решение: per-subscriber queue state, owner callback, gap-fill при reattach, queue/handler metrics.
- Рекомендация/владелец: T-41 price provider.
- Приёмка: зависший A не задерживает B и reader; общий stream не reconnect-ится.
- Статус: уточнено в proposal §1.5.

### T41-R11 — Gap-fill не имел конечной и однозначной границы

- Тип: пробел постановки. Приоритет: средний.
- Доказательство: broker присылает replay текущих/прошлых свечей, engine дедуплицирует по минуте; без правила
  completed/current и лимита live quarantine нельзя доказать монотонное восстановление.
- Риск без закрытия: бесконечный recovery, двойная обработка минуты либо открытие gate при дыре.
- Простое решение: fill только completed intervals после watermark, bounded pages/deadline/buffer.
- Полноценное решение: source-aware merge history/live и explicit gap_unresolved.
- Рекомендация/владелец: T-41 price provider/adapter.
- Приёмка: overlap history/live даёт одну обработку key; overflow/limit сохраняет gate closed.
- Статус: уточнено в proposal §1.

### T41-R12 — Retry budgets разных уровней могли вложиться снова

- Тип: риск изменения. Приоритет: средний.
- Доказательство: сейчас retry одновременно есть в vendor stream, providers, RetryUnauthenticated,
  Runner reconcile и close retry. Один расширенный ReconnectConfig не объясняет, чей MaxAttempts.
- Риск без закрытия: произведение попыток, log/request storm и преждевременный reset после accepted Subscribe.
- Простое решение: отдельные Local/Auth/Transport configs и один owner на уровень.
- Полноценное решение: общая recovery state machine с incident singleflight, stability reset и circuit.
- Рекомендация/владелец: T-41; catch-up budget остаётся t-50, placement — t-69.
- Приёмка: waiter singleflight не расходует attempt; immediate error продолжает backoff; zero config валидируется.
- Статус: уточнено в proposal §1.5.

### T41-R13 — Readiness writers и источник открытой позиции требовали уточнения

- Тип: риск конкурентного изменения + пробел данных. Приоритет: средний.
- Доказательство: HealthRegistry хранит один ProcessHealth; старый snapshot→SetProcess мог затереть другой
  writer. Добавленный SetSupervisorAlive исправляет только один field. Runner inventory не охватывает
  остановленного робота с persisted held position.
- Риск без закрытия: ложный /readyz=ok и отсутствие критического stale-position alert.
- Простое решение: field-level setters и store query held positions.
- Полноценное решение: typed compositional health/gate registry с отдельными owners/reasons.
- Рекомендация/владелец: T-41; сохранить уже внесённый SetSupervisorAlive, добавить новые поля без общего setter.
- Приёмка: конкурентные setters не теряют флаги; stopped runner + persisted open участвует в alert.
- Статус: source-уточнение внесено; часть code defect уже исправлена до этого review.

### T41-R14 — Observability state и consumer identity были неоднозначны

- Тип: пробел наблюдаемости. Приоритет: средний.
- Доказательство: gauge recovery_state без state label/описанного числового enum не интерпретируем;
  queue depth без consumer не находит зависшего робота общего символа.
- Риск без закрытия: dashboard показывает число без семантики, alert нельзя привязать к consumer.
- Простое решение: one-hot finite state label; bounded consumer identity.
- Полноценное решение: те же метрики плюс transition counters/durations и dashboard migration.
- Рекомендация/владелец: T-41 monitoring; account — первый dynamic label.
- Приёмка: descriptor-тесты label order/cardinality; предыдущая state series обнуляется.
- Статус: уточнено в proposal §4.

### T41-R15 — Domain skill был устаревшим относительно выбранного fork

- Тип: документационный риск. Приоритет: средний.
- Доказательство: .claude/skills/domain/finam-grpc-client.md всё ещё утверждает, что runtime-реализация —
  внешний Ruvad39 client и один process client без managed generations.
- Риск без закрытия: следующая работа вернёт raw client/двойной retry или неверно поймёт JWT refresh.
- Простое решение: обновить skill после реализации.
- Полноценное решение: компактный skill + reference transport recovery, сверенные с кодом/test contracts.
- Рекомендация/владелец: обязательная последняя задача T-41 по skill-builder flow.
- Приёмка: skill не описывает несуществующие гарантии и согласован с price/order/supervisor skills.
- Статус: уже закреплено как обязательный артефакт; без него T-41 не COMPLETE.

## Решения пользователя

| ID | Решение | Риск без закрытия | Принято | Полноценная альтернатива | Статус и компромисс |
|---|---|---|---|---|---|
| D1 | Как обнаруживать silent half-open Order/Trade/Account | Обещание восстановления недоказуемо; missed events видны лишь catch-up | Не считать молчание отказом, correctness через periodic t-50 catch-up | Heartbeat или planned rotation+jitter+catch-up | ПРИНЯТО: меньше churn; stream не объявляется доказанно healthy только по тишине |
| D2 | Разрешать ли full reconnect до durable t-69 | Закрытие Conn может оставить unknown и последующий дубль | Production full reconnect выключен до приёмки durable-фазы t-69; процесс остаётся degraded | T-69 durable attempt/unknown/targeted reconciliation | ПРИНЯТО: безопасный rollout barrier ценой более долгой деградации |
| D3 | Нужен ли unary `GetAccount` как catch-up source | Второй account source расходится с canonical freshness и не имеет causal ordering с live stream | Исключить unary из catch-up; Account freshness подтверждать live frame apply ack | Отдельное unary recovery evidence с отдельно определённым apply effect | ПРИНЯТО: вариант A; один canonical AccountState path |

## Выполненные уточнения proposal

- добавлена полная migration inventory raw/generated client consumers;
- определены session boundaries, ActiveFrom/ValidUntil, timer semantics и bounded gap-fill;
- усилен generation fencing: narrow method view, per-call guard и in-flight registry;
- зафиксирована точная lifecycle state machine managed streams и terminal channel ordering;
- описаны nested-module require/replace, лицензия и отдельный CI nested module;
- разделены Local/Auth/Transport budgets;
- добавлены activation barrier и согласование live account freshness с t-50;
- добавлена финальная проверка directional TradingGate и Intent в ExecutionRequest;
- определены per-subscriber price stall и недропаемые account events;
- определены store-backed exposure inventory, metric state encoding и полный startup/shutdown owner;
- D1/D2 зафиксированы в простом варианте и добавлены их регрессионные сценарии.

## Границы проверки

- Это review постановки, не реализация T-41: локальный модуль, manager и новые тесты не создавались.
- Тесты в этом цикле не запускались: изменения только Markdown; выводы о коде статические.
- Содержимое рабочих секретов, live Finam API и рабочая БД не использовались.
- В checkout есть многочисленные пользовательские изменения вне T-41; они не изменялись и не откатывались.

## Уточнение решения от 2026-10-05

Пользователь выбрал вариант A для границы Account catch-up: unary `AccountService.GetAccount` исключён из
T-50 catch-up. Coordinator возвращает Order/Trade per-source result; Account freshness подтверждается
отдельно только live frame текущего поколения и apply ack canonical t-35 reducer. Решение отражено в DEC-010,
REQ-DATA-004/005, REQ-REC-003/004/005, AC-DATA-004/005/006 и AC-REC-004, а также в proposal и constraints.

## DEC-41-013: если вообще не делать пункт 5

Исторический анализ перед принятием DEC-41-013 (отказ не выбран). Если отказаться только от raw-only приёма позднего stale Trade,
строгий drop сохраняет запрет старых business effects и упрощает transport. Но сценарий
«Trade получен старым handle → epoch сменился → callback отброшен → GetTrades не вернул факт
из-за horizon/limit/retention» теряет единственное локальное свидетельство сделки навсегда.
T-53 гарантирует сохранность после intake, а drop произошёл до него. Для внешней сделки может
не существовать known order/position, поэтому fill coverage не обязана обнаружить пропуск.
Следствия: неполный raw audit, нет поздней атрибуции, неполные inputs для T-73/T-77, возможные
расхождения exposure/PnL либо длительный degraded gate. Это риск сценария, не обнаруженный инцидент.
T-82 снижает риск, но не восстанавливает факты, которых брокер больше не выдаёт, и пока не реализована.
Принимать drop можно только с явной ограниченной гарантией и residual risk; такой отказ не утверждён пользователем. Рекомендация — raw-only с исходным immutable provenance, без inline business apply;
актуальный resolver использует текущий apply permit, а не оживляет старое поколение.

Если «не делать пункт» означает пропустить весь R19, включая raw precision/presence и pass hooks,
это уже нарушение принятых T-53 требований: преобразование в float64 теряет точность/отсутствие,
CurrentOrBegin может приписать старый callback новому pass, FinishCurrent — завершить чужой pass.
Эти сохранительные требования REQ-COMP-011 обязательны при transport migration независимо
от выбора late raw-only. Простое решение — сохранить исходный envelope и явно передавать pass token;
полноценное разделение raw intake/business resolver дополнительно позволяет безопасно сохранять late facts.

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
