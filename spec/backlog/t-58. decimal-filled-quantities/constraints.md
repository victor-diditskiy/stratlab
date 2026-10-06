# Ограничения: точность исполненных quantities (t-58)

Статус: ГОТОВО К ВЕРИФИКАЦИИ
Ревизия: 1
Входы: requirements.md r1; acceptance_criteria.md r1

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

## CON-004 — точное SQL persistence без округления

Filled quantity должен сохраняться в точности decimal значения, которое допускается producer validation.
Текущие `finam_orders.filled_quantity` и `finam_order_identities.observed_filled_quantity` имеют SQL
`NUMERIC(20,6)`; оба поля должны перейти на точный numeric storage без фиксированного scale, чтобы база не
округляла допустимое broker значение. Значение за пределами поддерживаемого numeric domain отклоняется
явной validation error до write; rounding/truncation запрещены. Не меняются значения уже сохранённых
фактов, identity keys или Trade ledger. Связано с REQ-001/002 и AC-HAPPY-001/AC-ERR-001.

## CON-005 — validation error и владельцы побочных эффектов

Декодер/адаптер возвращает typed validation failure вместо обычного zero-valued order event. Producer
сохраняет признак, что Place response был получен, чтобы T-69 отдельно классифицировал результат и запрет
повтора. Применение статуса, атомарность GetOrders snapshot и re-arm gate принадлежат t-65/t-50/t-73;
T-58 не вводит собственный retry или orchestration. Связано с REQ-002/003 и AC-ERR-001/002.

## Совместимость и внешние зависимости

- Canonical identity и account scoping — T-63. Максимум наблюдений остаётся в scope одной typed order identity.
- `nil`/empty против явного `0` — принятое DEC-58-001 в requirements; status-specific смысл брокерского
  OrderStatus не переопределяется T-58.
- Exact fill передаётся потребителям T-50/T-73, T-65 и T-69 по их контрактам; T-58 не меняет их gate,
  terminal-state, outcome или retry behavior.
- Единицы количества, количество знаков, допускаемые шаги и финансовые multipliers принадлежат T-62.
  T-58 не округляет число к торговому шагу.
- Изменение SQL precision допустимо только как forward-compatible schema update в ходе реализации T-58;
  применять миграцию к рабочей БД эта задача не разрешает.
