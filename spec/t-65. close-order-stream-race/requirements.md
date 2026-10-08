# Требования: Линеаризация закрытия позиции при опережающем broker stream (t-65)

Статус: ГОТОВО К ФОРМИРОВАНИЮ AC
Ревизия: 3
Изменения ревизии: 2026-10-08 — уточнён scoped trade replay/refusal contract T-63 после SCR-65-008;
точные критерии и механизм должны быть синхронизированы в AC/CON.
История: r2 — обновлена интеграционная lineage после COMPLETE t-63; scope и нормативные требования
t-65 не менялись. Актуализация 2026-10-07 исправила факты baseline и ссылки владельцев.

## 1. Резюме задачи

Устранить гонку между успешным результатом размещения close-заявки, order/trade stream и локальной
apply-фазой recovery: любой допустимый порядок фактов одной позиции должен сохранять терминальный статус
`closed`, не создавать ложный `closed → closing`, не оставлять завершённый in-memory `pending` и не
регрессировать канонический статус в памяти.

Решение ограничено position status ordering, проверкой доказательства той же заявки и атомарностью
существующих переходов с аудитом. Потеря trade, пришедшего до локального order, durable
`placement_unknown`, account net reconciliation и transport lifecycle остаются у t-53, t-69, t-73/t-51
и t-41 соответственно.

## 2. Подтверждённый baseline и evidence

| ID | Подтверждённый факт | Значение для t-65 |
|---|---|---|
| EVD-001 | Успешный execution result и broker order stream изменяют один агрегат позиции из независимых goroutine | FIFO очереди робота не задаёт порядок этих двух источников |
| EVD-002 | Защита t-43 читает текущий статус отдельно от последующего перехода `open → closing` | Между чтением и переходом order stream может применить `open → closed` |
| EVD-003 | Наблюдаемый инцидент реализовал порядок `read(open) → stream closes → late MarkClosing` | Ошибка воспроизводима как TOCTOU, а не как дефект стратегии или symbol routing |
| EVD-004 | Переход статуса и запись `position_events` уже образуют одну транзакционную операцию | Нужна сериализация конкурирующих операций, а не новый источник аудита |
| EVD-005 | После T-63 transition вызывает parent row locks и повторный read; same-status no-op ещё не проверяет evidence | Сохранить доказанную сериализацию и scope; добавить operation-specific outcome, проверить shared-parent contention |
| EVD-006 | Order apply и trade recalc используют position lock; trade insert/retry находится до lock, result и recovery не сериализованы им | Расширение ordering обязано сохранить replay-before-parent и отсутствие segment effects при replay/refusal |
| EVD-007 | Сегмент книги переживает рестарт отдельного робота, а `pending` снимается только после успешного apply | Ложная ошибка позднего result способна блокировать следующий run того же символа |
| EVD-008 | Успешный open-result способен сохранить в памяти устаревший `opening` после подтверждённого stream-перехода в `open` | Требование распространяется на успешные result обеих сторон, а не только на close |
| EVD-009 | Recovery получает broker snapshot раньше локальной apply-фазы и затем изменяет БД и канон | Перед apply требуется повторная проверка актуального состояния в общем порядке позиции |
| EVD-010 | T-32 закрепила single-author: result подтверждает принятие, а terminal `open`/`closed` задаёт order stream или эквивалентная reconciliation | T-65 не вправе закрывать позицию из ответа placement |
| EVD-011 | T-43 покрыла только порядок «stream полностью закрыл до входа result», но не окно после предварительного чтения | Существующее покрытие не доказывает отсутствие гонки |
| EVD-012 | Trade с пустым comment может прийти до появления локального order и сейчас быть необратимо классифицирован как external | Это самостоятельная lossless-проблема t-53, не причина status regression |
| EVD-013 | `Success:false` может противоречить фактически принятой/исполненной заявке | Одного ordering недостаточно; неоднозначный внешний эффект принадлежит t-69 |
| EVD-014 | Ошибка применения order event сейчас может остаться только в логе обработчика | Escalation/fail-closed contract зарегистрирован у t-51 и не подменяется t-65 |
| EVD-015 | Текущая документация книги всё ещё показывает порядок close из t-27, отменённый t-43 | Документация должна быть приведена к фактическому result-after-placement контракту |

