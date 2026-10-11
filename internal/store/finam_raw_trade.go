// finam_raw_trade.go — RawTradeStore: account-level raw trade ledger (t-53, phase-1 task-1.1).
// Каждый брокерский trade сохраняется в account scope ДО атрибуции (REQ-001, CON-002) в таблицу
// finam_raw_trades. Арбитраж по IDENTITY-REQ-009 (REQ-002, CON-001): совместимый повтор —
// идемпотентный возврат существующего факта, несовместимое содержимое — typed ContentConflictError,
// факт не изменяется. first_received_at — INSERT-only колонка (REQ-009/CON-004): ни один путь записи
// в этом файле её не обновляет; инвариант обеспечивается store API. CAS-переходы attribution_status атомарны в account/trade
// scope (REQ-015): UPDATE ... WHERE attribution_status = ожидаемый, проигравший конкурент получает
// текущий статус typed-ошибкой и перечитывает сохранённый результат.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// RawAttributionStatus — статус атрибуции raw-факта (REQ-004). Возраст в статус не входит (CON-004).
type RawAttributionStatus string

const (
	RawAttributionUnresolved RawAttributionStatus = "unresolved"
	RawAttributionAttributed RawAttributionStatus = "attributed"
	RawAttributionExternal   RawAttributionStatus = "external"
	RawAttributionConflict   RawAttributionStatus = "conflict"
)

// RawSourceKind — provenance попытки durable intake (REQ-017): live/catch-up/replay.
type RawSourceKind string

const (
	RawSourceKindLive    RawSourceKind = "live"
	RawSourceKindCatchUp RawSourceKind = "catch-up"
	RawSourceKindReplay  RawSourceKind = "replay"
)

func validRawSourceKind(kind RawSourceKind) bool {
	switch kind {
	case RawSourceKindLive, RawSourceKindCatchUp, RawSourceKindReplay:
		return true
	}
	return false
}

// ErrAttributionStatusConflict — CAS-переход не состоялся: ожидаемый статус не совпал с текущим
// (REQ-015). Проигравший конкурент обязан перечитать сохранённый результат: совместимый результат
// считается повтором, несовместимое evidence фиксируется как conflict (через MarkConflict).
var ErrAttributionStatusConflict = errors.New("raw trade attribution status conflict")

// AttributionStatusConflictError — typed-ошибка проигравшего CAS-конкурента с текущим статусом.
type AttributionStatusConflictError struct {
	AccountID     string
	BrokerTradeID string
	Expected      RawAttributionStatus
	Current       RawAttributionStatus
}

func (e *AttributionStatusConflictError) Error() string {
	return fmt.Sprintf("attribution status conflict for raw trade %s/%s: expected %q, current %q",
		e.AccountID, e.BrokerTradeID, e.Expected, e.Current)
}

func (e *AttributionStatusConflictError) Unwrap() error {
	return ErrAttributionStatusConflict
}

