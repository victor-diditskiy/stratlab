-- +goose Up
-- +goose StatementBegin
-- Migration: Create trading_system_executions table

CREATE TABLE IF NOT EXISTS public.trading_system_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ts_name VARCHAR(50) NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    from_date DATE NOT NULL,
    to_date DATE NOT NULL,
    total_deals INT DEFAULT 0,
    profit_rel DECIMAL(18, 2) DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Index for idempotency key lookups
CREATE UNIQUE INDEX idx_executions_idempotency_key ON public.trading_system_executions (idempotency_key);

-- Index for ts_name lookups
CREATE INDEX idx_executions_ts_name ON public.trading_system_executions (ts_name);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.trading_system_executions;
-- +goose StatementEnd