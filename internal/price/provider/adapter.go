package provider

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	finam "github.com/victor-diditskiy/go-finam-grpc"
	"google.golang.org/genproto/googleapis/type/decimal"

	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// RealClientAdapter — адаптер для реального finam.Client
type RealClientAdapter struct {
	client                  *finam.Client
	marketDataServiceClient finamclient.MarketDataService
}

func NewRealClientAdapter(client *finam.Client) *RealClientAdapter {
	return &RealClientAdapter{
		client:                  client,
		marketDataServiceClient: client.NewMarketDataServiceClient(),
	}
}

// NewBarStreamWithChannel — потоковые свечи (конвертирует finam.Bar → store.PriceCandle)
func (a *RealClientAdapter) NewBarStreamWithChannel(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) (BarStreamer, <-chan *store.PriceCandle) {
	attempt := a.client.NewBarAttempt(ctx, symbol, timeframe, finam.StreamIdentity{})
	tf := toStoreTimeframe(timeframe)

	barChan := make(chan *store.PriceCandle, 100)

	go func() {
		defer close(barChan)
		for event := range attempt.Events() {
			converted := createCandleFromFinamStreamingBar(symbol, tf, event.Payload)
			select {
			case barChan <- converted:
			case <-ctx.Done():
				return
			}
		}
	}()
	/**/
	return finam.NewManagedStreamHandle(attempt), barChan
}

// GetBars — получение исторических баров (обертка над MarketDataClient.GetBars)
// Возвращает срез свечей в формате store.PriceCandle.
// Реактивный refresh+retry при Unauthenticated (см. finam/client/refresh.go).
func (a *RealClientAdapter) GetBars(ctx context.Context, symbol string, tf marketdata.TimeFrame, start, end time.Time) ([]*store.PriceCandle, error) {
	// Вызываем метод MarketDataClient.GetBars
	var barsResponse *marketdata.BarsResponse
	err := finamclient.RetryUnauthenticated(ctx, a.client, 1, func() error {
		var e error
		barsResponse, e = a.marketDataServiceClient.GetBars(ctx, symbol, tf, start, end)
		return e
	})
	if err != nil {
		return nil, err
	}

	// Конвертируем *marketdata.Bar → *store.PriceCandle
	result := make([]*store.PriceCandle, 0, len(barsResponse.Bars))
	storeTF := toStoreTimeframe(tf)
	for _, bar := range barsResponse.Bars {
		result = append(result, createCandleFromMarketdataServiceBar(symbol, storeTF, bar))
	}

	return result, nil
}

// GetHistoryBars — получение исторических баров с автоматическим разбиением периода
// Использует MarketDataClient.GetHistoryBars для работы с ограничениями по глубине.
// Реактивный refresh+retry при Unauthenticated (см. finam/client/refresh.go). Это ключевой
// путь «failed to get history» при старте движка — при протухшем токене между тиками
// рефрешера заявка на свежий токен почти мгновенно повторяется вместо отмены запуска.
func (a *RealClientAdapter) GetHistoryBars(ctx context.Context, symbol string, tf marketdata.TimeFrame, start, end time.Time, limit int) ([]*store.PriceCandle, error) {
	// Вызываем метод MarketDataClient.GetHistoryBars
	var barsResponse *marketdata.BarsResponse
	err := finamclient.RetryUnauthenticated(ctx, a.client, 1, func() error {
		var e error
		barsResponse, e = a.marketDataServiceClient.GetHistoryBars(ctx, symbol, tf, start, end, limit)
		return e
	})
	if err != nil {
		return nil, err
	}

	// Конвертируем *marketdata.Bar → *store.PriceCandle
	result := make([]*store.PriceCandle, 0, len(barsResponse.Bars))
	storeTF := toStoreTimeframe(tf)
	for _, bar := range barsResponse.Bars {
		result = append(result, createCandleFromMarketdataServiceBar(symbol, storeTF, bar))
	}

	return result, nil
}

// toStoreTimeframe — конвертирует таймфрейм Финама в store.Timeframe
func toStoreTimeframe(tf marketdata.TimeFrame) store.Timeframe {
	switch tf {
	case marketdata.TimeFrame_TIME_FRAME_M1:
		return store.Timeframe1m
	case marketdata.TimeFrame_TIME_FRAME_M5:
		return store.Timeframe5m
	case marketdata.TimeFrame_TIME_FRAME_M15:
		return store.Timeframe15m
	case marketdata.TimeFrame_TIME_FRAME_M30:
		return store.Timeframe("30m")
	case marketdata.TimeFrame_TIME_FRAME_H1:
		return store.Timeframe1h
	case marketdata.TimeFrame_TIME_FRAME_D:
		return store.Timeframe1d
	default:
		return store.Timeframe1m
	}
}

