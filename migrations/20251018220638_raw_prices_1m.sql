-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
-- +goose StatementEnd

create table raw_prices_1m
(
    id       bigserial primary key,
    ticker   text                     not null references securities (trade_code),
    datetime timestamp with time zone not null,
    open     float                    not null,
    high     float                    not null,
    low      float                    not null,
    close    float                    not null,
    volume   bigint                   not null,
    value    float                   not null
);

create index id_raw_prices_1m_datetime on raw_prices_1m (datetime);
create unique index id_raw_prices_1m_ticker_and_datetime on raw_prices_1m (ticker, datetime);

-- +goose Down
-- +goose StatementBegin
drop table raw_prices_1m;
-- +goose StatementEnd
