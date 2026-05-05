# Требования: Доработка ядра торговых систем и Momentum TS (t-11)

## Резюме задачи
Реализовать ядро торговых систем с поддержкой Momentum TS и Simple TS, добавить конфигурацию через YAML и экраны в консольном приложении matador.

## Уточнения

### 1. Как SimpleTS выбирает тикеры?
[A]: Из конфига — использует список тикеров из config/trading_systems.yaml.

### 2. Какую библиотеку использовать для чтения конфига YAML?
[A]: Стандартная библиотека encoding/yaml.

### 3. Куда сохранять результаты (deals) после выполнения ТС?
[A]: CSV файл.

### 4. Что делать если данные моментума не рассчитаны в БД?
[A]: Пропускает без ошибки — выводит предупреждение и продолжает работу.

### 5. Кнопка "Настройки" на экране подтверждения что делает?
[A]: Удалить кнопку "Настройки" из экрана подтверждения.

### 6. Куда сохранять CSV файл с результатами?
[A]: Автоматически в results/deals_YYYYMMDD_HHMMSS.csv

### 7. Как хранить ratio в таблице momentum?
[A]: Одно поле Value + поле Ratio (enum: 5/50, 10/100, 20/200). Ищем записи с нужным Ratio.

### 8. Экран подтверждения — можно ли менять параметры перед запуском?
[A]: Нет, только Запуск и Назад. Параметры берутся из конфига.

### 9. Какие колонки в CSV файле с результатами?
[A]: Ticker, Type, InDate, OutDate, InPrice, OutPrice, Size, Profit, ProfitRel, Commission, MFE, MFERel, MAE, MAERel

### 10. Какие методы использовать для получения цен в MomentumTS?
[A]: FindBy с PriceCandleFilter — существующий метод в PriceCandleStoreInterface

## Финальные требования

### Конфигурация
1. Конфигурация торговых систем вынесена в `config/trading_systems.yaml`
2. Поддерживаемые параметры: rebalance_months, top_n, momentum_ratio, min_momentum_value, max_momentum_value, deal_type, size, commission_type, commission_value, from_date, to_date, tickers
3. Пустой список tickers = все акции из БД

### Ядро ТС
4. Интерфейс TradingSystem с методом Execute()
5. Реализация MomentumTS с корректной логикой ребалансировки по месяцам (RebalanceDays)
6. Реализация SimpleTS с выбором тикеров из конфига
7. Factory для регистрации и выбора ТС
8. Удалить CrossoverTradingSystemName

### Store
8. Добавить метод Find() в MomentumStoreInterface
9. Создать MomentumFilter для фильтрации данных
10. Переименовать поле Code в структуре Momentum на Ratio
11. Добавить enum MomentumRatio (5/50, 10/100, 20/200)
12. Заменить использование RawPrice1MStore на PriceCandleStore
13. Заменить использование Price1m на PriceCandle в DealFactory
14. Исправлить momentum.go:313 — использовать Value + Ratio для получения нужного значения

### Консольное приложение
14. Добавить экран выбора ТС с динамическим списком зарегистрированных систем
15. Добавить экран подтверждения запуска с отображением настроек из конфига
16. Кнопки на экране подтверждения: "Запустить" и "Назад"

### Результаты
17. Сохранять результаты в CSV файл (results/deals_YYYYMMDD_HHMMSS.csv)
18. Обрабатывать отсутствие данных моментума — пропускать без ошибки

### Качество
19. Код компилируется без ошибок
20. Unit-тесты покрывают основные сценарии
21. Логирование через вывод в консоль (matador)

### Архитектура
22. Factory создаётся в main.go с зарегистрированными MomentumTS и SimpleTS
23. Factory передаётся в Model через конструктор

## Область изменений
- Домены: trading_system, store, console/matador
- Новые файлы: config/trading_systems.yaml, internal/console/trading_systems/*
- Изменяемые: internal/trading_system/*.go, internal/store/momentum*.go, internal/console/common/types.go, internal/console/menu/menu.go, internal/console/matador/model.go, cmd/app/matador/main.go