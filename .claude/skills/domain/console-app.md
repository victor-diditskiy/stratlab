# Domain skill: Консольное приложение (console-app)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [user-interfaces/r01](../../../spec/contracts/user-interfaces/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-09-12_

## Суть домена
Интерактивное TUI-приложение на BubbleTea (точка входа `cmd/app/matador`). Кроме загрузки цен
акций с MOEX/Finam теперь объединяет и другие экраны: SMA, дивиденды, секции меню
(`internal/console/{menu,matador,sma,dividends,momentum,trading_systems,common}`).
При переезде экранов загрузки цен из `internal/console/price_loader` они теперь живут в `matador`.

## Ключевые сущности

### Экраны (Screen)
```go
type Screen int
const (
    ScreenTickers          Screen = iota  // Выбор тикеров
    ScreenManualTickers                     // Ручной выбор тикеров
    ScreenDates                             // Выбор диапазона дат
    ScreenManualDates                       // Ручной ввод дат
    ScreenTradingDates                      // Выбор торговых дат
    ScreenPriceLoadingConfirm               // Подтверждение запуска
    ScreenProgress                          // Экран прогресса загрузки
    ScreenResult                            // Экран результата
)
```

### Модель (Model)
```go
type Model struct {
    Screen            Screen
    SelectedTickers   []string
    From, To          *time.Time
    LastLoadDate      *time.Time
    Progress          map[string]TickerProgress
    Loader            *loader.PriceLoader
    // ... экраны
}
```

### Статусы тикеров (Status)
```go
type Status int
const (
    StatusWaiting Status = iota
    StatusDownloadingPrices
    StatusCalculatingCandles
    StatusCalculatingCandleNum
    StatusDone
    StatusError
)
```

## Навигация
```
ScreenTickers → ScreenDates → ScreenPriceLoadingConfirm → ScreenProgress → ScreenResult
      ↓              ↓                    ↓
ScreenManualTickers  ScreenManualDates
```

## Где живёт код
- Экраны загрузки цен (бывший `price_loader`, переехал при рефакторинге консоли T-6/t-14):
  - `internal/console/matador/model.go` (Screen/Model/статусы), `tickers.go`, `manual_tickers.go`,
    `dates.go`, `manual_dates.go`, `trading_dates.go`, `security_type_screen.go`, `progress.go`,
    `result.go`, `confirm.go`
  - Экран SMA: `internal/console/matador/sma_screen.go`
- Меню приложения: `internal/console/menu/`
- Дивиденды (TUI): `internal/console/dividends/screen.go`
- Loader: internal/price/loader/loader.go
- Точка входа: cmd/app/matador/main.go

## Архитектура

### Screen-driven навигация
```go
switch m.Screen {
case ScreenTickers:
    return m.TickerScreen.Update(msg)
case ScreenDates:
    return m.DatesScreen.Update(msg)
// ...
}
```

### Паттерн экрана
Каждый экран реализует:
```go
type Screen interface {
    Update(msg tea.Msg) (tea.Model, tea.Cmd)
    View() string
}
```

### Прогресс
Loader отправляет обновления через канал:
```go
type LoaderProgress struct {
    Ticker        string
    Stage         LoaderStage
    Progress      int // 0-100
    TotalDays     int
    LoadedDays    int
    LoadedCandles int
    Error         error
}
```

## Грабли
- Запуск горутины для загрузки → сразу вернуть `tea.Cmd` для мониторинга прогресса
- Канал прогресса буферизирован (100), иначе deadlock
- ScreenProgress не имеет Update для KeyMsg — только мониторинг через watchProgress
- При отсутствии данных — StageDone с LoadedCandles=0, НЕ StageError
- Тикеры сортировать по алфавиту перед отображением