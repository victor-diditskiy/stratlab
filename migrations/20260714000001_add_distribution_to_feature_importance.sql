-- +goose Up
-- +goose StatementBegin

ALTER TABLE public.feature_importance ADD COLUMN IF NOT EXISTS distribution JSONB;
DROP INDEX idx_feature_metric_name_idx;
CREATE UNIQUE INDEX IF NOT EXISTS idx_feature_unique_idx ON public.feature_importance (ts_name, metric_name, parameters, distribution);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX idx_feature_unique_idx;
CREATE UNIQUE INDEX IF NOT EXISTS idx_feature_metric_name_idx ON public.feature_importance (ts_name, metric_name, parameters);

ALTER TABLE public.feature_importance DROP distribution;
-- +goose StatementEnd