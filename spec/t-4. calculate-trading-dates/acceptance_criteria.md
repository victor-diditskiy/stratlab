# Критерии приёмки: Расчет торговых дней (t-4)

## Happy path

### AC-HAPPY.1 Добавление торговых дат из price_candles
КОГДА вызывается Calculate() на компоненте Calculator
ТОГДА компонент извлекает все уникальные даты из price_candles (только таймфрейм 1m, из колонки datetime)
ДОЛЖЕН сохранить их в таблицу trading_dates
Тест: unit (мок store) + integration

### AC-HAPPY.2 Получение списка торговых дат
КОГДА вызывается GetTradingDates
ТОГДА возвращается структура TradingDates с DatesList (отсортированный []time.Time) и DatesMap (map[time.Time]struct{})
ДОЛЖЕН DatesList содержать даты в порядке возрастания, DatesMap позволять O(1) поиск
Тест: integration

### AC-HAPPY.3 Idempotency
КОГДА Calculate() запускается повторно
ТОГДА новые даты добавляются, существующие не дублируются
ДОЛЖЕН не вызывать ошибок при повторном запуске
Тест: unit (мок store) + integration

### AC-HAPPY.4 Сохранение даты в двух форматах
КОГДА добавляется торговая дата
ТОГДА она сохраняется в колонку date (DATE) и string_date (VARCHAR)
ДОЛЖЕН формат string_date быть yyyy-mm-dd
Тест: integration

## Edge cases

### AC-EDGE.1 Пустая таблица price_candles
КОГДА в price_candles нет данных
ТОГДА Calculate() не вызывает ошибок
ДОЛЖЕН trading_dates остаться пустой
Тест: unit (мок store) + integration

### AC-EDGE.2 Пустая таблица trading_dates (первый запуск)
КОГДА trading_dates пустая и вызывается Calculate()
ТОГДА все даты из price_candles добавляются
ДОЛЖЕН корректно обработать первый запуск
Тест: unit (мок store) + integration

### AC-EDGE.3 Одна дата с множеством свечей
КОГДА в price_candles много свечей за один день
ТОГДА торговая дата добавляется только один раз
ДОЛЖЕН быть один уникальный trade_date для этого дня
Тест: unit (мок store) + integration

## Ошибки

### AC-ERR.1 Ошибка БД при добавлении дат
КОГДА происходит ошибка БД при добавлении торговых дат
ТОГДА возвращается ошибка с контекстом
ДОЛЖЕН не падать молча
Тест: integration

### AC-ERR.2 Ошибка БД при получении дат
КОГДА происходит ошибка БД при получении торговых дат
ТОГДА возвращается ошибка с контекстом
ДОЛЖЕН не падать молча
Тест: integration

## Дополнительные требования к реализации
- Часовой пояс: при извлечении даты из datetime учитывать московское время (Europe/Moscow)
- Производительность: использовать DISTINCT в SQL запросе для извлечения дат, batch insert для сохранения
- Архитектура: компонент Calculator в пакете internal/trading_dates с публичным методом Calculate()

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда
- domain/store — работа с PostgreSQL