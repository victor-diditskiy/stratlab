package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/console/matador"
	"github.com/victor-diditskiy/finam-downloader/internal/debug"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/momentum"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/sma"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_dates"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

func main() {
	// Флаги командной строки
	enablePprof := flag.Bool("pprof", false, "Включить pprof сервер на :6060")
	flag.Parse()

	// Запуск pprof сервера, если флаг передан
	if *enablePprof {
		go func() {
			log.Println("pprof server started at :6060")
			log.Println(http.ListenAndServe(":6060", nil))
		}()
		// Ожидаем сигнал для корректной остановки
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sigCh
			log.Println("pprof server stopped")
			os.Exit(0)
		}()
	}

	// Проверка режима отладки
	if debug.IsEnabled() {
		fmt.Println("DEBUG MODE ENABLED")
	}

	ctx := context.Background()

	// Подключение к БД
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgresql://localhost:5432/shares_analyzer?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("Ошибка подключения к БД: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Printf("Ошибка пинга БД: %v\n", err)
		os.Exit(1)
	}

	// Инициализация store
	var securitiesStore store.SecuritiesStoreInterface = store.NewSecurities(db)
	priceCandleStore := store.NewPriceCandleStore(db)
	smaStore := store.NewSMAStore(db)

	// Инициализация calculator для торговых дат
	tradingDateCalc := trading_dates.NewCalculator(db)
	tradingDateStore := store.NewTradingDateStore(db)

	// Инициализация провайдера
	moexClient := exporter.NewDefaultMoexClient()
	priceProvider := provider.NewMoexProvider(moexClient, provider.NewConverter())

	// Инициализация loader
	priceLoader := loader.NewLoader(securitiesStore, priceCandleStore, priceProvider, exporter.Shares)

	// Получение списка тикеров
	securities, err := securitiesStore.GetSecurities(ctx, "Акции")
	if err != nil {
		log.Printf("Ошибка получения тикеров: %v", err)
		securities = nil
	}

	var tickers []string
	for _, s := range securities {
		tickers = append(tickers, s.TradeCode)
	}

	// Инициализация SMA калькулятора
	smaCalculator := sma.NewSMACalculator(smaStore)

	// Инициализация Momentum калькулятора
	var momentumStore store.MomentumStoreInterface = store.NewMomentumStore(db)
	momentumCalculator := momentum.NewMomentumCalculator(smaStore, securitiesStore, momentumStore)

	// Инициализация DividendStore
	dividendStore := store.NewDividendStore(db)
	executionStore := store.NewExecutionStore(db)
	dealStore := store.NewDealStore(db)

	// Создание Factory для торговых систем
	momentumTS, err := trading_system.NewMomentumTS("config/trading_systems/momentum.yaml", momentumStore, priceCandleStore, tradingDateStore, executionStore, dealStore, nil)
	if err != nil {
		log.Printf("Warning: could not create MomentumTS: %v", err)
	}
	_, err = trading_system.NewSimpleTS("config/trading_systems/simple.yaml", priceCandleStore, executionStore, dealStore)
	if err != nil {
		log.Printf("Warning: could not create SimpleTS: %v", err)
	}

	tsFactory := tsfactory.NewFactory(momentumTS)

	// Создание модели
	model := matador.NewModel(priceLoader, tradingDateCalc, securitiesStore, smaCalculator, momentumCalculator, dividendStore, tsFactory, priceCandleStore, priceProvider)

	model.InstrumentGroups = store.NewInstrumentGroupReader(db)

	p := tea.NewProgram(model)

	// Канал для обработки сигналов завершения
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Запуск программы в отдельной горутине для параллельной обработки сигналов
	go func() {
		if _, err := p.Run(); err != nil {
			fmt.Printf("Ошибка: %v", err)
		}
	}()

	// Ожидаем сигнал для корректного завершения
	<-sigCh
	signal.Stop(sigCh)

	// Отправляем команду завершения в BubbleTea
	p.Quit()

	// Даём время на корректное завершение
	time.Sleep(100 * time.Millisecond)
}
