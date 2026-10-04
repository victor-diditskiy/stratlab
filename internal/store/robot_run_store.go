package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// ErrLeaseHeld — живой run'а робота уже принадлежит другому рантайму (T-28, req 1/8).
// НЕ оборачивается через pkg/errors.Wrap вверх по стеку — errors.As должен доставать pq.Error 23505.
var ErrLeaseHeld = errors.New("run lease is held by another instance")

// RobotRunStore — репозиторий запусков робота (R2)
type RobotRunStore struct {
	db *sql.DB
}

// NewRobotRunStore создаёт RobotRunStore
func NewRobotRunStore(db *sql.DB) *RobotRunStore {
	return &RobotRunStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста
func (s *RobotRunStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

const robotRunColumns = "id, robot_id, status, started_at, finished_at, exit_reason, initial_balance, final_balance, pnl, error_message, metadata, owner_instance, lease_until, created_at"

// robotRunScan сканирует строку в RobotRun
func robotRunScan(scanner interface{ Scan(...interface{}) error }) (*RobotRun, error) {
	var r RobotRun
	var metadata []byte
	err := scanner.Scan(
		&r.ID, &r.RobotID, &r.Status, &r.StartedAt, &r.FinishedAt, &r.ExitReason,
		&r.InitialBalance, &r.FinalBalance, &r.Pnl, &r.ErrorMessage, &metadata,
		&r.OwnerInstance, &r.LeaseUntil, &r.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	r.Metadata = metadata
	return &r, nil
}

// AcquireRun атомарно захватывает lease на нового живого run'а робота (T-28, req 1/5/9).
// Три шага в ОДНОЙ транзакции:
//  1. per-robot зачистка живых run'ов с истёкшим lease (lease_until IS NULL OR lease_until < now())
//     — take-over мёртвого владельца и legacy NULL-lease (AC-EDGE.1/2), часы БД (req 5);
//  2. INSERT нового run'а: lease = now() + make_interval(secs => TTL), либо (NULL, NULL) при
//     leaseTTL <= 0 (режим lease-off, req 9);
//  3. RETURNING id.
//
// При unique_violation (23505) два живых run'а одного робота невозможны — возвращается ErrLeaseHeld
// (owner-guard на уровне индекса, req 1/8).
func (s *RobotRunStore) AcquireRun(ctx context.Context, accountID, robotID, ownerInstance string, leaseTTL time.Duration, startedAt time.Time) (*RobotRun, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, errors.Wrap(err, "failed to begin run acquisition")
	}
	defer func() { _ = tx.Rollback() }()

	tctx := WithTx(ctx, tx)
	if err := lockRobotScope(tctx, tx, accountID, robotID); err != nil {
		return nil, err
	}

	// Шаг 1: зачистка живых run'ов с истёкшим/отсутствующим lease для этого робота.
	if _, err := s.getDB(tctx).ExecContext(tctx, `
		UPDATE robot_runs
		SET status = $1, exit_reason = $2, finished_at = now()
		WHERE robot_id = $3 AND status IN ($4, $5)
		  AND (lease_until IS NULL OR lease_until < now())`,
		string(RobotRunCrashed), "lease_expired", robotID,
		string(RobotRunStarted), string(RobotRunRunning),
	); err != nil {
		return nil, errors.Wrapf(err, "failed to clear stale lease for robot %s", robotID)
	}

	// Шаг 2: INSERT нового run'а с lease.
	run := &RobotRun{RobotID: robotID, Status: RobotRunStarted, StartedAt: startedAt}
	if leaseTTL > 0 {
		row := s.getDB(tctx).QueryRowContext(tctx, `
			INSERT INTO robot_runs (robot_id, status, started_at, owner_instance, lease_until, metadata)
			VALUES ($1, $2, $3, $4, now() + make_interval(secs => $5), $6)
			RETURNING id`,
			robotID, string(RobotRunStarted), startedAt, ownerInstance,
			leaseTTL.Seconds(), jsonbParam(run.Metadata),
		)
		if err := row.Scan(&run.ID); err != nil {
			return nil, leaseConflictOr(errors.Wrapf(err, "failed to acquire run for robot %s", robotID))
		}
	} else {
		// lease-off: (NULL, NULL) — единый путь кода, разница только в данных (req 9, AC-HAPPY.9).
		row := s.getDB(tctx).QueryRowContext(tctx, `
			INSERT INTO robot_runs (robot_id, status, started_at, owner_instance, lease_until, metadata)
			VALUES ($1, $2, $3, NULL, NULL, $4)
			RETURNING id`,
			robotID, string(RobotRunStarted), startedAt, jsonbParam(run.Metadata),
		)
		if err := row.Scan(&run.ID); err != nil {
			return nil, leaseConflictOr(errors.Wrapf(err, "failed to acquire run for robot %s", robotID))
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, errors.Wrap(err, "failed to commit run acquisition")
	}
	return run, nil
}

// leaseConflictOr возвращает ErrLeaseHeld при unique_violation 23505 (конкурентный захват тем же
// роботом), иначе исходную ошибку. 23505 достаётся через errors.As по pq.Error (req 1/8).
func leaseConflictOr(err error) error {
	var pqe *pq.Error
	if errors.As(err, &pqe) && pqe.Code == "23505" {
		return ErrLeaseHeld
	}
	return err
}

// GetRunByID возвращает запуск по id; nil если не найден.
func (s *RobotRunStore) GetRunByID(ctx context.Context, accountID, id string) (*RobotRun, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT rr.id, rr.robot_id, rr.status, rr.started_at, rr.finished_at,
		rr.exit_reason, rr.initial_balance, rr.final_balance, rr.pnl, rr.error_message, rr.metadata,
		rr.owner_instance, rr.lease_until, rr.created_at
		FROM robot_runs rr JOIN robots r ON r.id = rr.robot_id WHERE r.account_id = $1 AND rr.id = $2`, accountID, id)
	run, err := robotRunScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get robot run by id %s", id)
	}
	return run, nil
}

// AmIOwner возвращает true, только если существует живой run с id, принадлежащий ownerInstance и
// имеющий валидный lease (t-30 req 3, AC-HAPPY.3 / AC-EDGE.2/3). Чистое чтение (EXISTS), без мутаций.
// lease_until IS NULL валиден — режим lease-off для одноинстансных прогонов (AC-EDGE.10).
// Сбой запроса → (false, wrapped err) — вызыватель трактует консервативно (AC-ERR.5).
func (s *RobotRunStore) AmIOwner(ctx context.Context, accountID, id, ownerInstance string) (bool, error) {
	if err := validateAccountID(accountID); err != nil {
		return false, err
	}
	db := s.getDB(ctx)

	var ok bool
	err := db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM robot_runs
			WHERE id = $1 AND owner_instance = $2
			  AND status IN ($3, $4)
			  AND (lease_until IS NULL OR lease_until > now())
			  AND EXISTS (SELECT 1 FROM robots r WHERE r.id = robot_runs.robot_id AND r.account_id = $5)
		)`,
		id, ownerInstance, string(RobotRunStarted), string(RobotRunRunning), accountID,
	).Scan(&ok)
	if err != nil {
		return false, errors.Wrapf(err, "failed to check ownership of robot run %s", id)
	}
	return ok, nil
}

// MarkRunRunningGuarded переводит запуск робота в статус running только если он по-прежнему
// принадлежит текущему владельцу lease (owner-guard, T-28 req 7, AC-HAPPY.4/AC-EDGE.7).
// 0 обновлённых строк → (false, nil) — защита от «воскресения» run'а, зачищенного соседом или
// перезахваченного другим владельцем; не ошибка.
func (s *RobotRunStore) MarkRunRunningGuarded(ctx context.Context, accountID, id, ownerInstance string) (bool, error) {
	if err := validateAccountID(accountID); err != nil {
		return false, err
	}
	db := s.getDB(ctx)

	res, err := db.ExecContext(ctx, `
		UPDATE robot_runs
		SET status = $1
		WHERE id = $2 AND owner_instance = $3 AND status = $4
		  AND EXISTS (SELECT 1 FROM robots r WHERE r.id = robot_runs.robot_id AND r.account_id = $5)`,
		string(RobotRunRunning), id, ownerInstance, string(RobotRunStarted), accountID,
	)
	if err != nil {
		return false, errors.Wrapf(err, "failed to mark robot run %s running", id)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// RenewLeases продлевает lease селективно по id (heartbeat своих активных run'ов, T-28 req 6).
// Возвращает id продлённых run'ов (RETURNING id). Продлевается только живой и принадлежащий
// текущему владельцу run — чужие/зачищенные строки не обновляются и в результат не попадают
// (владелец по ним прекратит считаться owner'ом, AC-HAPPY.2/6).
func (s *RobotRunStore) RenewLeases(ctx context.Context, accountID string, ids []string, ownerInstance string, leaseTTL time.Duration) ([]string, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	db := s.getDB(ctx)

	ph := make([]string, len(ids))
	args := make([]interface{}, 0, len(ids)+3)
	for i, id := range ids {
		ph[i] = fmt.Sprintf("$%d", i+1)
		args = append(args, id)
	}
	ownerPh := fmt.Sprintf("$%d", len(ids)+1)
	ttlPh := fmt.Sprintf("$%d", len(ids)+2)
	accountPh := fmt.Sprintf("$%d", len(ids)+3)
	args = append(args, ownerInstance, leaseTTL.Seconds(), accountID)

	query := fmt.Sprintf(`
		UPDATE robot_runs
		SET lease_until = now() + make_interval(secs => %s)
		WHERE id IN (%s) AND owner_instance = %s AND status IN ('started','running')
		  AND EXISTS (SELECT 1 FROM robots r WHERE r.id = robot_runs.robot_id AND r.account_id = %s)
		RETURNING id`,
		ttlPh, strings.Join(ph, ","), ownerPh, accountPh,
	)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to renew robot run leases")
	}
	defer rows.Close()

	var renewed []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Wrap(err, "failed to scan renewed run id")
		}
		renewed = append(renewed, id)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to iterate renewed run ids")
	}
	return renewed, nil
}

// SweepExpiredLeases глобально зачищает живые run'ы с ИСТЁКШИМ СРОКОМ lease (stuck-sweep, T-28 req 3).
// Возвращает число зачищенных run'ов. Условие — только просроченные lease (lease_until IS NOT NULL
// AND lease_until < now()).
//
// NULL-lease живые run'ы глобальным sweep'ом НЕ зачищаются осознанно: после прогона миграции
// единственный источник NULL-lease — lease-off режим (тесты/бэктесты, InstanceID=""), где
// heartbeat/sweep не исполняются. Зачистка таких run'ов продом убила бы живых lease-off соседей
// на общей БД. Их восстановление — per-robot шагом 1 AcquireRun (lease_until IS NULL OR < now());
// legacy NULL-lease зомби до миграции закрываются pre-clean'ом (pre_lease_cleanup).
func (s *RobotRunStore) SweepExpiredLeases(ctx context.Context, accountID string) (int64, error) {
	if err := validateAccountID(accountID); err != nil {
		return 0, err
	}
	db := s.getDB(ctx)

	res, err := db.ExecContext(ctx, `
		UPDATE robot_runs
		SET status = $1, exit_reason = $2, finished_at = now()
		WHERE status IN ($3, $4) AND lease_until IS NOT NULL AND lease_until < now()
		  AND EXISTS (SELECT 1 FROM robots r WHERE r.id = robot_runs.robot_id AND r.account_id = $5)`,
		string(RobotRunCrashed), "lease_expired",
		string(RobotRunStarted), string(RobotRunRunning), accountID,
	)
	if err != nil {
		return 0, errors.Wrap(err, "failed to sweep expired robot run leases")
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// FinishRun завершает запуск: финальный статус, причину/ошибку, время завершения (R2.3, AC-HAPPY.5/6).
// lease_until сбрасывается в NULL (владелец релизит lease), owner_instance СОХРАНЯЕТСЯ — видимость
// «кто держал робота» в истории (T-28 req 4).
func (s *RobotRunStore) FinishRun(ctx context.Context, accountID, id string, status RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE robot_runs
		SET status = $1, exit_reason = $2, error_message = $3, finished_at = $4, lease_until = NULL
		WHERE id = $5 AND EXISTS (SELECT 1 FROM robots r WHERE r.id = robot_runs.robot_id AND r.account_id = $6)`,
		string(status), exitReason, errorMessage, finishedAt, id, accountID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to finish robot run %s", id)
	}
	return nil
}

// CountByStatus возвращает количество запусков с указанным статусом.
// Если robotID не пуст — только для этого робота; иначе глобально.
func (s *RobotRunStore) CountByStatus(ctx context.Context, accountID, robotID string, status RobotRunStatus) (int64, error) {
	if err := validateAccountID(accountID); err != nil {
		return 0, err
	}
	db := s.getDB(ctx)

	var n int64
	var err error
	if robotID != "" {
		err = db.QueryRowContext(ctx,
			`SELECT count(*) FROM robot_runs rr JOIN robots r ON r.id = rr.robot_id WHERE r.account_id = $1 AND rr.robot_id = $2 AND rr.status = $3`,
			accountID, robotID, string(status),
		).Scan(&n)
	} else {
		err = db.QueryRowContext(ctx,
			`SELECT count(*) FROM robot_runs rr JOIN robots r ON r.id = rr.robot_id WHERE r.account_id = $1 AND rr.status = $2`,
			accountID, string(status),
		).Scan(&n)
	}
	if err != nil {
		return 0, errors.Wrapf(err, "failed to count robot runs by status %s", status)
	}
	return n, nil
}

// SetRunBalance записывает доступные значения баланса/PnL запуска (на реальном пути NULL).
func (s *RobotRunStore) SetRunBalance(ctx context.Context, accountID, id string, initialBalance, finalBalance, pnl interface{}) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE robot_runs SET initial_balance = $1, final_balance = $2, pnl = $3 WHERE id = $4
		  AND EXISTS (SELECT 1 FROM robots r WHERE r.id = robot_runs.robot_id AND r.account_id = $5)`,
		initialBalance, finalBalance, pnl, id, accountID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to set balance for robot run %s", id)
	}
	return nil
}