Источники evidence: `proposal.md`, `proposal_analyze.md`, `proposal_review.md`; завершённые t-27,
t-32, t-42, t-43; актуальные t-41 revision 2 и t-63 requirements/AC revision 3, constraints revision 10.

## 3. Термины

| Термин | Определение |
|---|---|
| Close result | Успешный результат placement close-заявки, уже прошедший сохранение локального order |
| Close evidence | Доказательство, что result, сохранённая ссылка позиции и broker fact относятся к одной close-заявке |
| Baseline evidence | До t-63: тот же непустой сохранённый `close_order_id` |
| Scoped evidence | После t-63: тот же `OrderRef.IdentityID` внутри подтверждённого `AccountID`; сырые O/E не взаимозаменяемы |
| Terminal cleanup | Снятие только соответствующего `pending`, удаление terminal-позиции из held-канона и синхронизация производного размера |
| Per-position ordering | Единый локальный линейный порядок apply-операций одной позиции независимо от источника события |
| Cross-process ordering | Гарантия, что независимые соединения/процессы принимают решение по актуальному состоянию одной позиции |
| Recovery snapshot | Полученный от брокера срез; сам по себе не является разрешением применить переход без повторной проверки состояния |
| Status no-op | Идемпотентный результат без изменения статуса и без новой audit-записи, допустимый только при совместимом evidence |

## 4. Уточнения и принятые решения

**[Q1 / DEC-001] Включать ли в t-65 lossless обработку trade-before-order?**

**[A1] Нет.** Принят split: t-65 — bounded status-ordering hotfix; durable raw inbox, late attribution и
replay-safe apply — самостоятельно принимаемый ранний срез t-53.

**[Q2 / DEC-002] Достаточен ли terminal status для идемпотентного late result?**

**[A2] Нет.** `closing`/`closed` являются штатным no-op только при доказательстве той же close-заявки.
Отсутствующий или другой ref означает конфликт, а не успех.

**[Q3 / DEC-003] Кто остаётся автором terminal `closed`?**

**[A3] Order stream или эквивалентная reconciliation.** Placement result фиксирует только transient
`closing`; заполненный quantity в результате placement не создаёт второго автора `closed`.

**[Q4 / DEC-004] Зависит ли функциональность t-65 от готовности t-63?**

**[A4] Нет, но реализация и интеграция обязаны быть совместимы.** На baseline действует непустой
`close_order_id`; после t-63 — account-scoped `OrderRef.IdentityID` без raw-ID fallback.

**[Q5 / DEC-005] Можно ли очищать весь `pending` при Stop/SetRunID/startup?**

**[A5] Нет.** Без durable attempt evidence это разрешило бы дублирующую заявку. Очищается только запись,
доказанно относящаяся к завершённому request/position/order.

**[Q6 / DEC-006] Должен ли recovery удерживать локальный порядок во время broker RPC/backoff?**

**[A6] Нет.** Внешнее чтение выполняется до локальной apply-фазы; в общем порядке позиции находятся только
повторная проверка актуального состояния, локальные переходы и синхронизация канона.

### Допущения, проверенные на текущем baseline

| ID | Допущение | Граница применения |
|---|---|---|
| ASM-001 | Все production-изменения `finam_positions.status` проходят через общий transition contract | Подтверждено инвентаризацией текущего кода; новый прямой writer потребует повторной проверки REQ-DATA-003 |
| ASM-002 | На baseline непустой сохранённый `close_order_id` однозначно связывает позицию с result в пределах действующей single-account модели | Временная граница до t-63; после неё действует только scoped `OrderRef.IdentityID` |
| ASM-003 | Broker snapshot может устареть до apply и не является самодостаточным доказательством текущего status | Поэтому обязательна REQ-CONC-003; полнота broker evidence остаётся t-51/t-69 |

