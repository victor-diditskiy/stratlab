-- +goose Up
-- +goose StatementBegin
-- Migration: t-53 phase-1 task-1.1 — account-level raw trade ledger и durable реестр source passes.
-- Требования t-53 (requirements r6): REQ-001 (сохранение факта до атрибуции), REQ-004 (attribution
-- status), REQ-009 (неизменяемый первый durable intake), REQ-017/019 (provenance и реестр проходов).
-- Identity — (account_id, broker_trade_id), арбитраж по IDENTITY-REQ-009 (REQ-002, CON-001).
-- quantity/price — точный NUMERIC (decimal по значению); normalized_payload — версионированный
-- нормализованный payload (без сырых брокерских данных). Retention не заявлен (CON-011 r6).

CREATE TABLE public.finam_raw_trades (
    id BIGSERIAL PRIMARY KEY,
    account_id TEXT NOT NULL CHECK (account_id <> ''),
    broker_trade_id TEXT NOT NULL CHECK (broker_trade_id <> ''),
    broker_order_id TEXT CHECK (broker_order_id IS NULL OR broker_order_id <> ''),
    symbol TEXT NOT NULL CHECK (symbol <> ''),
    side TEXT NOT NULL CHECK (side <> ''),
    quantity NUMERIC NOT NULL,
    price NUMERIC NOT NULL,
    broker_transaction_at TIMESTAMP WITH TIME ZONE NOT NULL,
    first_received_at TIMESTAMP WITH TIME ZONE NOT NULL,
    source_kind TEXT NOT NULL CHECK (source_kind IN ('live', 'catch-up', 'replay')),
    generation_id TEXT CHECK (generation_id IS NULL OR generation_id <> ''),
    attribution_status TEXT NOT NULL DEFAULT 'unresolved'
        CHECK (attribution_status IN ('unresolved', 'attributed', 'external', 'conflict')),
    payload_version INTEGER NOT NULL CHECK (payload_version > 0),
    normalized_payload JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_t53_raw_trade_identity UNIQUE (account_id, broker_trade_id)
);

CREATE INDEX idx_t53_raw_trade_account_status ON public.finam_raw_trades (account_id, attribution_status);
CREATE INDEX idx_t53_raw_trade_account_received ON public.finam_raw_trades (account_id, first_received_at);

-- Неизменяемость исходного факта и first_received_at обеспечивает store API.

-- Durable реестр source passes (REQ-019, requirements r6; план r2 task-1.1): coordinator фиксирует
-- источник, generation, границы и outcome каждого прохода (live/catch-up/replay). Overlapping
-- generations наблюдаемы и не превращаются в silent success (AC-EDGE-007/008). Логи не являются
-- единственным носителем фиксации. Retention реестра не заявлен (CON-011 r6).
CREATE TABLE public.finam_raw_source_passes (
    id BIGSERIAL PRIMARY KEY,
    account_id TEXT NOT NULL CHECK (account_id <> ''),
    source_kind TEXT NOT NULL CHECK (source_kind IN ('live', 'catch-up', 'replay')),
    generation_id TEXT CHECK (generation_id IS NULL OR generation_id <> ''),
    started_at TIMESTAMP WITH TIME ZONE NOT NULL,
    finished_at TIMESTAMP WITH TIME ZONE,
    outcome TEXT NOT NULL DEFAULT 'running' CHECK (outcome IN ('running', 'completed', 'failed')),
    pass_meta JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_t53_source_pass_finished CHECK ((outcome = 'running') = (finished_at IS NULL))
);

CREATE INDEX idx_t53_source_pass_account_started ON public.finam_raw_source_passes (account_id, started_at);

COMMENT ON TABLE public.finam_raw_source_passes IS
    't-53 REQ-019: durable реестр source passes (account, source_kind, generation_id, границы, outcome). Retention не заявлен (CON-011 r6).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.finam_raw_source_passes;
DROP TABLE IF EXISTS public.finam_raw_trades;
-- +goose StatementEnd
