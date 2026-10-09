from hashlib import sha256
from pathlib import Path
import json
import zipfile

root = Path(__file__).resolve().parents[5]
evidence = Path(__file__).resolve().parent
paths = [
    "spec/contracts/reference-data/r01.md",
    "spec/contracts/README.md",
    "spec/backlog/t-80. system-contracts/migration-map.md",
    "spec/backlog/t-80. system-contracts/requirements_discrepancies.md",
    "spec/backlog/t-80. system-contracts/checkpoint_phase-5.md",
    "spec/upcoming_backlog.md",
    "spec/backlog/t-80. system-contracts/evidence/reference-20261009/semantic-review.md",
    "spec/backlog/t-80. system-contracts/evidence/reference-20261009/coverage.json",
    "spec/backlog/t-80. system-contracts/evidence/reference-20261009/check_reference.py",
]
archive = evidence / "checked.zip"
with zipfile.ZipFile(archive, "w", compression=zipfile.ZIP_DEFLATED) as bundle:
    for rel in paths:
        bundle.write(root / rel, rel)

files = {rel: sha256((root / rel).read_bytes()).hexdigest() for rel in paths}
result = {
    "validation_id": "VAL-DOMAIN-REFERENCE",
    "result": "PASS",
    "source_snapshot": "1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8",
    "checked_archive": "spec/backlog/t-80. system-contracts/evidence/reference-20261009/checked.zip",
    "checked_archive_sha256": sha256(archive.read_bytes()).hexdigest(),
    "files_sha256": files,
    "limitations": ["Static analysis only", "No tests rerun", "No DB access or migration", "No live broker/robot"],
}
(evidence / "result.json").write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n")
print(json.dumps({"checked_archive_sha256": result["checked_archive_sha256"], "candidate_sha256": files[paths[0]]}, indent=2))
