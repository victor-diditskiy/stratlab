// Package account_stream — трекинг размера счёта в реальном времени через SubscribeAccount (t-35).
//
// state.go — доменный AccountState: нормализованный срез счёта, ЕДИНСТВЕННАЯ детерминированная
// сериализация (require 9/15: «снепшот = payload события») и детектор изменений (require 8, AC-EDGE).
// Денежные значения — без float: decimal как строка, money через {currency, units, nanos} (AC-HAPPY.5).
package account_stream

import (
	"encoding/json"
	"sort"

	accounts_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	"github.com/shopspring/decimal"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	moneypb "google.golang.org/genproto/googleapis/type/money"
)

// PortfolioBranch — активная ветка портфеля среза (oneof GetAccountResponse.portfolio).
// MCT (US-портфель) игнорируется — не трекается (require 3, AC-EDGE.5).
type PortfolioBranch int32

const (
	PortfolioUnset PortfolioBranch = iota // отсутствующая/неактивная ветка
	PortfolioMC                           // фондовый портфель (GetAccountResponse_PortfolioMc)
	PortfolioFORTS                        // срочный портфель (GetAccountResponse_PortfolioForts)
)

// Position — позиция среза (symbol + quantity + цены/пл). Normalized: числовые поля приведены к
// decimal (nil брокера → 0); quantity/average_price — всегда изменение, пл/маржа-поля — по PriceThreshold;
// CurrentPrice в детекторе изменений НЕ участвует (котировочный шум, см. Changed).
type Position struct {
	Symbol              string
	Quantity            decimal.Decimal
	AveragePrice        decimal.Decimal
	CurrentPrice        decimal.Decimal
	MaintenanceMargin   decimal.Decimal
	DailyPnl            decimal.Decimal
	UnrealizedPnl       decimal.Decimal
}

// Money — денежная величина {currency, units, nanos}; значение = Units + Nanos/1e9 (require 3,
// AC-HAPPY.5: без потери точности, без float).
type Money struct {
	Currency string
	Units    int64
	Nanos    int32
}

// PortfolioMCValues — значения фондовой (MC) ветки portfolio (proposal §1, constraints «Пороги»):
// AvailableCash/InitialMargin/MaintenanceMargin — отслеживаются в детекторе по PriceTolerance.
type PortfolioMCValues struct {
	AvailableCash      decimal.Decimal
	InitialMargin      decimal.Decimal
	MaintenanceMargin decimal.Decimal
}

// PortfolioFORTSValues — значения срочной (FORTS) ветки portfolio (proposal §1): AvailableCash/MoneyReserved.
type PortfolioFORTSValues struct {
	AvailableCash decimal.Decimal
	MoneyReserved decimal.Decimal
}

// AccountState — нормализованный срез счёта (канал адаптер/провайдер/reducer, require 17).
// Nil-нормализация (require 15): числовые → 0 по валюте, nil-срезы → пустой [], ветка portfolio →
// PortfolioUnset. Такой детерминизм даёт однозначный детектор и «снепшот = payload события».
// Поля активной ветки (PortfolioMC для PortfolioMC, PortfolioFORTS для PortfolioFORTS) — НЕ nil (значения
// нормализовано → 0); поле неактивной ветки — nil. Требуется логика: смена ветки И изменение её полей
// (этих == смена ветки) — время-эффективно сравниваются по PriceTolerance (require 8, AC-EDGE.3).
type AccountState struct {
	Equity           decimal.Decimal
	UnrealizedProfit decimal.Decimal
	Positions        []*Position
	Cash             []*Money
	Portfolio        PortfolioBranch
	PortfolioMC      *PortfolioMCValues    // активная MC-ветка (nil, если не MC)
	PortfolioFORTS   *PortfolioFORTSValues // активная FORTS-ветка (nil, если не FORTS)
}

// Tolerance — пороги точности детектора изменений (constraints «Пороги точности»; дефолты из require 8).
type Tolerance struct {
	PriceTolerance decimal.Decimal // общий эпсилон для equity/unrealized_profit/cash (дефолт 1e-6)
	PriceThreshold decimal.Decimal // эпсилон ценовых/пл-полей позиции (дефолт 0 = точное сравнение)
}

// DefaultTolerance возвращает пороги по умолчанию (require 8/constraints): PriceTolerance=1e-6,
// PriceThreshold=0 (точное сравнение; ненулевой выставляется настройкой против price-jitter).
func DefaultTolerance() Tolerance {
	return Tolerance{
		PriceTolerance: decimal.NewFromFloat(1e-6),
		PriceThreshold: decimal.Zero,
	}
}

