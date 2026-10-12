# Proposal: Протекции сверки и изоляция ошибок (t-51)

Статус: BACKLOG / PROPOSAL.

## Что нужно сделать

Добавить общий набор защитных механизмов для существующей order/fill-реконсиляции и планируемой
net-position-реконсиляции t-73: причинный barrier для недавних внешних эффектов, доказательное разрешение
зависших состояний, изоляцию ошибок по символам и корректную классификацию retry.

Протекции не должны превращать задержку, timeout или одиночный `not found` в доказательство отсутствия
заявки. Неопределённый исход размещения принадлежит протоколу t-69; t-51 переиспользует его результат.

## Актуальное состояние кода

- Order/fill-контур уже существует: `OrderStream → ApplyOrderState → PositionBook`, per-symbol
  `reconciled` gate и catch-up через `GetOrders`.
- t-34 добавила trade stream, `finam_trades`, recovery и идемпотентное применение исполнений.
- t-35 добавила `AccountState.Positions`; ядро account-level net-сверки вынесено в t-73; typed account read/freshness остаётся t-50.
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
  t-69. T-51 не создаёт параллельный resolver.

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
- После рестарта unresolved attempt остаётся заблокированной до доказательного результата t-69.
- Fake `ApplyOrderState` возвращает ошибку: наблюдается scoped fail-closed/escalation effect, worker не
  продолжает молча только после Error-лога; успешный replay снимает только принадлежащий ему reason.

## Зависимости и границы

- t-73 владеет ядром account-level net-position reconciliation и `TradingGate`; t-50 предоставляет typed snapshot/freshness.
- t-69 владеет постоянной идентичностью попытки и `placement_unknown`.
- t-59 владеет partial-fill reservation accounting.
- t-34/t-35 предоставляют trade/order и account-state facts; существующие потоки не переписываются.
- t-41 предоставляет managed transport/outcome hook, но не присваивает business apply ownership.
- t-65 исправляет status arbitration result/stream и не поглощает доставку ошибки handler-а владельцу.
- t-52 строит derived lifecycle и не является resolver заявок.
- Не входят автоматические корректирующие сделки, новый transport retry и универсальный event store.

## Сложность

Средняя–высокая: протекции используют существующие контуры, но требуют доказательной семантики, версий и
корректного взаимодействия live/catch-up/recovery.

## Уточнение R2/R3: локальная заявка отсутствует в Finam (перенесено из T-41)

2026-10-12: перенос принят пользователем. Приоритет сохраняется BACKLOG / P1, порядок не меняется.
Источник: review T-41 r15, main HEAD 019c5d4: `ReconcileFromOrdersForCatchUp` →
`markAllReconciled` → `checkCompleteness` проверяет legacy identity через `CheckLegacyPosition`.
Эта проверка сама не доказывает исход отсутствующей локальной незавершённой заявки. Это риск
domain reconciliation; исправление принадлежит T-51, не transport T-41 и не raw intake T-53.

### Конкретное решение

- Перед снятием `reconciled` получить релевантные account/symbol-scoped локальные незавершённые
  заявки и сопоставить их с каноническими order/trade evidence, включая сохранённые ранее факты.
- Исчезновение resolved/terminal заявки из текущего GetOrders нормально: история Finam сокращается
  в неопределённый момент. Не удалять локальную историю и не требовать календарной полноты API.
- Если незавершённая заявка отсутствует в bulk-ответе, использовать адресный GetOrder по известному
  broker ID в пределах бюджета вызывающего прохода. Отсутствие ID не разрешает угадывать корреляцию.
  Error/timeout/NotFound не доказывают cancel/reject/fill и не разрешают новый placement.
- При достаточном evidence применять прежние монотонные order/fill transitions. При недостаточном —
  оставлять scoped unresolved/reconciled reason и возвращать явный incomplete через существующий
  source outcome. Не превращать один проблемный symbol в остановку независимого domain progress;
  account-level результат агрегации сохраняет свою принятую семантику.
- Перед снятием reason повторно проверить актуальность snapshot/version относительно live updates;
  поздний результат не снимает причину более нового состояния. Повторные проверки ограничены бюджетом.
- `placement_unknown` разрешает T-69; T-51 потребляет его evidence/outcome без второго resolver.
  Net-позиция T-73 не доказывает outcome конкретной заявки. Новый raw ledger T-78 не требуется
  для минимальной проверки уже известных канонических local orders.

### Дополнительные сценарии приёмки

1. Вчерашняя terminal заявка исчезла из GetOrders: сохранённые fills/history остаются, лишнего block нет.
2. Локальная pending заявка отсутствует: успешный bulk RPC и legacy identity check не снимают reason.
3. GetOrder возвращает доказанный terminal/partial-fill outcome: сохраняется исполненная часть,
   дальнейшее состояние разрешается прежним доменным правилом без повторного placement.
4. GetOrder NotFound/timeout/нет однозначного ID: scoped incomplete, без fake cancel и resend.
5. Новый live update конкурирует с медленной сверкой: старый результат не снимает новый reason.
6. Один symbol unresolved, другой разрешён: независимый прогресс сохраняется; source outcome честно
   сообщает incompleteness. Все сценарии через fake broker/изолированные тестовые данные.

### Граница поставки

T-41 запускает существующий catch-up и уважает success/incomplete/error/stale, identity и apply ack.
Исправление описанного domain predicate и адресная сверка — T-51. Перенос не добавляет блокирующую
зависимость T-41 от завершения T-51; интеграция результата проходит по существующему source contract.
До T-51 риск текущего domain predicate остаётся известным ограничением, а не скрыто исправленной
гарантией T-41. Если review обнаружит невозможность конкретного AC T-41 без этого исправления,
оформить явный конфликт контрактов, не расширять transport scope автоматически.
