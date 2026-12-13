package main

import (
	"context"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/multi_strategy"
	"log"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func main() {
	ctx := context.Background()

	container, err := di.BuildContainer()
	if err != nil {
		log.Fatal(err)
	}

	// Прогреваем кэш для всех instrument_types
	types := []string{"CNY"}

	config := container.MultiStrategyTS().GetConfig().(*multi_strategy.MultiStrategyConfig)
	if config.DateFrom == nil || config.DateTo == nil || !config.DateFrom.Before(*config.DateTo) {
		log.Fatal("Укажите корректные date_from и date_to в конфигурации MultiStrategy")
	}
	from, to := *config.DateFrom, *config.DateTo
	securitiesStore := container.SecuritiesStore()
	priceCandleStore := container.PriceCandleStore()
	gluedPriceCache := cache.NewGluedPriceCachePool(
		ctx,
		priceCandleStore,
		securitiesStore,
		gluer.New(),
		from,
		to,
	)

	log.Printf("Prewarming glued price cache for %d instrument types: %v", len(types), types)

	if err := gluedPriceCache.Prewarm(ctx, types); err != nil {
		log.Fatal("failed to prewarm glued price cache: %w", err)
	}

	futuresUniversalClassicTS := container.FuturesUniversalClassicTS()
	ts := container.MultiStrategyTS()
	log.Printf("Glued price cache prewarming completed")
	if tsWithGluedCache, ok := futuresUniversalClassicTS.(interface {
		SetGluedPriceCache(*cache.GluedPriceCachePool)
	}); ok {
		tsWithGluedCache.SetGluedPriceCache(gluedPriceCache)
	}

	// Получение Executor и запуск
	executor := container.TSExecutor()

	// 4. Выполняем
	fmt.Println("Выполняю MultiStrategy...")
	executionResult, err := executor.Execute(ctx, ts)
	if err != nil {
		log.Fatalf("Ошибка выполнения: %v", err)
	}

	if executionResult.Execution != nil {
		fmt.Printf("Испытание: %s\n", executionResult.Execution.ID)
	}

	dealList := executionResult.Deals

	fmt.Printf("Объединено сделок: %d\n", len(dealList))

	if len(dealList) == 0 {
		fmt.Println("Нет сделок для объединения")
		return
	}

	// 5. Собираем статистику
	startCapital := ts.GetConfig().(*multi_strategy.MultiStrategyConfig).StartCapital

	fmt.Println("\n=== Сводка ===")
	fmt.Printf("Начальный капитал: %.2f\n", startCapital)

	totalProfit := sumProfit(dealList)
	profitPercent := 0.0
	if startCapital > 0 {
		profitPercent = totalProfit / startCapital * 100
	}
	fmt.Printf("Общая прибыль: %.2f\n", totalProfit)
	fmt.Printf("Прибыль %%: %.2f%%\n", profitPercent)
	fmt.Printf("Количество сделок: %d\n", len(dealList))

	wins := filterWins(dealList)
	losses := filterLosses(dealList)
	fmt.Printf("Выигрышных: %d (%.1f%%)\n", len(wins), float64(len(wins))/float64(len(dealList))*100)
	fmt.Printf("Убыточных: %d (%.1f%%)\n", len(losses), float64(len(losses))/float64(len(dealList))*100)
}

func sumProfit(dealList []*store.Deal) float64 {
	var sum float64
	for _, d := range dealList {
		sum += d.Profit
	}
	return sum
}

func filterWins(dealList []*store.Deal) []*store.Deal {
	var wins []*store.Deal
	for _, d := range dealList {
		if d.Profit > 0 {
			wins = append(wins, d)
		}
	}
	return wins
}

func filterLosses(dealList []*store.Deal) []*store.Deal {
	var losses []*store.Deal
	for _, d := range dealList {
		if d.Profit < 0 {
			losses = append(losses, d)
		}
	}
	return losses
}
