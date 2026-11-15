package main

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/helper"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/universal_classic"
)

func TestZZDebugGlue(t *testing.T) {
	// go test работает из каталога пакета — переходим в корень репо для относительных конфиг-путей.
	if err := os.Chdir("../../.."); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	ctx := context.Background()
	c, err := di.BuildContainer()
	if err != nil {
		t.Skipf("нет БД: %v", err)
	}
	defer c.DB().Close()
	ts := c.MustResolve("futuresUniversalClassicTS").(*universal_classic.FuturesUniversalClassicTS)
	cfg := ts.GetConfig().(*trading_system.FuturesUniversalClassicConfig)
	from, to := *cfg.DateFrom, *cfg.DateTo
	cc := cache.NewGluedPriceCachePool(ctx, c.PriceCandleStore(), c.SecuritiesStore(), gluer.New(), from, to)
	glued, err := cc.Get(ctx, cfg.InstrumentType, from, to)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	// Распределение минут, попадающих в окна стратегии
	windows := map[int]int{cfg.StartWindowTime: 0, cfg.EndWindowTime: 0, cfg.OpenDealTime: 0, cfg.CloseDealTime: 0}
	byTicker := map[string]int{}
	first := map[string]string{}
	zones := map[string]int{}
	for _, cdl := range glued {
		m := helper.GetPriceTimeInMinutes(cdl)
		if _, ok := windows[m]; ok || m == cfg.StartWindowTime || m == cfg.EndWindowTime || m == cfg.OpenDealTime || m == cfg.CloseDealTime {
			windows[m]++
		}
		byTicker[cdl.Ticker]++
		if _, ok := first[cdl.Ticker]; !ok {
			first[cdl.Ticker] = cdl.Datetime.Format("2006-01-02T15:04:05-07:00")
		}
		zones[cdl.Datetime.Location().String()]++
	}
	fmt.Printf("cfg windows: start=%d end=%d open=%d close=%d\n", cfg.StartWindowTime, cfg.EndWindowTime, cfg.OpenDealTime, cfg.CloseDealTime)
	fmt.Printf("window hit counts: %v\n", windows)
	fmt.Printf("total glued=%d zones=%v\n", len(glued), zones)
	fmt.Printf("byTicker=%v\n", byTicker)
	fmt.Printf("first candles:\n")
	for k, v := range first {
		fmt.Printf("  %s -> %s\n", k, v)
	}
}
