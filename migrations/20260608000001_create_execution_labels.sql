-- +goose Up
-- +goose StatementBegin
-- Migration: Create execution_labels table

CREATE TABLE IF NOT EXISTS public.execution_labels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,  -- keep_period, commission_rate, etc.
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_execution_labels_name ON public.execution_labels (name);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.execution_labels;
-- +goose StatementEnd