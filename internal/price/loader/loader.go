package loader

import (
	"context"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/debug"
	"github.com/victor-diditskiy/finam-downloader/internal/price/candle_calculator"
	"github.com/victor-diditskiy/finam-downloader/internal/price/candle_num_calculator"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"

	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
)

// PriceProvider интерфейс для получения 1m цен
type PriceProvider interface {
	Get1MPrices(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType) ([]*store.PriceCandle, error)
	Get1MPricesWithProgress(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType, loadedDates map[string]bool) <-chan provider.ProviderUpdate
}

// LoaderStage represents the stage of loading
type LoaderStage int

const (
	StageWaiting LoaderStage = iota
	StageDownloadingPrices
	StageCalculatingCandles
	StageCalculatingCandleNum
	StageDone
	StageError
)

// String returns string representation of LoaderStage
func (s LoaderStage) String() string {
	switch s {
	case StageWaiting:
		return "Waiting"
	case StageDownloadingPrices:
		return "DownloadingPrices"
	case StageCalculatingCandles:
		return "CalculatingCandles"
	case StageCalculatingCandleNum:
		return "CalculatingCandleNum"
	case StageDone:
		return "Done"
	case StageError:
		return "Error"
	default:
		return "Unknown"
	}
}

// LoaderProgress contains progress information for a ticker
type LoaderProgress struct {
	Ticker        string
	Stage         LoaderStage
	Progress      int // 0-100
	TotalDays     int
	LoadedDays    int
	LoadedCandles int   // кол-во загруженных свечей 1m
	RequestCount  int   // кол-во HTTP-запросов (включая retry)
	SkippedDays   int   // кол-во пропущенных дней (уже загружены)
	Error         error
}

// LoaderError contains error information
type LoaderError struct {
	Ticker string
	Error  error
}

// Loader interface for loading prices (as per requirements_loader.md)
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

// PriceLoader implements Loader interface
type PriceLoader struct {
	securitiesStore    store.SecuritiesStoreInterface
	priceCandleStore   store.PriceCandleStore
	provider           PriceProvider
	calculator         candle_num_calculator.CandleNumCalculator
	securityType       exporter.SecurityType
	progressCh         chan LoaderProgress
	lastLoadedDate     time.Time
	lastCandles1mCount int
	loaderErrors       []LoaderError
	mu                 sync.RWMutex
	savingPriceMu      sync.Mutex // мьютекс для блокировки сохранения цен в БД
	loadedDatesMu      sync.Mutex // мьютекс для блокировки запроса загруженных дат из БД
}

// NewLoader creates a new PriceLoader
func NewLoader(securitiesStore store.SecuritiesStoreInterface, priceCandleStore store.PriceCandleStore, priceProvider PriceProvider, securityType exporter.SecurityType) *PriceLoader {
	return &PriceLoader{
		securitiesStore:  securitiesStore,
		priceCandleStore: priceCandleStore,
		provider:         priceProvider,
		calculator:       candle_num_calculator.New(),
		securityType:     securityType,
		progressCh:       make(chan LoaderProgress, 100),
	}
}

// Progress returns the progress channel
func (l *PriceLoader) Progress() <-chan LoaderProgress {
	return l.progressCh
}

// LastLoadedDate returns the date of the last successful load
func (l *PriceLoader) LastLoadedDate(ctx context.Context) (time.Time, error) {
	date, err := l.priceCandleStore.GetPriceMaxDate(ctx)
	if err != nil {
		return time.Time{}, errors.Wrap(err, "failed to get last loaded date")
	}
	if date == nil {
		return time.Time{}, errors.New("no previous load data")
	}
	l.mu.Lock()
	l.lastLoadedDate = *date
	l.mu.Unlock()
	return *date, nil
}

// LastCandles1mCount returns the count of last loaded 1m candles
func (l *PriceLoader) LastCandles1mCount() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.lastCandles1mCount
}

// Errors returns the list of errors that occurred during loading
func (l *PriceLoader) Errors() []LoaderError {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.loaderErrors
}