// normalizeTicker — убирает суффикс биржи (например, "SBER@MISX" → "SBER")
func normalizeTicker(symbol string) string {
	if i := strings.Index(symbol, "@"); i >= 0 {
		return symbol[:i]
	}
	return symbol
}

// newPriceCandle — формирует store.PriceCandle из бара и рассчитывает liquidity.
// Ликвидность (оборот в рублях) оцениваем как цена закрытия × объём.
func newPriceCandle(symbol string, tf store.Timeframe, tm time.Time, open, high, low, close float64, vol int64) *store.PriceCandle {
	return &store.PriceCandle{
		Ticker:    normalizeTicker(symbol),
		Timeframe: tf,
		Datetime:  tm,
		Date:      tm.Format("2006-01-02"),
		Open:      open,
		High:      high,
		Low:       low,
		Close:     close,
		Vol:       vol,
		Liquidity: close * float64(vol),
	}
}

func createCandleFromMarketdataServiceBar(symbol string, tf store.Timeframe, bar *marketdata.Bar) *store.PriceCandle {
	tm := time.Unix(bar.Timestamp.GetSeconds(), int64(bar.Timestamp.GetNanos()))

	return newPriceCandle(symbol, tf, tm,
		decimalToFloat64(bar.Open),
		decimalToFloat64(bar.High),
		decimalToFloat64(bar.Low),
		decimalToFloat64(bar.Close),
		int64(decimalToFloat64(bar.Volume)),
	)
}

func createCandleFromFinamStreamingBar(symbol string, tf store.Timeframe, bar *finam.Bar) *store.PriceCandle {
	tm := time.Unix(bar.Timestamp.GetSeconds(), int64(bar.Timestamp.GetNanos()))

	return newPriceCandle(symbol, tf, tm,
		decimalToFloat64(bar.Open),
		decimalToFloat64(bar.High),
		decimalToFloat64(bar.Low),
		decimalToFloat64(bar.Close),
		int64(decimalToFloat64(bar.Volume)),
	)
}

// GetLastQuote — получение последней котировки
func (a *RealClientAdapter) GetLastQuote(ctx context.Context, symbol string) (*store.PriceCandle, error) {
	var quote *marketdata.QuoteResponse
	err := finamclient.RetryUnauthenticated(ctx, a.client, 1, func() error {
		var e error
		quote, e = a.marketDataServiceClient.GetLastQuote(ctx, symbol)
		return e
	})
	if err != nil {
		return nil, err
	}

	// Конвертируем котировку в свечу (используем только цену закрытия).
	// Ликвидность для котировки берём из дневного оборота (turnover), который приходит от биржи.
	q := quote.Quote
	tm := time.Unix(q.Timestamp.GetSeconds(), int64(q.Timestamp.GetNanos()))
	candle := newPriceCandle(symbol, store.Timeframe1m, tm,
		decimalToFloat64(q.Open),
		decimalToFloat64(q.High),
		decimalToFloat64(q.Low),
		decimalToFloat64(q.Close),
		decimalToInt64(q.Volume),
	)
	candle.Liquidity = decimalToFloat64(q.Turnover)
	return candle, nil
}

// GetOrderBook — получение стакана
func (a *RealClientAdapter) GetOrderBook(ctx context.Context, symbol string) (*marketdata.OrderBookResponse, error) {
	var resp *marketdata.OrderBookResponse
	err := finamclient.RetryUnauthenticated(ctx, a.client, 1, func() error {
		var e error
		resp, e = a.marketDataServiceClient.GetOrderBook(ctx, symbol)
		return e
	})
	return resp, err
}

// decimalToFloat64 — вспомогательная функция для конвертации Decimal в float64
func decimalToFloat64(d *decimal.Decimal) float64 {
	if d == nil {
		return 0
	}
	val, _ := strconv.ParseFloat(d.Value, 64)
	return val
}

// decimalToInt64 — вспомогательная функция для конвертации Decimal в int64
func decimalToInt64(d *decimal.Decimal) int64 {
	if d == nil {
		return 0
	}
	// Decimal.Value — это строка, представляющая число с плавающей точкой
	val, _ := strconv.ParseFloat(d.Value, 64)
	return int64(val)
}
