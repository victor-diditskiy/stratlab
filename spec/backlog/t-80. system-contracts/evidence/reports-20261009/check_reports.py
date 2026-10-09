"""Проверка целостности документарного переноса; не запуск приложения/БД/тестов Go."""
from pathlib import Path
import hashlib
import json
import re
import subprocess
import zipfile

OUT = Path(__file__).resolve().parent
TASK = OUT.parent.parent
WT = Path('/private/tmp/t80-system-contracts')
BASE = '1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8'


def git(*args):
    return subprocess.check_output(['git', '-C', str(WT), *args])


def digest(data):
    return hashlib.sha256(data).hexdigest()


coverage = json.loads((OUT / 'coverage.json').read_text())
assert git('rev-parse', 'HEAD').decode().strip() == BASE
assert not git('diff', '--name-only', BASE, '--', 'internal', 'cmd', 'frontend', 'migrations', 'testdata')
assert not git('diff', '--cached', '--name-only')
contract = WT / 'spec/contracts/report-metrics/r01.md'
text = contract.read_text()
ids = re.findall(r'^## (REPORTS-(?:REQ|AC|CON)-\d+)', text, re.M)
expected = {f'REPORTS-{kind}-{i:03}' for kind in ('REQ', 'AC') for i in range(1, 14)}
expected.update({'REPORTS-CON-001', 'REPORTS-CON-002'})
assert len(ids) == len(set(ids)) and set(ids) == expected
assert BASE in text and 'не опубликован' in text
mapped = {target for group in coverage['groups'] for target in group['targets']}
assert mapped == expected
paths = set(coverage['supporting_sources'])
for group in coverage['groups']:
    paths.add(group['path'])
    source = (WT / group['path']).read_text()
    for symbol in group['symbols']:
        assert re.search(r'\b' + re.escape(symbol) + r'\b', source), (group['path'], symbol)
for kind, count, filename in [('ac', 50, 'acceptance_criteria.md'), ('req', 48, 'requirements.md'), ('con', 25, 'constraints.md')]:
    entries = coverage['historical_' + kind]
    source = (WT / 'spec/t-67. report-metrics-correctness' / filename).read_text()
    source_ids = set(re.findall(r'^### (' + kind.upper() + r'-[A-Z]+-\d+) —', source, re.M))
    assert len(entries) == count and {e['source_id'] for e in entries} == source_ids
    for entry in entries:
        assert entry['result'] and entry['reason']
        for target in entry['targets']:
            assert target in expected or re.search(r'^### ' + re.escape(target) + r'$', text, re.M), target

# Полная модель полей, не только выбранные математические примеры.
mapper = (WT / 'internal/store/report_mapping.go').read_text()
fields = re.findall(r'"([a-z_]+)"', mapper.split('var generalMetricColumns = []string{', 1)[1].split('}', 1)[0])
assert len(fields) == 62 and len(set(fields)) == 62
matrix = text.split('Матрица поддерживаемых полей', 1)[1].split('## REPORTS-AC-001', 1)[0]
view = (WT / 'migrations/20261003000103_t67_canonical_views.sql').read_text()
for field in fields:
    assert re.search(r'\b' + field + r'\b', matrix), field
    assert "'general." + field + "'" in view, field
for number in range(1, 4):
    gap = f'GAP-REPORTS-{number:03}'
    assert gap in text and gap in (TASK / 'requirements_discrepancies.md').read_text()
for number in range(1, 7):
    assert f'### L-{number:03}' in text
for anchor in re.findall(r'\]\(#(l-\d+)\)', text):
    assert f'### {anchor.upper()}' in text
assert '(report-metrics/r01.md)' in (WT / 'spec/contracts/README.md').read_text()
assert 'MIG-003 — результат двунаправленного разбора' in (TASK / 'migration-map.md').read_text()

sources = {}
with zipfile.ZipFile(OUT / 'sources-B.zip', 'w', zipfile.ZIP_DEFLATED) as archive:
    for path in sorted(paths):
        assert not any(part == '.idea' or part == '.env' or part.startswith('.env.') for part in Path(path).parts)
        data = git('show', BASE + ':' + path)
        assert data == (WT / path).read_bytes(), path
        archive.writestr(path, data)
        sources[path] = digest(data)

items = {
    'spec/contracts/report-metrics/r01.md': contract,
    'spec/contracts/README.md': WT / 'spec/contracts/README.md',
    'migration-map.md': TASK / 'migration-map.md',
    'requirements_discrepancies.md': TASK / 'requirements_discrepancies.md',
    'semantic-review.md': OUT / 'semantic-review.md',
    'coverage.json': OUT / 'coverage.json',
    'check_reports.py': Path(__file__).resolve(),
}
checked = {}
with zipfile.ZipFile(OUT / 'checked.zip', 'w', zipfile.ZIP_DEFLATED) as archive:
    for name, path in items.items():
        data = path.read_bytes()
        assert all(not line.endswith((' ', '\t')) for line in data.decode().splitlines()), name
        archive.writestr(name, data)
        checked[name] = digest(data)
result = {
    'validation': 'VAL-DOMAIN-REPORTS', 'source_snapshot': BASE, 'result': 'PASS',
    'method': 'Авторская смысловая сверка + static source/ID/field/traceability checks',
    'runtime': 'NOT_RUN', 'publication': 'NOT_PUBLISHED',
    'normative_ids': ids, 'general_fields': fields,
    'historical': {'req': 48, 'ac': 50, 'con': 25}, 'sources': sources, 'checked': checked,
    'archives': {name: digest((OUT / name).read_bytes()) for name in ('sources-B.zip', 'checked.zip')},
    'limits': ['Только report-metrics на B; авторский review', 'runtime/DB/миграции/UI build не запускались',
               'GAP записаны, не исправлены', 'соседние домены и сверка B..T ещё ожидают проверки'],
}
(OUT / 'result.json').write_text(json.dumps(result, ensure_ascii=False, indent=2) + '\n')
print(json.dumps({k: result[k] for k in ('validation', 'result', 'runtime', 'source_snapshot', 'historical', 'archives')}, ensure_ascii=False))
