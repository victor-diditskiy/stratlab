package account_stream

import (
	"bytes"
	"testing"

	accounts_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	"github.com/shopspring/decimal"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	moneypb "google.golang.org/genproto/googleapis/type/money"
)

func dec(s string) decimal.Decimal {
	d, _ := decimal.NewFromString(s)
	return d
}

func protoDec(s string) *decimalpb.Decimal {
	return &decimalpb.Decimal{Value: s}
}

func baseState() *AccountState {
	return &AccountState{
		Equity:           dec("1000"),
		UnrealizedProfit: dec("10"),
		Positions: []*Position{
			{Symbol: "SBER", Quantity: dec("1"), AveragePrice: dec("250"), CurrentPrice: dec("260")},
		},
		Cash:      []*Money{{Currency: "RUB", Units: 500, Nanos: 0}},
		Portfolio: PortfolioMC,
		PortfolioMC: &PortfolioMCValues{
			AvailableCash:     dec("500"),
			InitialMargin:     dec("100"),
			MaintenanceMargin: dec("80"),
		},
	}
}

// TestSerializeDeterministic — сериализация детерминированная: два вызова дают одинаковые байты, и
// round-trip Deserialize(Serialize(s)) семантически равен s (require 9/15, AC-HAPPY.4/5).
func TestSerializeDeterministic(t *testing.T) {
	s := baseState()
	b1, err := s.Serialize()
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}
	b2, _ := s.Serialize()
	if string(b1) != string(b2) {
		t.Fatalf("сериализация недетерминирована: %s vs %s", b1, b2)
	}
	got, err := Deserialize(b1)
	if err != nil {
		t.Fatalf("deserialize: %v", err)
	}
	if got.Changed(s, DefaultTolerance()) {
		t.Fatalf("round-trip изменил состояние (снепшот != payload события)")
	}
	if got.Equity.Cmp(dec("1000")) != 0 || got.Positions[0].Symbol != "SBER" {
		t.Fatalf("round-trip потерял данные: %+v", got)
	}
}

// TestDetector_IdenticalNoChange — идентичный кадр — не изменение (AC-HAPPY.3/AC-EDGE.6).
func TestDetector_IdenticalNoChange(t *testing.T) {
	a, b := baseState(), baseState()
	if a.Changed(b, DefaultTolerance()) {
		t.Fatal("идентичный кадр не должен считаться изменением")
	}
}

// TestDetector_EquityChange — изменение equity → изменение (AC-HAPPY.2).
func TestDetector_EquityChange(t *testing.T) {
	a, b := baseState(), baseState()
	b.Equity = dec("1001")
	if !a.Changed(b, DefaultTolerance()) {
		t.Fatal("изменение equity должно считаться изменением")
	}
}

// TestDetector_CurrentPriceIgnored — изменение ТОЛЬКО current_price позиции не считается изменением
// независимо от порога (котировочный шум; экономический срез выражен в top-level equity/unrealized_profit).
// Остальные пл/маржа-поля позиции — по PriceThreshold (0 = точное); quantity/average_price — всегда
// изменение (AC-EDGE.1).
func TestDetector_CurrentPriceIgnored(t *testing.T) {
	tol := Tolerance{PriceTolerance: dec("0.000001"), PriceThreshold: dec("0")}

	a, b := baseState(), baseState()
	b.Positions[0].CurrentPrice = dec("261") // только current_price, порог=0 — всё равно не изменение
	if a.Changed(b, tol) {
		t.Fatal("изменение только current_price не считается изменением (price-jitter флэта)")
	}

	// Пл/маржа-поля — всегда по PriceThreshold: изменение → событие (AC-EDGE.1).
	b2 := baseState()
	b2.Positions[0].UnrealizedPnl = dec("15")
	if !a.Changed(b2, tol) {
		t.Fatal("изменение unrealized_pnl позиции — изменение (AC-EDGE.1)")
	}
	b3 := baseState()
	b3.Positions[0].DailyPnl = dec("5")
	if !a.Changed(b3, tol) {
		t.Fatal("изменение daily_pnl позиции — изменение (AC-EDGE.1)")
	}
	b4 := baseState()
	b4.Positions[0].MaintenanceMargin = dec("90")
	if !a.Changed(b4, tol) {
		t.Fatal("изменение maintenance_margin позиции — изменение (AC-EDGE.1)")
	}

	b5 := baseState()
	b5.Positions[0].Quantity = dec("2") // всегда изменение (порог не применяется)
	if !a.Changed(b5, tol) {
		t.Fatal("изменение quantity — всегда изменение (AC-EDGE.1)")
	}
	b6 := baseState()
	b6.Positions[0].AveragePrice = dec("251") // всегда изменение
	if !a.Changed(b6, tol) {
		t.Fatal("изменение average_price — всегда изменение (AC-EDGE.1)")
	}
}

