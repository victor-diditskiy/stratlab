package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

// assertJSONEqual сравнивает два payload JSONB семантически: Postgres канонизирует формат (пробелы/
// порядок ключей не сохраняются), поэтому байтовое равенство прочитанного JSONB неприменимо. Канон
// среза — JSON-структура (require 12: payload JSONB).
func assertJSONEqual(t *testing.T, a, b []byte) {
	t.Helper()
	var va, vb interface{}
	require.NoError(t, json.Unmarshal(a, &va), "невалидный JSON payload (a)")
	require.NoError(t, json.Unmarshal(b, &vb), "невалидный JSON payload (b)")
	assert.Equal(t, va, vb)
}

// Интеграционные тесты account-streaming в store (spec/t-35, phase-1, task-1.3; require 12–14).
// Запуск: нужен TEST_DATABASE_URL (как robot_infra_store_test.go), таблицы применены goose-миграцией
// 20260926000001/02. Проверяют: одна транзакция event+snapshot (AC-HAPPY.2/AC-ERR.2), согласованность
// снепшота с последним событием (AC-HAPPY.4), ListEvents/Replay (AC-HAPPY.6), MaxSeq, self-heal ребилд
// из MAX(seq) (AC-EDGE.4).

// setupAccountTestDB подключается к общей test DB и очищает только уникальный account fixture.
func setupAccountTestDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := testdb.URL(t)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")
	require.NoError(t, db.Ping(), "Failed to ping test database")
	accountID := testAccountID(t)
	cleanup := func() {
		if _, err := db.Exec("DELETE FROM account_snapshots WHERE account_id=$1", accountID); err != nil {
			t.Errorf("cleanup account snapshots: %v", err)
		}
		if _, err := db.Exec("DELETE FROM account_events WHERE account_id=$1", accountID); err != nil {
			t.Errorf("cleanup account events: %v", err)
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	}
	t.Cleanup(cleanup)
	return db, func() {}
}

// newAccountEvent строит событие счёта для теста.
func newAccountEvent(t *testing.T, seq int64, equity, unrealized string, occurred time.Time) (*AccountEvent, *AccountSnapshot) {
	t.Helper()
	payload := []byte(`{"eq":"` + equity + `","up":"` + unrealized + `"}`)
	eq, _ := decimal.NewFromString(equity)
	up, _ := decimal.NewFromString(unrealized)
	ev := &AccountEvent{AccountID: testAccountID(t), Seq: seq, OccurredAt: occurred, Payload: payload}
	snap := &AccountSnapshot{Seq: seq, Equity: eq, UnrealizedProfit: up, Payload: payload, CalculatedAt: occurred}
	return ev, snap
}

// TestAccountEventStore_SaveEventAndSnapshotAtomic — событие и снепшот пишутся одной транзакцией:
// после успешного вызова есть ровно одно событие и совпадающий снепшот (AC-HAPPY.2/AC-HAPPY.4).
func TestAccountEventStore_SaveEventAndSnapshotAtomic(t *testing.T) {
	db, cleanup := setupAccountTestDB(t)
	defer cleanup()
	ctx := context.Background()
	evStore := NewAccountEventStore(db)
	snapStore := NewAccountSnapshotStore(db)

	now := time.Now().UTC()
	ev, snap := newAccountEvent(t, 1, "1000.5", "10.25", now)
	require.NoError(t, evStore.SaveEventAndSnapshot(ctx, ev, snap))
	require.NotZero(t, ev.ID, "событие получило id из RETURNING")
	require.Equal(t, ev.ID, snap.EventID)

	events, err := evStore.ListEvents(ctx, testAccountID(t), 0, 100)
	require.NoError(t, err)
	require.Len(t, events, 1, "ровно одно событие")
	assert.Equal(t, int64(1), events[0].Seq)

	got, err := snapStore.GetLatestSnapshot(ctx, testAccountID(t))
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(1), got.Seq)
	// Снепшот.payload == payload последнего события (AC-HAPPY.4). Поскольку в тесте payload —
	// статичный валидный JSON, семантическое сравнение подтверждает инвариант.
	assertJSONEqual(t, ev.Payload, got.Payload)
	assert.Equal(t, ev.ID, got.EventID)
}

// TestAccountEventStore_GetLatestSnapshotRebuild — при потере снепшота (удалён), но наличии событий,
// GetLatestSnapshot делает self-heal ребилд из последнего события (MAX(seq)) без полного реплея (AC-EDGE.4).
func TestAccountEventStore_GetLatestSnapshotRebuild(t *testing.T) {
	db, cleanup := setupAccountTestDB(t)
	defer cleanup()
	ctx := context.Background()
	evStore := NewAccountEventStore(db)
	snapStore := NewAccountSnapshotStore(db)

	now := time.Now().UTC()
	for seq := int64(1); seq <= 3; seq++ {
		ev, snap := newAccountEvent(t, seq, "1000", "1", now.Add(time.Duration(seq)*time.Second))
		require.NoError(t, evStore.SaveEventAndSnapshot(ctx, ev, snap))
	}

	// Потеря снепшота: удаляем строку снепшота, но оставляем события.
	_, err := db.ExecContext(ctx, "DELETE FROM account_snapshots WHERE account_id=$1", testAccountID(t))
	require.NoError(t, err)

	// GetLatestSnapshot делает ребилд и возвращает снепшот последнего события.
	got, err := snapStore.GetLatestSnapshot(ctx, testAccountID(t))
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(3), got.Seq, "ребилд от последнего события (MAX(seq)=3)")
	assertJSONEqual(t, []byte(`{"eq":"1000","up":"1"}`), got.Payload)
	assert.WithinDuration(t, now.Add(3*time.Second), got.CalculatedAt, time.Microsecond,
		"self-heal сохраняет OccurredAt исходного кадра, а не время восстановления")

	// Повторный вызов — теперь снепшот персистирован (idempotentная вставка было уже). Убеждаемся, что
	// снепшот на месте после ребилда.
	_, err = db.ExecContext(ctx, "DELETE FROM account_snapshots WHERE account_id=$1", testAccountID(t))
	require.NoError(t, err)
	got, err = snapStore.GetLatestSnapshot(ctx, testAccountID(t)) // повторный self-heal тоже работает
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(3), got.Seq)
	assert.WithinDuration(t, now.Add(3*time.Second), got.CalculatedAt, time.Microsecond)
}

