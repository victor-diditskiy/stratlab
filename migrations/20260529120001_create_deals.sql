-- +goose Up
-- +goose StatementBegin
-- Migration: Create deals table

CREATE TABLE IF NOT EXISTS public.deals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id UUID NOT NULL REFERENCES public.trading_system_executions(id),
    ticker VARCHAR(50) NOT NULL REFERENCES public.securities(trade_code),
    deal_type TEXT NOT NULL,
    in_date TIMESTAMP WITH TIME ZONE NOT NULL,
    out_date TIMESTAMP WITH TIME ZONE NOT NULL,
    in_price DECIMAL(20, 6) DEFAULT 0,
    out_price DECIMAL(20, 6) DEFAULT 0,
    size BIGINT NOT NULL,
    commission DECIMAL(20, 6) DEFAULT 0,
    profit_single DECIMAL(20, 6) DEFAULT 0,
    profit DECIMAL(20, 6) DEFAULT 0,
    profit_rel DECIMAL(8, 4) DEFAULT 0,
    mfe DECIMAL(20, 6) DEFAULT 0,
    mfe_single DECIMAL(20, 6) DEFAULT 0,
    mfe_rel DECIMAL(8, 4) DEFAULT 0,
    mfe_date TIMESTAMP WITH TIME ZONE NOT NULL,
    mae DECIMAL(20, 6) DEFAULT 0,
    mae_single DECIMAL(20, 6) DEFAULT 0,
    mae_rel DECIMAL(8, 4) DEFAULT 0,
    mae_date TIMESTAMP WITH TIME ZONE NOT NULL,
    daily_mfe JSONB,
    daily_mae JSONB,
    slippage DECIMAL(20, 6) DEFAULT 0,
    slippage_rel DECIMAL(20, 6) DEFAULT 0,
    slippage_in DECIMAL(20, 6) DEFAULT 0,
    slippage_in_rel DECIMAL(20, 6) DEFAULT 0,
    slippage_out DECIMAL(20, 6) DEFAULT 0,
    slippage_out_rel DECIMAL(20, 6) DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Index for execution lookups
CREATE INDEX idx_deals_execution_id ON public.deals (execution_id);

-- Index for ticker lookups
CREATE INDEX idx_deals_ticker ON public.deals (ticker);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.deals;
-- +goose StatementEnd