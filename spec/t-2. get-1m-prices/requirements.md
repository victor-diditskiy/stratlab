# Требования: Получение 1-минутных цен с MOEX (t-2. get-1m-prices)

## Резюме задачи
Реализовать Provider, который получает исторические данные цен с MOEX ISS API для заданного ticker и диапазона дат from..to, конвертирует их в структуры PriceCandle с timeframe=1m и возвращает список в памяти.

## Уточнения
[Q]: Какой API использовать?
[A]: MOEX ISS API (http://iss.moex.com/iss/engines/{engine}/markets/{market}/securities/{ticker}/candles.json)

[Q]: Куда сохранять данные?
[A]: Возвращать как срез []PriceCandle в памяти (не в БД)

[Q]: Как обрабатывать диапазон дат from..to?
[A]: Запрашивать данные для каждого дня в диапазоне (включая from и to), объединять результаты

[Q]: Какие типы ценных бумаг?
[A]: Акции (engine=stock, market=shares) и фьючерсы (engine=futures, market=forts)

## Финальные требования
1. Создать компонент (файл/пакет) для получения 1-минутных цен
2. Экспортировать функцию с сигнатурой `Get1MPrices(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType) ([]*store.PriceCandle, error)`
3. Использовать MOEX ISS API с interval=1 (1 минута)
4. Поддерживать оба типа: акции и фьючерсы
5. Конвертировать ответ API в структуру store.PriceCandle с Timeframe=1m и заполненным полем Date
6. Обрабатывать пагинацию (batch=500 записей, offset)
7. Обрабатывать диапазон дат: для каждого дня from..to делать запрос, объединять результаты
8. Пропускать дубликаты по datetime
9. Валидировать входные параметры: ticker не пустой, from < to
10. Сортировать результат по Datetime (ascending)
11. Retry при сетевых ошибках до 10 раз

## Область изменений
- Домены этого сервиса: MOEX API, price (типы PriceCandle)
- Зависимости от других сервисов: нет
- Новый пакет: internal/price/provider/