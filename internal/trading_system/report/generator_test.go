package report

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestGenerateReports(t *testing.T) {
	// Save current dir first
	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)

	// Create temp directory and change to it
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	// Create test deals
	testDeals := []*deals.Deal{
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
			Type:       deals.ShortType,
			InDate:     time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			Profit:     -500,
			ProfitRel:  -0.005,
			MFE:        100,
			MAE:        800,
			MFERel:     0.001,
			MAERel:     -0.008,
			Commission: 10,
		},
		{
			Ticker:     "LKOH",
			Type:       deals.LongType,
			InDate:     time.Date(2025, 1, 11, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC),
			Profit:     2000,
			ProfitRel:  0.02,
			MFE:        2500,
			MAE:        100,
			MFERel:     0.025,
			MAERel:     -0.001,
			Commission: 10,
		},
	}

	config := ReportConfig{
		StartCapital: 100000,
		From:         time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		To:           time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		RiskFreeRate: 0.10,
	}

	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	err := gen.Generate(context.Background(), "test_ts", testDeals, dt)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Check files exist - now we are in tmpDir, so use relative paths
	generalFile := "reports/test_ts/general_2025-06-15T12-30-00Z.csv"
	capitalFile := "reports/test_ts/capital_2025-06-15T12-30-00Z.csv"

	if _, err := os.Stat(generalFile); os.IsNotExist(err) {
		t.Errorf("general report not created: %v", err)
	}
	if _, err := os.Stat(capitalFile); os.IsNotExist(err) {
		t.Errorf("capital report not created: %v", err)
	}
}

func TestGenerateReports_EmptyDeals(t *testing.T) {
	// Save current dir first
	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)

	// Create temp directory and change to it
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	config := ReportConfig{
		StartCapital: 100000,
		From:         time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		To:           time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		RiskFreeRate: 0.10,
	}

	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	err := gen.Generate(context.Background(), "test_ts", []*deals.Deal{}, dt)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Check files exist - now we are in tmpDir, so use relative paths
	generalFile := "reports/test_ts/general_2025-06-15T12-30-00Z.csv"
	capitalFile := "reports/test_ts/capital_2025-06-15T12-30-00Z.csv"

	if _, err := os.Stat(generalFile); os.IsNotExist(err) {
		t.Errorf("general report not created for empty deals")
	}
	if _, err := os.Stat(capitalFile); os.IsNotExist(err) {
		t.Errorf("capital report not created for empty deals")
	}
}

func TestGenerateReports_Validation(t *testing.T) {
	config := ReportConfig{
		StartCapital: 100000,
	}
	gen := NewReportGenerator(config)

	// Empty ts name
	err := gen.Generate(context.Background(), "", []*deals.Deal{}, time.Now())
	if err == nil {
		t.Error("expected error for empty ts name")
	}

	// Negative capital
	gen = NewReportGenerator(ReportConfig{StartCapital: -1000})
	err = gen.Generate(context.Background(), "test", []*deals.Deal{}, time.Now())
	if err == nil {
		t.Error("expected error for negative capital")
	}
}

func TestFormatFloat(t *testing.T) {
	tests := []struct {
		input    float64
		expected string
	}{
		{1000.0, "+1000,000"},
		{-500.0, "-500,000"},
		{0.0, "0,000"},
		{0.001, "+0,001"},
	}

	for _, tt := range tests {
		result := formatFloat(tt.input)
		if result != tt.expected {
			t.Errorf("formatFloat(%f) = %s, expected %s", tt.input, result, tt.expected)
		}
	}
}

func TestFormatPercent(t *testing.T) {
	tests := []struct {
		input    float64
		expected string
	}{
		{10.5, "+10,500%"},
		{-3.2, "-3,200%"},
		{0.0, "0,000%"},
	}

	for _, tt := range tests {
		result := formatPercent(tt.input)
		if result != tt.expected {
			t.Errorf("formatPercent(%f) = %s, expected %s", tt.input, result, tt.expected)
		}
	}
}

func TestFormatDate(t *testing.T) {
	tm := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
	result := formatDate(tm)
	if result != "15.01.2025" {
		t.Errorf("formatDate = %s, expected 15.01.2025", result)
	}

	// Zero time
	zeroResult := formatDate(time.Time{})
	if zeroResult != "" {
		t.Errorf("formatDate(zero) = %s, expected empty", zeroResult)
	}
}

func TestGenerateV2_GeneralReportOnly(t *testing.T) {
	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)

	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	testDeals := []*deals.Deal{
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

	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	genConfig := &GeneratorConfig{
		GeneralReportConfig: &GeneralReportConfig{DealList: testDeals},
		Datetime:            dt,
	}

	err := gen.GenerateV2(context.Background(), "test_ts", genConfig)
	if err != nil {
		t.Fatalf("GenerateV2 failed: %v", err)
	}

	generalFile := "reports/test_ts/2025-06-15 12-30-00_general.csv"
	if _, err := os.Stat(generalFile); os.IsNotExist(err) {
		t.Errorf("general report not created: %v", err)
	}
}

