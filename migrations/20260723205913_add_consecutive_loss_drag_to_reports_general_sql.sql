-- +goose Up
-- +goose StatementBegin
alter table reports_general add column consecutive_loss_drag float;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table reports_general drop column consecutive_loss_drag;
-- +goose StatementEnd