// Load запускает загрузку для указанных тикеров и диапазона дат
func (l *PriceLoader) Load(ctx context.Context, tickers []string, from, to time.Time) error {
	// Reset state with mutex
	l.mu.Lock()
	l.loaderErrors = nil
	l.lastCandles1mCount = 0
	l.mu.Unlock()

	// Validate date range
	if from.After(to) {
		return errors.New("from date must be before to date")
	}

	// Process all tickers in parallel
	var wg sync.WaitGroup
	resultChans := make([]chan LoaderProgress, len(tickers))

	savePriceWG := sync.WaitGroup{}
	savePriceCh := make(chan []store.PriceCandle)
	savePriceCtx, savePriceCtxCancel := context.WithCancel(ctx)

	progressChan := make(chan LoaderProgress)
	go func() {
		savePriceWG.Add(1)
		defer savePriceWG.Done()

		l.startSavingPrices(savePriceCtx, savePriceCh, progressChan)
		close(progressChan)
	}()

	savingProgressCtx, savingProgressCtxCancel := context.WithCancel(ctx)
	go func() {
		defer savingProgressCtxCancel()
		for progress := range progressChan {
			l.progressCh <- progress
		}
	}()

	for i, ticker := range tickers {
		resultChans[i] = make(chan LoaderProgress)
		wg.Add(1)

		go func(t string, ch chan LoaderProgress) {
			defer wg.Done()
			defer close(ch)

			l.loadTicker(ctx, t, from, to, savePriceCh, ch)
		}(ticker, resultChans[i])
	}

	// Forward results to main progress channel - fan-in pattern
	// Each ticker gets its own goroutine to avoid blocking on slow tickers
	var fw sync.WaitGroup
	for _, ch := range resultChans {
		fw.Add(1)
		go func(resultCh chan LoaderProgress) {
			defer fw.Done()
			for progress := range resultCh {
				if debug.IsEnabled() {
					debug.Log("Loader: Passing progress to console app: Ticker=%s, Progress=%d, Stage=%s",
						progress.Ticker, progress.Progress, progress.Stage)
				}
				l.progressCh <- progress
			}
		}(ch)
	}
	// Wait for all forwarders to complete and close progress channel
	go func() {
		fw.Wait()

		close(savePriceCh)
		// завершаем контекст сохранения цен
		savePriceCtxCancel()
		// ожидаем завершения горутины сохранения цен
		savePriceWG.Wait()

		// ожиденм завершения горутины ожидания прогресса сохранения цен
		<-savingProgressCtx.Done()

		close(l.progressCh)
	}()

	return nil
}

