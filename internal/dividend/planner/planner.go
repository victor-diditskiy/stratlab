package planner

import (
	"context"
	"fmt"
	"io"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// LoaderInterface интерфейс для загрузки HTML
type LoaderInterface interface {
	Load(ctx context.Context) (io.Reader, error)
}

// SecuritiesStoreInterface интерфейс для проверки тикеров
type SecuritiesStoreInterface interface {
	GetAllTickers(ctx context.Context) ([]string, error)
}

// Planner оркестрирует загрузку и парсинг дивидендов
type Planner struct {
	loader    LoaderInterface
	parser    DividendParser
	dividends store.DividendStore
	securities SecuritiesStoreInterface
}

// NewPlanner создает новый Planner
func NewPlanner(loader LoaderInterface, parser DividendParser, dividends store.DividendStore, securities SecuritiesStoreInterface) *Planner {
	return &Planner{
		loader:    loader,
		parser:    parser,
		dividends: dividends,
		securities: securities,
	}
}

// Run выполняет загрузку, парсинг и сохранение дивидендов
func (p *Planner) Run(ctx context.Context) (int, error) {
	// Load HTML
	body, err := p.loader.Load(ctx)
	if err != nil {
		return 0, fmt.Errorf("load page: %w", err)
	}

	// Parse HTML
	dividends, err := p.parser.Parse(body)
	if err != nil {
		return 0, fmt.Errorf("parse HTML: %w", err)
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

		toSave = append(toSave, &store.Dividend{
			Ticker:          d.Ticker,
			CompanyName:     d.CompanyName,
			Amount:          d.Amount,
			Currency:        d.Currency,
			CutOffDate:      d.CutOffDate,
			PaymentDate:     d.PaymentDate,
			LastTradingDate: d.LastTradingDate,
			Quarter:         d.Quarter,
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