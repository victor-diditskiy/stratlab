package store

import (
	"database/sql"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

// Юнит-тест positionScan — без БД (сканирует captы позиции через фейк-строку).
// Регрессия по багу: draft-позиция имеет NULL opened_at, но FinamPosition.OpenedAt —
// обычный time.Time; positionScan теперь сканит opened_at через sql.NullTime (треб. 12c).
//
// Порядок колонок (positionColumns):
//   id, robot_id, run_id, symbol, side, status, opened_at, closed_at,
//   open_order_id, close_order_id, open_price, close_price, commission, pnl,
//   exchange, created_at, updated_at
// Явный nil в vals — SQL NULL.

// fakeScanRow эмулирует строку результата: Scan раскладывает значения по dest-указателям.
type fakeScanRow struct {
	vals []interface{}
}

func (r fakeScanRow) Scan(dest ...interface{}) error {
	for i, d := range dest {
		assignScanValue(d, r.vals[i])
	}
	return nil
}

// assignScanValue кладёт значение v в dest-указатель; nil — NULL-семантика (нулевое/нил).
func assignScanValue(dest, v interface{}) {
	switch d := dest.(type) {
	case *string:
		if v != nil {
			*d = v.(string)
		}
	case *sql.NullTime:
		if v != nil {
			*d = sql.NullTime{Time: v.(time.Time), Valid: true}
		}
	case *sql.NullString:
		if v != nil {
			*d = sql.NullString{String: v.(string), Valid: true}
		}
	case **string:
		if v != nil {
			s := v.(string)
			*d = &s
		}
	case **time.Time:
		if v != nil {
			t := v.(time.Time)
			*d = &t
		}
	case **decimal.Decimal:
		if v != nil {
			dd := v.(decimal.Decimal)
			*d = &dd
		}
	case **float64:
		if v != nil {
			f := v.(float64)
			*d = &f
		}
	case *time.Time:
		if v != nil {
			*d = v.(time.Time)
		}
	}
}

func TestPositionScan_DraftWithNullOpenedAt(t *testing.T) {
	created := time.Date(2024, 1, 10, 12, 0, 0, 0, time.UTC)
	row := fakeScanRow{vals: []interface{}{
		"pos-1", t63TestAccountID, "robot-1", "run-1", "CRU6@RTSX", "BUY", PositionStatusDraft,
		nil,      // opened_at NULL (draft — заявка ещё не размещена)
		nil,      // closed_at
		nil,      // open_order_id
		nil,      // close_order_id
		nil, nil, // open/close_order_identity_id
		nil, nil, nil, nil, // open/close price, commission, pnl
		"finam", created, created,
		// t-34: новые колонки (size, signal_*/fill/profit/slippage) — NULL у draft
		nil, nil, nil, nil, nil, nil, nil, nil,
	}}

	p, err := positionScan(row)
	require.NoError(t, err)
	require.NotNil(t, p)
	require.Equal(t, PositionStatusDraft, p.Status)
	require.True(t, p.OpenedAt.IsZero(), "draft: opened_at должен быть нулевым, а не ошибкой скана")
}

func TestPositionScan_OpenPositionWithTimes(t *testing.T) {
	created := time.Date(2024, 1, 10, 12, 0, 0, 0, time.UTC)
	opened := time.Date(2024, 1, 11, 10, 30, 0, 0, time.UTC)
	closed := time.Date(2024, 1, 12, 18, 0, 0, 0, time.UTC)
	openID, closeID := "o1", "c1"
	openPrice := decimal.NewFromFloat(100.5)
	row := fakeScanRow{vals: []interface{}{
		"pos-2", t63TestAccountID, "robot-1", "run-1", "CRU6@RTSX", "BUY", PositionStatusClosed,
		opened, closed, openID, closeID,
		nil, nil, // open/close_order_identity_id
		openPrice, decimal.NewFromFloat(101.0), decimal.NewFromFloat(1.2), decimal.NewFromFloat(50),
		"finam", created, created,
		// t-34: новые колонки (size, signal_*/fill/profit/slippage) — NULL у draft
		nil, nil, nil, nil, nil, nil, nil, nil,
	}}

	p, err := positionScan(row)
	require.NoError(t, err)
	require.NotNil(t, p)
	require.Equal(t, PositionStatusClosed, p.Status)
	require.True(t, p.OpenedAt.Equal(opened))
	require.NotNil(t, p.ClosedAt)
	require.True(t, p.ClosedAt.Equal(closed))
	require.NotNil(t, p.OpenOrderID)
	require.Equal(t, openID, *p.OpenOrderID)
	require.NotNil(t, p.CloseOrderID)
	require.Equal(t, closeID, *p.CloseOrderID)
	require.NotNil(t, p.OpenPrice)
	require.True(t, p.OpenPrice.Equal(openPrice))
}

// TestPositionEventScan_CreationNullFromStatus — начальное событие создания имеет from_status=NULL
// (треб. 26b): positionEventScan должен читать его без ошибки, FromStatus = "" (регрессия: скан NULL в string).
func TestPositionEventScan_CreationNullFromStatus(t *testing.T) {
	created := time.Date(2024, 1, 10, 12, 0, 0, 0, time.UTC)
	row := fakeScanRow{vals: []interface{}{
		"ev-1", "pos-1", "robot-1", "run-1", "CRU6@RTSX",
		nil,           // from_status NULL (создание)
		"draft",       // to_status
		created,       // event_time
		nil, nil, nil, // request_id, order_id, order_identity_id
	}}

	e, err := positionEventScan(row)
	require.NoError(t, err)
	require.NotNil(t, e)
	require.Equal(t, "draft", e.ToStatus)
	require.Equal(t, "", e.FromStatus, "создание: from_status должен быть пустым, а не ошибкой скана")
}

// TestPositionEventScan_TransitionWithFromAndOrder — переход draft→open с from_status и order_id.
func TestPositionEventScan_TransitionWithFromAndOrder(t *testing.T) {
	created := time.Date(2024, 1, 10, 12, 0, 0, 0, time.UTC)
	row := fakeScanRow{vals: []interface{}{
		"ev-2", "pos-1", "robot-1", "run-1", "CRU6@RTSX",
		"draft", "open", created, "req-1", "order-1", nil,
	}}

	e, err := positionEventScan(row)
	require.NoError(t, err)
	require.NotNil(t, e)
	require.Equal(t, "draft", e.FromStatus)
	require.Equal(t, "open", e.ToStatus)
	require.NotNil(t, e.OrderID)
	require.Equal(t, "order-1", *e.OrderID)
	require.NotNil(t, e.RequestID)
	require.Equal(t, "req-1", *e.RequestID)
}
