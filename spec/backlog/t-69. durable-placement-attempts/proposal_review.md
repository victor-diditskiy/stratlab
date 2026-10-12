# Историческое code review объединённой спецификации t-58 (материал для t-69)

> Этот review выполнен до разделения ранней decimal-фазы и durable placement stage. Находки SCR-58
> сохранены как исторические ID; decimal producer path относится к t-58, остальные findings требуют
> повторной оценки в границах t-69. Отчёт не является review новой постановки и не закрывает её gates.
> SCR-58-005 уточнён повторным review новой t-58: decimal producer-path пробел повторно открыт в
> [`t-58/proposal_review.md`](../t-58.%20decimal-filled-quantities/proposal_review.md); тезис о потере
> early evidence через recovery read path исправлен — `ListKnownOrders` уже применяет max observed fill.

Статус: ИСТОРИЧЕСКИЙ REVIEW ОБЪЕДИНЁННОЙ ПОСТАНОВКИ; НЕ REVIEW T-69.
Дата: 2026-10-02.

## 1. Итог

Proposal правильно выделяет P0-риск: ошибка mutating RPC не доказывает отсутствие заявки, process-local
`seen`/pending не переживают crash, а close retry способен создать второй внешний effect. После review
постановка задаёт достаточный fail-safe baseline: durable attempt state machine, один `PlaceOrder` на
attempt, постоянный конфликтный gate, targeted resolver и запрет retry при недоказанном отсутствии.

Автоматический повтор после потерянного ответа остаётся условным: vendored proto подтверждает наличие
`ClientOrderId`, но не подтверждает его broker-side idempotency, срок уникальности и полноту поиска
terminal orders. Это не блокирует безопасную реализацию — unresolved attempt остаётся unknown без resend, —
но evidence по внешнему контракту обязательно до фиксации requirements, обещающих автоматическое
разрешение отсутствия.

## 2. Границы и evidence

Проверено read-only:

- `HEAD=f7372ac` и текущее dirty-дерево основного checkout; пользовательские WIP t-41/t-63/t-65 и
  account/order identity учтены как интеграционная поверхность, но не объявлены реализованной t-58;
- `executor.go`, `facade.go`, `book.go`, `book_recovery.go`, `order_placer.go`, `refresh.go`, order stream,
  `events/types.go`, DI GetOrders adapter, order/identity stores и относящиеся tests;
- vendored Finam proto/API signatures для `Order.ClientOrderId`, `Comment`, `GetOrder`, `GetOrders`;
- связанные proposals t-36/t-41/t-50/t-51/t-59/t-63/t-65 и architecture review;
- skills `spec-code-review`, `task-analysis`, `finam-grpc-client`, `trading-executor`,
  `order-management`, `trading-position`, `store` и project memory по flow inventory.

Не выполнялись runtime-тесты, broker RPC, миграции, обращения к БД и кодовые изменения. Review проверяет
достаточность постановки, а не наличие реализации. Строки кода относятся к текущему dirty checkout.

## 3. Карта критических потоков

| Гарантия | Текущий путь | Пробел baseline | Целевой механизм t-58 |
|---|---|---|---|
| Одна отправка attempt | `Facade → Executor.Place/PlaceRetry → OrderPlacer.place` | facade retry плюс вложенный auth retry | durable `prepared→dispatching`, один mutating RPC |
| Ошибка ответа не равна reject | `Executor.place` | любой `err` становится `Success:false` | typed accepted/rejected/unknown classifier |
| Crash-safe dedup | `Executor.seen`, `bookSegment.pending` | только память, `PlaceRetry` обходит seen | attempt store, unique unresolved gate, atomic claim |
| Lost response разрешается адресно | comment + `GetOrders`; `GetOrder(orderID)` | comment не уникален для attempt, broker ID потерян | stable client ID + versioned token + доказанный query source |
| Accepted response переживает DB failure | Place response → `CreateOrderRef` | IDs возвращаются только в памяти и затем теряются | durable dispatching, bounded persist, resolver by stable correlation |
| Unknown open не становится failed | `applyOpenResult`/`reconcileOpening` | failure/empty snapshot ведут в `MarkFailed` | attempt-aware held state и resolver |
| Дробный fill не теряется | order stream/GetOrders/recovery | `int64`/`IntPart()`, parse error→zero | decimal end-to-end, monotone evidence/materialization |
| Late facts не создают второго автора | order/trade/result/recovery | разные входы и порядок | typed `OrderRef` + t-65 ordering + idempotent attempt resolution |

