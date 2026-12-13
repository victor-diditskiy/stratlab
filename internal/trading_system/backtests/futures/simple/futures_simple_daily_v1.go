package simple

import (
	"context"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/universal_classic"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// dailyWindowV1 — адаптер дневной логики UniversalClassic в реестре FuturesSimple.
// Сохраняет время/Location свечи и pendingSignal исходного алгоритма. Собственного
// расчёта сигналов не содержит: конфиг переводится в Classic, затем вызывается ExecutePrices.
// strict=true добавляет отмену контекста и отказ при неполном окне выхода.
type dailyWindowV1 struct{}

// calendar оставляет прежнюю политику склейки Classic.
func (dailyWindowV1) calendar() bool { return false }

func (dailyWindowV1) execute(
	ctx context.Context,
	cfg *trading_system.FuturesSimpleConfig,
	prices []*store.PriceCandle,
	securities map[string]*store.Security,
	key string,
	factory deals.DealFactory,
) ([]*store.Deal, string, error) {
	// Поля расписания, пороги и версия алгоритма передаются без изменения смысла.
	classic := cfg.ClassicConfig()
	// Состояние factory изолируется от предыдущих запусков и параллельных вариантов.
	localFactory := factory.Clone().Reset()
	if cfg.AbsoluteCommission != 0 {
		localFactory.WithAbsoluteCommission(cfg.AbsoluteCommission)
	}
	return universal_classic.ExecutePrices(ctx, classic, prices, securities, localFactory, key, true)
}
