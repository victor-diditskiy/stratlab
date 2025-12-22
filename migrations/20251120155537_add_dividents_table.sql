-- +goose Up
-- +goose StatementBegin
create table dividends (
    id bigserial primary key,
    ticker text,
    period text,
    value float,
    profit float,
    last_date_to_buy text not null,
    close_register_date text not null,
    pay_untill text not null,
    share_price float
);

create index dividends_last_date_to_buy_idx on dividends(last_date_to_buy);
alter table dividends add constraint dividends_ticker foreign key (ticker) references securities (trade_code);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop index dividends_last_date_to_buy_idx;
drop table dividends;
-- +goose StatementEnd
