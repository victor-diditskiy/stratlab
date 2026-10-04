-- +goose Up
-- +goose StatementBegin
-- T-63 D1: account identity and owner protection. Выполняется в maintenance transaction.

ALTER TABLE public.robots ADD COLUMN account_id TEXT;
ALTER TABLE public.finam_positions ADD COLUMN account_id TEXT;
ALTER TABLE public.finam_orders ADD COLUMN account_id TEXT;
ALTER TABLE public.finam_trades ADD COLUMN account_id TEXT;

UPDATE public.robots SET account_id = '1993176';
UPDATE public.finam_positions SET account_id = '1993176';
UPDATE public.finam_orders SET account_id = '1993176';
UPDATE public.finam_trades SET account_id = '1993176';

ALTER TABLE public.robots
    ALTER COLUMN account_id SET NOT NULL,
    ADD CONSTRAINT chk_robots_account_nonempty CHECK (account_id <> ''),
    ADD CONSTRAINT uq_robots_account_name UNIQUE (account_id, name),
    ADD CONSTRAINT uq_robots_id_account UNIQUE (id, account_id);

-- Pair uniqueness появляется до снятия прежней global uniqueness в той же transaction.
ALTER TABLE public.robots DROP CONSTRAINT IF EXISTS robots_name_key;

ALTER TABLE public.robot_runs
    ADD CONSTRAINT uq_robot_runs_id_robot UNIQUE (id, robot_id);

ALTER TABLE public.finam_positions
    ALTER COLUMN account_id SET NOT NULL,
    ADD CONSTRAINT chk_finam_positions_account_nonempty CHECK (account_id <> '');

ALTER TABLE public.finam_orders
    ALTER COLUMN account_id SET NOT NULL,
    ADD CONSTRAINT chk_finam_orders_account_nonempty CHECK (account_id <> '');

ALTER TABLE public.finam_trades
    ALTER COLUMN account_id SET NOT NULL,
    ADD CONSTRAINT chk_finam_trades_account_nonempty CHECK (account_id <> '');

-- Existing owners должны быть согласованы; конфликт останавливает всю migration.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM public.finam_positions p
        LEFT JOIN public.robots r ON r.id = p.robot_id
        WHERE r.id IS NULL OR r.account_id <> p.account_id
    ) THEN
        RAISE EXCEPTION 't63: inconsistent position robot owner';
    END IF;
    IF EXISTS (
        SELECT 1 FROM public.finam_positions p
        JOIN public.robot_runs rr ON rr.id = p.run_id
        WHERE p.run_id IS NOT NULL AND rr.robot_id <> p.robot_id
    ) THEN
        RAISE EXCEPTION 't63: inconsistent position run owner';
    END IF;
    IF EXISTS (
        SELECT 1 FROM public.finam_orders o
        JOIN public.finam_positions p ON p.id::text = o.position_id
        WHERE o.robot_id IS NOT NULL AND p.robot_id IS NOT NULL
          AND o.robot_id <> p.robot_id
    ) OR EXISTS (
        SELECT 1 FROM public.finam_trades t
        JOIN public.finam_positions p ON p.id = t.position_id
        WHERE t.robot_id IS NOT NULL AND p.robot_id IS NOT NULL
          AND t.robot_id <> p.robot_id
    ) THEN
        RAISE EXCEPTION 't63: inconsistent order/trade position owner';
    END IF;
    IF EXISTS (
        SELECT 1 FROM public.finam_orders o
        JOIN public.robot_runs rr ON rr.id = o.run_id
        WHERE o.robot_id IS NOT NULL AND rr.robot_id <> o.robot_id
    ) OR EXISTS (
        SELECT 1 FROM public.finam_trades t
        JOIN public.robot_runs rr ON rr.id = t.run_id
        WHERE t.robot_id IS NOT NULL AND rr.robot_id <> t.robot_id
    ) THEN
        RAISE EXCEPTION 't63: inconsistent order/trade run owner';
    END IF;
    IF EXISTS (
        SELECT 1
        FROM public.finam_orders o
        JOIN public.finam_positions p ON p.id::text = o.position_id
        JOIN public.robot_runs rr ON rr.id = o.run_id
        WHERE p.robot_id <> rr.robot_id
    ) OR EXISTS (
        SELECT 1
        FROM public.finam_trades t
        JOIN public.finam_positions p ON p.id = t.position_id
        JOIN public.robot_runs rr ON rr.id = t.run_id
        WHERE p.robot_id <> rr.robot_id
    ) THEN
        RAISE EXCEPTION 't63: inconsistent order/trade position/run owner';
    END IF;
    IF EXISTS (
        SELECT 1 FROM public.finam_orders o
        JOIN public.robots r ON r.id = o.robot_id
        WHERE o.robot_id IS NOT NULL AND r.account_id <> o.account_id
    ) OR EXISTS (
        SELECT 1 FROM public.finam_trades t
        JOIN public.robots r ON r.id = t.robot_id
        WHERE t.robot_id IS NOT NULL AND r.account_id <> t.account_id
    ) THEN
        RAISE EXCEPTION 't63: inconsistent order/trade robot owner';
    END IF;