## 4. Findings

### SCR-58-001 — Attempt persistence не имела владельца и исполнимой state machine

- Статус: RESOLVED IN PROPOSAL.
- Severity: CRITICAL.
- Тип: пробел постановки / межзадачное противоречие.
- Confidence: HIGH.
- Где: прежние «Что нужно сделать» и R2; `executor.go:135-175`, t-59 proposal §reservation-store.
- Evidence: proposal требовал запись attempt до RPC, но относил `schema/store, первичную запись` к t-59,
  которая владеет risk-reservations, а не placement attempts. Состояния до/после отправки не задавали,
  какой crash window безопасно допускает send.
- Контрпример: процесс пишет абстрактный intent, падает; второй процесс не может отличить «ещё можно
  отправить» от «RPC уже мог уйти» и либо блокирует навсегда без модели, либо создаёт дубль.
- Последствие: центральная crash-safety гарантия не реализуема однозначно.
- Коррекция: t-58 владеет attempt schema/store/audit; state machine `prepared→dispatching→outcome`,
  атомарный однократный claim и консервативный unknown после любого crash в `dispatching`.
- Проверка закрытия: два crash-окна до/после durable dispatching и два конкурентных sender-а.

### SCR-58-002 — Один логический вызов Executor сейчас способен выполнить несколько PlaceOrder

- Статус: RESOLVED IN PROPOSAL.
- Severity: CRITICAL.
- Тип: существующий дефект кода / пробел постановки.
- Confidence: HIGH.
- Где: `facade.go:295-349`, `executor.go:157-175`, `order_placer.go:86-101`, `refresh.go:24-41`.
- Evidence: close facade вызывает `PlaceRetry`, который обходит `seen`; внутри каждого вызова
  `RetryUnauthenticated(...,1,...)` повторяет mutating closure после auth refresh.
- Контрпример: первый RPC принят, ответ потерян/классифицирован `Unauthenticated`; внутренний retry создаёт
  второй order ещё до facade retry, затем facade способен добавить третий.
- Последствие: close может перевернуть позицию; open создаёт незапланированную экспозицию.
- Коррекция: норматив «не более одного mutating RPC на attempt»; auth/transport recovery не переигрывает
  closure, новый attempt создаётся только после доказанного reject.
- Проверка закрытия: fake transport считает RPC при Unauthenticated/timeout/reconnect и всегда видит один.

### SCR-58-003 — Client-order ID существовал в API, но proposal оставлял ключевую корреляцию как исследование

- Статус: RESOLVED IN PROPOSAL; external semantics remain gated.
- Severity: CRITICAL для автоматического resolver, MAJOR для fail-safe baseline.
- Тип: пробел постановки / непроверенное допущение API.
- Confidence: HIGH по локальной API surface, UNKNOWN по server guarantees.
- Где: прежние R2/R3; vendored `orders_service.pb.go:900-983`,
  `orders_service_grpc.pb.go:64-73`; `real_order_streaming.go:109-121`, `robot_process.go:705-720`.
- Evidence: `Order.ClientOrderId` есть и ограничен 20 символами, comment — 128; код не задаёт и не переносит
  client ID. `GetOrder` принимает только broker `OrderId`, которого нет при потерянном Place response.
- Контрпример: response потерян, текущий comment одинаков для повторов позиции, `GetOrder` вызвать нечем,
  пустой `GetOrders` не доказывает отсутствия; реализация ошибочно разрешает resend по таймеру.
- Последствие: ложная адресность и повтор неизвестной заявки.
- Коррекция: стабильный unique client ID, versioned backward-compatible comment token, перенос через все
  DTO/store/recovery; автоматический resend остаётся запрещённым без доказанной server semantics.
- Проверка закрытия: echo/search/duplicate behavior фиксируются official/sandbox evidence; негативный
  результат сохраняет unknown, а не ослабляет критерий.

