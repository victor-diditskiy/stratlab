#!/usr/bin/env python3
"""Генерация reviewable SQL по manifest; соединений с БД нет."""
import argparse
import csv
from datetime import datetime
from decimal import Decimal
from pathlib import Path


def render(rows):
    """NULL — последними; при одинаковой дате tie-break по id."""
    ids, identities = set(), set()
    for row in rows:
        ident = int(row['id'])
        expiration = None
        if row['last_day_of_appeal']:
            expiration = datetime.fromisoformat(row['last_day_of_appeal'])
            if expiration.tzinfo is None:
                raise ValueError('expiration must have timezone')
        identity = (row['trade_code'], expiration)
        if ident in ids or identity in identities or not row['trade_code']:
            raise ValueError('duplicate or empty identity')
        ids.add(ident)
        identities.add(identity)
        if Decimal(row['step_price']) != 1:
            raise ValueError('expected step_price=1')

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
        expiration = (datetime.fromisoformat(row['last_day_of_appeal']).isoformat()
                      if row['last_day_of_appeal'] else None)
        expiration_sql = f"TIMESTAMPTZ '{expiration}'" if expiration else 'NULL::timestamptz'
        sql += f'''-- {ticker}: last_day_of_appeal={expiration or 'NULL'}
WITH updated AS (
    UPDATE securities SET step_price = 1
    WHERE trade_code = '{ticker}'
      AND last_day_of_appeal IS NOT DISTINCT FROM {expiration_sql}
      AND supertype = 'Фьючерсы'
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
