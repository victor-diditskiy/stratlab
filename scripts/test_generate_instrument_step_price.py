"""Проверки порядка, полноты и воспроизводимости миграции T-62."""
import csv
from pathlib import Path
import unittest
from generate_instrument_step_price import render

ROOT = Path(__file__).resolve().parents[1]


class MigrationTests(unittest.TestCase):
    def test_manifest_matches_committed_sql(self):
        with (ROOT / 'spec/backlog/t-62. instrument-risk-specification/futures-step-price-manifest.csv').open() as stream:
            rows = list(csv.DictReader(stream))
        self.assertEqual(160, len(rows))
        sql = render(list(reversed(rows)))
        self.assertEqual(160, sql.count('UPDATE securities SET step_price = 1'))
        self.assertEqual((ROOT / 'migrations/20261012000002_fill_instrument_step_price.sql').read_text(), sql)

    def test_groups_null_dates_and_ties(self):
        def row(i, group, date):
            return dict(id=str(i), trade_code=f'T{i}', instrument_type=group,
                        last_day_of_appeal=date, step_price='1')
        rows = [row(9, '', ''), row(3, 'A', ''), row(2, 'A', '2026-01-01T00:00:00+00:00'),
                row(1, 'A', '2026-01-01T00:00:00+00:00'), row(4, 'B', '2025-01-01T00:00:00+00:00')]
        sql = render(rows)
        positions = [sql.index(f"WHERE trade_code = 'T{i}'") for i in (1, 2, 3, 4, 9)]
        self.assertEqual(sorted(positions), positions)

    def test_identity_and_guards(self):
        row = dict(id='99', trade_code="X'Y", instrument_type='A',
                   last_day_of_appeal='2026-01-01T03:00:00+03:00', step_price='1')
        sql = render([row])
        self.assertIn("WHERE trade_code = 'X''Y'", sql)
        self.assertIn("IS NOT DISTINCT FROM TIMESTAMPTZ '2026-01-01T03:00:00+03:00'", sql)
        self.assertNotIn("WHERE id =", sql)
        self.assertIn("AND supertype = 'Фьючерсы'", sql)
        self.assertIn("AND (step_price IS NULL OR step_price = 1)", sql)
        self.assertIn("WHEN COUNT(*) = 1", sql)
        self.assertIn("IS NOT DISTINCT FROM NULL::timestamptz",
                      render([dict(row, last_day_of_appeal='')]))
        with self.assertRaises(ValueError):
            render([dict(row, last_day_of_appeal='2026-01-01T00:00:00')])
        with self.assertRaises(ValueError):
            render([row, dict(row, id='100',
                              last_day_of_appeal='2026-01-01T00:00:00+00:00')])
        self.assertEqual(2, render([row, dict(row, id='100',
                         last_day_of_appeal='2027-01-01T00:00:00+00:00')]).count('UPDATE securities'))

    def test_rejects_duplicate_or_wrong_target(self):
        row = dict(id='1', trade_code='X', instrument_type='A', last_day_of_appeal='', step_price='1')
        with self.assertRaises(ValueError):
            render([row, row])
        with self.assertRaises(ValueError):
            render([dict(row, step_price='2')])


if __name__ == '__main__':
    unittest.main()
