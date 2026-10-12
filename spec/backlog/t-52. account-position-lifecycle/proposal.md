# Proposal: Lifecycle агрегатной позиции счёта (t-52)

Статус: BACKLOG / PROPOSAL.

## Что нужно сделать

Построить производную, воспроизводимую историю lifecycle по `(account, instrument)` из канонического
журнала брокерских сделок: выделять участки между нулевыми остатками, корректно обрабатывать переход
через ноль и объяснять текущую broker net-position без подмены фактов синтетическими сделками.

Это аналитический/recovery слой над raw trade facts. Он не заменяет robot-level `PositionBook`, не
перераспределяет внешние сделки между роботами и не выполняет автоматические выравнивающие заявки.

## Почему задача остаётся актуальной

t-34 уже реализовала trade stream, `finam_trades`, attribution по `order_id → comment`, VWAP, gross PnL,
slippage и recovery для известных позиций роботов. Но эта таблица не является полным account-level ledger:
сделка без локально известной заявки может не получить robot/position attribution. Поэтому lifecycle нельзя
надёжно восстанавливать только из `finam_orders.filled_quantity` или текущего broker net.

Сначала t-53 должна сохранять все account trades до атрибуции. T-52 затем строит derived lifecycle из
этого неизменяемого набора фактов.

## Требования

### R1. Канонический вход и порядок

- Входом служит raw account trade ledger t-53 с устойчивым broker trade ID, account, instrument, side,
  quantity, price и broker timestamp.
- Повторная доставка одного trade не создаёт второй факт; порядок обработки не меняет итог.
- Для одинаковых timestamps используется документированный стабильный tie-breaker. Если брокер не даёт
  достаточного порядка, результат маркируется ambiguous и не выдаётся за доказанный.
- Decimal quantity/price сохраняются без `IntPart()` и неявного округления.

### R2. Lifecycle и cross-zero

- Signed balance считается последовательно по фактическим сделкам счёта.
- Нулевой остаток завершает lifecycle. Сделка, меняющая знак, делится на закрывающую часть до нуля и
  открывающую часть нового lifecycle без создания дополнительного broker trade fact.
- Derived segments хранят ссылку на исходную сделку и quantity slice, чтобы сумма частей совпадала с ней.
- Закрытые lifecycle исключаются только из active read-model, но остаются доступны для аудита и replay.

### R3. Неполное начало истории

- Если lookback начинается с ненулевого opening balance, создаётся `opening_balance_marker`, а не
  вымышленная строка `finam_trade`.
- Marker содержит источник, effective time, signed quantity и признак неполной истории. Ему нельзя
  назначать фиктивные broker trade ID, цену, комиссию или robot attribution.
- PnL за период до доступной истории остаётся unknown; синтетическая цена не подставляется.
- Расширение lookback, которое находит реальные сделки, детерминированно заменяет marker пересчётом.

### R4. Сверка и атрибуция

- Итоговый signed balance сверяется с net результатом t-73 на свежей `AccountState.Positions` из t-50.
- Расхождение, отсутствующие сделки или неоднозначный порядок переводят lifecycle в incomplete/mismatch и
  блокируют использование как доказанного recovery state.
- Robot/position attribution из t-34/t-53 сохраняется как измерение исходного trade; external/unattributed
  факты не распределяются между роботами автоматически.
- Cross-zero account lifecycle не изменяет инвариант одной позиции в robot-level `PositionBook`.

### R5. Идемпотентность и наблюдаемость

- Replay полного журнала и инкрементальное применение дают один результат и одну версию lifecycle.
- Логи и метрики показывают account/instrument, число lifecycle, cross-zero, markers, ambiguous ordering и
  mismatch; broker trade IDs не используются как labels.
- Derived state можно полностью пересобрать из raw facts без изменения исходного ledger.

## Проверки и критерий приёмки

- `+10, -10` создаёт один закрытый lifecycle и нулевой active balance.
- `+10, -15` закрывает long 10 и открывает short 5 с общей ссылкой на trade `-15`.
- Дубли и разный порядок доставки с однозначными broker timestamps/IDs дают одинаковый результат.
- История начинается с balance `+7`: создаётся marker, но не fake trade и не фиктивный PnL.
- Поздняя подгрузка реальных ранних trades удаляет необходимость marker после replay.
- External trade участвует в account lifecycle, но не приписывается случайному роботу.
- Итог ledger не совпадает с broker net: состояние mismatch, автоматической коррекции нет.
- Дробные quantities сохраняются точно.

## Зависимости и границы

- t-53 предоставляет raw account trade ledger и позднюю атрибуцию.
- t-50 предоставляет account snapshot/freshness; t-73 — broker-net snapshot и gate; t-51 — защиту in-flight окон.
- t-34 остаётся владельцем robot-position trade apply, VWAP, gross PnL и slippage.
- Не входят commission/net PnL, risk reservations, изменение стратегии, автоматические сделки и замена
  существующего `PositionBook`.

## Сложность

Средняя–высокая: сложность сосредоточена в доказуемом порядке facts, cross-zero slicing и честном
представлении неполной истории.
