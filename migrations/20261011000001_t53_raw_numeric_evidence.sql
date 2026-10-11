-- +goose Up
-- Невалидные числа остаются исходным evidence в versioned payload, без подстановки нуля.
ALTER TABLE finam_raw_trades ALTER COLUMN quantity DROP NOT NULL;
ALTER TABLE finam_raw_trades ALTER COLUMN price DROP NOT NULL;

ALTER TABLE finam_raw_trades ADD COLUMN last_resolution_attempt_at TIMESTAMPTZ;
CREATE TABLE finam_raw_trade_observations (
 id BIGSERIAL PRIMARY KEY,
 account_id TEXT NOT NULL,
 broker_trade_id TEXT NOT NULL,
 source_kind TEXT NOT NULL,
 generation_id TEXT,
 received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 outcome TEXT NOT NULL,
 payload JSONB NOT NULL
);
CREATE INDEX idx_raw_observation_fact ON finam_raw_trade_observations(account_id, broker_trade_id, id);

-- +goose Down
DROP TABLE finam_raw_trade_observations;
ALTER TABLE finam_raw_trades DROP COLUMN last_resolution_attempt_at;
-- Откат допустим только без NULL; существующее evidence автоматически не изменяется.
ALTER TABLE finam_raw_trades ALTER COLUMN quantity SET NOT NULL;
ALTER TABLE finam_raw_trades ALTER COLUMN price SET NOT NULL;
