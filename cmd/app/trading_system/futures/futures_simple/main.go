package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/simple"
	tsconfig "github.com/victor-diditskiy/finam-downloader/internal/trading_system/config"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func main() {
	loadedConfig, err := loadConfig(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}
	// Получение списка тикеров
	ctx := context.Background()
	// Создание контейнера зависимостей
	c, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания контейнера: %v", err)
	}
	defer func() {
		if err := c.DB().Close(); err != nil {
			log.Printf("Ошибка закрытия БД: %v", err)
		}
	}()

	log.Println("Подключение к БД установлено")

	// Получаем конфиг из TS
	futuresSimpleTS := c.FuturesSimpleTS()
	if err := futuresSimpleTS.ApplyConfig(loadedConfig); err != nil {
		log.Fatalf("Ошибка применения конфигурации: %v", err)
	}
	config := futuresSimpleTS.GetConfig().(*trading_system.FuturesSimpleConfig)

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

	// Downcast к FuturesSimpleTS для вызова SetPriceCache
	futuresSimpleTSImpl, ok := futuresSimpleTS.(*simple.FuturesSimpleTS)
	if !ok {
		log.Fatal("Не удалось преобразовать TradingSystem в FuturesSimpleTS")
	}

	// Передаём кэш в FuturesSimpleTS
	futuresSimpleTSImpl.SetGluedPriceCache(gluedPriceCache)

	log.Println("GluedPriceCachePool создан и передан в FuturesSimpleTS")

	// Получение Executor и запуск
	executor := c.TSExecutor().WithReportOutput()

	// Выполнение торговой системы
	log.Println("Запуск FuturesSimple Trading System...")
	result, err := executor.Execute(ctx, futuresSimpleTS)
	if err != nil {
		log.Fatalf("Ошибка выполнения ТС: %v", err)
	}

	if result.Execution != nil {
		log.Printf("Прогон %s выполнен", result.Execution.ID)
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

	capital := config.StartCapital
	fmt.Println("\n=== Сделки ===")
	inc := int(0)

	hideDeals := true
	header := "\nNo\tDate\t\tCapital\t\tP/L\tComs\tSlip"
	println(header)
	for _, group := range dg {
		var commission float64
		var positionTotal float64
		var subtotal float64
		var slippage float64
		if hideDeals {
			continue
		}

		//groupStartCapital := capital
		for i, deal := range group.deals {
			inc++
			capital += deal.Profit
			positionTotal += deal.InPrice
			subtotal += deal.Profit
			commission += deal.Commission
			slippage += deal.Slippage

			if i%10 == 0 {
				println(header)
			}

			fmt.Printf("%d\t%s\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\n",
				inc,
				deal.InDate.Format("2006-01-02"),
				capital,
				deal.Profit/capital*100,
				deal.Commission/capital*100,
				deal.Slippage/capital*100,
				deal.MAE,
				deal.MFE,
			)
			/**
			fmt.Printf("\t\t%d Date: %s. Ticker: %s, Size: %d, InPrice: %.2f; OutPrice: %.2f; P/L: %.2f%%, MFE: %.2f%%, MAE: %.2f%%\n",
				inc,
				deal.InDate.Format("2006-01-02"),
				deal.Ticker,
				deal.Size,
				deal.InPrice,
				deal.OutPrice,
				deal.ProfitRel,
				deal.MFERel,
				deal.MAERel,
			)
			fmt.Printf("\t\t%d Date: %s. Ticker: %s, Size: %d, InPrice: %.2f; OutPrice: %.2f; P/L: %.2f%%, MFE: %.2f%%, MAE: %.2f%%\n",
				inc,
				deal.InDate.Format("2006-01-02"),
				deal.Ticker,
				deal.Size,
				deal.InPrice,
				deal.OutPrice,
				deal.ProfitRel,
				deal.MFERel,
				deal.MAERel,
			)

			*/
		}
		/*
			fmt.Printf(
				"\t\t\tКапитал: %.2f, P/L, %%: %.2f%%; Coms, %%: %.2f%%; Slippage: %.2f P/L: %.2f\n\n",
				capital,
				subtotal/groupStartCapital*100,
				commission/groupStartCapital*100,
				slippage/groupStartCapital*100,
				subtotal,
			)*/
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
		totalProfit/(config.StartCapital)*100,
		totalCommission/(config.StartCapital)*100,
		totalSlippage/(config.StartCapital)*100,
		totalMFE/(config.StartCapital)*100,
		totalMAE/(config.StartCapital)*100,
	)
	if err := trading_system.WriteExecutionSummary(ctx, os.Stdout, result, c.ReportStore()); err != nil {
		log.Fatalf("Ошибка вывода метрик прогона: %v", err)
	}

}

// loadConfig проверяет аргументы и конфиг до подключения к БД.
func loadConfig(args []string) (*trading_system.FuturesSimpleConfig, error) {
	flags := flag.NewFlagSet("futures_simple", flag.ContinueOnError)
	path := flags.String("config", tsconfig.FuturesSimpleConfigPath, "Путь к конфигурации FuturesSimple")
	if err := flags.Parse(args); err != nil {
		return nil, err
	}
	if flags.NArg() != 0 {
		return nil, fmt.Errorf("неожиданные аргументы; используйте -config <путь>")
	}
	return trading_system.LoadFuturesSimpleConfig(*path)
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
