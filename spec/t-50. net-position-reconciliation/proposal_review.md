# Ревью постановки t-50

Дата: 2026-10-05  
Проверяемая версия: актуальная узкая постановка `spec/t-50. net-position-reconciliation/proposal.md`; объединённый прежний proposal сохранён в backlog-каталоге как история до переноса t-73.  
Область: повторный цикл по account stream/reducer, order/trade recovery, typed read/freshness и связанным постановкам t-36, t-41 и t-73. R1–R6 ниже сохранены из предыдущего цикла; R7–R9 проверены по текущему коду, R10 — по межспецификационной согласованности. Тесты не запускались.

## Findings

### T50-R1 — Не определён владелец net/watermark: t-50 или t-73

- **Тип:** противоречие постановок.
- **Доказательства:** исходный объединённый черновик t-50 назначал себе net-сверку, `TradingGate` и watermark (сохранён в `proposal_combined-pre-t73-scope.md`). T-73 назначает те же обязанности себе (t-73 proposal, «Границы ответственности» и «Зависимости»). `spec/upcoming_backlog.md` и постановки t-36, t-51, t-52, t-59 и t-62 уже считали t-73 владельцем net/watermark, а t-50 — catch-up/read API/freshness. До синхронизации существовала вторая копия предложения t-50 с узким scope; теперь активная постановка и backlog-указатель согласованы.
- **Контрпример:** исполнитель следует t-50 и реализует net gate; затем t-73 по своему proposal реализует такой же gate и watermark. Либо исполнитель следует таблице backlog и откладывает net до t-73, хотя активная копия t-50 включает его в объём.
- **Риск / приоритет:** высокий; дублирование критического gate либо пропуск обязательной реализации и неверный порядок зависимостей.
- **Рекомендация:** оставить разделение: t-50 отвечает за ранний account catch-up и typed read/freshness, t-73 — за net comparison, watermark и `net_position_reconciled`. Это совпадает с `upcoming_backlog.md`, downstream specs и потребностью t-41 в раннем catch-up до готовности net-предпосылок. Разделение принято пользователем и синхронизировано в активных постановках; объединённая версия сохранена как история.
- **Проверяемый сценарий:** после выбора владельца каждый контракт (catch-up, freshness, net comparison, watermark, gate) имеет ровно одного владельца; все dependency-ссылки указывают на него.
- **Статус:** РЕШЕНО пользователем 2026-10-05 — net-сверка, watermark и gate остаются в t-73; catch-up/read/freshness остаются в t-50. Обновлены активные постановки и индекс backlog; объединённая версия сохранена в истории.

### T50-R2 — Не подтверждён источник доказательства broker/local coverage

- **Тип:** непроверенное техническое допущение / блокер доказуемости.
- **Доказательства:** `AccountState` хранит нормализованные позиции, но не broker cursor/sequence ( `internal/account_stream/state.go`, `Position` и `AccountState`). `account_events.seq` генерируется локально и только для изменённых кадров (`internal/account_stream/reducer.go`, `process`); t-50 верно запрещает считать его broker watermark. Предложение требует доказать покрытие, но пока оставляет выбор «broker sequence или иной способ» на будущие requirements. Доступный код не устанавливает, что такой источник доказательства существует.
- **Контрпример:** брокерский snapshot показывает net=0, пока локальные события содержат две встречные сделки; без общей границы покрытия равный net не доказывает, что обе сделки вошли в snapshot. Сверка только по времени или локальному seq может объявить `reconciled` преждевременно.
- **Риск / приоритет:** критический для допуска open; можно получить ложный зелёный gate либо задача останется принципиально непринимаемой.
- **Рекомендация:** в requirements t-73 подтвердить конкретное свойство брокерского API и доказуемый протокол покрытия для snapshot и order/trade facts. Если такого доказательства нет, результат остаётся `unknown/checking` и open-gate закрыт. Не ослаблять oracle до timestamp, grace-периода или простого равенства net.
- **Проверяемый сценарий:** при snapshot до локального fill, после локального fill и при встречных fills алгоритм либо предъявляет проверяемое доказательство покрытия каждого факта, либо оставляет gate закрытым.
- **Статус:** ПЕРЕДАНО В T-73 И УТОЧНЕНО В PROPOSAL; свойства Finam API и рабочий протокол покрытия ещё требуется подтвердить. Чтение производственной БД не выполнялось.

### T50-R3 — Receive time и generation теряются до reducer

