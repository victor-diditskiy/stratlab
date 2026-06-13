-- +goose Up
-- +goose StatementBegin
-- Migration: Create execution_label_values table

CREATE TABLE IF NOT EXISTS public.execution_label_values (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    label_id UUID NOT NULL REFERENCES execution_labels(id),
    value TEXT NOT NULL,  -- "1", "0.00049", "alfa", "true"
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(label_id, value)  -- уникальность значения в рамках метки
);

CREATE INDEX idx_label_values_label_id ON public.execution_label_values (label_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.execution_label_values;
-- +goose StatementEnd