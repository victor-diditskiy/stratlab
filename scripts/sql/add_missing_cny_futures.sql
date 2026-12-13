-- Разовое добавление отсутствующих CNY-контрактов вне Goose.
-- expected_database передаётся явно через psql -v; при несовпадении БД запись не начинается.
-- При наличии CNY или совпавших ticker скрипт отказывает до первого INSERT.
-- price_step=0.001 и step_price=1 восстанавливают значения уже существующих миграционных правил.
\set ON_ERROR_STOP on
BEGIN READ WRITE;
SET LOCAL statement_timeout = '15s';
SET LOCAL lock_timeout = '2s';
SELECT 1 / CASE WHEN current_database() = :'expected_database' THEN 1 ELSE 0 END AS database_guard;

SELECT 1 / CASE WHEN COUNT(*) = 0 THEN 1 ELSE 0 END AS absence_guard
FROM public.securities
WHERE instrument_type = 'CNY' OR trade_code IN ('CRM2', 'CRU2', 'CRZ2', 'CRH3', 'CRM3', 'CRU3', 'CRZ3', 'CRH4', 'CRM4', 'CRU4', 'CRZ4', 'CRH5', 'CRM5', 'CRU5', 'CRZ5', 'CRH6', 'CRM6', 'CRU6', 'CRZ6', 'CRH7');

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRM2', 'CRM2', TIMESTAMPTZ '2022-06-16T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRU2', 'CRU2', TIMESTAMPTZ '2022-09-15T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRZ2', 'CRZ2', TIMESTAMPTZ '2022-12-15T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRH3', 'CRH3', TIMESTAMPTZ '2023-03-16T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRM3', 'CRM3', TIMESTAMPTZ '2023-06-15T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRU3', 'CRU3', TIMESTAMPTZ '2023-09-21T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRZ3', 'CRZ3', TIMESTAMPTZ '2023-12-21T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRH4', 'CRH4', TIMESTAMPTZ '2024-03-21T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRM4', 'CRM4', TIMESTAMPTZ '2024-06-20T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRU4', 'CRU4', TIMESTAMPTZ '2024-09-19T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRZ4', 'CRZ4', TIMESTAMPTZ '2024-12-19T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRH5', 'CRH5', TIMESTAMPTZ '2025-03-20T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRM5', 'CRM5', TIMESTAMPTZ '2025-06-19T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRU5', 'CRU5', TIMESTAMPTZ '2025-09-18T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRZ5', 'CRZ5', TIMESTAMPTZ '2025-12-18T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRH6', 'CRH6', TIMESTAMPTZ '2026-03-19T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRM6', 'CRM6', TIMESTAMPTZ '2026-06-18T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRU6', 'CRU6', TIMESTAMPTZ '2026-09-17T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRZ6', 'CRZ6', TIMESTAMPTZ '2026-12-17T23:59:00+03:00', 0.001, 1);

INSERT INTO public.securities
    (id, list_section, npp, supertype, instrument_type, instrument_category,
     trade_code, isin, last_day_of_appeal, price_step, step_price)
VALUES
    (nextval('public.securities_id_seq'), '?', 0, 'Фьючерсы', 'CNY',
     'Фьючерсный контракт на курс китайский юань – российский рубль',
     'CRH7', 'CRH7', TIMESTAMPTZ '2027-03-18T23:59:00+03:00', 0.001, 1);

SELECT 1 / CASE WHEN COUNT(*) = 20
    AND bool_and(supertype = 'Фьючерсы' AND price_step = 0.001 AND step_price = 1)
    THEN 1 ELSE 0 END AS completeness_guard
FROM public.securities WHERE instrument_type = 'CNY';
SELECT id, trade_code, instrument_type, last_day_of_appeal, price_step, step_price
FROM public.securities WHERE instrument_type = 'CNY' ORDER BY last_day_of_appeal;
COMMIT;