- **Тип:** пробел постановки, уточнён в proposal.
- **Доказательства:** `AccountStreamProvider` передаёт в очередь только `*AccountState` (`internal/account_stream/account_stream_provider.go`, `AccountConsumer` и `dispatchWorker`); reducer принимает тот же тип (`internal/account_stream/reducer.go`, `SendAccountState`) и выставляет `receivedAt := time.Now()` уже при обработке. Generation и исходное время входа кадра в payload не передаются.
- **Контрпример:** очередь задержала старый кадр; reducer назначил ему текущее время dequeue, и consumer считает устаревший payload свежим.
- **Риск / приоритет:** высокий для freshness и fencing кадра после reconnect.
- **Рекомендация:** добавлено в t-50 требование передавать receive time и generation вместе с кадром через очереди; T-41 назначает generation, T-50 не принимает кадр без актуальной generation и сохраняет исходное время.
- **Проверяемый сценарий:** задержанный кадр сохраняет исходный receive time; кадр старого поколения после reconnect не обновляет freshness и не меняет gate.
- **Статус:** УТОЧНЕНО В PROPOSAL; фактическая реализация отсутствует.

### T50-R4 — Невалидное broker quantity нормализуется в ноль

- **Тип:** риск существующего контракта данных.
- **Доказательства:** `FromProtoResponse` переводит отсутствующий/пустой decimal в 0, а `protoDecimal` также возвращает 0 при ошибке разбора (`internal/account_stream/state.go`, строки 94–141). В `Position` нет признака валидности или полноты.
- **Контрпример:** локальная signed сумма равна нулю, брокер прислал позицию с malformed quantity; после нормализации broker quantity равен нулю, и простое сравнение даёт ложное совпадение.
- **Риск / приоритет:** критический для корректности `reconciled`.
- **Рекомендация:** добавлено в t-50: срез сравним только при доказанной полноте и валидности identity/quantity; отсутствующее/невалидное нельзя трактовать как ноль. Потребуется сохранить decode-validity/completeness до нормализации или предоставить эквивалентное доказательство; иначе gate fail-closed.
- **Проверяемый сценарий:** нулевая позиция, отсутствующее поле, malformed decimal и неполный frame различаются; только подтверждённый ноль может участвовать в `reconciled`.
- **Статус:** УТОЧНЕНО В T-50 И T-73; при реализации нужно сохранить decode-validity/completeness на границе t-35, иначе остаётся fail-closed.

### T50-R5 — Текущий trade catch-up не доказывает полноту истории

- **Тип:** пробел постановки относительно существующего recovery-контракта.
- **Доказательства:** `ReconcileFromTrades` выполняет одноразовое восстановление (`internal/trading_robot/position/trade_recovery.go`, строки 34–54); `GetTrades` ограничен окном и лимитом, по умолчанию 24 часа и 1000 строк (`internal/config/recovery.go`, `RecoveryConfig`). Proposal t-50 требует account/generation outcome и успешное применение фактов, но не задаёт доказательство отсутствия усечения/пропуска за пределами окна.
- **Контрпример:** процесс не работал дольше 24 часов или в окне более 1000 сделок; RPC успешен, но часть сделок не вернулась. Catch-up может выглядеть успешным без полного восстановления фактов для сверки.
- **Риск / приоритет:** высокий для восстановления и coverage watermark.
- **Рекомендация:** уточнено в t-50: outcome успешен только при известной границе покрытия и отсутствии неразрешённого усечения; иначе он `incomplete` и не подтверждает readiness/net-сверку. Требуется определить поддерживаемый брокером способ пагинации/coverage либо явную границу доступности истории.
- **Проверяемый сценарий:** outage длиннее окна, ответ достигает лимита и API возвращает неполный диапазон — система не объявляет catch-up полным.
- **Статус:** УТОЧНЕНО В T-50; реализуемость способа получения полного диапазона требует проверки API.

### T50-R6 — Некорректная относительная ссылка на t-63

- **Тип:** редакционная ошибка.
- **Доказательства:** ссылка из backlog proposal поднималась к `spec/t-63...`, тогда как proposal находится в `spec/backlog/t-63...`.
- **Риск / приоритет:** низкий; dependency ведёт к отсутствующему документу.
- **Рекомендация:** ссылка исправлена в сохранённом объединённом черновике; актуальные ссылки t-50/t-73 проверены после переноса.
- **Статус:** ИСПРАВЛЕНО; историческая копия сохраняет прежнюю ссылку как evidence исходной версии.

## Решения и оставшаяся работа

