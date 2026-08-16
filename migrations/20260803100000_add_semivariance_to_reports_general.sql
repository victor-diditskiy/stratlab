-- +goose Up
-- +goose StatementBegin

ALTER TABLE public.reports_general
ADD COLUMN IF NOT EXISTS semideviation NUMERIC(18,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS upside_semideviation NUMERIC(18,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS downside_semideviation NUMERIC(18,4) NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS deviation_stability NUMERIC(18,4) NOT NULL DEFAULT 0;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.reports_general
DROP COLUMN IF EXISTS semideviation,
DROP COLUMN IF EXISTS upside_semideviation,
DROP COLUMN IF EXISTS downside_semideviation,
DROP COLUMN IF EXISTS deviation_stability;
-- +goose StatementEnd
