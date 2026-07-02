package cache

import (
	"context"
	"fmt"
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
	gluer             gluer.Gluer
	from, to         time.Time
	mu               sync.RWMutex
	caches           map[string]*GluedCache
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
		return c.prices, nil
	}

	// Получаем все securities для данного instrument_type
	securities, err := g.securityStore.FindBy(ctx, store.SecurityFilter{
		InstrumentType:      instrumentType,
		LastDayOfAppealFrom: &from,
	})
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
		// Запрашиваем цены напрямую из store
		ticker := security.TradeCode
		timeframe := store.Timeframe1m
		storePrices, err := g.priceCandleStore.FindBy(ctx, store.PriceCandleFilter{
			Ticker:    &ticker,
			Timeframe: &timeframe,
			FromDate:  &from,
			ToDate:    &to,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to find prices for %s: %w", security.TradeCode, err)
		}

		if len(storePrices) == 0 {
			continue
		}

		// Конвертируем []store.PriceCandle (уже нужный формат)
		priceGroups = append(priceGroups, gluer.PriceGroup{
			Security: security,
			Prices:   storePrices,
		})
	}

	// Склеиваем цены
	gluedPrices := g.gluer.Glue(priceGroups)

	c.prices = gluedPrices
	c.loaded = true

	return c.prices, nil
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