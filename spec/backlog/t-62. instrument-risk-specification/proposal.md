# Proposal: Спецификация инструмента и маржинальная оценка для risk sizing (t-62)

Статус: BACKLOG / PROPOSAL. Приоритет: P0 — корректность active sizing.

## Источники

- [Анализ t-36, замечание 8](../../t-36.%20aggregate-risk-limits/proposal_analyze.md).
- [t-36 — active sizing и агрегатные риск-лимиты](../../t-36.%20aggregate-risk-limits/proposal.md).
- [Документация риск-менеджера](../../../docs/robot/risk-management.md).

## Что нужно сделать

Создать единый типизированный контракт спецификации инструмента для active risk sizing. Контракт должен
однозначно переводить broker quantity в денежный gross notional и, отдельно, оценивать требование по
марже для поддерживаемого класса инструмента.

Для каждого инструмента определить тип, quantity step, минимальное количество, lot size или contract
multiplier, валюту котировки/номинала, источник risk-price и необходимые margin-параметры. Если валюта
инструмента отличается от базовой валюты счёта, предоставить свежий FX rate и правила конвертации.

Задача предоставляет t-36 нормализованный InstrumentRiskSpec и price/FX/margin evaluation. Формула
распределения капитала, policy и решение TradingGate остаются в t-36; reservation store/accounting —
в t-59. T-62 не создаёт собственный admission или второй источник account-state.

## Зачем это нужно

Текущего `PriceStep` недостаточно для вычисления размера. Шаг цены не является шагом количества, а цена
фьючерса сама по себе не задаёт стоимость контракта или гарантийное обеспечение. Формула акции
`quantity × price` неприменима без уточнения lot size, multiplier и валюты.

Если эти параметры отсутствуют или перепутаны, risk-manager может на порядки занизить notional,
округлить количество в недопустимую сторону либо разрешить открытие при недостаточной марже. Это
создаёт ложную гарантию лимита даже при корректной атомарности reservations.

## Что уже есть

- `risk_management.SizeRequest` содержит `Price` и `PriceStep`, но текущий вызов их не заполняет.
- `store.Security` содержит часть торговых параметров, включая `PriceStep`, но не гарантирует полный
  набор quantity/lot/multiplier/currency/margin данных для active sizing.
- `AccountState` после t-35 содержит equity и portfolio MC/FORTS margin-поля.
- В торговом пути quantity представлен `decimal.Decimal`, но order-level адаптеры требуют отдельной
  проверки на отсутствие `IntPart()` и других потерь дроби.

## Требования

### R1. Нормализованная спецификация

- Ввести узкий immutable-контракт `InstrumentRiskSpec`, не передавать risk-manager сырой broker proto.
- Минимальные поля: canonical instrument ID/symbol, instrument class, quantity step, minimum quantity,
  lot size или contract multiplier, quote currency, base/notional currency и версия/время спецификации.
- `PriceStep` хранится отдельно и не используется вместо `quantity_step`.
- Единицы каждого поля документируются; неявные коэффициенты и float-арифметика запрещены.
- Отсутствующая, нулевая, отрицательная или устаревшая обязательная величина даёт типизированный
  fail-closed отказ до reservation и draft.

### R2. Поддерживаемые классы инструментов

- До requirements перечислить реально поддерживаемые классы первой версии. Неизвестный класс не
  рассчитывается по формуле акции по умолчанию.
- Для акций/валютных бумаг определить связь broker quantity с lot size и денежным notional.
- Для фьючерсов определить contract multiplier/стоимость шага цены и отдельно margin requirement.
- Расширение новым классом требует явной стратегии вычисления и тестовых векторов, а не ветки fallback.

### R3. Risk-price и freshness

- Контракт цены для риска отличается от цены сигнала и ожидаемой execution-price.
- Применять выбранный policy t-36 контракт первой версии: последняя завершённая свеча,
  risk_price = completed_candle_price × (1 + valuation_buffer) для обеих сторон. Незавершённая свеча,
  bid/ask и last trade не являются неявным fallback. Источник данных/кэш реализует t-62.
- Положительные price_max_age/fx_max_age/instrument_spec_max_age и неотрицательный buffer задаёт
  policy t-36. Evaluator получает их явно, не вводит параллельных дефолтов и возвращает версии/время.
- Gross long и short оцениваются по модулю с консервативной верхней стоимостью единицы; уменьшенная
  sell-price не должна разрешать большее количество short.
- MARKET-исполнение без price protection не объявляется абсолютной гарантией фактической fill cost:
  t-36 гарантирует лимит по согласованной консервативной оценке в момент admission.

### R4. Валюта и FX

- Все account/symbol/robot limits сравниваются в явно заданной base currency счёта.
- Для другой quote/notional currency используется типизированный FX rate с source, pair, timestamp и
  version; направление конвертации не выводится из строкового порядка валют.
