-- +goose Up
-- +goose StatementBegin
create table trading_dates (
    date date primary key
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table trading_dates;
-- +goose StatementEnd
