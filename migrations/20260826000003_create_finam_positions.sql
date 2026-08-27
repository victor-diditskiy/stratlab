-- +goose Up
-- +goose StatementBegin
-- Migration: Create finam_positions table (R3 — история открытых/закрытых позиций)

CREATE TABLE IF NOT EXISTS public.finam_positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    robot_id UUID NOT NULL REFERENCES public.robots(id) ON DELETE CASCADE,
    run_id UUID REFERENCES public.robot_runs(id) ON DELETE SET NULL,
    symbol VARCHAR(100) NOT NULL,                            -- тикер@борд
    side VARCHAR(20) NOT NULL,                               -- сторона открытия позиции (BUY/SELL из proto)
    is_open BOOLEAN NOT NULL DEFAULT TRUE,                   -- отличимость открытых позиций для восстановления (R3.4)
    opened_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMP WITH TIME ZONE,
    open_order_id VARCHAR(100),                              -- биржевой id открывающего ордера (строка)
    close_order_id VARCHAR(100),                             -- биржевой id закрывающего ордера (строка)
    open_price DECIMAL(20, 6),                               -- на реальном пути NULL
    close_price DECIMAL(20, 6),                              -- на реальном пути NULL
    commission DECIMAL(20, 6),                               -- на реальном пути NULL
    pnl DECIMAL(20, 6),                                      -- на реальном пути NULL
    exchange VARCHAR(50) NOT NULL DEFAULT 'finam',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Индекс для восстановления открытых позиций по инструменту робота
CREATE INDEX idx_finam_positions_robot_open ON public.finam_positions (robot_id, is_open);
CREATE INDEX idx_finam_positions_symbol ON public.finam_positions (symbol);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.finam_positions;
-- +goose StatementEnd