### SCR-58-004 — Ошибка персиста после accepted response была описана как сохранение известных IDs

- Статус: RESOLVED IN PROPOSAL.
- Severity: CRITICAL.
- Тип: противоречие / failure-window gap.
- Confidence: HIGH.
- Где: прежний R1; `executor.go:204-223`, `persistOrder:242-267`.
- Evidence: broker IDs появляются в ответе до `CreateOrderRef`; при ошибке store результат содержит только
  `Success:false/Critical:true`, а durable строки с IDs может не существовать. Crash уничтожает память.
- Контрпример: broker accepted, DB недоступна, запись IDs падает, процесс завершается; фраза «IDs сохранены»
  неверна, а повтор по старому path может снять pending.
- Последствие: resolver теряет единственный broker ID и может допустить дубль.
- Коррекция: attempt уже durable в `dispatching`; bounded persist использует IDs в памяти, после crash
  resolver ищет по client ID/token. До подтверждённого commit outcome остаётся unknown.
- Проверка закрытия: broker success + DB failure + process crash + поздний GetOrders/live event.

### SCR-58-005 — Decimal-фаза не закрывала silent-zero и early-evidence overwrite

- Статус: ЧАСТИЧНО УТОЧНЁН ПОСЛЕ SPLIT; producer-path finding повторно открыт в t-58 review.
- Severity: MAJOR.
- Тип: пробел постановки / существующий дефект кода.
- Confidence: HIGH.
- Где: `events/types.go:115-160`, `executor.go:310-334`, `real_order_streaming.go:118-121`,
  `shared.go:279-287`, `robot_process.go:715-720`, `book_recovery.go:282-303`,
  `order_identity_store.go:253-260`, `order_store.go:115-140`.
- Evidence: в границах исходного объединённого review три DTO использовали `int64`, несколько путей
  вызывали `IntPart()`, а invalid decimal становился нулём без ошибки. Уточнение после split: `ListKnownOrders`
  накладывает max `observed_filled_quantity`, поэтому recovery через этот read path сохраняет раннее значение;
  прямой `GetOrderByID` и payload `finam_orders` всё ещё могут вернуть меньшее значение. См. актуальные
  evidence и line anchors в t-58 `proposal_review.md`.
- Контрпример: fill `0.5` превращается в 0; либо stream сохраняет 4, поздний Place response materializes 2,
  recovery через `ListKnownOrders` видит 4, но прямое чтение payload показывает 2.
- Последствие: неверный close size, повторное закрытие и неправильная capacity downstream.
- Коррекция: decimal end-to-end, parse error fail-closed, materialization/write-through берёт монотонный max
  одного cumulative fact; order cumulative и trades не суммируются как независимые fills.
- Проверка закрытия producer-path: `0.5`, invalid decimal, atomic snapshot validation и перестановка
  early stream → Place persist → restart; выполняется в отдельном t-58 review/implementation.
- Проверка persistence-расхождения: DB payload, `GetOrderByID`, `ListKnownOrders` и restart должны
  возвращать один монотонный максимум; конкретная коррекция описана в t-58 `proposal_review.md` SCR-58-007.

### SCR-58-006 — Recovery способен объявить unknown-open failed по пустому snapshot

- Статус: RESOLVED IN PROPOSAL.
- Severity: CRITICAL.
- Тип: существующий дефект кода / неполная change surface.
- Confidence: HIGH.
- Где: `book.go:772-788`, `book_recovery.go:635-659`, `709-718`.
- Evidence: любой `!Success` вызывает `MarkFailed`; `reconcileOpening` при отсутствии matching order вызывает
  `failOpeningUnconfirmed`, который делает `opening→failed`. Ни одна ветка не читает durable attempt outcome.
- Контрпример: broker accepted open, response потерян, первый GetOrders ещё пуст; restart recovery маркирует
  позицию failed, после чего поздняя заявка/fill приходит к terminal position.
- Последствие: локальная книга разрешает новое действие при реальной внешней экспозиции.
- Коррекция: unresolved attempt имеет приоритет над absence heuristic; opening остаётся held, resolver
  продолжает работу. Failed допустим только после сохранённого доказанного reject/no-fill.