// TestAccountEventStore_GetLatestSnapshotEmptyJournal — пустой журнал → nil, nil (после гидрации
// lastState=nil, constraint «Гидрация»; AC-EDGE.4/AC-HAPPY.7).
func TestAccountEventStore_GetLatestSnapshotEmptyJournal(t *testing.T) {
	db, cleanup := setupAccountTestDB(t)
	defer cleanup()
	ctx := context.Background()
	snapStore := NewAccountSnapshotStore(db)
	got, err := snapStore.GetLatestSnapshot(ctx, testAccountID(t)+"-empty")
	require.NoError(t, err)
	assert.Nil(t, got, "пустой журнал — снепшота нет, последний state nil")
}

// TestAccountEventStore_MaxSeqAndListPagination — MaxSeq (0 при пустом), ListEvents с afterSeq/limit (AC-HAPPY.6/7).
func TestAccountEventStore_MaxSeqAndListPagination(t *testing.T) {
	db, cleanup := setupAccountTestDB(t)
	defer cleanup()
	ctx := context.Background()
	evStore := NewAccountEventStore(db)

	maxEmpty, err := evStore.MaxSeq(ctx, testAccountID(t)+"-empty")
	require.NoError(t, err)
	assert.Equal(t, int64(0), maxEmpty, "пустой журнал → 0")

	now := time.Now().UTC()
	for _, seq := range []int64{2, 5, 7, 10} {
		ev, snap := newAccountEvent(t, seq, "100", "0", now)
		require.NoError(t, evStore.SaveEventAndSnapshot(ctx, ev, snap))
	}
	maxSeq, err := evStore.MaxSeq(ctx, testAccountID(t))
	require.NoError(t, err)
	assert.Equal(t, int64(10), maxSeq)

	// ListEvents после afterSeq=5 (исключительно) — [7, 10].
	events, err := evStore.ListEvents(ctx, testAccountID(t), 5, 100)
	require.NoError(t, err)
	require.Len(t, events, 2)
	assert.Equal(t, int64(7), events[0].Seq)
	assert.Equal(t, int64(10), events[1].Seq)

	// LIMIT: limit=1 после afterSeq=1 — только первый (seq 2), пагинация по limit работает (AC-HAPPY.6).
	limited, err := evStore.ListEvents(ctx, testAccountID(t), 1, 1)
	require.NoError(t, err)
	require.Len(t, limited, 1, "limit=1 должен вернуть одну запись (пагинация по limit)")
	assert.Equal(t, int64(2), limited[0].Seq)

	// limit<0 — без LIMIT («всё с начала»).
	all, err := evStore.ListEvents(ctx, testAccountID(t), 0, -1)
	require.NoError(t, err)
	require.Len(t, all, 4)

	// Replay с fromSeq=5 (включительно) — [5,7,10].
	replay, err := evStore.Replay(ctx, testAccountID(t), 5)
	require.NoError(t, err)
	require.Len(t, replay, 3)
	assert.Equal(t, int64(5), replay[0].Seq)
	// Упорядочено по seq.
	assert.Equal(t, int64(5), replay[0].Seq)
	assert.Equal(t, int64(7), replay[1].Seq)
	assert.Equal(t, int64(10), replay[2].Seq)
}

// TestAccountEventStore_RollbackOnError — ошибка записи снепшота откатывает ВСЮ транзакцию: ни событие,
// ни снепшот не сохраняются частично (AC-ERR.2). Форсируем NOT NULL violation по payload снепшота.
func TestAccountEventStore_RollbackOnError(t *testing.T) {
	db, cleanup := setupAccountTestDB(t)
	defer cleanup()
	ctx := context.Background()
	evStore := NewAccountEventStore(db)

	ev := &AccountEvent{AccountID: testAccountID(t), Seq: 1, OccurredAt: time.Now().UTC(), Payload: []byte(`{}`)}
	badSnap := &AccountSnapshot{Seq: 1, Payload: nil /* NOT NULL violation */, CalculatedAt: time.Now().UTC()}
	err := evStore.SaveEventAndSnapshot(ctx, ev, badSnap)
	require.Error(t, err, "NOT NULL violation по payload снепшота должен упасть до COMMIT")

	events, err2 := evStore.ListEvents(ctx, testAccountID(t), 0, 10)
	require.NoError(t, err2)
	assert.Empty(t, events, "транзакция откачена целиком — событие не сохранилось (AC-ERR.2)")

	// После отката следующий корректный кадр обрабатывается нормально.
	ev2, snap2 := newAccountEvent(t, 1, "100", "0", time.Now().UTC())
	require.NoError(t, evStore.SaveEventAndSnapshot(ctx, ev2, snap2))
}
