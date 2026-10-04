# Proposal: Протекции сверки и изоляция ошибок (t-51)

Статус: BACKLOG / PROPOSAL.

## Что нужно сделать

Добавить общий набор защитных механизмов для существующей order/fill-реконсиляции и планируемой
net-position-реконсиляции t-50: причинный barrier для недавних внешних эффектов, доказательное разрешение
зависших состояний, изоляцию ошибок по символам и корректную классификацию retry.

Протекции не должны превращать задержку, timeout или одиночный `not found` в доказательство отсутствия
заявки. Неопределённый исход размещения принадлежит протоколу t-58; t-51 переиспользует его результат.

## Актуальное состояние кода

- Order/fill-контур уже существует: `OrderStream → ApplyOrderState → PositionBook`, per-symbol
  `reconciled` gate и catch-up через `GetOrders`.
- t-34 добавила trade stream, `finam_trades`, recovery и идемпотентное применение исполнений.
- t-35 добавила `AccountState.Positions`; ядро account-level net-сверки ещё отсутствует и вынесено в t-50.
- `Executor.seen` и pending-гейты process-local и не являются доказательством после рестарта.
- Bulk `GetOrders` и возраст состояния сами по себе не доказывают, что заявка не была принята брокером.

## Требования

### R1. Causal/grace barrier

- Для каждой попытки размещения и каждого `(account, symbol)` хранить время/версию последнего известного
  side effect и минимальный watermark, после которого входные данные могут сравниваться.
- В grace-окне результат сверки остаётся `checking/unknown`, а не `reconciled` или `mismatch`.
- Истечение окна разрешает повторную проверку, но не доказывает отсутствие заявки или исполнения.
- Live event, catch-up и periodic reconciliation могут приходить в любом порядке без регрессии состояния.

### R2. Targeted query

- Перед rollback по отсутствию записи в bulk-ответе выполнять адресный запрос по известному broker order ID,
  client-order ID либо доказанно однозначной корреляции.
- Проверять активные и терминальные заявки и исполнения; одиночный `not found` не является достаточным
  основанием для rollback.
- Для `placement_unknown` владельцем классификации `accepted/rejected/unknown` и права на retry остаётся
  t-58. T-51 не создаёт параллельный resolver.

### R3. Разрешение зависших состояний

- Checker различает как минимум `opening`, `closing` и `placement_unknown`; один возраст pending не
  объединяет эти случаи.
- `opening/closing` разрешаются только по каноническим order/trade facts. Partial fill сохраняется, а
  дальнейшее действие рассчитывается по подтверждённому остатку.
- При недостатке доказательств состояние остаётся fail-closed для конфликтующего действия и получает
  операторскую диагностику; принудительный rollback по TTL запрещён.
- Бухгалтерия provisional/confirmed capacity при partial fill остаётся в t-59.

### R4. Изоляция и bounded execution

- Ошибка, panic или timeout одного `(account, symbol)` не прерывает проход по остальным символам.
- Каждый запрос имеет context/deadline; общий проход не порождает неограниченное число goroutine.
- Результат по символу публикуется атомарно и не перезаписывается более старой проверкой.
- Ошибка символа переводит только его gate в `unknown/stale`; account-wide деградация применяется лишь
  при отказе общего источника account-state.

### R5. Классификация ошибок БД

- Retry разрешён только для явно временных ошибок: serialization failure, deadlock, потеря соединения в
  безопасной транзакционной границе.
- Domain conflict, invariant violation, malformed broker fact и constraint violation не маскируются
  безусловным retry.
- Исчерпание retry сохраняет исходную причину и переводит затронутый gate в диагностируемое fail-closed
  состояние.

### R6. Ошибка применения order stream не остаётся log-and-drop

- `OrderStreamHandler.SendOrderState` либо его managed subscriber boundary ОБЯЗАН передавать ошибку
  `ApplyOrderState` владельцу fail-closed/escalation effect; одного Error-лога недостаточно.
- Ошибка атрибутируется account/robot/position по уже проверенному event evidence и не останавливает
  независимых роботов или accounts без account-wide source failure.
- До доказанного recovery затронутый reconciled/trading gate остаётся закрыт; повторная delivery/catch-up
  должна быть идемпотентной и не создавать второй status author.
- T-41 владеет managed transport lifecycle и может предоставить outcome/callback hook, но transport
  reconnect сам по себе не считается применением business fact и не закрывает это требование.

## Проверки и критерий приёмки

- Недавняя заявка ещё не видна в bulk API: ложного rollback/mismatch нет.
- После grace первый ответ пуст, позднее заявка появляется: повторное размещение не выполняется.
- Адресный запрос находит терминальную или исполненную заявку, отсутствующую в active list.
- Зависшие `opening`, `closing` и `placement_unknown` проходят разными ветками resolver.
- Partial fill с последующей отменой сохраняет исполненную часть и разрешает только остаток.
- Ошибка/timeout одного символа не препятствует сверке остальных.
- Старый медленный результат не регрессирует более новую успешную сверку.
- Serialization failure повторяется ограниченно; domain invariant не ретраится как transient.
- После рестарта unresolved attempt остаётся заблокированной до доказательного результата t-58.
- Fake `ApplyOrderState` возвращает ошибку: наблюдается scoped fail-closed/escalation effect, worker не
  продолжает молча только после Error-лога; успешный replay снимает только принадлежащий ему reason.

## Зависимости и границы

- t-50 владеет ядром account-level net-position reconciliation и `TradingGate`.
- t-58 владеет постоянной идентичностью попытки и `placement_unknown`.
- t-59 владеет partial-fill reservation accounting.
- t-34/t-35 предоставляют trade/order и account-state facts; существующие потоки не переписываются.
- t-41 предоставляет managed transport/outcome hook, но не присваивает business apply ownership.
- t-65 исправляет status arbitration result/stream и не поглощает доставку ошибки handler-а владельцу.
- t-52 строит derived lifecycle и не является resolver заявок.
- Не входят автоматические корректирующие сделки, новый transport retry и универсальный event store.

## Сложность

Средняя–высокая: протекции используют существующие контуры, но требуют доказательной семантики, версий и
корректного взаимодействия live/catch-up/recovery.
