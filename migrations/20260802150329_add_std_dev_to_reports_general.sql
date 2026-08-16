-- +goose Up
-- +goose StatementBegin
ALTER TABLE public.reports_general
ADD COLUMN IF NOT EXISTS consecutive_loss_drag NUMERIC(10,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS std_dev NUMERIC(10,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS std_negative_dev NUMERIC(10,4) NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.reports_general
DROP COLUMN IF EXISTS consecutive_loss_drag,
DROP COLUMN IF EXISTS std_dev,
DROP COLUMN IF EXISTS std_negative_dev;
-- +goose StatementEnd
