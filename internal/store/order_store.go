package store

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// OrderStore — репозиторий ордеров робота (R3.3)
type OrderStore struct {
	db *sql.DB
}

// NewOrderStore создаёт OrderStore
func NewOrderStore(db *sql.DB) *OrderStore {
	return &OrderStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста
func (s *OrderStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

const orderColumns = "o.id, o.account_id, o.identity_id, COALESCE(i.order_id,''), COALESCE(i.exec_id,''), o.source_order_id, o.source_exec_id, o.legacy_source, o.robot_id, o.run_id, COALESCE(o.position_id::text,''), o.side, o.symbol, o.status, o.quantity, o.filled_quantity, o.transact_at, o.created_at, i.observed_filled_quantity"

// orderDualKeyWhere — SQL-условие поиска заявки по одному из двух id события (OrderId/ExecId, t-42
// баг №2): `order_id = id OR exec_id = id` для каждого НЕПУСТОГО id события. Пустые id отфильтрованы
// guard'ом ($1/$2 <> ”), чтобы событие без ключей не матчило запись с пустым exec_id (AC-EDGE.1).
func orderDualKeyWhere() string {
	return "(($1 <> '' AND i.order_id = $1) OR ($2 <> '' AND i.exec_id = $2))"
}

// orderScan сканирует строку в FinamOrder
func orderScan(scanner interface{ Scan(...interface{}) error }) (*FinamOrder, error) {
	var o FinamOrder
	var observed decimal.NullDecimal
	err := scanner.Scan(
		&o.ID, &o.AccountID, &o.IdentityID, &o.OrderID, &o.ExecID, &o.SourceOrderID, &o.SourceExecID, &o.LegacySource, &o.RobotID, &o.RunID, &o.PositionID, &o.Side, &o.Symbol,
		&o.Status, &o.Quantity, &o.FilledQuantity, &o.TransactAt, &o.CreatedAt, &observed,
	)
	if err != nil {
		return nil, err
	}
	if observed.Valid {
		o.FilledQuantityPresent = true
		if observed.Decimal.GreaterThan(o.FilledQuantity) {
			o.FilledQuantity = observed.Decimal
		}
	}
	return &o, nil
}

func filledQuantityObservation(o *FinamOrder) *decimal.Decimal {
	if o == nil || (!o.FilledQuantityPresent && o.FilledQuantity.IsZero()) {
		return nil
	}
	return &o.FilledQuantity
}

// ValidatePositionScope проверяет сохранённых владельцев до dedup/RPC размещения.
func (s *OrderStore) ValidatePositionScope(ctx context.Context, accountID, positionID, robotID string) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	var persistedRobot, persistedAccount string
	err := s.getDB(ctx).QueryRowContext(ctx,
		`SELECT robot_id, account_id FROM finam_positions WHERE id = $1`, positionID,
	).Scan(&persistedRobot, &persistedAccount)
	if err == sql.ErrNoRows {
		return errors.Wrapf(types.ErrNotFound, "position %s", positionID)
	}
	if err != nil {
		return errors.Wrap(err, "failed to validate position scope")
	}
	if persistedAccount != accountID || persistedRobot != robotID {
		return &types.OwnerMismatchError{Entity: "position"}
	}
	return nil
}

func (s *OrderStore) CheckLegacyPosition(ctx context.Context, accountID, positionID string) error {
	return NewOrderIdentityStore(s.db).CheckLegacyPosition(ctx, accountID, positionID)
}

func (s *OrderStore) RecordEvidence(ctx context.Context, e OrderEvidence) (types.OrderRef, error) {
	return NewOrderIdentityStore(s.db).RecordEvidence(ctx, e)
}

func exactLegacyOrderReplay(ctx context.Context, identities *OrderIdentityStore, db dbQuerier, accountID string, o *FinamOrder) (*types.OrderRef, bool, error) {
	if err := identities.CheckLegacyIdentity(ctx, accountID, o.OrderID, o.ExecID); err != nil {
		return nil, false, err
	}
	refs, err := readIdentityCandidates(ctx, db, OrderEvidence{AccountID: accountID, OrderID: o.OrderID, ExecID: o.ExecID})
	if err != nil || len(refs) == 0 {
		return nil, false, err
	}
	var legacy, sameSource, sameContent bool
	var sourceID string
	err = db.QueryRowContext(ctx, `SELECT o.id::text, o.legacy_source,
		o.source_order_id IS NOT DISTINCT FROM NULLIF($3,'') AND
		o.source_exec_id IS NOT DISTINCT FROM NULLIF($4,''),
		o.robot_id IS NOT DISTINCT FROM $5::uuid AND o.run_id IS NOT DISTINCT FROM $6::uuid AND
		COALESCE(o.position_id,'')=$7 AND o.side=$8 AND o.symbol=$9 AND
		o.status IS NOT DISTINCT FROM NULLIF($10,'') AND o.quantity=$11::numeric AND
		o.transact_at IS NOT DISTINCT FROM $12
		FROM finam_order_identities i JOIN finam_orders o
		  ON o.account_id=i.account_id AND o.identity_id=i.id AND o.id=i.primary_order_row_id
		WHERE i.account_id=$1 AND i.id=$2`, accountID, refs[0].IdentityID, o.OrderID, o.ExecID,
		o.RobotID, o.RunID, o.PositionID, o.Side, o.Symbol, o.Status, o.Quantity, o.TransactAt).Scan(&sourceID, &legacy, &sameSource, &sameContent)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, errors.Wrap(err, "inspect exact legacy order replay")
	}
	if !legacy {
		return nil, false, nil
	}
	if !sameContent {
		return nil, false, &types.ContentConflictError{Entity: "legacy order"}
	}
	if sameSource {
		// Только точный исходный replay не требует сохранившихся родителей.
		o.ID = sourceID
		return &refs[0], true, nil
	}
	// Доказанная O/E могла дополнить identity, но исходная E/E строка неизменна.
	// Typed repeat проходит обычные parent/completeness guards; новые aliases не
	// разрешаются только потому, что один ключ встретился в legacy source.
	if o.RobotID == nil || *o.RobotID == "" || o.PositionID == "" {
		return nil, false, &types.ContentConflictError{Entity: "legacy order parents"}
	}
	ref := refs[0]
	if (o.OrderID != "" && o.OrderID != ref.OrderID) ||
		(o.ExecID != "" && o.ExecID != ref.ExecID) {
		return nil, false, &types.ContentConflictError{Entity: "legacy order aliases"}
	}
	return nil, false, nil
}

