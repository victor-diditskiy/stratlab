#!/usr/bin/env python3
"""Генерация reviewable SQL по manifest; соединений с БД нет."""
import argparse
import csv
from datetime import datetime
from decimal import Decimal
from pathlib import Path


def render(rows):
    """NULL — последними; при одинаковой дате tie-break по id."""
    ids, tickers = set(), set()
    for row in rows:
        ident = int(row['id'])
        if ident in ids or row['trade_code'] in tickers or not row['trade_code']:
            raise ValueError('duplicate or empty identity')
        ids.add(ident)
        tickers.add(row['trade_code'])
        if Decimal(row['step_price']) != 1:
            raise ValueError('expected step_price=1')
        if row['last_day_of_appeal']:
            value = datetime.fromisoformat(row['last_day_of_appeal'])
            if value.tzinfo is None:
                raise ValueError('expiration must have timezone')

    def key(row):
        group, date = row['instrument_type'], row['last_day_of_appeal']
        return (not bool(group), group, not bool(date),
                datetime.fromisoformat(date) if date else None, int(row['id']))

    sql = '''-- +goose NO TRANSACTION
-- +goose Up
-- Каждый UPDATE + проверка cardinality — одна самостоятельная атомарная транзакция.
-- Состав manifest фиксирован; NULL в сортировке идут последними, tie-break id.
'''
    group = object()
    for row in sorted(rows, key=key):
        if group != row['instrument_type']:
            group = row['instrument_type']
            sql += '\n-- instrument_type: ' + (group or 'NULL') + '\n'
        ticker = row['trade_code'].replace("'", "''")
        if any(c in row['trade_code'] + group for c in '\r\n'):
            raise ValueError('newlines in identity are not supported')
        sql += f'''-- {ticker}: last_day_of_appeal={row['last_day_of_appeal']}
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE id = {int(row['id'])} AND trade_code = '{ticker}' AND supertype = 'Фьючерсы'
      AND (step_price IS NULL OR step_price = 1)
    RETURNING id
)
SELECT 1 / CASE WHEN COUNT(*) = 1 THEN 1 ELSE 0 END FROM updated;
'''
    return sql + '''
-- +goose Down
-- Заполненные значения могли использоваться/меняться: автоматический rollback запрещён.
SELECT 1 / CAST(0 AS INTEGER);
'''


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('manifest', type=Path)
    args = parser.parse_args()
    with args.manifest.open() as stream:
        print(render(list(csv.DictReader(stream))), end='')
