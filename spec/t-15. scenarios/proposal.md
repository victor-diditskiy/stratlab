# Сценарии прохождения TS

## Идея

Запустить множественное выполнение конкретной ТС с различными конфигами.

Варианты конфигураций:

1. Указать перечень конфигов, которые должны быть изменены в определенно диапазоне
2. Указать конкретные конфигурации для прогона ТС

Ожидаемый результат:

1. Сгенерированы отчеты для каждого прогона ТС
2. Сгенерированы отчеты для всего сценария

## Конфигурация сценария

### Структура YAML

```yaml
description: Описание сценария
scenarios:
  - name: Название сценария
    status: enabled # enabled, disabled - для исключения запуска сценария
    trading_system: div_farming
    base_config: config/trading_systems/div_farming.yaml # путь к базовому конфигу ТС
    parameters:
      - name: allocation_per_position
        progression: plus # addition или multiplicative
        factor: 0.25
        start_value: 0.5
        iterations: 4

      - name: keep_period
        progression: plus
        factor: 1
        start_value: 0
        iterations: 14
```

### Генерация значений параметров

Для каждого параметра генерируется массив значений:

| progression    | формула                  | пример (start=0.5, factor=0.25, iter=4) |
|----------------|--------------------------|----------------------------------------|
| addition       | start + (i * factor)     | 0.5, 0.75, 1.0, 1.25 |
| multiplicative | start * (1 + factor * i)   | 0.5, 0.625, 0.75, 0.875 |

### Комбинации параметров

При нескольких параметрах генерируется декартово произведение всех значений:

```
param1: [0.5, 0.75, 1.0, 1.25]  (4 значения)
param2: [0, 1, 2, 3]            (4 значения)

Результат: 4 * 4 = 16 комбинаций
```

Каждая комбинация идентифицируется кодом: `app=0.5,kp=0`, `app=0.5,kp=1`, etc.

## Проблемы

### Изменение конфига ТС по названию параметра

**Решение: аннотации в структурах (вариант 3)**

Добавляем тег `scenario` в структуры конфигов ТС. Это явный и расширяемый способ указать какие поля доступны для сценариев.

#### Теги структур

```go
// internal/trading_system/ts_config.go

// DivFarmingConfig хранит настройки для DivFarmingTS
type DivFarmingConfig struct {
    // Общие настройки — НЕ участвуют в сценариях
    StartCapital *float64 `yaml:"start_capital" scenario:"skip"`
    CommissionRate *float64 `yaml:"commission_rate" scenario:"skip"`

    // Параметры для сценариев — участвуют в вариации
    AllocationPerPosition *float64 `yaml:"allocation_per_position" scenario:"name=app"`
    KeepPeriod int64 `yaml:"keep_period" scenario:"name=kp"`
    OpenAfterCutOffDays int64 `yaml:"open_after_cut_off_days" scenario:"name=open_after"`
    EntryCandle int `yaml:"entry_candle" scenario:"name=entry"`
    ExitCandle int `yaml:"exit_candle" scenario:"name=exit"`

    // Флаги — могут участвовать
    EnableSlippage bool `yaml:"enable_slippage" scenario:"name=slippage,type=bool"`
}
```

Тег `scenario`:
- `skip` — поле не участвует в сценариях
- `name=xxx` — алиас параметра (короткое имя для удобства)
- `type=bool` — явное указание типа (для bool полей)

#### Реализация в cmd/app/scenario/main.go

