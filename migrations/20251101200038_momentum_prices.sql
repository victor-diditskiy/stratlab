-- +goose Up
-- +goose StatementBegin
create table momentum_prices (
    id bigserial primary key,
    ticker text not null,
    opening_date text,
    opening_datetime timestamp,

    period_7d_closing_date timestamp not null,
    period_7d_open_price float not null,
    period_7d_close_price float not null,
    period_7d_profit float not null,

    period_14d_closing_date timestamp not null,
    period_14d_open_price float not null,
    period_14d_close_price float not null,
    period_14d_profit float not null,

    period_30d_closing_date timestamp not null,
    period_30d_open_price float not null,
    period_30d_close_price float not null,
    period_30d_profit float not null,

    period_90d_closing_date timestamp not null,
    period_90d_open_price float not null,
    period_90d_close_price float not null,
    period_90d_profit float not null,

    period_180d_closing_date timestamp not null,
    period_180d_open_price float not null,
    period_180d_close_price float not null,
    period_180d_profit float not null

);

create unique index momentum_prices_ticker_and_opening_date_ids on momentum_prices(ticker, opening_date)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop  table momentum_prices;
-- +goose StatementEnd
