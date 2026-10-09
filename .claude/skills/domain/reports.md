# Domain skill: Компонент отчётов trading system

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [report-metrics/r01](../../../spec/contracts/report-metrics/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-10-08_

## Суть домена
Расчёт и выдача отчётов trading system: canonical metric calculators, атомарная публикация, API projections и CSV.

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

Конфиги отчётов и context собираются в `internal/trading_system/metrics_config.go` и
`internal/trading_system/report_context.go`; не создавай отдельный контекст для CSV/API.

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

## Формат имён файлов
V1: `{name}_{YYYY-MM-DD}T{HH-MM-SS}Z.csv`
V2: `{YYYY-MM-DD HH-MM-SZ}_{type}.csv`

## Контракт метрик t67-v1

- Доли хранятся как fractions (`0.5` = 50%); NULL — unknown, explicit zero остаётся известным нулём.
- General/capital/deal facts и execution context публикуются общей транзакцией через report Publisher.
- Метрики риска требуют одного сохранённого calendar/context; неизвестные входы не заменяются нулём.
- Daily MFE/MAE в facts остаются денежными величинами; UI рассчитывает долю от InPrice, CSV следует
  контрактному output formatter.
- Формулы, единицы, aliases, reasons и compatibility policy: [report metrics contract](../../../docs/trading_system/report-metrics-contract.md).
- Порядок обслуживания, bounded normalization и DOWN restrictions: [rollout runbook](../../../docs/trading_system/report-metrics-rollout.md).

## Формат вывода

- Разделитель CSV: `;`
- Разделитель дробной части: `,`
- Даты: `DD.MM.YYYY`
- Проценты: `+4,500%`, `-3,200%`
