package momentum

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// MomentumCalculatorInterface определяет интерфейс калькулятора momentum
//
//go:generate mockgen -destination=mocks/momentum_calculator_mock.go -package=mocks -source=$GOFILE
type MomentumCalculatorInterface interface {
	CalculateMomentum(ctx context.Context) (MomentumStatistic, error)
}

// MomentumCalculator рассчитывает momentum-коэффициенты на основе SMA
type MomentumCalculator struct {
	smaStore        *store.SMAStore
	securitiesStore store.SecuritiesStoreInterface
	momentumStore   store.MomentumStoreInterface
}

// NewMomentumCalculator создаёт новый калькулятор momentum
func NewMomentumCalculator(smaStore *store.SMAStore, securitiesStore store.SecuritiesStoreInterface, momentumStore store.MomentumStoreInterface) *MomentumCalculator {
	return &MomentumCalculator{
		smaStore:        smaStore,
		securitiesStore: securitiesStore,
		momentumStore:   momentumStore,
	}
}

// CalculateMomentum рассчитывает momentum для всех тикеров
func (c *MomentumCalculator) CalculateMomentum(ctx context.Context) (MomentumStatistic, error) {
	startTime := time.Now()

	// Получаем все тикеры, у которых есть SMA
	securities, err := c.securitiesStore.GetSecurities(ctx, "Акции")
	if err != nil {
		return MomentumStatistic{}, errors.Wrap(err, "failed to get securities")
	}

	var tickers []string
	for _, s := range securities {
		tickers = append(tickers, s.TradeCode)
	}

	if len(tickers) == 0 {
		return MomentumStatistic{
			TickersCount:  0,
			MomentumCount: 0,
			Duration:      time.Since(startTime),
		}, nil
	}

	var (
		wg            sync.WaitGroup
		mu            sync.Mutex
		momentumCount int
		tickerErrs    []TickerError
	)

	tickerChan := make(chan string, len(tickers))
	for _, ticker := range tickers {
		tickerChan <- ticker
	}
	close(tickerChan)

	workerCount := 2
	if len(tickers) < workerCount {
		workerCount = len(tickers)
	}

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ticker := range tickerChan {
				count, err := c.calculateForTicker(ctx, ticker)
				if err != nil {
					mu.Lock()
					tickerErrs = append(tickerErrs, TickerError{Ticker: ticker, Error: err})
					mu.Unlock()
					continue
				}
				mu.Lock()
				momentumCount += count
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	println(fmt.Sprintf("momentums calculated"))

	return MomentumStatistic{
		TickersCount:  len(tickers) - len(tickerErrs),
		MomentumCount: momentumCount,
		Duration:      time.Since(startTime),
		Errors:        tickerErrs,
	}, nil
}

// calculateForTicker рассчитывает momentum для одного тикера
func (c *MomentumCalculator) calculateForTicker(ctx context.Context, ticker string) (int, error) {
	// Получаем SMA данные для тикера
	smaData, err := c.smaStore.GetSMAByTicker(ctx, ticker)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to get SMA for ticker %s", ticker)
	}

	if len(smaData) == 0 {
		return 0, nil
	}

	// Группируем SMA по датам
	smaByDate := groupSMAByDate(smaData)

	// Рассчитываем momentum для каждой даты
	momentums, err := calculateMomentumForDates(ticker, smaByDate)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to calculate momentum for ticker %s", ticker)
	}

	if len(momentums) == 0 {
		return 0, nil
	}

	// Сохраняем в БД
	if err := c.momentumStore.SaveMomentumBatch(ctx, momentums); err != nil {
		return 0, errors.Wrapf(err, "failed to save momentum for ticker %s", ticker)
	}

	return len(momentums), nil
}

// groupSMAByDate группирует SMA записи по дате, возвращая date -> period -> value
func groupSMAByDate(smaData []store.Sma) map[string]map[int]float64 {
	result := make(map[string]map[int]float64)
	for _, sma := range smaData {
		if result[sma.Date] == nil {
			result[sma.Date] = make(map[int]float64)
		}
		result[sma.Date][int(sma.Period)] = sma.Value
	}
	return result
}

// calculateMomentumForDates рассчитывает momentum для всех дат
func calculateMomentumForDates(ticker string, smaByDate map[string]map[int]float64) ([]store.Momentum, error) {
	var momentums []store.Momentum

	// Для каждой даты проверяем наличие обоих SMA в паре
	for date, periods := range smaByDate {
		for _, pair := range MomentumPairs {
			shortPeriod := pair[0]
			longPeriod := pair[1]

			shortVal, hasShort := periods[shortPeriod]
			longVal, hasLong := periods[longPeriod]

			if !hasShort || !hasLong {
				continue
			}

			if longVal == 0 {
				continue
			}

			momentumValue := (shortVal - longVal) / longVal * 100

			// Парсим дату (может быть в формате "2024-01-01" или "2024-01-01T00:00:00Z")
			var dt time.Time
			var parseErr error
			if strings.Contains(date, "T") {
				dt, parseErr = time.Parse(time.RFC3339, date)
			} else {
				dt, parseErr = time.Parse("2006-01-02", date)
			}
			if parseErr != nil {
				return nil, errors.Wrapf(parseErr, "failed to parse date: %s", date)
			}
			// Нормализуем к 00:00:00 UTC
			dateStr := dt.Format(time.DateOnly)

			momentums = append(momentums, store.Momentum{
				Ticker:   ticker,
				Datetime: dt,
				Date:     dateStr,
				Ratio:    store.MomentumRatio(fmt.Sprintf("%d/%d", shortPeriod, longPeriod)),
				Value:    momentumValue,
			})
		}
	}

	return momentums, nil
}

// TickerError представляет ошибку при обработке тикера
type TickerError struct {
	Ticker string
	Error  error
}

// MomentumStatistic содержит статистику расчёта momentum
type MomentumStatistic struct {
	TickersCount  int
	MomentumCount int
	Duration      time.Duration
	Errors        []TickerError
}