// loadTicker loads prices for a single ticker
//
// Логика работы для одного тикера:
//
// 1. Загружает минутные цены через provider.Get1MPricesWithProgress():
//   - Цены приходят батчами за каждый день
//   - Каждый батч обрабатывается сразу: рассчитываются свечи всех таймфреймов,
//     для каждого таймфрейма вызывается calculator.Calculate()
//   - Результаты сохраняются в БД сразу после обработки дня
//
// 2. Отправляет статус StageDone с информацией о загрузке
//
// Каждый тикер загружается в отдельной горутине.
// При ошибке на любом этапе отправляется статус StageError,
// ошибка сохраняется в l.loaderErrors, загрузка остальных тикеров продолжается.
func (l *PriceLoader) loadTicker(savePriceCtx context.Context, ticker string, from, to time.Time, priceSavingCh chan []store.PriceCandle, progressCh chan LoaderProgress) {
	// Step 1: Download 1m prices
	// Debug: логируем начало загрузки
	if debug.IsEnabled() {
		debug.Log("Loader: Starting load for ticker: %s, from: %v to: %v", ticker, from, to)
	}

	progressCh <- LoaderProgress{
		Ticker:        ticker,
		Stage:         StageDownloadingPrices,
		Progress:      0,
		TotalDays:     0,
		LoadedDays:    0,
		LoadedCandles: 0,
		RequestCount:  0,
		SkippedDays:   0,
	}

	// Получаем список загруженных дат с мьютексом для избежания гонок
	var loadedDates map[string]bool
	l.loadedDatesMu.Lock()
	if l.priceCandleStore != nil {
		dates, err := l.priceCandleStore.GetUniqueDatesFromPriceCandlesByTicker(savePriceCtx, ticker, store.Timeframe1m)
		if err != nil {
			l.loadedDatesMu.Unlock()
			progressCh <- LoaderProgress{
				Ticker:        ticker,
				Stage:         StageError,
				Progress:      100,
				TotalDays:     0,
				LoadedDays:    0,
				LoadedCandles: 0,
				RequestCount:  0,
				SkippedDays:   0,
				Error:         errors.Wrap(err, "failed to get existing dates"),
			}
			l.mu.Lock()
			l.loaderErrors = append(l.loaderErrors, LoaderError{
				Ticker: ticker,
				Error:  errors.Wrap(err, "failed to get existing dates"),
			})
			l.mu.Unlock()
			return
		}
		loadedDates = make(map[string]bool)
		for _, d := range dates {
			loadedDates[d.Format(time.DateOnly)] = true
		}
	}
	l.loadedDatesMu.Unlock()

	// Получаем канал обновлений от провайдера
	updateCh := l.provider.Get1MPricesWithProgress(savePriceCtx, ticker, from, to, l.securityType, loadedDates)

	savedDays := 0
	savedCandles := 0

	// Обрабатываем обновления батчами (по одному дню)
	for update := range updateCh {
		if update.Error != nil {
			progressCh <- LoaderProgress{
				Ticker:        ticker,
				Stage:         StageError,
				Progress:      100,
				TotalDays:     0,
				LoadedDays:    0,
				LoadedCandles: 0,
				RequestCount:  0,
				SkippedDays:   0,
				Error:         errors.Wrap(update.Error, "failed to download prices"),
			}
			l.mu.Lock()
			l.loaderErrors = append(l.loaderErrors, LoaderError{
				Ticker: ticker,
				Error:  errors.Wrap(update.Error, "failed to download prices"),
			})
			l.mu.Unlock()
			return
		}

		// Пропускаем если нет цен в батче, но отправляем прогресс
		if len(update.Candles) == 0 {
			if update.Progress != nil {
				progressCh <- LoaderProgress{
					Ticker:        ticker,
					Stage:         StageDownloadingPrices,
					Progress:      update.Progress.Progress,
					TotalDays:     0,
					LoadedDays:    savedDays,
					LoadedCandles: savedCandles,
					RequestCount:  update.Progress.RequestsMade,
					SkippedDays:   update.Progress.SkippedDays,
				}
			}
			continue
		}

		// Если дата изменилась и есть предыдущий день - обрабатываем его
		var currentDate string
		if update.Progress != nil {
			currentDate = update.Progress.CurrentDate
			progress := LoaderProgress{
				Ticker:       ticker,
				Stage:        StageDownloadingPrices,
				Progress:     update.Progress.Progress,
				TotalDays:    update.Progress.TotalDays,
				LoadedDays:   update.Progress.ProcessedDays,
				RequestCount: update.Progress.RequestsMade,
				SkippedDays:  update.Progress.SkippedDays,
			}
			// Debug: логируем отправку прогресса
			if debug.IsEnabled() {
				debug.Log("Loader: Sending progress: Ticker=%s, Progress=%d, Stage=%s, Requests=%d, Skipped=%d",
					ticker, progress.Progress, progress.Stage, progress.RequestCount, progress.SkippedDays)
			}
			savedDays = update.Progress.ProcessedDays
			progressCh <- progress
		}

		// Debug: логирование кол-ва полученных цен за итерацию
		if debug.IsEnabled() {
			debug.Log("Loader: Ticker: %s, Date: %s, Prices count: %d",
				ticker, currentDate, len(update.Candles))
		}

		// Конвертируем цены батча в срез для калькулятора
		var prices []store.PriceCandle
		for _, p := range update.Candles {
			prices = append(prices, *p)
		}

		if len(prices) == 0 {
			continue
		}

		savedCandles += len(prices)
		priceSavingCh <- prices

		var dayCandles []store.PriceCandle
		// Step 2: Рассчитываем свечи для всех таймфреймов и сохраняем в БД
		// Рассчитываем и сохраняем для каждого таймфрейма
		for _, tf := range store.AllTimeframes {
			var candles []store.PriceCandle
			var err error

			if tf != store.Timeframe1m {
				// Рассчитываем из 1m цен
				candles, err = candle_calculator.CalculateCandlesForTimeframe(savePriceCtx, prices, tf)
				if err != nil {
					progressCh <- LoaderProgress{
						Ticker:        ticker,
						Stage:         StageError,
						Progress:      100,
						TotalDays:     0,
						LoadedDays:    savedDays,
						LoadedCandles: savedCandles,
						RequestCount:  0,
						SkippedDays:   0,
						Error:         errors.Wrap(err, "failed to calculate candles"),
					}
					l.mu.Lock()
					l.loaderErrors = append(l.loaderErrors, LoaderError{
						Ticker: ticker,
						Error:  errors.Wrap(err, "failed to calculate candles"),
					})
					l.mu.Unlock()
					return
				}
				l.calculator.Calculate(candles)
				dayCandles = append(dayCandles, candles...)
			}

		}

		priceSavingCh <- dayCandles

		// Обновляем счётчик 1m свечей
		l.mu.Lock()
		l.lastCandles1mCount += len(prices)
		l.mu.Unlock()
	}

	// Проверяем, была ли хоть какая-то загрузка
	if savedDays == 0 {
		// Нет данных — это не ошибка, показываем как завершённое с 0 свечей
		progressCh <- LoaderProgress{
			Ticker:        ticker,
			Stage:         StageDone,
			Progress:      100,
			TotalDays:     0,
			LoadedDays:    savedDays,
			LoadedCandles: savedCandles,
			RequestCount:  0,
			SkippedDays:   0,
			Error:         nil,
		}
		return
	}

	// Done
	progressCh <- LoaderProgress{
		Ticker:        ticker,
		Stage:         StageDone,
		Progress:      100,
		TotalDays:     0,
		LoadedDays:    savedDays,
		LoadedCandles: savedCandles,
		RequestCount:  0,
		SkippedDays:   0,
		Error:         nil,
	}
}