// RawTrade — account-level факт брокерского trade до атрибуции (REQ-001). Quantity/price — точный
// decimal (NUMERIC по значению); first_received_at — неизменяемый момент первого durable intake,
// отдельный от broker_transaction_time (REQ-009).
type RawTrade struct {
	ID                  int64
	AccountID           string
	BrokerTradeID       string
	BrokerOrderID       *string
	Symbol              string
	Side                string
	Quantity            decimal.Decimal
	Price               decimal.Decimal
	BrokerTransactionAt time.Time
	FirstReceivedAt     time.Time
	SourceKind          RawSourceKind
	GenerationID        *string // nil = отсутствующий provenance (legacy, REQ-020)
	AttributionStatus   RawAttributionStatus
	PayloadVersion      int
	NormalizedPayload   json.RawMessage
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

const rawTradeColumns = `id, account_id, broker_trade_id, broker_order_id, symbol, side, quantity, price,
	broker_transaction_at, first_received_at, source_kind, generation_id, attribution_status,
	payload_version, normalized_payload, created_at, updated_at`

// rawTradeScan сканирует строку finam_raw_trades в RawTrade (NUMERIC → decimal.Decimal через
// sql.Scanner; JSONB → json.RawMessage).
func rawTradeScan(scanner interface{ Scan(...interface{}) error }) (*RawTrade, error) {
	var t RawTrade
	var brokerOrderID, generationID sql.NullString
	var payload []byte
	var quantity, price sql.NullString
	err := scanner.Scan(
		&t.ID, &t.AccountID, &t.BrokerTradeID, &brokerOrderID, &t.Symbol, &t.Side,
		&quantity, &price, &t.BrokerTransactionAt, &t.FirstReceivedAt,
		&t.SourceKind, &generationID, &t.AttributionStatus, &t.PayloadVersion,
		&payload, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if quantity.Valid {
		t.Quantity, err = decimal.NewFromString(quantity.String)
		if err != nil {
			return nil, err
		}
	}
	if price.Valid {
		t.Price, err = decimal.NewFromString(price.String)
		if err != nil {
			return nil, err
		}
	}
	if brokerOrderID.Valid {
		v := brokerOrderID.String
		t.BrokerOrderID = &v
	}
	if generationID.Valid {
		v := generationID.String
		t.GenerationID = &v
	}
	t.NormalizedPayload = json.RawMessage(payload)
	return &t, nil
}

// RawTradeInsertOutcome — исход арбитража вставки (IDENTITY-REQ-009).
type RawTradeInsertOutcome uint8

const (
	RawTradeInserted RawTradeInsertOutcome = iota + 1
	RawTradeCompatibleReplay
)

// RawTradeFilter — фильтр выборки raw-фактов счёта (упорядочивание по first_received_at, REQ-009).
type RawTradeFilter struct {
	ForResolution     bool
	AttributionStatus *RawAttributionStatus
	Limit             int
	Offset            int
}

// RawTradeStore — репозиторий raw trade ledger (finam_raw_trades).
type RawTradeStore struct {
	db *sql.DB
}

// NewRawTradeStore создаёт RawTradeStore.
func NewRawTradeStore(db *sql.DB) *RawTradeStore {
	return &RawTradeStore{db: db}
}

func (s *RawTradeStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// validateRawTrade проверяет обязательные поля нового факта (REQ-001) и NUMERIC domain
// quantity/price; сам account scope проверяет validateEntityAccount на входе.
func validateRawTrade(t *RawTrade) error {
	if t.BrokerTradeID == "" {
		return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "broker_trade_id must not be empty"}
	}
	if t.Symbol == "" {
		return &types.ScopeError{Field: "symbol", Reason: "must not be empty"}
	}
	if t.Side == "" {
		return &types.ScopeError{Field: "side", Reason: "must not be empty"}
	}
	if err := types.ValidateQuantityDomain(t.Quantity); err != nil {
		return &types.ScopeError{Field: "quantity", Reason: err.Error()}
	}
	if err := types.ValidateQuantityDomain(t.Price); err != nil {
		return &types.ScopeError{Field: "price", Reason: err.Error()}
	}
	if !validRawSourceKind(t.SourceKind) {
		return &types.ScopeError{Field: "source_kind", Reason: fmt.Sprintf("must be one of live/catch-up/replay, got %q", t.SourceKind)}
	}
	if t.PayloadVersion <= 0 {
		return &types.ScopeError{Field: "payload_version", Reason: "must be positive"}
	}
	if len(t.NormalizedPayload) == 0 || !json.Valid(t.NormalizedPayload) {
		return &types.ScopeError{Field: "normalized_payload", Reason: "must be a non-empty JSON document"}
	}
	return nil
}

// nullableStringPtr отображает отсутствующую строку в SQL NULL (broker_order_id, generation_id).
func nullableStringPtr(v *string) interface{} {
	if v == nil || *v == "" {
		return nil
	}
	return *v
}

// InsertRawTrade сохраняет новый факт или арбитрирует повтор по (account_id, broker_trade_id)
// (IDENTITY-REQ-009, REQ-002): совместимый повтор возвращает RawTradeCompatibleReplay и НЕ изменяет
// сохранённый факт (включая first_received_at, REQ-009); несовместимое содержимое —
// *types.ContentConflictError с перечнем расхождений. Совместимость сравнивает существенные поля
// (instrument, side, quantity/price по значению decimal, broker order identity, broker time,
// payload version, normalized payload); различие source_kind/generation_id между попытками одного
// факта само по себе конфликтом НЕ является (REQ-017, F-005). Атомарность арбитража обеспечивает
// уникальный индекс (account_id, broker_trade_id): проигравший concurrent writer видит сохранённый
// факт через ON CONFLICT DO NOTHING и уходит в повтор/конфликт.
func (s *RawTradeStore) InsertRawTrade(ctx context.Context, accountID string, t *RawTrade) (RawTradeInsertOutcome, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if t == nil {
		return 0, errors.New("raw trade is nil")
	}
	var outcome RawTradeInsertOutcome
	var resultErr error
	err := s.withTx(ctx, func(tctx context.Context, _ dbQuerier) error {
		outcome, resultErr = s.insertRawTrade(tctx, accountID, t)
		var conflict *types.ContentConflictError
		if errors.As(resultErr, &conflict) {
			return nil
		} // Conflict evidence должно закоммититься.
		return resultErr
	})
	if err != nil {
		return 0, err
	}
	return outcome, resultErr
}

func (s *RawTradeStore) insertRawTrade(ctx context.Context, accountID string, t *RawTrade) (RawTradeInsertOutcome, error) {
	if err := validateEntityAccount(accountID, t.AccountID); err != nil {
		return 0, err
	}
	if err := validateRawTrade(t); err != nil {
		return 0, err
	}
	t.AccountID = accountID
	if t.FirstReceivedAt.IsZero() {
		t.FirstReceivedAt = time.Now().UTC()
	}
	db := s.getDB(ctx)
	res, err := db.ExecContext(ctx, `
		INSERT INTO finam_raw_trades
			(account_id, broker_trade_id, broker_order_id, symbol, side, quantity, price,
			 broker_transaction_at, first_received_at, source_kind, generation_id,
			 payload_version, normalized_payload)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (account_id, broker_trade_id) DO NOTHING`,
		accountID, t.BrokerTradeID, nullableStringPtr(t.BrokerOrderID), t.Symbol, t.Side,
		rawNumericColumn(t, false), rawNumericColumn(t, true), t.BrokerTransactionAt, t.FirstReceivedAt,
		string(t.SourceKind), nullableStringPtr(t.GenerationID),
		t.PayloadVersion, string(t.NormalizedPayload))
	if err != nil {
		return 0, errors.Wrapf(err, "failed to insert raw trade %s", t.BrokerTradeID)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, errors.Wrap(err, "raw trade rows affected")
	}
	outcome := RawTradeInserted
	if n == 0 {
		outcome, err = s.arbitrateRawTradeReplay(ctx, db, accountID, t)
	}
	observation := "stored"
	if outcome == RawTradeCompatibleReplay {
		observation = "replay"
	}
	if err != nil {
		observation = "conflict"
	}
	if obsErr := s.recordRawObservation(ctx, db, t, observation); obsErr != nil {
		return 0, obsErr
	}
	return outcome, err
}

// arbitrateRawTradeReplay арбитрирует повтор по уже сохранённому факту: совместимый — replay,
// несовместимый — conflict (IDENTITY-REQ-009). Raw comparator сравнивает decimal по значению
// (1.0 = 1.00), сохраняя исходное написание первого факта.
func (s *RawTradeStore) arbitrateRawTradeReplay(ctx context.Context, db dbQuerier, accountID string, t *RawTrade) (RawTradeInsertOutcome, error) {
	// Блокировка держит status неизменным до записи conflict evidence в этой транзакции.
	stored, err := rawTradeScan(db.QueryRowContext(ctx,
		`SELECT `+rawTradeColumns+` FROM finam_raw_trades WHERE account_id=$1 AND broker_trade_id=$2 FOR UPDATE`,
		accountID, t.BrokerTradeID))
	if err != nil {
		return 0, err
	}
	left, err := comparableRawPayload(stored.NormalizedPayload)
	if err != nil {
		return 0, err
	}
	right, err := comparableRawPayload(t.NormalizedPayload)
	if err != nil {
		return 0, err
	}
	if stored.Symbol != t.Symbol || stored.Side != t.Side ||
		nullableConflictValue(stored.BrokerOrderID) != nullableConflictValue(t.BrokerOrderID) ||
		!stored.BrokerTransactionAt.Round(time.Microsecond).Equal(t.BrokerTransactionAt.Round(time.Microsecond)) ||
		stored.PayloadVersion != t.PayloadVersion || !stored.Quantity.Equal(t.Quantity) || !stored.Price.Equal(t.Price) || left != right {
		evidence, err := json.Marshal(struct {
			Reason   string          `json:"conflict_reason"`
			Incoming json.RawMessage `json:"incoming_payload"`
		}{Reason: "raw content conflicts with first durable fact", Incoming: t.NormalizedPayload})
		if err != nil {
			return 0, err
		}
		if _, err := s.MarkConflictWithEvidence(ctx, accountID, t.BrokerTradeID, stored.AttributionStatus, evidence); err != nil {
			return 0, err
		}
		details := []types.ContentConflictDetail{{Field: "raw_content", StoredValue: "original evidence", IncomingValue: "conflicting evidence"}}
		if !stored.Price.Equal(t.Price) {
			details = append(details, types.ContentConflictDetail{Field: "price", StoredValue: stored.Price.String(), IncomingValue: t.Price.String()})
		}
		if !stored.Quantity.Equal(t.Quantity) {
			details = append(details, types.ContentConflictDetail{Field: "quantity", StoredValue: stored.Quantity.String(), IncomingValue: t.Quantity.String()})
		}
		return 0, &types.ContentConflictError{Entity: "raw trade", Mismatches: details}
	}
	return RawTradeCompatibleReplay, nil
}

// rawNumericColumn не заменяет invalid evidence нулём в typed хранилище.
func rawNumericColumn(t *RawTrade, price bool) interface{} {
	var envelope struct {
		RawNumbers *events.RawTradeNumbers `json:"raw_numbers"`
	}
	if json.Unmarshal(t.NormalizedPayload, &envelope) == nil && envelope.RawNumbers != nil {
		number := envelope.RawNumbers.Quantity
		if price {
			number = envelope.RawNumbers.Price
		}
		value, err := number.Decimal()
		if err != nil {
			return nil
		}
		return value
	}
	if price {
		return t.Price
	}
	return t.Quantity
}

func comparableRawPayload(raw json.RawMessage) (string, error) {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", err
	}
	// Причина validation — derived диагностика, не часть неизменного broker content.
	delete(payload, "numeric_error")
	if data, ok := payload["raw_numbers"]; ok {
		var numbers events.RawTradeNumbers
		if err := json.Unmarshal(data, &numbers); err != nil {
			return "", err
		}
		for _, number := range []*events.RawTradeNumber{&numbers.Price, &numbers.Quantity} {
			if value, err := number.Decimal(); err == nil {
				number.Text = value.String()
			}
		}
		data, err := json.Marshal(numbers)
		if err != nil {
			return "", err
		}
		payload["raw_numbers"] = data
		delete(payload, "price")
		delete(payload, "size")
	}
	encoded, err := json.Marshal(payload)
	return string(encoded), err
}

// GetRawTrade возвращает сохранённый факт по identity; не найден — ошибка вокруг types.ErrNotFound.
func (s *RawTradeStore) GetRawTrade(ctx context.Context, accountID, brokerTradeID string) (*RawTrade, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if brokerTradeID == "" {
		return nil, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "broker_trade_id must not be empty"}
	}
	row := s.getDB(ctx).QueryRowContext(ctx,
		`SELECT `+rawTradeColumns+` FROM finam_raw_trades WHERE account_id=$1 AND broker_trade_id=$2`,
		accountID, brokerTradeID)
	t, err := rawTradeScan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.Wrapf(types.ErrNotFound, "raw trade %s", brokerTradeID)
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get raw trade %s", brokerTradeID)
	}
	return t, nil
}

