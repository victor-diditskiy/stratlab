# Ревью постановки t-68

Статус: УТОЧНЕНА; требуется решение D1 перед фиксацией acceptance criteria.
Цикл: первичный, 2026-10-05.
Объект: `proposal.md` и затронутый код `PositionBook` / `PositionStore` в текущем worktree.

## Итог

Первоначальная формулировка описывала eviction после DB snapshot, но не закрывала главный путь инцидента:
close читается из памяти и уходит в broker RPC до следующей фоновой сверки. Также held-only query не
сообщает причину отсутствия ID, а успешно пустая выборка приводит к раннему возврату без очистки книги.
Proposal уточнён: прямой terminal status update из БД является поддерживаемым входом; close проверяется
перед выдачей исполнителю; ошибки/неопределённость закрывают путь; `failed` не считается доказательством
отмены связанной broker order.

Ключевой вопрос остаётся открытым: произвольный SQL update нельзя атомарно упорядочить с уже начатым
broker RPC. До решения D1 постановка не готова к фиксации полной гарантии «после failed close невозможен».

## Рабочая карта поведения

| Гарантия | Реальный путь | Доказательство / пробел |
|---|---|---|
| Загрузить актуальные позиции в работающий сегмент | `Runner.converge` → `ReconcileSymbol` → `RestorePositions` | `book_recovery.go:116-157`: читается `GetHeldPositionsByRobot`; при пустом `target` выполняется возврат. Нет сверки cached IDs с terminal rows. |
| Удалить terminal position из памяти | `restore*` / `removeFromHeld` | `book_recovery.go:796-809`: удаление уже реализовано для известных recovery-переходов, но не вызывается для ID, пропавшего из held selection после внешнего DB update. |
| Проверить право на close | `onCloseSignal` → facade/Executor.Place | `book.go:658-690`: выбирается `openOfLocked` из `bySymbol`; persisted status здесь не читается. `book.go:726-729` подтверждает передачу запроса на размещение до статуса `closing`. |
| Обновить статус после принятого close | `applyCloseResult` | DB-read происходит после RPC placement; он не может отменить уже отправленный ордер. |
| Не дать stale stream вернуть terminal ID в held | `ApplyOrderState` → `applyOrderState` | `order_apply.go:284-285` сначала читает позицию для attribution, но `:333-341` предпочитает cached `byPos` и лишь при cache miss читает БД. Нужен явный terminal arbitration для уже закэшированного ID. |
| Account isolation | `GetPositionByID` / held query | `position_store.go:269-283,302-326`: запросы scoped account/robot; T-63 contract есть в основном checkout. Миграция основной БД, по сообщению пользователя, не развернута и остаётся deployment gate. |

## Замечания

### T68-F01 — фоновой eviction недостаточно для close safety

- **Тип:** пробел спецификации; существующий дефект кода.
- **Приоритет / уверенность:** P1, высокая. Возможна реальная заявка по позиции с terminal status.
- **Контрпример:** книга хранит `byPos[id].Status=open`; оператор фиксирует `failed`; до следующего
  `converge` поступает close signal. `onCloseSignal` находит `open` в памяти и возвращает request;
  следующий status read в close-result path выполняется уже после `Place`.
- **Риск без решения:** повторение инцидента даже при правильном следующем reconcile tick.
- **Простое достаточное решение:** fresh `GetPositionByID` перед передачей close request; `failed/closed`
  → reject без Place, DB error/missing/unknown → fail-closed. Ограничение: остаётся гонка, если SQL update
  commit происходит после проверки и пока RPC выполняется.
- **Полное решение:** сериализовать разрешение close intent и операторский terminal transition через
  координируемый persisted protocol/outbox; владелец broker attempt/retry — t-69, t-68 не дублирует его.
- **Владелец:** t-68 для DB guard; t-69 для уже начатого placement outcome.
- **Проверяемый сценарий:** commit `failed` предшествует close admission — broker placer не вызван; DB read
  error — placer не вызван; close RPC уже in-flight — исход следует выбранному D1.
- **Статус:** отражено в `proposal.md`; D1 требует решения пользователя.

### T68-F02 — held-only result и успешный пустой snapshot неоднозначны для кэша

- **Тип:** пробел спецификации; существующий дефект кода.
- **Приоритет / уверенность:** P1, высокая.
- **Доказательство:** `GetHeldPositionsByRobot` выбирает только `open/closing/opening`
  (`position_store.go:302-326`). Поэтому `failed` и `closed` исключены из результата. Если после изменения
  `target` пуст, `RestorePositions` возвращается в `book_recovery.go:152-157`; старые `byPos/bySymbol`
  остаются нетронутыми.
- **Контрпример:** все persisted rows по символу стали terminal, запрос успешно вернул пустой список;
  код трактует его только как «сверять нечего», хотя в кэше остались прежние ID.
- **Риск без решения:** ложная «успешная» пустая сверка оставляет устаревшую открытую позицию.
- **Простое решение:** сравнить локальные IDs с полным account/robot/symbol status snapshot либо адресно
  запросить статус каждого отсутствующего ID; только подтверждённые `failed/closed` удалять.
