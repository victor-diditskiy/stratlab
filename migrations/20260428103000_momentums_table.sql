-- +goose Up
-- +goose StatementBegin
-- Migration: Create momentums table

CREATE TABLE IF NOT EXISTS public.momentums (
    id BIGSERIAL PRIMARY KEY,
    ticker VARCHAR(50) NOT NULL,
    datetime TIMESTAMP WITH TIME ZONE NOT NULL,
    date DATE NOT NULL,
    code VARCHAR(20) NOT NULL,
    value DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Foreign key constraint
    CONSTRAINT fk_momentums_ticker
    FOREIGN KEY (ticker)
    REFERENCES public.securities(trade_code)
    ON DELETE RESTRICT
    ON UPDATE CASCADE
);

-- Unique index: ticker + datetime + code (для идемпотентности)
CREATE UNIQUE INDEX idx_momentums_unique
    ON public.momentums (ticker, datetime, code);

-- Composite index for queries by ticker
CREATE INDEX idx_momentums_ticker
    ON public.momentums (ticker);

-- Index for date-based queries
CREATE INDEX idx_momentums_date
    ON public.momentums (date);

-- Index for code-based queries
CREATE INDEX idx_momentums_code
    ON public.momentums (code);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.momentums;
-- +goose StatementEnd