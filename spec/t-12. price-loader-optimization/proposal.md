# Proposal: Оптимизация загрузчика цен

## Проблема

Текущая реализация загрузчика цен (`internal/price/loader/loader.go`) имеет следующие недостатки:

1. **Нет счетчика запросов**: При загрузке цен выполняются сотни HTTP-запросов к MOEX API, но в статистике загрузки отображается только количество загруженных свечей. Невозможно оценить нагрузку на API и время выполнения.

2. **Нет пропуска загруженных дат**: При повторной загрузке цен (например, при запуске с полным диапазоном дат) система заново запрашивает и сохраняет все данные, включая уже загруженные дни. Это приводит к:
   - Лишним HTTP-запросам к MOEX
   - Бесполезной нагрузке на сеть
   - Замедлению процесса загрузки

## Анализ кода

### Текущий поток загрузки

```
Loader.Load()
  └─> для каждого тикера запускается горутина loadTicker()
        └─> provider.Get1MPricesWithProgress()
              └─> для каждого дня в диапазоне:
                    └─> requestPricesWithRetry() — HTTP-запрос к MOEX
```

### Ключевые файлы

| Файл | Назначение |
|------|------------|
| `internal/price/loader/loader.go` | Основной загрузчик, управляет процессом загрузки |
| `internal/price/provider/provider.go` | MOEX-провайдер, делает HTTP-запросы |
| `internal/store/price_candle_store.go` | Хранение цен в БД |
| `internal/moex/exporter/exporter.go` | Низкоуровневый HTTP-клиент MOEX |

### Существующая статистика

В `LoaderProgress` уже есть:
- `LoadedDays` — количество обработанных дней
- `LoadedCandles` — количество загруженных свечей 1m
- `Stage` — текущая стадия загрузки

## Решение

### 1. Счетчик HTTP-запросов

Добавить поле `RequestCount` и `SkippedDays` в структуру `LoaderProgress`:

```go
type LoaderProgress struct {
    Ticker        string
    Stage         LoaderStage
    Progress      int // 0-100
    TotalDays     int
    LoadedDays    int
    SkippedDays   int // НОВОЕ: количество пропущенных дней (уже были в БД)
    LoadedCandles int
    RequestCount  int // НОВОЕ: количество HTTP-запросов к MOEX
    Error         error
}
```

**Где считать**: В `provider.go`, метод `requestPricesWithRetry()` делает фактические запросы. Нужно добавить счетчик и передавать его через канал обновлений.

**Реализация**:

1. Добавить поле `RequestsMade int` в структуру `ProviderProgress` (provider.go:23-30)
2. Инкрементировать счетчик в каждом вызове `requestPrices()` (provider.go:222)
3. Передавать значение в UI через `ProviderUpdate` и далее в `LoaderProgress`

**Пример вывода статистики**:

```
Ticker: SBER
Stage: DownloadingPrices
Progress: 75%
TotalDays: 30
LoadedDays: 22
SkippedDays: 5   // <-- новое поле: 5 дней уже были в БД
LoadedCandles: 15400
RequestCount: 89  // <-- новое поле
```

### 2. Пропуск уже загруженных дат (в Provider)

Логика пропуска дат находится в `Provider`, а не в `Loader`. Provider при итерации по дням проверяет, есть ли уже данные за этот день в БД, и пропускает такие дни.

**Сущность для проверки**: `PriceCandleStore.GetUniqueDatesFromPriceCandles()` (price_candle_store.go:287) — уже есть метод для получения уникальных дат.

**Реализация**:

1. Передать `PriceCandleStore` в `MoexProvider` при создании
2. В методе `Get1MPricesWithProgress()` перед запросом цен за день:
   - Получить список загруженных дат для тикера: `priceCandleStore.GetUniqueDatesFromPriceCandles()`
   - Проврить, есть ли текущая дата в списке
   - Если дата уже есть — пропустить запрос к MOEX, отправить пустой прогресс с `SkippedDays + 1`
   - Если даты нет — сделать запрос к MOEX

**Алгоритм (в Provider)**:

