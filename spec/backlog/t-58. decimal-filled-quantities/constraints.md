# Ограничения: точность исполненных quantities (t-58)

Статус: ГОТОВО К ВЕРИФИКАЦИИ
Ревизия: 4
Входы: requirements.md r4; acceptance_criteria.md r4
Дельта r4: live OrderStream validation failure останавливает процесс через текущий fatal receiver;
T-50 AC-ERR-001 применяется только к GetOrders catch-up source.

## CON-001 — разделение order fill и Trade facts

`ExecutedQuantity` и filled quantity в order store — cumulative факт одной заявки. T-58 не суммирует order
fills с `TradeEvent.Size` и не меняет позиционные агрегаты: исполненный объём позиции остаётся в trade apply
контуре t-34, а close sizing — за пределами задачи (T-76). Связано с REQ-001/004 и AC-HAPPY-001.

## CON-002 — единая точная decimal representation

На всех producer, event, persistence и read границах filled quantity остаётся decimal и не проходит через
целое или floating-point представление, `IntPart()` либо иное преобразование с потерей точности. Это
ограничение относится только к filled quantity заявки; order `Quantity`, quantity units, lot/multiplier и
шаг определяются отдельными контрактами. Связано с REQ-001/002 и AC-HAPPY-001/AC-ERR-001.

## CON-003 — optional observation и монотонное identity evidence

Отсутствующее значение должно сохранять отсутствие до границы записи order evidence; producer не подставляет
ноль вместо `nil`/empty. Nullable `observed_filled_quantity` остаётся отсутствующим, пока не поступило
валидное значение; явный `0` является валидным observation. После появления валидного значения identity
хранит максимум абсолютных cumulative observations. Evidence и materialized payload согласуются атомарно;
ни поздняя материализация, ни отдельный order read не могут показать значение ниже этого максимума.
Связано с REQ-004/005/006 и AC-EDGE-001/002.

Presence хранится и читается независимо от числового default materialized payload: KnownOrder, прямой
read и синтетический recovery не вправе выдавать default 0 за наблюдение брокера. Отсутствие проходит
до writer без `COALESCE(...,0)`, теряющего presence; конкретный optional DTO выбирается при реализации.
Legacy нули не реконструируются как absence. Общая атомарная граница распространяется на RecordEvidence,
CreateOrderRef (включая existing payload) и UpdateOrderFilledQuantity; ошибку между evidence/payload
нельзя оставить как частичный commit. Сохраняются account scoping, identity locks, caller-owned transaction
и legacy/source guards T-63. Изменение stale test oracle payload обосновывается новым контрактом max.

## CON-004 — точное SQL persistence без округления

Filled quantity должен сохраняться в точности decimal значения, которое допускается producer validation.
Текущие `finam_orders.filled_quantity` и `finam_order_identities.observed_filled_quantity` имеют SQL
`NUMERIC(20,6)`; оба поля должны перейти на точный numeric storage без фиксированного scale, чтобы база не
округляла допустимое broker значение. Значение за пределами поддерживаемого numeric domain отклоняется
явной validation error до write; rounding/truncation запрещены. Не меняются значения уже сохранённых
фактов самим schema update, identity keys или Trade ledger. Связано с REQ-001/002 и
AC-HAPPY-001/AC-ERR-001/003, AC-COMP-001. Runtime max updates остаются разрешёнными CON-003.

Numeric domain — пересечение точной представимости поддерживаемых PostgreSQL NUMERIC без typmod и
используемой decimal-библиотеки. План обязан зафиксировать версии, границы целой/дробной частей и
boundary fixtures до реализации validator; scale инструмента не ограничивает этот storage domain.
Общий validator проверяет знак, синтаксис и представимость до writer/SQL; публичные store writers
повторяют проверку domain для прямых вызовов. Exponent notation проверяется по значению без потери
точности и без неограниченного раздувания строки. Отказ типизирован и не маскируется SQL overflow.
Forward migration проверяется отдельно от runtime tests; down/rollback не может молча вернуть scale 6
с округлением новых данных. Исправление уже потерянной точности/backfill в scope не входит.

## CON-005 — validation error и владельцы побочных эффектов

Декодер/адаптер возвращает typed validation failure вместо обычного zero-valued order event. Для Place
Executor сохраняет response-presence и request/account/source context в typed result. Существующий
RobotPositionFacade принимает результат и до обычной retry/failed ветки передаёт его по fail-closed
error path; он не повторяет Place и не считает ответ подтверждённым отказом. Это минимальная обработка
неопределённого эффекта в существующем runtime пути, без durable attempt journal и новой outcome policy.
T-69 позднее может подключить durable resolver к typed seam. Применение статуса, атомарность GetOrders
snapshot и re-arm gate принадлежат t-65/t-50/t-73. Связано с REQ-002/003 и AC-ERR-001/002.

Граница поставки включает production callback, adapters, Executor, inline RobotPositionFacade и DI, а не
только decoder. Failure сохраняет тип, account/source, причину, request correlation и для Place
response-presence. Запись лога не заменяет handoff; ошибка поля не становится обычным retryable transport
error. Raw broker payload/секреты не передаются.

Place receiver реализуется в T-58 поверх существующего production caller; T-69 не требуется для выполнения
AC-ERR-002. Существующий fail-closed path предотвращает повтор RPC и ошибочное применение definitive
rejection, не вводя durable outcome или retry policy. T-69 позднее подключает свой resolver к typed seam.
Для live OrderStream T-58 передаёт typed validation failure в `RobotProcess` и вызывает уже существующий
`StopCancel`, который прекращает процесс; обычное order событие при этом не доставляется. Не добавляются
retry, re-arm, readiness gate или net-position policy. Для GetOrders T-58 сохраняет ошибку в catch-up
source outcome по T-50 AC-ERR-001; этот контракт не распространяется на live callback. Оба пути входят
в task-3.1 и не требуют завершения T-50/T-73. Связано с REQ-003 и AC-ERR-001/002.

## Совместимость и внешние зависимости

- Canonical identity и account scoping — T-63. Максимум наблюдений остаётся в scope одной typed order identity.
- `nil`/empty против явного `0` — принятое DEC-58-001 в requirements; status-specific смысл брокерского
  OrderStatus не переопределяется T-58.
- Exact fill передаётся потребителям T-50/T-73 и T-65 по их контрактам. Typed Place failure доступен
  future T-69 consumer через result seam; T-58 не реализует durable outcome classification.
- Единицы количества, количество знаков, допускаемые шаги и финансовые multipliers принадлежат T-62.
  T-58 не округляет число к торговому шагу.
- Изменение SQL precision допустимо только как forward-compatible schema update в ходе реализации T-58;
  применять миграцию к рабочей БД эта задача не разрешает.
