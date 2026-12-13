"""Регрессия пропущенного INSERT CNY и отдельного восстановления записей."""
import csv
from pathlib import Path
import re
import unittest

ROOT = Path(__file__).resolve().parents[1]
MIGRATION = ROOT / 'migrations/20251108205057_add_futures_to_securities.sql'
REPAIR = ROOT / 'scripts/sql/add_missing_cny_futures.sql'


class CnySeedTests(unittest.TestCase):
    def setUp(self):
        with (ROOT / 'spec/backlog/t-62. instrument-risk-specification/futures-step-price-manifest.csv').open() as stream:
            self.rows = [row for row in csv.DictReader(stream) if row['instrument_type'] == 'CNY']
        self.assertEqual(20, len(self.rows))

    def test_up_insert_terminates_before_statement_end(self):
        block = MIGRATION.read_text().split('-- +goose StatementEnd', 1)[0]
        self.assertIn('INSERT INTO public.securities', block)
        self.assertTrue(block.rstrip().endswith(';'), 'goose 3.10 обрезает хвост после последней ;')

    def test_seed_preserves_all_contracts(self):
        up = MIGRATION.read_text().split('-- +goose Down', 1)[0]
        tickers = re.findall(r"'(CR[HMUZ][0-9])'\s*,\s*'\1'", up)
        self.assertEqual([row['trade_code'] for row in self.rows], tickers)

    def test_repair_has_twenty_separate_inserts_without_other_writes(self):
        sql = REPAIR.read_text()
        self.assertEqual(20, sql.count('INSERT INTO public.securities'))
        self.assertNotIn('-- +goose', sql)
        self.assertIsNone(re.search(r'(?im)^\s*(UPDATE|DELETE|CREATE|ALTER|DROP|TRUNCATE)\b', sql))
        actual = re.findall(r"'(CR[HMUZ][0-9])', '\1', TIMESTAMPTZ '([^']+)', 0\.001, 1\);", sql)
        self.assertEqual([(row['trade_code'], row['last_day_of_appeal']) for row in self.rows], actual)

    def test_repair_checks_database_absence_and_completeness(self):
        sql = REPAIR.read_text()
        self.assertIn("current_database() = :'expected_database'", sql)
        self.assertLess(sql.index('COUNT(*) = 0'), sql.index('INSERT INTO'))
        self.assertIn('BEGIN READ WRITE;', sql)
        self.assertLess(sql.index('COUNT(*) = 20'), sql.index('COMMIT;'))
        self.assertTrue(sql.rstrip().endswith('COMMIT;'))


if __name__ == '__main__':
    unittest.main()
