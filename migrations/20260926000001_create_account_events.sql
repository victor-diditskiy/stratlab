-- +goose Up
-- +goose StatementBegin
-- Migration: t-35 — account-streaming, журнал события счёта (event sourcing).
-- spec/t-35. account-streaming (phase-1, task-1.1; require 12). Append-only журнал срезов состояния
-- счёта: пишутся ТОЛЬКО изменённые кадры (reducer), канон данных — payload (JSONB). seq — монотонный
-- per-account, генерится в reducer (НЕ SQL-последовательность): UNIQUE(account_id, seq) — контракт
-- монотонности и идемпотентности дедупа (AC-HAPPY.7). История безлимитная (без ретенции, AC-ERR-нет).

CREATE TABLE IF NOT EXISTS public.account_events (
    id BIGSERIAL PRIMARY KEY,                        -- внутренний id (FK из account_snapshots.event_id)
    account_id VARCHAR(100) NOT NULL,                -- FINAM_ACCOUNT_ID
    seq BIGINT NOT NULL,                             -- монотонный per-account (генерация в reducer)
    occurred_at TIMESTAMP WITH TIME ZONE NOT NULL,   -- время приёма кадра в reducer (proto среза времени не даёт)
    payload JSONB NOT NULL,                          -- полный нормализованный срез счёта (канон)
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT account_events_unique_account_seq UNIQUE (account_id, seq)
);

-- Индекс выборки сортировкой по seq (ListEvents/Replay — пагинация afterSeq/limit).
CREATE INDEX idx_account_events_account_seq ON public.account_events (account_id, seq);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.account_events;
-- +goose StatementEnd
