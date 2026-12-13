package di

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/future_rtc"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/simple"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/trend_check"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/trends"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/universal_classic"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/multi_strategy"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/config"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// BuildContainer создаёт контейнер с зависимостями для DivFarming TS
func BuildContainer() (*Container, error) {
	c := New()

	// 1. Подключение к БД
	db, err := initDB()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to DB: %w", err)
	}
	containerReady := false
	defer func() {
		if !containerReady {
			_ = db.Close()
		}
	}()
	c.Register("db", db)

	// 2. Stores
	dividendStore := store.NewDividendStore(db)
	priceCandleStore := store.NewPriceCandleStore(db)
	securitiesStore := store.NewSecurities(db)
	executionStore := store.NewExecutionStore(db)
	dealStore := store.NewDealStore(db)
	momentumStore := store.NewMomentumStore(db)
	tradingDatesStore := store.NewTradingDateStore(db)
	reportStore := store.NewReportStore(db)
	labelStore := store.NewExecutionLabelStore(db)
	featureImportanceStore := store.NewFeatureImportanceStore(db)
	c.Register("dividendStore", dividendStore)
	c.Register("priceCandleStore", priceCandleStore)
	c.Register("securitiesStore", securitiesStore)
	c.Register("executionStore", executionStore)
	c.Register("dealStore", dealStore)
	c.Register("momentumStore", momentumStore)
	c.Register("tradingDatesStore", tradingDatesStore)
	c.Register("reportStore", reportStore)
	c.Register("labelStore", labelStore)
	c.Register("featureImportanceStore", featureImportanceStore)
	reportGen := report.NewReportGenerator(reportStore)
	c.Register("reportGenerator", reportGen)

	dealFactory := deals.NewFactory()
	c.Register("dealFactory", dealFactory)

	gluerInstance := gluer.NewGluer()
	c.Register("gluer", gluerInstance)

	divFarmingTS, err := trading_system.NewDivFarmingTS(
		config.DivFarmingConfigPath,
		c.MustResolve("dividendStore").(store.DividendStore),
		c.MustResolve("priceCandleStore").(store.PriceCandleStoreInterface),
		reportGen,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create DivFarmingTS: %w", err)
	}
	c.Register("divFarmingTS", divFarmingTS)

	divFarmingLongTS, err := trading_system.NewDivFarmingLongTS(
		config.DivFarmingLongConfigPath,
		c.MustResolve("dividendStore").(store.DividendStore),
		c.MustResolve("priceCandleStore").(store.PriceCandleStoreInterface),
		reportGen,
		c.MustResolve("executionStore").(*store.ExecutionStore),
		c.MustResolve("dealStore").(*store.DealStore),
		trading_system.PublicationDependencies{TradingDates: tradingDatesStore, Generator: reportGen},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create DivFarmingLongTS: %w", err)
	}
	c.Register("divFarmingLongTS", divFarmingLongTS)

	divFarmingMomentumTS, err := trading_system.NewDivFarmingMomentumTS(
		config.DivFarmingMomentumConfigPath,
		c.MustResolve("dividendStore").(store.DividendStore),
		c.MustResolve("priceCandleStore").(store.PriceCandleStoreInterface),
		reportGen,
		c.MustResolve("executionStore").(*store.ExecutionStore),
		c.MustResolve("dealStore").(*store.DealStore),
		trading_system.PublicationDependencies{TradingDates: tradingDatesStore, Generator: reportGen},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create DivFarmingMomentumTS: %w", err)
	}
	c.Register("divFarmingMomentumTS", divFarmingMomentumTS)

	futuresUniversalClassicTS, err := universal_classic.NewFuturesUniversalClassicTS(
		config.FuturesUniversalClassicConfigPath,
		c.MustResolve("securitiesStore").(*store.SecuritiesStore),
		dealFactory,
		gluerInstance,
		reportGen,
		c.MustResolve("executionStore").(*store.ExecutionStore),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create FuturesUniversalClassicTS: %w", err)
	}
	c.Register("futuresUniversalClassicTS", futuresUniversalClassicTS)

	futuresSimpleTS, err := simple.NewFuturesSimpleTS(
		config.FuturesSimpleConfigPath,
		c.MustResolve("securitiesStore").(*store.SecuritiesStore),
		dealFactory,
		gluerInstance,
		reportGen,
		c.MustResolve("executionStore").(*store.ExecutionStore),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create FuturesSimpleTS: %w", err)
	}
	c.Register("futuresSimpleTS", futuresSimpleTS)

	futuresRTC, err := future_rtc.NewFuturesRTC(
		config.FuturesRTCConfigPath,
		c.MustResolve("securitiesStore").(*store.SecuritiesStore),
		dealFactory,
		gluerInstance,
		reportGen,
		c.MustResolve("executionStore").(*store.ExecutionStore),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create FuturesRTC: %w", err)
	}
	c.Register("futuresRTC", futuresRTC)

	momentumTS, err := trading_system.NewMomentumTS(
		config.MomentumConfigPath,
		c.MustResolve("momentumStore").(store.MomentumStoreInterface),
		c.MustResolve("priceCandleStore").(store.PriceCandleStoreInterface),
		c.MustResolve("tradingDatesStore").(store.TradingDateStoreInterface),
		c.MustResolve("executionStore").(*store.ExecutionStore),
		c.MustResolve("dealStore").(*store.DealStore),
		reportGen,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create MomentumTS: %w", err)
	}
	c.Register("momentumTS", momentumTS)

	multiStrategyTS, err := multi_strategy.NewMultiStrategyTS(
		config.MultiStrategyConfigPath,
		c.MustResolve("executionStore").(*store.ExecutionStore),
		dealFactory,
		c.MustResolve("dealStore").(*store.DealStore),
		futuresUniversalClassicTS,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create MultiStrategyTS: %w", err)
	}
	c.Register("multiStrategyTS", multiStrategyTS)

	trendCheckTS, err := trend_check.NewTrendCheckTS(
		config.TrendCheckConfigPath,
		securitiesStore,
		dealFactory,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create TrendCheckTS: %w", err)
	}
	c.Register("trendCheckTS", trendCheckTS)

	simpleTrendTS, err := trends.NewSimpleTrendTS(
		config.SimpleTrendConfigPath,
		securitiesStore,
		dealFactory,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create SimpleTrendTS: %w", err)
	}
	c.Register("simpleTrendTS", simpleTrendTS)

	filteredTrendV1TS, err := trends.NewFilteredTrendV1TS(
		config.FilteredTrendV1ConfigPath,
		securitiesStore,
		dealFactory,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create FilteredTrendV1TS: %w", err)
	}
	c.Register("filteredTrendV1TS", filteredTrendV1TS)

	tsFactory := tsfactory.NewFactory(
		futuresSimpleTS,
		divFarmingTS,
		divFarmingLongTS,
		divFarmingMomentumTS,
		futuresUniversalClassicTS,
		futuresRTC,
		momentumTS,
		multiStrategyTS,
		trendCheckTS,
		simpleTrendTS,
		filteredTrendV1TS,
	)
	c.Register("tsFactory", tsFactory)

	executor := trading_system.NewTradingSystemExecutor(
		c.MustResolve("executionStore").(*store.ExecutionStore),
		c.MustResolve("dealStore").(*store.DealStore),
		c.MustResolve("reportStore").(*store.ReportStore),
		reportGen,
		tradingDatesStore,
	)
	c.Register("tsExecutor", executor)

	containerReady = true
	return c, nil
}

// initDB инициализирует подключение к БД
func initDB() (*sql.DB, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgresql://localhost:5432/shares_analyzer?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open DB: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}

	return db, nil
}
