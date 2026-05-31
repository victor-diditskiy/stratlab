package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/stretchr/testify/require"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/scenario"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	ts "github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

func getDivFarmingTSConfig() *ts.DivFarmingConfig {
	startCapital := 300_000.0
	commissionRate := 0.00049
	marginCommissionRate := 0.0
	allocationPerPosition := 1.0

	return &ts.DivFarmingConfig{
		StartCapital:                 &startCapital,
		CommissionRate:               &commissionRate,
		MarginCommissionRate:         &marginCommissionRate,
		AllocationPerPosition:        &allocationPerPosition,
		FilterByBroker:               "alfa",
		OpenAfterCutOffDays:          0,
		KeepPeriod:                   3,
		EntryCandle:                  30,
		ExitCandle:                   30,
		EnableSlippage:               true,
		KeepPositionIf0DayIsNegative: false,
		SkipMorningSession:           false,
		OnlyMorningSession:           false,
		Blacklist:                    []string{},
	}
}

func TestDivFarmingScenario(t *testing.T) {
	// Подключение к БД
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgresql://localhost:5432/shares_analyzer?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Skipf("Пропуск теста: не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skipf("Пропуск теста: не удалось пинговать БД: %v", err)
	}

	ctx := context.Background()

	// Инициализация stores
	dividendStore := store.NewDividendStore(db)
	priceCandleStore := store.NewPriceCandleStore(db)
	securitiesStore := store.NewSecurities(db)

	// Конфиг сценария (захардкожен как в div_farming_allocation_to_keep_period.yaml)
	config := &scenario.ScenarioConfig{
		Description: "Тестовый сценарий для div_farming",
		Scenarios: []scenario.Scenario{
			{
				Name:          "Тест аллокации и периода удержания",
				Status:        scenario.StatusEnabled,
				TradingSystem: "div_farming",
				BaseConfig:    "config/trading_systems/div_farming.yaml",
				Parameters: []scenario.Parameter{
					{
						Name:        "allocation_per_position",
						Progression: scenario.ProgressionAddition,
						Factor:      0.25,
						StartValue:  0.5,
						Iterations:  2,
					},
					{
						Name:        "keep_period",
						Progression: scenario.ProgressionAddition,
						Factor:      1,
						StartValue:  0,
						Iterations:  2,
					},
				},
			},
		},
	}

	// Валидация конфига
	if err := config.Validate(); err != nil {
		t.Fatalf("Ошибка валидации конфига: %v", err)
	}

	reportGenerator := report.NewReportGenerator(report.ReportConfig{})
	divFarming, err := ts.NewDivFarmingTS(config.Scenarios[0].BaseConfig, dividendStore, priceCandleStore, reportGenerator)
	require.NoError(t, err)

	tsFactory := tsfactory.NewFactory(divFarming)
	tsFactory, err = tsFactory.WithTradingSystem(divFarming.Name())
	require.NoError(t, err)

	// Создание executor
	executor := scenario.NewExecutor(securitiesStore, tsFactory, nil, nil)

	// Выполнение с периодами from/to
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC)

	err = executor.ExecuteWithPeriod(ctx, config, from, to)
	if err != nil {
		t.Fatalf("Ошибка выполнения сценария: %v", err)
	}

	fmt.Println("Сценарий выполнен успешно")
}

func TestGetDivFarmingTSConfig(t *testing.T) {
	cfg := getDivFarmingTSConfig()

	if cfg.StartCapital == nil {
		t.Error("StartCapital не должен быть nil")
	}
	if *cfg.StartCapital != 300000 {
		t.Errorf("Expected StartCapital=300000, got %v", *cfg.StartCapital)
	}

	if cfg.CommissionRate == nil || *cfg.CommissionRate != 0.00049 {
		t.Errorf("Expected CommissionRate=0.00049, got %v", cfg.CommissionRate)
	}

	if cfg.FilterByBroker != "alfa" {
		t.Errorf("Expected FilterByBroker=alfa, got %s", cfg.FilterByBroker)
	}

	if cfg.KeepPeriod != 3 {
		t.Errorf("Expected KeepPeriod=3, got %d", cfg.KeepPeriod)
	}

	if cfg.EntryCandle != 30 {
		t.Errorf("Expected EntryCandle=30, got %d", cfg.EntryCandle)
	}

	if cfg.ExitCandle != 30 {
		t.Errorf("Expected ExitCandle=30, got %d", cfg.ExitCandle)
	}

	if !cfg.EnableSlippage {
		t.Error("Expected EnableSlippage=true")
	}

	if cfg.KeepPositionIf0DayIsNegative {
		t.Error("Expected KeepPositionIf0DayIsNegative=false")
	}

	if cfg.SkipMorningSession {
		t.Error("Expected SkipMorningSession=false")
	}

	if cfg.OnlyMorningSession {
		t.Error("Expected OnlyMorningSession=false")
	}

	if len(cfg.Blacklist) != 0 {
		t.Errorf("Expected empty Blacklist, got %v", cfg.Blacklist)
	}
}
