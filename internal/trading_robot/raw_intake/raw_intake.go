// raw_intake.go — durable raw intake брокерских фактов сделок ДО атрибуции (t-53, phase-2 task-2.1;
// REQ-001/003, CON-002/003). Каждый полученный брокерский trade сохраняется в account scope
// (finam_raw_trades, phase-1 task-1.1) ДО попытки определить robot/position: факт с неопределённым
// владельцем остаётся unresolved и НЕ создаёт robot-эффектов — PositionBook/aggregates не трогаются
// (CON-003: существующий T-34 apply остаётся единственным владельцем robot effects). Совместимый
// повтор — идемпотентный no-op (store возвращает существующий факт), несовместимое содержимое —
// typed ContentConflictError как диагностируемый conflict-исход (IDENTITY-REQ-009, REQ-002), не
// паника. Per-fact error isolation (REQ-006): отказ intake одного факта логируется (stage="raw_intake",
// REQ-016) и возвращается вызывающему — вызывающий проход продолжает обработку следующих фактов;
// действующее правило TRADES-REQ-007 (завершение recovery по ordinary error) не переписывается.
//
// Единая семантика live/catch-up/replay (REQ-006, CON-006): Intake вызывается с (source_kind,
// generation_id) текущего прохода; provenance сохраняется вместе с фактом и не заменяет
// account/trade identity (REQ-017). Broker IDs допустимы в логах и запрещены в metric labels
// (REQ-016, метрики — phase-4); сырой payload в логи не попадает.
package raw_intake

import (
	"context"
	"encoding/json"
	"math"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// PayloadVersion — версия нормализованного payload intake (REQ-001): изменение структуры
// rawTradePayload требует новой версии, старые факты не переписываются.
const PayloadVersion = 2

// IntakeOutcome — исход durable intake одного факта (REQ-002, IDENTITY-REQ-009).
type IntakeOutcome uint8

const (
	// IntakeStored — новый durable факт сохранён до атрибуции (REQ-001).
	IntakeStored IntakeOutcome = iota + 1
	// IntakeReplay — совместимый повтор: идемпотентный no-op, сохранённый факт не изменяется.
	IntakeReplay
	// IntakeConflict — несовместимое содержимое: диагностируемый conflict-исход (AC-EDGE-002);
	// первый факт не изменяется, проход вызывающего продолжается.
	IntakeConflict
)

// RawTradeStore — узкий интерфейс потребителя raw trade ledger (t-53 phase-1 task-1.1).
// Реализация — *store.RawTradeStore (арбитраж IDENTITY-REQ-009 внутри).
type RawTradeStore interface {
	InsertRawTrade(ctx context.Context, accountID string, t *store.RawTrade) (store.RawTradeInsertOutcome, error)
}

// Service — durable raw intake фактов сделок (task-2.1). Без state: единственная зависимость —
// raw trade ledger; никакого robot-эффекта сервис не создаёт (CON-003).
type Service struct {
	trades  RawTradeStore
	metrics IntakeMetrics
	logger  *zap.Logger
}

// IntakeMetrics — узкий интерфейс счётчиков исходов durable intake (t-53 phase-4 task-4.1; REQ-016,
// CON-008): реализация — *monitoring.RawIntakeMetrics (провязка DI — task-4.2); nil — no-op.
// Аргументы — ТОЛЬКО bounded-категории (source_kind, outcome): broker/order/trade IDs в labels
// запрещены (CON-008, OBS-REQ-001).
type IntakeMetrics interface {
	RawIntakeOutcome(sourceKind store.RawSourceKind, outcome string)
}

// SetMetrics подключает счётчики исходов intake (DI — task-4.2). Идемпотентно; nil — no-op.
func (s *Service) SetMetrics(m IntakeMetrics) {
	if m == nil {
		return
	}
	s.metrics = m
}

// NewService создаёт Service durable raw intake. logger необязателен (nil → nop).
func NewService(trades RawTradeStore, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{trades: trades, logger: logger}
}

// Intake сохраняет брокерский факт в raw ledger ДО атрибуции (REQ-001, CON-002) с provenance
// текущего прохода: sourceKind — live/catch-up/replay (REQ-017), generationID — generation pass'а
// локального coordinator (nil = отсутствующий provenance, допустим только явной legacy policy
// REQ-020; coordinator никогда не выдумывает идентификатор).
//
// Возвращает исход intake и ошибку для вызывающего прохода: per-fact error isolation (REQ-006)
// остаётся за вызывающим — отказ intake одного факта не прекращает обработку следующих и не меняет
// семантику завершения T-34 apply (CON-006). Все исходы наблюдаются структурированным логом
// (correlation account/trade, stage="raw_intake", outcome; без сырого payload, REQ-016).
func (s *Service) Intake(ctx context.Context, accountID string, ev *events.TradeEvent, sourceKind store.RawSourceKind, generationID *string) (IntakeOutcome, error) {
	if ev == nil {
		return 0, errors.New("raw intake: nil trade event")
	}
	if err := types.ValidateAccountID(accountID); err != nil {
		return 0, err
	}
	if ev.AccountID != accountID {
		err := &types.OwnerMismatchError{Entity: "raw trade event"}
		s.logOutcome(zap.WarnLevel, accountID, ev.TradeID, sourceKind, "owner_mismatch", err)
		return 0, err
	}
	if ev.TradeID == "" {
		err := &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "broker_trade_id must not be empty"}
		s.logOutcome(zap.WarnLevel, accountID, ev.TradeID, sourceKind, "rejected", err)
		return 0, err
	}
	fact, err := newRawTradeFact(accountID, ev, sourceKind, generationID)
	if err != nil {
		s.logOutcome(zap.ErrorLevel, accountID, ev.TradeID, sourceKind, "normalize_failed", err)
		return 0, err
	}
	outcome, err := s.trades.InsertRawTrade(ctx, accountID, fact)
	switch {
	case err == nil && outcome == store.RawTradeInserted:
		s.logOutcome(zap.InfoLevel, accountID, ev.TradeID, sourceKind, "stored", nil)
		return IntakeStored, nil
	case err == nil && outcome == store.RawTradeCompatibleReplay:
		// Совместимый повтор (в т.ч. в новом generation) — идемпотентный no-op: новый broker fact
		// не создаётся (REQ-018, AC-EDGE-007); различие source_kind/generation ≠ conflict (REQ-017).
		s.logOutcome(zap.InfoLevel, accountID, ev.TradeID, sourceKind, "compatible_replay", nil)
		return IntakeReplay, nil
	default:
		var contentConflict *types.ContentConflictError
		if errors.As(err, &contentConflict) {
			// Конфликт — диагностируемый исход, не паника и не системный сбой (AC-EDGE-002):
			// первый факт не изменяется; детали расхождений уже в typed ошибке.
			s.logOutcome(zap.WarnLevel, accountID, ev.TradeID, sourceKind, "content_conflict", err)
			return IntakeConflict, err
		}
		s.logOutcome(zap.ErrorLevel, accountID, ev.TradeID, sourceKind, "store_error", err)
		return 0, err
	}
}

