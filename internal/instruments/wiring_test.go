package instruments_test

import (
	"context"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/instruments"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type wireAsset struct{}

func (wireAsset) GetAsset(_ context.Context, account, symbol string) (*assets.GetAssetResponse, error) {
	return &assets.GetAssetResponse{Id: "cru6", Ticker: "CRU6", Mic: "RTSX", Board: "RFUD", QuoteCurrency: "RUB"}, nil
}

type wireStore struct{}

func (wireStore) FindBy(context.Context, store.SecurityFilter) ([]*store.Security, error) {
	price := 0.001
	step := decimal.NewFromInt(1)
	return []*store.Security{{ID: 30018, TradeCode: "CRU6", Supertype: "Фьючерсы", PriceStep: &price, StepPrice: &step}}, nil
}
func TestInstrumentWiring(t *testing.T) {
	t.Parallel()
	p, err := di.BuildInstrumentSpecProvider(wireAsset{}, wireStore{}, nil)
	require.NoError(t, err)
	defer p.Stop()
	s, err := p.Lookup(t.Context(), instruments.Request{Account: "a", Symbol: "CRU6@RTSX", Purpose: instruments.Sizing})
	require.NoError(t, err)
	require.NoError(t, s.Validate(instruments.Net, time.Now(), time.Hour))
	require.Equal(t, "12521", decimal.RequireFromString("12.521").Mul(s.StepPrice()).Div(s.PriceStep()).String())
	_, err = di.BuildInstrumentSpecProvider(wireAsset{}, wireStore{}, []byte("instrument_spec_max_age: 0s"))
	require.Error(t, err)
}
func TestInstrumentMigratedProvider(t *testing.T) {
	t.Parallel()
	db, dsn := instrumentDB(t)
	dir := instrumentMigrations(t)
	for _, row := range instrumentRows(t) {
		insertInstrument(t, db, row)
	}
	out, err := instrumentGoose(t, dsn, dir, "up")
	require.NoError(t, err, out)
	p, err := di.BuildInstrumentSpecProvider(wireAsset{}, store.NewSecurities(db), []byte("instrument_spec_max_age: 15m"))
	require.NoError(t, err)
	defer p.Stop()
	s, err := p.Lookup(t.Context(), instruments.Request{Account: "a", Symbol: "CRU6@RTSX", Purpose: instruments.Sizing})
	require.NoError(t, err)
	require.Equal(t, "0.001", s.PriceStep().String())
	require.Equal(t, "1", s.StepPrice().String())
}
