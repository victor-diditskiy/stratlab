-- +goose Up
-- +goose StatementBegin
-- Migration: Create execution_label_bindings table

CREATE TABLE IF NOT EXISTS public.execution_label_bindings (
    execution_id UUID NOT NULL REFERENCES trading_system_executions(id) ON DELETE CASCADE,
    label_value_id UUID NOT NULL REFERENCES execution_label_values(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(execution_id, label_value_id)
);

CREATE INDEX idx_bindings_execution_id ON public.execution_label_bindings (execution_id);
CREATE INDEX idx_bindings_label_value_id ON public.execution_label_bindings (label_value_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.execution_label_bindings;
-- +goose StatementEnd