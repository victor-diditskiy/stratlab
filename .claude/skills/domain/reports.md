# Domain skill: Компонент отчётов trading system
_Для AI-агента. Обновлено: 2026-05-14_

## Суть домена
Генерация CSV-отчётов по сделкам торговой системы. Компонент принимает массив сделок и генерирует статистические отчёты.

## Ключевые сущности

### Deal (сделка)
```go
type Deal struct {
    Ticker     string
    Type       DealType  // "long" or "short"
    InDate     time.Time // Дата входа
    OutDate    time.Time // Дата выхода
    InPrice    float64   // Цена входа
    OutPrice   float64   // Цена выхода
    Size       int64     // Размер позиции
    Commission float64   // Комиссия
    // P/L
    ProfitSingle float64 // P/L на акцию (с комиссией)
    Profit       float64 // Общий P/L
    ProfitRel    float64 // P/L в процентах
    // MFE (Maximum Favorable Excursion)
    MFE       float64   // MFE в рублях
    MFESingle float64   // MFE на акцию
    MFERel    float64   // MFE в процентах
    MFEDate   time.Time // Дата достижения MFE
    // MAE (Maximum Adverse Excursion)
    MAE       float64   // MAE в рублях
    MAESingle float64   // MAE на акцию
    MAERel    float64   // MAE в процентах
    MAEDate   time.Time // Дата достижения MAE
    // Дневные показатели
    DailyMFE []float64 // MFE за каждый день удержания (в абсолютных значениях)
    DailyMAE []float64 // MAE за каждый день удержания (в абсолютных значениях)
}
```

### DealType
```go
type DealType string

const (
    ShortType DealType = "short"
    LongType  DealType = "long"
)
```

### ReportConfig
```go
type ReportConfig struct {
    StartCapital float64   // Начальный капитал
    From         time.Time // Начало периода
    To           time.Time // Конец периода
    RiskFreeRate float64   // Годовая безрисковая ставка (0.10 = 10%)
}
```

### GeneratorConfig (для V2)
```go
type GeneratorConfig struct {
    GeneralReportConfig       *GeneralReportConfig
    CapitalReportConfig       *CapitalReportConfig
    DivDispersionReportConfig *DivDispersionReportConfig
    DealListReportConfig      *DealListReportConfig
    Datetime                  time.Time
}
```

## Отчёты

### general_*.csv
Общий отчёт со статистикой:
- Чистый П/У, Комиссия, Чистый П/У %
- Общий MFE, MAE, MFE %, MAE %
- Доходность в год, в месяц, доход за бар
- Количество сделок, средний П/У, баров на сделку
- Выиграно/убыточно (абсолютные и процентные)
- Макс. просадка, фикс. макс. просадка
- Профит фактор, фактор восстановления
- Коэф. Шарпа, коэф. Сортино

### capital_*.csv
Изменение капитала по дням:
- Дата, Капитал, П/У руб, П/У %

### deal_list_*.csv
Список всех сделок:
- #, Ticker, Type, InDate, OutDate, InPrice, OutPrice, Size, Commission
- Profit, ProfitRel
- MFE, MFERel, MFEDate
- MAE, MAERel, MAEDate
- **DailyMFE** — MFE за каждый день в % от входной цены (формат: "4,5%, 6,7%, -3,0%")
- **DailyMAE** — MAE за каждый день в % от входной цены

### div_dispersion_*.csv
Дисперсия дивидендной доходности (для div_farming)

## Где живёт код

| Файл | Назначение |
|------|------------|
| internal/trading_system/report/stats.go | Расчёт статистики |
| internal/trading_system/report/generator.go | Генерация CSV (Generate и GenerateV2) |
| internal/trading_system/report/deal_list_report.go | Отчёт deal_list |
| internal/trading_system/report/general_report.go | Общий отчёт |
| internal/trading_system/report/capital_report.go | Отчёт о капитале |
| internal/trading_system/report/div_dispersion_report.go | Дисперсия дивидендов |
| internal/trading_system/report/generator_test.go | Тесты генератора |

## Использование

### V1 (basic)
```go
config := report.ReportConfig{
    StartCapital: 100000,
    From:         time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
    To:           time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
    RiskFreeRate: 0.10,
}

gen := report.NewReportGenerator(config)
err := gen.Generate(ctx, "strategy_name", deals, time.Now())
// Создаст reports/strategy_name/general_*.csv и capital_*.csv
```

### V2 (модульный)
```go
gen := report.NewReportGenerator(config)

err := gen.GenerateV2(ctx, "strategy_name", &report.GeneratorConfig{
    GeneralReportConfig:       &report.GeneralReportConfig{DealList: deals},
    CapitalReportConfig:       &report.CapitalReportConfig{DealList: deals, StartCapital: 100000},
    DealListReportConfig:      &report.DealListReportConfig{DealList: deals},
    DivDispersionReportConfig: &report.DivDispersionReportConfig{DealList: deals},
    Datetime:                  time.Now(),
})
// Создаст все запрошенные отчёты в reports/strategy_name/
```

## Формат имён файлов
V1: `{name}_{YYYY-MM-DD}T{HH-MM-SS}Z.csv`
V2: `{YYYY-MM-DD HH-MM-SZ}_{type}.csv`

## Формулы

- **Чистый П/У %**: `(SUM(Profit) / StartCapital) * 100%`
- **Общий MFE %**: `(SUM(MFE) / StartCapital) * 100%`
- **Фикс. макс. просадка**: `(пик - минимум) / пик * 100%`
- **Коэф. Шарпа**: `(ср. доходность - riskFreeRate/365) / stdDev(дневные доходности)`
- **Коэф. Сортино**: как Шарпо, но stdDev только по отрицательным доходностям
- **DailyMFE в отчёте**: `(value / InPrice) * 100%` для каждого дня

## Формат вывода

- Разделитель CSV: `;`
- Разделитель дробной части: `,`
- Даты: `DD.MM.YYYY`
- Проценты: `+4,500%`, `-3,200%`