-- +goose Up
-- +goose StatementBegin
-- Migration: t-34 — трейд-лента (finam_trades) и колонки цен/агрегатов позиции
-- (spec/t-34. trade-stream-metrics, task-1.1; R4.1: цены/profit — float, size/объёмы — decimal NUMERIC)
-- close_price/commission НЕ удаляются (совместимость читателей, §10); pnl сохраняется (аддитивно).

-- (1) finam_orders: объёмы на NUMERIC (дробный контракт, phase-0 task-0.3)
ALTER TABLE public.finam_orders
    ALTER COLUMN quantity TYPE NUMERIC(20,6) USING quantity::numeric,
    ALTER COLUMN filled_quantity TYPE NUMERIC(20,6) USING filled_quantity::numeric;

-- (2) finam_positions: сигнальные/исполнительские цены, агрегаты, size.
-- Цены signal_*/fill/profit/slippage — DOUBLE PRECISION (float, R4.1); size — NUMERIC (decimal, §10).
ALTER TABLE public.finam_positions
    ADD COLUMN size NUMERIC(20,6),
    ADD COLUMN signal_entry_price DOUBLE PRECISION,
    ADD COLUMN signal_exit_price DOUBLE PRECISION,
    ADD COLUMN entry_fill_price DOUBLE PRECISION,
    ADD COLUMN exit_fill_price DOUBLE PRECISION,
    ADD COLUMN profit DOUBLE PRECISION,
    ADD COLUMN slippage_entry DOUBLE PRECISION,
    ADD COLUMN slippage_exit DOUBLE PRECISION;

-- (3) finam_trades: append-only трейд-лента (task-1.2/phase-2 — единый автор метрик, треб. 20).
-- position_id NOT NULL; БЕЗ FK (позиция может быть удалена; лента — источник истины исполнений).
-- trade_id — ключ идемпотентности (INSERT ... ON CONFLICT DO NOTHING).
CREATE TABLE IF NOT EXISTS public.finam_trades (
    trade_id VARCHAR(100) NOT NULL UNIQUE,          -- биржевой id сделки
    order_id VARCHAR(100),                          -- биржевой id заявки (атрибуция order_id → позиция)
    position_id UUID NOT NULL,                      -- id позиции (обязателен)
    comment VARCHAR(255),                           -- метка robotID:positionID:side (фолбэк атрибуции)
    robot_id UUID NOT NULL,                         -- атрибуция робота
    run_id UUID,                                    -- запуск робота
    symbol VARCHAR(100) NOT NULL,                   -- тикер@борд
    side VARCHAR(20),                               -- сторона сделки (ТОЛЬКО хранение; классификация — по order_id)
    price DOUBLE PRECISION NOT NULL,                -- цена исполнения (float, R4.1)
    size NUMERIC(20,6) NOT NULL,                    -- объём сделки (decimal, §10; магнитуда, направление — side)
    transact_at TIMESTAMP WITH TIME ZONE NOT NULL,  -- момент сделки
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_finam_trades_position_id ON public.finam_trades (position_id);
CREATE INDEX idx_finam_trades_order_id ON public.finam_trades (order_id);
CREATE INDEX idx_finam_trades_trade_id ON public.finam_trades (trade_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.finam_trades;
ALTER TABLE public.finam_positions
    DROP COLUMN IF EXISTS size,
    DROP COLUMN IF EXISTS signal_entry_price,
    DROP COLUMN IF EXISTS signal_exit_price,
    DROP COLUMN IF EXISTS entry_fill_price,
    DROP COLUMN IF EXISTS exit_fill_price,
    DROP COLUMN IF EXISTS profit,
    DROP COLUMN IF EXISTS slippage_entry,
    DROP COLUMN IF EXISTS slippage_exit;
ALTER TABLE public.finam_orders
    ALTER COLUMN quantity TYPE BIGINT USING quantity::bigint,
    ALTER COLUMN filled_quantity TYPE BIGINT USING filled_quantity::bigint;
-- +goose StatementEnd