- Пользователь выбрал разделение владельцев: t-50 — ранний catch-up/read/freshness; t-73 — net/watermark/gate. T50-R10 разрешён выбором пользователя: unary `GetAccount` удалён из catch-up source, t-41 и t-50 синхронизированы.
- До формирования требований t-73 необходимо подтвердить доступный API-протокол coverage. Неподтверждённая возможность не трактуется как дефект брокера; до доказательства gate остаётся fail-closed.

### Повторный цикл: уточнения R7–R9

### T50-R7 — Нет подтверждения фактического применения account frame

- **Тип:** пробел постановки и риск изменения.
- **Доказательства:** `internal/account_stream/account_stream_provider.go`, `AccountConsumer.SendAccountState` и `dispatchWorker`; `internal/account_stream/reducer.go`, `SendAccountState`, `run` и `process`. Provider передаёт кадр без результата, reducer enqueue не возвращает outcome, а `process` завершает обработку без ошибки вызывающей стороне при dedup, serialize failure или `SaveEventAndSnapshot` failure. При shutdown кадр может быть отброшен до enqueue либо обработан только в пределах drain; факт вызова `SendAccountState` не доказывает применение.
- **Контрпример:** Account provider передаёт live frame через `SendAccountState`, затем запись event/snapshot падает. Если интеграция принимает возврат enqueue за apply ack, readiness/freshness может быть подтверждена, хотя canonical payload не продвинулся. Аналогично кадр может быть отменён или относиться к уже устаревшему generation.
- **Риск / приоритет:** высокий для readiness и freshness; уверенность высокая, поскольку fire-and-forget виден в локальном интерфейсе.
- **Простое достаточное решение:** требовать outcome ack от канонического reducer после проверки generation/валидности и успешного persist изменённого состояния либо подтверждённого dedup идентичного сохранённого состояния. Ошибка, drop, cancellation или stale generation дают incomplete outcome.
- **Полноценное решение:** типизированный delivery outcome с корреляцией кадра, sequence/version, generation и терминальной причиной; bounded wait/deadline для каждого требуемого источника и согласование с lifecycle t-41. Дополнительный объём — сквозное изменение provider/reducer контрактов и отказных путей.
- **Рекомендация:** простого решения достаточно для t-50. Уточнение внесено в ранний этап и проверки; оно не утверждает, что код уже поддерживает ack.
- **Владелец:** t-50 для apply ack; t-41 для generation/lifecycle.
- **Проверяемый сценарий:** live Account frame с persistence failure, подтверждённым dedup, отменой, drop при shutdown и stale generation; только persisted apply или подтверждённый dedup текущего поколения завершает freshness ack.
- **Статус:** УТОЧНЕНО В PROPOSAL; реализация отсутствует.

### T50-R8 — Unary `GetAccount` неоднозначен как источник состояния

- **Тип:** неоднозначность контракта / риск альтернативного пути.
- **Доказательства:** `internal/finam/client/services.go` объявляет unary `AccountService.GetAccount`; production вызова этого метода в найденном коде нет. Account stream преобразует protobuf `GetAccountResponse` в доменный `AccountState` в `internal/account_stream/account_streaming.go`; это тип response, а не unary read path.
- **Контрпример:** исполнитель видит `GetAccount` в списке catch-up reads и вводит второй reader, который обновляет freshness без канонического reducer, либо принимает успешный unary response за применённый account state.
- **Риск / приоритет:** средний для корректности и границ ответственности; уверенность высокая по production call-site поиску.
- **Рекомендация:** зафиксировать единственный live путь как `SubscribeAccount → t-35 reducer`; unary `AccountService.GetAccount` не является источником состояния и не подтверждает freshness. Если unary read когда-либо будет добавлен для отдельной цели, freshness он подтверждает только после применения тем же canonical path и ack.
- **Владелец:** t-50; transport/stream lifecycle — t-41.
- **Проверяемый сценарий:** unary response или открытое соединение без применённого account frame не меняет read snapshot, version или freshness.
- **Статус:** УТОЧНЕНО В PROPOSAL; второй production reader не найден.

### T50-R9 — Typed read может склеить метаданные разных версий

- **Тип:** пробел контракта.
- **Доказательства:** у текущего reducer есть `lastState` и `lastSeq`, но нет typed read snapshot с атомарно связанными payload и lifecycle metadata (`internal/account_stream/reducer.go`, структура `AccountReducer` и `process`). Сейчас нет отдельного read API, поэтому это риск проектируемого контракта, а не зафиксированный runtime-дефект.
- **Контрпример:** consumer независимо читает payload и mutable generation/timestamps во время применения следующего кадра и получает пару «старый payload + новая freshness» либо «новый payload + старый version».
- **Риск / приоритет:** высокий для freshness и последующей t-73 сопоставимости; уверенность средняя, так как API ещё проектируется.
- **Рекомендация:** возвращать один immutable/coherent snapshot, где payload, version, receive/apply times, generation и validation status относятся к одному кадру. Формулировка и reader checks добавлены в актуальный proposal.
- **Владелец:** t-50; потребители t-36/t-73 используют только такой snapshot.
- **Проверяемый сценарий:** конкурентное применение кадра во время read не позволяет получить поля из разных версий; повторное чтение даёт полностью старый либо полностью новый coherent snapshot.
- **Статус:** УТОЧНЕНО В PROPOSAL; реализация и конкурентная проверка отсутствуют.

