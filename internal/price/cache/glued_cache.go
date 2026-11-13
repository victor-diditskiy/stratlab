package cache

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GluedPriceCachePool кэш склеенных цен для фьючерсов
type GluedPriceCachePool struct {
	ctx              context.Context
	priceCandleStore store.PriceCandleStoreInterface
	securityStore    store.SecuritiesStoreInterface
	gluer            gluer.Gluer
	from, to         time.Time
	mu               sync.RWMutex
	caches           map[string]*GluedCache
	calendarRollover *GluedPriceCachePool
	variantPools     map[string]*GluedPriceCachePool
	ordered          bool
}

// ForCalendarRollover разделяет хранилища, но изолирует политику и кэш FuturesSimple.
func (g *GluedPriceCachePool) ForCalendarRollover() *GluedPriceCachePool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.calendarRollover == nil {
		g.calendarRollover = NewGluedPriceCachePool(g.ctx, g.priceCandleStore, g.securityStore, gluer.CalendarRollover{}, g.from, g.to)
	}
	return g.calendarRollover
}

// GluedCache кэш склеенных цен для одного instrument_type
type GluedCache struct {
	mu     sync.RWMutex
	prices []*store.PriceCandle
	loaded bool
}

// NewGluedPriceCachePool создаёт новый пул кэша склеенных цен
func NewGluedPriceCachePool(
	ctx context.Context,
	priceCandleStore store.PriceCandleStoreInterface,
	securityStore store.SecuritiesStoreInterface,
	gluer gluer.Gluer,
	from, to time.Time,
) *GluedPriceCachePool {
	return &GluedPriceCachePool{
		ctx:              ctx,
		priceCandleStore: priceCandleStore,
		securityStore:    securityStore,
		gluer:            gluer,
		from:             from,
		to:               to,
		caches:           make(map[string]*GluedCache),
	}
}

// Get возвращает склеенные цены для указанного instrument_type
// Использует lazy loading - загружает при первом запросе
func (g *GluedPriceCachePool) Get(ctx context.Context, instrumentType string, from, to time.Time) ([]*store.PriceCandle, error) {
	g.mu.RLock()
	c, ok := g.caches[instrumentType]
	g.mu.RUnlock()

	if ok {
		c.mu.RLock()
		if c.loaded {
			defer c.mu.RUnlock()
			partPrices := g.readPartPrices(c, from, to)
			if partPrices != nil {
				return partPrices, nil
			}

			return c.prices, nil
		}
		c.mu.RUnlock()
		// Если загрузка в процессе, нужно дождаться
	}

	// Создаём или получаем кэш
	g.mu.Lock()
	if c, ok = g.caches[instrumentType]; ok {
		g.mu.Unlock()
		// double-check
		c.mu.RLock()
		if c.loaded {
			defer c.mu.RUnlock()
			return c.prices, nil
		}
		c.mu.RUnlock()
	} else {
		c = &GluedCache{}
		g.caches[instrumentType] = c
		g.mu.Unlock()
	}

	// Загружаем данные
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.loaded {
		partPrices := g.readPartPrices(c, from, to)
		if partPrices != nil {
			return partPrices, nil
		}

		return c.prices, nil
	}

	// Получаем все securities для данного instrument_type
	filter := store.SecurityFilter{
		InstrumentType:      instrumentType,
		LastDayOfAppealFrom: &from,
	}
	validator, validateRaw := g.gluer.(interface {
		ValidateGroups([]gluer.PriceGroup) error
	})
	if validateRaw {
		filter.LastDayOfAppealFrom = nil
	}
	if validateRaw {
		from, to = g.from, g.to
	}
	securities, err := g.securityStore.FindBy(ctx, filter)
	if err != nil {
		return nil, err
	}

	if len(securities) == 0 {
		c.loaded = true
		return nil, nil
	}

	// Собираем группы цен для склейки
	var priceGroups []gluer.PriceGroup
	for _, security := range securities {
		if validateRaw {
			if err := validator.ValidateGroups([]gluer.PriceGroup{{Security: security}}); err != nil {
				return nil, err
			}
			if !gluer.RolloverBoundary(*security.LastDayOfAppeal).After(from) {
				continue
			}
		}
		// Запрашиваем цены напрямую из store
		ticker := security.TradeCode
		timeframe := store.Timeframe1m
		priceFilter := store.PriceCandleFilter{
			Ticker:    &ticker,
			Timeframe: &timeframe,
			FromDate:  &from,
			ToDate:    &to,
		}
		if validateRaw || g.ordered {
			// Валидатор требует хронологический порядок; default store — datetime DESC.
			priceFilter.OrderBy = "datetime ASC"
		}
		storePrices, err := g.priceCandleStore.FindBy(ctx, priceFilter)
		if err != nil {
			return nil, fmt.Errorf("failed to find prices for %s: %w", security.TradeCode, err)
		}

		if len(storePrices) == 0 && !validateRaw {
			continue
		}

		// Конвертируем []store.PriceCandle (уже нужный формат)
		priceGroups = append(priceGroups, gluer.PriceGroup{
			Security: security,
			Prices:   storePrices,
		})
	}
	if validateRaw {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := validator.ValidateGroups(priceGroups); err != nil {
			return nil, err
		}
	}

	// Склеиваем цены
	gluedPrices := g.gluer.Glue(priceGroups)

	c.prices = gluedPrices
	c.loaded = true

	return c.prices, nil
}

