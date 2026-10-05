package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

const (
	t71WorkerEnv       = "T71_PROCESS_WORKER"
	t71RunIDEnv        = "T71_PROCESS_RUN_ID"
	t71PhaseEnv        = "T71_PROCESS_PHASE"
	t71LabelEnv        = "T71_PROCESS_LABEL"
	t71ReadyDirEnv     = "T71_PROCESS_READY_DIR"
	t71ReleaseKeyEnv   = "T71_PROCESS_RELEASE_KEY"
	t71ForceFailureEnv = "T71_PROCESS_FORCE_FAILURE"
	t71NoBarrierEnv    = "T71_PROCESS_NO_BARRIER"
)

// TestT71ProcessIsolationHarness проверяется явно, поскольку запускает отдельные процессы
// и пишет адресные fixtures в подготовленную shared test DB.
func TestT71ProcessIsolationHarness(t *testing.T) {
	if os.Getenv("T71_RUN_PROCESS_HARNESS") != "1" {
		t.Skip("установите T71_RUN_PROCESS_HARNESS=1 для двухпроцессной проверки T-71")
	}
	dsn := testdb.URL(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close T-71 harness database: %v", err)
		}
	})
	require.NoError(t, db.PingContext(ctx))
	reader, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := reader.Close(); err != nil {
			t.Errorf("close independent T-71 reader: %v", err)
		}
	})
	require.NoError(t, reader.PingContext(ctx))

	runID := uuid.NewString()
	sentinelTicker := t71TradeCode(runID, "sentinel", "parent")
	_, err = db.ExecContext(ctx, `INSERT INTO securities (id, trade_code, emitent_full_name, currency)
		VALUES (nextval('securities_id_seq'), $1, $2, 'RUB')`, sentinelTicker, "T71 sentinel "+runID)
	require.NoError(t, err)
	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM securities WHERE trade_code=$1`, sentinelTicker); err != nil {
			t.Errorf("cleanup T-71 sentinel %q: %v", sentinelTicker, err)
		}
	})
	sentinelBefore := t71ReadSecurity(t, ctx, reader, sentinelTicker)
	sentinelAccount := t71AccountID(runID, "sentinel", "parent")
	sentinelPayload := []byte(`{"owner":"sentinel"}`)
	sentinelEvent := &AccountEvent{AccountID: sentinelAccount, Seq: 7, OccurredAt: time.Now().UTC(), Payload: sentinelPayload}
	sentinelSnapshot := &AccountSnapshot{Seq: 7, Equity: decimal.NewFromInt(700), UnrealizedProfit: decimal.Zero, Payload: sentinelPayload, CalculatedAt: sentinelEvent.OccurredAt}
	require.NoError(t, NewAccountEventStore(db).SaveEventAndSnapshot(ctx, sentinelEvent, sentinelSnapshot))
	sentinelAccountBefore := t71ReadAccountSnapshot(t, ctx, reader, sentinelAccount)
	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM account_snapshots WHERE account_id=$1`, sentinelAccount); err != nil {
			t.Errorf("cleanup T-71 sentinel snapshot: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM account_events WHERE account_id=$1`, sentinelAccount); err != nil {
			t.Errorf("cleanup T-71 sentinel events: %v", err)
		}
	})

	readyDir := t.TempDir()
	releaseKey := t71AdvisoryKey(runID)
	control, err := db.Conn(ctx)
	require.NoError(t, err)
	defer func() { require.NoError(t, control.Close()) }()
	var lockResult any
	require.NoError(t, control.QueryRowContext(ctx, `SELECT pg_advisory_lock($1)`, releaseKey).Scan(&lockResult))
	releaseHeld := true
	defer func() {
		if releaseHeld {
			var unlocked bool
			_ = control.QueryRowContext(context.Background(), `SELECT pg_advisory_unlock($1)`, releaseKey).Scan(&unlocked)
		}
	}()

	workers := []*exec.Cmd{
		t71WorkerCommand(ctx, runID, "account", readyDir, releaseKey, true, false),
		t71WorkerCommand(ctx, runID, "global", readyDir, releaseKey, false, false),
	}
	outputs := make([]*strings.Builder, len(workers))
	for i, worker := range workers {
		outputs[i] = &strings.Builder{}
		worker.Stdout, worker.Stderr = outputs[i], outputs[i]
		require.NoError(t, worker.Start())
	}

	ready := false
	var readyCount int
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		readyCount = 0
		for _, label := range []string{"account", "global"} {
			if _, err := os.Stat(filepath.Join(readyDir, label+".ready")); err == nil {
				readyCount++
			}
		}
		if readyCount == 2 {
			ready = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !ready {
		var unlocked bool
		unlockErr := control.QueryRowContext(ctx, `SELECT pg_advisory_unlock($1)`, releaseKey).Scan(&unlocked)
		releaseHeld = false
		workerErrors := make([]string, len(workers))
		for i, worker := range workers {
			workerErrors[i] = fmt.Sprintf("worker %d: %v; output=%s", i, worker.Wait(), outputs[i].String())
		}
		for _, label := range []string{"account", "global"} {
			t71CleanupWorkerScope(t, ctx, db, t71AccountID(runID, "parallel", label), t71TradeCode(runID, "parallel", label))
		}
		t.Fatalf("barrier did not observe both processes: count=%d unlock=%v unlocked=%v; %s",
			readyCount, unlockErr, unlocked, strings.Join(workerErrors, " | "))
	}

	for _, label := range []string{"account", "global"} {
		accountID := t71AccountID(runID, "parallel", label)
		t71RequireAccountFixture(t, ctx, reader, accountID, label)
		t71RequireSecurityFixture(t, ctx, reader, t71TradeCode(runID, "parallel", label), label)
	}
	require.Equal(t, sentinelBefore, t71ReadSecurity(t, ctx, reader, sentinelTicker))
	require.Equal(t, sentinelAccountBefore, t71ReadAccountSnapshot(t, ctx, reader, sentinelAccount))

	var unlocked bool
	require.NoError(t, control.QueryRowContext(ctx, `SELECT pg_advisory_unlock($1)`, releaseKey).Scan(&unlocked))
	require.True(t, unlocked)
	releaseHeld = false

	for i, worker := range workers {
		err := worker.Wait()
		if i == 0 {
			require.Error(t, err, "controlled failure path must fail its test process")
			require.Contains(t, outputs[i].String(), "forced T-71 failure")
		} else {
			require.NoError(t, err, outputs[i].String())
		}
	}
	require.Equal(t, sentinelBefore, t71ReadSecurity(t, ctx, reader, sentinelTicker))
	require.Equal(t, sentinelAccountBefore, t71ReadAccountSnapshot(t, ctx, reader, sentinelAccount))
	for _, label := range []string{"account", "global"} {
		t71RequireAccountFixtureAbsent(t, ctx, reader, t71AccountID(runID, "parallel", label))
		t71RequireSecurityFixtureAbsent(t, ctx, reader, t71TradeCode(runID, "parallel", label))
	}

	for _, label := range []string{"account", "global"} {
		worker := t71WorkerCommand(ctx, runID, label, "", 0, false, true)
		output, err := worker.CombinedOutput()
		require.NoError(t, err, string(output))
		t71RequireAccountFixtureAbsent(t, ctx, reader, t71AccountID(runID, "repeat", label))
		t71RequireSecurityFixtureAbsent(t, ctx, reader, t71TradeCode(runID, "repeat", label))
		require.Equal(t, sentinelBefore, t71ReadSecurity(t, ctx, reader, sentinelTicker))
		require.Equal(t, sentinelAccountBefore, t71ReadAccountSnapshot(t, ctx, reader, sentinelAccount))
	}
}

