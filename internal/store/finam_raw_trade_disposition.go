// finam_raw_trade_disposition.go — RawTradeDispositionStore: audit-реестр external dispositions
// (t-53, phase-1 task-1.2; минимальный контракт REQ-011/CON-010). Решение имеет обязательные поля
// source, actor, time (occurred_at) и reason — store отклоняет неполное disposition (AC-ERR-002);
// решение account-scoped и идемпотентно по стабильному disposition_key. Конфликтующее disposition НЕ
// заменяет сохранённое (CON-010/REQ-011): совместимый повтор — идемпотентный возврат, несовместимое
// содержимое — typed ContentConflictError. Ролевая модель авторизации вне минимального контракта
// (CON-008). Book-эффектов у store нет: attribution_status меняется только явным CAS (MarkExternal)
// на пути phase-3 (task-3.3).
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// RawDispositionExternal — единственное значение disposition в минимальном контракте T-53
// (REQ-011: external = подтверждённое отсутствие robot attribution).
const RawDispositionExternal = "external"

// RawTradeDisposition — аудированное решение по raw-факту (account-scoped, REQ-011).
type RawTradeDisposition struct {
	ID             int64
	AccountID      string
	BrokerTradeID  string
	DispositionKey string
	Disposition    string
	Source         string
	Actor          string
	OccurredAt     time.Time
	Reason         string
	Payload        json.RawMessage
	CreatedAt      time.Time
}

// RawDispositionInsertOutcome — исход вставки disposition (идемпотентность по ключу, REQ-011).
type RawDispositionInsertOutcome uint8

const (
	RawDispositionInserted RawDispositionInsertOutcome = iota + 1
	RawDispositionReplay
)

const rawDispositionColumns = `id, account_id, broker_trade_id, disposition_key, disposition,
	source, actor, occurred_at, reason, payload, created_at`