func TestGenerateV2_CapitalReportOnly(t *testing.T) {
	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)

	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	testDeals := []*deals.Deal{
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

	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	genConfig := &GeneratorConfig{
		CapitalReportConfig: &CapitalReportConfig{DealList: testDeals},
		Datetime:            dt,
	}

	err := gen.GenerateV2(context.Background(), "test_ts", genConfig)
	if err != nil {
		t.Fatalf("GenerateV2 failed: %v", err)
	}

	capitalFile := "reports/test_ts/2025-06-15 12-30-00_capital.csv"
	if _, err := os.Stat(capitalFile); os.IsNotExist(err) {
		t.Errorf("capital report not created: %v", err)
	}
}

func TestGenerateV2_AllReports(t *testing.T) {
	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)

	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	testDeals := []*deals.Deal{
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

	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	genConfig := &GeneratorConfig{
		GeneralReportConfig:       &GeneralReportConfig{DealList: testDeals},
		CapitalReportConfig:       &CapitalReportConfig{DealList: testDeals},
		DivDispersionReportConfig: nil, // nil to test it doesn't fail
		Datetime:                  dt,
	}

	err := gen.GenerateV2(context.Background(), "test_ts", genConfig)
	if err != nil {
		t.Fatalf("GenerateV2 failed: %v", err)
	}

	// Check all files exist
	generalFile := "reports/test_ts/2025-06-15 12-30-00_general.csv"
	capitalFile := "reports/test_ts/2025-06-15 12-30-00_capital.csv"

	if _, err := os.Stat(generalFile); os.IsNotExist(err) {
		t.Errorf("general report not created: %v", err)
	}
	if _, err := os.Stat(capitalFile); os.IsNotExist(err) {
		t.Errorf("capital report not created: %v", err)
	}
}

func TestGenerateV2_NilConfigs(t *testing.T) {
	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	// All nil configs - should not fail, just do nothing
	genConfig := &GeneratorConfig{
		GeneralReportConfig:       nil,
		CapitalReportConfig:       nil,
		DivDispersionReportConfig: nil,
		Datetime:                  dt,
	}

	err := gen.GenerateV2(context.Background(), "test_ts", genConfig)
	if err != nil {
		t.Fatalf("GenerateV2 with nil configs failed: %v", err)
	}
}

func TestWriteFile(t *testing.T) {
	tmpDir := t.TempDir()
	filename := tmpDir + "/test.csv"

	rawReport := RawReport{
		{"Header1", "Header2"},
		{"Value1", "Value2"},
		{"Value3", "Value4"},
	}

	err := writeFile(filename, rawReport)
	if err != nil {
		t.Fatalf("writeFile failed: %v", err)
	}

	// Verify file content
	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	expected := "Header1;Header2\nValue1;Value2\nValue3;Value4\n"
	if string(content) != expected {
		t.Errorf("file content mismatch:\nexpected: %q\ngot: %q", expected, string(content))
	}
}

func TestWriteFile_Empty(t *testing.T) {
	tmpDir := t.TempDir()
	filename := tmpDir + "/empty.csv"

	rawReport := RawReport{}

	err := writeFile(filename, rawReport)
	if err != nil {
		t.Fatalf("writeFile with empty report failed: %v", err)
	}
}

func TestWriteFile_SingleRow(t *testing.T) {
	tmpDir := t.TempDir()
	filename := tmpDir + "/single.csv"

	rawReport := RawReport{
		{"OnlyHeader"},
	}

	err := writeFile(filename, rawReport)
	if err != nil {
		t.Fatalf("writeFile with single row failed: %v", err)
	}
}

func TestGenerateV2_DivDispersionReport(t *testing.T) {
	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)

	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	profit1 := 1.5
	profit2 := 2.0

	dividends := []*store.Dividend{
		{ID: 1, Ticker: "SBER", Profit: &profit1},
		{ID: 2, Ticker: "GAZP", Profit: &profit2},
	}

	dealsMap := map[int64]*deals.Deal{
		1: {Ticker: "SBER", Profit: 1000, MFE: 1500},
		2: {Ticker: "GAZP", Profit: 2000, MFE: 2500},
	}

	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	genConfig := &GeneratorConfig{
		DivDispersionReportConfig: &DivDispersionReportConfig{
			StartCapital: 100000,
			Dividends:    dividends,
			DivToDelMap:  dealsMap,
		},
		Datetime: dt,
	}

	err := gen.GenerateV2(context.Background(), "test_ts", genConfig)
	if err != nil {
		t.Fatalf("GenerateV2 with DivDispersion failed: %v", err)
	}

	divFile := "reports/test_ts/2025-06-15 12-30-00_div_dispersion.csv"
	if _, err := os.Stat(divFile); os.IsNotExist(err) {
		t.Errorf("div dispersion report not created: %v", err)
	}
}

