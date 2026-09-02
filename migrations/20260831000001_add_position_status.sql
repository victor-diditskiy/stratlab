-- +goose Up
-- +goose StatementBegin
-- T-21 (треб. 25a): единый enum status (draft/open/closed/failed) вместо is_open.
-- draft — не открытая позиция (заявка ещё не размещена), поэтому opened_at на draft не
-- проставляется (решение [C]); открытой считается строго status = 'open' ([B]).

ALTER TABLE public.finam_positions ADD COLUMN status VARCHAR(20);
UPDATE public.finam_positions SET status = CASE WHEN is_open THEN 'open' ELSE 'closed' END;
ALTER TABLE public.finam_positions ALTER COLUMN status SET NOT NULL;

-- opened_at семантически = время фактического открытия: на draft NULL, заполняется при open.
ALTER TABLE public.finam_positions ALTER COLUMN opened_at DROP NOT NULL;

-- Индекс для быстрого восстановления открытых позиций: (robot_id, status) частичный по открытым.
DROP INDEX IF EXISTS public.idx_finam_positions_robot_open;
CREATE INDEX idx_finam_positions_robot_status ON public.finam_positions (robot_id, status);

ALTER TABLE public.finam_positions DROP COLUMN is_open;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.finam_positions ADD COLUMN is_open BOOLEAN NOT NULL DEFAULT TRUE;
UPDATE public.finam_positions SET is_open = (status = 'open');
UPDATE public.finam_positions SET opened_at = NOW() WHERE opened_at IS NULL;
ALTER TABLE public.finam_positions ALTER COLUMN opened_at SET NOT NULL;
DROP INDEX IF EXISTS public.idx_finam_positions_robot_status;
CREATE INDEX idx_finam_positions_robot_open ON public.finam_positions (robot_id, is_open);
ALTER TABLE public.finam_positions DROP COLUMN status;

-- +goose StatementEnd
