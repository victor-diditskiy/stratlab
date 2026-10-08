package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// KnownOrder отделяет canonical identity от необязательного materialized payload.
type KnownOrder struct {
	Ref                    types.OrderRef
	ObservedFilledQuantity types.OptionalDecimal
	Payload                *FinamOrder
	// Attribution принадлежит identity и доступна до materialization payload.
	RobotID    *string
	RunID      *string
	PositionID *string
	Symbol     *string
	Side       *string
}

// OrderEvidence содержит только доказанные broker aliases и известную parent attribution.
type OrderEvidence struct {
	AccountID  string
	OrderID    string
	ExecID     string
	RobotID    *string
	PositionID string
	RunID      *string
	Symbol     string
	Side       string
	Filled     *decimal.Decimal
}

type OrderIdentityStore struct{ db *sql.DB }

func NewOrderIdentityStore(db *sql.DB) *OrderIdentityStore { return &OrderIdentityStore{db: db} }

func (s *OrderIdentityStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

func (s *OrderIdentityStore) inTx(ctx context.Context, fn func(context.Context, dbQuerier) error) error {
	if tx, ok := GetTx(ctx); ok {
		return fn(ctx, tx)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errors.Wrap(err, "begin order identity transaction")
	}
	tctx := WithTx(ctx, tx)
	if err = fn(tctx, tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return errors.Wrap(tx.Commit(), "commit order identity transaction")
}

// advisoryKey реализует нормативное SHA-256(JSON(["t63",account,kind,value])) кодирование.
func advisoryKey(account, kind, value string) int64 {
	b, _ := json.Marshal([]string{"t63", account, kind, value})
	sum := sha256.Sum256(b)
	return int64(binary.BigEndian.Uint64(sum[:8]))
}

func lockIdentityKeys(ctx context.Context, db dbQuerier, account string, keys ...[2]string) error {
	ids := make([]int64, 0, len(keys))
	seen := make(map[int64]struct{}, len(keys))
	for _, key := range keys {
		if key[1] == "" {
			continue
		}
		id := advisoryKey(account, key[0], key[1])
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if _, err := db.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, id); err != nil {
			return errors.Wrap(err, "lock typed order identity key")
		}
	}
	return nil
}

func validateEvidence(e OrderEvidence) error {
	if err := types.ValidateAccountID(e.AccountID); err != nil {
		return err
	}
	if e.OrderID == "" && e.ExecID == "" {
		return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "order_id and exec_id are both empty"}
	}
	if e.Filled != nil {
		if err := types.ValidateQuantityDomain(*e.Filled); err != nil {
			return errors.Wrap(err, "invalid filled quantity evidence")
		}
	}
	return nil
}

func syncMaterializedOrderFill(ctx context.Context, db dbQuerier, accountID string, identityID uuid.UUID) error {
	_, err := db.ExecContext(ctx, `UPDATE finam_orders o SET filled_quantity=GREATEST(o.filled_quantity,i.observed_filled_quantity)
		FROM finam_order_identities i
		WHERE o.account_id=i.account_id AND o.identity_id=i.id AND o.id=i.primary_order_row_id
		  AND i.account_id=$1 AND i.id=$2 AND i.observed_filled_quantity IS NOT NULL
		  AND o.filled_quantity<i.observed_filled_quantity`, accountID, identityID)
	if err != nil {
		return errors.Wrap(err, "sync materialized order fill from identity evidence")
	}
	return nil
}

// CheckLegacyIdentity блокирует raw legacy совпадение до not-found или alias materialization.
func (s *OrderIdentityStore) CheckLegacyIdentity(ctx context.Context, account, orderID, execID string) error {
	if err := types.ValidateAccountID(account); err != nil {
		return err
	}
	if orderID == "" && execID == "" {
		return nil
	}
	var sourceID string
	err := s.getDB(ctx).QueryRowContext(ctx, `
		SELECT o.id::text
		FROM finam_orders o
		WHERE o.account_id=$1 AND o.legacy_identity_unresolved
		  AND (($2<>'' AND o.source_order_id=$2) OR ($3<>'' AND o.source_order_id=$3))
		LIMIT 1`, account, orderID, execID).Scan(&sourceID)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return errors.Wrap(err, "check unresolved legacy identity")
	}
	return &types.LegacyIdentityError{Reason: "source order " + sourceID}
}