func t71CleanupWorkerScope(t *testing.T, ctx context.Context, db *sql.DB, accountID, tradeCode string) {
	t.Helper()
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`DELETE FROM account_snapshots WHERE account_id=$1`, []any{accountID}},
		{`DELETE FROM account_events WHERE account_id=$1`, []any{accountID}},
		{`DELETE FROM securities WHERE trade_code=$1`, []any{tradeCode}},
	} {
		if _, err := db.ExecContext(ctx, statement.query, statement.args...); err != nil {
			t.Errorf("fallback cleanup owned T-71 fixture: %v", err)
		}
	}
}

// TestT71ProcessIsolationWorker запускается дочерними test-процессами harness.
func TestT71ProcessIsolationWorker(t *testing.T) {
	if os.Getenv(t71WorkerEnv) != "1" {
		t.Skip("служебный дочерний процесс T-71")
	}
	dsn := testdb.URL(t)
	runID, phase, label := os.Getenv(t71RunIDEnv), os.Getenv(t71PhaseEnv), os.Getenv(t71LabelEnv)
	require.NotEmpty(t, runID)
	require.NotEmpty(t, phase)
	require.NotEmpty(t, label)

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close T-71 worker database: %v", err)
		}
	})
	require.NoError(t, db.Ping())
	ctx := context.Background()
	accountID := t71AccountID(runID, phase, label)
	tradeCode := t71TradeCode(runID, phase, label)
	accountStore, snapshotStore := NewAccountEventStore(db), NewAccountSnapshotStore(db)

	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM account_snapshots WHERE account_id=$1`, accountID); err != nil {
			t.Errorf("cleanup T-71 account snapshot %q: %v", accountID, err)
		}
		if _, err := db.Exec(`DELETE FROM account_events WHERE account_id=$1`, accountID); err != nil {
			t.Errorf("cleanup T-71 account events %q: %v", accountID, err)
		}
		if _, err := db.Exec(`DELETE FROM securities WHERE trade_code=$1`, tradeCode); err != nil {
			t.Errorf("cleanup T-71 security %q: %v", tradeCode, err)
		}
	})

	_, err = db.Exec(`INSERT INTO securities (id, trade_code, emitent_full_name, supertype, instrument_type, instrument_category, currency)
		VALUES (nextval('securities_id_seq'), $1, $2, 'stock', 'share', 'common', 'RUB')`, tradeCode, "T71 "+phase+" "+label)
	require.NoError(t, err)
	now := time.Now().UTC()
	payload := []byte(fmt.Sprintf(`{"owner":%q,"phase":%q}`, label, phase))
	event := &AccountEvent{AccountID: accountID, Seq: 1, OccurredAt: now, Payload: payload}
	snapshot := &AccountSnapshot{Seq: 1, Equity: decimal.NewFromInt(100), UnrealizedProfit: decimal.Zero, Payload: payload, CalculatedAt: now}
	require.NoError(t, accountStore.SaveEventAndSnapshot(ctx, event, snapshot))

	securities, err := NewSecurities(db).FindBy(ctx, SecurityFilter{TradeCode: tradeCode})
	require.NoError(t, err)
	require.Len(t, securities, 1)
	events, err := accountStore.ListEvents(ctx, accountID, 0, 10)
	require.NoError(t, err)
	require.Len(t, events, 1)
	gotSnapshot, err := snapshotStore.GetLatestSnapshot(ctx, accountID)
	require.NoError(t, err)
	require.Equal(t, int64(1), gotSnapshot.Seq)

	if os.Getenv(t71NoBarrierEnv) != "1" {
		t71WaitAtProcessBarrier(t, db, ctx)
	}
	if os.Getenv(t71ForceFailureEnv) == "1" {
		t.Error("forced T-71 failure after fixtures are committed")
	}
}

func t71WaitAtProcessBarrier(t *testing.T, db *sql.DB, ctx context.Context) {
	t.Helper()
	readyDir := os.Getenv(t71ReadyDirEnv)
	require.NotEmpty(t, readyDir)
	releaseKey := t71ParseKey(t, t71ReleaseKeyEnv)
	readyFile := filepath.Join(readyDir, os.Getenv(t71LabelEnv)+".ready")
	require.NoError(t, os.WriteFile(readyFile, []byte(os.Getenv(t71LabelEnv)), 0o600))
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()

	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		var released bool
		require.NoError(t, conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock_shared($1)`, releaseKey).Scan(&released))
		if released {
			var unlocked bool
			require.NoError(t, conn.QueryRowContext(ctx, `SELECT pg_advisory_unlock_shared($1)`, releaseKey).Scan(&unlocked))
			require.True(t, unlocked)
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("timeout waiting for T-71 reader to release process barrier")
}