// TestDetector_PositionOrderIrrelevant — те же позиции в другом порядке — не изменение (AC-EDGE.2).
func TestDetector_PositionOrderIrrelevant(t *testing.T) {
	a, b := baseState(), baseState()
	b.Positions = append(b.Positions, &Position{Symbol: "GAZP", Quantity: dec("5"), AveragePrice: dec("100")})
	// разный порядок между кадрами
	rev := []*Position{b.Positions[1], b.Positions[0]}
	b.Positions = rev
	// состав/кол-во/цены эквивалентны → само сравнение должно игнорировать порядок: сначала проверяем
	// детектор между a (1 поз) и b (2 поз) — изменение; затем между b и его копией с другим порядком — нет.
	if !a.Changed(b, DefaultTolerance()) {
		t.Fatal("разный набор позиций — изменение")
	}
	bCopy := &AccountState{Equity: b.Equity, UnrealizedProfit: b.UnrealizedProfit,
		Positions: []*Position{b.Positions[1], b.Positions[0]}, Cash: b.Cash,
		Portfolio: b.Portfolio, PortfolioMC: b.PortfolioMC}
	if b.Changed(bCopy, DefaultTolerance()) {
		t.Fatal("мультимножество позиций без учёта порядка — не изменение (AC-EDGE.2)")
	}
}

// TestDetector_PortfolioBranchChange — смена ветки portfolio при том же equity — изменение (AC-EDGE.3).
func TestDetector_PortfolioBranchChange(t *testing.T) {
	a, b := baseState(), baseState()
	b.Portfolio = PortfolioFORTS
	if !a.Changed(b, DefaultTolerance()) {
		t.Fatal("смена ветки portfolio — изменение (AC-EDGE.3)")
	}
}

// TestDetector_PortfolioMCPoleThreshold — изменение поля активной MC-ветки (AvailableCash/MaintenanceMargin)
// в пределах PriceTolerance — не изменение; сверх — изменение (proposal §1/§4, constraints «Пороги»).
func TestDetector_PortfolioMCPoleThreshold(t *testing.T) {
	tol := Tolerance{PriceTolerance: dec("0.000001"), PriceThreshold: dec("0")}

	a, b := baseState(), baseState()
	b.PortfolioMC.AvailableCash = dec("500.0000005") // |5e-7| <= 1e-6 → не изменение
	if a.Changed(b, tol) {
		t.Fatal("AvailableCash MC-ветки в пределах PriceTolerance — не изменение")
	}

	b2 := baseState()
	b2.PortfolioMC.AvailableCash = dec("501") // |1| > 1e-6 → изменение
	if !a.Changed(b2, tol) {
		t.Fatal("AvailableCash MC-ветки сверх PriceTolerance — изменение")
	}

	b3 := baseState()
	b3.PortfolioMC.MaintenanceMargin = dec("90") // |10| > 1e-6 → изменение
	if !a.Changed(b3, tol) {
		t.Fatal("MaintenanceMargin MC-ветки сверх PriceTolerance — изменение")
	}
}

// TestDetector_PortfolioFORTSFieldChange — изменение поля активной FORTS-ветки (MoneyReserved) — изменение.
func TestDetector_PortfolioFORTSFieldChange(t *testing.T) {
	tol := DefaultTolerance()
	a := &AccountState{Portfolio: PortfolioFORTS, PortfolioFORTS: &PortfolioFORTSValues{AvailableCash: dec("100"), MoneyReserved: dec("50")}}
	b := &AccountState{Portfolio: PortfolioFORTS, PortfolioFORTS: &PortfolioFORTSValues{AvailableCash: dec("100"), MoneyReserved: dec("51")}}
	if !a.Changed(b, tol) {
		t.Fatal("MoneyReserved FORTS-ветки изменился → изменение")
	}
}