```go
package main

import (
    "context"
    "flag"
    "log"

    "github.com/victor-diditskiy/finam-downloader/internal/scenario"
    "github.com/victor-diditskiy/finam-downloader/internal/store"
    "github.com/victor-diditskiy/finam-downloader/internal/trading_system"
    "github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
    "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
    "github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

var (
    configPath = flag.String("config", "config/scenario/div_farming_allocation_to_keep_period.yaml", "путь к конфигу сценария")
    outputPath = flag.String("output", "reports/scenario/", "путь для сохранения отчетов")
)

func main() {
    flag.Parse()

    ctx := context.Background()

    // 1. Инициализация БД и зависимостей
    db, err := store.NewDB(ctx, "postgres://...")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    priceStore := store.NewPriceCandleStore(db)
    tradingDateStore := store.NewTradingDateStore(db)
    momentumStore := store.NewMomentumStore(db)

    // 2. Загрузка конфига сценария
    scenarioConfig, err := scenario.LoadConfig(*configPath)
    if err != nil {
        log.Fatal(err)
    }

    // 3. Инициализация фабрики ТС
    tsDeps := factory.TradingSystemsDeps{
        MomentumConfigPath: "config/trading_systems/momentum.yaml",
        SimpleConfigPath:   "config/trading_systems/simple.yaml",
        MomentumStore:      momentumStore,
        PriceStore:         priceStore,
        TradingDateStore:   tradingDateStore,
    }
    tsFactory, err := factory.WithDeps(tsDeps)
    if err != nil {
        log.Fatal(err)
    }

    // 4. Инициализация генератора отчетов
    reportConfig := &report.GeneratorConfig{
        StartCapital: 100000,
        From:         scenarioConfig.From,
        To:           scenarioConfig.To,
    }
    reportGenerator := report.NewGenerator(reportConfig)

    // 5. Выполнение каждого сценария
    for _, sc := range scenarioConfig.Scenarios {
        if sc.Status != "enabled" {
            continue
        }

        log.Printf("Запуск сценария: %s", sc.Name)

        // 5.1. Загружаем базовый конфиг ТС
        baseConfig, err := loadTSConfig(sc.TradingSystem, sc.BaseConfig)
        if err != nil {
            log.Printf("Ошибка загрузки конфига: %v", err)
            continue
        }

        // 5.2. Получаем метаинформацию о параметрах
        paramMeta := scenario.GetScenarioParams(baseConfig)

        // 5.3. Генерируем комбинации
        combinations := scenario.GenerateCombinations(sc.Parameters)

        // 5.4. Запускаем ТС для каждой комбинации
        results := runCombinations(ctx, tsFactory, baseConfig, paramMeta, combinations, sc.Tickers)

        // 5.5. Генерируем отчеты
        saveResults(*outputPath, sc.Name, results, reportGenerator)

        log.Printf("Сценарий %s завершен: %d прогонов", sc.Name, len(results))
    }
}

// loadTSConfig загружает конфиг конкретной ТС
func loadTSConfig(tsType, configPath string) (any, error) {
    switch tsType {
    case "momentum":
        return factory.LoadMomentumConfig(configPath)
    case "div_farming":
        return factory.LoadDivFarmingConfig(configPath)
    case "simple":
        return factory.LoadSimpleConfig(configPath)
    default:
        return nil, fmt.Errorf("unknown trading system: %s", tsType)
    }
}

// runCombinations запускает ТС для всех комбинаций
func runCombinations(ctx context.Context, tsFactory *factory.Factory, baseConfig any, paramMeta map[string]scenario.ParamMeta, combinations []scenario.ParamCombination, tickers []string) []scenario.RunResult {
    results := make([]scenario.RunResult, 0, len(combinations))

    for _, combo := range combinations {
        // Клонируем базовый конфиг
        config := scenario.CloneConfig(baseConfig)

        // Применяем параметры комбинации
        scenario.ApplyCombination(config, combo, paramMeta)

        // Создаем ТС с модифицированным конфигом
        ts, err := createTSWithConfig(config)
        if err != nil {
            results = append(results, scenario.RunResult{
                Code:  combo.Code,
                Error: err,
            })
            continue
        }

        // Запускаем ТС
        tsFactory.WithTradingSystem(ts.Name())
        deals, err := tsFactory.Execute(ctx, tickers, from, to)
        if err != nil {
            results = append(results, scenario.RunResult{
                Code:  combo.Code,
                Error: err,
            })
            continue
        }

        results = append(results, scenario.RunResult{
            Code:     combo.Code,
            Params:   combo.Values,
            DealList: deals,
        })
    }

    return results
}
```

#### Пакет scenario (internal/scenario/)

