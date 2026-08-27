-- +goose Up
-- +goose StatementBegin
-- Migration: Create robot_runs table (R2 — история запусков робота)

CREATE TABLE IF NOT EXISTS public.robot_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    robot_id UUID NOT NULL REFERENCES public.robots(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'started'
        CONSTRAINT chk_robot_runs_status CHECK (status IN ('started','running','stopped','crashed','completed')),
    started_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMP WITH TIME ZONE,
    exit_reason VARCHAR(255),
    initial_balance DECIMAL(20, 6),                          -- на реальном пути NULL
    final_balance DECIMAL(20, 6),                            -- на реальном пути NULL
    pnl DECIMAL(20, 6),                                      -- на реальном пути NULL
    error_message TEXT,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Индекс для выборки запусков робота
CREATE INDEX idx_robot_runs_robot_id ON public.robot_runs (robot_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.robot_runs;
-- +goose StatementEnd
