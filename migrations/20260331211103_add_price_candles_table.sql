-- +goose Up
-- +goose StatementBegin
-- Migration: Create price_candles table with foreign key to securities

CREATE TABLE IF NOT EXISTS public.price_candles (
    id BIGSERIAL PRIMARY KEY,
    timeframe VARCHAR(20) NOT NULL,
    ticker VARCHAR(50) NOT NULL,
    datetime TIMESTAMP WITH TIME ZONE NOT NULL,
                           date DATE NOT NULL,
                           open DOUBLE PRECISION NOT NULL,
                           high DOUBLE PRECISION NOT NULL,
                           low DOUBLE PRECISION NOT NULL,
                           close DOUBLE PRECISION NOT NULL,
                           vol BIGINT NOT NULL,
                           liquidity DOUBLE PRECISION NOT NULL,

                           -- Foreign key constraint
                           CONSTRAINT fk_price_candles_ticker
                           FOREIGN KEY (ticker)
    REFERENCES public.securities(trade_code)
                       ON DELETE RESTRICT
                       ON UPDATE CASCADE
    );

-- Index 1: Composite index for datetime and timeframe
CREATE INDEX idx_price_candles_datetime_timeframe
    ON public.price_candles (datetime, timeframe);

-- Index 2: Composite index for date and timeframe
CREATE INDEX idx_price_candles_date_timeframe
    ON public.price_candles (date, timeframe);

-- Optional: Additional index for ticker lookups (helps with FK joins)
CREATE INDEX idx_price_candles_ticker
    ON public.price_candles (ticker);

-- Optional: Unique constraint to prevent duplicate candles
-- Uncomment if you need to ensure no duplicate candles for same ticker/timeframe/datetime
CREATE UNIQUE INDEX idx_price_candles_unique
    ON public.price_candles (ticker, timeframe, datetime);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table price_candles;
-- +goose StatementEnd
