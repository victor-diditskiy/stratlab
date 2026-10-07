package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

// DealStore provides methods for working with deals
type DealStore struct {
	db *sql.DB
}

// NewDealStore creates a new DealStore
func NewDealStore(db *sql.DB) *DealStore {
	return &DealStore{db: db}
}

// getDB returns db or transaction from context
func (s *DealStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// SaveDeals saves a list of deals to the database
func (s *DealStore) SaveDeals(ctx context.Context, dealList []*Deal) error {
	if len(dealList) == 0 {
		return nil
	}

	query := `
		INSERT INTO deals (
			execution_id, ticker, deal_type, in_date, in_price, out_date, out_price,
			size, commission, profit_single, profit, profit_rel,
			mfe, mfe_single, mfe_rel, mfe_date,
			mae, mae_single, mae_rel, mae_date,
			daily_mfe, daily_mae,
			slippage, slippage_rel, slippage_in, slippage_in_rel, slippage_out, slippage_out_rel,
			metadata, report_ordinal
		) VALUES
	`

	var rows []string
	var args []any
	for i, d := range dealList {
		if d == nil {
			return fmt.Errorf("nil deal at index %d", i)
		}
		rows = append(rows, "("+placeholders(30, i*30)+")")

		metadata := d.Metadata
		if len(metadata) == 0 {
			metadata = json.RawMessage(`{}`)
		}

		args = append(args,
			d.ExecutionID,
			d.Ticker,
			d.DealTypeValue().String(),
			d.InDate,
			d.InPrice,
			d.OutDate,
			d.OutPrice,
			d.Size,
			d.Commission,
			d.ProfitSingle,
			d.Profit,
			d.ProfitRel,
			d.MFE,
			d.MFESingle,
			d.MFERel,
			d.MFEDate,
			d.MAE,
			d.MAESingle,
			d.MAERel,
			d.MAEDate,
			toJSON(d.DailyMFE),
			toJSON(d.DailyMAE),
			d.Slippage,
			d.SlippageRel,
			d.SlippageIn,
			d.SlippageInRel,
			d.SlippageOut,
			d.SlippageOutRel,
			metadata,
			d.ReportOrdinal,
		)
	}

	query += strings.Join(rows, ",")
	db := s.getDB(ctx)
	_, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to save deals")
	}

	return nil
}

// FindBy finds deals by filter
func (s *DealStore) FindBy(ctx context.Context, filter DealFilter) ([]*Deal, error) {
	db := s.getDB(ctx)

	query := `
		SELECT id, execution_id, ticker, deal_type, in_date, in_price, out_date, out_price,
			size, commission, profit_single, profit, profit_rel,
			mfe, mfe_single, mfe_rel, mfe_date,
			mae, mae_single, mae_rel, mae_date,
			daily_mfe, daily_mae,
			slippage, slippage_rel, slippage_in, slippage_in_rel, slippage_out, slippage_out_rel,
			metadata, report_ordinal,
			created_at
		FROM deals
		WHERE 1=1
	`

	var args []any
	argIdx := 1

	if filter.ExecutionID != "" {
		query += fmt.Sprintf(" AND execution_id = $%d", argIdx)
		args = append(args, filter.ExecutionID)
		argIdx++
	}
	if filter.Ticker != "" {
		query += fmt.Sprintf(" AND ticker = $%d", argIdx)
		args = append(args, filter.Ticker)
		argIdx++
	}
	if filter.DealType != "" {
		query += fmt.Sprintf(" AND deal_type = $%d", argIdx)
		args = append(args, filter.DealType)
	}

	query += " ORDER BY out_date ASC, report_ordinal ASC NULLS LAST, id ASC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find deals")
	}
	defer rows.Close()

	var dealList []*Deal
	for rows.Next() {
		d := &Deal{}
		var dailyMFE, dailyMAE []byte
		var metadata []byte
		err := rows.Scan(
			&d.ID,
			&d.ExecutionID,
			&d.Ticker,
			&d.Type,
			&d.InDate,
			&d.InPrice,
			&d.OutDate,
			&d.OutPrice,
			&d.Size,
			&d.Commission,
			&d.ProfitSingle,
			&d.Profit,
			&d.ProfitRel,
			&d.MFE,
			&d.MFESingle,
			&d.MFERel,
			&d.MFEDate,
			&d.MAE,
			&d.MAESingle,
			&d.MAERel,
			&d.MAEDate,
			&dailyMFE,
			&dailyMAE,
			&d.Slippage,
			&d.SlippageRel,
			&d.SlippageIn,
			&d.SlippageInRel,
			&d.SlippageOut,
			&d.SlippageOutRel,
			&metadata,
			&d.ReportOrdinal,
			&d.CreatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan deal")
		}
		d.DealType = d.Type // алиас: держим оба поля согласованными
		if len(dailyMFE) > 0 {
			if err := json.Unmarshal(dailyMFE, &d.DailyMFE); err != nil {
				return nil, errors.Wrap(err, "failed to decode daily MFE")
			}
		}
		if len(dailyMAE) > 0 {
			if err := json.Unmarshal(dailyMAE, &d.DailyMAE); err != nil {
				return nil, errors.Wrap(err, "failed to decode daily MAE")
			}
		}
		d.Metadata = append(json.RawMessage(nil), metadata...)
		dealList = append(dealList, d)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to iterate deals")
	}
	return dealList, nil
}
