package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// FinamTrade — запись трейд-ленты (spec/t-34, task-1.2; append-only таблица finam_trades).
// Единый автор исполнений для метрик агрегирующего уровня (треб. 20): трейд пишется ОДИН раз
// (идемпотентно по trade_id), все агрегаты (VWAP/profit/slippage) строятся по этой ленте.
// Цена — float (R4.1), размер — decimal NUMERIC (§10: магнитуда, направление — Side).
// position_id NOT NULL (без FK — позиция может быть удалена; лента остаётся источником истины).
type FinamTrade struct {
	AccountID       string     // неизменный scope счёта
	TradeID         string     // биржевой id сделки (ключ идемпотентности, UNIQUE)
	OrderID         string     // биржевой id заявки (атрибуция order_id → позиция)
	OrderIdentityID *uuid.UUID // canonical typed identity; nil для допустимой неклассифицированной истории
	LegacySource    bool
	PositionID      string          // id позиции (обязателен)
	Comment         string          // метка robotID:positionID:side (фолбэк атрибуции)
	RobotID         *string         // атрибуция робота (nullable)
	RunID           *string         // запуск робота (nullable)
	Symbol          string          // тикер@борд
	Side            string          // сторона сделки (только хранение; классификация — по order_id)
	Price           float64         // цена исполнения (R4.1: float)
	Size            decimal.Decimal // объём сделки (§10: decimal, магнитуда)
	TransactAt      time.Time       // момент сделки
	CreatedAt       time.Time       // момент вставки
}

// TradeStore — репозиторий трейд-ленты (finam_trades).
type TradeStore struct {
	db *sql.DB
}

