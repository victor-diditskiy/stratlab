package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"time"

	randomforest "github.com/malaschitz/randomForest"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

var (
	featureNames = []string{
		"start_window_time", "end_window_time", "open_deal_time", "close_deal_time",
		"long_threshold", "short_threshold", "close_before_weekend",
		"take_profit", "stop_loss",
	}

	metricNamesList = []string{
		"max_drawdown_percent",
		"max_drawdown_period_days",
		"max_consecutive_losses",
		"avg_win_percent",
		"avg_loss_percent",
		"profit_factor",
		"recovery_factor",
		"deal_count",
		"avg_profit_percent",
		"win_percent",
	}
	metricNames = map[string]*metricDistributionConfig{
		"profit_factor": {
			DistributionType: "equal_intervals",
			Direction:        "ASC",
			Classes:          4,
		},
		"recovery_factor": {
			DistributionType: "equal_intervals",
			Direction:        "ASC",
			Classes:          3,
		},
		"avg_profit_percent": {
			DistributionType: "equal_intervals",
			Direction:        "ASC",
			Classes:          4,
		},
		"deal_count": {
			Direction:        "ASC",
			DistributionType: "equal_intervals",
			Classes:          2,
		},
		"max_drawdown_percent": {
			DistributionType: "equal_intervals",
			Direction:        "DESC",
			Classes:          3,
		},
		"max_drawdown_period_days": {
			DistributionType: "equal_intervals",
			Direction:        "DESC",
			Classes:          4,
		},
		"win_percent": {
			DistributionType: "equal_intervals",
			Direction:        "ASC",
			Classes:          3,
		},
		"max_consecutive_losses": {
			DistributionType: "equal_intervals",
			Direction:        "DESC",
			Classes:          3,
		},
		"avg_win_percent": {
			DistributionType: "equal_intervals",
			Direction:        "ASC",
			Classes:          3,
		},
		"avg_loss_percent": {
			DistributionType: "equal_intervals",
			Direction:        "ASC",
			Classes:          3,
		},
	}
)

type metricDistributionConfig struct {
	DistributionType string `json:"distribution_type"`
	Direction        string `json:"direction"`
	Classes          int    `json:"classes"`
}

type metricData struct {
	vector       []int
	distribution *store.MetricDistribution
	config       *metricDistributionConfig
}

type metricsData map[string]*metricData

func main() {
	batchSize := flag.Int("batch", 50000, "batch size for loading data")
	tsName := flag.String("ts", "FuturesUniversalClassic", "trading system name")
	flag.Parse()

	ctx := context.Background()

	// Создание контейнера зависимостей
	c, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания контейнера: %v", err)
	}
	defer c.DB().Close()

	reportStore := store.NewReportStore(c.DB())
	featureImportanceStore := store.NewFeatureImportanceStore(c.DB())

	dates := []string{
		"2022-06-01 00:00:00 +0000 UTC",
		"2023-06-01 00:00:00 +0000 UTC",
		"2024-06-01 00:00:00 +0000 UTC",
		"2025-06-01 00:00:00 +0000 UTC",
	}

	for _, date := range dates {
		println(fmt.Sprintf("handling date %s", date))

		parameters := map[string][]interface{}{
			"date_from": {date},
		}
		// Загрузка данных
		fmt.Printf("Загрузка данных для %s...\n", *tsName)
		startLoad := time.Now()

		paramsMatrix, metrics, err := loadData(ctx, reportStore, *tsName, parameters, *batchSize)
		if err != nil {
			log.Fatalf("failed to load data: %v", err)
		}

		loadDuration := time.Since(startLoad)
		fmt.Printf("Загружено записей: %d, время загрузки: %v\n", len(paramsMatrix), loadDuration)

		if len(paramsMatrix) == 0 {
			fmt.Println("Нет данных для анализа")
			return
		}

		// Feature Names
		// Используем типизированную структуру Features (map[MetricName]map[FeatureName]int)
		resMatrix := map[string]store.Features{}

		executionCount := len(paramsMatrix)

		// Фильтры для БД - FeatureImportanceFilters использует map[string]string
		fiFilters := store.FeatureImportanceFilters{
			TSName:     *tsName,
			Type:       "malaschitz/randomForest",
			MetricName: "",
			Parameters: parameters,
		}

		for metricName, values := range metrics {
			fmt.Println(fmt.Sprintf("\n=== Метрика: %s ===\n", metricName))

			configStr, err := json.Marshal(values.config)
			if err != nil {
				log.Fatalf("failed to marshal config: %v", err)
			}

			fiFilters.MetricName = metricName
			fiFilters.Distribution = string(configStr)

			existing, err := featureImportanceStore.GetFeatureImportance(ctx, fiFilters)
			if err != nil {
				log.Fatalf("failed to get feature importance: %v", err)
			}
			if existing != nil {
				fmt.Printf("Метрика %s уже рассчитана, пропускаем\n", metricName)
				continue
			}

			startTrain := time.Now()

			importances, tips := randomforest.BorutaDefault(paramsMatrix, values.vector)

			duration := time.Since(startTrain)
			fmt.Println(fmt.Sprintf("Время расчёта: %v\n", duration))

			// Сортировка по важности
			type importance struct {
				name  string
				value int
			}
			var sorted []importance
			for i, imp := range importances {
				sorted = append(sorted, importance{featureNames[i], imp})
			}
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].value > sorted[j].value
			})

			features := store.Features{}
			for i := 0; i < len(importances); i++ {
				featureName := store.FeatureName(featureNames[i])
				features[featureName] = importances[i]
			}

			resMatrix[metricName] = features

			// Вывод результатов
			fmt.Println(fmt.Sprintf("Feature Importance:"))
			for _, imp := range sorted {
				fmt.Println(fmt.Sprintf("  %s: %d\n", imp.name, imp.value))
			}

			fmt.Println(fmt.Sprintf("Tips: %+v\n", tips))

			fi := &store.FeatureImportance{
				ID:             "",
				TSName:         fiFilters.TSName,
				Type:           fiFilters.Type,
				MetricName:     metricName,
				Parameters:     parameters,
				Distribution:   string(configStr),
				Data:           features,
				ExecutionCount: executionCount,
			}
			// Сохраняем сразу после расчёта
			err = featureImportanceStore.SaveFeatureImportance(ctx, fi)
			if err != nil {
				log.Fatalf("failed to save feature importance: %v", err)
			}
			fmt.Printf("Метрика %s сохранена\n", metricName)
		}

		// Вывод результатов в консоль
		for metricName, features := range resMatrix {
			println(string(metricName))
			for featureName, value := range features {
				println(fmt.Sprintf("\t%s: %d", featureName, value))
			}
		}

		// Для тестирования - получение из БД
		stored, err := featureImportanceStore.GetFeatureImportance(ctx, fiFilters)
		if err != nil {
			log.Fatalf("failed to get feature importance: %v", err)
		}
		if stored != nil {
			fmt.Printf("Сохранено записей: %d, метрик: %d\n", stored.ExecutionCount, len(stored.Data))
		}
	}

}

