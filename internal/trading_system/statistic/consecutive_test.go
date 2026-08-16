package statistic

import (
	"testing"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestMaxConsecutive_Empty(t *testing.T) {
	if got := MaxConsecutive(nil, true); got != 0 {
		t.Errorf("MaxConsecutive(nil, true) = %d, want 0", got)
	}
	if got := MaxConsecutive([]*deals.Deal{}, false); got != 0 {
		t.Errorf("MaxConsecutive(empty, false) = %d, want 0", got)
	}
}

func TestMaxConsecutive_AllWins(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(100, 0, 0, 0, 0, 0),
		makeDeal(200, 0, 0, 0, 0, 0),
		makeDeal(50, 0, 0, 0, 0, 0),
	}
	if got := MaxConsecutive(deals, true); got != 3 {
		t.Errorf("MaxConsecutive(all wins, true) = %d, want 3", got)
	}
	if got := MaxConsecutive(deals, false); got != 0 {
		t.Errorf("MaxConsecutive(all wins, false) = %d, want 0", got)
	}
}

func TestMaxConsecutive_AllLosses(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(-100, 0, 0, 0, 0, 0),
		makeDeal(-200, 0, 0, 0, 0, 0),
	}
	if got := MaxConsecutive(deals, false); got != 2 {
		t.Errorf("MaxConsecutive(all losses, false) = %d, want 2", got)
	}
	if got := MaxConsecutive(deals, true); got != 0 {
		t.Errorf("MaxConsecutive(all losses, true) = %d, want 0", got)
	}
}

func TestMaxConsecutive_Mixed(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(100, 0, 0, 0, 0, 0),
		makeDeal(200, 0, 0, 0, 0, 0),
		makeDeal(-50, 0, 0, 0, 0, 0),
		makeDeal(-30, 0, 0, 0, 0, 0),
		makeDeal(-10, 0, 0, 0, 0, 0),
		makeDeal(300, 0, 0, 0, 0, 0),
	}
	if got := MaxConsecutive(deals, true); got != 2 {
		t.Errorf("MaxConsecutive(mixed, true) = %d, want 2", got)
	}
	if got := MaxConsecutive(deals, false); got != 3 {
		t.Errorf("MaxConsecutive(mixed, false) = %d, want 3", got)
	}
}

func TestMaxConsecutive_SingleDeal(t *testing.T) {
	winDeal := []*deals.Deal{makeDeal(100, 0, 0, 0, 0, 0)}
	if got := MaxConsecutive(winDeal, true); got != 1 {
		t.Errorf("MaxConsecutive(single win, true) = %d, want 1", got)
	}
	if got := MaxConsecutive(winDeal, false); got != 0 {
		t.Errorf("MaxConsecutive(single win, false) = %d, want 0", got)
	}

	lossDeal := []*deals.Deal{makeDeal(-50, 0, 0, 0, 0, 0)}
	if got := MaxConsecutive(lossDeal, false); got != 1 {
		t.Errorf("MaxConsecutive(single loss, false) = %d, want 1", got)
	}
	if got := MaxConsecutive(lossDeal, true); got != 0 {
		t.Errorf("MaxConsecutive(single loss, true) = %d, want 0", got)
	}
}

func TestMaxConsecutive_ZeroProfitDeal(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(100, 0, 0, 0, 0, 0),
		makeDeal(0, 0, 0, 0, 0, 0),
		makeDeal(200, 0, 0, 0, 0, 0),
	}
	if got := MaxConsecutive(deals, true); got != 1 {
		t.Errorf("MaxConsecutive(zero profit, true) = %d, want 1", got)
	}
	if got := MaxConsecutive(deals, false); got != 0 {
		t.Errorf("MaxConsecutive(zero profit, false) = %d, want 0 (zero-profit resets streak)", got)
	}
}

func TestMaxConsecutive_MultipleZeroProfitDeals(t *testing.T) {
	deals := []*deals.Deal{
		makeDeal(-50, 0, 0, 0, 0, 0),
		makeDeal(-30, 0, 0, 0, 0, 0),
		makeDeal(0, 0, 0, 0, 0, 0),
		makeDeal(-10, 0, 0, 0, 0, 0),
	}
	if got := MaxConsecutive(deals, false); got != 2 {
		t.Errorf("MaxConsecutive(multiple zero, false) = %d, want 2 (streak of 2 before zero resets)", got)
	}
}
