# Proposal: Линеаризация закрытия позиции при опережающем broker stream (t-65)

Статус: SCOPE SPLIT APPROVED; актуализация baseline 2026-10-07, delta verification PENDING.

Текущая карта кода и findings: [proposal_review.md](proposal_review.md), прогресс — [status.md](status.md).
Инцидент и пункты P1–P11 ниже сохраняют исходное объяснение; гарантии ещё не реализованы.
После T-63 store уже получает position row lock через `lockWriteParents` и повторно читает row.
Поэтому прежнее утверждение P3 об отсутствии всякой межпроцессной сериализации историческое:
теперь требуется evidence-aware no-op/committed outcome и совместимость с parent locks.
Trade insert/retry уже выполняется до position lock; lock защищает последующий recalc.
T-69 владеет placement outcome/retry, T-58 — только exact cumulative order fill, T-76 — close sizing.
Catch-up T-50 уже присутствует в основном checkout, но ещё отсутствует в локальном baseline T-65.

## Резюме

Устранить ложную критическую остановку робота, когда рыночная close-заявка исполняется настолько быстро,
что order stream переводит позицию `open → closed` одновременно с обработкой успешного результата
`PlaceOrder`. Текущая защита из t-43 проверяет статус отдельным чтением, но проверка и следующий
`MarkClosing(open → closing)` не образуют атомарную операцию. В результате допустимый порядок событий
превращается в ошибку `from closed to closing: invalid position status transition`, хотя брокерская
позиция уже штатно закрыта.

Задача должна линеаризовать локальный execution-result с order/trade stream по `position_id`, исключить
регресс терминального статуса на уровне store, гарантированно снять завершённый in-memory `pending` и
закрыть пробел в тесте t-43. Стратегию, размер заявки, retry размещения и единоличного автора финального
`closed` менять нельзя.

Повторный разбор исходного лога выявил второй независимый дефект: trade-событие может прийти раньше,
чем Executor сохранит `finam_orders`, и при пустом broker comment сейчас необратимо отбрасывается как
external. По принятому решению задача разделена: полное lossless-решение этого дефекта принадлежит
раннему срезу t-53 (raw account trade inbox и поздняя атрибуция), а t-65 исправляет аварийное закрытие и
явно доказывает/документирует остаточный риск. T-65 не создаёт временный недолговечный retry-cache,
конкурирующий с t-53.

## Наблюдаемый инцидент 2026-10-01

Робот:

- `robot_id=f6288690-8755-4cee-ad24-08fa7a21c3af`;
- `robot_name=cny-fuc-630/1050/1051/605`;
- `run_id=f426875c-fc06-45f6-bba1-6fe60350e1dd`;
- `position_id=d5d590ed-ffe4-4e8d-85a3-08949d389e54`;
- `order_id=2022430607116680495`;
- `trade_id=2022430607115568425`;
- `symbol=CRZ6@RTSX`.

Фактическая последовательность:

1. `10:05:00.074` — стратегия публикует close-сигнал BUY.
2. `10:05:00.335` — order stream уже видит активную close-заявку; позиция ещё `open`.
3. `10:05:00.347` — trade stream приносит исполнение той же заявки, но `comment=""`; локальной строки
   `finam_orders` ещё нет, поэтому событие логируется как `external trade ignored (not attributable)`.
4. `10:05:00.374` — Executor завершает `persistOrder` и пишет `order placed`.
5. `applyCloseResult` читает позицию как `open`.
6. Order stream обрабатывает terminal filled и выполняет `ClosePosition(open → closed)`.
7. `applyCloseResult` использует устаревший результат чтения и вызывает `MarkClosing`; store уже видит
   `closed` и возвращает `ErrPositionInvalidTransition` для `closed → closing`.
8. AsyncBus трактует ошибку chain-handler как critical, останавливает только этого робота; Supervisor
   планирует auto-restart.
9. После рестарта `LoadHeld`/`RestorePositions` закономерно не находят held-позицию: она уже `closed`.

Два других робота в том же интервале закрылись успешно, потому что у них `applyCloseResult` успел
зафиксировать `closing` до terminal order event. Это подтверждает timing-dependent race, а не ошибку
стратегии, symbol routing или смешивание позиций разных роботов.

## Инвентаризация текущего потока

### Синхронная ветка результата размещения

