-- +goose Up
-- +goose StatementBegin
-- Migration: t-53 phase-1 task-1.2 — audit-реестр external dispositions (минимальный контракт
-- REQ-011/CON-010). Каждое решение имеет обязательные source, actor, time (occurred_at) и reason;
-- решение account-scoped и идемпотентно по стабильному ключу (account_id, broker_trade_id,
-- disposition_key). Конфликтующее disposition НЕ заменяет сохранённое (CON-010/REQ-011):
-- уникальный индекс исключает вторую запись с тем же ключом, сравнение содержимого выполняет store.
-- Ролевая модель авторизации вне минимального контракта (CON-008).

CREATE TABLE public.finam_raw_trade_dispositions (
    id BIGSERIAL PRIMARY KEY,
    account_id TEXT NOT NULL CHECK (account_id <> ''),
    broker_trade_id TEXT NOT NULL CHECK (broker_trade_id <> ''),
    disposition_key TEXT NOT NULL CHECK (disposition_key <> ''),
    disposition TEXT NOT NULL DEFAULT 'external' CHECK (disposition IN ('external')),
    source TEXT NOT NULL CHECK (source <> ''),
    actor TEXT NOT NULL CHECK (actor <> ''),
    occurred_at TIMESTAMP WITH TIME ZONE NOT NULL,
    reason TEXT NOT NULL CHECK (reason <> ''),
    payload JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_t53_raw_trade_disposition_key UNIQUE (account_id, broker_trade_id, disposition_key)
);

CREATE INDEX idx_t53_raw_trade_disposition_account ON public.finam_raw_trade_dispositions (account_id, created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.finam_raw_trade_dispositions;
-- +goose StatementEnd
