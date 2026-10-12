# Proposal: Оценка стоимости и маржи инструмента для risk sizing (t-72)

Статус: BACKLOG / PROPOSAL. Приоритет: P0 — корректность active sizing.

## Источники

- [Анализ t-36, замечание 8](../../t-36.%20aggregate-risk-limits/proposal_analyze.md).
- [t-36 — active sizing и агрегатные риск-лимиты](../../t-36.%20aggregate-risk-limits/proposal.md).
- [Контракт identity и quantity units t-62](../t-62.%20instrument-risk-specification/proposal.md).
- [Документация риск-менеджера](../../../docs/robot/risk-management.md).

## Цель и границы

Поставить t-36 типизированную оценку unit gross notional, допустимого размера и margin requirement
на согласованном срезе данных. Потреблять `InstrumentRiskSpec` из t-62; формула распределения капитала,
policy, лимиты и решение TradingGate остаются t-36. Reservation store/accounting остаётся t-59.
T-72 не создаёт собственный admission или второй источник account-state.

Текущего `PriceStep` недостаточно для вычисления размера: шаг цены не задаёт шаг количества, а цена
фьючерса не определяет стоимость контракта или гарантийное обеспечение. Без корректных lot/multiplier,
валюты, price/FX freshness и margin semantics риск-менеджер может занизить notional или разрешить
открытие при недостаточной марже.

## Требования

### R1. Risk price и freshness

- Цена для риска отделена от цены сигнала и ожидаемой execution-price.
- Использовать policy t-36 первой версии: последняя завершённая свеча и
  `risk_price = completed_candle_price × (1 + valuation_buffer)` для обеих сторон. Незавершённая свеча,
  bid/ask и last trade не являются неявным fallback.
- TTL для цены, FX и версии instrument spec, а также неотрицательный buffer задаёт policy t-36.
  Evaluator получает их явно, не вводит собственных дефолтов и возвращает source/version/timestamp.
- Gross long и short рассчитывать по модулю с консервативной верхней стоимостью единицы; уменьшенная
  sell-price не разрешает больше short.
- MARKET execution без price protection не даёт гарантии верхнего предела фактического fill cost;
  результат — консервативная admission-оценка в момент решения.

### R2. Валюта и FX

- Сравнения account/symbol/robot limits выполняются в заданной base currency счёта.
- Для другой quote/notional currency использовать typed FX rate с source, pair, timestamp и version;
  направление конвертации не выводится из порядка валютной строки.
- Отсутствующий или устаревший FX rate даёт fail-closed отказ. Нельзя складывать notional разных валют.
- FX и notional вычисляются через `decimal.Decimal` с документированным округлением.

### R3. Notional и margin evaluator

- Nominal gross limit и margin availability — независимые ограничения.
- Для каждого поддержанного класса использовать lot size / contract multiplier из t-62; неизвестный класс
  не оценивается формулой акции по умолчанию.
- Для MC/FORTS определить доступную маржу, reserved margin и maintenance requirement из `AccountState`,
  включая fail-closed поведение для `PortfolioUnset`.
- Возвращать `unit_notional`, `margin_required(quantity)`, допустимый размер и версии использованных
  instrument/price/FX/margin данных. При отсутствии надёжной формулы или данных вернуть typed refusal.
- Изменения margin parameters и account margin state отражаются в оценке. Admission/over_limit остаются
  решением t-36; t-72 не меняет gate и не закрывает позиции.
- Для незавершённых открытий оценивать дополнительную маржу и broker coverage. T-59 хранит provisional
  обязательства, t-73 даёт evidence покрытия, t-36 проверяет совокупную доступность под account lock.
  Один broker margin snapshot нельзя повторно расходовать конкурентными reservations. Не подменять
  нелинейную/netting margin formula молчаливым сложением nominal notional.

### R4. Округление вычисленного размера

- Принимать и возвращать decimal quantity; после расчёта округлять вниз по `quantity_step` из t-62.
- После округления повторно вычислять notional и margin; оба результата должны оставаться в лимитах.
- Размер меньше `minimum_quantity` или шага даёт отказ; округление вверх запрещено.
- T-72 использует quantity contract t-62, но не меняет order/fill/live/recovery представление quantities,
  принадлежащее t-58.

### R5. Источники, кэш и наблюдаемость

- Определить канонические источники instrument valuation, price, FX и margin и политику обновления/кэша.
- Результат содержит версии instrument spec, price, FX и margin state, использованные при расчёте;
  t-36 сохраняет их в reservation для аудита.
- Метрики показывают missing/stale/invalid spec, price, FX и margin evaluation errors без высококардинального
  symbol label, если инструменты не ограничены.
- Структурированный отказ содержит account/robot/symbol, class, версии и machine-readable reason,
  без полного broker payload.

## Критерии приёмки

- Акция с lot size 10 получает unit notional `risk_price × 10`, а не `risk_price`.
- Фьючерс применяет contract multiplier и отдельную margin check; формула акции не используется.
- Raw quantity 10.7 при шаге 0.5 округляется до 10.5; notional/margin пересчитываются.
- Размер ниже minimum quantity отклоняется до draft/reservation.
- Long/short одинакового абсолютного количества используют консервативную valuation price.
- Валюта без свежего FX, stale spec/price/FX или `PortfolioUnset` для требующего маржи класса дают typed fail-closed reason.
- Изменение multiplier, margin parameters или FX version до reserve обнаруживается повторной проверкой
  версии либо конфликтом транзакции.
- Decimal quantity проходит оценку без `IntPart()`.

## Зависимости и границы

- **t-62** предоставляет canonical instrument identity, units, quantity step, minimum и multiplier.
- **t-36** задаёт valuation/freshness policy и использует результат для sizing/admission.
- **t-59** предоставляет reservation/account lock и сохраняет применённые notional/margin/version evidence.
- **t-50** предоставляет account snapshot/freshness; **t-73** — broker coverage; quantity net comparison использует
  ранний контракт t-62 без зависимости от полного evaluator.
- **t-35** предоставляет account portfolio/margin state; t-72 не создаёт второй account-state.
- Не входят: формула распределения капитала, лимиты, CheckAndReserve, reservation schema/accounting,
  order placement/retry и изменение стратегии.

## Сложность

Высокая. Нужно доказать денежные единицы, freshness и margin semantics для поддержанных классов и
не подменить gross limit одной проверкой маржи.
