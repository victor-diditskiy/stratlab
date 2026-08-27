-- +goose Up
-- +goose StatementBegin
-- Migration: Create strategy_snapshots table (R7 — только схема, не заполняется и не участвует в восстановлении)

CREATE TABLE IF NOT EXISTS public.strategy_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    robot_id UUID REFERENCES public.robots(id) ON DELETE CASCADE,
    run_id UUID REFERENCES public.robot_runs(id) ON DELETE SET NULL,
    payload JSONB,                                             -- сериализованное состояние стратегии (перспективно)
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.strategy_snapshots;
-- +goose StatementEnd
