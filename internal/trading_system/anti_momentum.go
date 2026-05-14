package trading_system

import (
	"context"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"time"
)

type AntiMomentum struct {
	name TradingSystemName
}

// Name возвращает название торговой системы
func (mts *AntiMomentum) Name() TradingSystemName {
	return mts.name
}

func (mts *AntiMomentum) Execute(ctx context.Context, tickers []string, from, to time.Time, config *TradingConfig) ([]*deals.Deal, error) {
	return nil, nil
}
