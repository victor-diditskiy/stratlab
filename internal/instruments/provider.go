package instruments

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/shopspring/decimal"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type AssetSource interface {
	GetAsset(context.Context, string, string) (*assets.GetAssetResponse, error)
}
type SecuritySource interface {
	FindBy(context.Context, store.SecurityFilter) ([]*store.Security, error)
}

// Request.Board необязателен; при наличии сверяется с адресным broker response.
type Request struct {
	Account, Symbol, Board string
	Purpose                Purpose
}
type Policy struct{ MaxAge, Timeout time.Duration }

type attempt struct{ cancel context.CancelFunc }

// Provider не кэширует metadata между запросами. Потребитель может удерживать immutable Snapshot
// и повторно проверять его по TTL. inflight содержит только текущие операции, не доменные данные.
type Provider struct {
	assets     AssetSource
	securities SecuritySource
	policy     Policy
	now        func() time.Time
	mu         sync.Mutex
	stopped    bool
	active     map[string]*attempt
}

func New(assets AssetSource, securities SecuritySource, policy Policy, now func() time.Time) (*Provider, error) {
	if assets == nil || securities == nil || now == nil || policy.MaxAge <= 0 || policy.Timeout <= 0 {
		return nil, refuse("invalid_configuration")
	}
	return &Provider{assets: assets, securities: securities, policy: policy, now: now, active: make(map[string]*attempt)}, nil
}
func (p *Provider) begin(ctx context.Context, key string) (context.Context, *attempt, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stopped {
		return nil, nil, refuse("stopped")
	}
	if previous := p.active[key]; previous != nil {
		previous.cancel()
	}
	callCtx, cancel := context.WithTimeout(ctx, p.policy.Timeout)
	a := &attempt{cancel: cancel}
	p.active[key] = a
	return callCtx, a, nil
}
func (p *Provider) finish(key string, a *attempt) {
	a.cancel()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.active[key] == a {
		delete(p.active, key)
	}
}
func (p *Provider) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopped = true
	for _, a := range p.active {
		a.cancel()
	}
}

// Lookup всегда обращается к авторитетным источникам; ошибок refresh не скрывает.
func (p *Provider) Lookup(ctx context.Context, req Request) (Snapshot, error) {
	ticker, mic, err := parseSymbol(req.Symbol)
	if err != nil {
		return Snapshot{}, err
	}
	if req.Account == "" {
		return Snapshot{}, refuse("missing_account")
	}
	if req.Purpose != Net && req.Purpose != Sizing {
		return Snapshot{}, refuse("invalid_purpose")
	}
	key := fmt.Sprintf("%q/%q/%q/%q", req.Account, req.Symbol, req.Board, req.Purpose)
	callCtx, a, err := p.begin(ctx, key)
	if err != nil {
		return Snapshot{}, err
	}
	defer p.finish(key, a)
	rows, err := p.securities.FindBy(callCtx, store.SecurityFilter{TradeCode: ticker})
	if err != nil {
		return Snapshot{}, &Refusal{Code: "local_source_error", Cause: err}
	}
	localConfirmed := p.now().UTC()
	if len(rows) == 0 {
		return Snapshot{}, refuse("missing_local_identity")
	}
	if len(rows) != 1 || rows[0] == nil {
		return Snapshot{}, refuse("ambiguous_local_identity")
	}
	local := *rows[0]
	response, err := p.assets.GetAsset(callCtx, req.Account, req.Symbol)
	if err != nil {
		return Snapshot{}, &Refusal{Code: "broker_source_error", Cause: err}
	}
	brokerConfirmed := p.now().UTC()
	s, err := buildSnapshot(req, ticker, mic, &local, response)
	if err != nil {
		return Snapshot{}, err
	}
	s.localConfirmed = localConfirmed
	s.brokerConfirmed = brokerConfirmed
	if err = s.Validate(req.Purpose, p.now().UTC(), p.policy.MaxAge); err != nil {
		return Snapshot{}, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stopped {
		return Snapshot{}, refuse("stopped")
	}
	if p.active[key] != a {
		return Snapshot{}, refuse("superseded")
	}
	if err = callCtx.Err(); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

func buildSnapshot(req Request, ticker, mic string, local *store.Security, asset *assets.GetAssetResponse) (Snapshot, error) {
	if asset == nil || local.TradeCode != ticker || asset.Ticker != ticker || asset.Mic != mic || asset.Id == "" || asset.Board == "" {
		return Snapshot{}, refuse("identity_mismatch")
	}
	if req.Board != "" && req.Board != asset.Board {
		return Snapshot{}, refuse("board_mismatch")
	}
	class := local.Supertype
	if class != "Фьючерсы" && class != "Акции" {
		return Snapshot{}, refuse("unsupported_class")
	}
	// Локальный справочник не хранит MIC: используем только явно поддержанные профили.
	// Фьючерсный RTSX подтверждён действующими config/robot/futures_universal_*.yaml.
	if (class == "Фьючерсы" && mic != "RTSX") || (class == "Акции" && mic != "MISX") {
		return Snapshot{}, refuse("unsupported_venue")
	}
	if asset.GetOptionDetails() != nil || asset.GetBondDetails() != nil || (class == "Акции" && asset.GetFutureDetails() != nil) {
		return Snapshot{}, refuse("class_conflict")
	}
	if asset.QuoteCurrency != "" && asset.QuoteCurrency != "RUB" {
		return Snapshot{}, refuse("unsupported_currency")
	}
	s := Snapshot{identity: Identity{req.Account, req.Symbol, ticker, mic, asset.Board, asset.Id}, class: class}
	if local.LastDayOfAppeal != nil {
		s.expiration = local.LastDayOfAppeal.UTC()
	}
	s.sizingError = "unsupported_sizing_class"
	if class == "Фьючерсы" {
		s.setMoney(local)
	}
	if err := s.setVersion(); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}
func (s *Snapshot) setMoney(local *store.Security) {
	s.sizingError = "missing_price_step"
	if local.PriceStep == nil {
		return
	}
	if math.IsNaN(*local.PriceStep) || math.IsInf(*local.PriceStep, 0) || *local.PriceStep <= 0 {
		s.sizingError = "invalid_price_step"
		return
	}
	// Сохраняем значение legacy float8 через кратчайшее round-trip decimal, не двоичную дробь.
	s.priceStep = decimal.NewFromFloat(*local.PriceStep)
	s.sizingError = "missing_step_price"
	if local.StepPrice == nil {
		return
	}
	s.stepPrice = local.StepPrice.Copy()
	if s.stepPrice.Sign() <= 0 {
		s.sizingError = "invalid_step_price"
		return
	}
	s.sizingError = ""
}
