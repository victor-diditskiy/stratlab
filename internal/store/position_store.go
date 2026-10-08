package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// PositionStore — репозиторий позиций робота (R3); двухфазное создание c enum status
// (треб. 25a/26). Все переходы статуса транзакционны (unit-of-work, решение [F]):
// изменение finam_positions и запись перехода в position_events — в одной sql.Tx (AC-RACE.5).
type PositionStore struct {
	db *sql.DB
}

// NewPositionStore создаёт PositionStore.
func NewPositionStore(db *sql.DB) *PositionStore {
	return &PositionStore{db: db}
}

var (
	// ErrPositionNotFound — позиция с таким id не найдена.
	ErrPositionNotFound = errors.New("position not found")
	// ErrPositionInvalidTransition — переход статуса позиции недопустим.
	ErrPositionInvalidTransition = errors.New("invalid position status transition")
	// ErrPositionTransitionConflict — сохранённый status/evidence не подтверждает запрошенный effect.
	ErrPositionTransitionConflict = errors.New("position transition evidence conflict")
	// ErrPositionAmbientTransaction — committed API нельзя вызывать внутри caller-owned transaction.
	ErrPositionAmbientTransaction = errors.New("position committed transition rejects ambient transaction")
)

// PositionTransitionOperation задаёт проверяемую операцию над persistent position.
type PositionTransitionOperation string

const (
	PositionTransitionMarkOpening   PositionTransitionOperation = "mark_opening"
	PositionTransitionAcceptOpen    PositionTransitionOperation = "accept_open_result"
	PositionTransitionBindOpen      PositionTransitionOperation = "bind_open_evidence"
	PositionTransitionBindClose     PositionTransitionOperation = "bind_close_evidence"
	PositionTransitionMarkOpen      PositionTransitionOperation = "mark_open"
	PositionTransitionMarkFailed    PositionTransitionOperation = "mark_failed"
	PositionTransitionMarkClosing   PositionTransitionOperation = "mark_closing"
	PositionTransitionClose         PositionTransitionOperation = "close_position"
	PositionTransitionRevertClosing PositionTransitionOperation = "revert_closing"
)

// PositionTransitionCommand содержит scoped вход одной status/evidence операции.
type PositionTransitionCommand struct {
	PositionID       string
	RobotID          string
	Operation        PositionTransitionOperation
	OrderRef         *types.OrderRef
	ExpectedOrderRef *types.OrderRef
	At               time.Time
	Reason           string
}

// PositionTransitionKind различает committed mutation и доказанные no-op исходы.
type PositionTransitionKind string

const (
	PositionTransitionChanged      PositionTransitionKind = "changed"
	PositionTransitionSameEffect   PositionTransitionKind = "same_effect_noop"
	PositionTransitionTerminalNoop PositionTransitionKind = "terminal_noop"
)

// PositionTransitionResult содержит authoritative snapshot только после owned commit.
type PositionTransitionResult struct {
	Kind     PositionTransitionKind
	Position *FinamPosition
}

// getDB возвращает БД или транзакцию из контекста.
func (s *PositionStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// inTx выполняет fn внутри единой транзакции: при ошибке fn откат, иначе commit.
// tctx несёт транзакцию, поэтому вложенные s.getDB(tctx) пишут в неё.
func (s *PositionStore) inTx(ctx context.Context, fn func(tctx context.Context) error) error {
	if _, ok := GetTx(ctx); ok {
		return fn(ctx)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	tctx := WithTx(ctx, tx)
	if err := fn(tctx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}
	return nil
}

const positionColumns = "id, account_id, robot_id, run_id, symbol, side, status, opened_at, closed_at, open_order_id, close_order_id, open_order_identity_id, close_order_identity_id, open_price, close_price, commission, pnl, exchange, created_at, updated_at, size, signal_entry_price, signal_exit_price, entry_fill_price, exit_fill_price, profit, slippage_entry, slippage_exit"

// positionScan сканирует строку в FinamPosition.
func positionScan(scanner interface{ Scan(...interface{}) error }) (*FinamPosition, error) {
	var p FinamPosition
	// opened_at может быть NULL (draft-позиция до размещения заявки, треб. 12c/AC-HAPPY.2),
	// поэтому сканируется через sql.NullTime (нельзя писать NULL в time.Time напрямую).
	// Прочие nullable-поля (ClosedAt/order-id/цены/size/агрегаты t-34) — одиночные указатели,
	// database/sql сам проставляет NULL → nil (сканирование в **T).
	var openedAt sql.NullTime
	err := scanner.Scan(
		&p.ID, &p.AccountID, &p.RobotID, &p.RunID, &p.Symbol, &p.Side, &p.Status,
		&openedAt, &p.ClosedAt, &p.OpenOrderID, &p.CloseOrderID,
		&p.OpenOrderIdentityID, &p.CloseOrderIdentityID,
		&p.OpenPrice, &p.ClosePrice, &p.Commission, &p.Pnl,
		&p.Exchange, &p.CreatedAt, &p.UpdatedAt,
		&p.Size, &p.SignalEntryPrice, &p.SignalExitPrice, &p.EntryFillPrice,
		&p.ExitFillPrice, &p.Profit, &p.SlippageEntry, &p.SlippageExit,
	)
	if err != nil {
		return nil, err
	}
	p.OpenedAt = openedAt.Time
	return &p, nil
}

// withPositionRef проверяет persisted owner до no-op. Parent locks предшествуют identity lock;
// caller transaction сохраняет владение commit/rollback. Ref не создаёт broker evidence.
func (s *PositionStore) withPositionRef(ctx context.Context, accountID, id string, ref *types.OrderRef, fn func(context.Context, *FinamPosition, *types.OrderRef) error) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	if ref != nil {
		if err := ref.Validate(); err != nil {
			return err
		}
		if ref.AccountID != accountID {
			return &types.OwnerMismatchError{Entity: "order identity"}
		}
	}
	return s.inTx(ctx, func(tctx context.Context) error {
		db := s.getDB(tctx)
		p, err := s.GetPositionByID(tctx, accountID, id)
		if err != nil {
			return err
		}
		if p == nil {
			return ErrPositionNotFound
		}
		parents := writeParents{RobotID: &p.RobotID, PositionIDs: []string{id}}
		if p.RunID != nil {
			parents.RunIDs = append(parents.RunIDs, *p.RunID)
		}
		if ref != nil {
			var run sql.NullString
			err := db.QueryRowContext(tctx, `SELECT run_id FROM finam_order_identities WHERE account_id=$1 AND id=$2`, accountID, ref.IdentityID).Scan(&run)
			if err == sql.ErrNoRows {
				return types.ErrNotFound
			}
			if err != nil {
				return errors.Wrap(err, "read identity parents")
			}
			if run.Valid {
				parents.RunIDs = append(parents.RunIDs, run.String)
			}
		}
		if err := lockWriteParents(tctx, db, accountID, parents); err != nil {
			return err
		}
		p, err = s.GetPositionByID(tctx, accountID, id)
		if err != nil {
			return err
		}
		var persisted *types.OrderRef
		if ref != nil {
			var account, owner, position, oid, eid sql.NullString
			var unresolved bool
			err := db.QueryRowContext(tctx, `SELECT account_id,robot_id,position_id,order_id,exec_id,unresolved_legacy
    FROM finam_order_identities WHERE account_id=$1 AND id=$2 FOR UPDATE`, accountID, ref.IdentityID).
				Scan(&account, &owner, &position, &oid, &eid, &unresolved)
			if err == sql.ErrNoRows {
				return types.ErrNotFound
			}
			if err != nil {
				return errors.Wrap(err, "lock position order identity")
			}
			if unresolved {
				return &types.LegacyIdentityError{Reason: "position transition identity unresolved"}
			}
			if account.String != accountID || owner.String != p.RobotID || position.String != id {
				return &types.OwnerMismatchError{Entity: "position order identity"}
			}
			if (ref.OrderID != "" && ref.OrderID != oid.String) || (ref.ExecID != "" && ref.ExecID != eid.String) || (!oid.Valid && !eid.Valid) {
				return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "position ref aliases differ from persisted identity"}
			}
			canonical := types.OrderRef{AccountID: accountID, IdentityID: ref.IdentityID, OrderID: oid.String, ExecID: eid.String}
			persisted = &canonical
		}
		return fn(tctx, p, persisted)
	})
}