`StrategySignal → AsyncBus robot worker → RobotPositionFacade.placeCloseWithRetry → Executor.Place →
persist finam_orders → bookSegment.HandleExecutionResult → applyCloseResult`.

`applyCloseResult` сейчас:

1. отдельно вызывает `GetPositionByID`;
2. если снимок `open`, отдельно вызывает `MarkClosing`;
3. обновляет in-memory `byPos` и снимает `pending` только после успеха.

### Асинхронная ветка брокера

`Finam order stream → OrderStreamProvider → OrderStreamHandler → PositionBook.ApplyOrderState →
bookSegment.applyOrderState → applyCloseFilled → ClosePosition`.

`applyOrderState` уже захватывает `lockPosition(positionID)`. Trade stream использует тот же per-position
mutex. `applyCloseResult` в эту сериализацию не включён, хотя изменяет тот же агрегат и тот же DB-status.

### Персистентный переход

В текущем scoped baseline `PositionStore.transition` читает позицию, вызывает `lockWriteParents`
(robot/run/position `FOR UPDATE`), повторно читает row и только затем проверяет статус/пишет audit.
Безусловный same-status no-op ещё не сверяет operation-specific evidence. Дополнительный committed
outcome отсутствует; parent locks также сериализуют разные позиции одного robot/run. Старое описание
неблокирующего transition относилось к исходному инциденту, не к текущему коду.

## Корневые причины и найденные пробелы

### P1. TOCTOU в гарде t-43 — корень critical-stop

Проверка `cur.Status != open` корректна только если stream закрыл позицию до чтения. Она не закрывает
окно `read(open) → stream closes → MarkClosing`. Именно этот порядок зафиксирован в инциденте.

### P2. Неполная область per-position сериализации

Per-position mutex заявлен как сериализатор order/trade stream, но результат принятой заявки является
третьим автором локальных `opening/closing` и не использует mutex. FIFO AsyncBus защищает только
сигналы одного робота и не упорядочивает отдельные process-wide broker streams.

### P3. Store transition защищает транзакционность, но не конкурентную монотонность

Историческая причина: отсутствие сериализации на исходном incident baseline. После T-63 position
row уже блокируется через parent guard. Remaining scope — evidence-aware same-target/terminal outcomes,
явное владение commit и проверка совместимости lock-протокола с независимыми позициями; убрать parent
guards ради нового private reader без доказательства account/owner isolation нельзя.

### P4. Pending способен пережить robot restart

На ошибке `MarkClosing` `applyCloseResult` намеренно не снимает `pending`. `bookSegment` переживает
рестарт робота, `Facade.Stop` и `LoadHeld` не очищают pending. Поэтому после ложной ошибки закрытая
позиция исчезает из held, но будущий open того же символа может отклоняться как `in_flight` до полного
перезапуска процесса.

### P5. Тест t-43 моделирует только один край окна

`TestClose_StreamClosedBeforeApply_MarkClosingSkipped` сначала полностью выполняет `ClosePosition`, а
затем запускает `HandleExecutionResult`. Он проверяет порядок `close → read → skip`, но не
`read(open) → close → mark-closing`.

### P6. Trade-before-order необратимо теряется из trade lens

`ApplyTrade` сначала ищет локальную заявку, затем парсит comment. В инциденте оба evidence ещё/уже
отсутствовали: Executor сохраняет order после broker RPC, а broker trade пришёл раньше и без comment.
Событие немедленно классифицировано external и ack-нуто. Robot restart не помогает:
`ReconcileFromTrades` защищён process-wide `sync.Once` и вызывается только на старте процесса.

Это объясняет отсутствие фактического exit-trade в `finam_trades` и риск вечных NULL/partial execution metrics.
Однако durable raw inbox, quarantine и late attribution уже подробно принадлежат t-53; локальный sleep
или in-memory retry в t-65 потеряет событие при crash и создаст второй resolver.

### P7. Terminal FILLED может прийти с нулевым ExecutedQuantity

Лог содержит terminal close при `close_filled=0`. Код сознательно закрывает позицию по terminal status
независимо от полноты quantity и ждёт trade catch-up. Сам лог не доказывает одну причину нуля:

- broker мог прислать terminal status с `ExecutedQuantity=0`;
- fill-event мог прийти до `CreateOrder`, а `UpdateOrderFilledQuantity` для отсутствующей строки является
  успешным no-op (`RowsAffected` не проверяется);
