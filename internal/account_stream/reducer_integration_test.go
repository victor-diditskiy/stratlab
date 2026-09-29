package account_stream

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

// Интеграционный тест редуктора с реальным store (t-35, phase-5, task-5.1; AC-HAPPY.2/4/7).
// Запуск: TEST_DATABASE_URL, миграции 20260926000001/02 применены.

// setupReducerTestDB подключается к тестовой БД и чистит только таблицы счёта.
func setupReducerTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := testdb.URL(t)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	cleanup := func() {
		_, _ = db.Exec("DELETE FROM account_snapshots")
		_, _ = db.Exec("DELETE FROM account_events")
		db.Close()
	}
	return db, cleanup
}

// TestReducerIntegration_StorePersistsAndHydrates — событие пишется в БД, снепшот == последнее событие
// (AC-HAPPY.4); после «рестарта» новый редуктор гидрирует seq и дедуплицирует идентичный кадр, изменённый
// пишется с seq=MAX+1 (AC-HAPPY.7).
func TestReducerIntegration_StorePersistsAndHydrates(t *testing.T) {
	db, cleanup := setupReducerTestDB(t)
	defer cleanup()
	ctx := context.Background()
	evStore := store.NewAccountEventStore(db)
	snapStore := store.NewAccountSnapshotStore(db)

	// Первый «процесс»: пишем одно событие seq=1.
	r := NewAccountReducer("acc-int", evStore, snapStore)
	r.Start()
	r.SendAccountState(ctx, frame("1000"))
	require.Eventually(t, func() bool { return len(mustList(t, ctx, evStore, "acc-int")) == 1 }, time.Second, 5*time.Millisecond)
	events1 := mustList(t, ctx, evStore, "acc-int")
	assert.Equal(t, int64(1), events1[0].Seq)

	snap, err := snapStore.GetLatestSnapshot(ctx, "acc-int")
	require.NoError(t, err)
	require.NotNil(t, snap)
	assert.Equal(t, int64(1), snap.Seq, "снепшот — чекпоинт последнего события (AC-HAPPY.4)")
	assert.Equal(t, string(events1[0].Payload), string(snap.Payload), "снепшот.payload == payload события")

	r.Stop()

	// Второй «процесс» (рестарт): гидрируется lastSeq=1, lastState из снепшота.
	r2 := NewAccountReducer("acc-int", evStore, snapStore)
	r2.Start()
	defer r2.Stop()

	r2.SendAccountState(ctx, frame("1000")) // идентичен гидрированному lastState → пропуск
	time.Sleep(50 * time.Millisecond)
	assert.Len(t, mustList(t, ctx, evStore, "acc-int"), 1, "идентичный кадр после рестарта не дублируется (AC-HAPPY.7)")

	r2.SendAccountState(ctx, frame("1500")) // изменение → seq = 2
	require.Eventually(t, func() bool { return len(mustList(t, ctx, evStore, "acc-int")) == 2 }, time.Second, 5*time.Millisecond)
	events2 := mustList(t, ctx, evStore, "acc-int")
	assert.Equal(t, int64(2), events2[1].Seq, "seq = MAX+1 после рестарта")

	snap2, err := snapStore.GetLatestSnapshot(ctx, "acc-int")
	require.NoError(t, err)
	assert.Equal(t, int64(2), snap2.Seq)
	assert.Equal(t, string(events2[1].Payload), string(snap2.Payload))
}

func mustList(t *testing.T, ctx context.Context, es *store.AccountEventStore, acc string) []*store.AccountEvent {
	t.Helper()
	evs, err := es.ListEvents(ctx, acc, 0, 100)
	require.NoError(t, err)
	return evs
}
