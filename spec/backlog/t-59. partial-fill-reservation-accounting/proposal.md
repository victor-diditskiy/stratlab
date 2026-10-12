# Proposal: Хранение, атомарная запись и бухгалтерия risk-reservations (t-59)

Статус: BACKLOG / PROPOSAL. Приоритет: P0 — корректность account-wide capacity.

## Источники

- [Анализ t-36, замечание 7](../../t-36.%20aggregate-risk-limits/proposal_analyze.md).
- [t-36 — active sizing и агрегатные риск-лимиты](../../t-36.%20aggregate-risk-limits/proposal.md).
- [t-69 — durable placement attempts и placement unknown](../t-69.%20durable-placement-attempts/proposal.md).
- [t-53 — fills attribution](../t-53.%20commission-external-trades/proposal.md).

## Что нужно сделать

Реализовать постоянную и идемпотентную бухгалтерию перехода risk capacity из provisional reservation
в подтверждённую экспозицию при частичном или полном исполнении заявки. Reservation на исходный size
не должна ни оставаться целиком поверх уже учтённого fill, ни освобождаться целиком после partial fill.

Для каждого open intent хранить как минимум исходно зарезервированный объём, подтверждённый исполненный
объём, неисполненный зарезервированный остаток и окончательно освобождённый объём. Order-stream,
trade-stream, recovery и targeted reconciliation могут сообщать один факт в разном порядке; повторное
или запоздавшее событие не должно второй раз менять capacity.

Задача владеет schema/store reservations, account-level транзакционным механизмом, идемпотентной
первичной записью и lifecycle/accounting. Формула active sizing, policy и разрешение CheckAndReserve
остаются в t-36. Классификация placement outcome и доказательства cancel/retry остаются в t-69.
Проверка t-36 и запись t-59 происходят в одной транзакции, без освобождения account lock между ними.

## Зачем это нужно

Схема `reserved → committed/released` недостаточна для сценария: заявка на 100 исполнена на 40, после
чего остаток 60 отменён. Освобождение всех 100 занизит занятый риск; одновременный учёт позиции 40 и
полной reservation 100 завысит его до 140. Оба варианта ломают active sizing и могут соответственно
разрешить превышение лимита либо надолго остановить торговлю без причины.

Проблема сохраняется после рестарта и при изменении порядка событий: broker account snapshot может уже
содержать fill, когда локальный trade stream ещё не применил его, или наоборот. Нужна единая
восстанавливаемая бухгалтерия, а не process-local корректировка счётчика.