// FromProtoResponse приводит брокерский GetAccountResponse к нормализованному доменному AccountState.
// Нормализация (require 15/AC-EDGE.7): nil-указатели → 0, nil-срезы → пустые, MCT-ветка игнорируется.
// Seeding полей после proto происходит в адаптере (task-3.1); здесь — единая точка нормализации.
func FromProtoResponse(resp *accounts_service.GetAccountResponse) *AccountState {
	if resp == nil {
		return &AccountState{}
	}
	branch, mc, forts := portfolioFieldsOf(resp)
	s := &AccountState{
		Equity:           protoDecimal(resp.GetEquity()),
		UnrealizedProfit: protoDecimal(resp.GetUnrealizedProfit()),
		Portfolio:        branch,
		PortfolioMC:      mc,
		PortfolioFORTS:   forts,
		Positions:        []*Position{}, // nil → пустой [] (require 15/AC-EDGE.7)
		Cash:             []*Money{},
	}
	for _, p := range resp.GetPositions() {
		if p == nil {
			continue
		}
		s.Positions = append(s.Positions, &Position{
			Symbol:            p.GetSymbol(),
			Quantity:          protoDecimal(p.GetQuantity()),
			AveragePrice:      protoDecimal(p.GetAveragePrice()),
			CurrentPrice:      protoDecimal(p.GetCurrentPrice()),
			MaintenanceMargin: protoDecimal(p.GetMaintenanceMargin()),
			DailyPnl:          protoDecimal(p.GetDailyPnl()),
			UnrealizedPnl:     protoDecimal(p.GetUnrealizedPnl()),
		})
	}
	for _, c := range resp.GetCash() {
		s.Cash = append(s.Cash, protoMoney(c))
	}
	s.normalizeOrder()
	return s
}

// protoDecimal переводит google type decimal → shopspring (nil/пустое → 0; require 15, AC-EDGE.7).
func protoDecimal(p *decimalpb.Decimal) decimal.Decimal {
	if p == nil || p.GetValue() == "" {
		return decimal.Zero
	}
	d, err := decimal.NewFromString(p.GetValue())
	if err != nil {
		return decimal.Zero
	}
	return d
}

// protoMoney переводит google type money → доменный Money (nil → нулевой Money).
func protoMoney(p *moneypb.Money) *Money {
	if p == nil {
		return &Money{}
	}
	return &Money{Currency: p.GetCurrencyCode(), Units: p.GetUnits(), Nanos: p.GetNanos()}
}

// portfolioFieldsOf определяет активную ветку портфеля и её нормализованные поля (proposal §1); MCT
// игнорируется → PortfolioUnset, оба значения ветки nil (AC-EDGE.5). Активная ветка всегда заполняет
// свою структуру (nil-числа ветки → 0, require 15/AC-EDGE.7); неактивная — nil.
func portfolioFieldsOf(resp *accounts_service.GetAccountResponse) (PortfolioBranch, *PortfolioMCValues, *PortfolioFORTSValues) {
	if mc := resp.GetPortfolioMc(); mc != nil {
		return PortfolioMC, &PortfolioMCValues{
			AvailableCash:      protoDecimal(mc.GetAvailableCash()),
			InitialMargin:      protoDecimal(mc.GetInitialMargin()),
			MaintenanceMargin:  protoDecimal(mc.GetMaintenanceMargin()),
		}, nil
	}
	if forts := resp.GetPortfolioForts(); forts != nil {
		return PortfolioFORTS, nil, &PortfolioFORTSValues{
			AvailableCash: protoDecimal(forts.GetAvailableCash()),
			MoneyReserved: protoDecimal(forts.GetMoneyReserved()),
		}
	}
	return PortfolioUnset, nil, nil
}

// normalizeOrder приводит к детерминированному порядку (Positions по symbol, Cash по валюте) —
// единственная сериализация (require 9/15) и мультимножественное сравнение без учёта порядка (AC-EDGE.2).
func (s *AccountState) normalizeOrder() {
	sort.Slice(s.Positions, func(i, j int) bool {
		return positionsSortKey(s.Positions[i]) < positionsSortKey(s.Positions[j])
	})
	sort.Slice(s.Cash, func(i, j int) bool {
		return moneySortKey(s.Cash[i]) < moneySortKey(s.Cash[j])
	})
}

func positionsSortKey(p *Position) string {
	return p.Symbol + "\x00" + p.Quantity.String() + "\x00" + p.AveragePrice.String()
}