func t71WorkerCommand(ctx context.Context, runID, label, readyDir string, releaseKey int64, forceFailure, noBarrier bool) *exec.Cmd {
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestT71ProcessIsolationWorker$", "-test.count=1")
	phase := "parallel"
	if noBarrier {
		phase = "repeat"
	}
	env := make([]string, 0, len(os.Environ())+8)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "T71_PROCESS_") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, t71WorkerEnv+"=1", t71RunIDEnv+"="+runID, t71PhaseEnv+"="+phase, t71LabelEnv+"="+label)
	if readyDir != "" {
		env = append(env, t71ReadyDirEnv+"="+readyDir, t71ReleaseKeyEnv+"="+fmt.Sprint(releaseKey))
	}
	if forceFailure {
		env = append(env, t71ForceFailureEnv+"=1")
	}
	if noBarrier {
		env = append(env, t71NoBarrierEnv+"=1")
	}
	cmd.Env = env
	return cmd
}

func t71AccountID(runID, phase, label string) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(runID+"/"+phase+"/"+label)).String()
}

func t71TradeCode(runID, phase, label string) string {
	sum := sha256.Sum256([]byte(runID + "/" + phase + "/" + label))
	return "T71" + strings.ToUpper(hex.EncodeToString(sum[:4]))
}