func (s *OrderIdentityStore) CheckLegacyPosition(ctx context.Context, account, positionID string) error {
	if err := types.ValidateAccountID(account); err != nil {
		return err
	}
	if positionID == "" {
		return nil
	}
	// Source position_id исторически TEXT; persisted position PK — UUID.
	// Невалидный historical UUID не мешает source guard и не требует cast всей таблицы.
	var persistedID any
	if id, err := uuid.Parse(positionID); err == nil {
		persistedID = id
	}
	var sourceID string
	err := s.getDB(ctx).QueryRowContext(ctx, `
        SELECT source_id FROM (
          SELECT o.id::text AS source_id FROM finam_orders o
          WHERE o.account_id=$1 AND o.position_id=$2
            AND o.legacy_identity_unresolved
          UNION ALL
          SELECT i.id::text FROM finam_positions p
          JOIN finam_order_identities i ON i.account_id=p.account_id
            AND (i.id=p.open_order_identity_id OR i.id=p.close_order_identity_id)
          WHERE p.account_id=$1 AND p.id=$3 AND i.unresolved_legacy
        ) unresolved LIMIT 1`,
		account, positionID, persistedID).Scan(&sourceID)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return errors.Wrap(err, "check unresolved legacy position")
	}
	return &types.LegacyIdentityError{Reason: "position " + positionID + " source " + sourceID}
}

func scanOrderRef(scanner interface{ Scan(...interface{}) error }) (types.OrderRef, error) {
	var ref types.OrderRef
	var oid, eid sql.NullString
	err := scanner.Scan(&ref.AccountID, &ref.IdentityID, &oid, &eid)
	if err != nil {
		return types.OrderRef{}, err
	}
	ref.OrderID, ref.ExecID = oid.String, eid.String
	return ref, nil
}

// LookupOrderIdentity выполняет чистый typed lookup без дополнения aliases.
func (s *OrderIdentityStore) LookupOrderIdentity(ctx context.Context, account, orderID, execID string) (*types.OrderRef, error) {
	if err := types.ValidateAccountID(account); err != nil {
		return nil, err
	}
	if orderID == "" && execID == "" {
		return nil, nil
	}
	if err := s.CheckLegacyIdentity(ctx, account, orderID, execID); err != nil {
		return nil, err
	}
	rows, err := s.getDB(ctx).QueryContext(ctx, `
		SELECT account_id,id,order_id,exec_id FROM finam_order_identities
		WHERE account_id=$1 AND (($2<>'' AND order_id=$2) OR ($3<>'' AND exec_id=$3))`, account, orderID, execID)
	if err != nil {
		return nil, errors.Wrap(err, "lookup order identity")
	}
	defer rows.Close()
	var refs []types.OrderRef
	for rows.Next() {
		ref, e := scanOrderRef(rows)
		if e != nil {
			return nil, e
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return nil, nil
	}
	if len(refs) != 1 {
		return nil, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "typed aliases resolve to different identities"}
	}
	return &refs[0], nil
}

func nullableString(v string) interface{} {
	if v == "" {
		return nil
	}
	return v
}

func identityParents(e OrderEvidence) writeParents {
	parents := writeParents{RobotID: e.RobotID}
	if e.RunID != nil {
		parents.RunIDs = append(parents.RunIDs, *e.RunID)
	}
	if e.PositionID != "" {
		parents.PositionIDs = append(parents.PositionIDs, e.PositionID)
	}
	return parents
}