### T50-R10 — T-41 и t-50 по-разному определяют account catch-up source

- **Тип:** межспецификационное противоречие, разрешённое решением пользователя.
- **Доказательства:** на момент review t-50 § «Ранний этап» фиксировал, что account state поступает только через `SubscribeAccount → t-35 reducer`, а unary `AccountService.GetAccount` не подтверждает freshness; список reads содержал `GetOrders/GetTrades`. Тогда же t-41 proposal запускал `GetOrders/GetTrades/GetAccount` через coordinator t-50; t-41 `requirements.md` REQ-DATA-004 требовал apply status для Order/Trade/Account, а AC-DATA-006 допускал успешный unary catch-up read/apply при остающемся `account_state_stale`. После выбора варианта A эти контракты синхронизированы.
- **Контрпример:** реализация строго следует t-50 и не вызывает unary `GetAccount`, тогда t-41 ожидаемый Account source status отсутствует и recovery contract неполон. Если же coordinator вызывает и применяет unary response как t-41 ожидает, появляется путь account state вне canonical stream, запрещённый формулировкой t-50; если его не применяет, не выполнено t-41 «read/apply».
- **Риск / приоритет:** высокий для интеграции и готовности t-41; уверенность высокая, документы содержат обе несовместимые формулировки. Кодового подтверждения production unary вызова нет.
- **Решение, рассмотренное до выбора:**

| Вариант | Последствие | Риск без уточнения |
|---|---|---|
| A. Убрать unary `GetAccount` из t-41 catch-up source; account recovery ждёт live frame и ack canonical reducer | Сохраняется единственный источник account state. Требует удалить/переформулировать t-41 account read/apply status и обновить AC-DATA-004/006 и соответствующие recovery flows. | Если это не выбранный контракт, можно потерять требуемый t-41 account catch-up шаг. |
| B. Оставить unary `GetAccount` как отдельный catch-up source только для recovery evidence, без изменения canonical payload/freshness | Сохраняет t-41 per-source outcome, но нужно точно определить, что означает «apply» такого ответа и какой безопасный эффект он имеет без второго account-state пути. | Без определения эффекта «apply» ack станет фиктивным либо unary данные будут неявно использованы как состояние. |

- **Простое решение:** A — согласуется с текущим t-50 canonical-source контрактом и исключает второй reader; изменение t-41 scope обязательно синхронизировать.
- **Полноценное решение:** сначала зафиксировать в связанной спецификации точную семантику unary результата, его допустимый side effect, ack и отсутствие влияния на canonical freshness, затем оставить отдельный source status. Это добавляет API/consumer boundary и проверки.
- **Рекомендация:** был выбран вариант A — один canonical AccountState path; синхронизированы t-41 proposal, requirements, constraints и acceptance criteria, а t-50 уточнён по границе catch-up outcome и live Account apply ack.
- **Владелец:** совместное решение t-41/t-50; t-50 owns canonical read/freshness, t-41 owns recovery orchestration.
- **Проверяемый сценарий:** для нового generation проверить результат при успешном unary response без live frame, при live frame с apply ack и при unary error; оба coordinator и readiness должны выдавать однозначный source status без обновления account freshness от unary.
- **Статус:** РЕШЕНО пользователем 2026-10-05 — вариант A. Unary `AccountService.GetAccount` не является T-50 catch-up source. Order/Trade catch-up и live Account frame apply ack — отдельные обязательства; общий readiness остаётся закрытым до выполнения обоих.

## Границы проверки

Проверены локальные пути account state, reducer/provider, startup trade recovery, типы `FinamPosition`, unary `GetAccount` call sites и связанные specs. Внешние гарантии Finam API, live-состояние брокера, рабочая БД, runtime-поведение и тесты не проверялись. Findings о watermark и полноте API остаются технически открытыми, а не подтверждёнными дефектами брокера. R7–R9 уточнены в t-50 proposal, R10 решён и синхронизирован с t-41; сами требования не добавляют ack или typed snapshot в код.