Протокол определения того, какие исполнения уже покрыты broker snapshot, вынесен в
[t-73 — watermark broker/local](../t-73.%20net-position-reconciliation/proposal.md#broker-local-watermark).
T-59 предоставляет версионированные confirmed/unfilled факты и применяет согласованный результат t-73
к своей бухгалтерии; собственную последовательность broker-событий или альтернативную net-сверку
не вводит. Локальный account `seq` и время получения кадра не доказывают включение fill.

## Что уже есть

- `finam_orders.filled_quantity` обновляется монотонно и используется книгой для остатка позиции.
- t-34/t-53 дают каноническую атрибуцию order/trade к `robotID:positionID:side` и decimal trade facts.
- t-36 задаёт policy и решение admission; durable reservation/store выделены в эту задачу.
- t-69 определяет, когда reject/cancel/unknown доказаны и какую часть разрешено освобождать.
- t-73 сверяет signed local quantity с broker net, но не владеет risk capacity.

<a id="reservation-store"></a>

## Транзакционный механизм и первичная запись (перенесено из t-36 R4)

- Постоянная схема, миграции, store и account-risk row принадлежат t-59. Строка создаётся идемпотентно
  для account ID; отсутствие reservations не отменяет SELECT ... FOR UPDATE этой строки.
- Короткая PostgreSQL-транзакция сериализует изменения риска всего счёта между процессами и символами.
  Общий порядок: account → symbol/robot → reservation/position при необходимости. Сеть вне транзакции;
  segMu PositionBook не удерживается поверх БД/сети.
- API позволяет t-36 под account lock прочитать входные версии/остатки, вычислить решение и записать
  разрешённую reservation в той же транзакции. Сам store не вычисляет policy и не выдаёт разрешение
  на открытие. Production запись разрешённого риска выполняется только через admission t-36.
- Внешняя транзакция действительно переиспользуется всеми участниками. Текущий
  `PositionStore.inTx` открывает собственный BeginTx даже при WithTx; совместимость creation draft
  и остальных включённых в admission операций исправляется здесь до интеграции t-36. Независимый
  внутренний commit и потеря account lock при вложенном вызове запрещены. T-63 предоставляет
  согласованный snapshot состава; при интеграции его writers подключаются к этому же lock.
- Reservation создаётся до draft и внешнего side effect; связь account/robot/intent обязательна.
  Position identity выделяется заранее либо привязывается позже атомарно в том же account scope;
  точная схема фиксируется в requirements и не должна требовать существующего draft до reserve.
- Стабильный intent ID и содержимое дают идемпотентность между процессами. Повтор возвращает исходное
  решение с исходными версиями и актуальное accounting состояние отдельно; иное содержимое даёт conflict.
  Возврат сохранённого решения не разрешает отправку новой попытки — это проверяет t-69.
- Fill/release и accounting version меняются атомарно под тем же lock. Публикация account-state/freshness t-50 и net gate t-73,
  изменения состава t-63 и активация policy t-36 подключаются к этому протоколу при интеграции t-36.
- Snapshot/решение хранит ссылки на policy, package, account state, generation, watermark, accounting,
  instrument spec, price и FX. Один StateVersion не заменяет разные зависимости.
- Restart восстанавливает активные reservations. Expired/TTL — диагностика для сверки, не release;
  причина, источник и версия доказательства t-69 сохраняются для каждого освобождения.

### Самостоятельная поставка

1. Schema/store/account lock и идемпотентная запись; проверки выполняются с явными тестовыми решениями,
   без включения active sizing или обходного production writer.
2. Partial-fill/release/recovery по точным canonical facts и доказательствам t-69.
3. Связывание accounting с готовым watermark t-73, чтение остатков и версий для t-36.

T-59 не требует готовой реализации t-36. Типы решения и транзакционный контракт согласуются заранее;
бизнес-расчёт подключается позднее. Это снимает прежний порядок «сначала t-36B, затем t-59, но включать
t-36B только после t-59».

## Требования

### R1. Модель состояния

- Reservation связывается со стабильными account/robot/intent, symbol/side и далее с position/attempt
  без окна допуска неподтверждённого риска; до draft действует контракт первичной записи выше.
- Для quantity и notional отдельно хранятся как минимум `reserved_initial`, `filled_confirmed`,
  `reserved_unfilled`, `released_confirmed`; арифметика — `decimal.Decimal` без `IntPart()`.
- Выполняется инвариант:

  ```text
  reserved_initial = filled_confirmed + reserved_unfilled + released_confirmed
  ```

  Инвариант относится к quantity. Денежные части истории вычисляются на одной зафиксированной базе
  оценки admission; текущая valuation не обязана сохранять историческую денежную сумму.
  Для active capacity t-36 использует фактический остаток позиции после подтверждённых close fills
  плюс reserved_unfilled, оценивая оба по evaluator t-72 на quantity units t-62. Filled_confirmed — cumulative вход, а не вечный остаток
  открытой позиции; после закрытий он не должен повторно считаться текущей экспозицией.
- Состояние reservation не регрессирует при старом событии. Filled quantity и released quantity
  монотонны; отрицательные остатки и объём выше исходного intent являются invariant violation.

### R2. Применение partial fill

- Новый cumulative filled quantity применяется как delta относительно уже учтённого значения.
- В одной транзакции delta уменьшает `reserved_unfilled` и увеличивает `filled_confirmed`/confirmed
  exposure на эквивалентный quantity без окна, в котором capacity освобождена дважды.
- Повтор одного order/trade event, live и recovery в любом порядке дают тот же итог.
- Fill после terminal order status не игнорируется, если брокерский факт новее локального; конфликт
  переводится в reconciliation/invariant state, а не исправляется молча.
- Для нескольких fill одной заявки результат не зависит от их разбиения и порядка доставки.

### R3. Cancel, reject и placement unknown

- Доказанный reject до любого fill освобождает только весь `reserved_unfilled`.
- Cancel после partial fill освобождает только доказанно неисполненный остаток; `filled_confirmed`
  остаётся экспозицией.
- `placement_unknown`, timeout, crash и TTL не освобождают `reserved_unfilled` без доказательства t-69.
- Поздний fill после ранее ошибочно классифицированного release является критическим рассинхроном и
  блокирует open; автоматическое создание отрицательного резерва запрещено.

### R4. Valuation и изменение цены

- Quantity-accounting отделяется от денежной valuation. Историческая reservation сохраняет risk-price,
  unit notional, FX и policy/state versions решения.
- Confirmed position для текущего gross-limit может переоцениваться по актуальной risk-price согласно
  t-36; это не меняет исполненный quantity и не переписывает историю reservation.
- Разница между исходным reserved notional и текущей mark-to-market exposure явно видима и не
  маскируется искусственным изменением filled quantity.
- Read-model предоставляет provisional quantities и ссылки на margin/account coverage для evaluator
  t-72 и admission t-36. Незавершённые обязательства не теряются при чтении нового broker snapshot;
  t-59 не вводит собственной margin-формулы и не считает broker-covered объём второй раз.

### R5. Восстановление и межпроцессность

- После рестарта состояние восстанавливается из durable reservation и канонических order/trade facts.
- Recovery повторно вычисляет cumulative quantities идемпотентно и проверяет инвариант суммы.
- Fill/release и публикация версии accounting соблюдают общий account-level протокол
  этой задачи (раздел reservation-store): сначала SELECT ... FOR UPDATE account-risk строки,
  затем блокировки/версии конкретных reservation и атомарное применение delta. T-36 использует
  этот же механизм для своей CheckAndReserve операции.
  Два процесса не применяют один факт повторно; только локальный row lock reservation не заменяет
  сериализацию с первичным reserve, изменением policy и состава пакета.
- Если локальные facts и broker данные нельзя согласовать, open остаётся fail-closed; ручное удаление
  reservation или TTL-cleanup не используются как восстановление.

### R6. Наблюдаемость

- Логи связывают reservation, intent, position, order/trade и показывают old/new cumulative quantity,
  применённую delta и источник события.
- Метрики показывают active reserved quantity/notional, confirmed exposure, releases, replay dedup и
  invariant violations без request/order IDs в labels.
- Для каждого release сохраняется доказательство: причина, источник, время и версия reconciliation.

## Проверки и критерий приёмки

- Два процесса повторяют один intent — одна запись; другое содержимое даёт conflict.
- Два тестовых admission под общим lock конкурируют за capacity=100 с запросами по 80 — проходит один.
  Сквозную проверку с реальной policy/valuation выполняет t-36.
- Replay завершённой reservation сохраняет исходное решение и текущий статус без права повторного placement.
- Reserve до draft и crash до привязки position не освобождают риск без доказательства.
- Внешний rollback откатывает reservation, draft и аудит, включённые в ту же операцию; вложенный
  store-вызов не оставляет независимо закоммиченных строк. Все writers соблюдают единый порядок locks.

- Reserve 100 → fill 40 → cancel remainder даёт confirmed 40, reserved 0, released 60.
- Reserve 100 → fills 10/30/60 в любом порядке и с дублями даёт confirmed 100 ровно один раз.
- Live order event и trade recovery для одного fill не удваивают confirmed exposure.
- Crash между применением fill и обновлением reservation не создаёт окно свободной capacity.
- Cancel приходит до последнего fill: итог определяется cumulative broker facts, а не порядком событий.
- Partial fill дробного размера сохраняется без `IntPart()` и совпадает с quantity позиции.
- Placement unknown удерживает неисполненный остаток до доказанного исхода t-69.
- Broker snapshot раньше/позже локального fill не приводит к двойному учёту confirmed и provisional
  exposure; неопределённость блокирует open.
- Повторный recovery после полного восстановления не меняет capacity.
- Два процесса конкурентно применяют один fill — commit выполняется ровно один раз.

## Зависимости и границы

- **t-36** владеет risk-policy, active sizing и решением CheckAndReserve, потребляет готовый механизм
  t-59. Это downstream-потребитель; schema/store/accounting не ждут готового risk-manager.
- **[t-63](../t-63.%20account-identity-scoping/proposal.md)** предоставляет account identity.
- **t-58** предоставляет точные исполненные quantities; outcome и resolver конкретной попытки — t-69.
- **t-69** владеет исходом размещения и доказательством безопасного release/retry.
- **t-53** владеет атрибуцией fill к роботу/позиции и PnL/commission; t-59 потребляет каноническую
  атрибуцию, но не рассчитывает PnL.
- **t-73/t-51** владеют broker-net reconciliation и защитой in-flight окон; t-59 предоставляет им
  согласованный confirmed/provisional risk-state, но не объявляет broker net reconciled.
  [Watermark и контракт покрытия](../t-73.%20net-position-reconciliation/proposal.md#broker-local-watermark)
  принадлежат t-73; t-51 предоставляет механизмы протекций. T-59 сохраняет версию связанного результата,
  чтобы t-36 могла обнаружить несовместимые срезы перед reserve.
- **t-62** владеет instrument identity и quantity units; **t-72** владеет valuation/FX/margin evaluator.
  T-59 сохраняет применённые unit notional и версии, но не вычисляет их собственными формулами.
- Не входят: решение о допуске и формула размера, конфигурация лимитов, автоматические корректирующие сделки, общий
  order scheduler и изменение стратегии.

## Сложность

Высокая. Основная сложность — транзакционно заменить provisional risk подтверждённой экспозицией при
дублирующихся и переупорядоченных live/recovery событиях, не освободив capacity раньше доказанного
исхода.