// withRawOrderRef — временный FIX-014 adapter: только lookup настоящего O и typed delegation
// в одной transaction. Ни E fallback, ни создания aliases/payload здесь нет.
func (s *PositionStore) withRawOrderRef(ctx context.Context, accountID, id, orderID string, allowAbsent bool, fn func(context.Context, *types.OrderRef) error) error {
	return s.inTx(ctx, func(tctx context.Context) error {
		if err := validateAccountID(accountID); err != nil {
			return err
		}
		if orderID == "" {
			if allowAbsent {
				return fn(tctx, nil)
			}
			return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "OrderId is required by compatibility adapter"}
		}
		ref, err := NewOrderIdentityStore(s.db).LookupOrderIdentity(tctx, accountID, orderID, "")
		if err != nil {
			return err
		}
		if ref == nil {
			return types.ErrNotFound
		}
		return fn(tctx, ref)
	})
}

// SetOpenOrderRef атомарно привязывает сохранённую identity, включая E-only (raw O = NULL).
func (s *PositionStore) SetOpenOrderRef(ctx context.Context, accountID, id string, ref types.OrderRef) error {
	return s.setPositionOrderRef(ctx, accountID, id, ref, false, false)
}

// SetCloseOrderRef привязывает сохранённую closing identity без нового status/audit.
func (s *PositionStore) SetCloseOrderRef(ctx context.Context, accountID, id string, ref types.OrderRef) error {
	return s.setPositionOrderRef(ctx, accountID, id, ref, true, false)
}

func (s *PositionStore) setPositionOrderRef(ctx context.Context, accountID, id string, ref types.OrderRef, closeRef, onlyClosing bool) error {
	return s.withPositionRef(ctx, accountID, id, &ref, func(tctx context.Context, p *FinamPosition, r *types.OrderRef) error {
		if onlyClosing && p.Status != PositionStatusClosing {
			return nil
		}
		if p.Status == PositionStatusClosed || p.Status == PositionStatusFailed {
			if positionHasOrderRef(p, closeRef, r) {
				return nil
			}
			return ErrPositionTransitionConflict
		}
		if closeRef && p.Status != PositionStatusOpen && p.Status != PositionStatusClosing {
			return errors.Wrapf(ErrPositionInvalidTransition, "set close evidence for %s", p.Status)
		}
		if !closeRef && p.Status != PositionStatusDraft && p.Status != PositionStatusOpening && p.Status != PositionStatusOpen {
			return errors.Wrapf(ErrPositionInvalidTransition, "set open evidence for %s", p.Status)
		}
		currentIdentity, currentOrderID := p.OpenOrderIdentityID, p.OpenOrderID
		if closeRef {
			currentIdentity, currentOrderID = p.CloseOrderIdentityID, p.CloseOrderID
		}
		if currentIdentity != nil {
			if *currentIdentity != r.IdentityID || (currentOrderID != nil && *currentOrderID != r.OrderID) {
				return ErrPositionTransitionConflict
			}
			if currentOrderID != nil || r.OrderID == "" {
				return nil
			}
		}
		column := "open_order"
		if closeRef {
			column = "close_order"
		}
		result, err := s.getDB(tctx).ExecContext(tctx, `UPDATE finam_positions SET `+column+`_identity_id=$3,`+column+`_id=$4,updated_at=NOW()
   WHERE account_id=$1 AND id=$2 AND (`+column+`_identity_id IS DISTINCT FROM $3 OR `+column+`_id IS DISTINCT FROM $4)`, accountID, id, r.IdentityID, nullableString(r.OrderID))
		if err != nil {
			return errors.Wrap(err, "set position order ref")
		}
		if count, err := result.RowsAffected(); err != nil {
			return errors.Wrap(err, "inspect position order ref update")
		} else if count != 1 {
			return ErrPositionTransitionConflict
		}
		return nil
	})
}

// CreatePosition создаёт позицию в заданном статусе и атомарно логирует начальное состояние
// в position_events (→ status). PM создаёт draft без open_order_id до размещения заявки
// (треб. 12c, AC-HAPPY.2); закрытые/открытые позиции (legacy) создаются с соответствующим статусом.
func (s *PositionStore) CreatePosition(ctx context.Context, accountID string, p *FinamPosition) error {
	if err := validateEntityAccount(accountID, p.AccountID); err != nil {
		return err
	}
	p.AccountID = accountID
	return s.inTx(ctx, func(tctx context.Context) error {
		db := s.getDB(tctx)
		if err := lockRobotScope(tctx, db, accountID, p.RobotID); err != nil {
			return err
		}
		if p.RunID != nil {
			var runRobotID string
			if err := db.QueryRowContext(tctx, `SELECT robot_id FROM robot_runs WHERE id = $1 FOR UPDATE`, *p.RunID).Scan(&runRobotID); err != nil {
				if err == sql.ErrNoRows {
					return errors.Wrapf(ErrPositionNotFound, "run %s", *p.RunID)
				}
				return errors.Wrap(err, "failed to validate position run")
			}
			if runRobotID != p.RobotID {
				return &types.OwnerMismatchError{Entity: "run"}
			}
		}
		var openedAt interface{}
		if !p.OpenedAt.IsZero() {
			openedAt = p.OpenedAt
		}

		row := db.QueryRowContext(tctx, `
			INSERT INTO finam_positions
				(account_id, robot_id, run_id, symbol, side, status, opened_at, open_order_id, exchange, size, signal_entry_price)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING id`,
			accountID, p.RobotID, p.RunID, p.Symbol, p.Side, p.Status, openedAt, p.OpenOrderID, p.Exchange,
			p.Size, p.SignalEntryPrice,
		)
		if err := row.Scan(&p.ID); err != nil {
			return errors.Wrapf(err, "failed to create position for robot %s", p.RobotID)
		}

		return s.insertEvent(tctx, &PositionEvent{
			AccountID:  accountID,
			PositionID: p.ID,
			RobotID:    p.RobotID,
			RunID:      p.RunID,
			Symbol:     p.Symbol,
			ToStatus:   p.Status,
		})
	})
}

