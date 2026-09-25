-- +goose Up
-- +goose StatementBegin
-- Харденинг журнала position_events (t-45): request_id — «сквозная трассировка сигнал→исполнение»,
-- но в него же кладётся диагностический reason перехода (см. PositionStore.MarkFailed: requestID
-- события = reason, который может быть произвольной строкой из ExecutionResult). Значение длиннее
-- VARCHAR(100) приводило к SQLSTATE 22001 (string_data_right_truncation) в insertEvent и падению робота
-- при откатке открытия (applyOpenResult → MarkFailed). Журнал аудита не должен ронять операцию —
-- расширяем колонку до TEXT.
ALTER TABLE public.position_events ALTER COLUMN request_id TYPE TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- ВНИМАНИЕ: откат в VARCHAR(100) возможен только если в колонке нет значений длиннее 100 символов;
-- иначе ALTER упадёт. При наличии таковых down-миграцию нужно выполнять после чистки/сокращения.
ALTER TABLE public.position_events ALTER COLUMN request_id TYPE VARCHAR(100);
-- +goose StatementEnd
