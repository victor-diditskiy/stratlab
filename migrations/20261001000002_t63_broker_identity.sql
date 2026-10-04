-- +goose Up
-- +goose StatementBegin
-- T-63 D3: typed broker identity. Legacy payload остаётся отдельной source history.

ALTER TABLE public.finam_orders RENAME COLUMN order_id TO source_order_id;
ALTER TABLE public.finam_orders RENAME COLUMN exec_id TO source_exec_id;
ALTER TABLE public.finam_orders ALTER COLUMN source_order_id DROP NOT NULL;
ALTER TABLE public.finam_orders ALTER COLUMN position_id DROP NOT NULL;
ALTER TABLE public.finam_orders DROP CONSTRAINT IF EXISTS finam_orders_order_id_key;

CREATE TABLE public.finam_order_identities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id TEXT NOT NULL CHECK (account_id <> ''),
    order_id TEXT,
    exec_id TEXT,
    robot_id UUID,
    position_id TEXT,
    run_id UUID,
    symbol TEXT,
    side TEXT,
    observed_filled_quantity NUMERIC(20,6),
    primary_order_row_id UUID,
    unresolved_legacy BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT chk_t63_identity_order_nonempty CHECK (order_id IS NULL OR order_id <> ''),
    CONSTRAINT chk_t63_identity_exec_nonempty CHECK (exec_id IS NULL OR exec_id <> ''),
    CONSTRAINT chk_t63_runtime_identity_has_alias CHECK (unresolved_legacy OR order_id IS NOT NULL OR exec_id IS NOT NULL),
    CONSTRAINT uq_t63_identity_account_id UNIQUE (account_id, id)
);

CREATE UNIQUE INDEX uq_t63_identity_order
    ON public.finam_order_identities(account_id, order_id) WHERE order_id IS NOT NULL;
CREATE UNIQUE INDEX uq_t63_identity_exec
    ON public.finam_order_identities(account_id, exec_id) WHERE exec_id IS NOT NULL;
CREATE INDEX idx_t63_identity_position
    ON public.finam_order_identities(account_id, robot_id, position_id);

ALTER TABLE public.finam_orders
    ADD COLUMN identity_id UUID,
    ADD COLUMN legacy_source BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN legacy_identity_unresolved BOOLEAN NOT NULL DEFAULT false;

-- Тип raw старого writer без доказанного E неизвестен независимо от соседних строк.
UPDATE public.finam_orders
SET legacy_identity_unresolved = (NULLIF(source_exec_id, '') IS NULL);

-- Противоречащие доказанные пары нельзя автоматически сливать.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM public.finam_orders
        WHERE NULLIF(source_exec_id, '') IS NOT NULL
          AND NULLIF(source_order_id, '') IS NOT NULL
          AND source_order_id <> source_exec_id
        GROUP BY account_id, source_order_id
        HAVING count(DISTINCT source_exec_id) > 1
    ) OR EXISTS (
        SELECT 1
        FROM public.finam_orders
        WHERE NULLIF(source_exec_id, '') IS NOT NULL
          AND NULLIF(source_order_id, '') IS NOT NULL
          AND source_order_id <> source_exec_id
        GROUP BY account_id, source_exec_id
        HAVING count(DISTINCT source_order_id) > 1
    ) THEN
        RAISE EXCEPTION 't63: conflicting proved legacy O/E pairs';
    END IF;
    IF EXISTS (
        SELECT 1
        FROM public.finam_orders
        WHERE NULLIF(source_exec_id, '') IS NOT NULL
        GROUP BY account_id, source_exec_id
        HAVING count(DISTINCT robot_id) FILTER (WHERE robot_id IS NOT NULL) > 1
            OR count(DISTINCT position_id) FILTER (WHERE position_id IS NOT NULL) > 1
            OR count(DISTINCT run_id) FILTER (WHERE run_id IS NOT NULL) > 1
    ) THEN
        RAISE EXCEPTION 't63: conflicting legacy identity group owners';
    END IF;
END $$;

-- Alias evidence агрегируется по всей E-группе; primary payload выбирается отдельно.
-- Любой непустой source_exec_id имеет доказанный тип E. O доказан только у пары O!=E.
WITH legacy_primary AS (
    SELECT DISTINCT ON (account_id, source_exec_id)
        account_id, source_exec_id, id AS primary_id
    FROM public.finam_orders
    WHERE NULLIF(source_exec_id, '') IS NOT NULL
    ORDER BY account_id, source_exec_id, transact_at DESC NULLS LAST, created_at DESC, id ASC
), legacy_groups AS (
    SELECT account_id, source_exec_id,
        min(NULLIF(source_order_id, '')) FILTER (
            WHERE NULLIF(source_order_id, '') IS NOT NULL AND source_order_id <> source_exec_id
        ) AS proved_order_id,
        (array_agg(robot_id) FILTER (WHERE robot_id IS NOT NULL))[1] AS robot_id,
        (array_agg(position_id) FILTER (WHERE position_id IS NOT NULL))[1] AS position_id,
        (array_agg(run_id) FILTER (WHERE run_id IS NOT NULL))[1] AS run_id,
        (array_agg(symbol) FILTER (WHERE symbol IS NOT NULL))[1] AS symbol,
        (array_agg(side) FILTER (WHERE side IS NOT NULL))[1] AS side,
        max(filled_quantity) AS observed_filled_quantity
    FROM public.finam_orders
    WHERE NULLIF(source_exec_id, '') IS NOT NULL
    GROUP BY account_id, source_exec_id
)
INSERT INTO public.finam_order_identities
    (id, account_id, order_id, exec_id, robot_id, position_id, run_id, symbol, side,
     observed_filled_quantity, unresolved_legacy)
