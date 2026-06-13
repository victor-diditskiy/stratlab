-- +goose Up
-- +goose StatementBegin
ALTER TABLE securities ADD COLUMN price_step float8 NULL;

update securities set price_step = 0.001  where instrument_type = 'CNY';
update securities set price_step = 1 where instrument_type = 'Si';
update securities set price_step = 1 where instrument_type = 'GAZR';
update securities set price_step = 1 where instrument_type = 'Gold';
update securities set price_step = 1 where instrument_type = 'SBRF';
update securities set price_step = 1 where instrument_type = 'SILV';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE securities DROP COLUMN price_step;
-- +goose StatementEnd