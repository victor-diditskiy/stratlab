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
	defaultPoolSize := getDefaultPoolSize(to.Unix()-from.Unix(), timeframe)

	return &PriceCachePool{
		ctx:        ctx,
		priceStore: priceStore,
		from:       from,
		to:         to,
		timeframe:  timeframe,
		caches:     make(map[string]*TickerCache, defaultPoolSize),
	}
}

func getDefaultPoolSize(seconds int64, timeframe store.Timeframe) int64 {
	var defaultPoolSize int64
	switch timeframe {
	case store.Timeframe1m:
		defaultPoolSize = seconds / 60
	default:
	}

	return defaultPoolSize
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

	defaultPoolSize := getDefaultPoolSize(p.to.Unix()-p.from.Unix(), p.timeframe)

	c = &TickerCache{
		byDate: make(map[int64]*store.PriceCandle, defaultPoolSize),
	}
	p.caches[ticker] = c
	return c
}

// TickerCache кэш цен для одного тикера
type TickerCache struct {
	mu          sync.RWMutex
	byDate      map[int64]*store.PriceCandle // unix timestamp as key
	sortedDates []int64                      // unix timestamps sorted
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
		// Используем unix timestamp как ключ
		tc.byDate[c.Datetime.Unix()] = c
	}

	if len(candles) > 0 {
		tc.sortedDates = make([]int64, 0, len(candles))
		for ts := range tc.byDate {
			tc.sortedDates = append(tc.sortedDates, ts)
		}
		sort.Slice(tc.sortedDates, func(i, j int) bool { return tc.sortedDates[i] < tc.sortedDates[j] })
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

	// Ищем свечу с датой без времени (начало дня) — используем unix timestamp
	targetDate := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	targetUnix := targetDate.Unix()
	for ts, candle := range tc.byDate {
		candleDate := time.Unix(ts, 0).UTC()
		if candleDate.Year() == targetDate.Year() && candleDate.Month() == targetDate.Month() && candleDate.Day() == targetDate.Day() {
			return candle, true
		}
		// Также проверяем точный матч по timestamp
		if ts == targetUnix {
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

	// Приводим к unix timestamp
	fromUnix := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC).Unix()
	toUnix := time.Date(to.Year(), to.Month(), to.Day(), 23, 59, 59, 0, time.UTC).Unix()

	if len(tc.sortedDates) == 0 {
		return nil
	}

	startIdx := sort.Search(len(tc.sortedDates), func(i int) bool {
		return tc.sortedDates[i] >= fromUnix
	})
	endIdx := sort.Search(len(tc.sortedDates), func(i int) bool {
		return tc.sortedDates[i] > toUnix
	})

	if startIdx >= endIdx {
		return nil
	}

	// Pre-allocate exact size to avoid append resizing
	result := make([]*store.PriceCandle, endIdx-startIdx)
	idx := 0
	for i := startIdx; i < endIdx; i++ {
		if c := tc.byDate[tc.sortedDates[i]]; c != nil {
			result[idx] = c
			idx++
		}
	}
	return result[:idx]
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

	dateUnix := date.Unix()
	idx := sort.Search(len(tc.sortedDates), func(i int) bool {
		return tc.sortedDates[i] >= dateUnix
	})

	if idx >= len(tc.sortedDates) {
		return nil
	}

	endIdx := idx + count
	if endIdx > len(tc.sortedDates) {
		endIdx = len(tc.sortedDates)
	}

	// Pre-allocate exact size to avoid append resizing
	result := make([]*store.PriceCandle, endIdx-idx)
	resultIdx := 0
	for i := idx; i < endIdx; i++ {
		if c := tc.byDate[tc.sortedDates[i]]; c != nil {
			result[resultIdx] = c
			resultIdx++
		}
	}
	return result[:resultIdx]
}

// From возвращает начальную дату периода кэша
func (p *PriceCachePool) From() time.Time {
	return p.from
}

// To возвращает конечную дату периода кэша
func (p *PriceCachePool) To() time.Time {
	return p.to
}
