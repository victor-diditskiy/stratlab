# Критерии приёмки: Рефакторинг конфигов торговых систем (t-14)

## Happy path

### AC-HAPPY.1 Исправление именования blacklist
КОГДА загружается конфиг `div_farming.yaml` с полем `blacklist`
ТОГДА оно корректно десериализуется в структуру DivFarmingConfig
ДОЛЖЕН быть доступен через поле Blacklist без ошибок
Тест: unit

### AC-HAPPY.2 Создание MomentumTS с конфигом
КОГДА вызывается `NewMomentumTS("config/path.yaml", momentumStore, priceStore, tradingDatesStore)`
ТОГДА конструктор загружает YAML файл, валидирует конфиг
ДОЛЖЕН вернуть (*MomentumTS, nil) с заполненным полем config
Тест: integration

### AC-HAPPY.3 Создание SimpleTS с конфигом
КОГДА вызывается `NewSimpleTS("config/path.yaml", priceStore)`
ТОГДА конструктор загружает YAML файл, валидирует конфиг
ДОЛЖЕН вернуть (*SimpleTS, nil) с заполненным полем config
Тест: integration

### AC-HAPPY.4 Создание DivFarmingTS с конфигом
КОГДА вызывается `NewDivFarmingTS("config/path.yaml", dividendStore, priceStore, reportGenerator)`
ТОГДА конструктор загружает YAML файл, валидирует конфиг
ДОЛЖЕН вернуть (*DivFarmingTS, nil) с заполненным полем config
Тест: integration

### AC-HAPPY.5 Метод GetConfig возвращает конфиг
КОГДА у созданной ТС вызывается метод `GetConfig()`
ТОГДА возвращается указатель на текущий конфиг
ДОЛЖЕН быть тот же объект, что был загружен при создании
Тест: unit

### AC-HAPPY.6 Execute работает без параметра config
КОГДА вызывается `ts.Execute(ctx, tickers, from, to)` без параметра config
ТОГДА ТС использует свой внутренний конфиг
ДОЛЖЕН корректно создать сделки и вернуть их список
Тест: integration

### AC-HAPPY.7 Factory работает без WithConfig
КОГДА Factory создаётся с ТС, которые уже имеют конфиг
ТОГДА вызывается `factory.Execute(ctx, tickers, from, to)` без предварительного WithConfig
ДОЛЖЕН выполнить торговую стратегию и вернуть сделки
Тест: integration

### AC-HAPPY.8 Тесты проходят
КОГДА запускаются тесты `go test ./internal/trading_system/...`
ТОГДА все тесты проходят успешно
ДОЛЖЕН быть exit code 0
Тест: unit

## Edge cases

### AC-EDGE.1 Пустой файл конфига
КОГДА конструктор ТС получает путь к несуществующему файлу
ТОГДА возвращается ошибка с описанием "failed to read config file"
ДОЛЖЕН быть (*nil, error)

### AC-EDGE.2 Пустой blacklist
КОГДА в конфиге указан пустой массив blacklist: []
ТОГДА десериализация проходит успешно
ДОЛЖЕН быть пустой срез []string{}

### AC-EDGE.3 Конфиг с опциональными полями
КОГДА в конфиге отсутствуют опциональные поля (например, min_momentum_value)
ТОГДА десериализация проходит успешно с nil значениями
ДОЛЖЕН корректно обрабатываться в коде

## Ошибки

### AC-ERR.1 Невалидный YAML
КОГДА файл конфига содержит синтаксически неверный YAML
ТОГДА конструктор возвращает ошибку "failed to parse config"
ДОЛЖЕН быть (*nil, error)

### AC-ERR.2 Валидация конфига
КОГДА загруженный конфиг не проходит валидацию (например, size <= 0)
ТОГДА конструктор возвращает ошибку валидации
ДОЛЖЕН быть (*nil, error) с описанием конкретного поля

## Skills для impl-агента

- core/code-style — всегда
- core/testing — всегда
- domain/momentum — для понимания стратегии Momentum