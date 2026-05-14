package provider

import (
	"context"
	"log"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/consts"
	"github.com/victor-diditskiy/finam-downloader/internal/debug"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

const maxRetries = 10

var (
	ErrEmptyTicker      = errors.New("ticker is required")
	ErrInvalidDateRange = errors.New("from must be before to")
)

// ProviderProgress содержит информацию о прогрессе загрузки
type ProviderProgress struct {
	Ticker         string
	Progress       int    // 0-100 процентов
	ExportedPrices int    // количество обработанных цен
	CurrentDate    string // текущая дата в формате YYYY-MM-DD
	TotalDays      int    // всего дней в диапазоне
	ProcessedDays  int    // обработано дней
	RequestsMade   int    // количество HTTP-запросов (включая retries)
	SkippedDays    int    // количество пропущенных дней (уже загружены)
}

// ProviderUpdate содержит обновление от провайдера: прогресс, результат или ошибку
type ProviderUpdate struct {
	Progress *ProviderProgress    // прогресс загрузки
	Candles  []*store.PriceCandle // результат (цены)
	Error    error                // ошибка
}

// isProgress возвращает true если обновление содержит прогресс
func (u *ProviderUpdate) isProgress() bool {
	return u.Progress != nil
}

// isResult возвращает true если обновление содержит результат
func (u *ProviderUpdate) isResult() bool {
	return u.Candles != nil
}

// isError возвращает true если обновление содержит ошибку
func (u *ProviderUpdate) isError() bool {
	return u.Error != nil
}

// MoexProviderInterface определяет интерфейс для получения 1-минутных цен с MOEX
//
//go:generate mockgen -destination=mock/moex_provider_mock.go -package=mock -source=$GOFILE
type MoexProviderInterface interface {
	Get1MPrices(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType) ([]*store.PriceCandle, error)
	Get1MPricesWithProgress(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType, loadedDates map[string]bool) <-chan ProviderUpdate
}

// moexProvider MOEX
type moexProvider struct {
	client    exporter.MoexClient
	converter *Converter
}

// NewMoexProvider создает новый провайдер с явной передачей клиента и конвертера
func NewMoexProvider(client exporter.MoexClient, converter *Converter) *moexProvider {
	return &moexProvider{
		client:    client,
		converter: converter,
	}
}

// Get1MPrices получает 1-минутные цены с MOEX для заданного тикера и диапазона дат.
// Возвращает срез PriceCandle с Timeframe=1m, отсортированный по Datetime.
// Deprecated Использовать Get1MPricesWithProgress
func (p *moexProvider) Get1MPrices(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType) ([]*store.PriceCandle, error) {
	if err := validateInput(ticker, from, to); err != nil {
		return nil, err
	}

	var allCandles []*store.PriceCandle

	// Цикл по каждому дню в диапазоне
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		date := d.Format(time.DateOnly)
		offset := 0

		for {
			candles, _, err := p.requestPricesWithRetry(ctx, securityType, ticker, date, offset)
			if err != nil {
				return nil, err
			}

			if len(candles) == 0 {
				break
			}

			allCandles = append(allCandles, candles...)
			offset += consts.MoexEntriesBatch
		}
	}

	// Фильтрация дубликатов
	allCandles = FilterDuplicates(allCandles)

	// Сортировка по Datetime
	SortByDatetime(allCandles)

	return allCandles, nil
}

