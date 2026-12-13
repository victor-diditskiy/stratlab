-- +goose NO TRANSACTION
-- +goose Up
-- Каждый UPDATE + проверка cardinality — одна самостоятельная атомарная транзакция.
-- Состав manifest фиксирован; NULL в сортировке идут последними, tie-break id.

-- instrument_type: CNY
-- CRM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRM2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-06-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU2: last_day_of_appeal=2022-09-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRU2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-09-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ2: last_day_of_appeal=2022-12-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRZ2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-12-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH3: last_day_of_appeal=2023-03-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRH3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-03-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRM3: last_day_of_appeal=2023-06-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRM3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-06-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU3: last_day_of_appeal=2023-09-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRU3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-09-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ3: last_day_of_appeal=2023-12-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRZ3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-12-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH4: last_day_of_appeal=2024-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRH4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-03-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRM4: last_day_of_appeal=2024-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRM4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-06-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU4: last_day_of_appeal=2024-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRU4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-09-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ4: last_day_of_appeal=2024-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRZ4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-12-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH5: last_day_of_appeal=2025-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRH5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-03-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRM5: last_day_of_appeal=2025-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRM5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-06-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU5: last_day_of_appeal=2025-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRU5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-09-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ5: last_day_of_appeal=2025-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRZ5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-12-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH6: last_day_of_appeal=2026-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRH6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-03-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRM6: last_day_of_appeal=2026-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRM6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRU6: last_day_of_appeal=2026-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRU6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRZ6: last_day_of_appeal=2026-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRZ6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- CRH7: last_day_of_appeal=2027-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'CRH7'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2027-03-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: GAZR
-- GZH0: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZH0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-03-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM0: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZM0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU0: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZU0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ0: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZZ0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZH1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-03-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZM1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-06-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZU1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-09-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZZ1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-12-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH2: last_day_of_appeal=2022-03-29T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZH2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-03-29T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZM2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-06-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU2: last_day_of_appeal=2022-09-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZU2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-09-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ2: last_day_of_appeal=2022-12-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZZ2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-12-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH3: last_day_of_appeal=2023-03-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZH3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-03-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM3: last_day_of_appeal=2023-06-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZM3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-06-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU3: last_day_of_appeal=2023-09-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZU3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-09-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ3: last_day_of_appeal=2023-12-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZZ3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-12-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH4: last_day_of_appeal=2024-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZH4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-03-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM4: last_day_of_appeal=2024-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZM4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-06-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU4: last_day_of_appeal=2024-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZU4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-09-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ4: last_day_of_appeal=2024-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZZ4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-12-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH5: last_day_of_appeal=2025-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZH5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-03-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM5: last_day_of_appeal=2025-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZM5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-06-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU5: last_day_of_appeal=2025-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZU5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-09-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ5: last_day_of_appeal=2025-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZZ5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-12-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZH6: last_day_of_appeal=2026-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZH6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-03-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZM6: last_day_of_appeal=2026-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZM6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZU6: last_day_of_appeal=2026-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZU6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GZZ6: last_day_of_appeal=2026-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GZZ6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: Gold
-- GDH0: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDH0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-03-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM0: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDM0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU0: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDU0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ0: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDZ0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDH1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-03-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDM1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-06-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDU1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-09-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDZ1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-12-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH2: last_day_of_appeal=2022-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDH2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-03-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDM2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-06-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU2: last_day_of_appeal=2022-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDU2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-09-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ2: last_day_of_appeal=2022-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDZ2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-12-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH3: last_day_of_appeal=2023-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDH3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-03-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM3: last_day_of_appeal=2023-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDM3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-06-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU3: last_day_of_appeal=2023-09-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDU3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-09-22T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ3: last_day_of_appeal=2023-12-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDZ3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-12-22T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH4: last_day_of_appeal=2024-03-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDH4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-03-22T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM4: last_day_of_appeal=2024-06-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDM4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-06-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU4: last_day_of_appeal=2024-09-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDU4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-09-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ4: last_day_of_appeal=2024-12-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDZ4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-12-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH5: last_day_of_appeal=2025-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDH5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-03-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM5: last_day_of_appeal=2025-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDM5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-06-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU5: last_day_of_appeal=2025-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDU5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-09-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ5: last_day_of_appeal=2025-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDZ5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-12-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDH6: last_day_of_appeal=2026-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDH6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-03-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDM6: last_day_of_appeal=2026-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDM6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-06-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDU6: last_day_of_appeal=2026-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDU6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-09-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- GDZ6: last_day_of_appeal=2026-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'GDZ6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-12-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: SBRF
-- SRH0: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRH0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-03-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM0: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRM0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU0: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRU0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ0: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRZ0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRH1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-03-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRM1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-06-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRU1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-09-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRZ1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-12-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH2: last_day_of_appeal=2022-03-29T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRH2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-03-29T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRM2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-06-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU2: last_day_of_appeal=2022-09-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRU2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-09-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ2: last_day_of_appeal=2022-12-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRZ2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-12-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH3: last_day_of_appeal=2023-03-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRH3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-03-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM3: last_day_of_appeal=2023-06-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRM3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-06-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU3: last_day_of_appeal=2023-09-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRU3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-09-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ3: last_day_of_appeal=2023-12-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRZ3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-12-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH4: last_day_of_appeal=2024-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRH4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-03-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM4: last_day_of_appeal=2024-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRM4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-06-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU4: last_day_of_appeal=2024-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRU4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-09-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ4: last_day_of_appeal=2024-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRZ4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-12-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH5: last_day_of_appeal=2025-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRH5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-03-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM5: last_day_of_appeal=2025-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRM5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-06-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU5: last_day_of_appeal=2025-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRU5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-09-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ5: last_day_of_appeal=2025-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRZ5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-12-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRH6: last_day_of_appeal=2026-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRH6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-03-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRM6: last_day_of_appeal=2026-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRM6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRU6: last_day_of_appeal=2026-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRU6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SRZ6: last_day_of_appeal=2026-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SRZ6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: SILV
-- SVH: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVH'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-03-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVM'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVU'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVZ'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVH1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-03-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVM1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-06-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVU1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-09-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVZ1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-12-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH2: last_day_of_appeal=2022-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVH2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-03-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVM2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-06-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU2: last_day_of_appeal=2022-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVU2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-09-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ2: last_day_of_appeal=2022-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVZ2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-12-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH3: last_day_of_appeal=2023-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVH3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-03-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM3: last_day_of_appeal=2023-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVM3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-06-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU3: last_day_of_appeal=2023-09-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVU3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-09-22T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ3: last_day_of_appeal=2023-12-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVZ3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-12-22T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH4: last_day_of_appeal=2024-03-22T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVH4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-03-22T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM4: last_day_of_appeal=2024-06-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVM4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-06-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU4: last_day_of_appeal=2024-09-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVU4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-09-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ4: last_day_of_appeal=2024-12-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVZ4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-12-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH5: last_day_of_appeal=2025-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVH5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-03-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM5: last_day_of_appeal=2025-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVM5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-06-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU5: last_day_of_appeal=2025-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVU5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-09-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ5: last_day_of_appeal=2025-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVZ5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-12-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVH6: last_day_of_appeal=2026-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVH6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-03-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVM6: last_day_of_appeal=2026-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVM6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-06-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVU6: last_day_of_appeal=2026-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVU6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-09-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SVZ6: last_day_of_appeal=2026-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SVZ6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-12-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- instrument_type: Si
-- SiH0: last_day_of_appeal=2020-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiH0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-03-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM0: last_day_of_appeal=2020-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiM0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU0: last_day_of_appeal=2020-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiU0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ0: last_day_of_appeal=2020-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiZ0'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2020-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH1: last_day_of_appeal=2021-03-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiH1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-03-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM1: last_day_of_appeal=2021-06-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiM1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-06-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU1: last_day_of_appeal=2021-09-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiU1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-09-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ1: last_day_of_appeal=2021-12-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiZ1'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2021-12-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH2: last_day_of_appeal=2022-03-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiH2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-03-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM2: last_day_of_appeal=2022-06-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiM2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-06-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU2: last_day_of_appeal=2022-09-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiU2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-09-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ2: last_day_of_appeal=2022-12-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiZ2'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2022-12-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH3: last_day_of_appeal=2023-03-16T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiH3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-03-16T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM3: last_day_of_appeal=2023-06-15T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiM3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-06-15T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU3: last_day_of_appeal=2023-09-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiU3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-09-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ3: last_day_of_appeal=2023-12-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiZ3'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2023-12-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH4: last_day_of_appeal=2024-03-21T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiH4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-03-21T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM4: last_day_of_appeal=2024-06-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiM4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-06-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU4: last_day_of_appeal=2024-09-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiU4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-09-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ4: last_day_of_appeal=2024-12-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiZ4'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2024-12-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH5: last_day_of_appeal=2025-03-20T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiH5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-03-20T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM5: last_day_of_appeal=2025-06-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiM5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-06-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU5: last_day_of_appeal=2025-09-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiU5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-09-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ5: last_day_of_appeal=2025-12-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiZ5'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2025-12-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiH6: last_day_of_appeal=2026-03-19T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiH6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-03-19T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiM6: last_day_of_appeal=2026-06-18T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiM6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-06-18T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiU6: last_day_of_appeal=2026-09-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiU6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-09-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
-- SiZ6: last_day_of_appeal=2026-12-17T23:59:00+03:00
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = 'SiZ6'
      AND last_day_of_appeal IS NOT DISTINCT FROM TIMESTAMPTZ '2026-12-17T23:59:00+03:00'
      AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;

-- +goose Down
-- Заполненные значения могли использоваться/меняться: автоматический rollback запрещён.
SELECT 1 / CAST(0 AS INTEGER);
