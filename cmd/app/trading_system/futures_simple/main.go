package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

const (
	configPath = "config/trading_systems/futures_simple.yaml"
)

func main() {
	// Подключение к БД
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgresql://localhost:5432/shares_analyzer?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Ошибка пинга БД: %v", err)
	}

	log.Println("Подключение к БД установлено")

	// Инициализация stores
	priceCandleStore := store.NewPriceCandleStore(db)
	securitiesStore := store.NewSecurities(db)

	// Загрузка конфигурации из файла
	config, err := tsfactory.LoadFuturesSimpleConfig(configPath)
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	log.Printf("Загружена конфигурация из %s", configPath)

	// Вывод конфига в формате JSON
	jsonConfig, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		log.Printf("Ошибка преобразования конфига в JSON: %v", err)
	} else {
		fmt.Println("=== Конфигурация ===")
		fmt.Println(string(jsonConfig))
	}

	// Валидация конфигурации
	if err := config.Validate(); err != nil {
		log.Fatalf("Ошибка валидации конфигурации: %v", err)
	}

	reportGenerator := report.NewReportGenerator(report.ReportConfig{
		StartCapital: *config.StartCapital,
		From:         *config.DateFrom,
		To:           *config.DateTo,
		RiskFreeRate: 0,
	})

	// Используем factory для создания TS с зависимостями
	factory, err := tsfactory.WithDeps(tsfactory.TradingSystemsDeps{
		FuturesSimpleConfigPath: configPath,
		PriceStore:              priceCandleStore,
		SecuritiesStore:         securitiesStore,
		ReportGenerator:         reportGenerator,
	})
	if err != nil {
		log.Fatalf("Ошибка создания фабрики: %v", err)
	}

	log.Printf("Период: %s - %s", config.DateFrom.Format("2006-01-02"), config.DateTo.Format("2006-01-02"))

	// Выбор торговой системы
	factory, err = factory.WithTradingSystem(trading_system.FuturesSimpleSystemName)
	if err != nil {
		log.Fatalf("Ошибка выбора ТС: %v", err)
	}

	// Получение списка тикеров (для TS, но в FuturesSimpleTS используется securityStore)
	ctx := context.Background()

	// Выполнение торговой системы
	log.Println("Запуск FuturesSimple Trading System...")
	resultDeals, err := factory.Execute(ctx, nil, *config.DateFrom, *config.DateTo)
	if err != nil {
		log.Fatalf("Ошибка выполнения ТС: %v", err)
	}

	// Вывод результатов
	log.Printf("ТС выполнена успешно. Создано сделок: %d", len(resultDeals))

	dg := groupDealsByDate(resultDeals)
	println(len(dg))

	// Получаем конфиг из TS
	ts, err := factory.GetTradingSystem()
	if err != nil {
		log.Fatalf("failed to get trading system: %v", err)
	}
	config = ts.GetConfig().(*trading_system.FuturesSimpleConfig)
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