func (g *GluedPriceCachePool) readPartPrices(c *GluedCache, from, to time.Time) []*store.PriceCandle {
	callback := func(t time.Time) func(candle *store.PriceCandle, s *store.PriceCandle) int {
		return func(candle *store.PriceCandle, s *store.PriceCandle) int {
			if candle.Datetime.After(t) {
				return 1
			}

			if candle.Datetime.Before(t) {
				return -1
			}

			return 0
		}
	}

	// Флаги(2 исходящие параметры) игнорирует, т.к. они определяют точное совпадение
	startIdx, _ := slices.BinarySearchFunc(c.prices, nil, callback(from))
	// BinarySearchFunc находит первую цену после даты to, поэтому от endIdx нужно отнят 1, чтобы выполнялось price.Datime < to
	endIdx, _ := slices.BinarySearchFunc(c.prices, nil, callback(to))

	if endIdx != 0 {
		prices := c.prices[startIdx:endIdx]

		return prices
	}

	return nil
}

// Prewarm прогревает кэш для указанных instrument_types
func (g *GluedPriceCachePool) Prewarm(ctx context.Context, instrumentTypes []string) error {
	for _, it := range instrumentTypes {
		_, err := g.Get(ctx, it, g.from, g.to)
		if err != nil {
			return err
		}
	}
	return nil
}

// From возвращает начальную дату периода кэша
func (g *GluedPriceCachePool) From() time.Time {
	return g.from
}

// To возвращает конечную дату периода кэша
func (g *GluedPriceCachePool) To() time.Time {
	return g.to
}

// ForFuturesSimple изолирует склейку и полный диапазон запуска от других вариантов.
// При повторе того же диапазона используется отдельный прогретый pool.
func (g *GluedPriceCachePool) ForFuturesSimple(calendar bool, from, to time.Time) *GluedPriceCachePool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.variantPools == nil {
		g.variantPools = make(map[string]*GluedPriceCachePool)
	}
	key := fmt.Sprintf("%t/%s/%s", calendar, from.UTC().Format(time.RFC3339Nano), to.UTC().Format(time.RFC3339Nano))
	if pool := g.variantPools[key]; pool != nil {
		return pool
	}
	var policy gluer.Gluer = gluer.New()
	if calendar {
		policy = gluer.CalendarRollover{}
	}
	pool := NewGluedPriceCachePool(g.ctx, g.priceCandleStore, g.securityStore, policy, from, to)
	pool.ordered = true
	g.variantPools[key] = pool
	return pool
}