- связь OrderId/ExecId могла стать доступна позднее.

Потерянный trade P6 ухудшает последующую сходимость, но не является прямым источником поля
`close_filled`, которое вычисляется из `finam_orders`. Перевод quantity-протокола на decimal и
точность fill принадлежит t-58, placement evidence — t-69, catch-up — t-50; t-65 не должен менять автора `closed` или считать
fill из ответа `Place`.

### P8. Гард t-43 слишком широко принимает любой `status != open`

Текущий `applyCloseResult` выполняет clean no-op для `nil`, `closing`, `closed`, `failed`, `draft` и
`opening`, логируя их как «already closed». Штатными являются только:

- `closed` — terminal close уже применён;
- `closing` — допустимый идемпотентный результат, если order evidence согласован.

Остальные состояния должны оставаться ошибками, иначе реальная порча state machine маскируется.

### P9. Симметричная memory-race на успешном открытии

`applyOpenResult` также не использует `posMu`: он может прочитать `opening`, затем order stream выполнит
`opening → open` и обновит канон, после чего result-путь положит в `byPos` устаревший snapshot
`opening`. БД останется `open`, но `openOfLocked` не увидит позицию, и close-сигнал получит ложный
`no_position`. Поэтому mutex должен охватывать весь `HandleExecutionResult`, а не только close-ветку.

### P10. Recovery apply не участвует в общей сериализации

`RestorePositions` выполняет broker RPC вне локов (правильно), но затем вызывает `MarkClosing`,
`ClosePosition`, `RevertClosing`, `MarkOpen/Failed` и меняет канон без `posMu`. Локальная apply-фаза
готового broker snapshot должна сериализоваться с live order/trade/result путями по той же позиции;
сетевой `GetOrders/GetTrades` под mutex переносить нельзя.

### P11. Failure-result против фактического fill mutex не разрешает семантически

Если broker принял заявку, но RPC вернул timeout/error, успешный stream fill может конкурировать с
`ExecutionResult{Success:false}`. Один mutex только упорядочит события, но не докажет, был ли внешний
effect: open-result способен выполнить `MarkFailed`, а close retry — отправить вторую заявку. Это уже
точно сформулированный `placement_unknown` из t-69. T-65 исправляет наблюдаемый success-result interleaving
и не должен ошибочно объявлять unknown-placement решённым одной локальной блокировкой.

## Цели

1. Для любого порядка `applyCloseResult` и terminal order event той же close-заявки итог позиции
   монотонен и равен `closed`; событие или result другой заявки не принимается за идемпотентный повтор.
2. Успешно исполненный close не вызывает critical-stop из-за позднего результата размещения.
3. `pending[symbol]` снимается при доказанном terminal status и не блокирует следующий run.
4. Параллельные store transitions не способны регрессировать `closed` обратно в `closing`.
5. Аудит `position_events` соответствует выбранному линейному порядку без фиктивного `closed→closing`.
6. Регрессия воспроизводит настоящее окно между предварительным чтением и переходом, а не только
   «stream завершился до входа в функцию».
7. Логи и документация отличают исправленный status-race от связанной потери trade attribution.
8. Быстрый open-fill не способен регрессировать in-memory `open` обратно в `opening`.

## Не цели

- Не менять стратегию `FuturesUniversalClassic`, времена сигналов, side или close size.
- Не сериализовать заявки разных роботов/символов; это область t-54.
- Не менять retry/placement-unknown; это область t-69.
- Не реализовывать account net-position reconciliation; это t-73/t-51.
- Не вводить временный in-memory trade retry вместо durable inbox t-53.
- Не использовать `ExecutionResult.FilledQuantity` как второго автора `closed`: terminal status остаётся
  у order stream/reconciliation.

## Принятая декомпозиция

### Deliverable A — t-65: bounded safety hotfix

T-65 включает только R1–R6 и соответствующие тесты: единый per-position ordering для result/stream/
recovery apply, монотонные store transitions, terminal cleanup и устранение stale in-memory status.
Этот deliverable не содержит SQL-миграций новых сущностей, resolver raw trades или изменений trade-lens
семантики. Гарантия t-65 не зависит от готовности t-63 функционально, но реализация обязана учитывать
code-level compatibility и порядок поставки с t-63/t-41, описанные ниже.

