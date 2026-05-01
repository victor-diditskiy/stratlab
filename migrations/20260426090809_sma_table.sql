-- +goose Up
-- +goose StatementBegin
-- Migration: Create sma table

CREATE TABLE IF NOT EXISTS public.sma (
    id BIGSERIAL PRIMARY KEY,
    ticker VARCHAR(50) NOT NULL,
    timeframe_id VARCHAR(20) NOT NULL,
    period INTEGER NOT NULL,
    value DOUBLE PRECISION NOT NULL,
    date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Foreign key constraint
    CONSTRAINT fk_sma_ticker
    FOREIGN KEY (ticker)
    REFERENCES public.securities(trade_code)
    ON DELETE RESTRICT
    ON UPDATE CASCADE
);

-- Unique index: ticker + timeframe + period + date (для UPSERT)
CREATE UNIQUE INDEX idx_sma_unique
    ON public.sma (ticker, timeframe_id, period, date);

-- Composite index for queries by ticker and timeframe
CREATE INDEX idx_sma_ticker_timeframe
    ON public.sma (ticker, timeframe_id);

-- Index for date-based queries
CREATE INDEX idx_sma_date
    ON public.sma (date);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.sma;
-- +goose StatementEnd