func provedPairConflict(e OrderEvidence, ref types.OrderRef, field, expected, actual string) error {
	diagnostics := &types.IdentityConflictDiagnostics{
		AccountID: e.AccountID, PositionID: e.PositionID, RobotID: stringValue(e.RobotID), RunID: stringValue(e.RunID),
		Symbol: e.Symbol, Side: e.Side, IdentityID: ref.IdentityID.String(),
		IncomingOrderID: e.OrderID, IncomingExecID: e.ExecID,
		CanonicalOrderID: ref.OrderID, CanonicalExecID: ref.ExecID,
		MismatchField: field, ExpectedValue: expected, ActualValue: actual,
	}
	return &types.IdentityError{Kind: types.ErrIdentityConflict, Diagnostics: diagnostics, Reason: fmt.Sprintf(
		"typed alias conflicts with proved pair: account_id=%q position_id=%q robot_id=%q run_id=%q symbol=%q side=%q identity_id=%q incoming_order_id=%q incoming_exec_id=%q canonical_order_id=%q canonical_exec_id=%q mismatch_field=%q expected=%q actual=%q",
		diagnostics.AccountID, diagnostics.PositionID, diagnostics.RobotID, diagnostics.RunID, diagnostics.Symbol, diagnostics.Side,
		diagnostics.IdentityID, diagnostics.IncomingOrderID, diagnostics.IncomingExecID,
		diagnostics.CanonicalOrderID, diagnostics.CanonicalExecID, diagnostics.MismatchField,
		diagnostics.ExpectedValue, diagnostics.ActualValue)}
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func readIdentityCandidates(ctx context.Context, db dbQuerier, e OrderEvidence) ([]types.OrderRef, error) {
	rows, err := db.QueryContext(ctx, `SELECT account_id,id,order_id,exec_id FROM finam_order_identities
		WHERE account_id=$1 AND (($2<>'' AND order_id=$2) OR ($3<>'' AND exec_id=$3))`, e.AccountID, e.OrderID, e.ExecID)
	if err != nil {
		return nil, errors.Wrap(err, "read order identity candidates")
	}
	defer rows.Close()
	var refs []types.OrderRef
	for rows.Next() {
		ref, scanErr := scanOrderRef(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(refs) > 1 {
		return nil, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "O/E belong to different identities"}
	}
	return refs, nil
}

func (s *OrderIdentityStore) recordEvidenceDB(ctx context.Context, db dbQuerier, e OrderEvidence) (types.OrderRef, error) {
	if err := lockIdentityKeys(ctx, db, e.AccountID, [2]string{"order", e.OrderID}, [2]string{"exec", e.ExecID}); err != nil {
		return types.OrderRef{}, err
	}
	return s.recordEvidenceAfterKeys(ctx, db, e)
}

func (s *OrderIdentityStore) recordEvidenceAfterKeys(ctx context.Context, db dbQuerier, e OrderEvidence) (types.OrderRef, error) {
	if err := s.CheckLegacyIdentity(ctx, e.AccountID, e.OrderID, e.ExecID); err != nil {
		return types.OrderRef{}, err
	}
	if err := s.CheckLegacyPosition(ctx, e.AccountID, e.PositionID); err != nil {
		return types.OrderRef{}, err
	}
	if _, err := readIdentityCandidates(ctx, db, e); err != nil {
		return types.OrderRef{}, err
	}
	if err := lockWriteParents(ctx, db, e.AccountID, identityParents(e)); err != nil {
		return types.OrderRef{}, err
	}
	return s.recordEvidenceLockedDB(ctx, db, e)
}

func (s *OrderIdentityStore) recordEvidenceLockedDB(ctx context.Context, db dbQuerier, e OrderEvidence) (types.OrderRef, error) {
	// Guard повторяется после locks, чтобы отказ нельзя было обойти race-веткой.
	if err := s.CheckLegacyIdentity(ctx, e.AccountID, e.OrderID, e.ExecID); err != nil {
		return types.OrderRef{}, err
	}
	if err := s.CheckLegacyPosition(ctx, e.AccountID, e.PositionID); err != nil {
		return types.OrderRef{}, err
	}
	rows, err := db.QueryContext(ctx, `SELECT account_id,id,order_id,exec_id FROM finam_order_identities
		WHERE account_id=$1 AND (($2<>'' AND order_id=$2) OR ($3<>'' AND exec_id=$3)) FOR UPDATE`, e.AccountID, e.OrderID, e.ExecID)
	if err != nil {
		return types.OrderRef{}, errors.Wrap(err, "reread typed identity candidates")
	}
	var refs []types.OrderRef
	for rows.Next() {
		ref, x := scanOrderRef(rows)
		if x != nil {
			rows.Close()
			return types.OrderRef{}, x
		}
		refs = append(refs, ref)
	}
	if x := rows.Close(); x != nil {
		return types.OrderRef{}, x
	}
	if len(refs) > 1 {
		return types.OrderRef{}, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "O/E belong to different identities"}
	}
	if len(refs) == 0 {
		id := uuid.New()
		_, err = db.ExecContext(ctx, `INSERT INTO finam_order_identities
			(id,account_id,order_id,exec_id,robot_id,position_id,run_id,symbol,side,observed_filled_quantity)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, id, e.AccountID, nullableString(e.OrderID), nullableString(e.ExecID),
			e.RobotID, nullableString(e.PositionID), e.RunID, nullableString(e.Symbol), nullableString(e.Side), e.Filled)
		if err != nil {
			return types.OrderRef{}, errors.Wrap(err, "insert order identity evidence")
		}
		return types.NewOrderRef(e.AccountID, id, e.OrderID, e.ExecID)
	}
	ref := refs[0]
	// Fill-only evidence может не содержать position_id; сохранённый owner тоже проходит guard.
	var positionID sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT position_id FROM finam_order_identities WHERE account_id=$1 AND id=$2`, e.AccountID, ref.IdentityID).Scan(&positionID); err != nil {
		return types.OrderRef{}, errors.Wrap(err, "read identity position for completeness")
	}
	if err := s.CheckLegacyPosition(ctx, e.AccountID, positionID.String); err != nil {
		return types.OrderRef{}, err
	}
	if e.OrderID != "" && ref.OrderID != "" && e.OrderID != ref.OrderID {
		return types.OrderRef{}, provedPairConflict(e, ref, "order_id", ref.OrderID, e.OrderID)
	}
	if e.ExecID != "" && ref.ExecID != "" && e.ExecID != ref.ExecID {
		return types.OrderRef{}, provedPairConflict(e, ref, "exec_id", ref.ExecID, e.ExecID)
	}
	row := db.QueryRowContext(ctx, `UPDATE finam_order_identities SET
		order_id=COALESCE(order_id,$3), exec_id=COALESCE(exec_id,$4),
		observed_filled_quantity=CASE WHEN $5::numeric IS NULL THEN observed_filled_quantity
			ELSE GREATEST(COALESCE(observed_filled_quantity,0),$5::numeric) END,
		robot_id=COALESCE(robot_id,$6),position_id=COALESCE(position_id,$7),run_id=COALESCE(run_id,$8),
		symbol=COALESCE(symbol,$9),side=COALESCE(side,$10)
		WHERE account_id=$1 AND id=$2
		  AND (robot_id IS NULL OR $6::uuid IS NULL OR robot_id=$6)
		  AND (position_id IS NULL OR $7::text IS NULL OR position_id=$7)
		  AND (run_id IS NULL OR $8::uuid IS NULL OR run_id=$8)
		  AND (symbol IS NULL OR $9::text IS NULL OR symbol=$9)
		  AND (side IS NULL OR $10::text IS NULL OR side=$10)
		RETURNING account_id,id,order_id,exec_id`, e.AccountID, ref.IdentityID,
		nullableString(e.OrderID), nullableString(e.ExecID), e.Filled, e.RobotID, nullableString(e.PositionID), e.RunID, nullableString(e.Symbol), nullableString(e.Side))
	updated, err := scanOrderRef(row)
	if err == sql.ErrNoRows {
		return types.OrderRef{}, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "proved identity parent or content conflict"}
	}
	if err == nil {
		err = syncMaterializedOrderFill(ctx, db, e.AccountID, updated.IdentityID)
	}
	return updated, err
}

func (s *OrderIdentityStore) RecordEvidence(ctx context.Context, e OrderEvidence) (ref types.OrderRef, err error) {
	if err = validateEvidence(e); err != nil {
		return ref, err
	}
	err = s.inTx(ctx, func(tctx context.Context, db dbQuerier) error {
		ref, err = s.recordEvidenceDB(tctx, db, e)
		return err
	})
	return ref, err
}

func (s *OrderIdentityStore) ListKnownOrders(ctx context.Context, account, positionID string) ([]KnownOrder, error) {
	if err := s.CheckLegacyPosition(ctx, account, positionID); err != nil {
		return nil, err
	}
	rows, err := s.getDB(ctx).QueryContext(ctx, `
		SELECT i.account_id,i.id,i.order_id,i.exec_id,i.observed_filled_quantity,
		       i.robot_id::text,i.run_id::text,i.position_id,i.symbol,i.side,
		       o.id::text,o.source_order_id,o.source_exec_id,o.robot_id::text,o.run_id::text,o.position_id::text,
		       o.side,o.symbol,o.status,o.quantity,o.filled_quantity,o.transact_at,o.created_at,o.legacy_source
		FROM finam_order_identities i LEFT JOIN finam_orders o
		  ON o.account_id=i.account_id AND o.identity_id=i.id AND o.id=i.primary_order_row_id
		WHERE i.account_id=$1 AND i.position_id=$2 AND NOT i.unresolved_legacy
		ORDER BY i.id`, account, positionID)
	if err != nil {
		return nil, errors.Wrap(err, "list known orders")
	}
	defer rows.Close()
	var out []KnownOrder
	for rows.Next() {
		var k KnownOrder
		var oid, eid sql.NullString
		var payloadID sql.NullString
		var sourceO, sourceE, robot, run, pos, side, symbol, status sql.NullString
		var qty, filled decimal.NullDecimal
		var transact sql.NullTime
		var created sql.NullTime
		var legacy sql.NullBool
		var observed decimal.NullDecimal
		if err := rows.Scan(&k.Ref.AccountID, &k.Ref.IdentityID, &oid, &eid, &observed,
			&k.RobotID, &k.RunID, &k.PositionID, &k.Symbol, &k.Side,
			&payloadID, &sourceO, &sourceE, &robot, &run, &pos, &side, &symbol, &status, &qty, &filled, &transact, &created, &legacy); err != nil {
			return nil, err
		}
		k.Ref.OrderID, k.Ref.ExecID = oid.String, eid.String
		if observed.Valid {
			k.ObservedFilledQuantity = types.OptionalDecimal{Value: observed.Decimal, Present: true}
		}
		if payloadID.Valid {
			o := &FinamOrder{ID: payloadID.String, AccountID: account, IdentityID: k.Ref.IdentityID, OrderID: k.Ref.OrderID, ExecID: k.Ref.ExecID,
				PositionID: pos.String, Side: side.String, Symbol: symbol.String, Quantity: qty.Decimal, FilledQuantity: filled.Decimal, CreatedAt: created.Time, LegacySource: legacy.Bool}
			if sourceO.Valid {
				v := sourceO.String
				o.SourceOrderID = &v
			}
			if sourceE.Valid {
				v := sourceE.String
				o.SourceExecID = &v
			}
			if robot.Valid {
				v := robot.String
				o.RobotID = &v
			}
			if run.Valid {
				v := run.String
				o.RunID = &v
			}
			if status.Valid {
				v := status.String
				o.Status = &v
			}
			if transact.Valid {
				v := transact.Time
				o.TransactAt = &v
			}
			k.Payload = o
			if k.ObservedFilledQuantity.Present {
				o.FilledQuantityPresent = true
				if k.ObservedFilledQuantity.Value.GreaterThan(o.FilledQuantity) {
					o.FilledQuantity = k.ObservedFilledQuantity.Value
				}
			}
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// LookupKnownOrder возвращает доказанную attribution даже до materialization payload.
// LookupOrderIdentity проверяет оба typed alias и legacy guard до чтения metadata.
func (s *OrderIdentityStore) LookupKnownOrder(ctx context.Context, account, orderID, execID string) (*KnownOrder, error) {
	ref, err := s.LookupOrderIdentity(ctx, account, orderID, execID)
	if err != nil || ref == nil {
		return nil, err
	}
	k := &KnownOrder{Ref: *ref}
	var observed decimal.NullDecimal
	err = s.getDB(ctx).QueryRowContext(ctx, `SELECT robot_id::text,run_id::text,position_id,symbol,side,
 observed_filled_quantity FROM finam_order_identities WHERE account_id=$1 AND id=$2`, account, ref.IdentityID).
		Scan(&k.RobotID, &k.RunID, &k.PositionID, &k.Symbol, &k.Side, &observed)
	if err != nil {
		return nil, errors.Wrap(err, "read known identity attribution")
	}
	if observed.Valid {
		k.ObservedFilledQuantity = types.OptionalDecimal{Value: observed.Decimal, Present: true}
	}
	return k, nil
}
