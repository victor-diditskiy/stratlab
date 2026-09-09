-- +goose Up
-- +goose StatementBegin
-- Migration: Create robots table (R1 — реестр роботов, саморегистрация)

CREATE TABLE IF NOT EXISTS public.robots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,                       -- человеко-читаемое имя; ключ саморегистрации/идемпотентности
    strategy_type VARCHAR(100) NOT NULL,
    symbol VARCHAR(100) NOT NULL,                            -- единый формат тикер@борд (например CRU6@RTSX)
    exchange VARCHAR(50) NOT NULL DEFAULT 'finam',
    status VARCHAR(20) NOT NULL DEFAULT 'stopped'
        CONSTRAINT chk_robots_status CHECK (status IN ('stopped','running','error','pending_stop','terminated')),
    config JSONB,                                            -- маршализованная стратегическая конфигурация (FuturesSimpleConfig)
    metadata JSONB,
    last_run_at TIMESTAMP WITH TIME ZONE,
    last_error TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Индекс для выборки по символу (есть также UNIQUE по name)
CREATE INDEX idx_robots_symbol ON public.robots (symbol);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.robots;
-- +goose StatementEnd