```
Get1MPricesWithProgress(ctx, ticker, from, to):
1. Получить список загруженных дат: existingDates = priceCandleStore.GetUniqueDates(ticker)
2. Для каждого дня d в диапазоне [from, to]:
   a. Если d ∈ existingDates:
        - SkippedDays++
        - Продолжить (не делаем HTTP-запрос)
   b. Иначе:
        - Сделать HTTP-запрос к MOEX
        - Загрузить цены
```

**Пример вывода при пропуске** (все даты уже загружены):

```
Ticker: SBER
Stage: Done
LoadedDays: 0
SkippedDays: 30       // <-- все 30 дней уже в БД
LoadedCandles: 0
RequestCount: 0       // <-- ни одного запроса
```

**Пример вывода при частичной загрузке**:

```
Ticker: SBER
Stage: Done
LoadedDays: 5
SkippedDays: 25       // <-- 25 дней пропущено
LoadedCandles: 3500
RequestCount: 18      // <-- только 18 запросов вместо 43
```

## Примеры использования

### Сценарий 1: Первая загрузка

```bash
# Загрузка цен за май 2025
./loader --tickers=SBER,GAZP --from=2025-05-01 --to=2025-05-31
```

Результат:
```
Ticker: SBER, Stage: Done, LoadedDays: 21, LoadedCandles: 14700, RequestCount: 42
Ticker: GAZP, Stage: Done, LoadedDays: 21, LoadedCandles: 14650, RequestCount: 42
```

### Сценарий 2: Повторная загрузка (без оптимизации)

```bash
# Загрузка цен за май 2025 (уже загружено)
./loader --tickers=SBER,GAZP --from=2025-05-01 --to=2025-05-31
```

Текущее поведение:
```
Ticker: SBER, Stage: Done, LoadedDays: 21, LoadedCandles: 21 (дубликаты), RequestCount: 42
```

### Сценарий 3: Повторная загрузка (с оптимизацией)

```bash
# Загрузка цен за май 2025 (уже загружено)
./loader --tickers=SBER,GAZP --from=2025-05-01 --to=2025-05-31
```

Ожидаемое поведение:
```
Ticker: SBER, Stage: Skipped, LoadedDays: 0, SkippedDays: 21, RequestCount: 0
```

### Сценарий 4: Догрузка новых данных

```bash
# Загружено по 15 мая, нужно догрузить до 31 мая
./loader --tickers=SBER --from=2025-05-01 --to=2025-05-31
```

Ожидаемое поведение:
```
Ticker: SBER, Stage: Done, LoadedDays: 12, SkippedDays: 9, LoadedCandles: 8400, RequestCount: 24
```

## Влияние на производительность

| Метрика | До | После |
|---------|-----|-------|
| HTTP-запросы (повторная загрузка) | N запросов | 0 запросов |
| Время выполнения (повторная загрузка) | ~30 сек | <1 сек |
| Нагрузка на MOEX API | 100% | 0% |

Где N = количество_дней × количество_тикеров × кол-во_батчей_на_день

## Изменения в консольном приложении

Консольное приложение находится в `internal/console/matador/`.

### 1. ProgressScreen — экран прогресса

**Файл**: `internal/console/matador/progress.go`

**TickerState** — добавить поля:

```go
type TickerState struct {
    Name           string
    Stage          loader.LoaderStage
    Progress       int
    TotalDays      int
    LoadedDays     int
    LoadedCandles  int
    RequestCount   int // НОВОЕ: количество HTTP-запросов
    SkippedDays    int // НОВОЕ: количество пропущенных дней
    Error          error
    lastUpdate     time.Time
}
```

**Update()** — обновление полей:

```go
func (p *ProgressScreen) Update(progress loader.LoaderProgress) {
    // ... существующий код ...
    state.RequestCount = progress.RequestCount
    state.SkippedDays = progress.SkippedDays
}
```

**renderTickerLine()** — отображение:

