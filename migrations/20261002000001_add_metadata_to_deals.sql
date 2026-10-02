-- +goose Up
-- +goose StatementBegin
ALTER TABLE public.deals
    ADD COLUMN metadata JSONB NOT NULL DEFAULT '{}'::jsonb;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.deals
    DROP COLUMN metadata;
-- +goose StatementEnd
