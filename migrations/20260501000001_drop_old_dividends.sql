-- +goose Up
-- +goose StatementBegin
DROP TABLE IF EXISTS dividends;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Восстановление не требуется - таблица была удалена
-- +goose StatementEnd