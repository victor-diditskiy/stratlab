-- +goose Up
ALTER TABLE securities ADD COLUMN step_price NUMERIC NULL;

-- +goose Down
-- Обратная миграция запрещена после заполнения: требуется явный forward-fix.
SELECT 1 / CASE WHEN COUNT(step_price) = 0 THEN 1 ELSE 0 END FROM securities;
ALTER TABLE securities DROP COLUMN step_price;