T-65 считается принятой, когда доказано, что быстрый broker fill больше не вызывает ложный
`closed → closing`, critical-stop или вечный terminal pending. Наличие сохранённого raw trade не входит
в критерий готовности t-65 и остаётся явно объявленным residual risk до поставки t-53.

### Deliverable B — ранний срез t-53: lossless trade intake

Отдельно и сразу после необходимых результатов t-63 поставляется самостоятельно принимаемый ранний срез
t-53: durable raw trade inbox, состояния `unresolved/external/conflict`, поздняя атрибуция после появления
order evidence и replay-safe применение ровно один раз. Комиссии и net PnL остаются последующими фазами
t-53 и не блокируют закрытие дефекта `trade-before-order`.

Для инцидента из этого proposal ранний срез обязан доказать сценарий: trade с пустым comment приходит до
`CreateOrder` → raw fact сохранён как unresolved → order появляется → resolver атрибутирует trade к
нужным robot/position ровно один раз.

### Почему выбран split

Плюсы:

- hotfix state machine не задерживается миграциями, новым store/resolver и account-scoping t-63;
- область t-65 остаётся локальной и проверяемой детерминированными concurrency-тестами;
- live-риск ниже: исправление не меняет одновременно status transitions и источник trade facts/PnL;
- t-53 получает durable решение общей проблемы, а не инцидентный in-memory retry;
- фазы можно откатывать и принимать независимо: отказ raw resolver не возвращает critical-stop.

Минусы:

- весь наблюдаемый инцидент закрывается двумя поставками: после t-65 trade lens всё ещё может потерять
  раннее событие, хотя позиция уже закроется без падения робота;
- до раннего среза t-53 требуется операторски считать `external trade ignored` для только что
  размещённого order признаком возможной потери данных;
- появляются два набора спецификации, тестов, rollout/rollback и итоговой верификации;
- ранний срез t-53 зависит от account-scoped identity t-63, поэтому устранение потери trade нельзя
  объявить завершённым одновременно с независимым t-65.

### Влияние на scope и зависимости

| Область | t-65 | Ранний срез t-53 |
|---|---|---|
| Основная гарантия | Монотонный status и отсутствие false critical | Ни один broker trade не теряется до attribution |
| Persistence | Row lock существующей position state machine | Новая raw inbox schema/store и attribution audit |
| Runtime | PositionBook/result/order/trade/recovery ordering | Trade intake, resolver, catch-up/replay и DI |
| Наблюдаемость | Логи terminal no-op/настоящего конфликта | Метрики unresolved/external/conflict и возраста inbox |
| Миграции | Нет новых таблиц/сущностей | Да |
| Зависимость от t-63 | Нет функциональной; есть code-level compatibility по store/OrderRef | Да, account-scoped keys/evidence |
| Не входит | Raw trades, комиссии, net PnL, placement unknown | Position status race, комиссии/net PnL раннего среза |

Объединение отвергнуто: оно превратило бы срочный concurrency-hotfix в ledger-проект с миграциями, DI,
monitoring и внешней зависимостью от t-63. Временный in-memory retry также отвергнут: он теряет события
при crash, удерживает/усложняет stream worker и создаёт второй resolver рядом с t-53.

### Совместимость и порядок поставки с t-63 и t-41

Функциональная независимость t-65 от t-63 не означает независимость исходных файлов. T-63 revision
`requirements 3 / AC 3 / constraints 5` меняет те же `position_store.go`, `shared.go`, `book.go`,
`book_recovery.go` и fixtures, вводит обязательный account scope и `OrderRef`. T-41 revision `2/2/2`
меняет `book.go`/`facade.go`, удаляет собственный placement retry и потребляет ранний store-контракт t-63.

Порядок поставки по умолчанию:

1. t-65 реализуется и принимается на текущем baseline как срочный hotfix;
2. t-63 при изменении scoped store API и переходе на `OrderRef` обязана сохранить row-lock/ordering/
   terminal-evidence гарантии и regression tests t-65, сравнивая `IdentityID`, а не подставленные O/E;
3. transport/fork-часть t-41 может идти параллельно, но её пересекающиеся изменения `book.go`/`facade.go`
   должны потребить принятые контракты t-65; account-inventory часть по-прежнему ждёт t-63.