END $$;

ALTER TABLE public.finam_positions DROP CONSTRAINT IF EXISTS finam_positions_robot_id_fkey;
ALTER TABLE public.finam_positions DROP CONSTRAINT IF EXISTS finam_positions_run_id_fkey;
ALTER TABLE public.finam_positions
    ADD CONSTRAINT fk_finam_positions_robot_account
        FOREIGN KEY (robot_id, account_id) REFERENCES public.robots(id, account_id) ON DELETE RESTRICT,
    ADD CONSTRAINT fk_finam_positions_run_robot
        FOREIGN KEY (run_id, robot_id) REFERENCES public.robot_runs(id, robot_id) ON DELETE RESTRICT;

ALTER TABLE public.robot_runs DROP CONSTRAINT IF EXISTS robot_runs_robot_id_fkey;
ALTER TABLE public.robot_runs
    ADD CONSTRAINT fk_robot_runs_robot FOREIGN KEY (robot_id) REFERENCES public.robots(id) ON DELETE RESTRICT;

ALTER TABLE public.finam_orders DROP CONSTRAINT IF EXISTS finam_orders_robot_id_fkey;
ALTER TABLE public.finam_orders DROP CONSTRAINT IF EXISTS finam_orders_run_id_fkey;

CREATE INDEX idx_robots_account_status ON public.robots (account_id, status);
CREATE INDEX idx_finam_positions_account_robot_status ON public.finam_positions (account_id, robot_id, status);
CREATE INDEX idx_finam_orders_account_position ON public.finam_orders (account_id, position_id);
CREATE INDEX idx_finam_trades_account_position_time ON public.finam_trades (account_id, position_id, transact_at);

CREATE OR REPLACE FUNCTION public.t63_reject_robot_identity_change() RETURNS trigger AS $$
BEGIN
    IF NEW.account_id IS DISTINCT FROM OLD.account_id THEN
        RAISE EXCEPTION 't63: account identity is immutable';
    END IF;
    IF NEW.name IS DISTINCT FROM OLD.name THEN
        RAISE EXCEPTION 't63: robot local name is immutable';
    END IF;
    RETURN NEW;
END $$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION public.t63_reject_child_identity_change() RETURNS trigger AS $$
BEGIN
    IF NEW.account_id IS DISTINCT FROM OLD.account_id THEN
        RAISE EXCEPTION 't63: account identity is immutable';
    END IF;
    IF NEW.robot_id IS DISTINCT FROM OLD.robot_id THEN
        RAISE EXCEPTION 't63: robot owner is immutable';
    END IF;
    RETURN NEW;
END $$ LANGUAGE plpgsql;

CREATE TRIGGER trg_t63_robots_identity BEFORE UPDATE ON public.robots
    FOR EACH ROW EXECUTE FUNCTION public.t63_reject_robot_identity_change();
CREATE TRIGGER trg_t63_positions_identity BEFORE UPDATE ON public.finam_positions
    FOR EACH ROW EXECUTE FUNCTION public.t63_reject_child_identity_change();
CREATE TRIGGER trg_t63_orders_identity BEFORE UPDATE ON public.finam_orders
    FOR EACH ROW EXECUTE FUNCTION public.t63_reject_child_identity_change();
CREATE TRIGGER trg_t63_trades_identity BEFORE UPDATE ON public.finam_trades
    FOR EACH ROW EXECUTE FUNCTION public.t63_reject_child_identity_change();

