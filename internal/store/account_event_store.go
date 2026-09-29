// account_event_store.go — репозитории account-streaming (spec/t-35, require 12–14; phase-1, task-1.3).
//
// Два самостоятельных стора (конвенция выделения из store.Store, как PositionStore/OrderStore/
// TradeStore/ExecutionStore — в store.Store НЕ добавляются, регистрируются в DI по одному):
//   - AccountEventStore — append-only журнал событий счёта (account_events): запись event+snapshot
//     ОДНОЙ транзакцией (AC-HAPPY.2/AC-ERR.2), чтение ListEvents/Replay/MaxSeq;
//   - AccountSnapshotStore — актуальный снепшот (account_snapshots) с self-heal ребилдом из MAX(seq)
//     при потере снепшота (AC-EDGE.4).
//
// Канон всех данных — payload (JSONB). Материализованные equity/unrealized_profit — только для
// удобства чтения; источник истины — payload (constraints «Нормализация»). Снепшот.payload всегда
// равен payload последнего события (единая сериализация AccountState, AC-HAPPY.4).
package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
)

// AccountEventStore — репозиторий журнала событий счёта (append-only).
type AccountEventStore struct {
	db *sql.DB
}

// NewAccountEventStore создаёт AccountEventStore.
func NewAccountEventStore(db *sql.DB) *AccountEventStore {
	return &AccountEventStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста.
func (s *AccountEventStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// inTx выполняет fn внутри единой транзакции: при ошибке fn откат, иначе commit.
func (s *AccountEventStore) inTx(ctx context.Context, fn func(tctx context.Context) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errors.Wrap(err, "failed to begin account_event transaction")
	}
	defer func() { _ = tx.Rollback() }()

	tctx := WithTx(ctx, tx)
	if err := fn(tctx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, "failed to commit account_event transaction")
	}
	return nil
}

const accountEventColumns = "id, account_id, seq, occurred_at, payload, created_at"

