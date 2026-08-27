-- +goose Up
-- +goose StatementBegin
-- Migration: Create finam_orders table (R3.3 — логирование ордеров, идемпотентность по order_id)

CREATE TABLE IF NOT EXISTS public.finam_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id VARCHAR(100) NOT NULL UNIQUE,                    -- биржевой id ордера; ключ идемпотентности (AC-EDGE.5)
    robot_id UUID REFERENCES public.robots(id) ON DELETE CASCADE,
    run_id UUID REFERENCES public.robot_runs(id) ON DELETE SET NULL,
    position_id UUID REFERENCES public.finam_positions(id) ON DELETE SET NULL,
    side VARCHAR(20) NOT NULL,                                -- из orders.Order.Side
    symbol VARCHAR(100) NOT NULL,
    status VARCHAR(255),                                      -- из OrderState.Status на момент размещения (AC-EDGE.3)
    quantity BIGINT NOT NULL DEFAULT 0,
    filled_quantity BIGINT NOT NULL DEFAULT 0,                -- из OrderState.ExecutedQuantity на момент размещения
    transact_at TIMESTAMP WITH TIME ZONE,                     -- из OrderState.TransactAt
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Индексы для выборки ордеров по роботу и позиции
CREATE INDEX idx_finam_orders_robot_id ON public.finam_orders (robot_id);
CREATE INDEX idx_finam_orders_position_id ON public.finam_orders (position_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.finam_orders;
-- +goose StatementEnd
