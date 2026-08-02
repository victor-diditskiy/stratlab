-- +goose Up
-- +goose StatementBegin

ALTER TABLE public.reports_general
ADD COLUMN IF NOT EXISTS win_loss_ratio NUMERIC(10,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS math_expectation NUMERIC(18,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS max_win_to_avg_win NUMERIC(10,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS calmar_ratio NUMERIC(10,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS avg_mfe NUMERIC(18,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS avg_mae NUMERIC(18,4) NOT NULL DEFAULT 0;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.reports_general
DROP COLUMN IF EXISTS win_loss_ratio,
DROP COLUMN IF EXISTS math_expectation,
DROP COLUMN IF EXISTS max_win_to_avg_win,
DROP COLUMN IF EXISTS calmar_ratio,
DROP COLUMN IF EXISTS avg_mfe,
DROP COLUMN IF EXISTS avg_mae;
-- +goose StatementEnd