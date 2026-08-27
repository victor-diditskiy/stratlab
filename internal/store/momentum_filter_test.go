package store

import (
	"testing"
	"time"
)

func TestMomentumFilter_NewMomentumFilter(t *testing.T) {
	f := NewMomentumFilter()

	if f.Tickers != nil {
		t.Errorf("expected nil tickers, got %v", f.Tickers)
	}
	if f.FromDate != nil {
		t.Errorf("expected nil fromDate, got %v", f.FromDate)
	}
	if f.ToDate != nil {
		t.Errorf("expected nil toDate, got %v", f.ToDate)
	}
	if f.Ratios != nil {
		t.Errorf("expected nil ratios, got %v", f.Ratios)
	}
	if f.Limit != 0 {
		t.Errorf("expected 0 limit, got %d", f.Limit)
	}
	if f.Offset != 0 {
		t.Errorf("expected 0 offset, got %d", f.Offset)
	}
}

func TestMomentumFilter_WithTickers(t *testing.T) {
	f := NewMomentumFilter()
	tickers := []string{"SBER", "GAZP"}

	result := f.WithTickers(tickers)

	if result != f {
		t.Error("WithTickers should return the same filter")
	}
	if len(f.Tickers) != 2 {
		t.Errorf("expected 2 tickers, got %d", len(f.Tickers))
	}
	if f.Tickers[0] != "SBER" || f.Tickers[1] != "GAZP" {
		t.Errorf("unexpected tickers: %v", f.Tickers)
	}
}

func TestMomentumFilter_WithDateRange(t *testing.T) {
	f := NewMomentumFilter()
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	result := f.WithDateRange(from, to)

	if result != f {
		t.Error("WithDateRange should return the same filter")
	}
	if f.FromDate == nil {
		t.Error("FromDate should not be nil")
	}
	if f.ToDate == nil {
		t.Error("ToDate should not be nil")
	}
	if !f.FromDate.Equal(from) {
		t.Errorf("expected from %v, got %v", from, f.FromDate)
	}
	if !f.ToDate.Equal(to) {
		t.Errorf("expected to %v, got %v", to, f.ToDate)
	}
}

func TestMomentumFilter_WithRatios(t *testing.T) {
	f := NewMomentumFilter()
	ratios := []MomentumRatio{MomentumRatio5_50, MomentumRatio20_200}

	result := f.WithRatios(ratios)

	if result != f {
		t.Error("WithRatios should return the same filter")
	}
	if len(f.Ratios) != 2 {
		t.Errorf("expected 2 ratios, got %d", len(f.Ratios))
	}
	if f.Ratios[0] != MomentumRatio5_50 || f.Ratios[1] != MomentumRatio20_200 {
		t.Errorf("unexpected ratios: %v", f.Ratios)
	}
}

func TestMomentumFilter_WithLimit(t *testing.T) {
	f := NewMomentumFilter()

	result := f.WithLimit(100)

	if result != f {
		t.Error("WithLimit should return the same filter")
	}
	if f.Limit != 100 {
		t.Errorf("expected limit 100, got %d", f.Limit)
	}
}

func TestMomentumFilter_WithOffset(t *testing.T) {
	f := NewMomentumFilter()

	result := f.WithOffset(50)

	if result != f {
		t.Error("WithOffset should return the same filter")
	}
	if f.Offset != 50 {
		t.Errorf("expected offset 50, got %d", f.Offset)
	}
}

func TestMomentumFilter_Chained(t *testing.T) {
	f := NewMomentumFilter().
		WithTickers([]string{"SBER"}).
		WithDateRange(
			time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 6, 30, 0, 0, 0, 0, time.UTC),
		).
		WithRatios([]MomentumRatio{MomentumRatio10_100}).
		WithLimit(10).
		WithOffset(5)

	if len(f.Tickers) != 1 || f.Tickers[0] != "SBER" {
		t.Errorf("unexpected tickers: %v", f.Tickers)
	}
	if f.FromDate == nil || f.ToDate == nil {
		t.Error("date range not set")
	}
	if len(f.Ratios) != 1 || f.Ratios[0] != MomentumRatio10_100 {
		t.Errorf("unexpected ratios: %v", f.Ratios)
	}
	if f.Limit != 10 {
		t.Errorf("expected limit 10, got %d", f.Limit)
	}
	if f.Offset != 5 {
		t.Errorf("expected offset 5, got %d", f.Offset)
	}
}
