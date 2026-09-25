-- +goose Up
-- +goose StatementBegin
-- T-32 (терминология, req 15): статус открывающей заявки в БД называется только 'opening'.
-- Без DDL-изменений колонки (status VARCHAR(20) без CHECK, t-21): data-миграция pending → opening.
UPDATE public.finam_positions SET status = 'opening' WHERE status = 'pending';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE public.finam_positions SET status = 'pending' WHERE status = 'opening';

-- +goose StatementEnd
