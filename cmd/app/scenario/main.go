package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/scenario"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// projectRoot возвращает корневую директорию проекта
func projectRoot() string {
	// Пытаемся найти директорию с go.mod
	dir, err := os.Getwd()
	if err != nil {
		log.Printf("projectRoot: os.Getwd error: %v, using \".\"", err)
		return "."
	}
	log.Printf("projectRoot: start from %s", dir)

	// Ищем go.mod вверх по дереву
	for {
		if _, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil {
			log.Printf("projectRoot: found go.mod at %s", dir)
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			log.Printf("projectRoot: go.mod not found, using %s", dir)
			return dir
		}
		dir = parent
	}
}

func main() {
	// Флаги командной строки
	scenarioConfig := flag.String("config", "config/scenario/div_farming_allocation_to_keep_period.yaml", "Путь к конфигу сценария")
	flag.Parse()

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
	tradingDateStore := store.NewTradingDateStore(db)
	dividendStore := store.NewDividendStore(db)
	storeDB := store.NewStore(db)

	// Определяем корневую директорию проекта
	root := projectRoot()
	log.Printf("Корневая директория проекта: %s", root)
	scenario.SetProjectRoot(root)

	// Загрузка конфига сценария
	configPath := *scenarioConfig
	if !filepath.IsAbs(configPath) {
		configPath = filepath.Join(root, configPath)
	}
	log.Printf("Загрузка конфига сценария: %s", configPath)
	config, err := scenario.Load(configPath)
	if err != nil {
		log.Fatalf("Ошибка загрузки конфига сценария: %v", err)
	}

	log.Printf("Сценарий: %s", config.Description)

	// Регистрация фабрик ТС
	scenario.RegisterTradingSystem("div_farming", func(baseConfig string) (trading_system.TradingSystem, error) {
		if !filepath.IsAbs(baseConfig) {
			baseConfig = filepath.Join(root, baseConfig)
		}
		return trading_system.NewDivFarmingTS(baseConfig, dividendStore, priceCandleStore, nil, storeDB)
	})
	scenario.RegisterTradingSystem("momentum", func(baseConfig string) (trading_system.TradingSystem, error) {
		if !filepath.IsAbs(baseConfig) {
			baseConfig = filepath.Join(root, baseConfig)
		}
		return trading_system.NewMomentumTS(baseConfig, nil, priceCandleStore, tradingDateStore, storeDB)
	})
	/*
		scenario.RegisterTradingSystem("simple", func(baseConfig string) (trading_system.TradingSystem, error) {
			return trading_system.NewSimpleTS(baseConfig, priceCandleStore, storeDB)
		})
	*/

	reportGenerator := report.NewReportGenerator(report.ReportConfig{})
	divFarming, err := trading_system.NewDivFarmingTS(config.Scenarios[0].BaseConfig, dividendStore, priceCandleStore, reportGenerator, storeDB)
	if err != nil {
		log.Fatalf("Ошибка создания div_farming ТС %s", err)
	}

	tsFactory := tsfactory.NewFactory(divFarming)
	tsFactory, err = tsFactory.WithTradingSystem(divFarming.Name())
	if err != nil {
		log.Fatalf("Ошибка установки ативной ТС div_farming %s", err)
	}

	// Создание и выполнение executor
	executor := scenario.NewExecutor(securitiesStore, tsFactory, dividendStore, priceCandleStore)
	executor.SetEnablePriceCache(config.EnablePriceCache)
	executor.SetPriceCacheWorkers(config.PriceCacheWorkers)
	if err := executor.Execute(ctx, config); err != nil {
		log.Fatalf("Ошибка выполнения сценария: %v", err)
	}

	// Ожидаем сигнал для корректного завершения
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("Завершение работы")
}
