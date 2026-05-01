# Критерии приёмки: Разделение Model на части (t-6.2)

## Happy path

### AC-HAPPY.1 State-структуры созданы
КОГДА создаются State-структуры
ТОГДА существуют PriceState и TradingDatesState
ДОЛЖЕН каждый содержать только данные соответствующего домена

### AC-HAPPY.2 StateAccessor интерфейс
КОГДА определяется StateAccessor
ТОГДА экраны используют его для доступа к состоянию
ДОЛЖЕН включать GetPriceState(), GetTradingDatesState(), SetScreen()

### AC-HAPPY.3 Экраны используют интерфейс
КОГДА экраны tickers, dates, trading_dates обновляются
ТОГДА они работают через StateAccessor
ДОЛЖЕН код компилироваться без ошибок

### AC-HAPPY.4 Нет циклических зависимостей
КОГДА выполняется go build
ТОГДА отсутствуют циклические импорты
ДОЛЖЕН быть чистый граф зависимостей: UI → Domain

### AC-HAPPY.5 Domain-типы на своём месте
КОГДА проверяются типы TDCalcResult, TickerProgress, LoadResult
ТОГДА они находятся в соответствующих domain-пакетах
ДОЛЖЕН отсутствовать импорт UI в domain

## Edge cases

### AC-EDGE.1 Пустой State
КОГДА StateAccessor возвращает nil для какого-то State
ТОГДА экраны корректно обрабатывают это
ДОЛЖЕН не быть nil pointer panic

## Ошибки

### AC-ERR.1 Циклическая зависимость
КОГДА добавляется новый файл с неверным импортом
ТОГДА go build выдаёт ошибку cycle
ДОЛЖЕН быть обнаружен на этапе сборки

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда
- domain/console-app — для работы с Bubble Tea
- domain/store — для понимания работы с БД