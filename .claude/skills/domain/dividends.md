# Domain skill: Дивиденды

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [market-analytics/r01](../../../spec/contracts/market-analytics/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-05-14_

## Суть домена
Загрузка и хранение дивидендных данных российских акций. Парсинг с smart-lab.ru, хранение в PostgreSQL.

## Ключевые сущности

### Dividend (сущность БД)
```go
type Dividend struct {
    ID          int64     // ID записи
    Ticker      string    // Тикер акции (SBER, GAZP, LKOH)
    Name        string    // Название компании
    Date        time.Time // Дата дивиденда
    ExDate      time.Time // Дата закрытия реестра
    Amount      float64   // Сумма дивиденда на акцию (руб)
    AmountUSD   float64   // Сумма в USD
    Profit      float64   // Доходность (Amount / PriceAtExDate * 100%)
    PriceAtExDate float64 // Цена на дату ex-date
    Currency    string    // Валюта (RUB, USD)
    Period      string    // Период (Q1, Q2, Q3, Q4, FY)
    CreatedAt   time.Time // Дата создания записи
    UpdatedAt   time.Time // Дата обновления записи
}
```

### DividendFilter (фильтр для запросов)
```go
type DividendFilter struct {
    Tickers []string    // Фильтр по тикерам
    DateFrom time.Time // Начало периода
    DateTo   time.Time // Конец периода
    ExDates  bool      // Включать ex-dates
}
```

### DividendStore (интерфейс хранилища)
```go
type DividendStore interface {
    Create(ctx context.Context, d *Dividend) error
    FindBy(ctx context.Context, f DividendFilter) ([]*store.Dividend, error)
    FindByTickers(ctx context.Context, tickers []string) ([]*store.Dividend, error)
    Upsert(ctx context.Context, d *Dividend) error
}
```

### Loader (загрузчик)
```go
type Loader interface {
    Load(ctx context.Context, tickers []string) ([]*Dividend, error)
}
```

### Parser (парсер)
```go
type Parser interface {
    Parse(html []byte) ([]*Dividend, error)
}
```

### Mock-и (тестирование)
```go
// Loader mock — генерируется через mockgen
type MockLoader struct {
    ctrl     *gomock.Controller
    // Load(ctx context.Context, year int) (io.Reader, error)
}

// Parser mock — генерируется через mockgen
type MockDividendParser struct {
    ctrl     *gomock.Controller
    // Parse(r io.Reader) ([]*ParsedDividend, error)
}
```

## Источник данных
- **URL**: https://smart-lab.ru/dividends/
- **Глубина**: 7 лет
- **Парсинг**: HTML-таблица дивидендов
- **Retry**: экспоненциальный backoff при ошибках (1с, 2с, 4с, max 3 попытки)

## Где живёт код

| Компонент | Файл |
|-----------|------|
| Сущность | internal/store/dividend.go |
| Store | internal/store/dividend_store.go |
| Store mock | internal/store/mocks/dividend_store_mock.go |
| Planner | internal/dividend/planner/planner.go |
| Loader | internal/dividend/planner/loader.go |
| Loader mock | internal/dividend/planner/mocks/loader_mock.go |
| Parser | internal/dividend/planner/parser.go |
| Parser mock | internal/dividend/planner/mocks/parser_mock.go |
| TUI screen | internal/console/dividends/screen.go |
| Тесты | internal/dividend/planner/*_test.go |

## Архитектура

```
Console (TUI)
    ↓
Planner (оркестратор)
    ↓
Loader → HTTP GET smart-lab.ru/dividends/
    ↓
Parser → HTML → []Dividend
    ↓
DividendStore → PostgreSQL (upsert)
```

## Детали реализации

### Loader
- HTTP GET с ретраем при ошибках
- Экспоненциальный backoff: 1с → 2с → 4с
- Max 3 попытки
- User-Agent: "Mozilla/5.0 (compatible; FinamDownloader/1.0)"
- Фильтрация по тикерам: добавляет `&symbol=` к URL

### Parser
- Использует goquery для парсинга HTML
- Ожидает таблицу с классом "simple-little-table"
- Колонки: Дата, Тикер, Название, Размер дивиденда, Доходность, Дата закрытия реестра, Период
- Преобразует даты в формат DD.MM.YYYY

### Planner
- Принимает список тикеров для фильтрации
- Если тикеры не переданы — загружает все дивиденды
- Вычисляет Profit: (Amount / PriceAtExDate) * 100%
- Использует PriceCandle.Store для получения цен на дату ex-date

### DividendStore (PostgreSQL)
- Таблица: `dividends` (создаётся миграцией)
- Upsert: вставляет или обновляет по уникальному ключу (ticker, date)
- Индексы: ticker, date, created_at

## Использование

### Через TUI (консольное приложение)
```bash
go run cmd/app/matador/main.go
# Выбрать "Загрузка дивидендов" в меню
```

### Программно
```go
// Создание store
store := NewDividendStore(db)

// Создание loader
loader := planner.NewLoader(httpClient, "https://smart-lab.ru/dividends/")

// Создание parser
parser := parser.NewParser()

// Создание planner
p := planner.NewPlanner(loader, parser, store, priceStore)

// Загрузка дивидендов для конкретных тикеров
dividends, err := p.Run(ctx, []string{"SBER", "GAZP", "LKOH"})
if err != nil {
    return err
}

// Загрузка всех дивидендов
allDividends, err := p.Run(ctx, nil)
```

### Получение дивидендов из БД
```go
filter := store.DividendFilter{
    Tickers:  []string{"SBER", "GAZP"},
    DateFrom: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
    DateTo:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
}

dividends, err := store.FindBy(ctx, filter)
```

## Грабли
- При парсинге возможны ошибки, если изменится HTML на smart-lab.ru
- Если не удаётся получить цену на ex-date — Profit не рассчитывается (0)
- HTTP ошибки логируются, но не прерывают выполнение
- Дубликаты: upsert по (ticker, date) предотвращает дублирование