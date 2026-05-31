package cache

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// PriceCachePool пул кэшей — отдельный кэш для каждого тикера
type PriceCachePool struct {
	ctx        context.Context
	priceStore store.PriceCandleStoreInterface
	from       time.Time
	to         time.Time
	timeframe  store.Timeframe
	mu         sync.RWMutex
	caches     map[string]*TickerCache
}

// NewPool создаёт пул кэшей с lazy loading по каждому тикеру
func NewPool(ctx context.Context, priceStore store.PriceCandleStoreInterface, from, to time.Time, timeframe store.Timeframe) *PriceCachePool {
	return &PriceCachePool{
		ctx:        ctx,
		priceStore: priceStore,
		from:       from,
		to:         to,
		timeframe:  timeframe,
		caches:     make(map[string]*TickerCache),
	}
}

// loader создаёт функцию загрузки для тикера
func (p *PriceCachePool) loader(ticker string) func() ([]store.PriceCandle, error) {
	return func() ([]store.PriceCandle, error) {
		t := ticker
		tf := p.timeframe
		// Используем большой лимит для загрузки всех данных
		return p.priceStore.FindBy(p.ctx, store.PriceCandleFilter{
			Ticker:       &t,
			FromDatetime: &p.from,
			ToDatetime:   &p.to,
			Timeframe:    &tf,
			OrderBy:      "datetime ASC",
		})
	}
}

// getOrCreate возвращает или создаёт кэш для тикера
func (p *PriceCachePool) getOrCreate(ticker string) *TickerCache {
	p.mu.RLock()
	c, ok := p.caches[ticker]
	p.mu.RUnlock()

	if ok {
		return c
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// double-check after acquiring write lock
	if c, ok := p.caches[ticker]; ok {
		return c
	}

	c = &TickerCache{
		byDate: make(map[time.Time]*store.PriceCandle),
	}
	p.caches[ticker] = c
	return c
}

// TickerCache кэш цен для одного тикера
type TickerCache struct {
	mu          sync.RWMutex
	byDate      map[time.Time]*store.PriceCandle
	sortedDates []time.Time
	loaded      bool
}

// ensureLoaded загружает цены для тикера если ещё не загружены
func (tc *TickerCache) ensureLoaded(loader func() ([]store.PriceCandle, error)) error {
	tc.mu.RLock()
	if tc.loaded {
		tc.mu.RUnlock()
		return nil
	}
	tc.mu.RUnlock()

	tc.mu.Lock()
	defer tc.mu.Unlock()

	// double-check after acquiring write lock
	if tc.loaded {
		return nil
	}

	candles, err := loader()
	if err != nil {
		return err
	}

	for i := range candles {
		c := &candles[i]
		// Используем полный datetime как ключ
		tc.byDate[c.Datetime] = c
	}

	if len(candles) > 0 {
		tc.sortedDates = make([]time.Time, 0, len(candles))
		for dt := range tc.byDate {
			tc.sortedDates = append(tc.sortedDates, dt)
		}
		sort.Slice(tc.sortedDates, func(i, j int) bool { return tc.sortedDates[i].Before(tc.sortedDates[j]) })
	}

	tc.loaded = true
	return nil
}

// FindExact ищет цену на точную дату (по дате без времени)
func (p *PriceCachePool) FindExact(ticker string, date time.Time) (*store.PriceCandle, bool) {
	tc := p.getOrCreate(ticker)
	if err := tc.ensureLoaded(p.loader(ticker)); err != nil {
		return nil, false
	}
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	// Ищем свечу с датой без времени (начало дня)
	targetDate := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	for dt, candle := range tc.byDate {
		if dt.Year() == targetDate.Year() && dt.Month() == targetDate.Month() && dt.Day() == targetDate.Day() {
			return candle, true
		}
	}
	return nil, false
}

// FindRange ищет все цены в диапазоне дат [from, to]
func (p *PriceCachePool) FindRange(ticker string, from, to time.Time) []*store.PriceCandle {
	tc := p.getOrCreate(ticker)
	if err := tc.ensureLoaded(p.loader(ticker)); err != nil {
		return nil
	}
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	// Приводим к датам без времени
	fromDate := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	toDate := time.Date(to.Year(), to.Month(), to.Day(), 23, 59, 59, 0, time.UTC)

	if len(tc.sortedDates) == 0 {
		return nil
	}

	startIdx := sort.Search(len(tc.sortedDates), func(i int) bool {
		return !tc.sortedDates[i].Before(fromDate)
	})
	endIdx := sort.Search(len(tc.sortedDates), func(i int) bool {
		return tc.sortedDates[i].After(toDate)
	})

	if startIdx >= endIdx {
		return nil
	}

	result := make([]*store.PriceCandle, 0, endIdx-startIdx)
	for i := startIdx; i < endIdx; i++ {
		if c := tc.byDate[tc.sortedDates[i]]; c != nil {
			result = append(result, c)
		}
	}
	return result
}

// FindAfter ищет N свечей начиная с даты (включительно)
func (p *PriceCachePool) FindAfter(ticker string, date time.Time, count int) []*store.PriceCandle {
	tc := p.getOrCreate(ticker)
	if err := tc.ensureLoaded(p.loader(ticker)); err != nil {
		return nil
	}
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	if len(tc.sortedDates) == 0 {
		return nil
	}

	idx := sort.Search(len(tc.sortedDates), func(i int) bool {
		return tc.sortedDates[i].Equal(date) || tc.sortedDates[i].After(date)
	})

	if idx >= len(tc.sortedDates) {
		return nil
	}

	endIdx := idx + count
	if endIdx > len(tc.sortedDates) {
		endIdx = len(tc.sortedDates)
	}

	result := make([]*store.PriceCandle, 0, endIdx-idx)
	for i := idx; i < endIdx; i++ {
		if c := tc.byDate[tc.sortedDates[i]]; c != nil {
			result = append(result, c)
		}
	}
	return result
}