// CreateOrder идемпотентно сохраняет ордер по биржевому order_id (R3.3, AC-EDGE.5).
// Повторная доставка того же ордера не создаёт дубликат; returns ok=false если запись уже была.
func (s *OrderStore) CreateOrder(ctx context.Context, accountID string, o *FinamOrder) (ok bool, err error) {
	_, ok, err = s.CreateOrderRef(ctx, accountID, o)
	return ok, err
}

// CreateOrderRef атомарно materializes payload и возвращает canonical typed reference.
func (s *OrderStore) CreateOrderRef(ctx context.Context, accountID string, o *FinamOrder) (ref types.OrderRef, ok bool, err error) {
	if err := validateEntityAccount(accountID, o.AccountID); err != nil {
		return ref, false, err
	}
	if o.OrderID == "" && o.ExecID == "" {
		return ref, false, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "materialized order has no broker alias"}
	}
	filledObservation := filledQuantityObservation(o)
	if filledObservation != nil {
		if err := types.ValidateQuantityDomain(*filledObservation); err != nil {
			return ref, false, errors.Wrap(err, "invalid order filled quantity")
		}
	}
	o.AccountID = accountID
	identities := NewOrderIdentityStore(s.db)
	err = identities.inTx(ctx, func(tctx context.Context, db dbQuerier) error {
		if x := lockIdentityKeys(tctx, db, accountID, [2]string{"order", o.OrderID}, [2]string{"exec", o.ExecID}); x != nil {
			return x
		}
		legacyRef, replay, x := exactLegacyOrderReplay(tctx, identities, db, accountID, o)
		if x != nil {
			return x
		}
		if replay {
			if filledObservation != nil {
				if _, x = db.ExecContext(tctx, `UPDATE finam_order_identities SET
					observed_filled_quantity=GREATEST(COALESCE(observed_filled_quantity,0),$3::numeric)
					WHERE account_id=$1 AND id=$2`, accountID, legacyRef.IdentityID, *filledObservation); x != nil {
					return errors.Wrap(x, "update exact legacy replay fill evidence")
				}
			}
			if x = syncMaterializedOrderFill(tctx, db, accountID, legacyRef.IdentityID); x != nil {
				return x
			}
			ref = *legacyRef
			o.IdentityID = legacyRef.IdentityID
			ok = false
			return nil
		}
		ref, x = identities.recordEvidenceAfterKeys(tctx, db, OrderEvidence{AccountID: accountID, OrderID: o.OrderID, ExecID: o.ExecID, RobotID: o.RobotID, PositionID: o.PositionID, RunID: o.RunID, Symbol: o.Symbol, Side: o.Side, Filled: filledObservation})
		if x != nil {
			return x
		}
		var observed decimal.NullDecimal
		if x = db.QueryRowContext(tctx, `SELECT observed_filled_quantity FROM finam_order_identities WHERE account_id=$1 AND id=$2 FOR UPDATE`, accountID, ref.IdentityID).Scan(&observed); x != nil {
			return errors.Wrap(x, "read canonical filled quantity before materialization")
		}
		if observed.Valid {
			o.FilledQuantityPresent = true
			if observed.Decimal.GreaterThan(o.FilledQuantity) {
				o.FilledQuantity = observed.Decimal
			}
		}
		var primary sql.NullString
		if x = db.QueryRowContext(tctx, `SELECT primary_order_row_id::text FROM finam_order_identities WHERE account_id=$1 AND id=$2 FOR UPDATE`, accountID, ref.IdentityID).Scan(&primary); x != nil {
			return x
		}
		if primary.Valid {
			if x = syncMaterializedOrderFill(tctx, db, accountID, ref.IdentityID); x != nil {
				return x
			}
			o.ID = primary.String
			o.IdentityID = ref.IdentityID
			ok = false
			return nil
		}
		id := uuid.New()
		o.ID = id.String()
		o.IdentityID = ref.IdentityID
		_, x = db.ExecContext(tctx, `INSERT INTO finam_orders
			(id,account_id,identity_id,source_order_id,source_exec_id,legacy_source,robot_id,run_id,position_id,side,symbol,status,quantity,filled_quantity,transact_at)
			VALUES($1,$2,$3,$4,$5,false,$6,$7,$8,$9,$10,$11,$12,$13,$14)`, id, accountID, ref.IdentityID, nullableString(o.OrderID), nullableString(o.ExecID), o.RobotID, o.RunID, nullableString(o.PositionID), o.Side, o.Symbol, o.Status, o.Quantity, o.FilledQuantity, o.TransactAt)
		if x != nil {
			return errors.Wrap(x, "insert order payload")
		}
		res, x := db.ExecContext(tctx, `UPDATE finam_order_identities SET primary_order_row_id=$3 WHERE account_id=$1 AND id=$2 AND primary_order_row_id IS NULL`, accountID, ref.IdentityID, id)
		if x != nil {
			return errors.Wrap(x, "set primary order payload")
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "order identity was materialized concurrently"}
		}
		ok = true
		return nil
	})
	return ref, ok, err
}