func t71AdvisoryKey(runID string) int64 {
	sum := sha256.Sum256([]byte(runID))
	return int64(200_000_000) + int64(uint32(sum[0])<<16|uint32(sum[1])<<8|uint32(sum[2]))%100_000_000
}

func t71ParseKey(t *testing.T, name string) int64 {
	t.Helper()
	key, err := strconv.ParseInt(os.Getenv(name), 10, 64)
	require.NoError(t, err)
	return key
}

type t71SecuritySnapshot struct {
	id       int64
	fullName string
}

func t71ReadSecurity(t *testing.T, ctx context.Context, db *sql.DB, ticker string) t71SecuritySnapshot {
	t.Helper()
	var snapshot t71SecuritySnapshot
	require.NoError(t, db.QueryRowContext(ctx, `SELECT id, emitent_full_name FROM securities WHERE trade_code=$1`, ticker).Scan(&snapshot.id, &snapshot.fullName))
	return snapshot
}

func t71RequireSecurityFixture(t *testing.T, ctx context.Context, db *sql.DB, ticker, owner string) {
	t.Helper()
	snapshot := t71ReadSecurity(t, ctx, db, ticker)
	require.NotZero(t, snapshot.id)
	require.Contains(t, snapshot.fullName, owner)
}

func t71RequireSecurityFixtureAbsent(t *testing.T, ctx context.Context, db *sql.DB, ticker string) {
	t.Helper()
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM securities WHERE trade_code=$1`, ticker).Scan(&count))
	require.Zero(t, count)
}

func t71RequireAccountFixture(t *testing.T, ctx context.Context, db *sql.DB, accountID, owner string) {
	t.Helper()
	var seq int64
	var payload string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT seq, payload::text FROM account_events WHERE account_id=$1`, accountID).Scan(&seq, &payload))
	require.Equal(t, int64(1), seq)
	require.Contains(t, payload, owner)
	var eventID int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT event_id FROM account_snapshots WHERE account_id=$1`, accountID).Scan(&eventID))
	var storedID int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT id FROM account_events WHERE account_id=$1`, accountID).Scan(&storedID))
	require.Equal(t, storedID, eventID)
}

func t71RequireAccountFixtureAbsent(t *testing.T, ctx context.Context, db *sql.DB, accountID string) {
	t.Helper()
	for _, table := range []string{"account_snapshots", "account_events"} {
		var count int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE account_id=$1`, accountID).Scan(&count))
		require.Zero(t, count, "leftover T-71 fixture in %s", table)
	}
}

type t71AccountSnapshot struct {
	seq             int64
	snapshotEventID int64
	snapshotPayload string
	eventSeq        int64
	eventPayload    string
}

func t71ReadAccountSnapshot(t *testing.T, ctx context.Context, db *sql.DB, accountID string) t71AccountSnapshot {
	t.Helper()
	var snapshot t71AccountSnapshot
	require.NoError(t, db.QueryRowContext(ctx, `SELECT s.seq,s.event_id,s.payload::text,e.seq,e.payload::text
		FROM account_snapshots s JOIN account_events e ON e.id=s.event_id WHERE s.account_id=$1`, accountID).Scan(
		&snapshot.seq, &snapshot.snapshotEventID, &snapshot.snapshotPayload, &snapshot.eventSeq, &snapshot.eventPayload))
	return snapshot
}