func loadData(ctx context.Context, reportStore *store.ReportStore, tsName string, parameters map[string][]interface{}, batchSize int) ([][]float64, metricsData, error) {
	paramsMatrix := make([][]float64, 0, 642096)

	reportFilter := store.GeneralReportFiltersV2{
		TSName:     tsName,
		Parameters: parameters,
		BatchSize:  batchSize,
		Cursor:     "",
	}
	metricsDataVal := make(metricsData, len(metricNames))
	for _, metricName := range metricNamesList {
		metricConfig := metricNames[metricName]
		distr, err := reportStore.GetMetricDistribution(ctx, metricName, reportFilter, metricConfig.Direction)
		if err != nil {
			log.Fatalf("failed to get metric distribution for %s: %v", err, metricName)
		}

		println(fmt.Sprintf("got metric %s distribution", metricName))

		metricsDataVal[metricName] = &metricData{
			vector:       make([]int, 0, 642096),
			distribution: distr,
			config:       metricConfig,
		}
	}

	var cursor string
	for {
		reportFilter.Cursor = cursor
		reports, nextCursor, err := reportStore.FindGeneralByV2(ctx, reportFilter)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to fetch batch: %w", err)
		}

		if len(reports) == 0 {
			break
		}

		// Обработка каждой записи
		for _, r := range reports {
			// Парсинг idempotencyKey
			params := store.ParseIdempotencyKey(r.IdempotencyKey)

			// Параметры
			row := make([]float64, 9)
			for i, name := range featureNames {
				v, ok := params[name]
				if !ok {
					return nil, nil, fmt.Errorf("param %s not found", name)
				}

				switch name {
				case "start_window_time":
					row[i] = parseInt(v)
				case "end_window_time":
					row[i] = parseInt(v)
				case "open_deal_time":
					row[i] = parseInt(v)
				case "close_deal_time":
					row[i] = parseInt(v)
				case "long_threshold":
					row[i] = parseFloat(v)
				case "short_threshold":
					row[i] = parseFloat(v)
				case "close_before_weekend":
					row[i] = parseBool(v)
				case "take_profit":
					row[i] = parseFloat(v)
				case "stop_loss":
					row[i] = parseFloat(v)

				}
			}

			paramsMatrix = append(paramsMatrix, row)

			{
				// Метрики
				md := metricsDataVal["profit_factor"]
				md.vector = append(metricsDataVal["profit_factor"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.ProfitFactor))
			}
			{
				md := metricsDataVal["recovery_factor"]
				md.vector = append(metricsDataVal["recovery_factor"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.AvgLossPercent))
			}
			{
				md := metricsDataVal["deal_count"]
				md.vector = append(metricsDataVal["deal_count"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.DealCount))
			}
			{
				md := metricsDataVal["max_drawdown_percent"]
				md.vector = append(metricsDataVal["max_drawdown_percent"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.MaxDrawdownPercent))
			}
			{
				md := metricsDataVal["max_drawdown_period_days"]
				md.vector = append(metricsDataVal["max_drawdown_period_days"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.MaxDrawdownPeriodDays))
			}
			{
				md := metricsDataVal["avg_profit_percent"]
				md.vector = append(metricsDataVal["avg_profit_percent"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.AvgProfitPercent))
			}
			{
				md := metricsDataVal["win_percent"]
				md.vector = append(metricsDataVal["win_percent"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.WinPercent))
			}
			{
				md := metricsDataVal["max_consecutive_losses"]
				md.vector = append(metricsDataVal["max_consecutive_losses"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.MaxConsecutiveLosses))
			}
			{
				md := metricsDataVal["avg_win_percent"]
				md.vector = append(metricsDataVal["avg_win_percent"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.AvgWinPercent))
			}
			{
				md := metricsDataVal["avg_loss_percent"]
				md.vector = append(metricsDataVal["avg_loss_percent"].vector, CalculateClass(md.config.Classes, md.config.Direction, md.distribution, r.Data.AvgLossPercent))
			}
		}

		// Проверяем, есть ли ещё данные
		if nextCursor == "" {
			break
		}
		cursor = nextCursor
	}

	return paramsMatrix, metricsDataVal, nil
}

