"""Финальная документарная проверка состояния T-80; runtime не запускается."""
from pathlib import Path
import json
import subprocess

ROOT = Path(__file__).resolve().parents[4]
TASK = ROOT / "spec/backlog/t-80. system-contracts"
EVIDENCE = TASK / "evidence/final-20261009"
B = "1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8"
T = "c13fd5ea230c6e2404ee330573c98f847769ed2e"


def git(*args: str) -> str:
    return subprocess.check_output(["git", "-C", str(ROOT), *args], text=True).strip()


assert git("rev-parse", "refs/t80/baseline") == B
assert git("rev-parse", "refs/heads/master") == T
assert len(list(TASK.glob("checkpoint_phase-*.md"))) >= 22
assert all("COMPLETE" in (TASK / f"checkpoint_phase-{n}.md").read_text() for n in range(1, 23))
status = (TASK / "status.md").read_text()
assert "Состояние задачи: COMPLETE подготовки / READY_FOR_INTEGRATION" in status
assert "22 / ST-TRANSFER / передача | COMPLETE" in status
assert "integration_id | t80-contracts-20261009-01" in status
assert "INTEGRATED не заявлен" in status
manifest = json.loads((EVIDENCE / "package-manifest.json").read_text())
assert manifest["integration_id"] == "t80-contracts-20261009-01"
assert manifest["code_source_sha"] == T
transfer = json.loads((EVIDENCE / "transfer-result.json").read_text())
assert transfer["validation_id"] == "VAL-STAGE-TRANSFER"
assert transfer["result"] == "PASS"
result = {
    "evidence_id": "EV-FINAL-STATE-001",
    "validation_id": "VAL-FINAL-STATE",
    "result": "PASS",
    "stage_count": 22,
    "B": B,
    "T": T,
    "integration_id": manifest["integration_id"],
    "package_files": len(manifest["files"]),
    "runtime": "NOT_RUN",
    "git_integration": "NOT_PERFORMED",
    "limits": "Проверено состояние документарной подготовки; нормативная интеграция и runtime проверки не выполнялись.",
}
(EVIDENCE / "final-result.json").write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n")
print("VAL-FINAL-STATE PASS: 22 stages, T and package state verified")
