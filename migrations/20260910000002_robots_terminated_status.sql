-- +goose Up
-- +goose StatementBegin
-- Migration: add 'terminated' robot status (t-24 fix, Задача 7)
-- Новый статус ПРОЦЕССНОГО стопа (graceful shutdown по сигналу): в отличие от ручного 'stopped' робот в
-- 'terminated' ВОССТАНАВЛИВАЕТСЯ перезапуском рантайма (seed/EnsureRunning → running). Расширяем CHECK,
-- пересоздавая constraint с добавленным значением.

ALTER TABLE public.robots
    DROP CONSTRAINT IF EXISTS chk_robots_status;
ALTER TABLE public.robots
    ADD CONSTRAINT chk_robots_status
        CHECK (status IN ('stopped','running','error','pending_stop','terminated'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Откат: возвращаем исходный набор статусов (без 'terminated').
ALTER TABLE public.robots
    DROP CONSTRAINT IF EXISTS chk_robots_status;
ALTER TABLE public.robots
    ADD CONSTRAINT chk_robots_status
        CHECK (status IN ('stopped','running','error','pending_stop'));

-- +goose StatementEnd
