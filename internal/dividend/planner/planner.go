package planner

import (
	"context"
	"fmt"
	"github.com/samber/lo"
	"io"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// LoaderInterface интерфейс для загрузки HTML
type LoaderInterface interface {
	Load(ctx context.Context, year int) (io.Reader, error)
}

// SecuritiesStoreInterface интерфейс для проверки тикеров
type SecuritiesStoreInterface interface {
	GetAllTickers(ctx context.Context) ([]string, error)
}

// Planner оркестрирует загрузку и парсинг дивидендов
type Planner struct {
	loader      LoaderInterface
	parser      DividendParser
	dividends   store.DividendStore
	securities  SecuritiesStoreInterface
	priceCandle store.PriceCandleStore
}

// NewPlanner создает новый Planner
func NewPlanner(
	loader LoaderInterface,
	parser DividendParser,
	dividends store.DividendStore,
	securities SecuritiesStoreInterface,
	priceCandle store.PriceCandleStore,
) *Planner {
	return &Planner{
		loader:      loader,
		parser:      parser,
		dividends:   dividends,
		securities:  securities,
		priceCandle: priceCandle,
	}
}

// Run выполняет загрузку, парсинг и сохранение дивидендов
func (p *Planner) Run(ctx context.Context) (int, error) {
	dividends := make([]*ParsedDividend, 0)
	curYear := time.Now().Year()
	for year := curYear; year > curYear-2; year-- {
		// Load HTML
		body, err := p.loader.Load(ctx, year)
		if err != nil {
			return 0, fmt.Errorf("load page: %w", err)
		}

		// Parse HTML
		yearDividends, err := p.parser.Parse(body)
		if err != nil {
			return 0, fmt.Errorf("parse HTML: %w", err)
		}

		dividends = append(dividends, yearDividends...)
	}

	if len(dividends) == 0 {
		return 0, nil
	}

	// Get valid tickers from securities
	validTickers, err := p.securities.GetAllTickers(ctx)
	if err != nil {
		return 0, fmt.Errorf("get securities: %w", err)
	}

	tickerSet := make(map[string]struct{}, len(validTickers))
	for _, t := range validTickers {
		tickerSet[t] = struct{}{}
	}

	// Filter dividends by valid tickers and convert to store models
	var toSave []*store.Dividend
	var skipped int

	for _, d := range dividends {
		if _, ok := tickerSet[d.Ticker]; !ok {
			skipped++
			continue
		}

		prices, err := p.priceCandle.FindBy(ctx, store.PriceCandleFilter{
			Ticker:    lo.ToPtr(d.Ticker),
			Timeframe: lo.ToPtr(store.Timeframe1d),
			FromDate:  lo.ToPtr(d.CutOffDate),
			ToDate:    lo.ToPtr(d.CutOffDate.Add(24 * time.Hour)),
		})
		if err != nil {
			return 0, fmt.Errorf("find prices for %s: %w", d.Ticker, err)
		}

		var profit float64
		if len(prices) > 0 {
			profit = d.Amount / prices[0].Close * 100
		}

		toSave = append(toSave, &store.Dividend{
			Ticker:          d.Ticker,
			CompanyName:     d.CompanyName,
			Amount:          d.Amount,
			Currency:        d.Currency,
			CutOffDate:      d.CutOffDate,
			PaymentDate:     d.PaymentDate,
			LastTradingDate: d.LastTradingDate,
			Quarter:         d.Quarter,
			Profit:          lo.ToPtr(profit),
		})
	}

	if len(toSave) == 0 {
		return 0, nil
	}

	// Save to database
	err = p.dividends.SaveDividends(ctx, toSave)
	if err != nil {
		return 0, fmt.Errorf("save dividends: %w", err)
	}

	return len(toSave), nil
}

// PlannerDeps зависимости для Planner (интерфейсы для DI)
type PlannerDeps interface {
	Load(ctx context.Context) (io.Reader, error)
	ParseDividends(r io.Reader) ([]*ParsedDividend, error)
	GetValidTickers(ctx context.Context) (map[string]struct{}, error)
	SaveDividends(ctx context.Context, dividends []*store.Dividend) error
}