// GetPositionByID возвращает позицию по id; nil если не найдена.
func (s *PositionStore) GetPositionByID(ctx context.Context, accountID, id string) (*FinamPosition, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+positionColumns+` FROM finam_positions WHERE account_id = $1 AND id = $2`, accountID, id)
	p, err := positionScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get position by id %s", id)
	}
	return p, nil
}

// getPositionByIDForUpdate читает и блокирует одну scoped position только для mutation path.
func (s *PositionStore) getPositionByIDForUpdate(ctx context.Context, accountID, id string) (*FinamPosition, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	row := s.getDB(ctx).QueryRowContext(ctx,
		`SELECT `+positionColumns+` FROM finam_positions WHERE account_id=$1 AND id=$2 FOR UPDATE`, accountID, id)
	p, err := positionScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to lock position %s", id)
	}
	return p, nil
}

// GetOpenPositionsByRobot возвращает открытые позиции робота (status = 'open') для
// восстановления и обработки (треб. 26, решение [B]).
func (s *PositionStore) GetOpenPositionsByRobot(ctx context.Context, accountID, robotID string) ([]*FinamPosition, error) {
	return s.getPositionsByRobotStatus(ctx, accountID, robotID, PositionStatusOpen)
}

// GetDraftPositionsByRobot возвращает draft-позиции робота (status = 'draft') для обработки
// «зависших» незавершённых запусков на старте (треб. 26a, AC-EDGE.6).
func (s *PositionStore) GetDraftPositionsByRobot(ctx context.Context, accountID, robotID string) ([]*FinamPosition, error) {
	return s.getPositionsByRobotStatus(ctx, accountID, robotID, PositionStatusDraft)
}

func (s *PositionStore) getPositionsByRobotStatus(ctx context.Context, accountID, robotID, status string) ([]*FinamPosition, error) {
	return s.getPositionsByRobotStatusIn(ctx, accountID, robotID, status)
}

// GetHeldPositionsByRobot возвращает позиции робота со статусом open | closing | opening (t-32):
// единый набор held-позиций для восстановления и сверки (AC-HAPPY.4/5/6, AC-HAPPY-RESTORE.8).
// opening — персистентный transient открытия, поднимается при восстановлении параллельно open/closing.
func (s *PositionStore) GetHeldPositionsByRobot(ctx context.Context, accountID, robotID string) ([]*FinamPosition, error) {
	return s.getPositionsByRobotStatusIn(ctx, accountID, robotID, PositionStatusOpen, PositionStatusClosing, PositionStatusOpening)
}

// GetHeldPositionsByAccount возвращает все удерживаемые позиции счёта независимо от robotID.
// Используется account-level catch-up, который должен учитывать позиции неактивного процесса робота.
func (s *PositionStore) GetHeldPositionsByAccount(ctx context.Context, accountID string) ([]*FinamPosition, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	rows, err := s.getDB(ctx).QueryContext(ctx,
		`SELECT `+positionColumns+` FROM finam_positions WHERE account_id = $1 AND status IN ($2, $3, $4) ORDER BY opened_at`,
		accountID, PositionStatusOpen, PositionStatusClosing, PositionStatusOpening)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get held positions for account")
	}
	defer rows.Close()
	var positions []*FinamPosition
	for rows.Next() {
		p, err := positionScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan held position")
		}
		positions = append(positions, p)
	}
	return positions, rows.Err()
}

// getPositionsByRobotStatusIn выбирает позиции робота, чей статус входит в statuses.
func (s *PositionStore) getPositionsByRobotStatusIn(ctx context.Context, accountID, robotID string, statuses ...string) ([]*FinamPosition, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	db := s.getDB(ctx)

	ph := make([]string, len(statuses))
	args := make([]interface{}, 0, len(statuses)+2)
	args = append(args, accountID, robotID)
	for i, st := range statuses {
		ph[i] = fmt.Sprintf("$%d", i+3)
		args = append(args, st)
	}

	rows, err := db.QueryContext(ctx,
		`SELECT `+positionColumns+` FROM finam_positions WHERE account_id = $1 AND robot_id = $2 AND status IN (`+
			strings.Join(ph, ",")+`) ORDER BY opened_at`, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get positions status %v for robot %s", statuses, robotID)
	}
	defer rows.Close()

	var positions []*FinamPosition
	for rows.Next() {
		p, err := positionScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan position")
		}
		positions = append(positions, p)
	}
	return positions, rows.Err()
}

// CountByStatus возвращает количество позиций заданного статуса (замена CountByIsOpen, [B]).
func (s *PositionStore) CountByStatus(ctx context.Context, accountID, status string) (int64, error) {
	if err := validateAccountID(accountID); err != nil {
		return 0, err
	}
	db := s.getDB(ctx)

	var n int64
	err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM finam_positions WHERE account_id = $1 AND status = $2`, accountID, status,
	).Scan(&n)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to count positions by status %s", status)
	}
	return n, nil
}

// MarkOpen переводит draft|opening → open, проставляет open_order_id и opened_at, атомарно с записью
// аудита (треб. 12c/26, решение [D]): opening фиксируется в подтверждённую open (single-author —
// только по подтверждённому fill; t-32). Идемпотентен (AC-EDGE.10): повторный вызов для уже открытой
// позиции — no-op; переход не из draft|opening — ошибка.
func (s *PositionStore) MarkOpen(ctx context.Context, accountID, id, orderID string, at time.Time) error {
	return s.withRawOrderRef(ctx, accountID, id, orderID, false, func(tctx context.Context, ref *types.OrderRef) error {
		return s.MarkOpenRef(tctx, accountID, id, *ref, at)
	})
}

// MarkOpenRef — основной typed переход; owner guard выполняется до status no-op.
func (s *PositionStore) MarkOpenRef(ctx context.Context, accountID, id string, ref types.OrderRef, at time.Time) error {
	return s.withPositionRef(ctx, accountID, id, &ref, func(tctx context.Context, p *FinamPosition, r *types.OrderRef) error {
		var identity interface{}
		orderID := ""
		if r != nil {
			identity = r.IdentityID
			orderID = r.OrderID
		}
		return s.transition(tctx, accountID, id, PositionStatusOpen, func(txctx context.Context, _ *FinamPosition) error {
			return s.execPositionUpdate(txctx, `UPDATE finam_positions SET status='open',
    open_order_id=$3,open_order_identity_id=$4, opened_at=$5,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, id, nullableString(orderID), identity, at)
		}, orderID, nil, func(current *FinamPosition) bool { return positionHasOrderRef(current, false, r) }, PositionStatusDraft, PositionStatusOpening)
	})
}

