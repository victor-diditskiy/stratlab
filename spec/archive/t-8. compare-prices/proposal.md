# Сверка цен в raw_prices_1m и price_candles с timeframe = 1m

Необходим консольный скрипт для сверки цен из `raw_prices_1m` и `price_candles` с timeframe = 1m.

Необходимо сравнивать поля:
1. open
2. close
3. high
4. low

## Входные данные

1. Диапазоны дат для сверки, аналгичные экрану выбору дат в price_loader

## Экран результата

1. Кол-во цен в price_candles, которые не совпадают с raw_prices_1m
2. 10 примеров для price_candles, где цены не совпадает с raw_prices_1m. Вывести даты и цены open, close, high, low