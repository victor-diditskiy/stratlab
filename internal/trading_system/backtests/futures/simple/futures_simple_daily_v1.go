package simple

import (
	"context"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/universal_classic"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// dailyWindowV1 сохраняет алгоритм Classic, включая Location свечи и pendingSignal.
type dailyWindowV1 struct{}

func (dailyWindowV1) calendar() bool { return false }
func (dailyWindowV1) execute(ctx context.Context, cfg *trading_system.FuturesSimpleConfig, prices []*store.PriceCandle, securities map[string]*store.Security, key string, factory deals.DealFactory) ([]*store.Deal, string, error) {
	classic := cfg.ClassicConfig()
	f := factory.Clone().Reset()
	if cfg.AbsoluteCommission != 0 {
		f.WithAbsoluteCommission(cfg.AbsoluteCommission)
	}
	return universal_classic.ExecutePrices(ctx, classic, prices, securities, f, key, true)
}
