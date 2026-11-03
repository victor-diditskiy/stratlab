package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/wlattner/rf/forest"
)

const libType = "wlattner/rf"

var (
	featureNames = []string{
		"start_window_time", "end_window_time", "open_deal_time", "close_deal_time",
		"long_threshold", "short_threshold", "close_before_weekend",
		"take_profit", "stop_loss",
	}

	metricNamesList = []string{
		"profit_factor",
		"deal_count",
		"max_drawdown_percent",
		"avg_profit_percent",
		"win_percent",
		"max_consecutive_losses",
		"avg_win_percent",
		"avg_loss_percent",
	}
	metricNames = map[string]string{
		"profit_factor":          "ASC",
		"deal_count":             "ASC",
		"max_drawdown_percent":   "DESC",
		"avg_profit_percent":     "ASC",
		"win_percent":            "ASC",
		"max_consecutive_losses": "ASC",
		"avg_win_percent":        "ASC",
		"avg_loss_percent":       "ASC",
	}
)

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

	parameters := map[string][]interface{}{
		"date_from": {"2023-06-01 00:00:00 +0000 UTC"},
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
	executionCount := len(paramsMatrix)

	// Фильтры для БД
	fiFilters := store.FeatureImportanceFilters{
		TSName:     *tsName,
		Type:       libType,
		Parameters: parameters,
	}

	for metricName, values := range metrics {
		fmt.Printf("\n=== Метрика: %s ===\n", metricName)

		fiFilters.MetricName = metricName

		existing, err := featureImportanceStore.GetFeatureImportance(ctx, fiFilters)
		if err != nil {
			log.Fatalf("failed to get feature importance: %v", err)
		}
		if existing != nil {
			fmt.Printf("Метрика %s уже рассчитана, пропускаем\n", metricName)
			continue
		}

		startTrain := time.Now()

		// Конвертируем []int в []string для wlattner/rf
		labels := make([]string, len(values.vector))
		for i, v := range values.vector {
			labels[i] = strconv.Itoa(v)
		}

		// Используем wlattner/rf классификатор
		clf := forest.NewClassifier(
			forest.NumTrees(100),
			forest.MaxFeatures(-1),
			forest.MinSplit(2),
			forest.MinLeaf(1),
			forest.MaxDepth(-1),
			forest.Impurity(forest.Gini),
			forest.NumWorkers(1),
		)

		// Обучаем модель
		clf.Fit(paramsMatrix, labels)

		duration := time.Since(startTrain)
		fmt.Printf("Время расчёта: %v\n", duration)

		// Получаем важность признаков
		importances := clf.VarImp()

		// Сортировка по важности
		type importance struct {
			name  string
			value float64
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
			features[featureName] = int(importances[i] * 100) // масштабируем в проценты
		}

		// Вывод результатов
		fmt.Println("Feature Importance:")
		for _, imp := range sorted {
			fmt.Printf("  %s: %.2f\n", imp.name, imp.value)
		}

		// Сохраняем сразу после расчёта
		err = featureImportanceStore.SaveFeatureImportance(ctx, &store.FeatureImportance{
			TSName:         fiFilters.TSName,
			Type:           fiFilters.Type,
			MetricName:     metricName,
			Parameters:     fiFilters.Parameters,
			Distribution:   fiFilters.Distribution,
			Data:           features,
			ExecutionCount: executionCount,
		})
		if err != nil {
			log.Fatalf("failed to save feature importance: %v", err)
		}
		fmt.Printf("Метрика %s сохранена\n", metricName)
	}

	// Для тестирования - получение из БД
	stored, err := featureImportanceStore.GetFeatureImportance(ctx, fiFilters)
	if err != nil {
		log.Fatalf("failed to get feature importance: %v", err)
	}
	if stored != nil {
		fmt.Printf("Сохранено записей: %d\n", stored.ExecutionCount)
	}
}

type metricData struct {
	vector       []int
	distribution *store.MetricDistribution
}
type metricsData map[string]*metricData

func loadData(ctx context.Context, reportStore *store.ReportStore, tsName string, parameters map[string][]interface{}, batchSize int) ([][]float64, metricsData, error) {
	paramsMatrix := make([][]float64, 0, 642096)

	reportFilter := store.GeneralReportFiltersV2{
		TSName:     tsName,
		Parameters: parameters,
		BatchSize:  batchSize,
		Cursor:     "",
	}
	metricsDataVal := make(metricsData, len(metricNames))
	for metricName, direction := range metricNames {
		distr, err := reportStore.GetMetricDistribution(ctx, metricName, reportFilter, direction)
		if err != nil {
			log.Fatalf("failed to get metric distribution for %s: %v", metricName, err)
		}
		metricsDataVal[metricName] = &metricData{
			vector:       make([]int, 0, 642096),
			distribution: distr,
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
				md.vector = append(metricsDataVal["profit_factor"].vector, calculateClassByFloat(md.distribution, r.Data.ProfitFactor))
			}
			{
				md := metricsDataVal["deal_count"]
				md.vector = append(metricsDataVal["deal_count"].vector, calculateClassByInt(md.distribution, r.Data.DealCount))
			}
			{
				md := metricsDataVal["max_drawdown_percent"]
				md.vector = append(metricsDataVal["max_drawdown_percent"].vector, calculateClassByFloat(md.distribution, r.Data.MaxDrawdownPercent))
			}
			{
				md := metricsDataVal["avg_profit_percent"]
				md.vector = append(metricsDataVal["avg_profit_percent"].vector, calculateClassByFloat(md.distribution, r.Data.AvgProfitPercent))
			}
			{
				md := metricsDataVal["win_percent"]
				md.vector = append(metricsDataVal["win_percent"].vector, calculateClassByFloat(md.distribution, r.Data.WinPercent))
			}
			{
				md := metricsDataVal["max_consecutive_losses"]
				md.vector = append(metricsDataVal["max_consecutive_losses"].vector, calculateClassByInt(md.distribution, r.Data.MaxConsecutiveLosses))
			}
			{
				md := metricsDataVal["avg_win_percent"]
				md.vector = append(metricsDataVal["avg_win_percent"].vector, calculateClassByFloat(md.distribution, r.Data.AvgWinProfit))
			}
			{
				md := metricsDataVal["avg_loss_percent"]
				md.vector = append(metricsDataVal["avg_loss_percent"].vector, calculateClassByFloat(md.distribution, r.Data.AvgLossPercent))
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

func calculateClassByFloat(distr *store.MetricDistribution, val float64) int {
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

func calculateClassByInt(distr *store.MetricDistribution, val int) int {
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
