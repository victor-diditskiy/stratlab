-- Add JSONB parameters column to trading_system_executions

-- +goose Up
-- +goose StatementBegin

ALTER TABLE trading_system_executions ADD COLUMN parameters JSONB DEFAULT '{}';

CREATE INDEX idx_executions_parameters ON trading_system_executions USING GIN (parameters);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.trading_system_executions DROP COLUMN parameters;
-- +goose StatementEnd