CREATE OR REPLACE FUNCTION public.t63_guard_robot_delete() RETURNS trigger AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.robot_runs WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.finam_positions WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.finam_orders WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.finam_trades WHERE robot_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.position_events WHERE robot_id = OLD.id::text)
       OR EXISTS (SELECT 1 FROM public.strategy_snapshots WHERE robot_id = OLD.id) THEN
        RAISE EXCEPTION 't63: robot history prevents delete';
    END IF;
    RETURN OLD;
END $$ LANGUAGE plpgsql;

CREATE TRIGGER trg_t63_robot_delete BEFORE DELETE ON public.robots
    FOR EACH ROW EXECUTE FUNCTION public.t63_guard_robot_delete();

CREATE OR REPLACE FUNCTION public.t63_guard_position_delete() RETURNS trigger AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.finam_orders WHERE position_id = OLD.id::text)
       OR EXISTS (SELECT 1 FROM public.finam_trades WHERE position_id = OLD.id)
       OR EXISTS (SELECT 1 FROM public.position_events WHERE position_id = OLD.id::text) THEN
        RAISE EXCEPTION 't63: position history prevents delete';
    END IF;
    RETURN OLD;
END $$ LANGUAGE plpgsql;

CREATE TRIGGER trg_t63_position_delete BEFORE DELETE ON public.finam_positions
    FOR EACH ROW EXECUTE FUNCTION public.t63_guard_position_delete();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_t63_position_delete ON public.finam_positions;
DROP TRIGGER IF EXISTS trg_t63_robot_delete ON public.robots;
DROP TRIGGER IF EXISTS trg_t63_trades_identity ON public.finam_trades;
DROP TRIGGER IF EXISTS trg_t63_orders_identity ON public.finam_orders;
DROP TRIGGER IF EXISTS trg_t63_positions_identity ON public.finam_positions;
DROP TRIGGER IF EXISTS trg_t63_robots_identity ON public.robots;
DROP FUNCTION IF EXISTS public.t63_guard_position_delete();
DROP FUNCTION IF EXISTS public.t63_guard_robot_delete();
DROP FUNCTION IF EXISTS public.t63_reject_child_identity_change();
DROP FUNCTION IF EXISTS public.t63_reject_robot_identity_change();

ALTER TABLE public.finam_positions DROP CONSTRAINT IF EXISTS fk_finam_positions_run_robot;
ALTER TABLE public.finam_positions DROP CONSTRAINT IF EXISTS fk_finam_positions_robot_account;
ALTER TABLE public.robot_runs DROP CONSTRAINT IF EXISTS fk_robot_runs_robot;
ALTER TABLE public.robot_runs ADD CONSTRAINT robot_runs_robot_id_fkey FOREIGN KEY (robot_id) REFERENCES public.robots(id) ON DELETE CASCADE;
ALTER TABLE public.finam_positions ADD CONSTRAINT finam_positions_robot_id_fkey FOREIGN KEY (robot_id) REFERENCES public.robots(id) ON DELETE CASCADE;
ALTER TABLE public.finam_positions ADD CONSTRAINT finam_positions_run_id_fkey FOREIGN KEY (run_id) REFERENCES public.robot_runs(id) ON DELETE SET NULL;

DROP INDEX IF EXISTS public.idx_finam_trades_account_position_time;
DROP INDEX IF EXISTS public.idx_finam_orders_account_position;
DROP INDEX IF EXISTS public.idx_finam_positions_account_robot_status;
DROP INDEX IF EXISTS public.idx_robots_account_status;
ALTER TABLE public.robot_runs DROP CONSTRAINT IF EXISTS uq_robot_runs_id_robot;
ALTER TABLE public.robots ADD CONSTRAINT robots_name_key UNIQUE (name);
ALTER TABLE public.robots DROP CONSTRAINT IF EXISTS uq_robots_id_account;
ALTER TABLE public.robots DROP CONSTRAINT IF EXISTS uq_robots_account_name;
ALTER TABLE public.finam_trades DROP COLUMN account_id;
ALTER TABLE public.finam_orders DROP COLUMN account_id;
ALTER TABLE public.finam_positions DROP COLUMN account_id;
ALTER TABLE public.robots DROP COLUMN account_id;
-- +goose StatementEnd