func TestGenerateV2_DivDispersionReport_NilConfig(t *testing.T) {
	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	// Test with nil config inside DivDispersionReportConfig
	genConfig := &GeneratorConfig{
		DivDispersionReportConfig: &DivDispersionReportConfig{
			StartCapital: 100000,
			Dividends:    nil,
			DivToDelMap:  nil,
		},
		Datetime: dt,
	}

	// This should handle nil dividends gracefully
	err := gen.GenerateV2(context.Background(), "test_ts", genConfig)
	if err != nil {
		t.Fatalf("GenerateV2 with nil dividends should not fail: %v", err)
	}
}

func TestGenerateV2_DealListReport(t *testing.T) {
	origDir, _ := os.Getwd()
	defer os.Chdir(origDir)

	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	testDeals := []*deals.Deal{
		{
			Ticker:     "SBER",
			Type:       deals.LongType,
			InDate:     time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC),
			InPrice:    100.0,
			OutPrice:   110.0,
			Size:       10,
			Commission: 10,
			Profit:     90,
			ProfitRel:  9.0,
			MFE:        150,
			MFERel:     15.0,
			MAE:        20,
			MAERel:     -2.0,
		},
		{
			Ticker:     "GAZP",
			Type:       deals.ShortType,
			InDate:     time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			OutDate:    time.Date(2025, 1, 8, 0, 0, 0, 0, time.UTC),
			InPrice:    200.0,
			OutPrice:   190.0,
			Size:       5,
			Commission: 5,
			Profit:     45,
			ProfitRel:  4.5,
			MFE:        60,
			MFERel:     6.0,
			MAE:        30,
			MAERel:     -3.0,
		},
	}

	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)
	dt := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)

	genConfig := &GeneratorConfig{
		DealListReportConfig: &DealListReportConfig{DealList: testDeals},
		Datetime:             dt,
	}

	err := gen.GenerateV2(context.Background(), "test_ts", genConfig)
	if err != nil {
		t.Fatalf("GenerateV2 with DealListReport failed: %v", err)
	}

	dealListFile := "reports/test_ts/2025-06-15 12-30-00_deal_list.csv"
	if _, err := os.Stat(dealListFile); os.IsNotExist(err) {
		t.Errorf("deal list report not created: %v", err)
	}
}

func TestGenerateDealListReport_SortedByInDate(t *testing.T) {
	testDeals := []*deals.Deal{
		{
			Ticker: "SBER",
			InDate: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			Ticker: "GAZP",
			InDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			Ticker: "LKOH",
			InDate: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)

	rawReport, err := gen.generateDealListReport(&DealListReportConfig{DealList: testDeals})
	if err != nil {
		t.Fatalf("generateDealListReport failed: %v", err)
	}

	// Skip header row, check columns (first is #, second is Ticker)
	if len(rawReport) < 4 {
		t.Fatalf("expected at least 4 rows, got %d", len(rawReport))
	}

	// First data row should be GAZP (earliest date) with #1
	if rawReport[1][0] != "1" || rawReport[1][1] != "GAZP" {
		t.Errorf("expected row 1 to be #1 GAZP, got %s %s", rawReport[1][0], rawReport[1][1])
	}

	// Second should be LKOH with #2
	if rawReport[2][0] != "2" || rawReport[2][1] != "LKOH" {
		t.Errorf("expected row 2 to be #2 LKOH, got %s %s", rawReport[2][0], rawReport[2][1])
	}

	// Third should be SBER with #3
	if rawReport[3][0] != "3" || rawReport[3][1] != "SBER" {
		t.Errorf("expected row 3 to be #3 SBER, got %s %s", rawReport[3][0], rawReport[3][1])
	}
}

func TestGenerateDealListReport_Empty(t *testing.T) {
	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)

	rawReport, err := gen.generateDealListReport(&DealListReportConfig{DealList: []*deals.Deal{}})
	if err != nil {
		t.Fatalf("generateDealListReport with empty deals failed: %v", err)
	}

	// Should have header only
	if len(rawReport) != 1 {
		t.Errorf("expected 1 row (header), got %d", len(rawReport))
	}
}

func TestGenerateDealListReport_NilConfig(t *testing.T) {
	config := ReportConfig{StartCapital: 100000}
	gen := NewReportGenerator(config)

	_, err := gen.generateDealListReport(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}