## 5. Область задачи

### Входит

- Единый ordering execution result, order/trade apply и position-specific recovery apply.
- Монотонность существующего status-автомата внутри процесса и между независимыми процессами.
- Evidence-aware идемпотентность `MarkClosing`/`ClosePosition` и позднего close-result.
- Согласованность persistent status, audit events и in-memory канона.
- Точное terminal cleanup и защита от stale `pending` после рестарта робота.
- Совместимость с account/identity контрактом t-63 и пересекающейся change surface t-41.
- Актуализация документации фактического close ordering и остаточных рисков.

### Не входит

- Raw trade inbox, quarantine и late attribution — t-53.
- Разрешение `placement_unknown`, безопасный повтор и durable attempt identity — t-69.
- Account net-position reconciliation — t-73; её protections и обработка ошибок применения order stream — t-51.
- Transport manager, поколения, удаление placement retry и gate ownership — t-41.
- Планировочная политика заявок разных роботов/символов — t-54.
- Изменение стратегии, side, close size, broker API или автора terminal fill.
- Новые persistence-сущности либо миграции данных для t-65.

## 6. Инварианты

### REQ-INV-001 — Терминальная монотонность

После подтверждённого `closed` никакой поздний execution result, replay или recovery apply НЕ ДОЛЖЕН
вернуть позицию в `closing`, `open`, `opening` или `draft`.

### REQ-INV-002 — Один внешний эффект

Status no-op и terminal cleanup ДОПУСКАЮТСЯ только для того же доказанного close-effect. Совпадение одного
status без совместимого close evidence НЕ ДОЛЖНО считаться идемпотентностью.

### REQ-INV-003 — Single-author terminal state

Placement result НЕ ДОЛЖЕН устанавливать terminal `open` или `closed`. Эти статусы принадлежат broker
order facts, применённым stream/reconciliation путём.

### REQ-INV-004 — Один локальный порядок позиции

Все локальные apply-операции, способные изменить persistent status, канон или корреляционное состояние
одной позиции, ОБЯЗАНЫ наблюдаться в одном линейном порядке независимо от источника.

### REQ-INV-005 — Межпроцессная монотонность

Решение о допустимости перехода и его сохранение ОБЯЗАНЫ опираться на одно актуальное сериализованное
состояние. Предварительное чтение вне этой границы не является достаточным доказательством.

### REQ-INV-006 — Атомарный аудит

Реальный переход статуса и его `position_events` ОБЯЗАНЫ фиксироваться атомарно. No-op или отклонённый
конфликт НЕ ДОЛЖЕН создавать фиктивное событие, в частности `closed → closing`.

### REQ-INV-007 — Точное владение cleanup

Поздний result НЕ ДОЛЖЕН удалить новый или чужой `pending` только по symbol. Cleanup требует совпадения
исходного request, position и close evidence.

### REQ-INV-008 — Изоляция независимых позиций

Ordering одной позиции НЕ ДОЛЖЕН сериализовать broker I/O, batch recovery или apply независимых позиций.
Ожидание и ресурсы должны оставаться ограниченными scope конкретной позиции и lifecycle context.

## 7. Функциональные требования

### REQ-FUNC-001 — Успешный close-result для `open`

Если успешный close-result несёт валидное evidence и актуальный status равен `open`, система ОБЯЗАНА
зафиксировать `open → closing`, сохранить это evidence, синхронизировать канон и снять принадлежащий result
`pending` только после достоверного исхода persistence.

### REQ-FUNC-002 — Успешный close-result для `closing`