Если t-63 фактически попадёт в integration branch раньше t-65, t-65 не откатывает её API: private
`FOR UPDATE` read получает обязательный account predicate, result/position evidence сравнивается через
scoped `OrderRef`, а тесты используют новые fixtures. В любом порядке запрещены unscoped overload,
возврат к сравнению сырого `OrderID` при доступном `IdentityID` и потеря row lock при rebase.

T-41 меняет transport/retry ownership, но не является владельцем position status arbitration. Тесты t-65
не должны закреплять число `PlaceRetry` или старый transport lifecycle: основной oracle ставится на
`HandleExecutionResult`/`ApplyOrderState`/store transition. Ошибка `ApplyOrderState`, которую текущий
`OrderStreamHandler` только логирует, остаётся отдельным deferred контрактом t-51 и не считается
автоматически закрытой managed transport-работой t-41.

## Детализированное решение

### R1. Включить весь HandleExecutionResult в per-position сериализацию

В `bookSegment.HandleExecutionResult` после поиска/copy `pendingEntry` (без удержания `segMu`) захватывать
`unlock := s.lockPosition(pe.positionID)` и освобождать через `defer` после завершения соответствующего
`applyOpenResult`/`applyCloseResult`, DB-перехода, синхронизации in-memory канона и pending.

Нельзя брать `posMu` при удерживаемом `segMu`: действующий порядок в stream-путях — `posMu → segMu`.
Поиск pending сначала коротко берёт и отпускает `segMu`, затем захватывается `posMu`.

Под mutex разрешены только локальные DB-операции; broker RPC уже завершён в Executor. Это соответствует
существующему контракту `lockPosition`: внешние `GetOrders/GetTrades` под ним не выполняются.

Возможны ровно два штатных линейных порядка:

1. `applyCloseResult` получает mutex первым: `open → closing`, затем order stream получает mutex и
   выполняет `closing → closed`.
2. order stream получает mutex первым: `open → closed`, удаляет held; поздний result читает `closed`,
   снимает pending и завершает no-op.

Для открытия действуют аналогичные порядки: result первым кладёт актуальный `opening`, затем stream
подтверждает `open`; либо stream первым подтверждает `open`, после чего result перечитывает и сохраняет
уже `open`, не регрессируя канон.

`applyOpenResult(success)` обязан разбирать авторитетный статус явно: `opening` — штатное ожидание fill,
`open` — fill уже подтверждён и должен остаться `open`, остальные terminal/несовместимые статусы — не
маскировать. Лог должен выводить фактический status, а не константу `opening` для уже-open позиции.
Конфликт `Success:false` с фактическим broker fill остаётся t-69 (P11).

### R1.1. Включить локальную apply-фазу recovery в тот же mutex

Broker snapshot (`GetOrders/GetTrades`) и backoff читаются без `posMu`. После получения evidence каждая
position-specific apply-ветка захватывает mutex конкретной позиции **ровно один раз**, повторно читает
авторитетную scoped position из БД и только затем выбирает переход. Lock держится на локальных
DB-переходах и мутациях `byPos/bySymbol/pendingPos`, но не на broker RPC и не на всём batch.

Outer dispatcher `reconcileOpenClosing` владеет lock и вызывает opening-helper с документированным
предусловием `posMu held`; `reconcileOpening` не должен повторно брать тот же нерекурсивный mutex.
Альтернатива с отдельными locked/unlocked helper names допустима, но вложенный lock запрещён.

Контракт охватывает не только `open|closing|opening`, но и draft apply-ветки
`tryRestoreFromLocalOrder`/`restoreOpen`/`restorePending`/`restoreRollback`, потому что live worker и
периодический `ReconcileFromOrders` могут пересечься после первоначальной выборки. Снимок `p`, прочитанный
до lock, не является основанием перехода: terminal/current status после повторного чтения имеет приоритет,
а несовместимый stale snapshot даёт no-op либо явную ошибку по state matrix, но не регресс.

### R2. Единый terminal cleanup

Вынести небольшой внутренний helper позднего close-result, который при `closed` **и доказанном совпадении
close-order evidence**:

- снимает соответствующий `pending[symbol]` только если request/position совпадают;
- удаляет terminal position из in-memory held, если она там ещё осталась;
- синхронизирует position-size metric;
- пишет один Info/Debug с `robot_id`, `robot_name`, `run_id`, `request_id`, `position_id`, `order_id`,
  `outcome=already_closed`;