func moneySortKey(m *Money) string {
	return m.Currency + "\x00" + decimal.NewFromInt(m.Units).
		Add(decimal.NewFromInt(int64(m.Nanos)).Div(decimal.NewFromInt(1e9))).String()
}

// Следующие типы — детерминированная JSON-форма AccountState для payload (require 9/15).
type moneyPayload struct {
	Currency string `json:"currency"`
	Units    int64  `json:"units"`
	Nanos    int32  `json:"nanos"`
}

type positionPayload struct {
	Symbol            string `json:"symbol"`
	Quantity          string `json:"quantity"`
	AveragePrice      string `json:"average_price"`
	CurrentPrice      string `json:"current_price"`
	MaintenanceMargin string `json:"maintenance_margin"`
	DailyPnl          string `json:"daily_pnl"`
	UnrealizedPnl     string `json:"unrealized_pnl"`
}

type statePayload struct {
	Equity           string             `json:"equity"`
	UnrealizedProfit string             `json:"unrealized_profit"`
	Positions        []*positionPayload `json:"positions"`
	Cash             []*moneyPayload    `json:"cash"`
	Portfolio        string             `json:"portfolio"`              // "mc"/"forts"/"unset"
	PortfolioMC      *mcPayload         `json:"portfolio_mc,omitempty"` // активная MC-ветка
	PortfolioFORTS   *fortsPayload      `json:"portfolio_forts,omitempty"`
}

type mcPayload struct {
	AvailableCash     string `json:"available_cash"`
	InitialMargin     string `json:"initial_margin"`
	MaintenanceMargin string `json:"maintenance_margin"`
}

type fortsPayload struct {
	AvailableCash string `json:"available_cash"`
	MoneyReserved string `json:"money_reserved"`
}

// Serialize — ЕДИНСТВЕННАЯ сериализация AccountState в payload (require 9/15): стабильный порядок,
// decimal как строка. Гарантирует «снепшот == payload события» (reduxer и снепшот используют один blob,
// constraints «Нормализация»/ВАЖНАЯ №2 повторной верификации).
func (s *AccountState) Serialize() ([]byte, error) {
	if s == nil {
		s = &AccountState{}
	}
	cp := &AccountState{
		Equity:           s.Equity,
		UnrealizedProfit: s.UnrealizedProfit,
		Positions:        append([]*Position(nil), s.Positions...),
		Cash:             append([]*Money(nil), s.Cash...),
		Portfolio:        s.Portfolio,
		PortfolioMC:      s.PortfolioMC,
		PortfolioFORTS:   s.PortfolioFORTS,
	}
	cp.normalizeOrder()

	pl := &statePayload{
		Equity:           cp.Equity.String(),
		UnrealizedProfit: cp.UnrealizedProfit.String(),
		Positions:        make([]*positionPayload, 0, len(cp.Positions)),
		Cash:             make([]*moneyPayload, 0, len(cp.Cash)),
		Portfolio:        portfolioName(cp.Portfolio),
	}
	switch cp.Portfolio {
	case PortfolioMC:
		if cp.PortfolioMC != nil {
			pl.PortfolioMC = &mcPayload{
				AvailableCash:     cp.PortfolioMC.AvailableCash.String(),
				InitialMargin:     cp.PortfolioMC.InitialMargin.String(),
				MaintenanceMargin: cp.PortfolioMC.MaintenanceMargin.String(),
			}
		}
	case PortfolioFORTS:
		if cp.PortfolioFORTS != nil {
			pl.PortfolioFORTS = &fortsPayload{
				AvailableCash: cp.PortfolioFORTS.AvailableCash.String(),
				MoneyReserved: cp.PortfolioFORTS.MoneyReserved.String(),
			}
		}
	}
	for _, p := range cp.Positions {
		pl.Positions = append(pl.Positions, &positionPayload{
			Symbol:            p.Symbol,
			Quantity:          p.Quantity.String(),
			AveragePrice:      p.AveragePrice.String(),
			CurrentPrice:      p.CurrentPrice.String(),
			MaintenanceMargin: p.MaintenanceMargin.String(),
			DailyPnl:          p.DailyPnl.String(),
			UnrealizedPnl:     p.UnrealizedPnl.String(),
		})
	}
	for _, m := range cp.Cash {
		pl.Cash = append(pl.Cash, &moneyPayload{Currency: m.Currency, Units: m.Units, Nanos: m.Nanos})
	}
	return json.Marshal(pl)
}