- Устаревший/отсутствующий FX rate блокирует open. Складывать notional разных валют без конвертации
  запрещено.
- Округление FX и notional выполняется `decimal.Decimal` по документированному правилу.

### R5. Маржинальная оценка

- Nominal gross limit и margin availability — независимые ограничения; прохождение одного не заменяет
  другое.
- Для MC/FORTS определить, какие поля `AccountState` являются доступной маржой, reserved margin и
  maintenance requirement, и как обрабатывается `PortfolioUnset`.
- `margin_required(quantity)` вычисляется по правилам класса инструмента и ограничивает size вместе с
  account/symbol/robot remaining.
- При отсутствии надёжной формулы/данных класс инструмента остаётся fail-closed, а не использует
  `equity × max_leverage` как достаточную проверку.
- Изменение margin parameters или account margin state возвращается в оценке и её версии.
  Решение о последующем admission/over_limit принимает t-36; t-62 сам не меняет gate и не закрывает позиции.
- Для незавершённых открытий t-62 задаёт правила оценки дополнительной маржи и покрытия broker margin.
  T-59 хранит provisional обязательства, t-50 даёт evidence покрытия, t-36 проверяет совокупную доступность
  под account lock. Один broker margin snapshot нельзя повторно расходовать конкурентными reservations.
  Нелинейность/netting margin формулы не заменяются молчаливым суммированием nominal notional.

### R6. Округление и проверка результата

- Сначала вычисляется raw quantity, затем выполняется округление только вниз по `quantity_step`.
- После округления заново вычисляются notional и margin requirement; оба обязаны оставаться в лимитах.
- Размер меньше minimum quantity/одного шага даёт отказ, округление вверх запрещено.
- Evaluator принимает и возвращает decimal quantity без IntPart(). Исправление order/fill/live/recovery
  типов — [ранняя фаза t-58](../t-58.%20placement-unknown/proposal.md#decimal-fill-path), а не вторая
  миграция в t-62. T-62 владеет единицами, minimum quantity, шагом и округлением результата расчёта.

### R7. Источник, кэш и наблюдаемость

- Определить канонический источник instrument/FX/margin данных и политику обновления/кэширования.
- Snapshot содержит версии instrument spec, price и FX, использованные в решении; t-36 сохраняет их в
  reservation для аудита.
- Метрики показывают missing/stale/invalid spec, price, FX и margin evaluation errors без symbol в
  высококардинальном label, если набор инструментов не ограничен.
- Структурированный лог отказа содержит account/robot/symbol, instrument class, версии и machine-readable
  reason, но не полный broker payload.

## Проверки и критерий приёмки

- Акция с lot size 10 и quantity step 1 получает unit notional `risk_price × 10`, а не `risk_price`.
- Фьючерс использует contract multiplier и отдельную margin check; формула акции не применяется.
- `PriceStep=0.01` не превращается в разрешённый quantity step без явного значения.
- Raw quantity 10.7 при шаге 0.5 округляется до 10.5; итоговые notional/margin повторно проверены.
- Размер меньше minimum quantity отклоняется без draft/reservation.
- Long и short одинакового абсолютного quantity занимают gross по консервативной valuation price.
- Инструмент в другой валюте без свежего FX блокирует open; свежий rate даёт воспроизводимую конверсию.
- Stale instrument spec/price/FX и `PortfolioUnset` для требующего маржу класса дают типизированный
  fail-closed reason.
- Изменение multiplier, margin parameters или FX version между расчётом и reserve обнаруживается
  повторной проверкой версии либо конфликтом транзакции.
- Дробный quantity проходит полный контур без усечения.

## Зависимости и границы

- **t-36** задаёт параметры policy и потребляет evaluator для active sizing. Контракт разрабатывается
  до готового admission и не требует реализации t-36; t-62 не владеет бюджетами или gate.
- **t-50** использует ранний контракт instrument identity/quantity units для net-сверки; полной
  price/FX/margin оценки для quantity comparison не требуется.
- **t-59** хранит quantity/notional/version решения и переносит reservation в confirmed exposure, но не
  определяет instrument formulas.
- **t-35** предоставляет account portfolio/margin state; t-62 не создаёт второй account-state.
- Задача может расширить существующую модель `Security` или добавить узкую risk read-model, но не должна
  смешивать broker DTO с risk-domain.
- Не входят: распределение капитала между роботами, account-wide locks, placement retry, broker-net
  reconciliation, автоматические корректирующие сделки и изменение стратегии.

## Сложность

Средняя–высокая. Основная сложность — доказать единицы и формулы для каждого реально поддерживаемого
класса инструмента, обеспечить freshness/version и не подменить nominal risk проверкой одной маржи.