// GetOrderByID возвращает сохранённый ордер по ОДНОМУ ИЗ двух биржевых id (OrderId или ExecId)
// события; nil если не найден (t-42, баг №2). Брокер в разных источниках отдаёт id заявки
// несимметрично (на Place часто только ExecId; в stream/GetOrders — связку OrderId|ExecId), поэтому
// матч идёт по обоим полям записи: `order_id = id OR exec_id = id` для каждого непустого id события
// (AC-HAPPY.1). Оба id события пустые → nil (матч невозможен, AC-EDGE.1). При нахождении по одному
// полю, а пустом exec_id записи — дописывает отсутствующий второй id из события (установка связки,
// AC-HAPPY.3); ключ строки order_id не трогается (UNIQUE/идемпотентность целы).
func (s *OrderStore) GetOrderByID(ctx context.Context, accountID, orderID, execID string) (*FinamOrder, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if orderID == "" && execID == "" {
		return nil, nil // нет ни одного ключа для матча (AC-EDGE.1)
	}
	ref, err := NewOrderIdentityStore(s.db).LookupOrderIdentity(ctx, accountID, orderID, execID)
	if err != nil {
		return nil, err
	}
	if ref == nil {
		return nil, nil
	}
	db := s.getDB(ctx)
	row := db.QueryRowContext(ctx, `SELECT `+orderColumns+` FROM finam_order_identities i JOIN finam_orders o ON o.account_id=i.account_id AND o.identity_id=i.id AND o.id=i.primary_order_row_id WHERE i.account_id=$1 AND i.id=$2`, accountID, ref.IdentityID)
	o, err := orderScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get order by %s/%s", orderID, execID)
	}
	return o, nil
}

