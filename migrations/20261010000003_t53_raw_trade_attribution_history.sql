-- +goose Up
-- +goose StatementBegin
-- Migration: t-53 phase-3 task-3.1 — история переходов attribution-статуса raw-фактов.
-- Требования t-53 (requirements r6): REQ-004 (статус-машина unresolved/attributed/external/conflict),
-- REQ-009 (при выходе из quarantine сохраняется время и полная attribution latency; позднее
-- contradictory evidence сохраняет первоначальную историю), REQ-011 (audit external disposition),
-- REQ-015 (арбитраж конкурентов фиксирует один победивший переход). Вставка истории АТОМАРНА с
-- CAS-переходом статуса: store выполняет UPDATE finam_raw_trades ... WHERE attribution_status=expected
-- и INSERT в эту таблицу в одной транзакции (internal/store/finam_raw_trade_attribution.go).
-- evidence — JSONB (причина/источник перехода: resolver evidence, disposition key, conflict details);
-- NULL допустим для легаси-переходов без evidence (старые CAS-методы store). conflict — терминальный
-- до отдельного аудированного разрешения (вне scope T-53), но запись новых conflict-переходов
-- (появление новых противоречивых evidence) не блокируется. Retention не заявлен (CON-011 r6).

CREATE TABLE public.finam_raw_trade_attribution_history (
    id BIGSERIAL PRIMARY KEY,
    account_id TEXT NOT NULL CHECK (account_id <> ''),
    broker_trade_id TEXT NOT NULL CHECK (broker_trade_id <> ''),
    from_status TEXT NOT NULL CHECK (from_status IN ('unresolved', 'attributed', 'external', 'conflict')),
    to_status TEXT NOT NULL CHECK (to_status IN ('unresolved', 'attributed', 'external', 'conflict')),
    evidence JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_t53_raw_trade_attribution_history ON public.finam_raw_trade_attribution_history
    (account_id, broker_trade_id, created_at, id);

COMMENT ON TABLE public.finam_raw_trade_attribution_history IS
    't-53 REQ-004/009/011/015: история переходов attribution-статуса raw-факта (evidence перехода, полная attribution latency). Пишется атомарно с CAS-переходом finam_raw_trades.attribution_status. Retention не заявлен (CON-011 r6).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.finam_raw_trade_attribution_history;
-- +goose StatementEnd
