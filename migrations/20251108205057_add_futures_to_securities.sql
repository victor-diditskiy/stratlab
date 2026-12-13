-- +goose Up
-- +goose StatementBegin

alter table securities add primary key (id);

create sequence securities_id_seq start 30001;

alter table securities add column last_day_of_appeal timestamp with time zone;

create index securities_last_day_of_appeal_idx on securities(last_day_of_appeal);

INSERT INTO public.securities (id, list_section,npp,supertype,instrument_type,instrument_category,trade_code,isin, last_day_of_appeal) VALUES
    -- 2022
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRM2','CRM2', '2022-06-16 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRU2','CRU2', '2022-09-15 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRZ2','CRZ2', '2022-12-15 23:59:00 +0300'),

    -- 2023
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRH3','CRH3', '2023-03-16 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRM3','CRM3', '2023-06-15 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRU3','CRU3', '2023-09-21 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRZ3','CRZ3', '2023-12-21 23:59:00 +0300'),

    -- 2024
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRH4','CRH4', '2024-03-21 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRM4','CRM4', '2024-06-20 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRU4','CRU4', '2024-09-19 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRZ4','CRZ4', '2024-12-19 23:59:00 +0300'),

    -- 2025
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRH5','CRH5', '2025-03-20 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRM5','CRM5', '2025-06-19 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRU5','CRU5', '2025-09-18 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRZ5','CRZ5', '2025.12.18 23:59:00 +0300'),

    -- 2026
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRH6','CRH6', '2026-03-19 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRM6','CRM6', '2026-06-18 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRU6','CRU6', '2026-09-17 23:59:00 +0300'),
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRZ6','CRZ6', '2026-12-17 23:59:00 +0300'),

    -- 2027
    (nextval('securities_id_seq'), '?',0,'Фьючерсы','CNY','Фьючерсный контракт на курс китайский юань – российский рубль','CRH7','CRH7', '2027-03-18 23:59:00 +0300');
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin

alter table securities drop constraint securities_pkey;
drop sequence securities_id_seq;
alter table securities drop column last_day_of_appeal;
delete from securities where supertype = 'Фьючерсы'
-- +goose StatementEnd
