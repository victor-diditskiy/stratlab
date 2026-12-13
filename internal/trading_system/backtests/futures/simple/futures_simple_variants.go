package simple

import (
	"context"
	"fmt"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// futuresSimpleLogic получает готовую историю и создаёт решения исполнения.
// Реестр создаёт экземпляр на запуск; публикация остаётся у TradingSystemExecutor.
type futuresSimpleLogic interface {
	calendar() bool
	execute(context.Context, *trading_system.FuturesSimpleConfig, []*store.PriceCandle, map[string]*store.Security, string, deals.DealFactory) ([]*store.Deal, string, error)
}

func newFuturesSimpleLogic(variant string, revision int) (futuresSimpleLogic, error) {
	if err := trading_system.ValidateFuturesSimpleLogic(variant, revision); err != nil {
		return nil, err
	}
	if revision == 1 {
		switch variant {
		case "ma_reversal":
			return maReversalV1{}, nil
		case "last_day_reverse":
			return lastDayReverseV1{}, nil
		case "reverse_classic":
			return reverseClassicV1{}, nil
		case "daily_window":
			return dailyWindowV1{}, nil
		}
	}
	return nil, fmt.Errorf("unknown FuturesSimple logic %q revision %d", variant, revision)
}