// NewTradeStore создаёт TradeStore.
func NewTradeStore(db *sql.DB) *TradeStore {
	return &TradeStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста.
func (s *TradeStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

const tradeColumns = "account_id, trade_id, COALESCE(order_id,''), order_identity_id, legacy_source, position_id, COALESCE(comment,''), robot_id, run_id, symbol, COALESCE(side,''), price, size, transact_at, created_at"

// tradeScan сканирует строку в FinamTrade (NUMERIC size → decimal.Decimal через sql.Scanner).
func tradeScan(scanner interface{ Scan(...interface{}) error }) (*FinamTrade, error) {
	var t FinamTrade
	err := scanner.Scan(
		&t.AccountID, &t.TradeID, &t.OrderID, &t.OrderIdentityID, &t.LegacySource, &t.PositionID, &t.Comment, &t.RobotID, &t.RunID, &t.Symbol, &t.Side,
		&t.Price, &t.Size, &t.TransactAt, &t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

type TradeInsertOutcome uint8

const (
	TradeInserted TradeInsertOutcome = iota + 1
	TradeCompatibleReplay
	TradeLegacyReplay
)

func (s *TradeStore) Insert(ctx context.Context, accountID string, t *FinamTrade) (bool, error) {
	outcome, err := s.InsertOutcome(ctx, accountID, t)
	return outcome == TradeInserted, err
}

func readTradeReplay(ctx context.Context, db dbQuerier, accountID string, t *FinamTrade, forUpdate bool) (legacy bool, identityID sql.NullString, compatible bool, found bool, err error) {
	lock := ""
	if forUpdate {
		lock = " FOR UPDATE"
	}
	query := `SELECT legacy_source,order_identity_id::text,
		(position_id::text=$3 AND robot_id IS NOT DISTINCT FROM $4::uuid AND run_id IS NOT DISTINCT FROM $5::uuid
		 AND (NOT legacy_source OR order_id IS NOT DISTINCT FROM NULLIF($6,'')) AND symbol=$7 AND side IS NOT DISTINCT FROM NULLIF($8,'')
		 AND price=$9 AND size=$10::numeric AND comment IS NOT DISTINCT FROM NULLIF($11,'') AND transact_at=$12)
		FROM finam_trades WHERE account_id=$1 AND trade_id=$2` + lock
	err = db.QueryRowContext(ctx, query, accountID, t.TradeID, t.PositionID, t.RobotID, t.RunID,
		t.OrderID, t.Symbol, t.Side, t.Price, t.Size, t.Comment, t.TransactAt).Scan(&legacy, &identityID, &compatible)
	if err == sql.ErrNoRows {
		return false, sql.NullString{}, false, false, nil
	}
	if err != nil {
		return false, sql.NullString{}, false, false, errors.Wrap(err, "inspect trade replay")
	}
	return legacy, identityID, compatible, true, nil
}

func optionalStrings(value *string) []string {
	if value == nil || *value == "" {
		return nil
	}
	return []string{*value}
}

func sameOrderIdentityReplay(ctx context.Context, store *OrderIdentityStore, db dbQuerier, accountID string, t *FinamTrade, stored sql.NullString) (bool, error) {
	// Обычный replay не обходит unresolved историю позиции через готовый UUID.
	if err := store.CheckLegacyPosition(ctx, accountID, t.PositionID); err != nil {
		return false, err
	}
	if t.OrderID == "" {
		if t.OrderIdentityID == nil {
			return !stored.Valid, nil
		}
		if !stored.Valid || stored.String != t.OrderIdentityID.String() {
			return false, nil
		}
		var scoped bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM finam_order_identities WHERE account_id=$1 AND id=$2)`,
			accountID, t.OrderIdentityID).Scan(&scoped)
		return scoped, errors.Wrap(err, "inspect canonical trade replay")
	}
	if err := store.CheckLegacyIdentity(ctx, accountID, t.OrderID, ""); err != nil {
		return false, err
	}
	refs, err := readIdentityCandidates(ctx, db, OrderEvidence{AccountID: accountID, OrderID: t.OrderID})
	if err != nil {
		return false, err
	}
	if len(refs) != 1 || !stored.Valid || refs[0].IdentityID.String() != stored.String {
		return false, nil
	}
	if t.OrderIdentityID != nil && *t.OrderIdentityID != refs[0].IdentityID {
		return false, nil
	}
	return true, nil
}

// tradeReplayOutcome одинаково арбитрирует раннее и повторное чтение.
// Для legacy readTradeReplay требует исходный raw alias, для обычного факта — canonical identity.
func tradeReplayOutcome(ctx context.Context, identities *OrderIdentityStore, db dbQuerier, accountID string, t *FinamTrade, legacy bool, stored sql.NullString, compatible bool) (TradeInsertOutcome, error) {
	if !compatible {
		mismatches, err := readTradeContentMismatches(ctx, db, accountID, t, legacy)
		if err != nil {
			return 0, errors.Wrap(err, "read stored trade content for conflict diagnostics")
		}
		return 0, &types.ContentConflictError{Entity: "trade", Mismatches: mismatches}
	}
	if legacy {
		return TradeLegacyReplay, nil
	}
	same, err := sameOrderIdentityReplay(ctx, identities, db, accountID, t, stored)
	if err != nil {
		return 0, err
	}
	if !same {
		return 0, &types.ContentConflictError{Entity: "trade identity"}
	}
	return TradeCompatibleReplay, nil
}

func readTradeContentMismatches(ctx context.Context, db dbQuerier, accountID string, incoming *FinamTrade, legacy bool) ([]types.ContentConflictDetail, error) {
	var positionID, symbol string
	var robotID, runID, orderID, side, comment sql.NullString
	var price float64
	var size string
	var transactAt time.Time
	err := db.QueryRowContext(ctx, `SELECT position_id::text, robot_id::text, run_id::text, order_id,
		symbol, side, price, size::text, comment, transact_at
		FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, accountID, incoming.TradeID).Scan(
		&positionID, &robotID, &runID, &orderID, &symbol, &side, &price, &size, &comment, &transactAt)
	if err != nil {
		return nil, errors.Wrap(err, "read stored trade")
	}

	var mismatches []types.ContentConflictDetail
	add := func(field, storedValue, incomingValue string) {
		if storedValue != incomingValue {
			mismatches = append(mismatches, types.ContentConflictDetail{Field: field, StoredValue: storedValue, IncomingValue: incomingValue})
		}
	}
	add("position_id", positionID, incoming.PositionID)
	addNullable := func(field string, stored sql.NullString, value *string) {
		incomingValue := nullableConflictValue(value)
		storedValue := "<null>"
		if stored.Valid {
			storedValue = stored.String
		}
		add(field, storedValue, incomingValue)
	}
	addNullable("robot_id", robotID, incoming.RobotID)
	addNullable("run_id", runID, incoming.RunID)
	if legacy {
		addNullable("order_id", orderID, &incoming.OrderID)
	}
	add("symbol", symbol, incoming.Symbol)
	addNullable("side", side, &incoming.Side)
	add("price", fmt.Sprintf("%.17g", price), fmt.Sprintf("%.17g", incoming.Price))
	storedSize, err := decimal.NewFromString(size)
	if err != nil {
		return nil, errors.Wrap(err, "parse stored trade size for conflict diagnostics")
	}
	add("size", storedSize.String(), incoming.Size.String())
	addNullable("comment", comment, &incoming.Comment)
	storedTransactAt := transactAt.UTC().Round(time.Microsecond)
	incomingTransactAt := incoming.TransactAt.UTC().Round(time.Microsecond)
	add("transact_at", storedTransactAt.Format(time.RFC3339Nano), incomingTransactAt.Format(time.RFC3339Nano))
	return mismatches, nil
}

func nullableConflictValue(value *string) string {
	if value == nil || *value == "" {
		return "<null>"
	}
	return *value
}

// InsertOutcome арбитрирует trade_id и сравнивает canonical content до возврата replay.
func (s *TradeStore) InsertOutcome(ctx context.Context, accountID string, t *FinamTrade) (outcome TradeInsertOutcome, err error) {
	if err := validateEntityAccount(accountID, t.AccountID); err != nil {
		return 0, err
	}
	if t.TradeID == "" {
		return 0, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "trade_id must not be empty"}
	}
	t.AccountID = accountID
	if _, ok := GetTx(ctx); !ok {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return 0, errors.Wrap(err, "begin trade transaction")
		}
		outcome, err = s.InsertOutcome(WithTx(ctx, tx), accountID, t)
		if err != nil {
			_ = tx.Rollback()
			return 0, err
		}
		if err = tx.Commit(); err != nil {
			return 0, errors.Wrap(err, "commit trade transaction")
		}
		return outcome, nil
	}
	db := s.getDB(ctx)
	if err := lockIdentityKeys(ctx, db, accountID, [2]string{"trade", t.TradeID}, [2]string{"order", t.OrderID}); err != nil {
		return 0, err
	}
	legacy, storedIdentity, compatible, found, err := readTradeReplay(ctx, db, accountID, t, false)
	if err != nil {
		return 0, err
	}
	if found {
		return tradeReplayOutcome(ctx, NewOrderIdentityStore(s.db), db, accountID, t, legacy, storedIdentity, compatible)
	}
	// Новый факт требует полной истории позиции; exact replay выше не создаёт effects.
	if err := NewOrderIdentityStore(s.db).CheckLegacyPosition(ctx, accountID, t.PositionID); err != nil {
		return 0, err
	}
	if t.OrderIdentityID != nil {
		if err := validateTradeCanonicalRef(ctx, db, accountID, t); err != nil {
			return 0, err
		}
	}
	if t.OrderID != "" {
		ref, evidenceErr := NewOrderIdentityStore(s.db).recordEvidenceAfterKeys(ctx, db, OrderEvidence{
			AccountID: accountID, OrderID: t.OrderID, RobotID: t.RobotID, PositionID: t.PositionID,
			RunID: t.RunID, Symbol: t.Symbol, Side: t.Side,
		})
		if evidenceErr != nil {
			return 0, evidenceErr
		}
		id := ref.IdentityID
		t.OrderIdentityID = &id
	} else if err := lockWriteParents(ctx, db, accountID, writeParents{
		RobotID: t.RobotID, RunIDs: optionalStrings(t.RunID), PositionIDs: []string{t.PositionID},
	}); err != nil {
		return 0, err
	}
	// Повторное чтение после parent/identity locks не полагается на ранний snapshot.
	legacy, storedIdentity, compatible, found, err = readTradeReplay(ctx, db, accountID, t, true)
	if err != nil {
		return 0, err
	}
	if found {
		return tradeReplayOutcome(ctx, NewOrderIdentityStore(s.db), db, accountID, t, legacy, storedIdentity, compatible)
	}
	res, err := db.ExecContext(ctx, `
		INSERT INTO finam_trades
			(account_id, trade_id, order_id, order_identity_id, legacy_source, position_id, comment, robot_id, run_id, symbol, side, price, size, transact_at)
		VALUES ($1, $2, $3, $4, false, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (account_id, trade_id) DO NOTHING`,
		accountID, t.TradeID, nullableString(t.OrderID), t.OrderIdentityID, t.PositionID, nullableString(t.Comment), t.RobotID, t.RunID, t.Symbol, nullableString(t.Side),
		t.Price, t.Size, t.TransactAt)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to insert trade %s", t.TradeID)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		var owner string
		if scopeErr := db.QueryRowContext(ctx, `SELECT account_id FROM finam_trades WHERE account_id=$1 AND trade_id = $2`, accountID, t.TradeID).Scan(&owner); scopeErr != nil {
			return 0, errors.Wrap(scopeErr, "failed to inspect duplicate trade owner")
		}
		if owner != accountID {
			return 0, &types.OwnerMismatchError{Entity: "trade"}
		}
		return 0, &types.ContentConflictError{Entity: "trade arbitration"}
	}
	return TradeInserted, nil
}

