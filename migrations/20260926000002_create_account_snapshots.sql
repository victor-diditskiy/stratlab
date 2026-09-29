-- +goose Up
-- +goose StatementBegin
-- Migration: t-35 — account-streaming, актуальный снепшот счёта.
-- spec/t-35. account-streaming (phase-1, task-1.1; require 10/12). Один снепшот на счёт (PK account_id).
-- seq — чекпоинт = seq последнего сохранённого события; payload — ЕДИНАЯ сериализация AccountState
-- (снепшот == payload последнего события, без пере-сериализации). Материализованные колонки
-- equity/unrealized_profit — только здесь (require 12), канон — payload (AC-HAPPY.4/5).

CREATE TABLE IF NOT EXISTS public.account_snapshots (
    account_id        VARCHAR(100) PRIMARY KEY,      -- FINAM_ACCOUNT_ID
    seq               BIGINT NOT NULL,               -- чекпоинт = seq последнего события
    event_id          BIGINT NOT NULL REFERENCES public.account_events(id),
    equity            NUMERIC,                       -- материализованная (канон — payload)
    unrealized_profit NUMERIC,                       -- материализованная (канон — payload)
    payload           JSONB NOT NULL,                -- единая сериализация AccountState (== payload события)
    calculated_at     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.account_snapshots;
-- +goose StatementEnd
