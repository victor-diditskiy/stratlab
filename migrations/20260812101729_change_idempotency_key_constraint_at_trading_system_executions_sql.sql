-- +goose Up
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_executions_idempotency_key_key;
DROP INDEX IF EXISTS idx_executions_idempotency_key;

CREATE UNIQUE INDEX idx_executions_idempotency_key ON public.trading_system_executions (ts_name, idempotency_key);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_executions_idempotency_key;
CREATE UNIQUE INDEX idx_executions_idempotency_key ON public.trading_system_executions (idempotency_key);
-- +goose StatementEnd
