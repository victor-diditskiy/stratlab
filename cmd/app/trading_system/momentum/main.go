package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

// Date constants - can be changed as needed
var (
	DateFrom = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	DateTo   = time.Date(2025, 6, 30, 20, 59, 59, 0, time.UTC)
)

const (
	configPath = "config/trading_systems/momentum.yaml"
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
	momentumStore := store.NewMomentumStore(db)
	priceCandleStore := store.NewPriceCandleStore(db)
	tradingDateStore := store.NewTradingDateStore(db)
	securitiesStore := store.NewSecurities(db)
	executionStore := store.NewExecutionStore(db)
	dealStore := store.NewDealStore(db)

	// Загрузка конфигурации из файла
	config, err := tsfactory.LoadMomentumConfig(configPath)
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

	reportStore := store.NewReportStore(db)
	reportGenerator := report.NewReportGenerator(reportStore)

	// Создание MomentumTS с конфигом из файла
	momentumTS, err := trading_system.NewMomentumTS(configPath, momentumStore, priceCandleStore, tradingDateStore, executionStore, dealStore, reportGenerator)
	if err != nil {
		log.Fatalf("Ошибка создания MomentumTS: %v", err)
	}

	// Создание Factory с MomentumTS
	factory := tsfactory.NewFactory(momentumTS)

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
	factory, err = factory.WithTradingSystem(trading_system.MomentumSystem)
	if err != nil {
		log.Fatalf("Ошибка выбора ТС: %v", err)
	}

	// Выполнение торговой системы
	log.Println("Запуск Momentum Trading System...")
	system, err := factory.GetTradingSystem()
	if err != nil {
		log.Fatalf("Ошибка выбора ТС: %v", err)
	}
	result, err := trading_system.NewTradingSystemExecutor(executionStore, dealStore, reportStore, reportGenerator, tradingDateStore).WithReportOutput().Execute(ctx, system)
	if err != nil {
		log.Fatalf("Ошибка выполнения ТС: %v", err)
	}

	if result.IsSkipped {
		log.Printf("Использован сохранённый результат %s", result.Execution.ID)
		return
	}
	deals := result.Deals

	// Вывод результатов
	log.Printf("ТС выполнена успешно. Создано сделок: %d", len(deals))

	dg := groupDealsByDate(deals)
	println(len(dg))

	// Получаем конфиг из TS
	config = momentumTS.GetConfig().(*trading_system.MomentumConfig)
	capital := *config.StartCapital
	fmt.Println("\n=== Сделки ===")
	for _, group := range dg {
		fmt.Printf("\tДата сделки: %s : %s\n", group.from.Format(time.DateOnly), group.to.Format(time.DateOnly))

		var comission float64
		var positionTotal float64
		var subtotal float64
		groupStartCapital := capital
		for i, deal := range group.deals {
			capital += deal.Profit
			positionTotal += deal.InPrice
			subtotal += deal.Profit
			comission += deal.Commission

			fmt.Printf("\t\t%d. Ticker: %s, Size: %d, InPrice: %.2f, OutPrice: %.2f, P/L: %.2f (%.2f%%), In: %s, Out: %s\n",
				i+1,
				deal.Ticker,
				deal.Size,
				deal.InPrice,
				deal.OutPrice,
				deal.Profit,
				deal.ProfitRel,
				deal.InDate.Format("2006-01-02"),
				deal.OutDate.Format("2006-01-02"),
			)
		}

		fmt.Printf("\n\n")
		fmt.Printf(
			"\t\tКапитал: %.f2, P/L, %%: %.2f%%; Coms, %%: %.2f%%; P/L: %f\n\n",
			capital,
			subtotal/groupStartCapital*100,
			comission/groupStartCapital*100,
			subtotal,
		)
	}

	var totalPosition float64
	var totalProfit float64
	var totalCommission float64
	for _, deal := range deals {
		totalPosition += deal.InPrice
		totalProfit += deal.Profit
		totalCommission += deal.Commission
	}
	fmt.Printf(
		"\nВсего сделок: %d, Капитал: %.2f, P/L: %.2f%%, Coms, %%: %.2f%%, P/L: %.2f\n",
		len(deals),
		capital,
		totalProfit/(*config.StartCapital)*100,
		totalCommission/(*config.StartCapital)*100,
		totalProfit)

	err = reportGenerator.GenerateV2(ctx, "momentum", result.ReportConfig)
	if err != nil {
		log.Fatalf("Ошибка генерации отчета: %v", err)
	}

	fmt.Printf("Сгенерированы отчеты")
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
