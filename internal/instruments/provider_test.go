package instruments

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type assetFunc func(context.Context, string, string) (*assets.GetAssetResponse, error)

func (f assetFunc) GetAsset(c context.Context, a, s string) (*assets.GetAssetResponse, error) {
	return f(c, a, s)
}

type securityFunc func(context.Context, store.SecurityFilter) ([]*store.Security, error)

func (f securityFunc) FindBy(c context.Context, s store.SecurityFilter) ([]*store.Security, error) {
	return f(c, s)
}

type fixture struct {
	Supertype, Ticker, MIC, Board, ID, Currency string
	PriceStep                                   string `json:"price_step"`
	StepPrice                                   string `json:"step_price"`
}

func loadFixture(t *testing.T, name string) (*store.Security, *assets.GetAssetResponse, Request) {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name + ".json")
	require.NoError(t, err)
	var f fixture
	require.NoError(t, json.Unmarshal(raw, &f))
	price, err := decimal.NewFromString(f.PriceStep)
	require.NoError(t, err)
	fp, _ := price.Float64()
	step, err := decimal.NewFromString(f.StepPrice)
	require.NoError(t, err)
	return &store.Security{ID: 30018, Supertype: f.Supertype, TradeCode: f.Ticker, PriceStep: &fp, StepPrice: &step}, &assets.GetAssetResponse{Id: f.ID, Ticker: f.Ticker, Mic: f.MIC, Board: f.Board, QuoteCurrency: f.Currency}, Request{Account: "account-1", Symbol: f.Ticker + "@" + f.MIC, Purpose: Sizing}
}
func newFixtureProvider(t *testing.T, local *store.Security, asset *assets.GetAssetResponse, clock func() time.Time) *Provider {
	t.Helper()
	p, err := New(assetFunc(func(context.Context, string, string) (*assets.GetAssetResponse, error) { return asset, nil }), securityFunc(func(context.Context, store.SecurityFilter) ([]*store.Security, error) {
		return []*store.Security{local}, nil
	}), Policy{time.Hour, time.Second}, clock)
	require.NoError(t, err)
	return p
}
func TestProfilesAndImmutableVersion(t *testing.T) {
	t.Parallel()
	local, asset, req := loadFixture(t, "future")
	now := time.Now().UTC()
	p := newFixtureProvider(t, local, asset, func() time.Time { return now })
	s, err := p.Lookup(t.Context(), req)
	require.NoError(t, err)
	require.Equal(t, "contract", s.QuantityUnit())
	require.Equal(t, "1", s.QuantityStep().String())
	require.Equal(t, "RUB", s.Currency())
	require.Equal(t, "12521", decimal.RequireFromString("12.521").Mul(s.StepPrice()).Div(s.PriceStep()).String())
	require.NoError(t, s.Validate(Net, now, time.Hour))
	require.NoError(t, s.Validate(Sizing, now.Add(time.Hour-time.Nanosecond), time.Hour))
	for _, when := range []time.Time{now.Add(time.Hour), now.Add(2 * time.Hour), now.Add(-time.Nanosecond)} {
		require.Error(t, s.Validate(Sizing, when, time.Hour))
	}
	require.Error(t, s.Validate(Sizing, now.Add(20*time.Minute), 15*time.Minute))
	require.Error(t, (Snapshot{}).Validate(Net, now, time.Hour))
	// Повтор и новый provider сохраняют content version; изменение данных — новый hash.
	other := newFixtureProvider(t, local, asset, func() time.Time { return now.Add(time.Minute) })
	repeated, err := other.Lookup(t.Context(), req)
	require.NoError(t, err)
	require.Equal(t, s.Version(), repeated.Version())
	*local.StepPrice = decimal.NewFromInt(2)
	changed, err := p.Lookup(t.Context(), req)
	require.NoError(t, err)
	require.NotEqual(t, s.Version(), changed.Version())
	require.Equal(t, "1", s.StepPrice().String())
	require.Equal(t, "account-1", s.Identity().Account)
	req.Account = "account-2"
	scoped, err := p.Lookup(t.Context(), req)
	require.NoError(t, err)
	require.NotEqual(t, changed.Version(), scoped.Version())
}
func TestPurposeCompleteness(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"future", "share"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			local, asset, req := loadFixture(t, name)
			local.StepPrice = nil
			p := newFixtureProvider(t, local, asset, time.Now)
			req.Purpose = Net
			s, err := p.Lookup(t.Context(), req)
			require.NoError(t, err)
			require.Error(t, s.Validate(Sizing, time.Now(), time.Hour))
			req.Purpose = Sizing
			_, err = p.Lookup(t.Context(), req)
			require.Error(t, err)
		})
	}
}
func TestIdentityRefusals(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"ticker", "mic", "id", "board", "expected-board", "currency", "class", "symbol", "account"} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()
			local, asset, req := loadFixture(t, "future")
			switch field {
			case "ticker":
				asset.Ticker = "OTHER"
			case "mic":
				asset.Mic = "OTHER"
			case "id":
				asset.Id = ""
			case "board":
				asset.Board = ""
			case "expected-board":
				req.Board = "OTHER"
			case "currency":
				asset.QuoteCurrency = "USD"
			case "class":
				local.Supertype = "Индексы"
			case "symbol":
				req.Symbol = "CRU6"
			case "account":
				req.Account = ""
			}
			p := newFixtureProvider(t, local, asset, time.Now)
			_, err := p.Lookup(t.Context(), req)
			var refusal *Refusal
			require.ErrorAs(t, err, &refusal)
		})
	}
}
func TestCompositeFreshnessAndRefreshError(t *testing.T) {
	t.Parallel()
	local, asset, req := loadFixture(t, "future")
	now := time.Now()
	clock := now
	sourceErr := false
	p, err := New(assetFunc(func(context.Context, string, string) (*assets.GetAssetResponse, error) {
		if sourceErr {
			return nil, errors.New("offline")
		}
		clock = clock.Add(2 * time.Hour)
		return asset, nil
	}), securityFunc(func(context.Context, store.SecurityFilter) ([]*store.Security, error) {
		return []*store.Security{local}, nil
	}), Policy{time.Hour, time.Second}, func() time.Time { return clock })
	require.NoError(t, err)
	_, err = p.Lookup(t.Context(), req)
	require.Error(t, err) // второй RPC не освежает первую часть
	sourceErr = true
	_, err = p.Lookup(t.Context(), req)
	var failure *Refusal
	require.ErrorAs(t, err, &failure)
	require.Equal(t, "broker_source_error", failure.Code)
	require.Equal(t, now.Add(2*time.Hour), clock)
}
func TestCancellationStopAndSuperseded(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"cancel", "stop", "supersede"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			local, asset, req := loadFixture(t, "future")
			entered := make(chan struct{})
			release := make(chan struct{})
			var mu sync.Mutex
			calls := 0
			p, err := New(assetFunc(func(context.Context, string, string) (*assets.GetAssetResponse, error) {
				mu.Lock()
				calls++
				first := calls == 1
				mu.Unlock()
				if first {
					close(entered)
					<-release
				}
				return asset, nil
			}), securityFunc(func(context.Context, store.SecurityFilter) ([]*store.Security, error) {
				return []*store.Security{local}, nil
			}), Policy{time.Hour, time.Second}, time.Now)
			require.NoError(t, err)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan error, 1)
			go func() { _, e := p.Lookup(ctx, req); done <- e }()
			<-entered
			switch mode {
			case "cancel":
				cancel()
			case "stop":
				p.Stop()
			case "supersede":
				_, err = p.Lookup(t.Context(), req)
				require.NoError(t, err)
			}
			close(release)
			require.Error(t, <-done)
			if mode == "stop" {
				_, err = p.Lookup(t.Context(), req)
				require.Error(t, err)
			}
		})
	}
}
func TestTimeoutAndInvalidParameters(t *testing.T) {
	t.Parallel()
	local, _, req := loadFixture(t, "future")
	p, err := New(assetFunc(func(ctx context.Context, _, _ string) (*assets.GetAssetResponse, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}), securityFunc(func(context.Context, store.SecurityFilter) ([]*store.Security, error) {
		return []*store.Security{local}, nil
	}), Policy{time.Hour, time.Millisecond}, time.Now)
	require.NoError(t, err)
	_, err = p.Lookup(t.Context(), req)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	_, err = New(nil, nil, Policy{}, time.Now)
	require.Error(t, err)
}

