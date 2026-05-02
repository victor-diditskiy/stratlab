-- +goose Up
-- +goose StatementBegin
CREATE TABLE planned_dividends (
    id bigserial primary key,
    ticker text NOT NULL,
    company_name text,
    amount float NOT NULL,
    currency text NOT NULL DEFAULT 'RUB',
    cut_off_date date NOT NULL,
    payment_date date,
    last_trading_date date,
    quarter text,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX planned_dividends_ticker_cut_off_idx ON planned_dividends(ticker, cut_off_date);
CREATE INDEX planned_dividends_cut_off_date_idx ON planned_dividends(cut_off_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX planned_dividends_ticker_cut_off_idx;
DROP INDEX planned_dividends_cut_off_date_idx;
DROP TABLE planned_dividends;
-- +goose StatementEnd