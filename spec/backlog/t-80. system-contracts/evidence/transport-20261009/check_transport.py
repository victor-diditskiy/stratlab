"""Структурная проверка transport evidence; не исполняет runtime и не доказывает семантику кода."""
from pathlib import Path
from urllib.parse import unquote
import hashlib
import json
import re
import subprocess

ROOT = Path(__file__).resolve().parents[5]
TASK = ROOT / 'spec/backlog/t-80. system-contracts'
EVIDENCE = Path(__file__).resolve().parent
BASE = '1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8'


def digest(data):
    return hashlib.sha256(data).hexdigest()


def anchors(body):
    counts = {}
    result = set(re.findall(r'<a\s+id="([^"]+)"', body))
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
        file_name, _, fragment = target.partition('#')
        resolved = (path.parent / file_name).resolve() if file_name else path
        assert resolved.is_relative_to(ROOT), ('outside root', target)
        assert not any(part in ('.idea', '.env') or part.startswith('.env.') for part in resolved.parts)
        assert resolved.exists(), ('missing link', str(path), target)
        if fragment:
            assert fragment in anchors(resolved.read_text()), ('missing anchor', str(path), target)


def check():
    assert subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip() == BASE
    manifest = (EVIDENCE / 'sources-B.md').read_text()
    sources = []
    for expected, name in re.findall(r'^\| `([0-9a-f]{64})` \| `([^`]+)` \|$', manifest, re.M):
        if '/' in name or name in ('go.mod', 'go.sum'):
            data = subprocess.check_output(['git', 'show', f'{BASE}:{name}'], cwd=ROOT)
            assert (ROOT / name).read_bytes() == data, ('source drift', name)
        else:
            data = (EVIDENCE / 'external/go-finam-grpc-v0.8.1' / name).read_bytes()
        assert digest(data) == expected, ('source digest mismatch', name)
        sources.append(name)
    assert len(sources) == len(set(sources)), 'duplicate source'
    candidate = ROOT / 'spec/contracts/broker-transport/r01.md'
    body = candidate.read_text()
    expected_ids = [f'TRANSPORT-{kind}-{i:03}' for kind, count in [('REQ', 7), ('AC', 7), ('CON', 1)] for i in range(1, count + 1)]
    headings = re.findall(r'^## (TRANSPORT-(?:REQ|AC|CON)-\d{3})\b', body, re.M)
    assert sorted(headings) == sorted(expected_ids), headings
    assert len(re.findall(r'^### L-\d{3}', body, re.M)) == 8
    gaps = (TASK / 'requirements_discrepancies.md').read_text()
    for i in range(1, 7):
        key = f'GAP-TRANSPORT-{i:03}'
        assert len(re.findall(r'^### ' + key + r'\b', gaps, re.M)) == 1, key
        assert key in body, key
    mapping = (TASK / 'migration-map.md').read_text()
    transport_mapping = mapping.split('## MIG-006 /', 1)[1].split('\n## ', 1)[0]
    assert 'T-41' in transport_mapping and 'Будущ' in transport_mapping
    for i in range(1, 8):
        assert f'AC-{i:03}' in transport_mapping, ('reverse mapping', i)
    for path in [candidate, EVIDENCE / 'semantic-review.md', EVIDENCE / 'sources-B.md']:
        links(path, path.read_text())
    # Проверяются новые разделы общих документов; прочие этапы имеют собственное evidence.
    links(TASK / 'migration-map.md', transport_mapping)
    links(TASK / 'requirements_discrepancies.md', gaps.split('### GAP-TRANSPORT-001', 1)[1])
    assert 'broker-transport/r01.md' in (ROOT / 'spec/contracts/README.md').read_text()
    report = {'check': 'TRANSPORT-STRUCTURE', 'result': 'PASS', 'source_snapshot': BASE,
              'sources_verified': len(sources), 'requirements': 7, 'acceptance_criteria': 7,
              'constraints': 1, 'limitations': 8, 'gaps': 6,
              'runtime': 'NOT_RUN', 'semantic_validation': 'separate manual review; see validation.md',
              'candidate_sha256': digest(candidate.read_bytes())}
    print(json.dumps(report, ensure_ascii=False, indent=2))


if __name__ == '__main__':
    check()