```go
// Текущее:
candlesInfo = fmt.Sprintf(" (%d свечей, %d дн.)", state.LoadedCandles, state.LoadedDays)

// Новое:
var details []string
if state.LoadedCandles > 0 {
    details = append(details, fmt.Sprintf("%d свечей", state.LoadedCandles))
}
if state.LoadedDays > 0 {
    details = append(details, fmt.Sprintf("%d дн.", state.LoadedDays))
}
if state.SkippedDays > 0 {
    details = append(details, fmt.Sprintf("%d проп.", state.SkippedDays))
}
if state.RequestCount > 0 {
    details = append(details, fmt.Sprintf("%d запр.", state.RequestCount))
}
candlesInfo = fmt.Sprintf(" (%s)", strings.Join(details, ", "))
```

**Пример вывода**:

```
  SBER ████████████████████ 100% Загрузка цен (15400 свечей, 22 дн., 5 проп., 89 запр.)
  GAZP ✓ (14650 свечей, 21 дн.)
```

### 2. ResultScreen — экран результатов

**Файл**: `internal/console/matador/result.go`

**Добавить поля в ResultScreen**:

```go
type ResultScreen struct {
    // ... существующие поля ...
    totalRequestCount int // НОВОЕ: общее количество запросов
    totalSkippedDays  int // НОВОЕ: общее количество пропущенных дней
}
```

**renderStats()** — обновить статистику:

```go
stats := fmt.Sprintf(`
Статистика:
  Успешно: %d/%d (%d%%)
  Ошибки: %d
  Время: %s
  Свечей 1m: %d
  Запросов: %d   // НОВОЕ
  Пропущено дней: %d`, // НОВОЕ
    successCount, r.totalCount, successPercent,
    r.errorCount,
    r.duration.Round(time.Second),
    r.lastCandles1m,
    r.totalRequestCount,  // НОВОЕ
    r.totalSkippedDays,   // НОВОЕ
)
```

**renderTickerDetails()** — детали по тикерам:

```go
// Текущее:
details = fmt.Sprintf(" %s (%d свечей, %d дн.)", ResultItemStyle.Render("✓"), state.LoadedCandles, state.LoadedDays)

// Новое (добавить RequestCount и SkippedDays):
var detailsParts []string
if state.LoadedCandles > 0 {
    detailsParts = append(detailsParts, fmt.Sprintf("%d свечей", state.LoadedCandles))
}
if state.LoadedDays > 0 {
    detailsParts = append(detailsParts, fmt.Sprintf("%d дн.", state.LoadedDays))
}
if state.SkippedDays > 0 {
    detailsParts = append(detailsParts, fmt.Sprintf("%d проп.", state.SkippedDays))
}
if state.RequestCount > 0 {
    detailsParts = append(detailsParts, fmt.Sprintf("%d запр.", state.RequestCount))
}
details = fmt.Sprintf(" %s (%s)", ResultItemStyle.Render("✓"), strings.Join(detailsParts, ", "))
```

**Пример вывода результата**:

```
Загрузка завершена успешно

Статистика:
  Успешно: 2/2 (100%)
  Ошибки: 0
  Время: 45s
  Свечей 1m: 29350
  Запросов: 84
  Пропущено дней: 25

Детали:
  GAZP ✓ (14650 свечей, 21 дн.)
  SBER ✓ (14700 свечей, 22 дн., 5 проп., 89 запр.)
```

### 3. Model — обновление создания ResultScreen

**Файл**: `internal/console/matador/model.go`

При создании ResultScreen передать новые поля:

```go
m.ResultScreen = NewResultScreen(
    p.CompletedCount(),
    p.ErrorCount(),
    len(m.SelectedTickers),
    p.LoaderErrors(),
    p.TickerStates(),
    time.Since(startTime),
    l.LastCandles1mCount(),
    totalRequestCount,  // НОВОЕ
    totalSkippedDays,   // НОВОЕ
)
```

## Non-functional requirements

- **Обратная совместимость**: API загрузчика не меняется, только добавляются новые поля в статистику
- **Потокобезопасность**: Счетчики должны быть защищены мьютексами (уже используются в коде)
- **Обработка ошибок**: При ошибке запроса к БД — логируем и продолжаем загрузку (существующее поведение)