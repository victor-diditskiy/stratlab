-- +goose Up
-- +goose StatementBegin
-- Migration: Create deals table


-- Create reports table for storing trading system execution reports
CREATE TABLE IF NOT EXISTS public.reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id UUID NOT NULL REFERENCES trading_system_executions(id),
    report_type TEXT NOT NULL,  -- general, capital, deal_list, div_dispersion
    data JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_reports_execution_id ON public.reports (execution_id);
CREATE INDEX idx_reports_type ON public.reports (report_type);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.reports;
-- +goose StatementEnd