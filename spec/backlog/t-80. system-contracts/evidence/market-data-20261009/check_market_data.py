from pathlib import Path
import subprocess

root = Path(__file__).resolve().parents[5]
expected = "1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8"
head = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
assert head == expected, f"expected B {expected}, got {head}"
candidate = (root / "spec/contracts/market-data/r01.md").read_text()
gaps = (root / "spec/backlog/t-80. system-contracts/requirements_discrepancies.md").read_text()
for marker in [f"MARKET-REQ-{i:03}" for i in range(1, 6)] + [f"MARKET-AC-{i:03}" for i in range(1, 6)]:
    assert marker in candidate, marker
for marker in [f"GAP-MARKET-DATA-{i:03}" for i in range(1, 5)]:
    assert marker in candidate and marker in gaps, marker
checks = {
    "internal/price/gluer/gluer.go": ["if itemTs == lastDatetime", "continue"],
    "internal/price/cache/glued_cache.go": ["if partPrices != nil", "return c.prices, nil"],
    "internal/price/loader/loader.go": ["func (l *PriceLoader) startSavingPrices", "return"],
    "internal/price/provider/provider.go": ["func (p *moexProvider) requestPricesWithRetry", "maxRetries"],
    "internal/price/candle_calculator/candle_calculator.go": ["CalculateCandlesForTimeframe"],
    "internal/price/candle_num_calculator/calculator.go": ["func (c *calculator) Calculate"],
    "internal/store/price_candle_store.go": ["AddBatchIgnoreDuplicates", "FindBy"],
}
for path, needles in checks.items():
    source = (root / path).read_text()
    for needle in needles:
        assert needle in source, (path, needle)
assert len(__import__("re").findall(r"^## MIG-001 / ST-COMMON", (root / "spec/backlog/t-80. system-contracts/migration-map.md").read_text(), __import__("re").M)) == 1
flow = (root / ".claude/promts/task_flow.md").read_text()
short_flow = (root / ".claude/promts/short-task-flow.md").read_text()
migration_flow = (root / "spec/backlog/t-80. system-contracts/migration_flow.md").read_text()
assert "Не синхронизируй промежуточные правки этапа в основной checkout" in flow
assert "передай весь этап целиком" in short_flow
assert "Редакция: 10." in migration_flow and "перенести этот пакет целиком" in migration_flow
print(f"PASS VAL-DOMAIN-MARKET-DATA static inventory; HEAD={head}; runtime/DB/network not checked")