// Deserialize восстанавливает AccountState из payload (гидрация lastState из снепшота, require 14).
func Deserialize(payload []byte) (*AccountState, error) {
	var pl statePayload
	if err := json.Unmarshal(payload, &pl); err != nil {
		return nil, err
	}
	s := &AccountState{
		Positions: []*Position{},
		Cash:      []*Money{},
	}
	if pl.Equity != "" {
		if d, err := decimal.NewFromString(pl.Equity); err == nil {
			s.Equity = d
		}
	}
	if pl.UnrealizedProfit != "" {
		if d, err := decimal.NewFromString(pl.UnrealizedProfit); err == nil {
			s.UnrealizedProfit = d
		}
	}
	s.Portfolio = portfolioFromName(pl.Portfolio)
	switch s.Portfolio {
	case PortfolioMC:
		if pl.PortfolioMC != nil {
			s.PortfolioMC = &PortfolioMCValues{
				AvailableCash:     mustDec(pl.PortfolioMC.AvailableCash),
				InitialMargin:     mustDec(pl.PortfolioMC.InitialMargin),
				MaintenanceMargin: mustDec(pl.PortfolioMC.MaintenanceMargin),
			}
		}
	case PortfolioFORTS:
		if pl.PortfolioFORTS != nil {
			s.PortfolioFORTS = &PortfolioFORTSValues{
				AvailableCash: mustDec(pl.PortfolioFORTS.AvailableCash),
				MoneyReserved: mustDec(pl.PortfolioFORTS.MoneyReserved),
			}
		}
	}
	for _, p := range pl.Positions {
		s.Positions = append(s.Positions, &Position{
			Symbol:            p.Symbol,
			Quantity:          mustDec(p.Quantity),
			AveragePrice:      mustDec(p.AveragePrice),
			CurrentPrice:      mustDec(p.CurrentPrice),
			MaintenanceMargin: mustDec(p.MaintenanceMargin),
			DailyPnl:          mustDec(p.DailyPnl),
			UnrealizedPnl:     mustDec(p.UnrealizedPnl),
		})
	}
	for _, m := range pl.Cash {
		s.Cash = append(s.Cash, &Money{Currency: m.Currency, Units: m.Units, Nanos: m.Nanos})
	}
	return s, nil
}

func mustDec(v string) decimal.Decimal {
	d, err := decimal.NewFromString(v)
	if err != nil {
		return decimal.Zero
	}
	return d
}

func portfolioName(b PortfolioBranch) string {
	switch b {
	case PortfolioMC:
		return "mc"
	case PortfolioFORTS:
		return "forts"
	default:
		return "unset"
	}
}

func portfolioFromName(n string) PortfolioBranch {
	switch n {
	case "mc":
		return PortfolioMC
	case "forts":
		return PortfolioFORTS
	default:
		return PortfolioUnset
	}
}

// Changed — детектор изменений двух срезов (require 8, AC-EDGE.1/2/3/6). true = срез изменился →
// событие пишется. Правила:
//   - equity/unrealized_profit/cash — по PriceTolerance (общий эпсилон);
//   - positions — мультимножество без учёта порядка (AC-EDGE.2); quantity/average_price — всегда
//     изменение (порог не применяется), CurrentPrice игнорируется (котировочный шум без экономического
//     сигнала), остальные пл/маржа-поля — по PriceThreshold (AC-EDGE.1);
//   - активная ветка portfolio — часть сравнения (AC-EDGE.3); MCT не трекается (AC-EDGE.5).
//
// nil-аргументы (например, lastState после гидрации при пустом журнале) трактуются как «нет состояния» →
// изменение, кроме случая оба nil (равны).
func (s *AccountState) Changed(o *AccountState, tol Tolerance) bool {
	if s == nil || o == nil {
		return !(s == nil && o == nil)
	}
	if !decimalNear(s.Equity, o.Equity, tol.PriceTolerance) {
		return true
	}
	if !decimalNear(s.UnrealizedProfit, o.UnrealizedProfit, tol.PriceTolerance) {
		return true
	}
	if s.Portfolio != o.Portfolio {
		return true
	}
	// Поля активной ветки portfolio — часть сравнения (по PriceTolerance, proposal §1/§4, AC-EDGE.3).
	if portfolioFieldsChanged(s, o, tol.PriceTolerance) {
		return true
	}
	if moneyMultisetChanged(s.Cash, o.Cash, tol.PriceTolerance) {
		return true
	}
	if positionsChanged(s.Positions, o.Positions, tol.PriceThreshold) {
		return true
	}
	return false
}

// decimalNear — равенство с точностью tol (tol=0 → точное равенство; требуется для PriceThreshold дефолт).
func decimalNear(a, b, tol decimal.Decimal) bool {
	if tol.IsZero() {
		return a.Equal(b)
	}
	return a.Sub(b).Abs().LessThanOrEqual(tol)
}

