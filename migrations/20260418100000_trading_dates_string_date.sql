-- +goose Up
-- +goose StatementBegin
ALTER TABLE trading_dates ADD COLUMN string_date VARCHAR(10) NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_trading_dates_string_date ON trading_dates(string_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_trading_dates_string_date;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE trading_dates DROP COLUMN IF EXISTS string_date;
-- +goose StatementEnd