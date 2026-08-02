-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.feature_importance
(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ts_name TEXT NOT NULL,
    type TEXT NOT NULL,
    metric_name TEXT NOT NULL DEFAULT '',
    parameters JSONB default '{}',
    distribution JSONB default '[]',
    data JSONB NOT NULL DEFAULT '{}',
    execution_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_feature_importance_ts_name ON public.feature_importance (ts_name);
CREATE UNIQUE INDEX IF NOT EXISTS idx_feature_metric_name_idx ON public.feature_importance (ts_name, metric_name, parameters);
CREATE INDEX idx_feature_importance_metric_name ON public.feature_importance (metric_name);
CREATE INDEX idx_feature_importance_parameters ON public.feature_importance USING GIN(parameters);
CREATE INDEX idx_feature_importance_created_at ON public.feature_importance (created_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS public.feature_importance;
-- +goose StatementEnd