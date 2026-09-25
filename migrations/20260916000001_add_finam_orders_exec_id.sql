-- +goose Up
-- +goose StatementBegin
-- T-42 (баг №2): у одной биржевой заявки брокер держит два id — OrderId и ExecId — и в разных
-- источниках отдаёт их несимметрично (на Place часто только ExecId, в stream — связку обоих).
-- Добавляем альтернативный ключ exec_id (nullable): order_id остаётся ключом строки, связка
-- (OrderId, ExecId) одной заявки живёт в записи и позволяем матчинг по любому из двух id.
ALTER TABLE public.finam_orders ADD COLUMN exec_id TEXT;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.finam_orders DROP COLUMN exec_id;

-- +goose StatementEnd