SELECT p.primary_id, g.account_id, g.proved_order_id, g.source_exec_id,
       g.robot_id, NULLIF(g.position_id::text, ''), g.run_id, g.symbol, g.side,
       g.observed_filled_quantity, false
FROM legacy_groups g
JOIN legacy_primary p USING (account_id, source_exec_id);

UPDATE public.finam_orders o
SET identity_id = i.id, legacy_source = true
FROM public.finam_order_identities i
WHERE i.account_id = o.account_id AND i.exec_id = NULLIF(o.source_exec_id, '');

-- Raw-only/empty legacy не получает broker aliases и не группируется по совпадающей строке.
INSERT INTO public.finam_order_identities
    (id, account_id, robot_id, position_id, run_id, symbol, side,
     observed_filled_quantity, unresolved_legacy)
SELECT id, account_id, robot_id, NULLIF(position_id::text, ''), run_id, symbol, side,
       filled_quantity, true
FROM public.finam_orders
WHERE identity_id IS NULL;

UPDATE public.finam_orders o
SET identity_id = o.id, legacy_source = true
WHERE identity_id IS NULL;

ALTER TABLE public.finam_orders ALTER COLUMN identity_id SET NOT NULL;
ALTER TABLE public.finam_orders
    ADD CONSTRAINT uq_t63_order_identity_row UNIQUE (account_id, identity_id, id),
    ADD CONSTRAINT fk_t63_order_identity
        FOREIGN KEY (account_id, identity_id)
        REFERENCES public.finam_order_identities(account_id, id) DEFERRABLE INITIALLY DEFERRED;

-- Канонический payload выбирается детерминированно, исходные строки не удаляются.
UPDATE public.finam_order_identities i
SET primary_order_row_id = p.id
FROM (
    SELECT DISTINCT ON (account_id, identity_id) account_id, identity_id, id
    FROM public.finam_orders
    ORDER BY account_id, identity_id, transact_at DESC NULLS LAST, created_at DESC, id ASC
) p
WHERE p.account_id = i.account_id AND p.identity_id = i.id;

ALTER TABLE public.finam_order_identities
    ADD CONSTRAINT fk_t63_identity_primary_payload
        FOREIGN KEY (account_id, id, primary_order_row_id)
        REFERENCES public.finam_orders(account_id, identity_id, id)
        DEFERRABLE INITIALLY DEFERRED;

CREATE INDEX idx_t63_orders_identity ON public.finam_orders(account_id, identity_id);

ALTER TABLE public.finam_positions
    ADD COLUMN open_order_identity_id UUID,
    ADD COLUMN close_order_identity_id UUID;

UPDATE public.finam_positions p
SET open_order_identity_id = x.identity_id
FROM (
    SELECT account_id, position_id, source_order_id, min(identity_id::text)::uuid AS identity_id
    FROM public.finam_orders
    GROUP BY account_id, position_id, source_order_id
    HAVING count(DISTINCT identity_id) = 1
) x
WHERE x.account_id = p.account_id AND x.position_id::text = p.id::text
  AND x.source_order_id = p.open_order_id;

UPDATE public.finam_positions p
SET close_order_identity_id = x.identity_id
FROM (
    SELECT account_id, position_id, source_order_id, min(identity_id::text)::uuid AS identity_id
    FROM public.finam_orders
    GROUP BY account_id, position_id, source_order_id
    HAVING count(DISTINCT identity_id) = 1
) x
WHERE x.account_id = p.account_id AND x.position_id::text = p.id::text
  AND x.source_order_id = p.close_order_id;

ALTER TABLE public.finam_positions
    ADD CONSTRAINT fk_t63_position_open_identity FOREIGN KEY (account_id, open_order_identity_id)
        REFERENCES public.finam_order_identities(account_id, id),
    ADD CONSTRAINT fk_t63_position_close_identity FOREIGN KEY (account_id, close_order_identity_id)
        REFERENCES public.finam_order_identities(account_id, id);

ALTER TABLE public.position_events ADD COLUMN order_identity_id UUID;

ALTER TABLE public.finam_trades
    ADD COLUMN order_identity_id UUID,
    ADD COLUMN legacy_source BOOLEAN NOT NULL DEFAULT false;
