// finam_raw_source_pass.go — RawSourcePassStore: durable реестр source passes (t-53, phase-1
// task-1.1; REQ-019, requirements r6). Coordinator фиксирует источник, generation, границы и outcome
// каждого прохода (live/catch-up/replay); фиксация персистентна — логи не являются единственным
// носителем. Overlapping generations наблюдаемы (AC-EDGE-007/008). Отказ записи в реестр —
// диагностическая деградация и не отменяет effects прохода (CON-011 r6). Retention реестра не
// заявлен (CON-011 r6) — политика очистки принадлежит реализации или будущей дельте.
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

// RawPassOutcome — исход source pass (REQ-019): running — проход открыт, completed/failed — завершён.
type RawPassOutcome string

const (
	RawPassRunning   RawPassOutcome = "running"
	RawPassCompleted RawPassOutcome = "completed"
	RawPassFailed    RawPassOutcome = "failed"
)

func validRawPassOutcome(outcome RawPassOutcome) bool {
	switch outcome {
	case RawPassRunning, RawPassCompleted, RawPassFailed:
		return true
	}
	return false
}

// RawSourcePass — запись реестра source passes (account, source_kind, generation_id, границы, outcome).
// GenerationID nil — проход без generation (legacy compatibility policy, REQ-020).
type RawSourcePass struct {
	ID           int64
	AccountID    string
	SourceKind   RawSourceKind
	GenerationID *string
	StartedAt    time.Time
	FinishedAt   *time.Time
	Outcome      RawPassOutcome
	PassMeta     json.RawMessage
	CreatedAt    time.Time
}

const rawSourcePassColumns = `id, account_id, source_kind, generation_id, started_at, finished_at, outcome, pass_meta, created_at`

// rawSourcePassScan сканирует строку finam_raw_source_passes в RawSourcePass.
func rawSourcePassScan(scanner interface{ Scan(...interface{}) error }) (*RawSourcePass, error) {
	var p RawSourcePass
	var generationID sql.NullString
	var meta []byte
	err := scanner.Scan(
		&p.ID, &p.AccountID, &p.SourceKind, &generationID, &p.StartedAt, &p.FinishedAt,
		&p.Outcome, &meta, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if generationID.Valid {
		v := generationID.String
		p.GenerationID = &v
	}
	p.PassMeta = json.RawMessage(meta)
	return &p, nil
}

// RawSourcePassStore — репозиторий реестра source passes (finam_raw_source_passes).
type RawSourcePassStore struct {
	db *sql.DB
}

// NewRawSourcePassStore создаёт RawSourcePassStore.
func NewRawSourcePassStore(db *sql.DB) *RawSourcePassStore {
	return &RawSourcePassStore{db: db}
}

func (s *RawSourcePassStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// InsertSourcePass открывает проход: outcome='running', finished_at=NULL (REQ-019); граница старта —
// started_at (по умолчанию now, если coordinator не передал момент). Заполняется coordinator'ом на
// phase-2 (task-2.2); store предоставляет только durable запись.
func (s *RawSourcePassStore) InsertSourcePass(ctx context.Context, pass *RawSourcePass) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(pass.AccountID); err != nil {
		return err
	}
	if !validRawSourceKind(pass.SourceKind) {
		return &types.ScopeError{Field: "source_kind", Reason: fmt.Sprintf("must be one of live/catch-up/replay, got %q", pass.SourceKind)}
	}
	if pass.StartedAt.IsZero() {
		pass.StartedAt = time.Now().UTC()
	}
	var meta interface{}
	if len(pass.PassMeta) > 0 {
		if !json.Valid(pass.PassMeta) {
			return &types.ScopeError{Field: "pass_meta", Reason: "must be a valid JSON document"}
		}
		meta = string(pass.PassMeta)
	}
	db := s.getDB(ctx)
	err := db.QueryRowContext(ctx, `
		INSERT INTO finam_raw_source_passes
			(account_id, source_kind, generation_id, started_at, outcome, pass_meta)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`,
		pass.AccountID, string(pass.SourceKind), nullableStringPtr(pass.GenerationID),
		pass.StartedAt, string(RawPassRunning), meta).Scan(&pass.ID, &pass.CreatedAt)
	if err != nil {
		return errors.Wrap(err, "failed to insert source pass")
	}
	pass.Outcome = RawPassRunning
	return nil
}

// GetSourcePassesByAccount возвращает записи реестра source passes счёта (account-scoped чтение,
// AC-EDGE-003), упорядоченные от новых к старым (started_at DESC) — последние проходы первыми в
// отчёте оператора (REQ-019: реестр доступен отчёту/диагностике, правка F-008 SPEC-004, VAL-OBS).
// limit ограничивает объём выборки (<=0 — без ограничения).
func (s *RawSourcePassStore) GetSourcePassesByAccount(ctx context.Context, accountID string, limit int) ([]*RawSourcePass, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	sb := squirrel.Select(rawSourcePassColumns).
		From("finam_raw_source_passes").
		Where(squirrel.Eq{"account_id": accountID}).
		OrderBy("started_at DESC", "id DESC")
	if limit > 0 {
		sb = sb.Limit(uint64(limit))
	}
	query, args, err := sb.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "build source passes query")
	}
	rows, err := s.getDB(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get source passes for account %s", accountID)
	}
	defer rows.Close()

	var out []*RawSourcePass
	for rows.Next() {
		p, err := rawSourcePassScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan source pass")
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// FinishSourcePass фиксирует outcome завершённого прохода (REQ-019). Повторный finish с тем же
// outcome — идемпотентный no-op (повтор после сбоя записи); с другим — *types.ContentConflictError:
// сохранённый исход не заменяется (CON-011). Проход не в состоянии running завершить нельзя.
func (s *RawSourcePassStore) FinishSourcePass(ctx context.Context, accountID string, passID int64, outcome RawPassOutcome, finishedAt time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	if !validRawPassOutcome(outcome) || outcome == RawPassRunning {
		return &types.ScopeError{Field: "outcome", Reason: fmt.Sprintf("finish outcome must be completed/failed, got %q", outcome)}
	}
	db := s.getDB(ctx)
	res, err := db.ExecContext(ctx, `
		UPDATE finam_raw_source_passes SET outcome=$3, finished_at=$4
		WHERE account_id=$1 AND id=$2 AND outcome='running'`,
		accountID, passID, string(outcome), finishedAt)
	if err != nil {
		return errors.Wrapf(err, "failed to finish source pass %d", passID)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return nil
	}
	// 0 строк: проход не найден либо уже завершён — различаем для идемпотентности/конфликта.
	var current RawPassOutcome
	var storedFinishedAt sql.NullTime
	err = db.QueryRowContext(ctx, `SELECT outcome, finished_at FROM finam_raw_source_passes WHERE account_id=$1 AND id=$2`,
		accountID, passID).Scan(&current, &storedFinishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.Wrapf(types.ErrNotFound, "source pass %d", passID)
	}
	if err != nil {
		return errors.Wrap(err, "read source pass outcome")
	}
	if current == outcome && storedFinishedAt.Valid {
		return nil
	}
	return &types.ContentConflictError{
		Entity: "source pass outcome",
		Mismatches: []types.ContentConflictDetail{{
			Field: "outcome", StoredValue: string(current), IncomingValue: string(outcome),
		}},
	}
}