// TradePayload — нормализованный payload факта (REQ-001, payload v1): существенные поля для
// проверки, поздней атрибуции и воспроизведения. Сырые брокерские структуры не сохраняются.
// Экспортирован для late resolver (phase-3 task-3.2): восстановление OrderID/Comment/Price из
// сохранённого NormalizedPayload без повторной нормализации (единая семантика live/catch-up/replay,
// REQ-006).
type TradePayload struct {
	RawNumbers       *events.RawTradeNumbers `json:"raw_numbers,omitempty"`
	NumericError     string                  `json:"numeric_error,omitempty"`
	LegacyNormalized bool                    `json:"legacy_normalized,omitempty"`
	TradeID          string                  `json:"trade_id"`
	OrderID          string                  `json:"order_id"`
	Comment          string                  `json:"comment,omitempty"`
	Symbol           string                  `json:"symbol"`
	Side             string                  `json:"side"`
	Price            float64                 `json:"price"`
	Size             string                  `json:"size"`
	TransactAt       string                  `json:"transact_at"` // RFC3339Nano UTC
}

// ParseTradePayload читает payload v1/v2; отсутствие исходных чисел явно отмечает legacy.
// используется late resolver'ом при поздней атрибуции unresolved-фактов (phase-3 task-3.2).
func ParseTradePayload(raw json.RawMessage) (*TradePayload, error) {
	var p TradePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.Wrap(err, "parse raw trade normalized payload")
	}
	if p.RawNumbers == nil {
		p.LegacyNormalized = true
	}
	return &p, nil
}

