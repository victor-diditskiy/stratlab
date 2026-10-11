// Package attribution — статус-машина attribution raw-фактов и её потребители (t-53, phase-3):
// AttributionService поверх store CAS (task-3.1), LateResolver для задержавшихся unresolved-фактов
// (task-3.2), ExternalDispositionService для операторского external (task-3.3).
//
// Границы (CON-002/CON-003): durable attribution (CAS + история переходов в одной транзакции store)
// выполняется ДО T-34 apply; сетевых broker RPC под store/PositionBook локами нет — CAS-транзакция
// store коммитится до вызова apply. Robot-эффекты создаёт только T-34 apply (единый владелец,
// CON-003). Crash-safe связь attribution→apply — вне scope T-53 (T-79, CON-002): доступные
// partial/unknown outcomes логируются (REQ-016, AC-OBS-002).
package attribution

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Источники evidence переходов (поле Evidence.Source в истории переходов).
const (
	// EvidenceSourceOrderIdentity — canonical order identity/position lookup live-пути
	// (resolveAttribution, IDENTITY-REQ-005/006; order evidence — ORDERS-REQ-006).
	EvidenceSourceOrderIdentity = "order_identity"
	// EvidenceSourceExternalDisposition — операторское/авторитетное external disposition (REQ-011).
	EvidenceSourceExternalDisposition = "external_disposition"
)

// Evidence — evidence перехода attribution-статуса (task-3.1): сохраняется в истории переходов
// (finam_raw_trade_attribution_history.evidence JSONB) и служит арбитражу конкурентов (REQ-015).
// Сырой broker payload не хранится; broker IDs допустимы в логах (REQ-016).
type Evidence struct {
	Source     string `json:"source"`
	OrderID    string `json:"order_id,omitempty"`
	IdentityID string `json:"identity_id,omitempty"` // canonical order identity (uuid, IDENTITY-REQ-005/006)
	RobotID    string `json:"robot_id,omitempty"`
	PositionID string `json:"position_id,omitempty"`
	RunID      string `json:"run_id,omitempty"`
	Side       string `json:"side,omitempty"`
	Symbol     string `json:"symbol,omitempty"`
	// DispositionKey/Actor/Reason — связь с audit-записью finam_raw_trade_dispositions (REQ-011/CON-010).
	DispositionKey string `json:"disposition_key,omitempty"`
	Actor          string `json:"actor,omitempty"`
	Reason         string `json:"reason,omitempty"`
	// ConflictReason — причина conflict-перехода (противоречивое evidence, AC-EDGE-002).
	ConflictReason string `json:"conflict_reason,omitempty"`
}

// Marshal сериализует evidence для записи в историю переходов (JSONB).
func (e *Evidence) Marshal() (json.RawMessage, error) {
	if e == nil {
		return nil, errors.New("attribution evidence is required")
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return nil, errors.Wrap(err, "marshal attribution evidence")
	}
	return raw, nil
}

// CompatKey — canonical ключ совместимости evidence (REQ-015, AC-EDGE-006): проигравший CAS-конкурент
// сравнивает его с evidence победителя; одинаковый ключ — совместимый повтор (no-op, второй apply не
// запускается), различный — несовместимое evidence (conflict). Для order identity совместимость
// определяется canonical identity (IDENTITY-REQ-005/006); для disposition — стабильным ключом (CON-010).
func (e *Evidence) CompatKey() string {
	if e == nil {
		return ""
	}
	return strings.Join([]string{e.Source, e.IdentityID, e.PositionID, e.RobotID, e.DispositionKey}, "|")
}

// AttributionStore — узкий интерфейс raw trade ledger для статус-машины (t-53 phase-1/3 store).
// Реализация — *store.RawTradeStore: CAS-переходы с атомарной записью истории переходов
// (finam_raw_trade_attribution_history, task-3.1) и правила статус-машины
// (store.ValidateRawAttributionTransition — единственный владелец правил переходов).
type AttributionStore interface {
	GetRawTrade(ctx context.Context, accountID, brokerTradeID string) (*store.RawTrade, error)
	GetRawTradesByAccount(ctx context.Context, accountID string, filter store.RawTradeFilter) ([]*store.RawTrade, error)
	GetAttributionHistory(ctx context.Context, accountID, brokerTradeID string) ([]*store.RawAttributionTransition, error)
	MarkAttributedWithEvidence(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, evidence json.RawMessage) (*store.RawTrade, error)
	MarkConflictWithEvidence(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, evidence json.RawMessage) (*store.RawTrade, error)
	MarkExternalWithDisposition(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, evidence json.RawMessage) (*store.RawTrade, error)
}