// MarkFailed переводит draft|opening|open → failed (сбой исполнения, откат «зависшего» draft либо
// phantom-open open_not_confirmed, AC-ERR.1/26a, t-27 треб. 12), атомарно с записью аудита.
// Идемпотентен для already-failed; переход не из draft|opening|open — ошибка.
// reason используется только для логируемого/диагностируемого смысла, в БД не хранится.
func (s *PositionStore) MarkFailed(ctx context.Context, accountID, id, reason string) error {
	return s.transition(ctx, accountID, id, PositionStatusFailed, func(tctx context.Context, p *FinamPosition) error {
		res, err := s.getDB(tctx).ExecContext(tctx, `
			UPDATE finam_positions SET status = $2, updated_at = NOW() WHERE id = $1 AND account_id = $3`,
			id, PositionStatusFailed, accountID,
		)
		if err != nil {
			return errors.Wrapf(err, "failed to mark position %s failed", id)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return errors.Wrap(err, "inspect failed position update")
		}
		if n != 1 {
			return errors.Wrapf(ErrPositionNotFound, "position %s to fail", id)
		}
		return nil
	}, "", ptrStr(reason), func(*FinamPosition) bool { return true }, PositionStatusDraft, PositionStatusOpening, PositionStatusOpen)
}

// MarkOpening переводит draft → opening (персистентный transient «открывающая заявка размещена/
// размещается», t-32): фиксируется ДО размещения открывающего ордера (AC-HAPPY-OPEN.1). ТС знает об
// открытой заявке и не открывает новую позицию (held). Проставляет open_order_id (биржевой id
// найденного ордера при восстановлении либо пуст при live-размещении). Идемпотентен для already-opening;
// переход не из draft — ошибка.
func (s *PositionStore) MarkOpening(ctx context.Context, accountID, id, orderID string) error {
	return s.withRawOrderRef(ctx, accountID, id, orderID, true, func(tctx context.Context, ref *types.OrderRef) error {
		return s.MarkOpeningRef(tctx, accountID, id, ref)
	})
}

// MarkOpeningRef — основной typed переход; owner guard выполняется до status no-op.
func (s *PositionStore) MarkOpeningRef(ctx context.Context, accountID, id string, ref *types.OrderRef) error {
	return s.withPositionRef(ctx, accountID, id, ref, func(tctx context.Context, p *FinamPosition, r *types.OrderRef) error {
		var identity interface{}
		orderID := ""
		if r != nil {
			identity = r.IdentityID
			orderID = r.OrderID
		}
		return s.transition(tctx, accountID, id, PositionStatusOpening, func(txctx context.Context, _ *FinamPosition) error {
			return s.execPositionUpdate(txctx, `UPDATE finam_positions SET status='opening',
    open_order_id=$3,open_order_identity_id=$4,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, id, nullableString(orderID), identity)
		}, orderID, nil, func(current *FinamPosition) bool { return positionHasOrderRef(current, false, r) }, PositionStatusDraft)
	})
}

// ClosePosition закрывает позицию (status = 'closed') с закрывающим ордером/временем, атомарно с
// записью аудита → closed (треб. 26, [F]; AC-HAPPY.5/AC-RACE.5; t-27 closing→closed). Допустимые
// исходные статусы: draft|open|closing. Идемпотентен для уже закрытой позиции.
//
// (t-34, task-1.3) ClosePosition НЕ пишет метричные показатели (close_price/commission/pnl): единым
// автором исполнений/агрегатов становится трейд-лента (треб. 20). close_price/commission/pnl остаются
// колонками для совместимости читателей (§10) — здесь просто не заполняются.
func (s *PositionStore) ClosePosition(ctx context.Context, accountID, id, orderID string, at time.Time) error {
	return s.withRawOrderRef(ctx, accountID, id, orderID, false, func(tctx context.Context, ref *types.OrderRef) error {
		return s.ClosePositionRef(tctx, accountID, id, *ref, at)
	})
}

// ClosePositionRef — основной typed переход; owner guard выполняется до status no-op.
func (s *PositionStore) ClosePositionRef(ctx context.Context, accountID, id string, ref types.OrderRef, at time.Time) error {
	return s.withPositionRef(ctx, accountID, id, &ref, func(tctx context.Context, p *FinamPosition, r *types.OrderRef) error {
		var identity interface{}
		orderID := ""
		if r != nil {
			identity = r.IdentityID
			orderID = r.OrderID
		}
		return s.transition(tctx, accountID, id, PositionStatusClosed, func(txctx context.Context, _ *FinamPosition) error {
			return s.execPositionUpdate(txctx, `UPDATE finam_positions SET status='closed',
    close_order_id=$3,close_order_identity_id=$4, closed_at=$5,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, id, nullableString(orderID), identity, at)
		}, orderID, nil, func(current *FinamPosition) bool { return positionHasOrderRef(current, true, r) }, PositionStatusDraft, PositionStatusOpen, PositionStatusClosing)
	})
}

// SetSignalExitPrice проставляет signal_exit_price позиции (t-34, task-1.3/3.2): close-цена свечи
// ПРИНЯТОГО close-сигнала. Вызывается на принятом сигнале (после гейтов), а НЕ в MarkClosing (§7):
// RevertClosing не очищает сигнальную цену — расхождение с фактическим исполнением само по себе сигнал.
// Не переход статуса → аудит не пишет. Идемпотентен (перезапись той же/новой ценой).
func (s *PositionStore) SetSignalExitPrice(ctx context.Context, accountID, id string, price float64) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	db := s.getDB(ctx)
	_, err := db.ExecContext(ctx, `
		UPDATE finam_positions
		SET signal_exit_price = $2, updated_at = NOW()
		WHERE id = $1 AND account_id = $3`,
		id, price, accountID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to set signal exit price for position %s", id)
	}
	return nil
}

