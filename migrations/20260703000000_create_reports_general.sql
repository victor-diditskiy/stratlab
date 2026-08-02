-- +goose Up
-- +goose StatementBegin
-- Migration: Create reports_general table

CREATE TABLE IF NOT EXISTS public.reports_general (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id UUID NOT NULL UNIQUE REFERENCES trading_system_executions(id),

    -- Базовые метрики
    total_profit NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_commission NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_commission_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    total_slippage NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_slippage_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    profit_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    total_mfe NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_mae NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_mfe_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    total_mae_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    annual_return NUMERIC(10,4) NOT NULL DEFAULT 0,
    monthly_return NUMERIC(10,4) NOT NULL DEFAULT 0,
    deal_count INTEGER NOT NULL DEFAULT 0,
    avg_profit NUMERIC(18,4) NOT NULL DEFAULT 0,
    avg_profit_percent NUMERIC(10,4) NOT NULL DEFAULT 0,

    -- Выигрышные сделки
    win_count INTEGER NOT NULL DEFAULT 0,
    win_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    total_win_profit NUMERIC(18,4) NOT NULL DEFAULT 0,
    avg_win_profit NUMERIC(18,4) NOT NULL DEFAULT 0,
    avg_win_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    max_consecutive_wins INTEGER NOT NULL DEFAULT 0,

    -- Убыточные сделки
    lose_count INTEGER NOT NULL DEFAULT 0,
    lose_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    total_loss NUMERIC(18,4) NOT NULL DEFAULT 0,
    avg_loss NUMERIC(18,4) NOT NULL DEFAULT 0,
    avg_loss_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    max_consecutive_losses INTEGER NOT NULL DEFAULT 0,

    -- Продвинутые метрики
    max_drawdown NUMERIC(18,4) NOT NULL DEFAULT 0,
    max_drawdown_date TIMESTAMP WITH TIME ZONE,
    max_drawdown_percent NUMERIC(10,4) NOT NULL DEFAULT 0,
    fixed_max_drawdown NUMERIC(18,4) NOT NULL DEFAULT 0,
    fixed_max_drawdown_date TIMESTAMP WITH TIME ZONE,
    fixed_max_drawdown_percent NUMERIC(10,4) NOT NULL DEFAULT 0,

    profit_factor NUMERIC(10,4) NOT NULL DEFAULT 0,
    recovery_factor NUMERIC(10,4) NOT NULL DEFAULT 0,
    fixed_recovery_factor NUMERIC(10,4) NOT NULL DEFAULT 0,
    win_rate NUMERIC(10,4) NOT NULL DEFAULT 0,

    sharpe_ratio NUMERIC(10,4) NOT NULL DEFAULT 0,
    sortino_ratio NUMERIC(10,4) NOT NULL DEFAULT 0,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_reports_general_execution_id ON public.reports_general (execution_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.reports_general;
-- +goose StatementEnd