// AttributionService — статус-машина attribution поверх store CAS (task-3.1): каждый переход
// несёт evidence, store атомарно пишет CAS + историю переходов. Правила переходов (какие статусы
// в какие переводимы) принадлежат store (ValidateRawAttributionTransition) и здесь не дублируются.
type AttributionService struct {
	trades AttributionStore
	logger *zap.Logger
}

// NewAttributionService создаёт AttributionService. logger необязателен (nil → nop).
func NewAttributionService(trades AttributionStore, logger *zap.Logger) *AttributionService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &AttributionService{trades: trades, logger: logger}
}

// MarkAttributed — переход в attributed с evidence (unresolved→attributed, REQ-004; совместимый
// evidence обязателен). Возвращает перечитанный факт; проигравший CAS-конкурент получает
// *store.AttributionStatusConflictError (REQ-015) и обязан перечитать результат.
func (s *AttributionService) MarkAttributed(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, ev *Evidence) (*store.RawTrade, error) {
	raw, err := ev.Marshal()
	if err != nil {
		return nil, err
	}
	return s.trades.MarkAttributedWithEvidence(ctx, accountID, brokerTradeID, expected, raw)
}

// MarkConflict — переход в conflict с фиксацией противоречивого evidence в истории (REQ-004/011,
// AC-EDGE-002): unresolved/attributed/external→conflict, а также conflict→conflict (дописывание
// новых противоречивых evidence; разрешение конфликта — вне scope T-53).
func (s *AttributionService) MarkConflict(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, ev *Evidence) (*store.RawTrade, error) {
	raw, err := ev.Marshal()
	if err != nil {
		return nil, err
	}
	return s.trades.MarkConflictWithEvidence(ctx, accountID, brokerTradeID, expected, raw)
}

// MarkExternal — переход в external после сохранённого disposition (REQ-011; путь —
// ExternalDispositionService, task-3.3).
func (s *AttributionService) MarkExternal(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, ev *Evidence) (*store.RawTrade, error) {
	raw, err := ev.Marshal()
	if err != nil {
		return nil, err
	}
	return s.trades.MarkExternalWithDisposition(ctx, accountID, brokerTradeID, expected, raw)
}

// GetRawTrade возвращает сохранённый факт (перечитывание результата для проигравшего CAS-конкурента,
// REQ-015); ошибка вокруг types.ErrNotFound, если факт не существует.
func (s *AttributionService) GetRawTrade(ctx context.Context, accountID, brokerTradeID string) (*store.RawTrade, error) {
	return s.trades.GetRawTrade(ctx, accountID, brokerTradeID)
}

// UnresolvedFacts возвращает unresolved-факты счёта, упорядоченные по first_received_at (очередь
// quarantine, REQ-009); limit ограничивает объём прохода (0 — без ограничения).
func (s *AttributionService) UnresolvedFacts(ctx context.Context, accountID string, limit int) ([]*store.RawTrade, error) {
	unresolved := store.RawAttributionUnresolved
	return s.trades.GetRawTradesByAccount(ctx, accountID, store.RawTradeFilter{AttributionStatus: &unresolved, Limit: limit, ForResolution: true})
}

// LatestAttributionEvidence возвращает evidence последнего attributed-перехода из истории — для
// сравнения совместимости проигравшим CAS-конкурентом (REQ-015, AC-EDGE-006). nil — attributed-
// переход в истории не найден (например, факт переведён legacy-путём без evidence): сравнение
// невозможно, конкуренту безопаснее зафиксировать несовместимость, чем повторить apply.
func (s *AttributionService) LatestAttributionEvidence(ctx context.Context, accountID, brokerTradeID string) (*Evidence, error) {
	history, err := s.trades.GetAttributionHistory(ctx, accountID, brokerTradeID)
	if err != nil {
		return nil, err
	}
	for i := len(history) - 1; i >= 0; i-- {
		tr := history[i]
		if tr.ToStatus != store.RawAttributionAttributed {
			continue
		}
		if len(tr.Evidence) == 0 {
			return nil, nil
		}
		var ev Evidence
		if err := json.Unmarshal(tr.Evidence, &ev); err != nil {
			return nil, errors.Wrap(err, "parse attribution history evidence")
		}
		return &ev, nil
	}
	return nil, nil
}