Если актуальный status равен `closing` и сохранённое evidence совпадает, result ОБЯЗАН завершиться как
идемпотентный success без нового status/audit event; соответствующий `pending` снимается. При другом или
отсутствующем evidence возвращается конфликт, а `pending` сохраняется.

### REQ-FUNC-003 — Успешный close-result для `closed`

Если актуальный status равен `closed` и evidence совпадает, result ОБЯЗАН выполнить terminal cleanup и
завершиться без ошибки, нового status transition и нового audit event. При другом или отсутствующем evidence
он ОБЯЗАН завершиться fail-safe конфликтом без cleanup.

### REQ-FUNC-004 — Несовместимые состояния close-result

Для отсутствующей позиции и статусов `draft`, `opening`, `failed` успешный close-result НЕ ДОЛЖЕН
маскироваться как «already closed». Возвращается различимая ошибка, канон и `pending` не очищаются.

### REQ-FUNC-005 — Полнота close evidence

На baseline успешный close-result ОБЯЗАН иметь непустой broker order ID, а идемпотентный повтор — совпадать
с непустым сохранённым `close_order_id`. После принятия t-63 полнота и равенство определяются scoped
`OrderRef`, причём решающим является `IdentityID` в том же account.

### REQ-FUNC-006 — Матрица close-result

| Актуальный status | Evidence | Обязательный исход |
|---|---|---|
| `open` | валидное evidence result | `open → closing`, один audit event, точный cleanup |
| `closing` | то же evidence | no-op без audit, точный cleanup |
| `closed` | то же evidence | terminal no-op без audit, terminal cleanup |
| `closing` или `closed` | отсутствующее/другое evidence | conflict, без cleanup и без нового audit |
| `draft`, `opening`, `failed` или позиция отсутствует | любое | ошибка state/evidence, без cleanup |

### REQ-FUNC-007 — Успешный open-result

Успешный open-result, относящийся к той же pending position/request и совместимому order evidence, ОБЯЗАН
применять актуальное состояние: `opening` остаётся `opening`, а уже подтверждённый `open` остаётся `open`
и таким сохраняется в каноне. Другой request/position/evidence, terminal либо несовместимое состояние не
маскируется; late result не вправе регрессировать канон в `opening` или очистить чужой pending.

### REQ-FUNC-008 — Terminal order fact

Подтверждённый полный close fill ОБЯЗАН сохранять действующий путь `open|closing → closed`, чтобы быстрый
fill мог опередить result. T-65 НЕ ДОЛЖНА вводить общий `closed → closing` либо запрещать прямой
`open → closed` от terminal broker fact.

### REQ-FUNC-009 — Производное состояние памяти

После каждого применённого перехода или допустимого no-op канон, held-индексы и производный position size
ОБЯЗАНЫ отражать актуальное persistent state. Terminal позиция не должна оставаться held; подтверждённый
`open` не должен быть заменён устаревшим `opening` snapshot.

### REQ-FUNC-010 — Scope terminal cleanup

Terminal cleanup ОБЯЗАН быть повторяемым и безопасным при уже удалённой из held позиции. Он НЕ ДОЛЖЕН
создавать status/audit fact и НЕ ДОЛЖЕН затрагивать pending другого request, position или нового run.

## 8. Конкурентность и порядок событий

### REQ-CONC-001 — Допустимые линейные порядки close

Для одной заявки допустимы оба результата:

1. Result линеаризован первым: `open → closing`, затем terminal broker fact выполняет `closing → closed`.
2. Terminal broker fact линеаризован первым: `open → closed`, затем late result выполняет evidence-aware
   terminal no-op и cleanup.

В обоих случаях итоговый persistent и in-memory status ОБЯЗАН быть `closed`, ложная critical escalation
отсутствует, принадлежащий terminal `pending` отсутствует.

### REQ-CONC-002 — Общая локальная граница apply

