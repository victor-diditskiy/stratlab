-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
-- +goose StatementEnd

create table daily_prices (
                               id bigserial primary key,
                               ticker text not null references securities(trade_code),
                               datetime timestamp with time zone not null,
                               open float not null,
                               high float not null,
                               low float not null,
                               close float not null,
                               volume bigint not null,
                               liquidity float not null
);

create index id_daily_prices_datetime on daily_prices (datetime);
create unique index id_daily_prices_ticker_and_datetime on daily_prices (ticker, datetime);

-- +goose Down
-- +goose StatementBegin
drop table daily_prices;
-- +goose StatementEnd