- не создаёт новый `position_event` и не эскалирует.

Нельзя удалять произвольный новый pending только по symbol: cleanup обязан сверить исходный requestID и
positionID, чтобы поздний результат старого request не снял более новый in-flight.

На текущем baseline совпадение означает тот же непустой persisted `close_order_id == res.OrderID`. После
t-63 сравнивается scoped `OrderRef.IdentityID`; равенство сырых строк O/E не заменяет identity. `closed`
или `closing` с отсутствующим/другим evidence не является идемпотентным успехом: pending не снимается,
возвращается диагностируемая ошибка для fail-safe остановки/дальнейшего resolver t-69.

### R3. Защитный post-check после конфликтного MarkClosing

Даже при process-local mutex `MarkClosing` может конкурировать с recovery/другим процессом. Если он
возвращает `ErrPositionInvalidTransition`, `applyCloseResult` повторно читает позицию:

- `closed` с тем же close-order evidence → применяет terminal cleanup и возвращает nil;
- `closing` с тем же close-order evidence → идемпотентный success и точечный cleanup pending;
- `failed`, `draft`, `opening`, nil либо противоречивый order evidence → возвращает критическую ошибку.

Произвольные DB/transport ошибки не маскируются повторным чтением. Проверка выполняется только для
sentinel `ErrPositionInvalidTransition` через `errors.Is`.

### R4. Линеаризовать PositionStore.transition

Внутри `transition` читать строку через приватный вариант `GetPositionByID ... FOR UPDATE`. Row lock
должен удерживаться до UPDATE и вставки `position_events` в той же транзакции.

Требования:

- публичный `GetPositionByID` остаётся обычным read;
- `transition` после ожидания lock проверяет актуальный статус;
- already-to-status остаётся idempotent no-op без второго audit event только при совместимом
  operation-specific evidence; для `MarkClosing`/`ClosePosition` другой close ref даёт conflict/
  `ErrPositionInvalidTransition`, а не status-only success;
- invalid from-status остаётся sentinel-ошибкой;
- `position_events` записывается только при реально применённом переходе.

После t-63 приватный locking-read обязан включать тот же обязательный account/owner predicate, что и
публичный scoped store API, и использовать уже принятую через `WithTx` транзакцию без nested begin/commit.
Операционно идемпотентные `MarkClosing`/`ClosePosition` не должны принимать тот же target status с другим
`OrderRef`: одинаковый status не доказывает одинаковый внешний effect. Проверка same-target evidence
выполняется внутри той же store transaction под row lock; последующий book-level read нужен для выбора
cleanup/logging, но не заменяет атомарную store-проверку.

По инвентаризации production-кода все изменения `finam_positions.status` проходят через
`PositionStore.transition`; прямые status-UPDATE есть только в миграциях. Поэтому `SELECT ... FOR UPDATE`
внутри общего helper является выбранным механизмом корректности. Дублировать его крупным рефакторингом
всех apply-closure под CAS в этой задаче не требуется; `RowsAffected` по-прежнему проверяется на `1`.

Это изменение распространяется на все статусные переходы, потому что общий helper уже обещает
транзакционную state machine. Нельзя исправлять только `MarkClosing` и оставлять тот же lost-update класс
для `ClosePosition`, `RevertClosing`, `MarkOpen` и `MarkFailed`.

### R5. Сохранить single-author semantics

- `applyCloseResult` фиксирует только transient `closing` после принятого и сохранённого order.
- `applyCloseFilled`/reconciliation остаются авторами terminal `closed`.
- Ответ `Place` не закрывает позицию даже при `FilledQuantity > 0`.
- `ClosePosition` сохраняет допустимый путь `open|closing → closed`, необходимый для мгновенного fill.
- Нельзя разрешать общий переход `closed → closing` или делать `MarkClosing` безусловно no-op для любого
  terminal status: это скроет настоящие ошибки чужих вызовов.

### R6. Pending и граница run lifecycle

Основной инцидент устраняется terminal cleanup из R2. Нельзя очищать весь `pending` на
`Facade.Stop`/`SetRunID`: при `placement_unknown`, активной close-заявке или незавершённом persistence
это разрешит дубль. Для t-65 достаточно:

- cleanup доказанного `closed` в applyCloseResult;
- тест, что terminal pending не переживает restart;
- post-check не должен оставлять pending после доказанного terminal исхода.

Общий startup-prune pending в t-65 не добавляется: он потребует полноценного persistent attempt evidence
и может разрешить повторную заявку в неоднозначном окне. Уже зависший pending старой версии очищается
полным process restart при выкладке hotfix; будущий наблюдаемый путь закрывает R2/R3.

Persistent unknown-attempt gate остаётся t-69.

### R7. Lossless trade-before-order — контракт отдельного раннего среза t-53

T-65 не добавляет in-memory retry/sleep. Полное решение, обязательное для окончательного закрытия всего
инцидента, реализуется ранним срезом t-53:

1. каждый broker trade сначала durable/idempotent сохраняется на account level;
2. отсутствие локального order/comment даёт `unresolved`, а не `external ignored`;
3. появление `finam_orders`, order catch-up или повторный resolver выполняют позднюю атрибуцию;
4. применение в существующий `finam_trades`/trade lens идемпотентно по trade ID;
5. crash между raw insert, attribution и apply безопасен для replay;
6. ключи учитывают account-scoping t-63.

До t-53 операторская проверка должна считать сообщение `external trade ignored` с order ID только что
размещенной заявки признаком возможной потери данных, а не доказанной внешней сделки. T-65 добавляет в
документацию/финальную верификацию этот residual risk, но не объявляет trade lens полностью исправленной.

Принятая граница: выпустить R1–R6 срочно и независимо; не задерживать устранение false critical до
миграций t-53/t-63. После этого приоритизировать ранний raw-inbox/late-attribution срез t-53.

### R8. Ошибки order stream

Во время аудита обнаружено, что `OrderStreamHandler.SendOrderState` только логирует ошибку
`ApplyOrderState`, хотя комментарии обещают эскалацию ядром/фасадом. В наблюдаемом инциденте stream
transition успешен, поэтому это не корень. T-65 не должен попутно проектировать новый process/per-robot
fatal contract, но должен зарегистрировать находку для t-51 либо отдельной bugfix-задачи. Ошибку нельзя
считать покрытой текущим critical-путём фасада.

## Тестовая стратегия

### Unit: точное окно TOCTOU

Добавить управляемый barrier в fake `positionStore`:

1. `HandleExecutionResult` захватывает per-position mutex и close-ветка читает `open`;
2. тест пытается запустить `ApplyOrderState(FILLED)` параллельно;
3. stream обязан ждать mutex;
4. result выполняет `open → closing`, отпускает mutex;
5. stream выполняет `closing → closed`;
6. итог `closed`, pending отсутствует, критической ошибки нет.

Обратный порядок: stream полностью закрывает под mutex, затем result получает mutex и выполняет terminal
no-op. Повторить сценарий много раз под `-race`.

Отдельный open-case: stream пытается выполнить `opening→open` одновременно с успешным
`applyOpenResult`; итог БД и канона всегда `open`.

Отдельный recovery-case: snapshot получен до live event; barrier ставится перед локальной apply-фазой,
live result/stream пересекается с recovery. Проверка доказывает один lock на позицию без self-deadlock,
повторное чтение актуального status и отсутствие terminal regression для open/closing/opening и draft.

### Unit: defensive cross-process simulation

Fake `MarkClosing` после предварительного read возвращает wrapped `ErrPositionInvalidTransition`, а
повторный read показывает `closed`. Ожидание: nil, terminal cleanup, pending снят. Если повторный read
показывает `failed/opening`, отсутствующий close ref либо ref другой заявки — ошибка сохраняется, pending
не снимается. Аналогично `closing` принимается только при совпадающем evidence.

### Store integration

Только через `internal/testdb.URL(t)` и БД `*_test`:

- конкурентные `MarkClosing` и `ClosePosition` на одной open-позиции: если close линеаризован первым,
  поздний прямой `MarkClosing` получает ожидаемый `ErrPositionInvalidTransition`; book-level post-check
  превращает именно terminal конфликт в no-op;
- допустимые итоги audit: `open→closed` либо `open→closing→closed`;
- итог всегда `closed`, никогда `closing` после terminal close;
- нет `closed→closing`, нет потерянного/лишнего `position_event`;
- повтор перехода с тем же evidence идемпотентен; тот же target status с другим close evidence даёт
  различимый conflict без второго audit event;