Execution result, order apply, trade apply и локальная apply-фаза recovery одной позиции ОБЯЗАНЫ
использовать общий per-position ordering. Короткие операции общей карты/индексов не должны обращать
установленный порядок захвата и создавать взаимную блокировку.

### REQ-CONC-003 — Recovery revalidation

После получения broker snapshot и непосредственно перед position-specific apply система ОБЯЗАНА повторно
прочитать актуальную scoped position внутри общего порядка. Решение по snapshot позиции, прочитанному до
этой границы, запрещено, если состояние успело измениться.

### REQ-CONC-004 — Полнота recovery apply

Общий ordering ОБЯЗАН охватывать ветки `open`, `closing`, `opening` и `draft`, включая восстановление
локального order, подтверждение, rollback и held/pending канон. Делегирование между ветками НЕ ДОЛЖНО
повторно входить в ту же нерекурсивную границу одной позиции.

### REQ-CONC-005 — Внешние операции вне локального ordering

Broker RPC, reconnect и backoff НЕ ДОЛЖНЫ удерживать per-position apply boundary. Их результат является
snapshot evidence и проверяется заново при локальном применении.

### REQ-CONC-006 — Конкурирующие persistent transitions

Если два процесса конкурируют за одну позицию, один переход ОБЯЗАН принять решение после другого по
актуальному status/evidence. Поздний `MarkClosing` не вправе перезаписать уже сохранённый `closed`.

### REQ-CONC-007 — Разные позиции

Операции разных position ID ОБЯЗАНЫ продолжать независимо; сериализация одной строки/позиции не должна
становиться account-, robot- или batch-wide блокировкой.

## 9. Persistence и аудит

### REQ-DATA-001 — Единая атомарная операция перехода

Проверка допустимого from-status, проверка operation-specific evidence, изменение позиции и добавление
audit event ОБЯЗАНЫ составлять одну атомарную сериализованную операцию.

### REQ-DATA-002 — Already-target semantics

Повтор в том же target status является no-op только при совместимом operation-specific evidence.
`MarkClosing`/`ClosePosition` с другим close evidence ОБЯЗАНЫ возвращать различимый conflict без изменения
позиции и без второго audit event.

### REQ-DATA-003 — Все status transitions

Межпроцессная защита распространяется на общий status transition contract, а не только на наблюдавшийся
`MarkClosing`: `ClosePosition`, `RevertClosing`, `MarkOpen`, `MarkFailed` и другие существующие переходы
не должны сохранять решение, принятое по устаревшему status.

### REQ-DATA-004 — Публичное чтение

Обычное чтение позиции не должно приобретать семантику блокирующей transition-операции. Усиленная
сериализация является внутренним свойством mutation path.

### REQ-DATA-005 — Account scope после t-63

После t-63 любая проверка, изменение и evidence lookup ОБЯЗАНЫ включать обязательный `AccountID` и
подтверждённого owner. Unscoped overload, process-default account и подстановка ожидаемого account в
прочитанный объект запрещены.

## 10. Restart, recovery и replay

### REQ-REC-001 — Рестарт робота

После доказанного terminal close и позднего result новый run на переживающем сегменте НЕ ДОЛЖЕН получить
`in_flight` от старого request. Cleanup старого result не вправе удалить новый pending.

### REQ-REC-002 — Рестарт процесса

Process restart очищает только process-local ordering/pending. Persistent terminal status, evidence и audit
остаются авторитетными; replay после старта не должен регрессировать их.

### REQ-REC-003 — Повтор recovery

Повтор одного совместимого broker fact ОБЯЗАН быть идемпотентным. Более старый или несовместимый snapshot
даёт no-op либо различимый conflict согласно state/evidence matrix, но не обратный переход.

### REQ-REC-004 — Отсутствие широкого prune

T-65 НЕ ДОЛЖНА очищать весь pending на lifecycle boundary или по одному terminal status без evidence.
Неоднозначные попытки остаются заблокированными до контракта t-69.

