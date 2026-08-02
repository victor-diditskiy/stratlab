-- +goose Up
-- +goose StatementBegin
INSERT INTO public.securities (id, list_section, npp, supertype, instrument_type, instrument_category, trade_code, isin, emitent_full_name) VALUES
    (nextval('securities_id_seq'), '?', 0, 'Индексы', 'Индекс', 'Фондовый индекс', 'IMOEX', 'IMOEX', 'Индекс МосБиржи'),
    (nextval('securities_id_seq'), '?', 0, 'Индексы', 'Индекс', 'Фондовый индекс', 'MCFTR', 'MCFTRN', 'Индекс МосБиржи полной доходности');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM public.securities WHERE trade_code IN ('IMOEX', 'MCFTRN');
-- +goose StatementEnd