// newRawTradeFact приводит TradeEvent к account-level факту finam_raw_trades: стабильный broker
// trade ID, instrument identity, broker order identity (когда есть), точные quantity/price (decimal),
// broker transaction time; first_received_at проставляет store при вставке (REQ-009). Attribution
// status нового факта — unresolved (REQ-004); статус-машина — phase-3.
func newRawTradeFact(accountID string, ev *events.TradeEvent, sourceKind store.RawSourceKind, generationID *string) (*store.RawTrade, error) {
	if ev.RawNumbers == nil && (math.IsNaN(ev.Price) || math.IsInf(ev.Price, 0)) {
		return nil, errors.New("legacy price is not finite")
	}
	numericPrice, numericQuantity := decimal.Zero, ev.Size
	if ev.RawNumbers == nil {
		numericPrice = decimal.NewFromFloat(ev.Price)
	}
	legacyPrice := ev.Price
	var numericError string
	if ev.RawNumbers != nil {
		legacyPrice = 0 // Legacy price не является evidence payload v2.
		var priceErr, quantityErr error
		numericPrice, priceErr = ev.RawNumbers.Price.Decimal()
		numericQuantity, quantityErr = ev.RawNumbers.Quantity.Decimal()
		if priceErr != nil {
			numericError = "price: " + priceErr.Error()
		}
		if quantityErr != nil {
			numericError += "; quantity: " + quantityErr.Error()
		}
		// Диагностика применимости не меняет exact decimal и не строит T34 event.
		// SQL допускает цену, которую прежняя float64 арифметика применить не может.
		if priceErr == nil {
			converted, _ := numericPrice.Float64()
			if math.IsInf(converted, 0) || math.IsNaN(converted) {
				if numericError != "" {
					numericError += "; "
				}
				numericError += "price exceeds finite float64 domain"
			}
		}
	}
	payload, err := json.Marshal(TradePayload{
		RawNumbers:       ev.RawNumbers,
		NumericError:     numericError,
		LegacyNormalized: ev.RawNumbers == nil,
		TradeID:          ev.TradeID,
		OrderID:          ev.OrderID,
		Comment:          ev.Comment,
		Symbol:           ev.Symbol,
		Side:             rawSideString(ev.Side),
		Price:            legacyPrice,
		Size:             ev.Size.String(),
		TransactAt:       ev.TransactAt.UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return nil, errors.Wrap(err, "marshal raw trade normalized payload")
	}
	var brokerOrderID *string
	if ev.OrderID != "" {
		id := ev.OrderID
		brokerOrderID = &id
	}
	return &store.RawTrade{
		AccountID:           accountID,
		BrokerTradeID:       ev.TradeID,
		BrokerOrderID:       brokerOrderID,
		Symbol:              ev.Symbol,
		Side:                rawSideString(ev.Side),
		Quantity:            numericQuantity,
		Price:               numericPrice,
		BrokerTransactionAt: ev.TransactAt,
		SourceKind:          sourceKind,
		GenerationID:        generationID,
		// Новый факт без доказанной атрибуции — unresolved (REQ-004); статус-машина — phase-3.
		AttributionStatus: store.RawAttributionUnresolved,
		PayloadVersion:    PayloadVersion,
		NormalizedPayload: payload,
	}, nil
}

// rawSideString приводит v1.Side к строке хранения "BUY"/"SELL" (как sideString трейд-ленты t-34).
func rawSideString(s v1.Side) string {
	switch s {
	case v1.Side_SIDE_BUY:
		return "BUY"
	case v1.Side_SIDE_SELL:
		return "SELL"
	default:
		return "UNSPECIFIED"
	}
}

// logOutcome — единый стиль структурированного лога intake (REQ-016): correlation account/trade,
// stage="raw_intake", outcome, source_kind/generation; без сырого payload. Каждая запись исхода
// попутно инкрементирует счётчик trading_raw_intake_total{account,source_kind,outcome} (task-4.1):
// только bounded-категории, broker IDs в labels запрещены (CON-008).
func (s *Service) logOutcome(level zapcore.Level, accountID, tradeID string, sourceKind store.RawSourceKind, outcome string, err error) {
	fields := []zap.Field{
		zap.String("stage", "raw_intake"),
		zap.String("account", accountID),
		zap.String("trade_id", tradeID),
		zap.String("source_kind", string(sourceKind)),
		zap.String("outcome", outcome),
	}
	if err != nil {
		fields = append(fields, zap.Error(err))
	}
	if s.metrics != nil {
		s.metrics.RawIntakeOutcome(sourceKind, intakeMetricOutcome(outcome))
	}
	if ce := s.logger.Check(level, "raw trade intake outcome"); ce != nil {
		ce.Write(fields...)
	}
}

// intakeMetricOutcome приводит outcome лога к bounded-набору значений метрики
// {stored, replay, conflict, owner_mismatch, rejected, normalize_failed, store_error}:
// совместимый повтор — «replay» (идемпотентный no-op), несовместимое содержимое — «conflict»
// (AC-EDGE-002), остальное — как в логе.
func intakeMetricOutcome(outcome string) string {
	switch outcome {
	case "compatible_replay":
		return "replay"
	case "content_conflict":
		return "conflict"
	}
	return outcome
}
