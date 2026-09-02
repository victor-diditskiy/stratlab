-- +goose Up
-- +goose StatementBegin
-- T-21 (решение на этапе исполнения): PositionID заявки обязателен (string + NOT NULL).
-- Каждая заявка принадлежит позиции; в новом флоу PositionID приносится в
-- ExecutionRequest.PositionID и проставляется при CreateOrder. Колонка становится VARCHAR(100)
-- (а не UUID), чтобы допускать "" у легаси-ордеров синка (order-first: на создании открывающего
-- ордера позиция ещё не открыта), и FK к finam_positions(id) (UUID) снимается — position_id —
-- строковая ссылка, консистентна с open_order_id/close_order_id; referential integrity живёт на
-- уровне приложения (PositionID заполняет PM через ExecutionRequest).

-- Снять FK (мешает смене типа UUID → VARCHAR).
ALTER TABLE public.finam_orders DROP CONSTRAINT IF EXISTS finam_orders_position_id_fkey;

-- Тип UUID → VARCHAR(100).
ALTER TABLE public.finam_orders ALTER COLUMN position_id TYPE VARCHAR(100);

-- Backfill legacy-строк без позиции: "" вместо NULL (затем NOT NULL).
UPDATE public.finam_orders SET position_id = '' WHERE position_id IS NULL;

ALTER TABLE public.finam_orders ALTER COLUMN position_id SET NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.finam_orders ALTER COLUMN position_id DROP NOT NULL;
ALTER TABLE public.finam_orders ALTER COLUMN position_id TYPE UUID
    USING (NULLIF(position_id, '')::uuid);
ALTER TABLE public.finam_orders
    ADD CONSTRAINT finam_orders_position_id_fkey
        FOREIGN KEY (position_id) REFERENCES public.finam_positions(id) ON DELETE SET NULL;

-- +goose StatementEnd
