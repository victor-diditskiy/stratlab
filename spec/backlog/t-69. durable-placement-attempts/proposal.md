# Proposal: Durable placement attempts и безопасный retry (t-69)

Статус: BACKLOG / P0 — безопасность реальных заявок.
Основание: основной этап прежней объединённой постановки t-58 выделен в отдельную задачу.

## Проблема и цель

Ошибка, timeout, EOF, отмена контекста или потеря ответа после возможной отправки `PlaceOrder` не доказывают,
что брокер не принял заявку. Без постоянной identity попытки и доказательного outcome restart, повторная
доставка intent или close retry могут создать дублирующие open/close заявки. Неразрешённая заявка может
перевести позицию через ноль либо привести к преждевременному освобождению risk reservation.

T-69 вводит durable lifecycle placement attempt для open и close: typed outcome
`accepted|rejected|placement_unknown`, single-shot mutating RPC, account-scoped identity, persisted evidence,
targeted bounded reconciliation и action-gate. Unknown остаётся заблокированным до доказательства; timeout,
TTL, пустой snapshot и одиночный `not found` сами по себе не разрешают resend.

## Scope

- До RPC сохранять account, robot, position, symbol, side, logical intent, attempt identity, exact quantity
  и состояние `prepared`; durable переход в `dispatching` предшествует единственному mutating RPC.
- Владелец durable schema/store, lifecycle, audit evidence, outcome classifier, resolver, recovery,
  concurrency claim/action-gate и операционной диагностики — t-69.
- После доказанного reject допускается новая attempt под тем же logical intent с новой identity.
- Перед mutating RPC нужна positive-quantity validation; подтверждённый deterministic reject за невалидное
  количество не должен без изменения запроса порождать новый RPC. Нормативную формулировку и oracle для этого
  унаследованного VER-005 требуется согласовать в requirements/AC.
- Если контракт Finam не позволяет доказать отсутствие заявки, сохранять unknown и запрещать автоматический
  повтор; не обещать exactly-once.
- Broker order facts проходят через account-scoped `OrderRef` t-63; транспорт/auth recovery и запрет
  generic mutating retry принадлежат t-41; position ordering и terminal cleanup принадлежат t-65.
- T-69 потребляет точный decimal-контракт filled quantities из t-58 и единицы количества из t-62.
  Producer path дробного fill — область t-58 и не дублируется в t-69.
- T-59 владеет schema/store и бухгалтерией risk reservations; t-36 — sizing и атомарным admission.
  Broker RPC не выполняется внутри reservation-транзакции.

## Приёмка

- Невалидный или неопределённый результат после возможной отправки не классифицируется как reject и не
  запускает второй mutating RPC.
- Durable attempt до и после crash восстанавливается консервативно; `dispatching`/unknown не возвращается
  в `prepared` из-за timeout, TTL, reconnect или takeover.
- Адресная сверка связывает broker evidence с account и конкретной attempt; пустой результат не является
  доказательством отсутствия.
- Конфликтующие действия одной позиции заблокированы до доказанного outcome; независимые позиции сохраняют
  изоляцию.
- Exact decimal quantity, поставленный t-58, сохраняется в attempt и используется без усечения.
- Оператор может диагностировать и разрешать unknown только по зафиксированному evidence; автоматический
  resend без достаточной гарантии API запрещён.

## Зависимости и статус спецификации

- T-63 account scope и typed `OrderRef`; t-41 single-shot transport/recovery boundary; t-65 position ordering.
- T-58 exact decimal fill и t-62 quantity units — входные контракты.
- T-73/t-51 могут потреблять evidence, но broker-net не доказывает outcome конкретной attempt.
- T-59 использует outcome/evidence для release; t-48 использует safe retry для обязательного close.
- Подробные `requirements.md`, `acceptance_criteria.md`, `constraints.md`, `proposal_review.md` и
  `verification.md` перенесены из объединённой постановки t-58. Их граница и ссылки ещё требуют ревизии;
  verification имеет статус BLOCKED и не является разрешением к планированию или реализации t-69.
- Исходный combined proposal сохранён в [proposal_combined_history.md](proposal_combined_history.md) для
  traceability; нормативный результат разделения задают этот proposal и backlog.
- VER-005 разделён по владельцам: decimal parsing/monotonic producer fill — t-58; positive quantity gate и
  запрет повторять неизменённый deterministic invalid request — t-69. Остальные открытые VER findings
  сохраняются до пересмотра исходных контрактов и зависимостей.
