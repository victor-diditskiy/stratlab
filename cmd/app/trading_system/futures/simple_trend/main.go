package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/trends"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func main() {
	ctx := context.Background()
	c, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания контейнера: %v", err)
	}
	defer c.DB().Close()

	log.Println("Подключение к БД установлено")

	simpleTrendTS := c.MustResolve("simpleTrendTS").(*trends.SimpleTrendTS)
	config := simpleTrendTS.GetConfig().(*trading_system.SimpleTrendConfig)

	jsonConfig, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		log.Printf("Ошибка преобразования конфига в JSON: %v", err)
	} else {
		fmt.Println("=== Конфигурация ===")
		fmt.Println(string(jsonConfig))
	}

	dateFrom := *config.DateFrom
	dateTo := *config.DateTo

	log.Printf("Период: %s - %s", dateFrom.Format("2006-01-02"), dateTo.Format("2006-01-02"))

	gluedPriceCache := cache.NewGluedPriceCachePool(
		ctx,
		c.PriceCandleStore(),
		c.SecuritiesStore(),
		gluer.New(),
		dateFrom,
		dateTo,
	)

	simpleTrendTS.SetGluedPriceCache(gluedPriceCache)
	log.Println("GluedPriceCachePool создан и передан в simpleTrendTS")

	executor := c.TSExecutor().WithReportOutput()

	log.Println("Запуск TrendCheck Trading System...")
	result, err := executor.Execute(ctx, simpleTrendTS)
	if err != nil {
		log.Fatalf("Ошибка выполнения ТС: %v", err)
	}

	if result.IsSkipped {
		log.Printf("Прогон уже существует, пропущен. Execution ID: %s", result.Execution.ID)
	}

	resultDeals := result.Deals
	log.Printf("ТС выполнена успешно. Создано сделок: %d", len(resultDeals))

	if len(resultDeals) == 0 {
		fmt.Println("\nНет сделок.")
		return
	}

	dg := groupDealsByDate(resultDeals)
	_ = dg

	capital := *config.StartCapital
	fmt.Println("\n=== Сделки ===")
	inc := int(0)

	header := fmt.Sprintf("\nNo\tDate\t\tCapital\t\tP/L\tComs\tSlip")
	println(header)
	for _, group := range dg {
		for _, deal := range group.deals {
			inc++
			capital += deal.Profit

			if inc%10 == 0 {
				println(header)
			}

			fmt.Printf("%d\t%s\t%.2f\t%.2f\t%.2f\t%.2f\n",
				inc,
				deal.InDate.Format("2006-01-02"),
				capital,
				deal.Profit/capital*100,
				deal.Commission/capital*100,
				deal.Slippage/capital*100,
			)
		}
	}

	var totalProfit float64
	var totalCommission float64
	var totalSlippage float64
	for _, deal := range resultDeals {
		totalProfit += deal.Profit
		totalCommission += deal.Commission
		totalSlippage += deal.Slippage
	}
	fmt.Printf(
		"\nВсего сделок: %d, Капитал: %.2f, P/L: %.2f%%, Coms, %%: %.2f%%, Slippage: %.2f%%\n",
		len(resultDeals),
		capital,
		totalProfit/(*config.StartCapital)*100,
		totalCommission/(*config.StartCapital)*100,
		totalSlippage/(*config.StartCapital)*100,
	)

	if result.Execution != nil && !result.IsSkipped {
		log.Printf("\nExecution ID: %s", result.Execution.ID)
	}
	if err := trading_system.WriteExecutionSummary(ctx, os.Stdout, result, c.ReportStore()); err != nil {
		log.Fatalf("Ошибка вывода метрик прогона: %v", err)
	}

}

type DealsGroup struct {
	from, to string
	deals    []*deals.Deal
}

func groupDealsByDate(deals []*deals.Deal) []DealsGroup {
	var group []DealsGroup
	var dg DealsGroup
	for i, deal := range deals {
		if len(dg.deals) == 0 {
			dg.from = deal.InDate.Format("2006-01-02")
			dg.to = deal.OutDate.Format("2006-01-02")
		}

		dg.deals = append(dg.deals, deal)

		if len(deals) > i+1 {
			if dg.from != deals[i+1].InDate.Format("2006-01-02") {
				group = append(group, dg)
				dg = DealsGroup{}
			}
		}

		if i+1 == len(deals) {
			group = append(group, dg)
		}
	}

	return group
}
