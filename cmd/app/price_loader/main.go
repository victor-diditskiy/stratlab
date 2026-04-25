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

	tea "github.com/charmbracelet/bubbletea"
	_ "github.com/lib/pq"
	pl "github.com/victor-diditskiy/finam-downloader/internal/console/price_loader"
	"github.com/victor-diditskiy/finam-downloader/internal/debug"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/price/loader"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_dates"
)

func main() {
	// Флаги командной строки
	calcTradingDates := flag.Bool("calc-trading-dates", false, "Рассчитать торговые даты из price_candles")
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
	securitiesStore := store.NewSecurities(db)
	priceCandleStore := store.NewPriceCandleStore(db)

	// Инициализация calculator для торговых дат
	tradingDateCalc := trading_dates.NewCalculator(db)

	// Расчёт торговых дат, если запрошено
	if *calcTradingDates {
		fmt.Println("Расчёт торговых дат...")
		calculator := trading_dates.NewCalculator(db)
		if err := calculator.Calculate(ctx); err != nil {
			fmt.Printf("Ошибка расчёта торговых дат: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Расчёт торговых дат завершён")
		return
	}

	// Инициализация провайдера
	moexClient := exporter.NewDefaultMoexClient()
	priceProvider := provider.NewMoexProvider(moexClient, provider.NewConverter())

	// Инициализация loader
	priceLoader := loader.NewLoader(securitiesStore, priceCandleStore, priceProvider)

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

	// Создание модели
	model := pl.NewModelWithSecuritiesStore(tickers, priceLoader, tradingDateCalc, securitiesStore)

	p := tea.NewProgram(model)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Ошибка: %v", err)
	}
}
