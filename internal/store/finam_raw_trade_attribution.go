// finam_raw_trade_attribution.go — статус-машина attribution raw-фактов и история переходов
// (t-53, phase-3 task-3.1; REQ-004/009/011/015). CAS-переход статуса АТОМАРЕН с записью строки
// истории (одна транзакция: UPDATE finam_raw_trades ... WHERE attribution_status=expected +
// INSERT finam_raw_trade_attribution_history) — REQ-009: история первоначальных переходов сохраняется
// при позднем contradictory evidence, полная attribution latency восстанавливается из истории.
//
// Правила переходов (ValidateRawAttributionTransition; REQ-004, REQ-011, CON-004):
//   - unresolved→attributed  — совместимое evidence (REQ-004);
//   - unresolved→external    — сохранённый disposition (REQ-011);
//   - unresolved→conflict    — противоречивое evidence (REQ-004, AC-EDGE-002);
//   - attributed→conflict    — позднее contradictory evidence до аудированного разрешения (REQ-011);
//   - external→conflict      — несовместимое позднее robot evidence после external disposition (REQ-011);
//   - conflict→conflict      — новые противоречивые evidence дописываются в историю; разрешение
//     конфликта после conflict — вне scope T-53 (терминальный до отдельного решения), но запись
//     новых conflict-переходов не блокируется.
//
// Обратные переходы (attributed→unresolved, external→attributed, *→external поверх attributed и т.п.)
// запрещены typed-ошибкой RawAttributionTransitionError. Проигравший CAS-конкурент получает
// *AttributionStatusConflictError с текущим (победившим) статусом и перечитывает результат (REQ-015).
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// ErrRawAttributionTransitionForbidden — переход запрещён правилами статус-машины (task-3.1).
var ErrRawAttributionTransitionForbidden = errors.New("raw trade attribution transition forbidden")

// RawAttributionTransitionError — typed-ошибка запрещённого перехода статус-машины.
type RawAttributionTransitionError struct {
	From   RawAttributionStatus
	To     RawAttributionStatus
	Reason string
}

func (e *RawAttributionTransitionError) Error() string {
	return "attribution transition " + string(e.From) + "→" + string(e.To) + " forbidden: " + e.Reason
}

func (e *RawAttributionTransitionError) Unwrap() error {
	return ErrRawAttributionTransitionForbidden
}

// ValidateRawAttributionTransition фиксирует правила статус-машины attribution (REQ-004/011, CON-004).
// Разрешённые переходы перечислены в комментарии к файлу; всё остальное — запрещено.
func ValidateRawAttributionTransition(from, to RawAttributionStatus) error {
	switch {
	case from == RawAttributionUnresolved:
		switch to {
		case RawAttributionAttributed:
			return nil // совместимое evidence (REQ-004)
		case RawAttributionExternal:
			return nil // сохранённый disposition (REQ-011)
		case RawAttributionConflict:
			return nil // противоречивое evidence (REQ-004)
		}
	case from == RawAttributionAttributed || from == RawAttributionExternal:
		// Позднее contradictory evidence → conflict до аудированного разрешения (REQ-011, CON-004).
		// Обратные переходы и переходы в attributed/external поверх доказанного статуса запрещены.
		if to == RawAttributionConflict {
			return nil
		}
	case from == RawAttributionConflict && to == RawAttributionConflict:
		// conflict — терминальный до отдельного аудированного решения (вне scope T-53),
		// но новые противоречивые evidence фиксируются в истории без блокировки.
		return nil
	}
	return &RawAttributionTransitionError{
		From:   from,
		To:     to,
		Reason: "allowed: unresolved→attributed/external/conflict, attributed/external→conflict, conflict→conflict",
	}
}

// RawAttributionTransition — запись истории переходов attribution-статуса (task-3.1, REQ-009).
type RawAttributionTransition struct {
	ID            int64
	AccountID     string
	BrokerTradeID string
	FromStatus    RawAttributionStatus
	ToStatus      RawAttributionStatus
	Evidence      json.RawMessage
	CreatedAt     time.Time
}

const rawAttributionTransitionColumns = `id, account_id, broker_trade_id, from_status, to_status, evidence, created_at`

// GetAttributionHistory возвращает полную историю переходов факта (account-scoped, AC-EDGE-003),
// упорядоченную по времени записи: восстановление полной attribution latency (REQ-009) и арбитраж
// проигравшего CAS-конкурента по evidence победителя (REQ-015).
func (s *RawTradeStore) GetAttributionHistory(ctx context.Context, accountID, brokerTradeID string) ([]*RawAttributionTransition, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if brokerTradeID == "" {
		return nil, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "broker_trade_id must not be empty"}
	}
	rows, err := s.getDB(ctx).QueryContext(ctx,
		`SELECT `+rawAttributionTransitionColumns+` FROM finam_raw_trade_attribution_history
		 WHERE account_id=$1 AND broker_trade_id=$2 ORDER BY created_at ASC, id ASC`,
		accountID, brokerTradeID)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get attribution history for raw trade %s", brokerTradeID)
	}
	defer rows.Close()

	var out []*RawAttributionTransition
	for rows.Next() {
		var tr RawAttributionTransition
		var evidence []byte
		if err := rows.Scan(&tr.ID, &tr.AccountID, &tr.BrokerTradeID, &tr.FromStatus, &tr.ToStatus, &evidence, &tr.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan attribution history row")
		}
		tr.Evidence = json.RawMessage(evidence)
		out = append(out, &tr)
	}
	return out, rows.Err()
}

