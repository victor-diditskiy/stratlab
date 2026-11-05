package gluer

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// CalendarRollover — изолированная политика FuturesSimple. Стандартный gluer не меняется.
type CalendarRollover struct{}

// RolloverBoundary трактует LastDayOfAppeal как календарную дату биржи.
func RolloverBoundary(expiry time.Time) time.Time {
	msk := time.FixedZone("MSK", 3*60*60)
	y, m, d := expiry.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, msk).AddDate(0, 0, -1)
}

// ValidateGroups проверяет сырые данные до склейки, которая иначе скрыла бы дубликаты.
func (CalendarRollover) ValidateGroups(groups []PriceGroup) error {
	seen := make(map[string]bool)
	for _, group := range groups {
		s := group.Security
		if s == nil || s.TradeCode == "" || s.LastDayOfAppeal == nil || s.LastDayOfAppeal.IsZero() ||
			s.PriceStep == nil || *s.PriceStep <= 0 || math.IsNaN(*s.PriceStep) || math.IsInf(*s.PriceStep, 0) {
			return fmt.Errorf("invalid futures rollover security")
		}
		if seen[s.TradeCode] {
			return fmt.Errorf("duplicate rollover ticker %s", s.TradeCode)
		}
		seen[s.TradeCode] = true
		var previous time.Time
		for _, p := range group.Prices {
			minute := p.Datetime.Truncate(time.Minute)
			if p.Ticker != s.TradeCode || p.Timeframe != store.Timeframe1m || p.Datetime.IsZero() || (!previous.IsZero() && !minute.After(previous)) {
				return fmt.Errorf("invalid minute order/ticker for %s", s.TradeCode)
			}
			for _, value := range []float64{p.Open, p.High, p.Low, p.Close} {
				if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
					return fmt.Errorf("invalid OHLC for %s", s.TradeCode)
				}
			}
			if p.Low > p.High || p.Open < p.Low || p.Open > p.High || p.Close < p.Low || p.Close > p.High {
				return fmt.Errorf("inconsistent OHLC for %s", s.TradeCode)
			}
			previous = minute
		}
	}
	return nil
}

func (CalendarRollover) Glue(groups []PriceGroup) []*store.PriceCandle {
	ordered := append([]PriceGroup(nil), groups...)
	sort.SliceStable(ordered, func(i, j int) bool {
		a, b := RolloverBoundary(*ordered[i].Security.LastDayOfAppeal), RolloverBoundary(*ordered[j].Security.LastDayOfAppeal)
		if a.Equal(b) {
			return ordered[i].Security.TradeCode < ordered[j].Security.TradeCode
		}
		return a.Before(b)
	})
	var result []*store.PriceCandle
	var start time.Time
	for _, group := range ordered {
		end := RolloverBoundary(*group.Security.LastDayOfAppeal)
		for i := range group.Prices {
			p := &group.Prices[i]
			if !p.Datetime.Before(start) && p.Datetime.Before(end) {
				result = append(result, p)
			}
		}
		// Пустой следующий контракт также завершает предыдущий: backfill старого запрещён.
		start = end
	}
	return result
}
