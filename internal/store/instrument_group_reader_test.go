package store

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func TestInstrumentGroupReaderSQL(t *testing.T) {
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	scope := fmt.Sprintf("sl86-%d", time.Now().UnixNano())
	other := scope + "-other"
	// Локальные fixtures; только эти supertype удаляются после теста.
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, cleanupErr := db.ExecContext(cleanupCtx, `DELETE FROM public.securities WHERE supertype IN ($1,$2,$3) OR trade_code = $4`, scope, other, scope+"-empty", scope+"NULL")
		require.NoError(t, cleanupErr)
	})
	for _, row := range []struct{ supertype, group, ticker, category any }{
		{scope, "B", scope + "B", nil}, {scope, "A", scope + "A", "category"},
		{scope, "A", scope + "C", nil}, {scope, "A", nil, nil},
		{scope, "A", "", nil}, {scope, "A", " \t", nil},
		{scope, "Empty", nil, nil}, {scope, nil, nil, nil},
		{scope, "", nil, nil}, {scope, " \t", nil, nil},
		{scope, " A ", scope + "D", nil}, {other, "A", scope + "X", nil},
		{nil, "A", scope + "NULL", nil}, {scope + "-empty", nil, nil, nil}, {scope + "-empty", " \t", nil, nil},
	} {
		_, err := db.ExecContext(ctx, `INSERT INTO public.securities (supertype,instrument_type,trade_code,instrument_category)
			VALUES ($1,$2,$3,$4)`, row.supertype, row.group, row.ticker, row.category)
		require.NoError(t, err)
	}
	_, err = db.ExecContext(ctx, `UPDATE public.securities SET last_day_of_appeal = $1 WHERE supertype = $2 AND trade_code = $3`, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), scope, scope+"A")
	require.NoError(t, err)
	r := NewInstrumentGroupReader(db)
	groups, err := r.InstrumentTypes(ctx, scope)
	require.NoError(t, err)
	require.Equal(t, []string{" A ", "A", "B", "Empty"}, groups)
	tickers, err := r.InstrumentTickers(ctx, scope, "A")
	require.NoError(t, err)
	require.Equal(t, []string{scope + "A", scope + "C"}, tickers)
	tickers, err = r.InstrumentTickers(ctx, scope, " A ")
	require.NoError(t, err)
	require.Equal(t, []string{scope + "D"}, tickers)
	for _, group := range []string{"Empty", "missing"} {
		tickers, err = r.InstrumentTickers(ctx, scope, group)
		require.NoError(t, err)
		require.Empty(t, tickers)
	}
	groups, err = r.InstrumentTypes(ctx, scope+"missing")
	require.NoError(t, err)
	require.Empty(t, groups)
	groups, err = r.InstrumentTypes(ctx, scope+"-empty")
	require.NoError(t, err)
	require.Empty(t, groups)
	_, err = r.InstrumentTickers(ctx, scope, "")
	require.Error(t, err)
	cancelled, stop := context.WithCancel(ctx)
	stop()
	_, err = r.InstrumentTypes(cancelled, scope)
	require.ErrorIs(t, err, context.Canceled)
}

func TestInstrumentGroupReaderMissingDB(t *testing.T) {
	var r *InstrumentGroupReader
	_, err := r.InstrumentTypes(context.Background(), "Акции")
	require.Error(t, err)
}
