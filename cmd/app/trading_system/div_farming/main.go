package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

const ()

func main() {
	// Создание контейнера зависимостей
	c, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания контейнера: %v", err)
	}
	defer c.DB().Close()

	log.Println("Подключение к БД установлено")

	divFarmingTS := c.MustResolve("divFarmingTS").(*trading_system.DivFarmingTS)
	config := divFarmingTS.GetConfig().(*trading_system.DivFarmingConfig)
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Вывод конфига в формате JSON
	jsonConfig, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		log.Fatalf("Ошибка преобразования конфига в JSON: %v", err)
	} else {
		fmt.Println("=== Конфигурация ===")
		fmt.Println(string(jsonConfig))
	}

	// Валидация конфигурации
	if err := config.Validate(); err != nil {
		log.Fatalf("Ошибка валидации конфигурации: %v", err)
	}

	dateFrom := config.DateFrom
	dateTo := config.DateTo

	// Получение списка тикеров
	ctx := context.Background()
	securitiesStore := c.MustResolve("securitiesStore").(*store.SecuritiesStore)
	securities, err := securitiesStore.GetSecurities(ctx, "Акции")
	if err != nil {
		log.Fatalf("Ошибка получения тикеров: %v", err)
	}

	var tickers []string
	for _, s := range securities {
		tickers = append(tickers, s.TradeCode)
	}

	log.Printf("Загружено %d тикеров", len(tickers))
	log.Printf("Период: %s - %s", dateFrom.Format("2006-01-02"), dateTo.Format("2006-01-02"))

	// Получение Executor и запуск
	executor := c.TSExecutor()

	// Выполнение торговой системы
	log.Println("Запуск Div Farming Trading System...")
	result, err := executor.Execute(ctx, c.DivFarmingTS())
	if err != nil {
		log.Fatalf("Ошибка выполнения ТС: %v", err)
	}

	// Проверяем, был ли прогон пропущен
	if result.IsSkipped {
		log.Printf("Прогон уже существует, пропущен. Execution ID: %s", result.Execution.ID)
	}

	resultDeals := result.Deals

	// Вывод результатов
	log.Printf("ТС выполнена успешно. Создано сделок: %d", len(resultDeals))

	dg := groupDealsByDate(resultDeals)
	println(len(dg))

	// Получение конфига из TS
	capital := *config.StartCapital
	fmt.Println("\n=== Сделки ===")
	inc := 0
	for _, group := range dg {
		var comission float64
		var positionTotal float64
		var subtotal float64
		var slippage float64
		groupStartCapital := capital
		for _, deal := range group.deals {
			inc++
			capital += deal.Profit
			positionTotal += deal.InPrice
			subtotal += deal.Profit
			comission += deal.Commission
			slippage += deal.Slippage

			fmt.Printf("\t\t%d Date: %s. Ticker: %s, Size: %d, InPrice: %.2f; P/L: %.2f%%, MFE: %.2f%% \n",
				inc,
				deal.InDate.Format("2006-01-02"),
				deal.Ticker,
				deal.Size,
				deal.InPrice,
				deal.ProfitRel,
				deal.MFERel,
			)
		}
		fmt.Printf(
			"\t\t\tКапитал: %.2f, P/L, %%: %.2f%%; Coms, %%: %.2f%%; Sl-ge: %.2f P/L: %2.f\n\n",
			capital,
			subtotal/groupStartCapital*100,
			comission/groupStartCapital*100,
			slippage/groupStartCapital*100,
			subtotal,
		)
	}

	var totalPosition float64
	var totalProfit float64
	var totalCommission float64
	var totalMFE float64
	var totalSlippage float64
	for _, deal := range resultDeals {
		totalPosition += deal.InPrice
		totalProfit += deal.Profit
		totalCommission += deal.Commission
		totalMFE += deal.MFE
		totalSlippage += deal.Slippage
	}
	fmt.Printf(
		"\nВсего сделок: %d, Капитал: %.2f, P/L: %.2f%%, Coms, %%: %.2f%%, Sl-ge: %.2f%%, MFE: %.2f%%\n",
		len(resultDeals),
		capital,
		totalProfit/(*config.StartCapital)*100,
		totalCommission/(*config.StartCapital)*100,
		totalSlippage/(*config.StartCapital)*100,
		totalMFE/(*config.StartCapital)*100,
	)
}

type DealsGroup struct {
	from, to time.Time
	deals    []*deals.Deal
}

func groupDealsByDate(deals []*deals.Deal) []DealsGroup {
	var group []DealsGroup
	var dg DealsGroup
	for i, deal := range deals {
		if len(dg.deals) == 0 {
			dg.from = deal.InDate
			dg.to = deal.OutDate
		}

		dg.deals = append(dg.deals, deal)

		if len(deals) > i+1 {
			if !dg.from.Equal(deals[i+1].InDate) {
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
