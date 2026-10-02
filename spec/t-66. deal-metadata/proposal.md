# t-66 — Metadata сделок и fixed slippage

Статус: СОГЛАСОВАНО ДЛЯ КОРОТКОГО FLOW

## Проблема

Сделка не может сохранить произвольный контекст стратегии: в `deals` нет JSONB-поля, `store.Deal`
не содержит metadata, а `DealFactory` не позволяет установить его при создании сделки.

## Цель

Добавить необязательные JSON-метаданные сделки, которые:

- устанавливаются через `DealFactory.WithMetadata`;
- попадают в созданный `Deal`;
- сохраняются и читаются обратно через `DealStore`;
- для каждой сделки `FuturesSimpleTS` содержат SMA-контекст сигнала;
- не меняют расчёт сделки и существующее поведение callers без metadata.

Дополнительно добавить в `DealFactory` явный режим фиксированного проскальзывания на контракт
за каждую сторону исполнения в тех же расчётных единицах, что `Deal.ProfitSingle` и absolute commission.

## Решение

1. Добавить миграцию `metadata JSONB NOT NULL DEFAULT '{}'::jsonb` в таблицу `deals`.
   Existing rows получают пустой объект; Down удаляет только колонку.
2. Добавить в `store.Deal` поле `Metadata json.RawMessage`.
3. Расширить `DealFactory` методом:

   ```go
   WithMetadata(metadata json.RawMessage) DealFactory
   ```

4. Factory хранит защитную копию metadata. `MakeDeal` отклоняет непустой невалидный JSON и передаёт
   в результат независимую копию. `Clone` копирует metadata без aliasing, `Reset` очищает её.
5. `DealStore.SaveDeals` добавляет metadata в batch INSERT. Пустое значение сохраняется как `{}`.
   `FindBy` читает JSONB обратно в `Deal.Metadata`.
6. Сгенерированный GoMock `DealFactory` обновляется одновременно с интерфейсом.
7. `FuturesSimpleTS` фиксирует в `FutureSimplePosition` значения SMA, из которых был рассчитан сигнал,
   и перед `MakeDeal` вызывает `WithMetadata` со следующим объектом:

   ```json
   {
     "signal_at": "2026-10-02T14:00:00Z",
     "start_window_sma": 100.25,
     "end_window_sma": 101.50,
     "koef": 0.0124688279,
     "short_threshold": -0.002,
     "long_threshold": 0.004,
     "sma_period": 5,
     "sma_sample_count": {
       "start_window": 5,
       "end_window": 5
     },
     "strategy_version": "v1"
   }
   ```

   SMA, `koef` и thresholds — JSON numbers (`float64`), `sma_period` — integer.
   `sma_sample_count` содержит отдельно для start/end SMA значение, локально выведенное по текущей
   формуле `min(sma_period, currentIdx)`; это соответствует реализации `CalculateSMA` revision t-66
   и учитывает границу массива, где используется меньше периода.
   `signal_at` — RFC3339 timestamp свечи `EndWindowTime`, на которой вычислен сигнал;
   `strategy_version` берётся из `FuturesSimpleConfig.Version`. `koef` равен
   `(end_window_sma - start_window_sma) / start_window_sma`; значения принадлежат тому же сигналу,
   который создал позицию, даже если сделка закрывается позже.

   Текущая реализация `CalculateSMA(prices, currentIdx, period)` использует до `period` предыдущих
   свечей `[currentIdx-period, currentIdx)`; свеча `signal_at` в end SMA не входит. Между
   `EndWindowTime` и `OpenDealTime` весь контекст хранится в отдельном `pendingSignal`, а при
   открытии копируется в `FutureSimplePosition`. После consume либо skip pending-контекст очищается.

## Fixed slippage

`DealFactory` получает метод:

```go
WithFixedSlippagePerContract(value float64) DealFactory
```

`value` — стоимость на один контракт за одну сторону исполнения в тех же расчётных единицах,
что `Deal.ProfitSingle` и absolute commission. Текущая модель не содержит tick value/instrument
multiplier и не утверждает, что эти единицы обязательно являются рублями. Для сделки с одинаковым
размером входа и выхода:

```text
SlippageIn  = value * size
SlippageOut = value * size
Slippage    = SlippageIn + SlippageOut
            = value * size * 2
```

Множитель x2 применяет factory; caller передаёт стоимость одной стороны и не удваивает её заранее.
`Profit` и `ProfitSingle` используют уже существующий общий путь вычитания `totalSlippage`.
`SlippageInRel`, `SlippageOutRel` и `SlippageRel` рассчитываются по тем же формулам и price
dimensions, что текущий volume-based режим. Значение не преобразуется через `PriceStep`; денежная
интерпретация требует отдельного tick value/instrument multiplier. Режим фиксированных тиков является
отдельным будущим API.

Fixed и volume-based режимы взаимоисключающие. Вызов и `WithSlippage()`, и
`WithFixedSlippagePerContract(...)` приводит к ошибке `MakeDeal`, чтобы не было двойного учёта.
Отрицательное fixed-значение также является ошибкой; ноль допустим. `Clone` независимо копирует
настройку, `Reset` очищает её.

## Критерии готовности

- Миграция Up/Down корректна, существующие строки совместимы.
- Deal без metadata сохраняется и читается с пустым JSON-объектом.
- Вложенная metadata проходит factory → store → PostgreSQL → FindBy без потери JSON-семантики.
- Невалидная непустая metadata отклоняется до создания Deal.
- Изменение входного `json.RawMessage`, результата или clone не меняет остальные экземпляры.
- Каждая созданная `FuturesSimpleTS` сделка содержит точные `signal_at`,
  `start_window_sma`, `end_window_sma`, `koef`, `short_threshold`,
  `long_threshold`, `sma_period`, `sma_sample_count` и `strategy_version` своего сигнала.
- `sma_sample_count.start_window/end_window` выводятся как
  `min(sma_period, currentIdx)` и совпадают с диапазонами текущей реализации `CalculateSMA`;
  текущие start/end candles в расчёт не входят.
- Пропущенный сигнал не создаёт сделку и не переносит metadata в следующий сигнал.
- Fixed slippage заполняет отдельно `SlippageIn` и `SlippageOut`, а в total учитывается x2.
- Fixed slippage масштабируется на `size`, одинаково уменьшает P&L long/short и совместим с commission.
- Отрицательное значение и одновременный fixed/volume режим отклоняются; zero, Reset и Clone работают
  детерминированно.
- Старые factory/store тесты продолжают проходить.

## Вне scope

- фильтрация и индексация по metadata;
- добавление metadata в HTTP API и отчёты;
- типизированная схема содержимого metadata;
- добавление strategy-specific metadata в другие торговые системы;
- изменение metadata после сохранения сделки.
- добавление fixed slippage в конфиги и автоматическое включение в конкретной торговой системе;
- проскальзывание в тиках/пунктах и преобразование через `PriceStep`;
- гарантированная денежная конвертация без tick value/instrument multiplier;
- одновременное суммирование fixed и volume-based slippage.
