"""Статическая проверка адресов/покрытия и сохранение текста пилота; не runtime-тест."""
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
assert not git('diff', '--name-only', BASE, '--', 'internal', 'cmd', 'migrations')
assert not git('diff', '--cached', '--name-only')
contract = WT / 'spec/contracts/identity/r01.md'
text = contract.read_text()
ids = re.findall(r'^## (IDENTITY-(?:REQ|AC|CON)-\d+)', text, re.M)
expected = {f'IDENTITY-{kind}-{i:03}' for kind in ('REQ', 'AC') for i in range(1, 11)}
expected.add('IDENTITY-CON-001')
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
for i in range(1, 4):
    gap = f'GAP-IDENTITY-{i:03}'
    assert gap in text and gap in (TASK / 'requirements_discrepancies.md').read_text()
for i in range(1, 5):
    assert f'### L-{i:03}' in text
assert '(identity/r01.md)' in (WT / 'spec/contracts/README.md').read_text()
assert 'MIG-002 — результат двунаправленного разбора' in (TASK / 'migration-map.md').read_text()

sources = {}
with zipfile.ZipFile(OUT / 'sources-B.zip', 'w', zipfile.ZIP_DEFLATED) as archive:
    for path in sorted(paths):
        assert not any(part == '.idea' or part == '.env' or part.startswith('.env.') for part in Path(path).parts)
        data = git('show', BASE + ':' + path)
        assert data == (WT / path).read_bytes(), path
        archive.writestr(path, data)
        sources[path] = digest(data)

checked = {}
items = {
    'spec/contracts/identity/r01.md': contract,
    'spec/contracts/README.md': WT / 'spec/contracts/README.md',
    'migration-map.md': TASK / 'migration-map.md',
    'requirements_discrepancies.md': TASK / 'requirements_discrepancies.md',
    'semantic-review.md': OUT / 'semantic-review.md',
    'coverage.json': OUT / 'coverage.json',
    'check_identity.py': Path(__file__).resolve(),
}
with zipfile.ZipFile(OUT / 'checked.zip', 'w', zipfile.ZIP_DEFLATED) as archive:
    for name, path in items.items():
        data = path.read_bytes()
        assert all(not line.endswith((' ', '\t')) for line in data.decode().splitlines()), name
        archive.writestr(name, data)
        checked[name] = digest(data)

result = {
    'validation': 'VAL-DOMAIN-IDENTITY', 'source_snapshot': BASE,
    'result': 'PASS', 'method': 'author static review + structural source/ID/coverage checks',
    'runtime': 'NOT_RUN', 'publication': 'NOT_PUBLISHED',
    'normative_ids': ids, 'sources': sources, 'checked': checked,
    'archives': {name: digest((OUT / name).read_bytes()) for name in ('sources-B.zip', 'checked.zip')},
    'limits': ['Только identity на B', 'downstream нормы ожидают своих проверок',
               'основная БД/live broker/миграции не использовались', 'сверка B..T ещё не выполнена'],
}
(OUT / 'result.json').write_text(json.dumps(result, ensure_ascii=False, indent=2) + '\n')
print(json.dumps({key: result[key] for key in ('validation', 'result', 'runtime', 'source_snapshot', 'archives')}, ensure_ascii=False))
