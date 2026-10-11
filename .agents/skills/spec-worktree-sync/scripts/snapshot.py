#!/usr/bin/env python3
"""Снимок spec вне repository и проверка среза; без записи в checkout."""
import argparse
import hashlib
import json
import subprocess
import tempfile
from pathlib import Path


def git(root, *args):
    return subprocess.check_output(['git', '-C', str(root), *args])


def inventory(root):
    head = git(root, 'rev-parse', 'HEAD').decode().strip()
    status = git(root, 'status', '--porcelain=v1', '-z', '--untracked-files=all', '--', 'spec/').decode()
    paths = git(root, 'ls-files', '-z', '--cached', '--others', '--exclude-standard', '--', 'spec/').decode().split('\0')
    contents, skipped = {}, []
    for name in sorted(set(filter(None, paths))):
        rel = Path(name)
        if rel.parts[0] != 'spec' or '..' in rel.parts:
            raise ValueError('unexpected path')
        if any(p in {'.idea', '.ssh', '.config', '.gnupg'} or p == '.env' or p.startswith('.env.') for p in rel.parts):
            skipped.append(name)
            continue
        path = root / rel
        if any(p.is_symlink() for p in [path, *path.parents] if p != root):
            skipped.append(name)
            continue
        contents[name] = path.read_bytes() if path.is_file() else None
    hashes = {n: hashlib.sha256(v).hexdigest() if v is not None else None for n, v in contents.items()}
    return {'root': str(root), 'head': head, 'status': status, 'hashes': hashes, 'skipped': skipped}, contents


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('operation', choices=['snapshot', 'check'])
    parser.add_argument('path', type=Path)
    args = parser.parse_args()
    if args.operation == 'check':
        expected = json.loads(args.path.read_text())
        actual, _ = inventory(Path(expected['root']))
        if actual != expected:
            raise SystemExit('CHANGED: checkout differs from snapshot')
        print('UNCHANGED')
        return
    root = args.path.resolve()
    if Path(git(root, 'rev-parse', '--show-toplevel').decode().strip()).resolve() != root:
        raise SystemExit('checkout root required')
    state, contents = inventory(root)
    target = Path(tempfile.mkdtemp(prefix='spec-sync-'))
    for name, data in contents.items():
        if data is not None:
            dest = target / 'files' / name
            dest.parent.mkdir(parents=True, exist_ok=True)
            dest.write_bytes(data)
    again, _ = inventory(root)
    if again != state:
        raise SystemExit('CHANGED during snapshot; discard ' + str(target))
    manifest = target / 'manifest.json'
    manifest.write_text(json.dumps(state, ensure_ascii=False, indent=2) + '\n')
    print(manifest)


if __name__ == '__main__':
    main()
