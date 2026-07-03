package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/future_rtc"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func main() {
	// Получение списка тикеров
	ctx := context.Background()
	// Создание контейнера зависимостей
	c, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания контейнера: %v", err)
	}
	defer c.DB().Close()

	log.Println("Подключение к БД установлено")

	// Получаем конфиг из TS
	futuresRTCTS := c.FuturesRTC()
	config := futuresRTCTS.GetConfig().(*trading_system.FuturesRTCConfig)

	// Вывод конфига в формате JSON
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

	// Создаём GluedPriceCachePool с правильным диапазоном из конфига ТС
	gluedPriceCache := cache.NewGluedPriceCachePool(
		ctx,
		c.PriceCandleStore(),
		c.SecuritiesStore(),
		gluer.New(),
		dateFrom,
		dateTo,
	)

	// Downcast к FuturesRTC для вызова SetPriceCache
	futuresRTCImpl, ok := futuresRTCTS.(*future_rtc.FuturesRTC)
	if !ok {
		log.Fatal("Не удалось преобразовать TradingSystem в FuturesRTC")
	}

	// Передаём кэш в FuturesRTC
	futuresRTCImpl.SetGluedPriceCache(gluedPriceCache)

	log.Println("GluedPriceCachePool создан и передан в FuturesRTC")

	// Получение Executor и запуск
	executor := c.TSExecutor()

	// Выполнение торговой системы
	log.Println("Запуск FuturesRTC Trading System...")
	result, err := executor.Execute(ctx, futuresRTCTS)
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

	capital := *config.StartCapital
	fmt.Println("\n=== Сделки ===")
	inc := int(0)

	header := fmt.Sprintf("\nNo\tDate\t\tCapital\t\tP/L\tComs\tSlip")
	println(header)
	for _, group := range dg {
		var commission float64
		var positionTotal float64
		var subtotal float64
		var slippage float64
		//groupStartCapital := capital
		for _, deal := range group.deals {
			inc++
			capital += deal.Profit
			positionTotal += deal.InPrice
			subtotal += deal.Profit
			commission += deal.Commission
			slippage += deal.Slippage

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

	var totalPosition float64
	var totalProfit float64
	var totalCommission float64
	var totalMFE float64
	var totalMAE float64
	var totalSlippage float64
	for _, deal := range resultDeals {
		totalPosition += deal.InPrice
		totalProfit += deal.Profit
		totalCommission += deal.Commission
		totalMFE += deal.MFE
		totalMAE += deal.MAE
		totalSlippage += deal.Slippage
	}
	fmt.Printf(
		"\nВсего сделок: %d, Капитал: %.2f, P/L: %.2f%%, Coms, %%: %.2f%%, Slippage: %.2f%%, MFE: %.2f%%, MAE: %.2f%%\n",
		len(resultDeals),
		capital,
		totalProfit/(*config.StartCapital)*100,
		totalCommission/(*config.StartCapital)*100,
		totalSlippage/(*config.StartCapital)*100,
		totalMFE/(*config.StartCapital)*100,
		totalMAE/(*config.StartCapital)*100,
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