// TestSerialize_RoundTripPortfolioBranchFields — round-trip сериализации сохраняет поля активной ветки
// (снепшот == payload события, AC-HAPPY.4/5): из FromProtoResponse MC-ветки payload несёт доступный cash,
// десериализация восстанавливает тот же срез (не изменение).
func TestSerialize_RoundTripPortfolioBranchFields(t *testing.T) {
	resp := &accounts_service.GetAccountResponse{
		Equity:           protoDec("1000"),
		UnrealizedProfit: protoDec("10"),
		Portfolio: &accounts_service.GetAccountResponse_PortfolioMc{
			PortfolioMc: &accounts_service.MC{
				AvailableCash:     protoDec("500"),
				InitialMargin:     protoDec("100"),
				MaintenanceMargin: protoDec("80"),
			},
		},
	}
	s := FromProtoResponse(resp)
	if s.Portfolio != PortfolioMC || s.PortfolioMC == nil {
		t.Fatalf("MC-ветка должна извлекаться с полями, got branch=%v mc=%v", s.Portfolio, s.PortfolioMC)
	}
	b, err := s.Serialize()
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}
	if len(b) == 0 || !bytes.Contains(b, []byte(`"portfolio_mc"`)) {
		t.Fatalf("payload должен нести поля MC-ветки: %s", b)
	}
	got, err := Deserialize(b)
	if err != nil {
		t.Fatalf("deserialize: %v", err)
	}
	if got.Changed(s, DefaultTolerance()) {
		t.Fatal("round-trip MC-ветки изменил состояние (снепшот != payload)")
	}
	if got.PortfolioMC == nil || !got.PortfolioMC.AvailableCash.Equal(dec("500")) {
		t.Fatalf("MC-ветка не восстановилась: %+v", got.PortfolioMC)
	}
}

// TestNormalize_FromProtoNil — nil-поля брокера нормализуются детерминированно (AC-EDGE.7, AC-HAPPY.5).
func TestNormalize_FromProtoNil(t *testing.T) {
	s := FromProtoResponse(&accounts_service.GetAccountResponse{})
	if !s.Equity.IsZero() || !s.UnrealizedProfit.IsZero() {
		t.Fatalf("nil equity/up должны стать 0, got equity=%s up=%s", s.Equity, s.UnrealizedProfit)
	}
	if s.Positions == nil || len(s.Positions) != 0 {
		t.Fatalf("nil positions должны стать пустым []: %v", s.Positions)
	}
	if s.Cash == nil || len(s.Cash) != 0 {
		t.Fatalf("nil cash должны стать пустым []: %v", s.Cash)
	}
	if s.Portfolio != PortfolioUnset {
		t.Fatalf("отсутствующая ветка → unset, got %v", s.Portfolio)
	}
	// nil-срез даёт пустой []: сравнение с другим пустым состоянием не даёт «ложного изменения» nil↔пусто.
	if s.Changed(&AccountState{}, DefaultTolerance()) {
		t.Fatal("два пустых (nil↔пусто) состояния должны считаться равными (AC-EDGE.7)")
	}
}

// TestNormalize_FromProtoMCT — MCT-ветка (US) игнорируется (AC-EDGE.5): PortfolioUnset, остальные поля
// обрабатываются как обычно.
func TestNormalize_FromProtoMCT(t *testing.T) {
	resp := &accounts_service.GetAccountResponse{
		Equity:           protoDec("100"),
		UnrealizedProfit: protoDec("5"),
		Portfolio:        &accounts_service.GetAccountResponse_PortfolioMct{PortfolioMct: &accounts_service.MCT{}},
	}
	s := FromProtoResponse(resp)
	if s.Portfolio != PortfolioUnset {
		t.Fatalf("MCT-ветка должна игнорироваться (unset), got %v", s.Portfolio)
	}
	if s.Equity.Cmp(dec("100")) != 0 {
		t.Fatalf("equity при MCT должен обрабатываться как обычно, got %s", s.Equity)
	}
}

// TestNormalize_FromProtoMoneyUnitsNanos — money переносится как Units+Nanos/1e9 без float (AC-HAPPY.5).
func TestNormalize_FromProtoMoneyUnitsNanos(t *testing.T) {
	resp := &accounts_service.GetAccountResponse{
		Cash: []*moneypb.Money{{CurrencyCode: "USD", Units: 10, Nanos: 500000000}},
	}
	s := FromProtoResponse(resp)
	require := len(s.Cash) == 1 && s.Cash[0].Currency == "USD" && s.Cash[0].Units == 10 && s.Cash[0].Nanos == 500000000
	if !require {
		t.Fatalf("money Units/Nanos перенесены неверно: %+v", s.Cash)
	}
}

// TestDetector_CashChange — изменение cash (по валюте) — изменение.
func TestDetector_CashChange(t *testing.T) {
	a, b := baseState(), baseState()
	b.Cash = []*Money{{Currency: "USD", Units: 1, Nanos: 0}}
	if !a.Changed(b, DefaultTolerance()) {
		t.Fatal("изменение cash — изменение")
	}
}

// TestDetector_NilLastState — nil lastState (гидрация при пустом журнале) → первый кадр — изменение
// (require 14: nil только при действительно пустом журнале; AC-HAPPY.7).
func TestDetector_NilLastState(t *testing.T) {
	var nilState *AccountState
	s := baseState()
	if !nilState.Changed(s, DefaultTolerance()) {
		t.Fatal("nil lastState → изменение")
	}
	if nilState.Changed(nil, DefaultTolerance()) {
		t.Fatal("nil vs nil — не изменение")
	}
}
