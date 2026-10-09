from pathlib import Path
import subprocess

root = Path(__file__).resolve().parents[5]
expected = "1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8"
head = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
assert head == expected, f"expected B {expected}, got {head}"

candidate = (root / "spec/contracts/reference-data/r01.md").read_text()
assert "Source_snapshot B: `" + expected + "`" in candidate
for marker in (
    "REFERENCE-REQ-001", "REFERENCE-REQ-002", "REFERENCE-REQ-003",
    "REFERENCE-REQ-004", "REFERENCE-AC-001", "REFERENCE-AC-002",
    "REFERENCE-AC-003", "REFERENCE-AC-004", "CON-REFERENCE-001",
    "GAP-REFERENCE-001", "GAP-REFERENCE-002", "GAP-REFERENCE-003",
):
    assert marker in candidate, marker

securities = (root / "internal/store/securities.go").read_text()
dates = (root / "internal/store/trading_date_store.go").read_text()
candles = (root / "internal/store/price_candle_store.go").read_text()
calculator = (root / "internal/trading_dates/calculator.go").read_text()
assert "type DatesMap" not in dates
assert "DatesMap  map[string]struct{}" in dates
assert 'ON CONFLICT (date) DO NOTHING' in dates
assert "string_date" in dates and 'date.Format("2006-01-02")' in dates
assert "Europe/Moscow" in candles and "SELECT DISTINCT DATE(datetime AT TIME ZONE" in candles
assert "store.Timeframe1d" in calculator
assert "PriceStep" in securities and "LastDayOfAppeal" in securities

consumers = subprocess.check_output(
    ["rg", "-l", "GetTradingDates\\(", "internal", "cmd", "-g", "*.go"],
    cwd=root, text=True,
)
assert "internal/trading_system/momentum.go" in consumers
assert "internal/trading_system/executor.go" in consumers

print(f"PASS VAL-DOMAIN-REFERENCE static inventory; HEAD={head}; no runtime/DB assertions")
