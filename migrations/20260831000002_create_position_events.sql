-- +goose Up
-- +goose StatementBegin
-- T-21 (треб. 25/26b–26f): неизменяемый (append-only) журнал переходов позиции (audit-trail).
-- Каждая запись фиксирует переход from_status → to_status; без UPDATE/DELETE (конвенция).
-- finam_positions остаётся источником истины; position_events — история для аудита/отладки.

CREATE TABLE IF NOT EXISTS public.position_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    position_id VARCHAR(100) NOT NULL,          -- позиция, к которой относится переход
    robot_id VARCHAR(100) NOT NULL,             -- робот (id-строка, как в finam_positions)
    run_id VARCHAR(100),                        -- запуск (id-строка)
    symbol VARCHAR(100) NOT NULL,               -- тикер@борд
    from_status VARCHAR(20),                    -- исходный статус (для создания — NULL)
    to_status VARCHAR(20) NOT NULL,             -- целевой статус: draft/open/closed/failed
    event_time TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    request_id VARCHAR(100),                    -- сквозная трассировка сигнал→исполнение (A1)
    order_id VARCHAR(100)                       -- при наличии: открывающий/закрывающий ордер
);

CREATE INDEX idx_position_events_position ON public.position_events (position_id);
CREATE INDEX idx_position_events_robot ON public.position_events (robot_id);
CREATE INDEX idx_position_events_symbol ON public.position_events (symbol);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.position_events;

-- +goose StatementEnd