func TestArchiveAndInvalidMoney(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"archived", "missing-price", "zero-price", "zero-value", "negative-value"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			local, asset, req := loadFixture(t, "future")
			past := time.Now().AddDate(-1, 0, 0)
			local.LastDayOfAppeal = &past
			switch mode {
			case "missing-price":
				local.PriceStep = nil
			case "zero-price":
				v := 0.
				local.PriceStep = &v
			case "zero-value":
				v := decimal.Zero
				local.StepPrice = &v
			case "negative-value":
				v := decimal.NewFromInt(-1)
				local.StepPrice = &v
			}
			p := newFixtureProvider(t, local, asset, time.Now)
			req.Purpose = Net
			s, err := p.Lookup(t.Context(), req)
			require.NoError(t, err)
			expiration, known := s.Expiration()
			require.True(t, known)
			require.True(t, expiration.Equal(past))
			err = s.Validate(Sizing, time.Now(), time.Hour)
			if mode == "archived" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
		})
	}
}
func TestAmbiguousLocalAndStaticProfile(t *testing.T) {
	t.Parallel()
	local, asset, req := loadFixture(t, "future")
	p, err := New(assetFunc(func(context.Context, string, string) (*assets.GetAssetResponse, error) { return asset, nil }), securityFunc(func(context.Context, store.SecurityFilter) ([]*store.Security, error) {
		return []*store.Security{local, local}, nil
	}), Policy{time.Hour, time.Second}, time.Now)
	require.NoError(t, err)
	_, err = p.Lookup(t.Context(), req)
	require.Error(t, err)
	now := time.Now().AddDate(0, 0, 2)
	p = newFixtureProvider(t, local, asset, func() time.Time { return now })
	s, err := p.Lookup(t.Context(), req)
	require.NoError(t, err)
	require.NoError(t, s.Validate(Sizing, now, time.Hour))
	require.NotEqual(t, (Policy{time.Hour, time.Second}).Version(), (Policy{15 * time.Minute, time.Second}).Version())
}

