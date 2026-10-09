"""Проверка структуры и доступности position-lifecycle evidence; runtime не запускается."""
from pathlib import Path
from urllib.parse import unquote
import hashlib
import json
import re
import subprocess
import zipfile

ROOT = Path(__file__).resolve().parents[5]
TASK = ROOT / 'spec/backlog/t-80. system-contracts'
EVIDENCE = Path(__file__).resolve().parent
BASE = '1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8'


def digest(data):
    return hashlib.sha256(data).hexdigest()


def anchors(body):
    result = set(re.findall(r'<a\s+id="([^"]+)"', body))
    counts = {}
    for heading in re.findall(r'^#{1,6}\s+(.+)$', body, re.M):
        slug = re.sub(r'[^\w\- ]', '', heading.lower()).replace(' ', '-')
        number = counts.get(slug, 0)
        counts[slug] = number + 1
        result.add(slug + (f'-{number}' if number else ''))
    return result


def links(path, body):
    for target in re.findall(r'\]\(([^\n]+?)\)', body):
        target = unquote(target.strip('<>'))
        if '://' in target:
            continue
        name, _, fragment = target.partition('#')
        resolved = (path.parent / name).resolve() if name else path
        assert resolved.is_relative_to(ROOT), target
        assert not any(x == '.idea' or x == '.env' or x.startswith('.env.') for x in resolved.parts)
        assert resolved.exists(), ('missing link', target)
        if fragment:
            assert fragment in anchors(resolved.read_text()), ('missing anchor', target)


def check():
    manifest = json.loads((EVIDENCE / 'sources-B.json').read_text())
    assert manifest['source_snapshot'] == BASE
    with zipfile.ZipFile(EVIDENCE / 'sources-B.zip') as saved:
        for source in manifest['sources']:
            path = source['path']
            assert not any(x == '.idea' or x == '.env' or x.startswith('.env.') for x in Path(path).parts)
            data = subprocess.check_output(['git', 'show', BASE + ':' + path], cwd=ROOT)
            assert digest(data) == source['sha256'], path
            assert saved.read(path) == data, ('source archive mismatch', path)
    candidate = ROOT / 'spec/contracts/position-lifecycle/r01.md'
    body = candidate.read_text()
    expected = [f'POSITIONS-{kind}-{i:03}' for kind, count in [('REQ', 8), ('AC', 8), ('CON', 2)] for i in range(1, count + 1)]
    assert sorted(re.findall(r'^## (POSITIONS-(?:REQ|AC|CON)-\d{3})\b', body, re.M)) == sorted(expected)
    assert len(re.findall(r'^### L-\d{3}', body, re.M)) == 7
    gaps = (TASK / 'requirements_discrepancies.md').read_text()
    for i in range(1, 4):
        key = f'GAP-POSITIONS-{i:03}'
        assert len(re.findall(r'^### ' + key + r'\b', gaps, re.M)) == 1, key
        assert key in body, key
    mapping = (TASK / 'migration-map.md').read_text().split('## MIG-011 —', 1)[1].split('\n## ', 1)[0]
    for i in range(1, 9):
        assert f'POSITIONS-REQ/AC-{i:03}' in mapping, ('reverse mapping', i)
    for path in [candidate, EVIDENCE / 'semantic-review.md']:
        links(path, path.read_text())
    links(TASK / 'migration-map.md', mapping)
    links(TASK / 'requirements_discrepancies.md', gaps.split('## Position-lifecycle /', 1)[1])
    assert 'position-lifecycle/r01.md' in (ROOT / 'spec/contracts/README.md').read_text()
    result = {'check': 'POSITIONS-STRUCTURE', 'result': 'PASS', 'source_snapshot': BASE,
              'sources_verified': len(manifest['sources']), 'requirements': 8, 'acceptance_criteria': 8,
              'constraints': 2, 'limitations': 7, 'gaps': 3, 'runtime': 'NOT_RUN',
              'semantic_validation': 'separate manual review; validation.md',
              'candidate_sha256': digest(candidate.read_bytes())}
    (EVIDENCE / 'structure-result.json').write_text(json.dumps(result, ensure_ascii=False, indent=2) + '\n')
    print(json.dumps(result, ensure_ascii=False, indent=2))


if __name__ == '__main__':
    check()
