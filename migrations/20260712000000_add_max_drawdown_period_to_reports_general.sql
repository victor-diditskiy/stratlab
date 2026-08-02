-- +goose Up
-- +goose StatementBegin
-- Migration: Add max drawdown period columns to reports_general

ALTER TABLE public.reports_general
ADD COLUMN IF NOT EXISTS max_drawdown_period_days INTEGER NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS max_drawdown_period_start TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS max_drawdown_period_end TIMESTAMP WITH TIME ZONE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.reports_general
DROP COLUMN IF EXISTS max_drawdown_period_days,
DROP COLUMN IF EXISTS max_drawdown_period_start,
DROP COLUMN IF EXISTS max_drawdown_period_end;
-- +goose StatementEnd