UPDATE public.finam_trades SET legacy_source = true;
ALTER TABLE public.finam_trades DROP CONSTRAINT IF EXISTS finam_trades_trade_id_key;
ALTER TABLE public.finam_trades ADD CONSTRAINT uq_t63_trade_account_id UNIQUE(account_id, trade_id);

UPDATE public.finam_trades t
SET order_identity_id = i.id
FROM public.finam_order_identities i
WHERE i.account_id = t.account_id AND i.order_id = NULLIF(t.order_id, '')
  AND (i.position_id IS NULL OR i.position_id = t.position_id::text)
  AND NOT i.unresolved_legacy;

ALTER TABLE public.finam_trades
    ADD CONSTRAINT fk_t63_trade_identity FOREIGN KEY (account_id, order_identity_id)
        REFERENCES public.finam_order_identities(account_id, id);
CREATE INDEX idx_t63_trades_identity ON public.finam_trades(account_id, order_identity_id);

CREATE INDEX idx_t63_unknown_source_raw
    ON public.finam_orders(account_id, source_order_id)
    WHERE legacy_identity_unresolved;
CREATE INDEX idx_t63_unknown_source_position
    ON public.finam_orders(account_id, position_id)
    WHERE legacy_identity_unresolved;

-- Marker и исходная unknown history неизменны; проверка не исчезает между read и write.
CREATE OR REPLACE FUNCTION public.t63_guard_unknown_source() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.legacy_identity_unresolved THEN
            RAISE EXCEPTION 't63: unresolved source history prevents delete';
        END IF;
        RETURN OLD;
    END IF;
    IF TG_OP = 'INSERT' THEN
        IF NEW.legacy_identity_unresolved THEN
            RAISE EXCEPTION 't63: runtime cannot create unresolved source';
        END IF;
    ELSE
        IF NEW.legacy_identity_unresolved IS DISTINCT FROM OLD.legacy_identity_unresolved THEN
            RAISE EXCEPTION 't63: unresolved source marker is immutable';
        END IF;
        IF OLD.legacy_identity_unresolved AND NEW IS DISTINCT FROM OLD THEN
            RAISE EXCEPTION 't63: unresolved source history is immutable';
        END IF;
    END IF;
    RETURN NEW;
END $$ LANGUAGE plpgsql;

CREATE TRIGGER trg_t63_order_unknown_source BEFORE INSERT OR UPDATE OR DELETE ON public.finam_orders
    FOR EACH ROW EXECUTE FUNCTION public.t63_guard_unknown_source();

CREATE OR REPLACE FUNCTION public.t63_guard_legacy_marker() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.legacy_source THEN
        RAISE EXCEPTION 't63: runtime cannot create legacy source';
    END IF;
    IF TG_OP = 'UPDATE' AND NEW.legacy_source IS DISTINCT FROM OLD.legacy_source THEN
        RAISE EXCEPTION 't63: legacy source marker is immutable';
    END IF;
    RETURN NEW;
END $$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION public.t63_guard_unresolved_marker() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.unresolved_legacy THEN
        RAISE EXCEPTION 't63: runtime cannot create unresolved legacy identity';
    END IF;
    IF TG_OP = 'UPDATE' AND NEW.unresolved_legacy IS DISTINCT FROM OLD.unresolved_legacy THEN
        RAISE EXCEPTION 't63: unresolved legacy marker is immutable';
    END IF;
    RETURN NEW;
END $$ LANGUAGE plpgsql;

CREATE TRIGGER trg_t63_order_legacy_marker BEFORE INSERT OR UPDATE ON public.finam_orders
    FOR EACH ROW EXECUTE FUNCTION public.t63_guard_legacy_marker();
CREATE TRIGGER trg_t63_trade_legacy_marker BEFORE INSERT OR UPDATE ON public.finam_trades
    FOR EACH ROW EXECUTE FUNCTION public.t63_guard_legacy_marker();
CREATE TRIGGER trg_t63_identity_unresolved BEFORE INSERT OR UPDATE ON public.finam_order_identities
    FOR EACH ROW EXECUTE FUNCTION public.t63_guard_unresolved_marker();

-- Identity history participates in the existing delete guards.
CREATE OR REPLACE FUNCTION public.t63_guard_robot_delete() RETURNS trigger AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.robot_runs WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.finam_positions WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.finam_orders WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.finam_trades WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.finam_order_identities WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.position_events WHERE robot_id = OLD.id::text)
       OR EXISTS (SELECT 1 FROM public.strategy_snapshots WHERE robot_id = OLD.id) THEN
        RAISE EXCEPTION 't63: robot history prevents delete';
    END IF;
    RETURN OLD;
END $$ LANGUAGE plpgsql;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- После D3 downgrade не может доказать lossless представление typed namespaces.
DO $$ BEGIN RAISE EXCEPTION 't63: unsafe D3 down migration is forbidden; restore backup or forward-fix'; END $$;
-- +goose StatementEnd
