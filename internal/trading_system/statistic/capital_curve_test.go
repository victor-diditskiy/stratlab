package statistic

import (
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestBuildCapitalCurve_EmptyTradingDates(t *testing.T) {
	points := BuildCapitalCurve(nil, 10000, nil)
	if len(points) != 0 {
		t.Errorf("expected empty, got %d points", len(points))
	}

	points = BuildCapitalCurve([]*deals.Deal{}, 10000, []time.Time{})
	if len(points) != 0 {
		t.Errorf("expected empty, got %d points", len(points))
	}
}

func TestBuildCapitalCurve_NoDeals_FlatCurve(t *testing.T) {
	tradingDates := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
	}

	points := BuildCapitalCurve([]*deals.Deal{}, 50000, tradingDates)
	if len(points) != 3 {
		t.Fatalf("expected 3 points, got %d", len(points))
	}

	for i, p := range points {
		if p.Capital != 50000 {
			t.Errorf("point %d: capital = %.2f, want 50000", i, p.Capital)
		}
		if !p.Date.Equal(tradingDates[i]) {
			t.Errorf("point %d: date = %v, want %v", i, p.Date, tradingDates[i])
		}
	}
}

func TestBuildCapitalCurve_SingleDeal(t *testing.T) {
	deal := []*deals.Deal{
		{
			Profit:  1000,
			InDate:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		},
	}

	tradingDates := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
	}

	points := BuildCapitalCurve(deal, 10000, tradingDates)
	if len(points) != 5 {
		t.Fatalf("expected 5 points, got %d", len(points))
	}

	// До закрытия сделки капитал = startCapital
	for i := 0; i < 4; i++ {
		if points[i].Capital != 10000 {
			t.Errorf("point %d: capital = %.2f, want 10000 (before deal close)", i, points[i].Capital)
		}
	}

	// После закрытия сделки капитал = startCapital + profit
	if points[4].Capital != 11000 {
		t.Errorf("point 4: capital = %.2f, want 11000 (after deal close)", points[4].Capital)
	}
}

func TestBuildCapitalCurve_DealsWithGaps(t *testing.T) {
	// 2 сделки, между ними 2 торговые даты без сделок
	deal := []*deals.Deal{
		{
			Profit:  500,
			InDate:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  300,
			InDate:  time.Date(2024, 1, 6, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
		},
	}

	// Торговые даты: Jan 1-8 (без выходных)
	tradingDates := make([]time.Time, 0, 8)
	for i := 1; i <= 8; i++ {
		tradingDates = append(tradingDates, time.Date(2024, 1, i, 0, 0, 0, 0, time.UTC))
	}

	points := BuildCapitalCurve(deal, 10000, tradingDates)
	if len(points) != 8 {
		t.Fatalf("expected 8 points, got %d", len(points))
	}

	expected := []struct {
		capital float64
		desc    string
	}{
		{10000, "Jan 1: start capital, no deals closed yet"},
		{10000, "Jan 2: no deals closed yet"},
		{10500, "Jan 3: deal 1 closed (10000 + 500)"},
		{10500, "Jan 4: gap day, capital carries forward"},
		{10500, "Jan 5: gap day, capital carries forward"},
		{10500, "Jan 6: no deals closed yet (deal 2 opened but not closed)"},
		{10500, "Jan 7: no deals closed yet"},
		{10800, "Jan 8: deal 2 closed (10500 + 300)"},
	}

	for i, exp := range expected {
		if points[i].Capital != exp.capital {
			t.Errorf("point %d (%s): capital = %.2f, want %.2f",
				i, exp.desc, points[i].Capital, exp.capital)
		}
	}
}

func TestBuildCapitalCurve_SortsByOutDate(t *testing.T) {
	deals := []*deals.Deal{
		{
			Profit:  300,
			InDate:  time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  100,
			InDate:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  200,
			InDate:  time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
		},
	}

	tradingDates := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
	}

	points := BuildCapitalCurve(deals, 10000, tradingDates)
	if len(points) != 4 {
		t.Fatalf("expected 4 points, got %d", len(points))
	}

	expectedCumulative := []float64{10000, 10100, 10300, 10600}
	for i, p := range points {
		if p.Capital != expectedCumulative[i] {
			t.Errorf("point %d: capital = %.2f, want %.2f", i, p.Capital, expectedCumulative[i])
		}
		if !p.Date.Equal(tradingDates[i]) {
			t.Errorf("point %d: date = %v, want %v", i, p.Date, tradingDates[i])
		}
	}
}
