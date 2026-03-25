-- +goose Up
-- +goose StatementBegin
alter table raw_prices_1m add column candle_num integer default -1;

create index id_candle_num_raw_prices_1m on raw_prices_1m(ticker, candle_num);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop index id_candle_num_raw_prices_1m;

alter table raw_prices_1m drop column candle_num;
-- +goose StatementEnd
