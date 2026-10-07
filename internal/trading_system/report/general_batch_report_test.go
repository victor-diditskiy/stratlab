package report

import (
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"strings"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestGenerateBatchReport_Values(t *testing.T) {
	gen := NewReportGenerator(nil)

	// Батч 1: SBER (1000 profit) + GAZP (500 profit) = 1500 total
	dealsBatch1 := []*deals.Deal{
		{
			Ticker:     "SBER",
			Type:       deals.LongType,
			InDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			Profit:     1000,
			ProfitRel:  0.01,
			MFE:        1500,
			MAE:        200,
			MFERel:     0.015,
			MAERel:     -0.002,
			Commission: 10,
		},
		{
			Ticker:     "GAZP",
			Type:       deals.LongType,
			InDate:     time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			Profit:     500,
			ProfitRel:  0.005,
			MFE:        800,
			MAE:        100,
			MFERel:     0.008,
			MAERel:     -0.001,
			Commission: 10,
		},
	}

	// Батч 2: LKOH (2000 profit)
	dealsBatch2 := []*deals.Deal{
		{
			Ticker:     "LKOH",
			Type:       deals.LongType,
			InDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			Profit:     2000,
			ProfitRel:  0.02,
			MFE:        2500,
			MAE:        100,
			MFERel:     0.025,
			MAERel:     -0.001,
			Commission: 10,
		},
	}

	batchConfig := &GeneralBatchReportConfig{
		Batches: []GeneralBatchReportItem{
			{Context: t67BatchContext(), Code: "app=0.5,kp=0", DealList: dealsBatch1},
			{Context: t67BatchContext(), Code: "app=0.5,kp=1", DealList: dealsBatch2},
		},
	}

	rawReport, err := gen.GenerateBatchReport(batchConfig)
	if err != nil {
		t.Fatalf("GenerateBatchReport failed: %v", err)
	}

	if len(rawReport) == 0 {
		t.Fatal("expected non-empty report")
	}

	// Создаём map для удобного поиска значений по названию метрики
	metricValues := make(map[string][]string)
	for _, row := range rawReport {
		if len(row) >= 3 {
			metricName := row[0]
			values := row[1:]
			metricValues[metricName] = values
		}
	}

	// Проверяем "Чистый П/У" - batch1: 1500, batch2: 2000 (без вычитания комиссии)
	profitRow, ok := metricValues["Чистый П/У"]
	if !ok {
		t.Error("expected to find 'Чистый П/У' metric")
	} else {
		if len(profitRow) != 2 {
			t.Errorf("expected 2 values for 'Чистый П/У', got %d", len(profitRow))
		} else {
			// Batch1: 1000 + 500 = 1500
			if !strings.Contains(profitRow[0], "1500") && !strings.Contains(profitRow[0], "+1500") {
				t.Errorf("batch1 'Чистый П/У' expected ~1500, got %s", profitRow[0])
			}
			// Batch2: 2000
			if !strings.Contains(profitRow[1], "2000") && !strings.Contains(profitRow[1], "+2000") {
				t.Errorf("batch2 'Чистый П/У' expected ~2000, got %s", profitRow[1])
			}
		}
	}

	// Проверяем "Количество сделок" - batch1: 2, batch2: 1
	dealCountRow, ok := metricValues["Количество сделок"]
	if !ok {
		t.Error("expected to find 'Количество сделок' metric")
	} else {
		if len(dealCountRow) != 2 {
			t.Errorf("expected 2 values for 'Количество сделок', got %d", len(dealCountRow))
		} else {
			if dealCountRow[0] != "2" {
				t.Errorf("batch1 'Количество сделок' expected 2, got %s", dealCountRow[0])
			}
			if dealCountRow[1] != "1" {
				t.Errorf("batch2 'Количество сделок' expected 1, got %s", dealCountRow[1])
			}
		}
	}

	// Проверяем "Комиссия" - batch1: 20, batch2: 10
	commissionRow, ok := metricValues["Комиссия"]
	if !ok {
		t.Error("expected to find 'Комиссия' metric")
	} else {
		if len(commissionRow) != 2 {
			t.Errorf("expected 2 values for 'Комиссия', got %d", len(commissionRow))
		} else {
			// Batch1: 10 + 10 = 20
			if !strings.Contains(commissionRow[0], "20") {
				t.Errorf("batch1 'Комиссия' expected 20, got %s", commissionRow[0])
			}
			// Batch2: 10
			if !strings.Contains(commissionRow[1], "10") {
				t.Errorf("batch2 'Комиссия' expected 10, got %s", commissionRow[1])
			}
		}
	}

	// Проверяем "Общий MFE" - batch1: 1500+800=2300, batch2: 2500
	mfeRow, ok := metricValues["Общий MFE"]
	if !ok {
		t.Error("expected to find 'Общий MFE' metric")
	} else {
		if len(mfeRow) != 2 {
			t.Errorf("expected 2 values for 'Общий MFE', got %d", len(mfeRow))
		} else {
			if !strings.Contains(mfeRow[0], "2300") {
				t.Errorf("batch1 'Общий MFE' expected 2300, got %s", mfeRow[0])
			}
			if !strings.Contains(mfeRow[1], "2500") {
				t.Errorf("batch2 'Общий MFE' expected 2500, got %s", mfeRow[1])
			}
		}
	}

	// Проверяем "Выиграно сделок" - batch1: 2, batch2: 1 (все прибыльные)
	winCountRow, ok := metricValues["Выиграно сделок"]
	if !ok {
		t.Error("expected to find 'Выиграно сделок' metric")
	} else {
		if len(winCountRow) != 2 {
			t.Errorf("expected 2 values for 'Выиграно сделок', got %d", len(winCountRow))
		} else {
			if winCountRow[0] != "2" {
				t.Errorf("batch1 'Выиграно сделок' expected 2, got %s", winCountRow[0])
			}
			if winCountRow[1] != "1" {
				t.Errorf("batch2 'Выиграно сделок' expected 1, got %s", winCountRow[1])
			}
		}
	}
}

func TestGenerateBatchReport_LossDeals(t *testing.T) {
	gen := NewReportGenerator(nil)

	// Батч с убыточными сделками
	dealsBatch := []*deals.Deal{
		{
			Ticker:     "SBER",
			Type:       deals.LongType,
			InDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			Profit:     -500,
			ProfitRel:  -0.005,
			Commission: 10,
		},
		{
			Ticker:     "GAZP",
			Type:       deals.LongType,
			InDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			Profit:     300,
			ProfitRel:  0.003,
			Commission: 10,
		},
	}

	batchConfig := &GeneralBatchReportConfig{
		Batches: []GeneralBatchReportItem{
			{Context: t67BatchContext(), Code: "test", DealList: dealsBatch},
		},
	}

	rawReport, err := gen.GenerateBatchReport(batchConfig)
	if err != nil {
		t.Fatalf("GenerateBatchReport failed: %v", err)
	}

	// Создаём map для поиска значений
	metricValues := make(map[string][]string)
	for _, row := range rawReport {
		if len(row) >= 2 {
			metricValues[row[0]] = row[1:]
		}
	}

	// Проверяем "Убыточных сделок" - должен быть 1
	loseCountRow, ok := metricValues["Убыточных сделок"]
	if !ok {
		t.Error("expected to find 'Убыточных сделок' metric")
	} else {
		if loseCountRow[0] != "1" {
			t.Errorf("'Убыточных сделок' expected 1, got %s", loseCountRow[0])
		}
	}

	// Проверяем "Выиграно сделок" - должен быть 1
	winCountRow, ok := metricValues["Выиграно сделок"]
	if !ok {
		t.Error("expected to find 'Выиграно сделок' metric")
	} else {
		if winCountRow[0] != "1" {
			t.Errorf("'Выиграно сделок' expected 1, got %s", winCountRow[0])
		}
	}

	// Проверяем "Общий убыток" - должен быть 500 (без комиссии)
	lossRow, ok := metricValues["Общий убыток"]
	if !ok {
		t.Error("expected to find 'Общий убыток' metric")
	} else {
		// В отчёте показывается как отрицательное число
		if !strings.Contains(lossRow[0], "500") && !strings.Contains(lossRow[0], "-500") {
			t.Errorf("'Общий убыток' expected to contain 500, got %s", lossRow[0])
		}
	}
}

func TestGenerateBatchReport_AllMetricsPresent(t *testing.T) {
	gen := NewReportGenerator(nil)

	dealsBatch := []*deals.Deal{
		{
			Ticker:     "SBER",
			Type:       deals.LongType,
			InDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			Profit:     1000,
			ProfitRel:  0.01,
			MFE:        1500,
			MAE:        200,
			MFERel:     0.015,
			MAERel:     -0.002,
			Commission: 10,
		},
	}

	batchConfig := &GeneralBatchReportConfig{
		Batches: []GeneralBatchReportItem{
			{Context: t67BatchContext(), Code: "test", DealList: dealsBatch},
		},
	}

	rawReport, err := gen.GenerateBatchReport(batchConfig)
	if err != nil {
		t.Fatalf("GenerateBatchReport failed: %v", err)
	}

	// Ожидаемые метрики в отчёте
	expectedMetrics := []string{
		"Чистый П/У",
		"Комиссия",
		"Чистый П/У %",
		"Общий MFE",
		"Общий MAE",
		"Доходность в год",
		"Доходность в месяц",
		"Количество сделок",
		"Средний П/У",
		"Выиграно сделок",
		"Выиграно %",
		"Общая прибыль",
		"Средняя прибыль",
		"Убыточных сделок",
		"Убыточно %",
		"Общий убыток",
		"Средний убыток",
		"Профит фактор",
		"Фактор восстановления",
		"Коэф. выигрыша",
		"Коэф. Шарпа",
		"Коэф. Сортино",
	}

	// Проверяем наличие всех метрик
	foundMetrics := make(map[string]bool)
	for _, row := range rawReport {
		if len(row) > 0 {
			foundMetrics[row[0]] = true
		}
	}

	for _, metric := range expectedMetrics {
		if !foundMetrics[metric] {
			t.Errorf("expected metric '%s' not found in report", metric)
		}
	}
}

func TestGenerateBatchReport_NilConfig(t *testing.T) {
	gen := NewReportGenerator(nil)

	rawReport, err := gen.GenerateBatchReport(nil)
	if err != nil {
		t.Fatalf("GenerateBatchReport with nil config failed: %v", err)
	}

	if rawReport != nil {
		t.Error("expected nil report for nil config")
	}
}

func TestGenerateBatchReport_EmptyBatches(t *testing.T) {
	gen := NewReportGenerator(nil)

	batchConfig := &GeneralBatchReportConfig{
		Batches: []GeneralBatchReportItem{},
	}

	rawReport, err := gen.GenerateBatchReport(batchConfig)
	if err != nil {
		t.Fatalf("GenerateBatchReport with empty batches failed: %v", err)
	}

	if rawReport != nil {
		t.Error("expected nil report for empty batches")
	}
}

func TestGenerateBatchReport_EmptyDealList(t *testing.T) {
	gen := NewReportGenerator(nil)

	batchConfig := &GeneralBatchReportConfig{
		Batches: []GeneralBatchReportItem{
			{Context: t67BatchContext(), Code: "app=0.5", DealList: []*deals.Deal{}},
		},
	}

	rawReport, err := gen.GenerateBatchReport(batchConfig)
	if err != nil {
		t.Fatalf("GenerateBatchReport with empty deal list failed: %v", err)
	}

	// Должен вернуть отчёт с метриками (с нулевыми значениями)
	if len(rawReport) == 0 {
		t.Error("expected report with metrics even for empty deal list")
	}

	// Проверяем "Количество сделок" = 0
	metricValues := make(map[string][]string)
	for _, row := range rawReport {
		if len(row) >= 2 {
			metricValues[row[0]] = row[1:]
		}
	}

	dealCountRow, ok := metricValues["Количество сделок"]
	if !ok {
		t.Error("expected to find 'Количество сделок' metric")
	} else {
		if dealCountRow[0] != "0" {
			t.Errorf("'Количество сделок' expected 0, got %s", dealCountRow[0])
		}
	}

	// Проверяем "Чистый П/У" = 0
	profitRow, ok := metricValues["Чистый П/У"]
	if !ok {
		t.Error("expected to find 'Чистый П/У' metric")
	} else {
		if !strings.Contains(profitRow[0], "0") {
			t.Errorf("'Чистый П/У' expected 0, got %s", profitRow[0])
		}
	}
}

func t67BatchContext() *store.MetricsContext {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(1, 0, 0)
	capital, rate := 100000.0, 0.0
	calendar := make([]time.Time, 10)
	for i := range calendar {
		calendar[i] = from.AddDate(0, 0, i)
	}
	return &store.MetricsContext{Version: store.MetricsContractV1, StartCapital: &capital, RiskFreeRate: &rate, From: &from, To: &to, Calendar: &store.MetricCalendar{Source: "fixture", Dates: calendar}}
}

func TestT67BatchRequiresOwnContext(t *testing.T) {
	gen := NewReportGenerator(nil)
	_, err := gen.GenerateBatchReport(&GeneralBatchReportConfig{Batches: []GeneralBatchReportItem{{Code: "missing"}}})
	if err == nil {
		t.Fatal("missing per-item context must fail")
	}
	first, second := t67BatchContext(), t67BatchContext()
	*second.StartCapital = 200000
	list := []*deals.Deal{{InDate: *first.From, OutDate: *first.From, Profit: 1000}}
	raw, err := gen.GenerateBatchReport(&GeneralBatchReportConfig{Batches: []GeneralBatchReportItem{
		{Code: "first", Context: first, DealList: list}, {Code: "second", Context: second, DealList: list},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range raw {
		if row[0] == "Чистый П/У %" {
			if row[1] != "+1,000%" || row[2] != "+0,500%" {
				t.Fatalf("per-item capital lost: %v", row)
			}
			return
		}
	}
	t.Fatal("profit row missing")
}