### REQ-REC-005 — Late facts после остановки runner

Process-level broker facts и recovery, приходящие после остановки конкретного runner, сохраняют общий
position ordering и могут завершить позицию; отсутствие активного facade не легализует status regression.

## 11. Ошибки и escalation

### REQ-ERR-001 — Защитная повторная классификация

Если переход `open → closing` отклонён именно как invalid transition из-за конкурентного изменения,
result ОБЯЗАН повторно классифицировать актуальные status/evidence: same-evidence `closed`/`closing` даёт
соответствующий no-op; остальные исходы сохраняют ошибку.

### REQ-ERR-002 — Не маскировать infrastructure error

Произвольная ошибка чтения, записи, transaction или cancellation НЕ ДОЛЖНА преобразовываться в terminal
no-op. Повторная классификация применяется только к различимому domain conflict перехода.

### REQ-ERR-003 — False critical запрещён

Допустимый порядок одной и той же close-заявки НЕ ДОЛЖЕН приводить к critical-stop робота. Different/nil
evidence, несовместимый status и недостоверный success остаются fail-safe ошибками и могут эскалироваться.

### REQ-ERR-004 — Pending при ошибке

При неизвестном, конфликтном или незафиксированном исходе `pending` НЕ ДОЛЖЕН сниматься. Он снимается только
после подтверждённого перехода либо доказанного same-effect no-op.

### REQ-ERR-005 — Placement unknown

`Success:false`, timeout, EOF или cancellation после возможного broker effect НЕ ДОЛЖНЫ считаться решёнными
per-position ordering. T-65 сохраняет текущую границу, а durable классификацию и запрет слепого retry
поставляет t-69/t-41.

### REQ-ERR-006 — Ошибка order apply

T-65 не меняет escalation contract обработчика order stream. До t-51 такая ошибка остаётся объявленным
residual risk; документация не должна утверждать, что общий ordering сам доставляет её владельцу gate/fatal.

## 12. Совместимость t-63 и t-41

### REQ-COMP-001 — Hotfix-first baseline

T-65 функционально принимается на текущем baseline без ожидания t-63. Baseline evidence не должно
выдаваться за окончательную типизированную broker identity.

### REQ-COMP-002 — Сохранение гарантий при t-63

T-63 при переходе на scoped store API и `OrderRef` ОБЯЗАНА сохранить все гарантии ordering, monotonicity,
audit и cleanup t-65. Сравнение выполняется по `IdentityID` в account scope; равенство сырых OrderId/ExecId
не заменяет identity.

### REQ-COMP-003 — Альтернативный порядок интеграции

Если t-63 попадёт в integration branch раньше t-65, t-65 ОБЯЗАНА использовать новые scoped contracts и
не вводить legacy overload/fallback. В любом порядке поставки потеря гарантий t-65 при rebase запрещена.

### REQ-COMP-004 — Граница t-41

Transport/fork часть t-41 может развиваться независимо. Пересекающиеся изменения position/facade ОБЯЗАНЫ
потребить status-ordering t-65; t-41 не становится вторым владельцем transition arbitration.

### REQ-COMP-005 — Retry-neutral acceptance

Требования t-65 НЕ ДОЛЖНЫ закреплять число placement retry, `PlaceRetry` либо legacy transport lifecycle,
поскольку t-41 удаляет competing placement retry, а t-69 определяет durable unknown outcome.

### REQ-COMP-006 — Consumed revisions

Планирование t-65 ОБЯЗАНО зафиксировать фактически потреблённые ревизии t-63 и t-41. Устаревшая ссылка
t-41 на constraints t-63 revision 3 должна быть обновлена владельцем t-41 до её планирования; это не
блокирует requirements t-65.

### REQ-COMP-007 — Scoped trade replay сохраняет T-63 семантику

