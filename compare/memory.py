import statistics
import subprocess
import sys
from pathlib import Path

rounds = int(sys.argv[1])
path = Path("data/50000000")
expected = path.with_suffix(".out").read_bytes()
times = []
for i in range(rounds):
    result = subprocess.run(
        ["./onebrc", path.with_suffix(".txt"), "--memory"], capture_output=True, check=True
    )
    count, nanos = map(int, result.stderr.split())
    if count != 1_000_000_000 or result.stdout != expected:
        raise SystemExit(f"Wrong count or summary after replaying 50M rows 20 times ({count} rows)")
    seconds = nanos / 1e9
    times.append(seconds)
    print(f"Memory {i + 1}  {seconds:.4f} s  {count:,} rows  verified", flush=True)

median = statistics.median(times)
print(f"50M rows × 20 in memory  median {median:.4f} s  {1000 / median:.2f} M rows/s")
