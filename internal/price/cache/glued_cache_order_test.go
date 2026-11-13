package cache

import (
	"context"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mockstore "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
)

func TestGluedCalendarCacheRequestsAscendingMinutes(t *testing.T) {
	for _, duplicate := range []bool{false, true} {
		name := "chronological load"
		if duplicate {
			name = "duplicate minute rejected"
		}
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			prices := mockstore.NewMockPriceCandleStoreInterface(ctrl)
			securities := mockstore.NewMockSecuritiesStoreInterface(ctrl)
			from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			to, expiry, step := from.AddDate(0, 10, 0), from.AddDate(0, 2, 18), 0.001
			security := &store.Security{TradeCode: "CRH6", LastDayOfAppeal: &expiry, PriceStep: &step}
			securities.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]*store.Security{security}, nil)
			var ascending []store.PriceCandle
			for i := 0; i < 3; i++ {
				ascending = append(ascending, store.PriceCandle{Ticker: "CRH6", Timeframe: store.Timeframe1m,
					Datetime: from.Add(time.Duration(i) * time.Minute), Open: 10, High: 10, Low: 10, Close: 10})
			}
			if duplicate {
				ascending[1].Datetime = ascending[0].Datetime
			}
			var requestedOrder string
			prices.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
					requestedOrder = filter.OrderBy
					// Реальный store по умолчанию возвращает datetime DESC.
					if filter.OrderBy == "datetime ASC" {
						return ascending, nil
					}
					return []store.PriceCandle{ascending[2], ascending[1], ascending[0]}, nil
				})
			standard := NewGluedPriceCachePool(context.Background(), prices, securities, gluer.New(), from, to)
			calendar := standard.ForCalendarRollover()
			result, err := calendar.Get(context.Background(), "CNY", from, to)
			if duplicate {
				require.Error(t, err)
				require.Nil(t, result)
			} else {
				require.NoError(t, err)
				require.Len(t, result, 3)
				for i := range result {
					require.Equal(t, ascending[i].Datetime, result[i].Datetime)
				}
				cached, err := calendar.Get(context.Background(), "CNY", from, to)
				require.NoError(t, err)
				require.Equal(t, result, cached)
			}
			require.Equal(t, "datetime ASC", requestedOrder)
		})
	}
}