В scoped-профиле точный повтор уже сохранённого trade ОБЯЗАН оставаться идемпотентным, даже если
связанная parent position впоследствии отсутствует. Повтор не создаёт новую trade-запись и не меняет
финансовые агрегаты, position status, audit или pending. Trade с тем же `trade_id`, но несовместимым
содержимым либо identity ОБЯЗАН сохранять типизированный отказ T-63; такой отказ не является ошибкой
персистирования и не должен запускать соответствующую critical/fatal escalation. Новый trade без
существующего parent не должен фиксироваться.

## 13. Наблюдаемость

### REQ-OBS-001 — Штатный late result

Same-evidence `closing`/`closed` no-op ОБЯЗАН быть различим в структурированном логе как штатный исход,
включая account после t-63, robot, run, request, position, order identity, current status и outcome.

### REQ-OBS-002 — Настоящий конфликт

Different/nil evidence и несовместимый status ОБЯЗАНЫ логироваться отдельно от штатного fast fill с
фактическим current status и причиной отказа; секреты и broker payload не логируются.

### REQ-OBS-003 — Metric cardinality

Request, position, OrderId, ExecId и IdentityID НЕ ДОЛЖНЫ становиться Prometheus labels. T-65 не обязана
вводить отдельный counter на каждый штатный быстрый fill; регресс false critical доказывается проверками.

### REQ-OBS-004 — Residual trade risk

До раннего среза t-53 операторская документация ОБЯЗАНА трактовать `external trade ignored` рядом с только
что размещённой заявкой как возможную потерю attribution, а не как доказанную внешнюю сделку.

## 14. Нефункциональные требования

### REQ-NFR-001 — Bounded critical section

Per-position apply boundary должна охватывать только необходимую локальную revalidation, persistence и
синхронизацию памяти; внешняя сеть, backoff и весь recovery batch в неё не входят.

### REQ-NFR-002 — Deadlock freedom

Порядок внутренних границ синхронизации ОБЯЗАН быть единым для result/order/trade/recovery. Делегирование
recovery одной позиции не должно повторно захватывать уже принадлежащую той же операции границу.

### REQ-NFR-003 — Сохранение пропускной способности

Медленная или конфликтная позиция не должна останавливать применение независимых positions. Допустима
только конкуренция операций одного position ID и соответствующей persistent записи.

### REQ-NFR-004 — Backward-compatible schema

T-65 не добавляет таблицы, новые persistence entities либо data migration. Изменение t-63 schema
потребляется как внешний совместимый контракт.

## 15. Документация

### REQ-DOC-001 — Фактический close flow

Документация книги ОБЯЗАНА показывать актуальный порядок t-43/t-65: close signal оставляет позицию `open`,
успешный сохранённый result задаёт `closing`, а terminal stream/reconciliation задаёт `closed`.

### REQ-DOC-002 — Ordering и evidence

Документация ОБЯЗАНА различать process-local ordering, cross-process transition serialization и
same-effect evidence. Формулировка «status уже terminal» без проверки заявки недостаточна.

### REQ-DOC-003 — Границы исправления

Документация ОБЯЗАНА явно отделять исправленный status race от trade-before-order t-53,
`placement_unknown` t-69 и order-apply escalation t-51.

## 16. Зависимости и порядок поставки