// portfolioFieldsChanged — сравнивает поля активной ветки portfolio по tol (proposal §1, constraints
// «Пороги»): MC{AvailableCash,InitialMargin,MaintenanceMargin} / FORTS{AvailableCash,MoneyReserved}.
// Вызывается только когда s.Portfolio == o.Portfolio (смена ветки уже отловлена через !=). Ветка
// неактивна (unset) → полей нет, изменения нет. nil-сторона (если вдруг) трактуется как отличная от
// заполненной, чтобы не терять изменение (AC-EDGE.7: нормализация всегда даёт не-nil для активной ветки).
func portfolioFieldsChanged(a, b *AccountState, tol decimal.Decimal) bool {
	switch a.Portfolio {
	case PortfolioMC:
		return !portfolioMCEqual(a.PortfolioMC, b.PortfolioMC, tol)
	case PortfolioFORTS:
		return !portfolioFORTSEqual(a.PortfolioFORTS, b.PortfolioFORTS, tol)
	default:
		return false
	}
}

func portfolioMCEqual(a, b *PortfolioMCValues, tol decimal.Decimal) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return decimalNear(a.AvailableCash, b.AvailableCash, tol) &&
		decimalNear(a.InitialMargin, b.InitialMargin, tol) &&
		decimalNear(a.MaintenanceMargin, b.MaintenanceMargin, tol)
}

func portfolioFORTSEqual(a, b *PortfolioFORTSValues, tol decimal.Decimal) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return decimalNear(a.AvailableCash, b.AvailableCash, tol) &&
		decimalNear(a.MoneyReserved, b.MoneyReserved, tol)
}

// positionsChanged — сравнение мультимножества позиций без учёта порядка (AC-EDGE.2).
func positionsChanged(a, b []*Position, priceTol decimal.Decimal) bool {
	if len(a) != len(b) {
		return true
	}
	as := append([]*Position(nil), a...)
	bs := append([]*Position(nil), b...)
	sortPositions(as)
	sortPositions(bs)
	for i := range as {
		if !positionEqual(as[i], bs[i], priceTol) {
			return true
		}
	}
	return false
}

func sortPositions(ps []*Position) {
	sort.Slice(ps, func(i, j int) bool { return positionsSortKey(ps[i]) < positionsSortKey(ps[j]) })
}

// positionEqual — равенство двух позиций: symbol/quantity/average_price — всегда изменение (AC-EDGE.1),
// пл/маржа-поля — по порогу priceTol. CurrentPrice НЕ участвует в дедупе: это котировочный шум,
// экономический срез (equity/маржа) уже выражен в top-level equity/unrealized_profit.
func positionEqual(x, y *Position, priceTol decimal.Decimal) bool {
	if x.Symbol != y.Symbol {
		return false
	}
	if !x.Quantity.Equal(y.Quantity) || !x.AveragePrice.Equal(y.AveragePrice) {
		return false
	}
	return decimalNear(x.MaintenanceMargin, y.MaintenanceMargin, priceTol) &&
		decimalNear(x.DailyPnl, y.DailyPnl, priceTol) &&
		decimalNear(x.UnrealizedPnl, y.UnrealizedPnl, priceTol)
}

// moneyMultisetChanged — сравнение мультимножества денежных величин по валюте (по PriceTolerance).
func moneyMultisetChanged(a, b []*Money, tol decimal.Decimal) bool {
	if len(a) != len(b) {
		return true
	}
	as := append([]*Money(nil), a...)
	bs := append([]*Money(nil), b...)
	sortMoney(as)
	sortMoney(bs)
	for i := range as {
		if !moneyEqual(as[i], bs[i], tol) {
			return true
		}
	}
	return false
}

func sortMoney(ms []*Money) {
	sort.Slice(ms, func(i, j int) bool { return moneySortKey(ms[i]) < moneySortKey(ms[j]) })
}

func moneyEqual(x, y *Money, tol decimal.Decimal) bool {
	if x == nil || y == nil {
		return x == nil && y == nil
	}
	if x.Currency != y.Currency {
		return false
	}
	xv := moneyValue(x)
	yv := moneyValue(y)
	return decimalNear(xv, yv, tol)
}

// moneyValue — числовое значение Money = Units + Nanos/1e9 (require 3/constraints «Нормализация»).
func moneyValue(m *Money) decimal.Decimal {
	nanos := decimal.NewFromInt(int64(m.Nanos)).Div(decimal.NewFromInt(1e9))
	return decimal.NewFromInt(m.Units).Add(nanos)
}
