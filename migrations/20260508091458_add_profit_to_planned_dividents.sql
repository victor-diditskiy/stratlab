-- +goose Up
-- +goose StatementBegin
alter table planned_dividends add column profit float;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table planned_dividends drop column profit;
-- +goose StatementEnd
