package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// Date constants - can be changed as needed
var (
	DateFrom = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	DateTo   = time.Date(2026, 5, 17, 0, 0, 0, 0, time.UTC)
	//DateTo   = time.Date(2026, 4, 30, 20, 59, 59, 0, time.UTC)
)

const (
	configPath = "config/trading_systems/div_farming.yaml"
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
	dividendStore := store.NewDividendStore(db)
	priceCandleStore := store.NewPriceCandleStore(db)
	securitiesStore := store.NewSecurities(db)
	storeDB := store.NewStore(db)

	// Загрузка конфигурации из файла
	config, err := tsfactory.LoadDivFarmingConfig(configPath)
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
		From:         DateFrom,
		To:           DateTo,
		RiskFreeRate: 15,
	})

	// Создание DivFarmingTS с конфигом из файла
	divFarmingTS, err := trading_system.NewDivFarmingTS(configPath, dividendStore, priceCandleStore, reportGenerator, storeDB)
	if err != nil {
		log.Fatalf("Ошибка создания DivFarmingTS: %v", err)
	}

	// Создание Factory с DivFarmingTS
	factory := tsfactory.NewFactory(divFarmingTS)

	// Получение списка тикеров
	ctx := context.Background()
	securities, err := securitiesStore.GetSecurities(ctx, "Акции")
	if err != nil {
		log.Fatalf("Ошибка получения тикеров: %v", err)
	}

	var tickers []string
	for _, s := range securities {
		tickers = append(tickers, s.TradeCode)
	}

	log.Printf("Загружено %d тикеров", len(tickers))
	log.Printf("Период: %s - %s", DateFrom.Format("2006-01-02"), DateTo.Format("2006-01-02"))

	// Выбор торговой системы
	factory, err = factory.WithTradingSystem(trading_system.DivFarmingSystemName)
	if err != nil {
		log.Fatalf("Ошибка выбора ТС: %v", err)
	}

	// Выполнение торговой системы
	log.Println("Запуск Div Farming Trading System...")
	resultDeals, err := factory.Execute(ctx, tickers, DateFrom, DateTo)
	if err != nil {
		log.Fatalf("Ошибка выполнения ТС: %v", err)
	}

	// Вывод результатов
	log.Printf("ТС выполнена успешно. Создано сделок: %d", len(resultDeals))

	dg := groupDealsByDate(resultDeals)
	println(len(dg))

	// Получаем конфиг из TS
	config = divFarmingTS.GetConfig().(*trading_system.DivFarmingConfig)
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