// UpdatePositionMetrics пишет агрегаты позиции (t-34, task-4.3; единый автор — трейд-лента, треб. 8/20):
// entry_fill_price/exit_fill_price/profit/slippage_entry/slippage_exit. Вызывается на точках пересчёта
// (переход в closed и догон). Не переход статуса → аудит не пишет. Идемпотентен (перезапись тех же значений
// повторным пересчётом). NULL-поля записываются как SQL NULL (сброс при пересчёте без данных стороны).
func (s *PositionStore) UpdatePositionMetrics(ctx context.Context, accountID, id string, m PositionMetrics) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	db := s.getDB(ctx)
	_, err := db.ExecContext(ctx, `
		UPDATE finam_positions
		SET entry_fill_price = $2, exit_fill_price = $3, profit = $4, slippage_entry = $5, slippage_exit = $6,
		    updated_at = NOW()
		WHERE id = $1 AND account_id = $7`,
		id, m.EntryFillPrice, m.ExitFillPrice, m.Profit, m.SlippageEntry, m.SlippageExit, accountID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update position metrics for %s", id)
	}
	return nil
}

// MarkClosing — FIX-014 adapter open → closing для уже доказанного broker OrderId.
// Переход и audit делегируются MarkClosingRef; пустой/недоказанный O отклоняется.
// Идемпотентен для already-closing; переход не из open — ошибка. requestedAt — запрошенное время
// закрытия (для диагностики/будущего использования; в БД не пишется).
func (s *PositionStore) MarkClosing(ctx context.Context, accountID, id, orderID string, at time.Time) error {
	return s.withRawOrderRef(ctx, accountID, id, orderID, false, func(tctx context.Context, ref *types.OrderRef) error {
		return s.MarkClosingRef(tctx, accountID, id, *ref, at)
	})
}