// Number - ограничение для числовых типов
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// CalculateClass - универсальная функция для любого числового типа
func CalculateClass[T Number](classes int, direction string, distr *store.MetricDistribution, val T) int {
	// Преобразуем процентили в тип T для сравнения
	p25 := T(distr.P25)
	p35 := T(distr.P35)
	p50 := T(distr.P50)
	p65 := T(distr.P65)
	p75 := T(distr.P75)

	switch classes {
	case 4:
		if direction == "ASC" {
			if val < p25 {
				return 0
			} else if val >= p25 && val < p50 {
				return 1
			} else if val >= p50 && val < p75 {
				return 2
			} else { // val >= p75
				return 3
			}
		} else {
			if val > p25 {
				return 0
			} else if val <= p25 && val > p50 {
				return 1
			} else if val <= p50 && val > p75 {
				return 2
			} else { // val >= p75
				return 3
			}
		}
	case 3: // 3 classes
		if direction == "ASC" {
			if val < p35 {
				return 0
			} else if val >= p35 && val < p65 {
				return 1
			} else { // val >= p65
				return 2
			}
		} else {
			if val > p35 {
				return 0
			} else if val <= p35 && val > p65 {
				return 1
			} else { // val <= p65
				return 2
			}
		}
	default: // 2 classes
		if direction == "ASC" {
			if val < p50 {
				return 0
			} else {
				return 1
			}
		} else {
			if val > p50 {
				return 0
			} else {
				return 1
			}
		}
	}
}

// Расчитывает классы для поиска экстремумом в распределении метрик
// 0 - 0-50%%
// 1 - 50%%-90%%
// 2 - 90%%-99%%
// 3 - > 99%%
func calculateTopClassByFloat(classes int, distr *store.MetricDistribution, val float64) int {
	switch classes {
	case 4:
	default: // 3 classes

	}
	if val < distr.P50 {
		return 0 // < 50%%
	} else if val >= distr.P50 && val < distr.P90 {
		return 1 // < 90%%
	} else if val >= distr.P90 && val < distr.P99 {
		return 2 // < 99%%
	} else if val >= distr.P99 {
		return 3 // < %%
	}

	return 0
}

// Расчитывает классы для поиска экстремумом в распределении метрик
// 0 - 0-50%%
// 1 - 50%%-90%%
// 2 - 90%%-99%%
// 3 - > 99%%
func calculateTopClassByInt(distr *store.MetricDistribution, val int) int {
	if val < int(distr.P50) {
		return 0 // < 50%%
	} else if val >= int(distr.P50) && val < int(distr.P90) {
		return 1 // < 90%%
	} else if val >= int(distr.P90) && val < int(distr.P99) {
		return 2 // < 99%%
	} else if val >= int(distr.P99) {
		return 3 // < %%
	}

	return 0
}

func parseInt(s string) float64 {
	if s == "" {
		return 0
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return float64(v)
}

func parseFloat(s string) float64 {
	if s == "" {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return v
}

func parseBool(s string) float64 {
	if s == "true" || s == "1" {
		return 1
	}
	return 0
}