func (l *PriceLoader) startSavingPrices(ctx context.Context, priceCh chan []store.PriceCandle, progressCh chan LoaderProgress) {
	localCtx := context.Background()

	var pricesBatch []store.PriceCandle

	for prices := range priceCh {
		pricesBatch = append(pricesBatch, prices...)

		if len(pricesBatch) > 1_000 {
			err := l.savePrices(ctx, pricesBatch)
			// TODO: err handling
			if err != nil {
				progressCh <- LoaderProgress{
					Ticker:       pricesBatch[0].Ticker,
					Stage:        StageError,
					Progress:     100,
					TotalDays:    0,
					RequestCount: 0,
					SkippedDays:  0,
					Error:        errors.Wrap(err, "failed to save candles"),
				}
				l.mu.Lock()
				l.loaderErrors = append(l.loaderErrors, LoaderError{
					Ticker: pricesBatch[0].Ticker,
					Error:  errors.Wrap(err, "failed to save candles"),
				})
				l.mu.Unlock()
				return
			}

			pricesBatch = []store.PriceCandle{}
		}
	}

	<-ctx.Done()

	if len(pricesBatch) == 0 {
		return
	}

	err := l.savePrices(localCtx, pricesBatch)
	// TODO: err handling
	if err != nil {
		progressCh <- LoaderProgress{
			Ticker:       pricesBatch[0].Ticker,
			Stage:        StageError,
			Progress:     100,
			TotalDays:    0,
			RequestCount: 0,
			SkippedDays:  0,
			Error:        errors.Wrap(err, "failed to save candles"),
		}
		l.mu.Lock()
		l.loaderErrors = append(l.loaderErrors, LoaderError{
			Ticker: pricesBatch[0].Ticker,
			Error:  errors.Wrap(err, "failed to save candles"),
		})
		l.mu.Unlock()
		return
	}
}

func (l *PriceLoader) savePrices(ctx context.Context, prices []store.PriceCandle) error {
	err := l.priceCandleStore.AddBatchIgnoreDuplicates(ctx, prices)
	if err != nil {
		return errors.Wrap(err, "failed to save prices")
	}

	return nil
}