// GetRawTradesByAccount возвращает raw-факты счёта (account-scoped чтение, AC-EDGE-003),
// упорядоченные по first_received_at (возраст quarantine считается от первого durable intake,
// REQ-009). Опциональный фильтр attribution_status — для чтения quarantine (unresolved/conflict).
func (s *RawTradeStore) GetRawTradesByAccount(ctx context.Context, accountID string, filter RawTradeFilter) ([]*RawTrade, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if filter.ForResolution {
		return s.claimRawResolutionBatch(ctx, accountID, filter.Limit)
	}
	sb := squirrel.Select(rawTradeColumns).
		From("finam_raw_trades").
		Where(squirrel.Eq{"account_id": accountID}).
		OrderBy("first_received_at ASC", "id ASC")
	if filter.AttributionStatus != nil {
		sb = sb.Where(squirrel.Eq{"attribution_status": string(*filter.AttributionStatus)})
	}
	if filter.Limit > 0 {
		sb = sb.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		sb = sb.Offset(uint64(filter.Offset))
	}
	query, args, err := sb.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "build raw trades query")
	}
	rows, err := s.getDB(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get raw trades for account %s", accountID)
	}
	defer rows.Close()

	var out []*RawTrade
	for rows.Next() {
		t, err := rawTradeScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan raw trade")
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// RawQuarantineStatus — агрегат quarantine счёта по attribution-статусу (t-53 phase-4 task-4.1,
// REQ-009/010): число фактов и момент первого durable intake старейшего факта статуса (возраст
// считается от first_received_at; replay/resolver retry его не сбрасывают, CON-004). Читается
// отчётом/метриками (pull из store, по образцу DB-коллекторов monitoring); broker IDs в агрегат
// не входят (CON-008, OBS-REQ-001).
type RawQuarantineStatus struct {
	Status                RawAttributionStatus
	Count                 int64
	OldestFirstReceivedAt *time.Time
}

// QuarantineSummary возвращает агрегат unresolved/conflict-фактов счёта (account-scoped чтение,
// CON-008): по каждому quarantine-статусу — количество фактов и first_received_at старейшего.
// Используется gauge-коллектором quarantine (trading_raw_quarantine_*) и отчётом оператора.
func (s *RawTradeStore) QuarantineSummary(ctx context.Context, accountID string) ([]RawQuarantineStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	rows, err := s.getDB(ctx).QueryContext(ctx, `
		SELECT attribution_status, count(*), min(first_received_at)
		FROM finam_raw_trades
		WHERE account_id=$1 AND attribution_status IN ($2, $3)
		GROUP BY attribution_status`,
		accountID, string(RawAttributionUnresolved), string(RawAttributionConflict))
	if err != nil {
		return nil, errors.Wrapf(err, "failed to aggregate raw trade quarantine for account %s", accountID)
	}
	defer rows.Close()

	var out []RawQuarantineStatus
	for rows.Next() {
		var status RawAttributionStatus
		var count int64
		var oldest sql.NullTime
		if err := rows.Scan(&status, &count, &oldest); err != nil {
			return nil, errors.Wrap(err, "scan raw trade quarantine summary")
		}
		st := RawQuarantineStatus{Status: status, Count: count}
		if oldest.Valid {
			t := oldest.Time
			st.OldestFirstReceivedAt = &t
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// MarkAttributed — атомарный CAS-переход unresolved/… → attributed (REQ-004, REQ-015).
func (s *RawTradeStore) MarkAttributed(ctx context.Context, accountID, brokerTradeID string, expected RawAttributionStatus) (*RawTrade, error) {
	return s.transitionAttributionStatus(ctx, accountID, brokerTradeID, expected, RawAttributionAttributed)
}

// MarkConflict — атомарный CAS-переход в conflict (противоречивое evidence, REQ-004/REQ-015).
func (s *RawTradeStore) MarkConflict(ctx context.Context, accountID, brokerTradeID string, expected RawAttributionStatus) (*RawTrade, error) {
	return s.transitionAttributionStatus(ctx, accountID, brokerTradeID, expected, RawAttributionConflict)
}

// MarkExternal — атомарный CAS-переход в external; external устанавливается только после
// авторитетного evidence или сохранённого disposition (REQ-011) — применение disposition на пути
// phase-3.
func (s *RawTradeStore) MarkExternal(ctx context.Context, accountID, brokerTradeID string, expected RawAttributionStatus) (*RawTrade, error) {
	return s.transitionAttributionStatus(ctx, accountID, brokerTradeID, expected, RawAttributionExternal)
}

// transitionAttributionStatus выполняет атомарный CAS-переход статуса в account/trade scope
// (REQ-015, CON-002) через единый путь phase-3 (task-3.1): каждый переход статуса атомарен с записью
// строки истории переходов (finam_raw_trade_attribution_history, evidence=NULL для легаси-вызовов
// без evidence — REQ-009: история пишется при каждом изменении статуса). Обновляются только
// attribution_status/updated_at; first_received_at не изменяется guarded store API (REQ-009/CON-004).
// Проигравший конкурент не применяет свой переход, а получает *AttributionStatusConflictError с
// текущим (победившим) статусом и перечитывает сохранённый результат через возвращаемый факт.
func (s *RawTradeStore) transitionAttributionStatus(ctx context.Context, accountID, brokerTradeID string, expected, next RawAttributionStatus) (*RawTrade, error) {
	return s.transitionAttributionStatusWithHistory(ctx, accountID, brokerTradeID, expected, next, nil)
}

// Каждое наблюдение сохраняет provenance попытки, даже при совместимом replay.
func (s *RawTradeStore) recordRawObservation(ctx context.Context, db dbQuerier, t *RawTrade, outcome string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, `INSERT INTO finam_raw_trade_observations
 (account_id, broker_trade_id, source_kind, generation_id, outcome, payload)
 VALUES ($1,$2,$3,$4,$5,$6)`, t.AccountID, t.BrokerTradeID, t.SourceKind,
		nullableStringPtr(t.GenerationID), outcome, string(t.NormalizedPayload))
	return errors.Wrap(err, "record raw trade observation")
}

// Durable round-robin: старейшие попытки выбираются раньше новых, в том числе после restart.
func (s *RawTradeStore) claimRawResolutionBatch(ctx context.Context, accountID string, limit int) ([]*RawTrade, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.getDB(ctx).QueryContext(ctx, `WITH candidates AS (
 SELECT id FROM finam_raw_trades WHERE account_id=$1 AND attribution_status='unresolved'
 ORDER BY last_resolution_attempt_at ASC NULLS FIRST, first_received_at, id
 LIMIT $2 FOR UPDATE SKIP LOCKED
 ), touched AS (
 UPDATE finam_raw_trades SET last_resolution_attempt_at=clock_timestamp()
 WHERE id IN (SELECT id FROM candidates) RETURNING `+rawTradeColumns+`)
 SELECT `+rawTradeColumns+` FROM touched ORDER BY first_received_at,id`, accountID, limit)
	if err != nil {
		return nil, errors.Wrap(err, "claim raw resolution batch")
	}
	defer rows.Close()
	facts := make([]*RawTrade, 0, limit)
	for rows.Next() {
		fact, err := rawTradeScan(rows)
		if err != nil {
			return nil, err
		}
		facts = append(facts, fact)
	}
	return facts, rows.Err()
}