// MarkAttributedWithEvidence — атомарный CAS-переход → attributed с записью evidence в историю
// переходов (одна транзакция, task-3.1). Победитель получает перечитанный факт; проигравший
// конкурент — *AttributionStatusConflictError с текущим статусом (REQ-015).
func (s *RawTradeStore) MarkAttributedWithEvidence(ctx context.Context, accountID, brokerTradeID string, expected RawAttributionStatus, evidence json.RawMessage) (*RawTrade, error) {
	return s.transitionAttributionStatusWithHistory(ctx, accountID, brokerTradeID, expected, RawAttributionAttributed, evidence)
}

// MarkConflictWithEvidence — атомарный CAS-переход → conflict с фиксацией противоречивого evidence
// в истории (REQ-004/011, AC-EDGE-002).
func (s *RawTradeStore) MarkConflictWithEvidence(ctx context.Context, accountID, brokerTradeID string, expected RawAttributionStatus, evidence json.RawMessage) (*RawTrade, error) {
	return s.transitionAttributionStatusWithHistory(ctx, accountID, brokerTradeID, expected, RawAttributionConflict, evidence)
}

// MarkExternalWithDisposition — атомарный CAS-переход → external с фиксацией disposition-evidence
// в истории (REQ-011: external только после сохранённого disposition; путь применения —
// ExternalDispositionService, phase-3 task-3.3).
func (s *RawTradeStore) MarkExternalWithDisposition(ctx context.Context, accountID, brokerTradeID string, expected RawAttributionStatus, evidence json.RawMessage) (*RawTrade, error) {
	return s.transitionAttributionStatusWithHistory(ctx, accountID, brokerTradeID, expected, RawAttributionExternal, evidence)
}

// transitionAttributionStatusWithHistory выполняет атомарный CAS-переход статуса с записью истории
// переходов (task-3.1): UPDATE ... WHERE attribution_status = expected и INSERT истории — в одной
// транзакции (REQ-009: история не расходится со статусом; REQ-015: арбитраж сериализован в
// account/trade scope). first_received_at/created_at не меняются (REQ-009/CON-004, guarded store API).
// Проигравший конкурент не применяет переход и не пишет историю, а получает
// *AttributionStatusConflictError с текущим (победившим) статусом.
func (s *RawTradeStore) transitionAttributionStatusWithHistory(ctx context.Context, accountID, brokerTradeID string, expected, next RawAttributionStatus, evidence json.RawMessage) (*RawTrade, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if brokerTradeID == "" {
		return nil, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "broker_trade_id must not be empty"}
	}
	// Правила статус-машины проверяются ДО CAS: запрещённый переход — typed-ошибка без записи.
	if err := ValidateRawAttributionTransition(expected, next); err != nil {
		return nil, err
	}
	if len(evidence) > 0 && !json.Valid(evidence) {
		return nil, &types.ScopeError{Field: "evidence", Reason: "must be a valid JSON document"}
	}

	var result *RawTrade
	var casErr error
	err := s.withTx(ctx, func(tctx context.Context, tx dbQuerier) error {
		res, err := tx.ExecContext(tctx, `
			UPDATE finam_raw_trades SET attribution_status=$3, updated_at=NOW()
			WHERE account_id=$1 AND broker_trade_id=$2 AND attribution_status=$4`,
			accountID, brokerTradeID, string(next), string(expected))
		if err != nil {
			return errors.Wrapf(err, "failed to transition raw trade %s attribution", brokerTradeID)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			// CAS проиграл: историю не пишем, перечитываем текущий статус для проигравшего (REQ-015).
			var current RawAttributionStatus
			scanErr := tx.QueryRowContext(tctx,
				`SELECT attribution_status FROM finam_raw_trades WHERE account_id=$1 AND broker_trade_id=$2`,
				accountID, brokerTradeID).Scan(&current)
			if errors.Is(scanErr, sql.ErrNoRows) {
				casErr = errors.Wrapf(types.ErrNotFound, "raw trade %s", brokerTradeID)
				return nil
			}
			if scanErr != nil {
				return errors.Wrap(scanErr, "read raw trade attribution status")
			}
			casErr = &AttributionStatusConflictError{
				AccountID: accountID, BrokerTradeID: brokerTradeID, Expected: expected, Current: current,
			}
			return nil
		}
		// Победитель CAS: история перехода пишется в той же транзакции (task-3.1, REQ-009).
		if _, err := tx.ExecContext(tctx, `
			INSERT INTO finam_raw_trade_attribution_history
				(account_id, broker_trade_id, from_status, to_status, evidence)
			VALUES ($1, $2, $3, $4, $5)`,
			accountID, brokerTradeID, string(expected), string(next), nullableJSONPtr(evidence)); err != nil {
			return errors.Wrapf(err, "failed to insert attribution history for raw trade %s", brokerTradeID)
		}
		row := tx.QueryRowContext(tctx,
			`SELECT `+rawTradeColumns+` FROM finam_raw_trades WHERE account_id=$1 AND broker_trade_id=$2`,
			accountID, brokerTradeID)
		t, scanErr := rawTradeScan(row)
		if scanErr != nil {
			return errors.Wrap(scanErr, "reread raw trade after attribution transition")
		}
		result = t
		return nil
	})
	if err != nil {
		return nil, err
	}
	if casErr != nil {
		return nil, casErr
	}
	return result, nil
}

// withTx выполняет fn в транзакции raw trade ledger; существующая транзакция контекста
// переиспользуется (паттерн inTx репозитория, порядок полей — см. order_identity_store.go).
func (s *RawTradeStore) withTx(ctx context.Context, fn func(context.Context, dbQuerier) error) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if tx, ok := GetTx(ctx); ok {
		return fn(ctx, tx)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errors.Wrap(err, "begin raw trade attribution transaction")
	}
	tctx := WithTx(ctx, tx)
	if err = fn(tctx, tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return errors.Wrap(tx.Commit(), "commit raw trade attribution transition")
}