func TestConcurrentPurposesDoNotCancelEachOther(t *testing.T) {
	t.Parallel()
	local, asset, req := loadFixture(t, "future")
	entered, release := make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	calls := 0
	p, err := New(assetFunc(func(context.Context, string, string) (*assets.GetAssetResponse, error) {
		mu.Lock()
		calls++
		first := calls == 1
		mu.Unlock()
		if first {
			close(entered)
			<-release
		}
		return asset, nil
	}), securityFunc(func(context.Context, store.SecurityFilter) ([]*store.Security, error) {
		return []*store.Security{local}, nil
	}), Policy{time.Hour, time.Second}, time.Now)
	require.NoError(t, err)
	net := req
	net.Purpose = Net
	done := make(chan error, 1)
	go func() { _, err := p.Lookup(t.Context(), net); done <- err }()
	<-entered
	_, err = p.Lookup(t.Context(), req)
	close(release)
	require.NoError(t, err)
	require.NoError(t, <-done)
}

func TestMatchingForeignVenueStillRefused(t *testing.T) {
	t.Parallel()
	local, asset, req := loadFixture(t, "future")
	asset.Mic = "OTHER"
	req.Symbol = "CRU6@OTHER"
	p := newFixtureProvider(t, local, asset, time.Now)
	_, err := p.Lookup(t.Context(), req)
	var refusal *Refusal
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, "unsupported_venue", refusal.Code)
}