- Проверка закрытия: empty-first/visible-later и terminal-history scenarios после restart.

### SCR-58-007 — T-41/t-63/t-65 меняют ту же поверхность и должны иметь явный integration contract

- Статус: RESOLVED IN PROPOSAL.
- Severity: MAJOR.
- Тип: риск изменения / межзадачная зависимость.
- Confidence: HIGH.
- Где: t-41 managed transport, t-63 typed `OrderRef`, t-65 delivery/compatibility sections.
- Evidence: t-41 удаляет generic placement retry и запрещает full reconnect до t-58; t-63 меняет account/
  order identity/store; t-65 меняет те же result/stream position transitions и terminal evidence.
- Контрпример: t-58 реализуется поверх raw order strings или старого facade retry, затем rebase теряет attempt
  gate либо создаёт второго автора `closed`.
- Последствие: отдельно принятые задачи при интеграции возвращают duplicate/race.
- Коррекция: t-58 потребляет t-63 account/OrderRef и t-65 ordering; t-41 остаётся владельцем transport,
  но один attempt owner и один mutating RPC являются обязательным итоговым контрактом.
- Проверка закрытия: plan фиксирует consumed revisions и post-rebase regression suite на итоговых signatures.

## 5. Выполненные уточнения proposal

1. Разделено владение placement-attempt t-58 и risk-reservation t-59.
2. Добавлена исполнимая state machine с durable pre-dispatch boundary и conservative crash semantics.
3. Зафиксирован один mutating RPC на attempt и запрет nested auth/facade transport retry.
4. Проверенная API surface отделена от неподтверждённых server guarantees.
5. Client ID/token включены в Place/live/GetOrders/store/recovery change surface с legacy compatibility.
6. Ошибка персиста accepted response больше не предполагает несуществующий durable broker ID.
7. Decimal-фаза дополнена invalid-value и early-evidence monotonicity сценариями.
8. Recovery empty snapshot больше не является доказательством reject при unresolved attempt.
9. Добавлен явный integration contract с t-41/t-63/t-65 и формула residual close quantity.

## 6. Оставшийся внешний контракт

| ID | Решение/evidence | Риск без закрытия | Безопасный baseline | Полноценный вариант | Рекомендация |
|---|---|---|---|---|---|
| EXT-58-001 | Scope/TTL/duplicate semantics `ClientOrderId`; echo в Place/GetOrders/stream | ложное обещание idempotent resend | неизвестная attempt остаётся unknown, resend запрещён | broker-confirmed idempotent key и адресный terminal lookup | Зафиксировать official/sandbox evidence; при отсутствии оставить baseline |
| EXT-58-002 | Полнота/retention terminal orders и executions в query API | пустой snapshot ошибочно докажет отсутствие | пустой/not-found никогда не разрешает retry | документированный cursor/history или отдельный endpoint с absence proof | Не подменять grace-периодом |

Это не новый продуктовый выбор: действующая safety-политика однозначна. Неподтверждённая гарантия снижает
автоматическую доступность resolver, но не ослабляет запрет duplicate placement.

## 7. Остаточные риски вне t-58

- T-53 остаётся владельцем durable raw trade inbox и late attribution; attempt journal не заменяет его.
- T-73/t-51 владеют broker-net watermark и общими reconciliation protections; совпадение net не доказывает
  исход конкретной заявки.
- T-59 владеет reservation accounting и release capacity; t-58 предоставляет только outcome/evidence.
- T-65 владеет position status ordering/terminal cleanup; t-58 не создаёт второго автора `closed`.
- Domain skills `trading-executor`, `order-management`, `trading-position` частично описывают старые
  signatures/семантику; при реализации их нужно синхронизировать через skill-builder, но это не меняет
  normative proposal.

## 8. Готовность и следующий шаг

Proposal готов к этапу `00-proposal-to-requirements` при fail-safe baseline: никакого автоматического retry
после unknown без EXT-58-001/002. Requirements должны разложить decimal-фазу и durable attempt/resolver на
раздельно принимаемые этапы, зафиксировать consumed revisions t-41/t-63/t-65 и приложить внешнее API
evidence либо явно сохранить операторски разрешаемый unknown. В этой review-сессии requirements/AC/plan
не создавались.