// accountEventScan сканирует строку в AccountEvent.
func accountEventScan(scanner interface{ Scan(...interface{}) error }) (*AccountEvent, error) {
	var e AccountEvent
	err := scanner.Scan(&e.ID, &e.AccountID, &e.Seq, &e.OccurredAt, &e.Payload, &e.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// SaveEventAndSnapshot сохраняет изменённый кадр счёта: событие в account_events и пересчёт снепшота
// в account_snapshots ОДНОЙ транзакцией (AC-HAPPY.2, AC-ERR.2 — частичная запись невозможна).
// ev.ID и snap.EventID заполняются проставленным id события; snap.Payload должен быть равен ev.Payload
// (единая сериализация, см. constraints «Нормализация»).
func (s *AccountEventStore) SaveEventAndSnapshot(ctx context.Context, ev *AccountEvent, snap *AccountSnapshot) error {
	return s.inTx(ctx, func(tctx context.Context) error {
		db := s.getDB(tctx)
		var id int64
		if err := db.QueryRowContext(tctx, `
			INSERT INTO account_events (account_id, seq, occurred_at, payload)
			VALUES ($1, $2, $3, $4)
			RETURNING id`,
			ev.AccountID, ev.Seq, ev.OccurredAt, ev.Payload,
		).Scan(&id); err != nil {
			return errors.Wrapf(err, "failed to insert account_event (account=%s seq=%d)", ev.AccountID, ev.Seq)
		}
		ev.ID = id
		snap.AccountID = ev.AccountID
		snap.EventID = id
		// Материализованные equity/unrealized пишем из snap (редуктор подставляет значения из AccountState);
		// ребилд/восстановление — NULL (канон остаётся payload).
		equity, unrealized := snap.Equity, snap.UnrealizedProfit
		if err := upsertAccountSnapshot(tctx, db, snap.AccountID, snap.Seq, id, &equity, &unrealized, snap.Payload, snap.CalculatedAt); err != nil {
			return err
		}
		return nil
	})
}

// ListEvents возвращает события счёта по возрастанию seq после afterSeq (исключительно, пагинация)
// с ограничением limit (AC-HAPPY.6). afterSeq=0 — «с начала»; limit<0 — без LIMIT («всё»), limit>=0 —
// LIMIT limit (постраничный реплей).
func (s *AccountEventStore) ListEvents(ctx context.Context, accountID string, afterSeq int64, limit int) ([]*AccountEvent, error) {
	db := s.getDB(ctx)
	query := `SELECT ` + accountEventColumns + ` FROM account_events
		 WHERE account_id = $1 AND seq > $2
		 ORDER BY seq ASC`
	args := []interface{}{accountID, afterSeq}
	if limit >= 0 {
		query += ` LIMIT $3`
		args = append(args, limit)
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to list account_events (account=%s)", accountID)
	}
	defer rows.Close()
	return scanAccountEvents(rows)
}

// Replay возвращает события счёта с fromSeq (включительно) по возрастанию seq (AC-HAPPY.6).
func (s *AccountEventStore) Replay(ctx context.Context, accountID string, fromSeq int64) ([]*AccountEvent, error) {
	db := s.getDB(ctx)
	rows, err := db.QueryContext(ctx,
		`SELECT `+accountEventColumns+` FROM account_events
		 WHERE account_id = $1 AND seq >= $2
		 ORDER BY seq ASC`,
		accountID, fromSeq)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to replay account_events (account=%s)", accountID)
	}
	defer rows.Close()
	return scanAccountEvents(rows)
}

// scanAccountEvents сканирует все строки результата.
func scanAccountEvents(rows *sql.Rows) ([]*AccountEvent, error) {
	var out []*AccountEvent
	for rows.Next() {
		e, err := accountEventScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan account_event")
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// MaxSeq возвращает максимальный seq журнала счёта (0 при пустом журнале, constraint «Гидрация»).
// Источник lastSeq редуктора — ВСЕГДА этот MAX(seq), устойчиво к «отстающему» снепшоту.
func (s *AccountEventStore) MaxSeq(ctx context.Context, accountID string) (int64, error) {
	var maxSeq int64
	err := s.getDB(ctx).QueryRowContext(ctx,
		`SELECT COALESCE(MAX(seq), 0) FROM account_events WHERE account_id = $1`,
		accountID).Scan(&maxSeq)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to get max account_event seq (account=%s)", accountID)
	}
	return maxSeq, nil
}

// AccountSnapshotStore — репозиторий актуального снепшота счёта (account_snapshots).
type AccountSnapshotStore struct {
	db *sql.DB
}

// NewAccountSnapshotStore создаёт AccountSnapshotStore.
func NewAccountSnapshotStore(db *sql.DB) *AccountSnapshotStore {
	return &AccountSnapshotStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста.
func (s *AccountSnapshotStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// upsertAccountSnapshot — upsert снепшота (PK account_id): вставка либо обновление до нового события.
// equity/unrealized — материализованные колонки (канон — payload); как *decimal.Decimal (nil → NULL,
// например при self-heal ребилде, где мы не парсим payload в account_stream.AccountState).
func upsertAccountSnapshot(
	ctx context.Context,
	db dbQuerier,
	accountID string,
	seq int64,
	eventID int64,
	equity, unrealized *decimal.Decimal,
	payload []byte,
	calculatedAt time.Time,
) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO account_snapshots (account_id, seq, event_id, equity, unrealized_profit, payload, calculated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (account_id) DO UPDATE SET
			seq = EXCLUDED.seq,
			event_id = EXCLUDED.event_id,
			equity = EXCLUDED.equity,
			unrealized_profit = EXCLUDED.unrealized_profit,
			payload = EXCLUDED.payload,
			calculated_at = EXCLUDED.calculated_at`,
		accountID, seq, eventID, equity, unrealized, payload, calculatedAt)
	if err != nil {
		return errors.Wrapf(err, "failed to upsert account_snapshot (account=%s)", accountID)
	}
	return nil
}

// Upsert обновляет/создаёт снепшот счёта по payload события. Используется при self-heal ребилде
// (rebuildFromMaxSeq), где мы не парсим payload в account_stream.AccountState (избегаем импорт-цикл),
// поэтому материализованные equity/unrealized пишутся NULL — канон остаётся payload (AC-EDGE.4).
func (s *AccountSnapshotStore) Upsert(ctx context.Context, snap *AccountSnapshot) error {
	return upsertAccountSnapshot(ctx, s.getDB(ctx), snap.AccountID, snap.Seq, snap.EventID,
		nil, nil, snap.Payload, snap.CalculatedAt)
}

// GetLatestSnapshot возвращает актуальный снепшот счёта. При его отсутствии/потере, но наличии событий
// в журнале — выполняет self-heal ребилд из последнего события (MAX(seq), AC-EDGE.4) и возвращает
// восстановленный снепшот. nil, nil — если журнал пуст (после гидрации lastState=nil, constraint «Гидрация»).
func (s *AccountSnapshotStore) GetLatestSnapshot(ctx context.Context, accountID string) (*AccountSnapshot, error) {
	db := s.getDB(ctx)
	var snap AccountSnapshot
	// Материализованные equity/unrealized — nullable (при ребилде NULL); канон — payload.
	var equity, unrealized decimal.NullDecimal
	err := db.QueryRowContext(ctx, `
		SELECT account_id, seq, event_id, equity, unrealized_profit, payload, calculated_at
		FROM account_snapshots WHERE account_id = $1`,
		accountID,
	).Scan(&snap.AccountID, &snap.Seq, &snap.EventID, &equity, &unrealized, &snap.Payload, &snap.CalculatedAt)
	if err == sql.ErrNoRows {
		return s.rebuildFromMaxSeq(ctx, accountID)
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get account_snapshot (account=%s)", accountID)
	}
	if equity.Valid {
		snap.Equity = equity.Decimal
	}
	if unrealized.Valid {
		snap.UnrealizedProfit = unrealized.Decimal
	}
	return &snap, nil
}

// rebuildFromMaxSeq — self-heal ребилд снепшота из последнего события счёта (MAX(seq), AC-EDGE.4) без
// полного реплея. Канон — payload события; материализованные equity/unrealized — NULL (не парсим
// account_stream.AccountState в store — избегаем импорт-цикла reducer↔store).
func (s *AccountSnapshotStore) rebuildFromMaxSeq(ctx context.Context, accountID string) (*AccountSnapshot, error) {
	var ev AccountEvent
	err := s.db.QueryRowContext(ctx, `
		SELECT `+accountEventColumns+` FROM account_events
		WHERE account_id = $1 AND seq = (SELECT MAX(seq) FROM account_events WHERE account_id = $1)`,
		accountID).Scan(&ev.ID, &ev.AccountID, &ev.Seq, &ev.OccurredAt, &ev.Payload, &ev.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil // пустой журнал — нет состояния
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to rebuild account_snapshot (account=%s)", accountID)
	}
	snap := &AccountSnapshot{
		AccountID:    accountID,
		Seq:          ev.Seq,
		EventID:      ev.ID,
		Payload:      ev.Payload,
		CalculatedAt: time.Now().UTC(),
	}
	if err := s.Upsert(ctx, snap); err != nil {
		return nil, err
	}
	return snap, nil
}
