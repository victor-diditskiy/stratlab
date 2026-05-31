package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

type Deal struct {
	ID               string          `json:"id"`
	ExecutionID      string          `json:"execution_id"`
	Ticker           string          `json:"ticker"`
	DealType         string          `json:"deal_type"`
	InDate           string          `json:"in_date"`
	OutDate          string          `json:"out_date"`
	InPriceCandleID  int64           `json:"in_price_candle_id"`
	OutPriceCandleID int64           `json:"out_price_candle_id"`
	Size             int64           `json:"size"`
	Commission       float64         `json:"commission"`
	ProfitSingle     float64         `json:"profit_single"`
	Profit           float64         `json:"profit"`
	ProfitRel        float64         `json:"profit_rel"`
	MFE              float64         `json:"mfe"`
	MFESingle        float64         `json:"mfe_single"`
	MFERel           float64         `json:"mfe_rel"`
	MFEDate          string          `json:"mfe_date"`
	MAE              float64         `json:"mae"`
	MAESingle        float64         `json:"mae_single"`
	MAERel           float64         `json:"mae_rel"`
	MAEDate          string          `json:"mae_date"`
	DailyMFE         json.RawMessage `json:"daily_mfe"`
	DailyMAE         json.RawMessage `json:"daily_mae"`
	Slippage         float64         `json:"slippage"`
	SlippageRel      float64         `json:"slippage_rel"`
	SlippageIn       float64         `json:"slippage_in"`
	SlippageOut      float64         `json:"slippage_out"`
	CreatedAt        string          `json:"created_at"`
}

type DealFilter struct {
	ExecutionID string
	Ticker      string
	DealType    string
}

func (s *Store) SaveDeals(ctx context.Context, deals []*Deal) error {
	if len(deals) == 0 {
		return nil
	}

	query := `
		INSERT INTO deals (
			execution_id, ticker, deal_type, in_date, out_date,
			in_price_candle_id, out_price_candle_id, size,
			commission, profit_single, profit, profit_rel,
			mfe, mfe_single, mfe_rel, mfe_date,
			mae, mae_single, mae_rel, mae_date,
			daily_mfe, daily_mae,
			slippage, slippage_rel, slippage_in, slippage_out
		) VALUES
	`

	var rows []string
	var args []any
	for i, deal := range deals {
		rows = append(rows, "("+placeholders(25, i*25)+")")

		args = append(args,
			deal.ExecutionID,
			deal.Ticker,
			deal.DealType,
			deal.InDate,
			deal.OutDate,
			deal.InPriceCandleID,
			deal.OutPriceCandleID,
			deal.Size,
			deal.Commission,
			deal.ProfitSingle,
			deal.Profit,
			deal.ProfitRel,
			deal.MFE,
			deal.MFESingle,
			deal.MFERel,
			deal.MFEDate,
			deal.MAE,
			deal.MAESingle,
			deal.MAERel,
			deal.MAEDate,
			deal.DailyMFE,
			deal.DailyMAE,
			deal.Slippage,
			deal.SlippageRel,
			deal.SlippageIn,
			deal.SlippageOut,
		)
	}

	query += strings.Join(rows, ",")
	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to save deals")
	}

	return nil
}

func (s *Store) FindBy(ctx context.Context, filter DealFilter) ([]*Deal, error) {
	query := `
		SELECT id, execution_id, ticker, deal_type, in_date, out_date,
			in_price_candle_id, out_price_candle_id, size,
			commission, profit_single, profit, profit_rel,
			mfe, mfe_single, mfe_rel, mfe_date,
			mae, mae_single, mae_rel, mae_date,
			daily_mfe, daily_mae,
			slippage, slippage_rel, slippage_in, slippage_out,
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

	query += " ORDER BY in_date ASC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find deals")
	}
	defer rows.Close()

	var deals []*Deal
	for rows.Next() {
		deal := &Deal{}
		err := rows.Scan(
			&deal.ID,
			&deal.ExecutionID,
			&deal.Ticker,
			&deal.DealType,
			&deal.InDate,
			&deal.OutDate,
			&deal.InPriceCandleID,
			&deal.OutPriceCandleID,
			&deal.Size,
			&deal.Commission,
			&deal.ProfitSingle,
			&deal.Profit,
			&deal.ProfitRel,
			&deal.MFE,
			&deal.MFESingle,
			&deal.MFERel,
			&deal.MFEDate,
			&deal.MAE,
			&deal.MAESingle,
			&deal.MAERel,
			&deal.MAEDate,
			&deal.DailyMFE,
			&deal.DailyMAE,
			&deal.Slippage,
			&deal.SlippageRel,
			&deal.SlippageIn,
			&deal.SlippageOut,
			&deal.CreatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan deal")
		}
		deals = append(deals, deal)
	}

	return deals, nil
}

func placeholders(n, offset int) string {
	var result []string
	for i := 1; i <= n; i++ {
		result = append(result, "$"+formatInt(offset+i))
	}
	return strings.Join(result, ", ")
}

func formatInt(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append(digits, byte('0'+n%10))
		n /= 10
	}
	// reverse
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}