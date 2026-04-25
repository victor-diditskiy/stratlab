# Ограничения: Интерактивное консольное приложение для загрузки цен (t-5.console-price-loader)

## Базис (из skills, не переопределяется)

- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Store → .claude/skills/domain/store.md
- Finam → .claude/skills/domain/finam.md
- Momentum → .claude/skills/domain/momentum.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

- **ОБЯЗАН**: `cmd/app/price_loader/main.go` — точка входа приложения
- **ОБЯЗАН**: `internal/console/price_loader/` — UI на BubbleTea
  - `model.go` — состояние приложения
  - `screens.go` — экраны (tickers, dates, progress, result)
- **ОБЯЗАН**: `internal/price/loader/loader.go` — загрузчик цен
- **ОБЯЗАН**: `internal/price/loader/repository.go` — работа с БД для loader

### Контракт Loader

```go
// Loader загружает цены и рассчитывает свечи
type Loader interface {
    LoadPrices(ctx context.Context, tickers []string, from, to time.Time) (*LoadResult, error)
}

// LoadResult результат загрузки
type LoadResult struct {
    ProcessedTickers int
    ProcessedDays    int
    LoadedCandles    int
    Errors           map[string]error // ticker -> error
}
```

### Контракт Repository (для loader)

```go
// TickerRepository получение тикеров
type TickerRepository interface {
    GetAllTickers(ctx context.Context) ([]string, error)
}

// PriceCandleRepository получение/сохранение свечей
type PriceCandleRepository interface {
    GetMaxDate(ctx context.Context) (*time.Time, error)
    SaveCandles(ctx context.Context, candles []PriceCandle) error
}
```

### Контракт UI (BubbleTea)

```go
// State приложения
type State struct {
    Screen        Screen // tickers, dates, progress, result
    SelectedTickers []string
    From, To      *time.Time
    LastLoadDate  *time.Time
    Progress      map[string]TickerProgress
    Result        *LoadResult
    Error         string
}

// TickerProgress прогресс по тикеру
type TickerProgress struct {
    Status   Status // Waiting, DownloadingPrices, CalculatingCandles, CalculatingCandleNum, Done, Error
    Progress int    // 0-100
    Error    string
}
```

### Компоненты

- **Screen: Tickers** — экран выбора тикеров (все/вручную)
- **Screen: Dates** — экран выбора диапазона (по умолчанию/ручной)
- **Screen: Progress** — экран прогресса загрузки
- **Screen: Result** — экран результата

### Тестирование

- **ОБЯЗАН**: Unit-тесты для loader → AC-HAPPY.LOAD.1-5, AC-EDGE.LOAD.1-4
- **ОБЯЗАН**: Unit-тесты для repository → AC-HAPPY.REPO.1-2

## Область изменений

- **Создать**: `cmd/app/price_loader/`, `internal/console/price_loader/`, `internal/price/loader/`
- **Использовать**: t-1 (finam provider), t-2 (calc-price-candles), t-3 (calculate-price-candle-num)
- **Не трогать**: Другие компоненты price, store

## Зависимости

- `github.com/charmbracelet/bubbletea` — UI
- `github.com/charmbracelet/bubbles` — компоненты UI (textinput, checkbox)
- Существующие: store, finam, price (t-1, t-2, t-3)