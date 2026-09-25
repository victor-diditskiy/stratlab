# Требования: Loader цен (t-5.console-price-loader)

## Резюме

Внутренний компонент для загрузки и расчёта ценовых свечей. Не зависит от UI.

## Уточнения

[Q]: Какие таймфреймы загружать?
[A]: Все 5 таймфреймов: 1m, 5m, 15m, 1h, 1d

[Q]: Сколько тикеров обрабатывать параллельно?
[A]: Все тикеры одновременно

[Q]: Сохранять ли минутные свечи (1m) в БД?
[A]: Минутные цены из API (t-1) НЕ сохранять в БД, использовать только для расчёта. Но рассчитанные из них свечи 1m (t-2) СОХРАНИТЬ в БД вместе с остальными таймфреймами.

[Q]: Какие рассчитанные свечи сохранять в БД?
[A]: Все 5 таймфреймов: 1m, 5m, 15m, 1h, 1d

[Q]: Как поступать при ошибке загрузки конкретного тикера?
[A]: Пропускать тикер с ошибкой, продолжать загрузку остальных

[Q]: Если данные за выбранный период уже есть в БД?
[A]: Пропускать существующие данные

[Q]: Как считать прогресс загрузки одного тикера?
[A]: По дням: 1% = 1 день из диапазона

## Интерфейс

```go
type Loader interface {
    // Load запускает загрузку для указанных тикеров и диапазона дат
    Load(ctx context.Context, tickers []string, from, to time.Time) error
    // Progress возвращает канал для получения обновлений прогресса
    Progress() <-chan LoaderProgress
    // LastLoadedDate возвращает дату последней загрузки
    LastLoadedDate(ctx context.Context) (time.Time, error)
    // LastCandles1mCount возвращает кол-во загруженных свечей 1m
    LastCandles1mCount() int
    // Errors возвращает список ошибок при загрузке
    Errors() []LoaderError
}

type LoaderProgress struct {
    Ticker     string
    Stage      LoaderStage // Waiting, DownloadingPrices, CalculatingCandles, CalculatingCandleNum, Done, Error
    Progress   int         // 0-100, по дням
    TotalDays  int         // общее кол-во дней в диапазоне
    LoadedDays int         // сколько дней уже загружено
    Error      error
}

type LoaderError struct {
    Ticker string
    Error  error
}

type LoaderStage int
const (
    StageWaiting LoaderStage = iota
    StageDownloadingPrices
    StageCalculatingCandles
    StageCalculatingCandleNum
    StageDone
    StageError
)
```

## Зависимости от store

Loader использует store напрямую, без промежуточного Repository:

- `SecuritiesStore.GetSecurities(ctx, "shares")` — получение списка тикеров
- `PriceCandleStore.GetPriceMaxDate(ctx)` — получение последней загруженной даты
- `PriceCandleStore.AddBatchIgnoreDuplicates(ctx, candles)` — сохранение свечей с пропуском дубликатов

## Требования к реализации

1. **Параллельная загрузка**
   - Все тикеры обрабатываются параллельно (goroutines)
   - Каждый тикер независим друг от друга

2. **Процесс загрузки тикера**
   - t-1: получить минутные цены (provider), НЕ сохранять в БД
   - t-2: рассчитать свечи для всех 5 таймфреймов (1m, 5m, 15m, 1h, 1d), сохранить ВСЕ в БД
   - t-3: рассчитать номера свечей внутри дня для сохранённых свечей

3. **Обработка ошибок**
   - При ошибке тикера: сохранить в список ошибок, продолжить остальные
   - Loader должен продолжать работу, пока не завершатся все тикеры или не отменится через контекст

4. **Прогресс**
   - Публиковать прогресс в канал при каждом изменении статуса
   - Прогресс тикера = (кол-во обработанных дней / общее кол-во дней) * 100
   - Контекст используется для отмены

5. **Пропуск существующих данных**
   - При сохранении свечей использовать `PriceCandleStore.AddBatchIgnoreDuplicates` (INSERT с ON CONFLICT DO NOTHING)

## Область изменений

- `internal/price/loader/loader.go` — реализация loader
- Зависимости: t-1 (provider), t-2 (candle_calculator), t-3 (candle_num_calculator), store