// GetOrdersByPositionID возвращает локальные заявки позиции (finam_orders.position_id = id),
// упорядоченные по времени создания. Используется PositionManager при восстановлении draft в
// корнер-кейсе «заявка размещена и сохранена, но MarkOpen не успел обновить статус/open_order_id»
// (26a-viii): по локальной заявке позиция восстанавливается без обращения к брокеру.
func (s *OrderStore) GetOrdersByPositionID(ctx context.Context, accountID, positionID string) ([]*FinamOrder, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	known, err := NewOrderIdentityStore(s.db).ListKnownOrders(ctx, accountID, positionID)
	if err != nil {
		return nil, err
	}
	out := make([]*FinamOrder, 0, len(known))
	for _, k := range known {
		if k.Payload != nil {
			out = append(out, k.Payload)
		}
	}
	return out, nil
}

// UpdateOrderFilledQuantity монотонно обновляет исполненный объём (filled_quantity) заявки по
// ОДНОМУ ИЗ двух биржевых id события (t-32 write-through, t-42 баг №2): пишет ТОЛЬКО если новое
// значение больше текущего — идемпотентно и монотонно (повторная/более-старая строка fill не
// откатывает order-level cumulative fill назад). Матч по обоим ключам (order_id/exec_id),
// как в GetOrderByID, атрибуция fill не зависит от того, под каким id записана заявка (AC-HAPPY.4).
// filled_quantity — факт конкретной заявки; позиционные агрегаты считаются по Trade ledger.
// Несуществующие id — no-op (без ошибки, идемпотентно). Ошибка БД возвращается (AC-ERR.2, эскалация).
func (s *OrderStore) UpdateOrderFilledQuantity(ctx context.Context, accountID, orderID, execID string, filled decimal.Decimal) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	if err := types.ValidateQuantityDomain(filled); err != nil {
		return errors.Wrap(err, "invalid order filled quantity update")
	}
	identities := NewOrderIdentityStore(s.db)
	return identities.inTx(ctx, func(tctx context.Context, db dbQuerier) error {
		evidence := OrderEvidence{AccountID: accountID, OrderID: orderID, ExecID: execID, Filled: &filled}
		if err := validateEvidence(evidence); err != nil {
			return err
		}
		if err := lockIdentityKeys(tctx, db, accountID, [2]string{"order", orderID}, [2]string{"exec", execID}); err != nil {
			return err
		}
		if err := identities.CheckLegacyIdentity(tctx, accountID, orderID, execID); err != nil {
			return err
		}
		candidates, err := readIdentityCandidates(tctx, db, evidence)
		if err != nil {
			return err
		}
		if len(candidates) == 0 {
			return nil
		}
		ref, err := identities.recordEvidenceLockedDB(tctx, db, evidence)
		if err != nil {
			return err
		}
		_, err = db.ExecContext(tctx, `UPDATE finam_orders SET filled_quantity=$3 WHERE account_id=$1 AND identity_id=$2 AND filled_quantity<$3`, accountID, ref.IdentityID, filled)
		if err != nil {
			return errors.Wrapf(err, "failed to update filled_quantity on order %s/%s", orderID, execID)
		}
		return nil
	})
}