// rawDispositionScan сканирует строку finam_raw_trade_dispositions в RawTradeDisposition.
func rawDispositionScan(scanner interface{ Scan(...interface{}) error }) (*RawTradeDisposition, error) {
	var d RawTradeDisposition
	var payload []byte
	err := scanner.Scan(
		&d.ID, &d.AccountID, &d.BrokerTradeID, &d.DispositionKey, &d.Disposition,
		&d.Source, &d.Actor, &d.OccurredAt, &d.Reason, &payload, &d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	d.Payload = json.RawMessage(payload)
	return &d, nil
}

// RawTradeDispositionStore — репозиторий audit-реестра dispositions (finam_raw_trade_dispositions).
type RawTradeDispositionStore struct {
	db *sql.DB
}

// NewRawTradeDispositionStore создаёт RawTradeDispositionStore.
func NewRawTradeDispositionStore(db *sql.DB) *RawTradeDispositionStore {
	return &RawTradeDispositionStore{db: db}
}

func (s *RawTradeDispositionStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// validateRawTradeDisposition проверяет минимальный контракт disposition (REQ-011/CON-010):
// обязательные source, actor, time, reason и стабильный ключ. Ролевая модель — вне контракта.
func validateRawTradeDisposition(d *RawTradeDisposition) error {
	if d.BrokerTradeID == "" {
		return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "broker_trade_id must not be empty"}
	}
	if d.DispositionKey == "" {
		return &types.ScopeError{Field: "disposition_key", Reason: "must not be empty"}
	}
	if d.Disposition != RawDispositionExternal {
		return &types.ScopeError{Field: "disposition", Reason: fmt.Sprintf("must be %q", RawDispositionExternal)}
	}
	if d.Source == "" {
		return &types.ScopeError{Field: "source", Reason: "must not be empty"}
	}
	if d.Actor == "" {
		return &types.ScopeError{Field: "actor", Reason: "must not be empty"}
	}
	if d.OccurredAt.IsZero() {
		return &types.ScopeError{Field: "occurred_at", Reason: "must not be zero (decision time is required)"}
	}
	if d.Reason == "" {
		return &types.ScopeError{Field: "reason", Reason: "must not be empty"}
	}
	if len(d.Payload) > 0 && !json.Valid(d.Payload) {
		return &types.ScopeError{Field: "payload", Reason: "must be a valid JSON document"}
	}
	return nil
}

// InsertDisposition сохраняет disposition по стабильному ключу (account_id, broker_trade_id,
// disposition_key) (REQ-011/CON-010). Повтор с тем же ключом и тем же содержимым —
// RawDispositionReplay (идемпотентный возврат сохранённого решения); с несовместимым содержимым —
// *types.ContentConflictError: конфликтующее решение НЕ заменяет сохранённое (CON-010).
func (s *RawTradeDispositionStore) InsertDisposition(ctx context.Context, accountID string, d *RawTradeDisposition) (RawDispositionInsertOutcome, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateEntityAccount(accountID, d.AccountID); err != nil {
		return 0, err
	}
	if err := validateRawTradeDisposition(d); err != nil {
		return 0, err
	}
	d.AccountID = accountID
	db := s.getDB(ctx)
	// RETURNING отдаёт строку только при реальной вставке: конфликт ключа (ON CONFLICT DO NOTHING)
	// даёт ErrNoRows и уводит в арбитраж повтора — сохранённое решение не изменяется (CON-010).
	err := db.QueryRowContext(ctx, `
		INSERT INTO finam_raw_trade_dispositions
			(account_id, broker_trade_id, disposition_key, disposition, source, actor, occurred_at, reason, payload)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9 FROM finam_raw_trades
		WHERE account_id=$1 AND broker_trade_id=$2
		ON CONFLICT (account_id, broker_trade_id, disposition_key) DO NOTHING
		RETURNING id, created_at`,
		accountID, d.BrokerTradeID, d.DispositionKey, d.Disposition,
		d.Source, d.Actor, d.OccurredAt, d.Reason, nullableJSONPtr(d.Payload)).Scan(&d.ID, &d.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return s.arbitrateDispositionReplay(ctx, db, d)
	}
	if err != nil {
		return 0, errors.Wrapf(err, "failed to insert disposition %s for raw trade %s", d.DispositionKey, d.BrokerTradeID)
	}
	return RawDispositionInserted, nil
}

// arbitrateDispositionReplay арбитрирует повтор disposition по сохранённой записи: то же содержимое —
// replay, несовместимое — conflict; сохранённая запись не изменяется (CON-010).
func (s *RawTradeDispositionStore) arbitrateDispositionReplay(ctx context.Context, db dbQuerier, d *RawTradeDisposition) (RawDispositionInsertOutcome, error) {
	var compatible bool
	err := db.QueryRowContext(ctx, `
		SELECT disposition=$4 AND source=$5 AND actor=$6 AND reason=$7
			AND occurred_at=$8 AND payload IS NOT DISTINCT FROM $9::jsonb
		FROM finam_raw_trade_dispositions
		WHERE account_id=$1 AND broker_trade_id=$2 AND disposition_key=$3`,
		d.AccountID, d.BrokerTradeID, d.DispositionKey, d.Disposition,
		d.Source, d.Actor, d.Reason, d.OccurredAt, nullableJSONPtr(d.Payload)).Scan(&compatible)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.Wrapf(types.ErrNotFound, "disposition %s disappeared before arbitration", d.DispositionKey)
	}
	if err != nil {
		return 0, errors.Wrap(err, "inspect disposition replay")
	}
	if compatible {
		return RawDispositionReplay, nil
	}
	mismatches, diagErr := s.readDispositionContentMismatches(ctx, db, d)
	if diagErr != nil {
		return 0, diagErr
	}
	return 0, &types.ContentConflictError{Entity: "raw trade disposition", Mismatches: mismatches}
}

