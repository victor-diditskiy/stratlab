# Детальный анализ proposal.md против исходного кода (t-65)

Статус: SELF-REVIEW COMPLETE / SCOPE SPLIT APPROVED.

## Цель анализа

Проверить, что proposal объясняет весь наблюдаемый порядок событий, опирается на фактические владельцы
состояния и не повторяет уже запланированные t-50/t-53/t-54/t-58 решения.

## Матрица сверки

| Утверждение proposal | Кодовое подтверждение | Результат |
|---|---|---|
| Гард close неатомарен | `book.go`: отдельные `GetPositionByID` и `MarkClosing` | Подтверждено |
| Stream сериализован, result — нет | `order_apply.go`/`trade_apply.go` используют `lockPosition`; `HandleExecutionResult` — нет | Подтверждено; scope расширен на весь result |
| Возможен stale open-result | `applyOpenResult` читает snapshot и позже перезаписывает `byPos` без `posMu` | Новая находка; добавлена в proposal |
| Failure-result может конфликтовать с реальным fill | `MarkFailed` допускает `open`; close retry повторяет после ошибки RPC | Подтверждено; семантический владелец t-58, mutex недостаточен |
| Recovery вне ordering | `book_recovery.go` вызывает status methods/канон без `posMu` | Новая находка; добавлена локальная apply-сериализация |
| Store transition допускает lost update | `GetPositionByID` без `FOR UPDATE`; status UPDATE только по `id` | Подтверждено |
| Все runtime status writes идут через transition | `MarkOpen/Opening/Failed/Closing/Revert/Close`; прямые прочие UPDATE только в migrations | Подтверждено; выбран row lock без массового CAS-refactor |
| T-43 test не попадает внутрь окна | `TestClose_StreamClosedBeforeApply...`: `ClosePosition` полностью до `HandleExecutionResult` | Подтверждено |
| Guard маскирует любые non-open | `cur == nil || cur.Status != open` → clean no-op/log already closed | Новая находка; разрешены только closed/согласованный closing |
| Pending переживает restart | Segment переиспользуется; Stop/LoadHeld не очищают `pending`; error-path не удаляет | Подтверждено |
| Trade теряется до order persist | `ApplyTrade`: lookup → comment → external nil; Executor логирует success только после CreateOrder | Подтверждено |
| Robot restart не догоняет trade | `ReconcileFromTrades` process `sync.Once`, вызывается в BuildRobotProcess | Подтверждено |
| `close_filled=0` не равен «trade потерян» | fillBreakdown читает `finam_orders`, не `finam_trades` | Исправлено в proposal |
| Fill update до order может стать no-op | `UpdateOrderFilledQuantity` не проверяет `RowsAffected` | Новая смежная находка; владелец t-50/t-58 |
| Ошибка order apply только логируется | `OrderStreamHandler.SendOrderState` не имеет fatal callback | Новая смежная находка; не корень инцидента |
| Terminal cleanup должен обновить новую position-size metric | текущий dirty `removeFromHeld` вызывает `syncPositionSizeMetric` | Учтено: использовать helper, не прямое удаление map |

## Повторная реконструкция лога

Порядок трёх роботов исключает общую стратегическую ошибку:

- `9676...` успел записать `closing` до terminal event и закрылся нормально;
- `af3a...` также прошёл `closing → closed`;
- только `f628...` получил быстрый fill до завершения result apply.

Для `f628...` order stream был атрибутирован ещё до локального `finam_orders`, что доказывает наличие
comment/evidence в order event. Trade event того же order пришёл с пустым comment, поэтому две ленты дали
разный объём evidence. Это не cross-robot attribution.

Timestamp error (`.385`) и Warn (`.387`) нельзя считать строгим порядком вывода между goroutines, но
stack trace и DB-status однозначны: к моменту внутреннего чтения `MarkClosing` позиция была `closed`.
Единственный нормальный автор такого перехода в этом окне — `applyCloseFilled`, который вызывает
`ClosePosition` до Warn о volume mismatch.

## Исправления proposal после self-review

1. Mutex перенесён с одной close-функции на весь `HandleExecutionResult`.
2. Добавлена симметричная race успешного открытия.
3. Recovery apply включён в ordering, broker RPC оставлен вне mutex.
4. Coarse `status != open` заменён явной матрицей closed/closing/error.
5. Убрана неверная причинность `ignored trade → close_filled=0`.
6. Убран постоянный тест, который закреплял бы потерю trade как норму.
7. Убран широкий startup-prune pending без persistent attempt evidence.
8. Явно отделён `placement_unknown`: mutex задаёт порядок, но не доказывает отсутствие broker effect.

## Решение по границе задач

Владелец выбрал split. T-65 содержит только bounded hotfix R1–R6; durable raw inbox и late attribution
выполняются ранним самостоятельно принимаемым срезом t-53. Комиссии и net PnL не блокируют этот ранний
срез t-53.

Проверка границы против кода:

- t-65 меняет существующих авторов position status и не требует новой persistence-модели trade facts;
- t-53 меняет путь до attribution (`ApplyTrade`/store/resolver/replay), но не должен становиться вторым
  автором `closed` или исправлять ordering книги позиций;
- зависимость t-53 от account-scoping t-63 остаётся явной; t-65 не имеет функциональной prerequisite
  зависимости от готовности t-63, но имеет code-level compatibility по scoped store API/`OrderRef` и
  общей change surface. Нормативное уточнение и порядок поставки зафиксированы в proposal/review;
- временный in-memory retry не нужен ни в одной задаче.

Открытых решений владельца для перехода t-65 к requirements не осталось.

## Дополнение после внешнего code review

Review `proposal_review.md` нашёл и закрыл три пробела self-review:

1. terminal no-op теперь требует совпадения persisted close-order evidence, а не только статуса;
2. recovery apply берет `posMu` ровно один раз, перечитывает state и охватывает draft branches;
3. функциональная независимость t-65 отделена от обязательной интеграционной совместимости t-63/t-41.

Deferred log-and-drop ошибка `OrderStreamHandler` зарегистрирована отдельным R6 в backlog t-51 и не
считается исправленной t-41 или t-65.
