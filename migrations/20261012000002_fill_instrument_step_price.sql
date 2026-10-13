-- +goose NO TRANSACTION
-- +goose Up
-- Каждый UPDATE + проверка cardinality — одна самостоятельная атомарная транзакция.
-- Состав manifest фиксирован; NULL в сортировке идут последними, tie-break id.

-- instrument_type: CNY
-- CRM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30001 AND trade_code = 'CRM2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU2: last_day_of_appeal=2022-09-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30002 AND trade_code = 'CRU2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ2: last_day_of_appeal=2022-12-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30003 AND trade_code = 'CRZ2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH3: last_day_of_appeal=2023-03-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30004 AND trade_code = 'CRH3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRM3: last_day_of_appeal=2023-06-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30005 AND trade_code = 'CRM3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU3: last_day_of_appeal=2023-09-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30006 AND trade_code = 'CRU3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ3: last_day_of_appeal=2023-12-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30007 AND trade_code = 'CRZ3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH4: last_day_of_appeal=2024-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30008 AND trade_code = 'CRH4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRM4: last_day_of_appeal=2024-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30009 AND trade_code = 'CRM4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU4: last_day_of_appeal=2024-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30010 AND trade_code = 'CRU4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ4: last_day_of_appeal=2024-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30011 AND trade_code = 'CRZ4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH5: last_day_of_appeal=2025-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30012 AND trade_code = 'CRH5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRM5: last_day_of_appeal=2025-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30013 AND trade_code = 'CRM5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU5: last_day_of_appeal=2025-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30014 AND trade_code = 'CRU5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ5: last_day_of_appeal=2025-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30015 AND trade_code = 'CRZ5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH6: last_day_of_appeal=2026-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30016 AND trade_code = 'CRH6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRM6: last_day_of_appeal=2026-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30017 AND trade_code = 'CRM6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU6: last_day_of_appeal=2026-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30018 AND trade_code = 'CRU6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ6: last_day_of_appeal=2026-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30019 AND trade_code = 'CRZ6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH7: last_day_of_appeal=2027-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30020 AND trade_code = 'CRH7' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: GAZR
-- GZH0: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30386 AND trade_code = 'GZH0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM0: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30387 AND trade_code = 'GZM0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU0: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30388 AND trade_code = 'GZU0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ0: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30389 AND trade_code = 'GZZ0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30390 AND trade_code = 'GZH1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30391 AND trade_code = 'GZM1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30392 AND trade_code = 'GZU1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30393 AND trade_code = 'GZZ1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH2: last_day_of_appeal=2022-03-29T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30394 AND trade_code = 'GZH2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30395 AND trade_code = 'GZM2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU2: last_day_of_appeal=2022-09-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30396 AND trade_code = 'GZU2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ2: last_day_of_appeal=2022-12-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30397 AND trade_code = 'GZZ2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH3: last_day_of_appeal=2023-03-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30398 AND trade_code = 'GZH3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM3: last_day_of_appeal=2023-06-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30399 AND trade_code = 'GZM3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU3: last_day_of_appeal=2023-09-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30400 AND trade_code = 'GZU3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ3: last_day_of_appeal=2023-12-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30401 AND trade_code = 'GZZ3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH4: last_day_of_appeal=2024-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30402 AND trade_code = 'GZH4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM4: last_day_of_appeal=2024-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30403 AND trade_code = 'GZM4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU4: last_day_of_appeal=2024-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30404 AND trade_code = 'GZU4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ4: last_day_of_appeal=2024-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30405 AND trade_code = 'GZZ4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH5: last_day_of_appeal=2025-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30406 AND trade_code = 'GZH5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM5: last_day_of_appeal=2025-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30407 AND trade_code = 'GZM5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU5: last_day_of_appeal=2025-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30408 AND trade_code = 'GZU5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ5: last_day_of_appeal=2025-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30409 AND trade_code = 'GZZ5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH6: last_day_of_appeal=2026-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30410 AND trade_code = 'GZH6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM6: last_day_of_appeal=2026-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30411 AND trade_code = 'GZM6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU6: last_day_of_appeal=2026-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30412 AND trade_code = 'GZU6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ6: last_day_of_appeal=2026-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30413 AND trade_code = 'GZZ6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: Gold
-- GDH0: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30471 AND trade_code = 'GDH0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM0: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30472 AND trade_code = 'GDM0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU0: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30473 AND trade_code = 'GDU0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ0: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30474 AND trade_code = 'GDZ0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30475 AND trade_code = 'GDH1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30476 AND trade_code = 'GDM1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30477 AND trade_code = 'GDU1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30478 AND trade_code = 'GDZ1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH2: last_day_of_appeal=2022-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30479 AND trade_code = 'GDH2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30480 AND trade_code = 'GDM2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU2: last_day_of_appeal=2022-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30481 AND trade_code = 'GDU2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ2: last_day_of_appeal=2022-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30482 AND trade_code = 'GDZ2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH3: last_day_of_appeal=2023-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30483 AND trade_code = 'GDH3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM3: last_day_of_appeal=2023-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30484 AND trade_code = 'GDM3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU3: last_day_of_appeal=2023-09-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30485 AND trade_code = 'GDU3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ3: last_day_of_appeal=2023-12-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30486 AND trade_code = 'GDZ3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH4: last_day_of_appeal=2024-03-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30487 AND trade_code = 'GDH4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM4: last_day_of_appeal=2024-06-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30488 AND trade_code = 'GDM4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU4: last_day_of_appeal=2024-09-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30489 AND trade_code = 'GDU4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ4: last_day_of_appeal=2024-12-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30490 AND trade_code = 'GDZ4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH5: last_day_of_appeal=2025-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30491 AND trade_code = 'GDH5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM5: last_day_of_appeal=2025-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30492 AND trade_code = 'GDM5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU5: last_day_of_appeal=2025-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30493 AND trade_code = 'GDU5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ5: last_day_of_appeal=2025-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30494 AND trade_code = 'GDZ5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH6: last_day_of_appeal=2026-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30495 AND trade_code = 'GDH6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM6: last_day_of_appeal=2026-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30496 AND trade_code = 'GDM6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU6: last_day_of_appeal=2026-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30497 AND trade_code = 'GDU6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ6: last_day_of_appeal=2026-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30498 AND trade_code = 'GDZ6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: SBRF
-- SRH0: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30414 AND trade_code = 'SRH0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM0: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30415 AND trade_code = 'SRM0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU0: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30416 AND trade_code = 'SRU0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ0: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30417 AND trade_code = 'SRZ0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30418 AND trade_code = 'SRH1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30419 AND trade_code = 'SRM1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30420 AND trade_code = 'SRU1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30421 AND trade_code = 'SRZ1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH2: last_day_of_appeal=2022-03-29T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30422 AND trade_code = 'SRH2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30423 AND trade_code = 'SRM2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU2: last_day_of_appeal=2022-09-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30424 AND trade_code = 'SRU2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ2: last_day_of_appeal=2022-12-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30425 AND trade_code = 'SRZ2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH3: last_day_of_appeal=2023-03-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30426 AND trade_code = 'SRH3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM3: last_day_of_appeal=2023-06-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30427 AND trade_code = 'SRM3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU3: last_day_of_appeal=2023-09-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30428 AND trade_code = 'SRU3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ3: last_day_of_appeal=2023-12-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30429 AND trade_code = 'SRZ3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH4: last_day_of_appeal=2024-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30430 AND trade_code = 'SRH4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM4: last_day_of_appeal=2024-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30431 AND trade_code = 'SRM4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU4: last_day_of_appeal=2024-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30432 AND trade_code = 'SRU4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ4: last_day_of_appeal=2024-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30433 AND trade_code = 'SRZ4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH5: last_day_of_appeal=2025-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30434 AND trade_code = 'SRH5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM5: last_day_of_appeal=2025-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30435 AND trade_code = 'SRM5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU5: last_day_of_appeal=2025-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30436 AND trade_code = 'SRU5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ5: last_day_of_appeal=2025-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30437 AND trade_code = 'SRZ5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH6: last_day_of_appeal=2026-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30438 AND trade_code = 'SRH6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM6: last_day_of_appeal=2026-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30439 AND trade_code = 'SRM6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU6: last_day_of_appeal=2026-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30440 AND trade_code = 'SRU6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ6: last_day_of_appeal=2026-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30441 AND trade_code = 'SRZ6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: SILV
-- SVH: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30358 AND trade_code = 'SVH' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30359 AND trade_code = 'SVM' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30360 AND trade_code = 'SVU' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30361 AND trade_code = 'SVZ' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30362 AND trade_code = 'SVH1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30363 AND trade_code = 'SVM1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30364 AND trade_code = 'SVU1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30365 AND trade_code = 'SVZ1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH2: last_day_of_appeal=2022-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30366 AND trade_code = 'SVH2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30367 AND trade_code = 'SVM2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU2: last_day_of_appeal=2022-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30368 AND trade_code = 'SVU2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ2: last_day_of_appeal=2022-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30369 AND trade_code = 'SVZ2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH3: last_day_of_appeal=2023-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30370 AND trade_code = 'SVH3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM3: last_day_of_appeal=2023-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30371 AND trade_code = 'SVM3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU3: last_day_of_appeal=2023-09-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30372 AND trade_code = 'SVU3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ3: last_day_of_appeal=2023-12-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30373 AND trade_code = 'SVZ3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH4: last_day_of_appeal=2024-03-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30374 AND trade_code = 'SVH4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM4: last_day_of_appeal=2024-06-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30375 AND trade_code = 'SVM4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU4: last_day_of_appeal=2024-09-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30376 AND trade_code = 'SVU4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ4: last_day_of_appeal=2024-12-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30377 AND trade_code = 'SVZ4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH5: last_day_of_appeal=2025-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30378 AND trade_code = 'SVH5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM5: last_day_of_appeal=2025-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30379 AND trade_code = 'SVM5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU5: last_day_of_appeal=2025-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30380 AND trade_code = 'SVU5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ5: last_day_of_appeal=2025-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30381 AND trade_code = 'SVZ5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH6: last_day_of_appeal=2026-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30382 AND trade_code = 'SVH6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM6: last_day_of_appeal=2026-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30383 AND trade_code = 'SVM6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU6: last_day_of_appeal=2026-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30384 AND trade_code = 'SVU6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ6: last_day_of_appeal=2026-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30385 AND trade_code = 'SVZ6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: Si
-- SiH0: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30442 AND trade_code = 'SiH0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM0: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30443 AND trade_code = 'SiM0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU0: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30444 AND trade_code = 'SiU0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ0: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30445 AND trade_code = 'SiZ0' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30446 AND trade_code = 'SiH1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30447 AND trade_code = 'SiM1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30448 AND trade_code = 'SiU1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30449 AND trade_code = 'SiZ1' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH2: last_day_of_appeal=2022-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30450 AND trade_code = 'SiH2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30451 AND trade_code = 'SiM2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU2: last_day_of_appeal=2022-09-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30452 AND trade_code = 'SiU2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ2: last_day_of_appeal=2022-12-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30453 AND trade_code = 'SiZ2' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH3: last_day_of_appeal=2023-03-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30454 AND trade_code = 'SiH3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM3: last_day_of_appeal=2023-06-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30455 AND trade_code = 'SiM3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU3: last_day_of_appeal=2023-09-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30456 AND trade_code = 'SiU3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ3: last_day_of_appeal=2023-12-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30457 AND trade_code = 'SiZ3' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH4: last_day_of_appeal=2024-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30458 AND trade_code = 'SiH4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM4: last_day_of_appeal=2024-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30459 AND trade_code = 'SiM4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU4: last_day_of_appeal=2024-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30460 AND trade_code = 'SiU4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ4: last_day_of_appeal=2024-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30461 AND trade_code = 'SiZ4' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH5: last_day_of_appeal=2025-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30462 AND trade_code = 'SiH5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM5: last_day_of_appeal=2025-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30463 AND trade_code = 'SiM5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU5: last_day_of_appeal=2025-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30464 AND trade_code = 'SiU5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ5: last_day_of_appeal=2025-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30465 AND trade_code = 'SiZ5' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH6: last_day_of_appeal=2026-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30466 AND trade_code = 'SiH6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM6: last_day_of_appeal=2026-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30467 AND trade_code = 'SiM6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU6: last_day_of_appeal=2026-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30468 AND trade_code = 'SiU6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ6: last_day_of_appeal=2026-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = 30469 AND trade_code = 'SiZ6' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- +goose Down
-- Заполненные значения могли использоваться/меняться: автоматический rollback запрещён.
SELECT 1 / CAST(0 AS INTEGER);