// readDispositionContentMismatches собирает diagnostics конфликта disposition: сохранённое решение
// против повторного (CON-010 — сохранённое не заменяется, конфликт требует audit resolution).
func (s *RawTradeDispositionStore) readDispositionContentMismatches(ctx context.Context, db dbQuerier, incoming *RawTradeDisposition) ([]types.ContentConflictDetail, error) {
	var disposition, source, actor, reason, payloadText string
	var occurredAt time.Time
	err := db.QueryRowContext(ctx, `
		SELECT disposition, source, actor, reason, occurred_at, COALESCE(payload::text, '')
		FROM finam_raw_trade_dispositions
		WHERE account_id=$1 AND broker_trade_id=$2 AND disposition_key=$3`,
		incoming.AccountID, incoming.BrokerTradeID, incoming.DispositionKey).Scan(
		&disposition, &source, &actor, &reason, &occurredAt, &payloadText)
	if err != nil {
		return nil, errors.Wrap(err, "read stored disposition for conflict diagnostics")
	}
	var mismatches []types.ContentConflictDetail
	add := func(field, storedValue, incomingValue string) {
		if storedValue != incomingValue {
			mismatches = append(mismatches, types.ContentConflictDetail{Field: field, StoredValue: storedValue, IncomingValue: incomingValue})
		}
	}
	add("disposition", disposition, incoming.Disposition)
	add("source", source, incoming.Source)
	add("actor", actor, incoming.Actor)
	add("reason", reason, incoming.Reason)
	add("occurred_at",
		occurredAt.UTC().Round(time.Microsecond).Format(time.RFC3339Nano),
		incoming.OccurredAt.UTC().Round(time.Microsecond).Format(time.RFC3339Nano))
	storedPayload := "<null>"
	if payloadText != "" {
		canonicalStored, err := rawPayloadCanonicalJSON([]byte(payloadText))
		if err != nil {
			return nil, err
		}
		storedPayload = canonicalStored
	}
	incomingPayload := "<null>"
	if len(incoming.Payload) > 0 {
		canonicalIncoming, err := rawPayloadCanonicalJSON(incoming.Payload)
		if err != nil {
			return nil, err
		}
		incomingPayload = canonicalIncoming
	}
	add("payload", storedPayload, incomingPayload)
	return mismatches, nil
}

// nullableJSONPtr отображает отсутствующий payload в SQL NULL.
func nullableJSONPtr(raw json.RawMessage) interface{} {
	if len(raw) == 0 {
		return nil
	}
	return string(raw)
}

// GetRawDisposition возвращает сохранённое disposition по стабильному ключу; не найдено —
// ошибка вокруг types.ErrNotFound.
func (s *RawTradeDispositionStore) GetRawDisposition(ctx context.Context, accountID, brokerTradeID, dispositionKey string) (*RawTradeDisposition, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if brokerTradeID == "" || dispositionKey == "" {
		return nil, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "broker_trade_id and disposition_key must not be empty"}
	}
	row := s.getDB(ctx).QueryRowContext(ctx,
		`SELECT `+rawDispositionColumns+` FROM finam_raw_trade_dispositions
		 WHERE account_id=$1 AND broker_trade_id=$2 AND disposition_key=$3`,
		accountID, brokerTradeID, dispositionKey)
	d, err := rawDispositionScan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.Wrapf(types.ErrNotFound, "disposition %s for raw trade %s", dispositionKey, brokerTradeID)
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get disposition %s", dispositionKey)
	}
	return d, nil
}

// RawDispositionFilter — фильтр выборки dispositions счёта (account-scoped чтение аудита).
type RawDispositionFilter struct {
	BrokerTradeID *string
	Limit         int
	Offset        int
}

// GetDispositionsByAccount возвращает dispositions счёта (account-scoped чтение, AC-EDGE-003),
// упорядоченные по created_at. broker_trade_id фильтрует историю одного факта.
func (s *RawTradeDispositionStore) GetDispositionsByAccount(ctx context.Context, accountID string, filter RawDispositionFilter) ([]*RawTradeDisposition, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	sb := squirrel.Select(rawDispositionColumns).
		From("finam_raw_trade_dispositions").
		Where(squirrel.Eq{"account_id": accountID}).
		OrderBy("created_at ASC", "id ASC")
	if filter.BrokerTradeID != nil {
		sb = sb.Where(squirrel.Eq{"broker_trade_id": *filter.BrokerTradeID})
	}
	if filter.Limit > 0 {
		sb = sb.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		sb = sb.Offset(uint64(filter.Offset))
	}
	query, args, err := sb.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "build dispositions query")
	}
	rows, err := s.getDB(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get dispositions for account %s", accountID)
	}
	defer rows.Close()

	var out []*RawTradeDisposition
	for rows.Next() {
		d, err := rawDispositionScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan raw trade disposition")
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// rawPayloadCanonicalJSON канонизирует JSON для сравнения в diagnostics (без учёта порядка ключей).
func rawPayloadCanonicalJSON(raw []byte) (string, error) {
	var v interface{}
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", errors.Wrap(err, "parse normalized payload for conflict diagnostics")
	}
	canonical, err := json.Marshal(v)
	if err != nil {
		return "", errors.Wrap(err, "canonicalize normalized payload for conflict diagnostics")
	}
	return string(canonical), nil
}
