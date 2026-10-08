-- +goose Up
-- +goose StatementBegin
ALTER TABLE public.finam_orders
    ALTER COLUMN filled_quantity TYPE NUMERIC;

ALTER TABLE public.finam_order_identities
    ALTER COLUMN observed_filled_quantity TYPE NUMERIC;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION 'T-58 exact decimal DOWN migration is forbidden; use a forward migration';
END $$;
-- +goose StatementEnd