// FindByPositionID возвращает трейды позиции, упорядоченные по времени сделки.
// Используется для пересчёта агрегатов позиции (VWAP по стороне, phase-4) и восстановления.
func (s *TradeStore) FindByPositionID(ctx context.Context, accountID, positionID string) ([]*FinamTrade, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	rows, err := s.getDB(ctx).QueryContext(ctx,
		`SELECT `+tradeColumns+` FROM finam_trades WHERE account_id = $1 AND position_id = $2 ORDER BY transact_at ASC`,
		accountID, positionID)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get trades by position_id %s", positionID)
	}
	defer rows.Close()

	var out []*FinamTrade
	for rows.Next() {
		t, err := tradeScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan trade")
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// (t-34/8.7 housekeeping) FindByOrderID удалён: не использовался прод-кодом (восстановление идёт по
// position_id через FindByPositionID, дедуп — ON CONFLICT по trade_id). Исключаем мёртвый код/merge.

// Явная canonical ссылка — входное доказательство, а не поле для молчаливой замены raw alias.
// Вызывается только для нового факта: exact orphan replay сохраняет прежний read-only путь.
func validateTradeCanonicalRef(ctx context.Context, db dbQuerier, accountID string, t *FinamTrade) error {
	if err := lockWriteParents(ctx, db, accountID, writeParents{RobotID: t.RobotID, RunIDs: optionalStrings(t.RunID), PositionIDs: []string{t.PositionID}}); err != nil {
		return err
	}
	var robot, position, run, symbol, side, order sql.NullString
	var unresolved bool
	err := db.QueryRowContext(ctx, `SELECT robot_id::text,position_id,run_id::text,symbol,side,order_id,unresolved_legacy
 FROM finam_order_identities WHERE account_id=$1 AND id=$2 FOR UPDATE`, accountID, t.OrderIdentityID).Scan(&robot, &position, &run, &symbol, &side, &order, &unresolved)
	if err == sql.ErrNoRows {
		return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "trade canonical identity does not belong to account"}
	}
	if err != nil {
		return errors.Wrap(err, "validate trade canonical identity")
	}
	if unresolved {
		return &types.LegacyIdentityError{Reason: "trade canonical identity unresolved"}
	}
	if t.RobotID == nil || robot.String != *t.RobotID || position.String != t.PositionID ||
		(run.Valid && t.RunID != nil && run.String != *t.RunID) ||
		(symbol.Valid && symbol.String != t.Symbol) || (side.Valid && side.String != t.Side) ||
		(t.OrderID != "" && order.String != t.OrderID) {
		return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "trade canonical identity conflicts with parents or raw alias"}
	}
	return nil
}