// MarkClosingRef — основной typed переход; owner guard выполняется до status no-op.
func (s *PositionStore) MarkClosingRef(ctx context.Context, accountID, id string, ref types.OrderRef, at time.Time) error {
	return s.withPositionRef(ctx, accountID, id, &ref, func(tctx context.Context, p *FinamPosition, r *types.OrderRef) error {
		var identity interface{}
		orderID := ""
		if r != nil {
			identity = r.IdentityID
			orderID = r.OrderID
		}
		return s.transition(tctx, accountID, id, PositionStatusClosing, func(txctx context.Context, _ *FinamPosition) error {
			return s.execPositionUpdate(txctx, `UPDATE finam_positions SET status='closing',
    close_order_id=$3,close_order_identity_id=$4,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, id, nullableString(orderID), identity)
		}, orderID, nil, func(current *FinamPosition) bool { return positionHasOrderRef(current, true, r) }, PositionStatusOpen)
	})
}

// RevertClosing переводит closing → open (близ не подтверждён: отказан брокером либо на рестарте
// эффективного близ-ордера нет, t-27 треб. 3/7, AC-HAPPY.6), атомарно с записью аудита.
// close_order_id очищается (Q5 — ордер не подтвердил закрытие). Идемпотентен для already-open;
// переход не из closing — ошибка.
func (s *PositionStore) RevertClosing(ctx context.Context, accountID, id string) error {
	return s.transition(ctx, accountID, id, PositionStatusOpen, func(tctx context.Context, p *FinamPosition) error {
		res, err := s.getDB(tctx).ExecContext(tctx, `
			UPDATE finam_positions
			SET status = $2, close_order_id = NULL, close_order_identity_id = NULL, updated_at = NOW()
			WHERE id = $1 AND account_id = $3`,
			id, PositionStatusOpen, accountID,
		)
		if err != nil {
			return errors.Wrapf(err, "failed to revert position %s to open", id)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return errors.Wrap(err, "inspect reverted position update")
		}
		if n != 1 {
			return errors.Wrapf(ErrPositionNotFound, "position %s to open", id)
		}
		return nil
	}, "", nil, func(current *FinamPosition) bool {
		return current.CloseOrderID == nil && current.CloseOrderIdentityID == nil
	}, PositionStatusClosing)
}

// SetCloseOrderID проставляет/сверяет close_order_id у уже-closing позиции с активным близ-ордером
// (t-27 треб. 11, AC-HAPPY.5). НЕ переход статуса → НЕ пишет аудит-запись (аудит закрытия случится
// при ClosePosition/RevertClosing). Идемпотентен: если close_order_id уже равен заданному — no-op;
// условие в WHERE гарантирует, что не-`closing`/чужие позиции не трогаются (после close/revert не
// перетирает close_order_id подтверждённого закрытия).
func (s *PositionStore) SetCloseOrderID(ctx context.Context, accountID, id, orderID string) error {
	return s.withRawOrderRef(ctx, accountID, id, orderID, false, func(tctx context.Context, ref *types.OrderRef) error {
		return s.SetCloseOrderIDRef(tctx, accountID, id, *ref)
	})
}

// SetCloseOrderIDRef сохраняет обе ссылки closing позиции, без status transition/audit.
func (s *PositionStore) SetCloseOrderIDRef(ctx context.Context, accountID, id string, ref types.OrderRef) error {
	return s.setPositionOrderRef(ctx, accountID, id, ref, true, true)
}

// transition — общий транзакционный переход статуса: проверка допустимости, применение
// изменения (apply), атомарная запись аудита from→to. fromStatuses задаёт набор ИСХОДНЫХ статусов,
// из которых допустим переход (per-операционная валидация, t-27 — не глобальный хардкод draft|open).
// Идемпотентность для to-status: уже-в-целевом — no-op. Недопустимый исходный статус →
// ErrPositionInvalidTransition. orderID/requestID прокидываются в аудит-запись при наличии.
func (s *PositionStore) transition(ctx context.Context, accountID, id, toStatus string, apply func(tctx context.Context, p *FinamPosition) error, orderID string, requestID *string, sameEffect func(*FinamPosition) bool, fromStatuses ...string) error {
	_, err := s.transitionResult(ctx, accountID, id, "", toStatus, apply, orderID, requestID, sameEffect, fromStatuses...)
	return err
}

// ApplyPositionCommitted исполняет один operation-aware transition под собственной транзакцией.
// Возвращает snapshot только после commit и отказывает до SQL при ambient transaction.
func (s *PositionStore) ApplyPositionCommitted(ctx context.Context, accountID string, command PositionTransitionCommand) (PositionTransitionResult, error) {
	if _, ok := GetTx(ctx); ok {
		return PositionTransitionResult{}, ErrPositionAmbientTransaction
	}
	if err := validateAccountID(accountID); err != nil {
		return PositionTransitionResult{}, err
	}
	if command.PositionID == "" || command.RobotID == "" {
		return PositionTransitionResult{}, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "position and robot ids are required"}
	}
	for _, ref := range []*types.OrderRef{command.OrderRef, command.ExpectedOrderRef} {
		if ref == nil {
			continue
		}
		if err := ref.Validate(); err != nil {
			return PositionTransitionResult{}, err
		}
		if ref.AccountID != accountID {
			return PositionTransitionResult{}, &types.OwnerMismatchError{Entity: "order identity account"}
		}
	}
	if err := validatePositionTransitionCommand(command); err != nil {
		return PositionTransitionResult{}, err
	}

	var outcome PositionTransitionResult
	err := s.inTx(ctx, func(tctx context.Context) error {
		ref := command.OrderRef
		if command.Operation == PositionTransitionRevertClosing {
			ref = command.ExpectedOrderRef
		}
		if ref == nil {
			var err error
			outcome, err = s.applyPositionCommand(tctx, accountID, command, nil)
			return err
		}
		return s.withPositionRef(tctx, accountID, command.PositionID, ref, func(lockedCtx context.Context, _ *FinamPosition, canonical *types.OrderRef) error {
			var err error
			outcome, err = s.applyPositionCommand(lockedCtx, accountID, command, canonical)
			return err
		})
	})
	return positionTransitionCommittedOutcome(outcome, err)
}

// positionTransitionCommittedOutcome публикует результат только после успешного commit.
func positionTransitionCommittedOutcome(outcome PositionTransitionResult, err error) (PositionTransitionResult, error) {
	if err != nil {
		return PositionTransitionResult{}, err
	}
	return outcome, nil
}

func validatePositionTransitionCommand(command PositionTransitionCommand) error {
	switch command.Operation {
	case PositionTransitionMarkOpening, PositionTransitionMarkFailed:
	case PositionTransitionAcceptOpen, PositionTransitionBindOpen, PositionTransitionBindClose, PositionTransitionMarkOpen, PositionTransitionMarkClosing, PositionTransitionClose:
		if command.OrderRef == nil {
			return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "operation requires order evidence"}
		}
	case PositionTransitionRevertClosing:
		if command.ExpectedOrderRef == nil {
			return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "revert requires expected close evidence"}
		}
	default:
		return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "unknown position transition operation"}
	}
	if command.Operation != PositionTransitionRevertClosing && command.ExpectedOrderRef != nil {
		return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "unexpected expected-order evidence"}
	}
	return nil
}

func (s *PositionStore) applyPositionCommand(ctx context.Context, accountID string, command PositionTransitionCommand, ref *types.OrderRef) (PositionTransitionResult, error) {
	if command.Operation == PositionTransitionAcceptOpen {
		p, err := s.getPositionByIDForUpdate(ctx, accountID, command.PositionID)
		if err != nil {
			return PositionTransitionResult{}, err
		}
		if p == nil {
			return PositionTransitionResult{}, errors.Wrapf(ErrPositionNotFound, "position %s", command.PositionID)
		}
		if p.RobotID != command.RobotID {
			return PositionTransitionResult{}, &types.OwnerMismatchError{Entity: "position robot"}
		}
		if p.Status != PositionStatusOpening && p.Status != PositionStatusOpen {
			return PositionTransitionResult{}, errors.Wrapf(ErrPositionInvalidTransition, "accept open result for %s", p.Status)
		}
		if positionHasOrderRef(p, false, ref) {
			return PositionTransitionResult{Kind: PositionTransitionSameEffect, Position: p}, nil
		}
		// A successful placement may bind its canonical order evidence to an opening row exactly once.
		// An already-open row must carry the same evidence, because a stream fact is authoritative there.
		if p.Status != PositionStatusOpening || p.OpenOrderID != nil || p.OpenOrderIdentityID != nil {
			return PositionTransitionResult{}, ErrPositionTransitionConflict
		}
		result, err := s.getDB(ctx).ExecContext(ctx, `UPDATE finam_positions
    SET open_order_id=$3,open_order_identity_id=$4,updated_at=NOW()
    WHERE account_id=$1 AND id=$2 AND status='opening'`, accountID, command.PositionID,
			nullableString(ref.OrderID), ref.IdentityID)
		if err != nil {
			return PositionTransitionResult{}, errors.Wrap(err, "bind accepted open order evidence")
		}
		count, err := result.RowsAffected()
		if err != nil {
			return PositionTransitionResult{}, errors.Wrap(err, "inspect accepted open order evidence")
		}
		if count != 1 {
			return PositionTransitionResult{}, ErrPositionTransitionConflict
		}
		updated, err := s.getPositionByIDForUpdate(ctx, accountID, command.PositionID)
		if err != nil {
			return PositionTransitionResult{}, err
		}
		if updated == nil {
			return PositionTransitionResult{}, errors.Wrapf(ErrPositionNotFound, "position %s after open evidence binding", command.PositionID)
		}
		return PositionTransitionResult{Kind: PositionTransitionChanged, Position: updated}, nil
	}
	if command.Operation == PositionTransitionBindOpen || command.Operation == PositionTransitionBindClose {
		p, err := s.getPositionByIDForUpdate(ctx, accountID, command.PositionID)
		if err != nil {
			return PositionTransitionResult{}, err
		}
		if p == nil {
			return PositionTransitionResult{}, errors.Wrapf(ErrPositionNotFound, "position %s", command.PositionID)
		}
		if p.RobotID != command.RobotID {
			return PositionTransitionResult{}, &types.OwnerMismatchError{Entity: "position robot"}
		}
		closeRef := command.Operation == PositionTransitionBindClose
		identity, orderID := p.OpenOrderIdentityID, p.OpenOrderID
		if closeRef {
			identity, orderID = p.CloseOrderIdentityID, p.CloseOrderID
		}
		if positionHasOrderRef(p, closeRef, ref) {
			return PositionTransitionResult{Kind: PositionTransitionSameEffect, Position: p}, nil
		}
		if identity != nil || orderID != nil {
			return PositionTransitionResult{}, ErrPositionTransitionConflict
		}
		if closeRef {
			if p.Status != PositionStatusOpen && p.Status != PositionStatusClosing {
				return PositionTransitionResult{}, errors.Wrapf(ErrPositionInvalidTransition, "bind close evidence for %s", p.Status)
			}
		} else if p.Status != PositionStatusOpening && p.Status != PositionStatusOpen && p.Status != PositionStatusClosing {
			return PositionTransitionResult{}, errors.Wrapf(ErrPositionInvalidTransition, "bind open evidence for %s", p.Status)
		}
		query := `UPDATE finam_positions SET open_order_id=$3,open_order_identity_id=$4,updated_at=NOW() WHERE account_id=$1 AND id=$2`
		if closeRef {
			query = `UPDATE finam_positions SET close_order_id=$3,close_order_identity_id=$4,updated_at=NOW() WHERE account_id=$1 AND id=$2`
		}
		result, err := s.getDB(ctx).ExecContext(ctx, query, accountID, command.PositionID, nullableString(ref.OrderID), ref.IdentityID)
		if err != nil {
			return PositionTransitionResult{}, errors.Wrap(err, "bind position order evidence")
		}
		count, err := result.RowsAffected()
		if err != nil {
			return PositionTransitionResult{}, errors.Wrap(err, "inspect bound position evidence")
		}
		if count != 1 {
			return PositionTransitionResult{}, ErrPositionNotFound
		}
		updated, err := s.getPositionByIDForUpdate(ctx, accountID, command.PositionID)
		if err != nil {
			return PositionTransitionResult{}, err
		}
		if updated == nil {
			return PositionTransitionResult{}, errors.Wrapf(ErrPositionNotFound, "position %s after evidence binding", command.PositionID)
		}
		return PositionTransitionResult{Kind: PositionTransitionChanged, Position: updated}, nil
	}

	var toStatus string
	var orderID string
	var sameEffect func(*FinamPosition) bool
	var from []string
	var apply func(context.Context, *FinamPosition) error
	identityArg := func(r *types.OrderRef) interface{} {
		if r == nil {
			return nil
		}
		return r.IdentityID
	}
	orderIDArg := func(r *types.OrderRef) string {
		if r == nil {
			return ""
		}
		return r.OrderID
	}
	setEvidence := func(r *types.OrderRef) []interface{} {
		return []interface{}{nullableString(orderIDArg(r)), identityArg(r)}
	}
	update := func(query string, args ...interface{}) error {
		result, err := s.getDB(ctx).ExecContext(ctx, query, args...)
		if err != nil {
			return errors.Wrap(err, "apply committed position transition")
		}
		count, err := result.RowsAffected()
		if err != nil {
			return errors.Wrap(err, "inspect committed position transition")
		}
		if count != 1 {
			return ErrPositionNotFound
		}
		return nil
	}

	switch command.Operation {
	case PositionTransitionMarkOpening:
		toStatus, from = PositionStatusOpening, []string{PositionStatusDraft}
		orderID, sameEffect = orderIDArg(ref), func(p *FinamPosition) bool { return positionHasOrderRef(p, false, ref) }
		apply = func(_ context.Context, p *FinamPosition) error {
			evidence := setEvidence(ref)
			return update(`UPDATE finam_positions SET status='opening',open_order_id=$3,open_order_identity_id=$4,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, command.PositionID, evidence[0], evidence[1])
		}
	case PositionTransitionMarkOpen:
		toStatus, from = PositionStatusOpen, []string{PositionStatusDraft, PositionStatusOpening}
		orderID, sameEffect = orderIDArg(ref), func(p *FinamPosition) bool { return positionHasOrderRef(p, false, ref) }
		apply = func(_ context.Context, p *FinamPosition) error {
			evidence := setEvidence(ref)
			return update(`UPDATE finam_positions SET status='open',open_order_id=$3,open_order_identity_id=$4,opened_at=$5,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, command.PositionID, evidence[0], evidence[1], command.At)
		}
	case PositionTransitionMarkFailed:
		toStatus, from = PositionStatusFailed, []string{PositionStatusDraft, PositionStatusOpening, PositionStatusOpen}
		sameEffect = func(p *FinamPosition) bool { return ref == nil || positionHasOrderRef(p, false, ref) }
		apply = func(_ context.Context, _ *FinamPosition) error {
			if ref != nil {
				evidence := setEvidence(ref)
				return update(`UPDATE finam_positions SET status='failed',open_order_id=$3,open_order_identity_id=$4,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, command.PositionID, evidence[0], evidence[1])
			}
			return update(`UPDATE finam_positions SET status='failed',updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, command.PositionID)
		}
	case PositionTransitionMarkClosing:
		toStatus, from = PositionStatusClosing, []string{PositionStatusOpen}
		orderID, sameEffect = orderIDArg(ref), func(p *FinamPosition) bool { return positionHasOrderRef(p, true, ref) }
		apply = func(_ context.Context, _ *FinamPosition) error {
			evidence := setEvidence(ref)
			return update(`UPDATE finam_positions SET status='closing',close_order_id=$3,close_order_identity_id=$4,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, command.PositionID, evidence[0], evidence[1])
		}
	case PositionTransitionClose:
		toStatus, from = PositionStatusClosed, []string{PositionStatusDraft, PositionStatusOpen, PositionStatusClosing}
		orderID, sameEffect = orderIDArg(ref), func(p *FinamPosition) bool { return positionHasOrderRef(p, true, ref) }
		apply = func(_ context.Context, _ *FinamPosition) error {
			evidence := setEvidence(ref)
			return update(`UPDATE finam_positions SET status='closed',close_order_id=$3,close_order_identity_id=$4,closed_at=$5,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, command.PositionID, evidence[0], evidence[1], command.At)
		}
	case PositionTransitionRevertClosing:
		toStatus, from = PositionStatusOpen, []string{PositionStatusClosing}
		expected := command.ExpectedOrderRef
		current, err := s.getPositionByIDForUpdate(ctx, accountID, command.PositionID)
		if err != nil {
			return PositionTransitionResult{}, err
		}
		if current == nil {
			return PositionTransitionResult{}, errors.Wrapf(ErrPositionNotFound, "position %s", command.PositionID)
		}
		if current.RobotID != command.RobotID {
			return PositionTransitionResult{}, &types.OwnerMismatchError{Entity: "position robot"}
		}
		if current.Status != PositionStatusClosing || !positionHasOrderRef(current, true, expected) {
			return PositionTransitionResult{}, ErrPositionTransitionConflict
		}
		sameEffect = func(p *FinamPosition) bool { return p.CloseOrderID == nil && p.CloseOrderIdentityID == nil }
		apply = func(_ context.Context, _ *FinamPosition) error {
			return update(`UPDATE finam_positions SET status='open',close_order_id=NULL,close_order_identity_id=NULL,updated_at=NOW() WHERE account_id=$1 AND id=$2`, accountID, command.PositionID)
		}
	default:
		return PositionTransitionResult{}, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "unknown position transition operation"}
	}
	return s.transitionResult(ctx, accountID, command.PositionID, command.RobotID, toStatus, apply, orderID, nil, sameEffect, from...)
}

func positionHasOrderRef(p *FinamPosition, closeRef bool, ref *types.OrderRef) bool {
	orderID, identityID := p.OpenOrderID, p.OpenOrderIdentityID
	if closeRef {
		orderID, identityID = p.CloseOrderID, p.CloseOrderIdentityID
	}
	if ref == nil {
		return orderID == nil && identityID == nil
	}
	if identityID == nil || *identityID != ref.IdentityID {
		return false
	}
	if ref.OrderID == "" {
		return orderID == nil
	}
	return orderID != nil && *orderID == ref.OrderID
}

func (s *PositionStore) execPositionUpdate(ctx context.Context, query string, args ...interface{}) error {
	result, err := s.getDB(ctx).ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "update locked position")
	}
	count, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "inspect locked position update")
	}
	if count != 1 {
		return ErrPositionNotFound
	}
	return nil
}

func (s *PositionStore) transitionResult(ctx context.Context, accountID, id, expectedRobotID, toStatus string, apply func(tctx context.Context, p *FinamPosition) error, orderID string, requestID *string, sameEffect func(*FinamPosition) bool, fromStatuses ...string) (PositionTransitionResult, error) {
	if err := validateAccountID(accountID); err != nil {
		return PositionTransitionResult{}, err
	}
	var outcome PositionTransitionResult
	err := s.inTx(ctx, func(tctx context.Context) error {
		p, err := s.GetPositionByID(tctx, accountID, id)
		if err != nil {
			return err
		}
		if p == nil {
			return errors.Wrapf(ErrPositionNotFound, "position %s", id)
		}
		parents := writeParents{RobotID: &p.RobotID, PositionIDs: []string{id}}
		if p.RunID != nil {
			parents.RunIDs = []string{*p.RunID}
		}
		if err := lockWriteParents(tctx, s.getDB(tctx), accountID, parents); err != nil {
			return err
		}
		p, err = s.getPositionByIDForUpdate(tctx, accountID, id)
		if err != nil {
			return err
		}
		if p == nil {
			return errors.Wrapf(ErrPositionNotFound, "position %s", id)
		}
		if expectedRobotID != "" && p.RobotID != expectedRobotID {
			return &types.OwnerMismatchError{Entity: "position robot"}
		}
		if p.Status == toStatus {
			if sameEffect == nil || !sameEffect(p) {
				return ErrPositionTransitionConflict
			}
			kind := PositionTransitionSameEffect
			if p.Status == PositionStatusClosed {
				kind = PositionTransitionTerminalNoop
			}
			outcome = PositionTransitionResult{Kind: kind, Position: p}
			return nil
		}
		if !containsStatus(fromStatuses, p.Status) {
			return errors.Wrapf(ErrPositionInvalidTransition, "from %s to %s", p.Status, toStatus)
		}

		if err := apply(tctx, p); err != nil {
			return err
		}
		updated, err := s.getPositionByIDForUpdate(tctx, accountID, id)
		if err != nil {
			return err
		}
		if updated == nil {
			return errors.Wrapf(ErrPositionNotFound, "position %s after transition", id)
		}

		var orderIDPtr *string
		if orderID != "" {
			orderIDPtr = ptrStr(orderID)
		}
		var identityID = updated.OpenOrderIdentityID
		if toStatus == PositionStatusClosing || toStatus == PositionStatusClosed {
			identityID = updated.CloseOrderIdentityID
		}
		if err := s.insertEvent(tctx, &PositionEvent{
			AccountID:       accountID,
			PositionID:      p.ID,
			RobotID:         p.RobotID,
			RunID:           p.RunID,
			Symbol:          p.Symbol,
			FromStatus:      p.Status,
			ToStatus:        toStatus,
			RequestID:       requestID,
			OrderID:         orderIDPtr,
			OrderIdentityID: identityID,
		}); err != nil {
			return err
		}
		outcome = PositionTransitionResult{Kind: PositionTransitionChanged, Position: updated}
		return nil
	})
	if err != nil {
		return PositionTransitionResult{}, err
	}
	return outcome, nil
}

// containsStatus сообщает, присутствует ли статус s в наборе fromStatuses.
func containsStatus(fromStatuses []string, s string) bool {
	for _, fs := range fromStatuses {
		if fs == s {
			return true
		}
	}
	return false
}

// insertEvent добавляет запись в position_events (audit-trail, append-only).
func (s *PositionStore) insertEvent(ctx context.Context, ev *PositionEvent) error {
	_, err := s.getDB(ctx).ExecContext(ctx, `
		INSERT INTO position_events
			(position_id, robot_id, run_id, symbol, from_status, to_status, request_id, order_id, order_identity_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		ev.PositionID, ev.RobotID, ev.RunID, ev.Symbol, nullableStr(ev.FromStatus),
		ev.ToStatus, ev.RequestID, ev.OrderID, ev.OrderIdentityID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to write position event for position %s", ev.PositionID)
	}
	return nil
}

// positionEventScan сканирует строку position_events в PositionEvent (треб. 26b–26f).
// from_status у начального события создания — NULL, поэтому сканируется через sql.NullString
// (нельзя писать NULL в string напрямую); остальные nullable-поля (run_id/request_id/order_id) —
// одиночные указатели, database/sql сам ставит NULL → nil.
func positionEventScan(scanner interface{ Scan(...interface{}) error }) (*PositionEvent, error) {
	var e PositionEvent
	var fromStatus sql.NullString
	err := scanner.Scan(
		&e.ID, &e.PositionID, &e.RobotID, &e.RunID, &e.Symbol,
		&fromStatus, &e.ToStatus, &e.EventTime, &e.RequestID, &e.OrderID, &e.OrderIdentityID,
	)
	if err != nil {
		return nil, err
	}
	e.FromStatus = fromStatus.String
	return &e, nil
}

// GetPositionEventsByPositionID возвращает историю переходов позиции (чтение, т.к. восстановить
// последовательность изменений — треб. 26e; источник истины всё равно finam_positions).
func (s *PositionStore) GetPositionEventsByPositionID(ctx context.Context, accountID, positionID string) ([]*PositionEvent, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	return s.queryEvents(ctx, `JOIN finam_positions p ON p.id::text = position_events.position_id WHERE p.account_id = $1 AND position_events.position_id = $2 ORDER BY event_time`, accountID, positionID)
}

func (s *PositionStore) queryEvents(ctx context.Context, where string, args ...interface{}) ([]*PositionEvent, error) {
	db := s.getDB(ctx)
	rows, err := db.QueryContext(ctx, `
		SELECT position_events.id, position_events.position_id, position_events.robot_id, position_events.run_id,
		       position_events.symbol, position_events.from_status, position_events.to_status,
		       position_events.event_time, position_events.request_id, position_events.order_id, position_events.order_identity_id
		FROM position_events `+where, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to query position events")
	}
	defer rows.Close()

	var out []*PositionEvent
	for rows.Next() {
		e, err := positionEventScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan position event")
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func nullableStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ptrStr(s string) *string { return &s }