- **Полное решение:** атомарный snapshot с версией/границей чтения и all-or-error semantics; неизвестный
  статус, missing row и partial/error отдельно представить как unresolved, без eviction.
- **Владелец:** t-68; account scoping использует готовый контракт t-63, основную БД не изменять в рамках задачи.
- **Проверяемый сценарий:** пустой успешный snapshot + cached ID resolving to `failed` удаляет ID; SQL error,
  context cancellation, missing row или unknown status не объявляются terminal и не открывают close gate.
- **Статус:** уточнено в `proposal.md`.

### T68-F03 — `failed` не означает, что связанная заявка брокера отменена

- **Тип:** риск изменения / существующий независимый риск.
- **Приоритет / уверенность:** P1, средняя: зависит от фактического broker order state; логи этого
  расследования показывали active open-order предупреждения, но DB status сам по себе не доказывает,
  что заявка оставалась активной после ручного изменения.
- **Контрпример:** позиция становится `failed`, книга удаляет её и разрешает новый open, но прежняя
  opening order ещё `NEW`; её позднее исполнение создаёт экспозицию без нормального held owner.
- **Риск без решения:** eviction превращает stale close risk в untracked exposure / duplicate open risk.
- **Простое решение:** `failed` запрещает close по ID; если связанная opening order unresolved/active,
  оставить symbol-level conflict guard и alert до terminal broker evidence. Не auto-cancel.
- **Полное решение:** согласовать с t-51/t-69 доказательное разрешение активной заявки и состояние
  operator recovery; не менять broker state автоматически.
- **Владелец:** t-68 за conflict guard после terminal DB status; order outcome остаётся t-69/t-51 по их контрактам.
- **Проверяемый сценарий:** `failed` + active/unknown opening order блокирует close и новый open; terminal
  broker evidence снимает только соответствующую блокировку.
- **Статус:** безопасная политика предложена в `proposal.md`; нужна проверка владельцами смежных задач.

### T68-F04 — stream reducer может опираться на stale cached object

- **Тип:** пробел постановки; существующий дефект кода при поддержке внешних status updates.
- **Приоритет / уверенность:** P1, высокая для порядка событий, средняя для фактической регрессии статуса.
- **Доказательство:** `resolveAttribution` читает persisted position, однако `applyOrderState` при наличии
  `byPos[id]` предпочитает cached object (`order_apply.go:333-341`). Внешний `failed` не инвалидирует этот
  объект до reconcile; live event может обработать прежний `open` snapshot. Действующие comments описывают
  stream как единственного владельца подтверждающих переходов.
- **Риск без решения:** решение о terminal status зависит от того, какой reducer первым увидит событие;
  обновление только периодического reconciliation может быть поздним.
- **Простое решение:** все apply пути сверяют DB terminal state перед применением либо используют terminal
  tombstone/version после refresh; order/trade facts не должны rehydrate terminal position.
- **Полное решение:** единый версионированный reducer для persisted status, order/trade facts и snapshot;
  snapshot старого поколения не затирает новые evidence.
- **Владелец:** t-68 синхронизирует внешнее persisted изменение; t-65 владеет ordering broker events.
- **Проверяемый сценарий:** cached open → DB failed → active/late order event не возвращает ID в held и
  не пропускает close; event error не снимает gate.
- **Статус:** включить в требования t-68 и контрактно согласовать с t-65.

## Решение, ожидающее пользователя

| ID | Решение | Риск без закрытия | Простое решение | Полное решение | Рекомендация и компромисс |
|---|---|---|---|---|---|
| D1 | Ручной terminal update коммитится после последней DB-проверки close, пока broker RPC ещё не завершён: считать close in-flight или запрещать такую ручную запись? | Невозможно честно обещать атомарное «DB failed ⇒ broker close никогда не случится» при прямом SQL и несериализованном RPC. | Считать уже переданный RPC in-flight; после исхода сверить брокера, не ретраить терминальный исход и поднять конфликт, если persisted status terminal. | Операторский status action с durable coordination/outbox и запретом конфликтующего transition, интегрированный с placement-attempt protocol t-69. | Рекомендуется простое решение для текущего объёма t-68; оно допускает уже in-flight RPC. Полное требует отдельного operator workflow и увеличивает scope. |

## Выполненные уточнения и границы

- Подтверждённая операция оператора — прямое terminal изменение persisted status; proposal больше не оставляет
  вопрос «поддерживать ли такие изменения» открытым.
- Прямые SQL updates не создают автоматически `position_events`; `updated_at` нельзя использовать как точное
  время/версию ручного решения без подтверждённого контракта.
- T-63 task files/schema не изменялись. T-68 потребляет account-scoped API; deployment миграции основной
  БД остаётся внешним rollout gate.
- Проверялись статический код и документы текущего worktree; основная БД не читалась, код и тесты не менялись,
  тесты не запускались.
