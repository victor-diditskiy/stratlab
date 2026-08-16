package statistic

import (
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestBarsPerDeal_EmptyInput(t *testing.T) {
	if got := BarsPerDeal(nil, nil); got != 0 {
		t.Errorf("expected 0, got %f", got)
	}

	deals := []*deals.Deal{
		{InDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), OutDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)},
	}
	if got := BarsPerDeal(deals, nil); got != 0 {
		t.Errorf("expected 0 with nil tradingDates, got %f", got)
	}
	if got := BarsPerDeal(deals, []time.Time{}); got != 0 {
		t.Errorf("expected 0 with empty tradingDates, got %f", got)
	}
}

func TestBarsPerDeal_SingleDeal(t *testing.T) {
	deals := []*deals.Deal{
		{InDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), OutDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)},
	}

	tradingDates := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
	}

	bars := BarsPerDeal(deals, tradingDates)
	if bars != 5.0 {
		t.Errorf("expected 5.0, got %f", bars)
	}
}

func TestBarsPerDeal_MultipleDeals(t *testing.T) {
	deals := []*deals.Deal{
		{InDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), OutDate: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC)},
		{InDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC), OutDate: time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC)},
	}

	tradingDates := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 6, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC),
	}

	// First deal: 3 bars (Jan 1-3)
	// Second deal: 3 bars (Jan 5-7)
	// Average: 3 bars
	bars := BarsPerDeal(deals, tradingDates)
	if bars != 3.0 {
		t.Errorf("expected 3.0, got %f", bars)
	}
}