```go
// param_meta.go

// ParamMeta хранит метаинформацию о параметре сценария
type ParamMeta struct {
    Name string    // алиас из тега scenario (напр. "app")
    Type string    // "float64", "int64", "int", "bool"
    Field reflect.Value
}

// GetScenarioParams извлекает параметры для сценария из конфига
func GetScenarioParams(cfg any) map[string]ParamMeta {
    params := make(map[string]ParamMeta)

    v := reflect.ValueOf(cfg).Elem()
    t := v.Type()

    for i := 0; i < t.NumField(); i++ {
        field := t.Field(i)
        tag := field.Tag.Get("scenario")

        if tag == "" || tag == "skip" {
            continue
        }

        meta := parseScenarioTag(tag) // парсит "name=app,type=float64"
        meta.Field = v.Field(i)
        params[meta.Name] = meta
    }

    return params
}

// ApplyCombination применяет значения параметров к конфигу
func ApplyCombination(cfg any, combo ParamCombination, meta map[string]ParamMeta) {
    for name, value := range combo.Values {
        m, ok := meta[name]
        if !ok {
            continue
        }

        switch m.Type {
        case "float64":
            setFloat64(m.Field, value)
        case "int64":
            m.Field.SetInt(int64(value))
        case "int":
            m.Field.SetInt(int64(value))
        case "bool":
            m.Field.SetBool(value != 0)
        }
    }
}
```

#### Поддерживаемые типы полей

| Тип в Go | Тип в scenario | Пример |
|----------|----------------|--------|
| `*float64` | float64 | `AllocationPerPosition *float64` |
| `float64` | float64 | |
| `int64` | int64 | `KeepPeriod int64` |
| `int` | int | `EntryCandle int` |
| `bool` | bool | `EnableSlippage bool` |

## Архитектура

### Компоненты

```
cmd/app/scenario/main.go
    │
    ├── scenario/config.go          # Парсинг YAML сценария
    │     ├── ScenarioConfig
    │     ├── Scenario
    │     └── Parameter
    │
    ├── scenario/variator.go        # Генерация значений параметров
    │     └── GenerateValues(param) → []float64
    │
    ├── scenario/combinator.go      # Генерация комбинаций
    │     └── GenerateCombinations(params) → []ParamCombination
    │
    ├── scenario/modifier.go        # Применение параметров к конфигу
    │     └── ApplyCombination(baseConfig, combination) → config
    │
    ├── scenario/executor.go        # Запуск ТС для каждой комбинации
    │     └── RunScenario(scenario) → []RunResult
    │
    └── scenario/aggregator.go      # Агрегация отчетов
          └── AggregateResults(results) → BatchReport
```

### Пакеты

```
internal/
  └── scenario/
      ├── config.go       # Типы и парсинг
      ├── variator.go     # Генерация значений
      ├── combinator.go   # Генерация комбинаций
      ├── modifier.go     # Применение параметров
      ├── executor.go     # Выполнение
      └── aggregator.go   # Агрегация отчетов
```

## Отчеты

### Пакетный общий отчет

Необходимо данные из общего отчета свести в таблицу по изменяемому параметру. Если изменяемых параметров несколько, вывести все комбинации.

Примеры колонок:

1. app=0.5;app=0.75;app=1;app=2
2. app=0.5,kp=0;app=0.5,kp=1;app=1,kp=0;app=1,kp=1

где:
 - app - allocation_per_position
 - kp - keep_period

|  | app=0,5;kp=0,5 | app=0,5;kp=1 |
|--|----------------|--------------|
| Чистый П/У | 56789          | 641614       |
| Комиссия | 0,1%           | 0,2%         |
| Чистый П/У % | 10%            | 7%           |
| Общий MFE | 2345           | 6782         |

### Использование GeneralBatchReport

Уже существует `GeneralBatchReport` в `internal/trading_system/report/general_batch_report.go`. Необходимо адаптировать его для сценариев:

```go
type BatchReportItem struct {
    Code     string         // идентификатор комбинации, напр. "app=0.5,kp=1"
    Params   map[string]any // значения параметров
    DealList []*deals.Deal
}

// Использование
generator := report.NewGenerator(generatorConfig)
batchReport, err := generator.GenerateBatchReport(batchItems)
```

### Пакетный отчет дисперсии дивов

Аналогично общему отчету, но для дивидендной статистики.

## Пример запуска

```bash
go run cmd/app/scenario/main.go \
    --config config/scenario/div_farming_allocation_to_keep_period.yaml \
    --output reports/scenario_20260101/
```

## Вывод отчетов

- Каждый прогон: отдельный CSV/JSON в подпапке
- Агрегированный отчет: pivot-таблица в CSV/HTML

## Проверка работоспособности

Для验证 реализации использовать существующий конфиг:
- `config/scenario/div_farming_allocation_to_keep_period.yaml`
- Базовая ТС: `div_farming`
- Параметры: allocation_per_position (4 значения), keep_period (14 значений)
- Итого: 4 * 14 = 56 прогонов