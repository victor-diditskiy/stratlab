// trade_attribution.go — интеграция late attribution (t-53, phase-3 task-3.2) в трейд-ленту:
// адаптер evidence-lookup над приватным resolveAttribution (переиспользование ТОЙ ЖЕ логики, которой
// live-путь applyTradeOutcomeClassified связывает trade с позицией — без повторного угадывания) и
// точка входа late resolver'а после успешного catch-up-прохода. Поведение live-пути не меняется.
package position

import (
	"context"

	"github.com/google/uuid"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/attribution"
)

// lateAttributionResolver — late resolver unresolved raw-фактов счёта (t-53, phase-3 task-3.2):
// best-effort вызов после успешного catch-up-прохода (позиции могли доехать после intake факта).
// Реализация — *attribution.LateResolver; nil до DI-провязки (task-4.2) — resolver не запускается.
type lateAttributionResolver interface {
	ResolvePending(ctx context.Context, accountID string, limit int) attribution.PendingSummary
}

// lateAttributionPendingLimit — лимит unresolved-фактов одного resolver-прохода после catch-up
// (остальные остаются в очереди до следующего прохода; упорядочивание по first_received_at — REQ-009).
const lateAttributionPendingLimit = 100

// ResolveAttributionEvidence возвращает canonical evidence атрибуции для broker order/comment —
// ТОТ ЖЕ evidence-lookup, что live-путь apply (приватный resolveAttribution: canonical order identity
// по IDENTITY-REQ-005/006 + order evidence по ORDERS-REQ-006; comment — проверяемое evidence, не
// переопределяющее canonical identity, CON-005). Используется late resolver'ом (task-3.2) для
// ЗАДЕРЖАВШИХСЯ unresolved-фактов; live-путь продолжает работать без изменений.
//
// Возвращает nil evidence без ошибки, когда достаточного evidence нет (тот же порог, что у apply-пути:
// неполная canonical attribution → trade без robot-эффекта) — факт остаётся unresolved (REQ-003/012:
// placement_unknown без attempt evidence T-69 не резолвится). Identity/owner refusal возвращается
// ошибкой — late resolver трактует её как противоречивое evidence (conflict, AC-EDGE-002).
func (b *PositionBook) ResolveAttributionEvidence(ctx context.Context, orderID, comment, symbol, side string) (*attribution.Evidence, error) {
	att, _, err := b.resolveAttribution(ctx, orderID, comment, symbol, side)
	if err != nil {
		return nil, err
	}
	// Порог «достаточного evidence» — как у apply-пути (trade_apply.go: canonical identity + position
	// + robot; иначе факт не применяется к book). Late resolver не угадывает по age/broker net
	// (REQ-012/AC-EDGE-005, CON-005).
	if att.identityID == uuid.Nil || att.positionID == "" || att.robotID == "" {
		return nil, nil
	}
	ev := &attribution.Evidence{
		Source:     attribution.EvidenceSourceOrderIdentity,
		OrderID:    orderID,
		IdentityID: att.identityID.String(),
		RobotID:    att.robotID,
		PositionID: att.positionID,
		Side:       att.side,
		Symbol:     symbol,
	}
	if att.runID != nil {
		ev.RunID = *att.runID
	}
	return ev, nil
}
