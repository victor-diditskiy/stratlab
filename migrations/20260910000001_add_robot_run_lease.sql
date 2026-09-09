-- +goose Up
-- +goose StatementBegin
-- T-28: lease-защита от двух рантаймов на одних роботов.
-- Добавляем nullable-колонки owner_instance / lease_until; до создания unique-индекса
-- "один живой run на робота" закрываем все живые (started/running) run'ы как crashed
-- (exit_reason = pre_lease_cleanup) — мусор старого бага, иначе индекс не создастся.

ALTER TABLE public.robot_runs ADD COLUMN owner_instance TEXT;
ALTER TABLE public.robot_runs ADD COLUMN lease_until TIMESTAMP WITH TIME ZONE;

-- Pre-clean живых run'ов ДО создания индекса (AC-EDGE.1).
UPDATE public.robot_runs
SET status = 'crashed', finished_at = NOW(), exit_reason = 'pre_lease_cleanup'
WHERE status IN ('started', 'running');

-- На каждый живой (started/running) run робота — не более одного (AC-EDGE.1/9).
CREATE UNIQUE INDEX robot_runs_one_live_per_robot
    ON public.robot_runs (robot_id)
    WHERE status IN ('started', 'running');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS public.robot_runs_one_live_per_robot;
ALTER TABLE public.robot_runs DROP COLUMN IF EXISTS lease_until;
ALTER TABLE public.robot_runs DROP COLUMN IF EXISTS owner_instance;
-- +goose StatementEnd
