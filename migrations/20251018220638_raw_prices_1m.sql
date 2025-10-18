-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
-- +goose StatementEnd

create table raw_prices_1m (
    id bigserial primary key,
    ticker text not null references securities(trade_code),
    datetime timestamp not null,
    open float not null,
    high float not null,
    low float not null,
    close float not null,
    volume bigint not null
);

create index id_raw_prices_1m on raw_prices_1m (datetime);

-- +goose Down
-- +goose StatementBegin
drop table raw_prices_1m;
-- +goose StatementEnd