// Get1MPricesWithProgress получает 1-минутные цены с MOEX с отправкой прогресса.
// Возвращает канал, в который отправляются обновления (прогресс, цены за итерацию или ошибка).
// Канал закрывается после завершения загрузки.
// loadedDates - map уже загруженных дат (формат YYYY-MM-DD), может быть nil.
func (p *moexProvider) Get1MPricesWithProgress(ctx context.Context, ticker string, from, to time.Time, securityType exporter.SecurityType, loadedDates map[string]bool) <-chan ProviderUpdate {
	loadedDates = nil
	updateCh := make(chan ProviderUpdate, 10)

	if err := validateInput(ticker, from, to); err != nil {
		updateCh <- ProviderUpdate{Error: err}
		close(updateCh)
		return updateCh
	}

	// Запускаем горутину для загрузки данных
	go func() {
		defer close(updateCh)

		// Если loadedDates nil - создаём пустую map
		if loadedDates == nil {
			loadedDates = make(map[string]bool)
		}

		// Подсчёт общего количества дней
		totalDays := int(to.Sub(from).Hours()/24) + 1
		processedDays := 0
		skippedDays := 0
		requestsMade := 0

		// Цикл по каждому дню в диапазоне
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			date := d.Format(time.DateOnly)

			// Проверяем, нужно ли пропустить этот день
			if loadedDates[date] {
				skippedDays++
				// Рассчитываем прогресс
				progressPerc := ((processedDays + skippedDays) * 100) / totalDays

				update := ProviderUpdate{
					Progress: &ProviderProgress{
						Ticker:        ticker,
						Progress:      progressPerc,
						CurrentDate:   date,
						TotalDays:     totalDays,
						ProcessedDays: processedDays + skippedDays,
						SkippedDays:   skippedDays,
						RequestsMade:  requestsMade,
					},
					Candles: nil, // пропущенный день - нет данных
				}
				updateCh <- update
				continue
			}

			offset := 0

			// Собираем цены за один день
			dayCandles := []*store.PriceCandle{}

			for {
				candles, attempts, err := p.requestPricesWithRetry(ctx, securityType, ticker, date, offset)
				requestsMade += attempts // добавляем количество попыток (включая retry)
				if err != nil {
					updateCh <- ProviderUpdate{
						Error: errors.Wrap(err, "failed to download prices for date "+date),
					}
					return
				}

				if len(candles) == 0 {
					break
				}

				dayCandles = append(dayCandles, candles...)
				offset += consts.MoexEntriesBatch
			}

			processedDays++

			// Debug: логирование кол-ва цен за день
			if debug.IsEnabled() {
				debug.Log("Provider: Ticker: %s, Date: %s, Prices count: %d", ticker, date, len(dayCandles))
			}

			// Рассчитываем прогресс
			progressPerc := ((processedDays + skippedDays) * 100) / totalDays

			// Отправляем прогресс вместе с ценами (с таймаутом для детектирования блокировки)
			update := ProviderUpdate{
				Progress: &ProviderProgress{
					Ticker:         ticker,
					Progress:       progressPerc,
					ExportedPrices: len(dayCandles),
					CurrentDate:    date,
					TotalDays:      totalDays,
					ProcessedDays:  processedDays + skippedDays,
					SkippedDays:    skippedDays,
					RequestsMade:   requestsMade,
				},
				Candles: dayCandles,
			}

			// Debug: неблокирующая отправка с таймаутом 5 сек для детектирования блокировки
			if debug.IsEnabled() {
				select {
				case updateCh <- update:
					// Успешно отправлено
				case <-time.After(5 * time.Second):
					debug.Log("Provider: %s, %s, BLOCKER CHANNEL BLOCKED", ticker, date)
					// Повторная попытка после алерта
					updateCh <- update
				}
			} else {
				updateCh <- update
			}
		}
	}()

	return updateCh
}

func (p *moexProvider) requestPricesWithRetry(ctx context.Context, securityType exporter.SecurityType, ticker string, date string, offset int) (candles []*store.PriceCandle, attempts int, err error) {
	var intErr error

	for i := 0; i < maxRetries; i++ {
		attempts++
		candles, intErr = p.requestPrices(securityType, ticker, date, offset)
		if intErr != nil {
			if err != nil {
				err = errors.Wrap(intErr, err.Error())
			} else {
				err = intErr
			}
			log.Printf("Retry %d/%d for %s: %v", i+1, maxRetries, ticker, err)
			continue
		}

		return candles, attempts, nil
	}

	return nil, attempts, errors.Wrap(err, "failed to retry prices request")
}

func (p *moexProvider) requestPrices(securityType exporter.SecurityType, ticker string, date string, offset int) ([]*store.PriceCandle, error) {
	moexRes, err := p.client.ExportData(securityType, ticker, date, offset)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get data for ticker %s for date %s", ticker, date)
	}

	candles, err := p.converter.Convert(moexRes, ticker)
	if err != nil {
		return nil, errors.Wrap(err, "failed to convert moex response")
	}

	return candles, nil
}

func validateInput(ticker string, from, to time.Time) error {
	if ticker == "" {
		return ErrEmptyTicker
	}
	if !from.Before(to) {
		return ErrInvalidDateRange
	}
	return nil
}
