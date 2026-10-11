package store

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// RecordReplayObservation связывает попытку обработки сохранённого факта с новым replay pass.
// Payload читается из ledger: повтор не переписывает исходную версию, числа и first_received_at.
func (s *RawTradeStore) RecordReplayObservation(ctx context.Context, accountID, tradeID, generationID string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	if tradeID == "" || generationID == "" {
		return errors.New("replay trade and generation are required")
	}
	result, err := s.getDB(ctx).ExecContext(ctx, `INSERT INTO finam_raw_trade_observations
 (account_id, broker_trade_id, source_kind, generation_id, outcome, payload)
 SELECT account_id, broker_trade_id, 'replay', $3, 'replay_attempt', normalized_payload
 FROM finam_raw_trades WHERE account_id=$1 AND broker_trade_id=$2`, accountID, tradeID, generationID)
	if err != nil {
		return errors.Wrap(err, "record replay observation")
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.Wrap(types.ErrNotFound, "replay raw trade")
	}
	return nil
}
