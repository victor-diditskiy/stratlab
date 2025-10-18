-- +goose Up
-- +goose StatementBegin

CREATE TABLE public.securities (
                                        id int8 NULL,
                                        list_section varchar(50) NULL,
                                        npp int4 NULL,
                                        supertype varchar(50) NULL,
                                        instrument_type text NULL,
                                        instrument_category text NULL,
                                        trade_code varchar(50) NULL ,
                                        isin varchar(50) NULL,
                                        registry_number text NULL,
                                        emitent_full_name text NULL,
                                        inn int8 NULL,
                                        nominal varchar(50) NULL,
                                        currency varchar(50) NULL,
                                        issue_amount int8 NULL
);

create index idx_securities_supertype on public.securities (supertype);
create unique index idx_securities_trade_code on public.securities (trade_code);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table securities;
-- +goose StatementEnd
