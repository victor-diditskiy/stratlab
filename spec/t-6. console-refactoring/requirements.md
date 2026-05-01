# Требования: Разделение Model на части (t-6.2)

## Резюме задачи
Рефакторинг монолитной Model в пакете matador: выделение State-структур для price и trading_dates, внедрение интерфейсов для доступа к состоянию, разделение на отдельные пакеты без циклических зависимостей.

## Уточнения

[Q]: Как экраны должны получать доступ к состоянию?
[A]: Через интерфейс StateAccessor — каждый экран получает не *Model, а интерфейс с методами GetPriceState(), GetTradingDatesState().

[Q]: Допустимы ли циклические зависимости между пакетами?
[A]: Нет. Domain (price/loader, store, trading_dates) не должен импортировать UI. Все зависимости однонаправлены: UI → Domain.

[Q]: Нужно ли сохранять обратную совместимость с текущей Model?
[A]: Да, на первом этапе — добавить StateAccessor интерфейс, не ломая существующий код. Полное разделение — итеративно.

[Q]: Где должны жить State-структуры?
[A]: В отдельных пакетах: internal/console/price/state.go, internal/console/trading_dates/state.go — только данные, без UI-экранов.

## Финальные требования

1. Создать State-структуры:
   - `PriceState` — SelectedTickers, From, To, LastLoadDate, Progress
   - `TradingDatesState` — Calculator, Result

2. Определить интерфейс `StateAccessor`:
   - `GetPriceState() *PriceState`
   - `GetTradingDatesState() *TradingDatesState`
   - `SetScreen(screen common.Screen)`

3. Все экраны в matador перевести на использование StateAccessor вместо *Model

4. Исключить циклические зависимости:
   - UI-пакеты не импортируют друг друга напрямую
   - Domain (loader, store, trading_dates) не импортирует UI

5. Централизовать domain-типы:
   - TDCalcResult перенести в trading_dates пакет
   - TickerProgress, LoadResult перенести в price пакет

## Область изменений
- Домены этого сервиса: console, price (loader), store, trading_dates
- Зависимости от других сервисов: отсутствуют