- параллельные переходы разных position не блокируют друг друга.

### Restart/pending

После terminal close и позднего result создать новый facade/run на том же переживающем сегменте.
Следующий допустимый open не должен получить `in_flight` от старого request.

### Регрессии

- существующие t-27/t-32/t-34/t-43 close/recovery tests;
- `go test -race ./internal/trading_robot/position/... ./internal/events/...`;
- `go test ./internal/store/... -run 'Position.*Transition|ConcurrentClose'` только с безопасным test DB;
- сборка `internal/trading_robot/...`, `internal/store/...`, `internal/di/...`, `cmd/trading_robot/...`;
- никаких запусков live `cmd/trading_robot`.

### Отдельная воспроизводимость P6

В `proposal_analyze.md` зафиксировать воспроизводимость: TradeEvent с пустым comment приходит до
`CreateOrder`, текущий код классифицирует его external и не вставляет `finam_trades`. Постоянный тест,
утверждающий потерю как корректное поведение, в t-65 не добавляется. Ранний срез t-53 обязан добавить
положительный тест `raw persisted → late attributed exactly once`.

## Наблюдаемость после исправления

- Штатный late result: `close result already terminal; closing skipped`, уровень Info/Debug.
- Настоящий invalid transition после post-check: Error/critical с `current_status` и evidence.
- Не добавлять `position_id`, `order_id`, `request_id` в Prometheus labels.
- Сохранить per-call поля логов; process-wide `PositionBook` не должен получать derived logger конкретного
  робота.
- Отдельно считать/наблюдать false critical regression в тестах, а не вводить бессмысленный counter на
  каждый штатный быстрый fill.

## Изменяемая область

Основной t-65:

- `internal/trading_robot/position/book.go` — per-position lock для execution results, terminal/post-check cleanup;
- `internal/trading_robot/position/book_recovery.go` — per-position lock только на локальной apply-фазе;
- `internal/trading_robot/position/shared.go` — при необходимости уточнение store-контракта;
- `internal/store/position_store.go` — row lock общего transition;
- `internal/trading_robot/position/book_closing_test.go` — детерминированные interleaving tests;
- `internal/trading_robot/position/helpers_test.go` — barriers/hooks фейка;
- `internal/trading_robot/position/order_apply_test.go`/`facade_test.go` — restart/pending regression;
- `internal/trading_robot/position/book_recovery_*_test.go` — recovery/result/stream ordering без nested lock;
- `internal/store/*position*test.go` — конкурентная DB-интеграция;
- `docs/` — фактическая state machine и ordering contract, если документация содержит старый гарант t-43.

Отдельный ранний срез t-53, не реализуемый скрыто в t-65:

- migration/raw trade inbox;
- store/resolver поздней атрибуции;
- обновление trade handler/DI/метрик quarantine.

Не менять в t-65:

- strategy/engine;
- `Executor.Place`/`PlaceRetry` и политику close retry;
- order scheduler t-54;
- placement attempt state t-69;
- risk/account/net reconciliation t-36/t-73/t-51;
- конфигурационный рефакторинг t-64.

## Критерий готовности proposal к requirements

- Исходный log interleaving объяснён без предположения о смешивании роботов.
- Исправление закрывает оба порядка stream/result и межпроцессный lost-update класс.
- Исправление закрывает симметричный stale-memory порядок open-result/open-fill.
- Recovery apply участвует в том же per-position ordering без broker RPC под mutex.
- Terminal pending не переживает restart.
- Terminal no-op требует совпадения close-order evidence; чужой/отсутствующий ref не маскируется.
- Тест ставит барьер внутри TOCTOU-окна.
- Потеря trade не скрыта и не названа исправленной; владелец t-53 и зависимость t-63 явно указаны.
- Отдельно зарегистрирован пробел эскалации ошибок order stream.
- Зафиксирован порядок интеграции с t-63/t-41 и запрет потерять гарантии t-65 при rebase.

## Решение владельца

Выбран split: t-65 остаётся bounded safety hotfix, raw inbox/late attribution выполняются отдельным
ранним срезом t-53. Requirements и plan t-65 не должны включать артефакты t-53; требования t-53 не
должны повторно проектировать position status ordering из t-65.