| Задача | Поставляемый/потребляемый контракт | Связь с t-65 |
|---|---|---|
| t-32 | Single-author terminal state, stream/recovery apply, per-position order/trade ordering | Действующий baseline |
| t-42 | Dual-key broker events и локальная атрибуция | Действующий baseline, но raw O/E не заменяют identity t-63 |
| t-43 | `MarkClosing` после успешного placement и текущий неполный race guard | Непосредственный predecessor дефекта |
| t-63 | Account-scoped store/API и `OrderRef.IdentityID` | Не функциональный blocker hotfix; обязательная code-level compatibility |
| t-41 | Managed transport, removal competing retry, account-scoped inventory consumers | Пересекающиеся изменения потребляют t-65 и t-63 |
| t-53 | Durable raw trade intake и late attribution | Отдельный ранний срез для второго дефекта инцидента |
| t-50 | Account catch-up entrypoints и typed source outcome | Production стыки основного checkout; не поглощать coordinator/gate policy |
| t-58 | Exact decimal cumulative order fill | Не источник позиционного размера и не placement resolver |
| t-76 | Close sizing из Trade facts | Вне T-65 |
| t-69 | Durable placement attempt/unknown outcome | Владелец неоднозначного `Success:false` и безопасного повтора |
| t-51 | Reconciliation protections и order-apply fail-closed escalation | Владелец deferred log-and-drop риска |

Актуальный порядок: T-63 уже входит в локальный scoped baseline; T-65 реализуется поверх него.
Исходный hotfix-first порядок сохранён только как compatibility fixture. Catch-up T-50 основного
checkout требует расширения entry inventory; пересекающиеся части T-41 потребляют ordering T-65. Ранний срез t-53 поставляется отдельно
после необходимых account-scoped identity результатов t-63.

## 17. Остаточные риски

| ID | Риск после t-65 | Mitigation / владелец |
|---|---|---|
| RISK-001 | Trade до локального order всё ещё может потеряться для trade lens | Операторская диагностика; raw inbox/late attribution t-53 |
| RISK-002 | Broker effect при `Success:false` остаётся неоднозначным | Fail-safe pending; durable attempt resolver t-69 |
| RISK-003 | Ошибка order apply может остаться только в логе | Scoped fail-closed/escalation t-51 |
| RISK-004 | Legacy пустой/неоднозначный close ref не позволяет доказать same effect | Fail-safe conflict; typed identity t-63, без эвристики |
| RISK-005 | Broker snapshot может быть неполным или устаревшим | Revalidation предотвращает regression; полнота evidence t-51/t-69 |
| RISK-006 | Межзадачный rebase способен потерять ordering/evidence контракт | Обязательные compatibility requirements и повторная итоговая проверка t-63/t-41 |

## 18. Трассировка proposal/review → requirements

| Источник | Покрывающие требования |
|---|---|
| P1, P2, R1 | REQ-INV-001/004, REQ-FUNC-001—008, REQ-CONC-001/002 |
| P3, R4 | REQ-INV-005/006, REQ-CONC-006, REQ-DATA-001—004 |
| P4, R2, R3, R6 | REQ-INV-007, REQ-FUNC-002—005/009/010, REQ-REC-001/004, REQ-ERR-001—004 |
| P5 | REQ-CONC-001/006, REQ-ERR-001/003 |
| P6, R7 | REQ-OBS-004, REQ-DOC-003, RISK-001 |
| P7, R5 | REQ-INV-003, REQ-FUNC-008, REQ-COMP-005 |
| P8, SCR-65-001 | REQ-INV-002, REQ-FUNC-002—006, REQ-DATA-002 |
| P9 | REQ-FUNC-007/009, REQ-CONC-002 |
| P10, SCR-65-002 | REQ-CONC-003—005, REQ-REC-003/005, REQ-NFR-001/002 |
| P11 | REQ-ERR-005, REQ-COMP-005, RISK-002 |
| SCR-65-003/005 | REQ-COMP-001—006, раздел 16 |
| SCR-65-004, R8 | REQ-ERR-006, RISK-003 |
| Устаревшая docs state machine | REQ-DOC-001—003 |

## 19. Область изменений

- Домены микросервиса: position book/facade/recovery, position store и audit, order-stream integration,
  документация робота, unit/concurrency/store-integration проверки следующего этапа.
- Зависимости от внешних систем: Finam Trade API и PostgreSQL используются через существующие контракты;
  новые внешние API или сервисы не вводятся.
- Открытых продуктовых решений и blocker для перехода к acceptance criteria нет.
