// Package instruments предоставляет проверенный read-contract instrument metadata.
package instruments

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type Purpose string

const (
	Net    Purpose = "net"
	Sizing Purpose = "sizing"
)

// Refusal позволяет потребителям различать причину отказа без разбора текста.
type Refusal struct {
	Code  string
	Cause error
}

func (e *Refusal) Error() string { return "instrument specification: " + e.Code }
func (e *Refusal) Unwrap() error { return e.Cause }
func refuse(code string) error   { return &Refusal{Code: code} }

// Identity не нормализует ticker и не теряет MIC/board/account scope.
type Identity struct{ Account, Symbol, Ticker, MIC, Board, SourceID string }

// Snapshot не содержит изменяемых внешних ссылок; numeric-поля возвращаются копиями.
type Snapshot struct {
	identity                        Identity
	class                           string
	priceStep, stepPrice            decimal.Decimal
	sizingError                     string
	localConfirmed, brokerConfirmed time.Time
	expiration                      time.Time
	version                         string
}

func (s Snapshot) Identity() Identity    { return s.identity }
func (s Snapshot) Class() string         { return s.class }
func (s Snapshot) Version() string       { return s.version }
func (s Snapshot) SchemaVersion() string { return "instrument-spec-v1" }
func (s Snapshot) Currency() string      { return "RUB" }
func (s Snapshot) QuantityUnit() string {
	if s.class == "Фьючерсы" {
		return "contract"
	}
	return "piece"
}
func (s Snapshot) PriceStep() decimal.Decimal   { return s.priceStep.Copy() }
func (s Snapshot) StepPrice() decimal.Decimal   { return s.stepPrice.Copy() }
func (s Snapshot) LocalConfirmedAt() time.Time  { return s.localConfirmed }
func (s Snapshot) BrokerConfirmedAt() time.Time { return s.brokerConfirmed }

// Expiration сообщает известную локальную дату, но не разрешает новую торговлю.
func (s Snapshot) Expiration() (time.Time, bool) { return s.expiration, !s.expiration.IsZero() }
func (s Snapshot) MinimumQuantity() decimal.Decimal {
	if s.class != "Фьючерсы" {
		return decimal.Zero
	}
	return decimal.NewFromInt(1)
}
func (s Snapshot) QuantityStep() decimal.Decimal { return s.MinimumQuantity() }

// Validate повторяется потребителем с текущей policy перед зависимым действием.
func (s Snapshot) Validate(purpose Purpose, now time.Time, maxAge time.Duration) error {
	if maxAge <= 0 {
		return refuse("invalid_policy")
	}
	if purpose != Net && purpose != Sizing {
		return refuse("invalid_purpose")
	}
	if s.version == "" {
		return refuse("invalid_snapshot")
	}
	for _, confirmed := range []time.Time{s.localConfirmed, s.brokerConfirmed} {
		if confirmed.IsZero() || confirmed.After(now) {
			return refuse("invalid_confirmation")
		}
		if now.Sub(confirmed) >= maxAge {
			return refuse("stale")
		}
	}
	if purpose == Sizing && s.sizingError != "" {
		return refuse(s.sizingError)
	}
	return nil
}

func (s *Snapshot) setVersion() error {
	// Время подтверждения не меняет content version; restart не сбрасывает hash.
	value := struct {
		Identity                                          Identity
		Class, PriceStep, StepPrice, SizingError, Profile string
		Expiration                                        time.Time
	}{s.identity, s.class, s.priceStep.String(), s.stepPrice.String(), s.sizingError, "v1:RUB:futures-min-step=1", s.expiration}
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode instrument version: %w", err)
	}
	hash := sha256.Sum256(payload)
	s.version = hex.EncodeToString(hash[:])
	return nil
}

func parseSymbol(symbol string) (string, string, error) {
	ticker, mic, ok := strings.Cut(symbol, "@")
	if !ok || ticker == "" || mic == "" || strings.Contains(mic, "@") || strings.TrimSpace(symbol) != symbol {
		return "", "", refuse("invalid_symbol")
	}
	return ticker, mic, nil
}

// PolicyVersion передаётся будущему risk-policy owner независимо от версии данных.
func (p Policy) Version() string {
	return fmt.Sprintf("instrument-policy-v1:%d:%d", p.MaxAge, p.Timeout)
}