// SetPositionID связывает ордер с позицией по биржевому order_id (R3.3).
// Используется после создания позиции, чтобы открывающий/закрывающий ордер
// ссылался на неё, — ордер может быть создан раньше самой позиции.
func (s *OrderStore) SetPositionID(ctx context.Context, accountID, orderID, positionID string) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	identities := NewOrderIdentityStore(s.db)
	return identities.inTx(ctx, func(tctx context.Context, db dbQuerier) error {
		if err := lockIdentityKeys(tctx, db, accountID, [2]string{"order", orderID}); err != nil {
			return err
		}
		if err := identities.CheckLegacyIdentity(tctx, accountID, orderID, ""); err != nil {
			return err
		}
		refs, err := readIdentityCandidates(tctx, db, OrderEvidence{AccountID: accountID, OrderID: orderID})
		if err != nil {
			return err
		}
		if len(refs) != 1 {
			return errors.Wrapf(types.ErrNotFound, "order %s", orderID)
		}
		ref := refs[0]
		var robotID, runID, oldPosition sql.NullString
		if err := db.QueryRowContext(tctx, `SELECT robot_id::text,run_id::text,position_id FROM finam_order_identities WHERE account_id=$1 AND id=$2`, accountID, ref.IdentityID).Scan(&robotID, &runID, &oldPosition); err != nil {
			return errors.Wrap(err, "inspect order identity before position link")
		}
		parents := writeParents{PositionIDs: []string{positionID}}
		if robotID.Valid {
			parents.RobotID = &robotID.String
		}
		if runID.Valid {
			parents.RunIDs = append(parents.RunIDs, runID.String)
		}
		if oldPosition.Valid {
			parents.PositionIDs = append(parents.PositionIDs, oldPosition.String)
		}
		if err := lockWriteParents(tctx, db, accountID, parents); err != nil {
			return err
		}
		var lockedRobot, lockedRun, lockedPosition sql.NullString
		if err := db.QueryRowContext(tctx, `SELECT robot_id::text,run_id::text,position_id FROM finam_order_identities WHERE account_id=$1 AND id=$2 FOR UPDATE`, accountID, ref.IdentityID).Scan(&lockedRobot, &lockedRun, &lockedPosition); err != nil {
			return errors.Wrap(err, "lock order identity for position link")
		}
		if lockedRobot != robotID || lockedRun != runID || lockedPosition != oldPosition {
			return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "order identity parents changed during position link"}
		}
		if lockedPosition.Valid && lockedPosition.String != "" && lockedPosition.String != positionID {
			return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "order identity already belongs to another position"}
		}
		var payloadPosition, payloadRobot, payloadRun sql.NullString
		if err := db.QueryRowContext(tctx, `SELECT robot_id::text,run_id::text,position_id FROM finam_orders WHERE account_id=$1 AND identity_id=$2 AND id=(SELECT primary_order_row_id FROM finam_order_identities WHERE account_id=$1 AND id=$2) FOR UPDATE`, accountID, ref.IdentityID).Scan(&payloadRobot, &payloadRun, &payloadPosition); err != nil {
			return errors.Wrap(err, "lock order payload for position link")
		}
		if payloadRobot != lockedRobot || payloadRun != lockedRun {
			return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "order payload parent differs from canonical identity"}
		}
		if payloadPosition.Valid && payloadPosition.String != "" && payloadPosition.String != positionID {
			return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "order payload already belongs to another position"}
		}
		identityResult, err := db.ExecContext(tctx, `UPDATE finam_order_identities SET position_id=$3 WHERE account_id=$1 AND id=$2 AND (position_id IS NULL OR position_id='' OR position_id=$3)`, accountID, ref.IdentityID, positionID)
		if err != nil {
			return errors.Wrap(err, "set order identity position")
		}
		if err := requireAffectedScope(identityResult, "order identity"); err != nil {
			return err
		}
		payloadResult, err := db.ExecContext(tctx, `UPDATE finam_orders SET position_id=$3 WHERE account_id=$1 AND identity_id=$2 AND (position_id IS NULL OR position_id='' OR position_id=$3)`, accountID, ref.IdentityID, positionID)
		if err != nil {
			return errors.Wrap(err, "set order payload position")
		}
		return requireAffectedScope(payloadResult, "order")
	})
}

func (s *OrderStore) LookupKnownOrder(ctx context.Context, account, orderID, execID string) (*KnownOrder, error) {
	return NewOrderIdentityStore(s.db).LookupKnownOrder(ctx, account, orderID, execID)
}

func (s *OrderStore) ListKnownOrders(ctx context.Context, account, positionID string) ([]KnownOrder, error) {
	return NewOrderIdentityStore(s.db).ListKnownOrders(ctx, account, positionID)
}
