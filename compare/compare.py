import statistics
import subprocess
import sys
import time
from pathlib import Path


def run(program, path):
    start = time.perf_counter()
    result = subprocess.run([program, path], stdout=subprocess.PIPE, check=True)
    elapsed = time.perf_counter() - start
    if result.stdout != path.with_suffix(".out").read_bytes():
        raise SystemExit(f"{program} produced wrong output for {path}")
    return elapsed


rows, rounds = map(int, sys.argv[1:])
programs = {"Blood": "./onebrc", "Go": "data/onebrc-go", "C++": "data/onebrc-cpp"}
samples = sorted(Path("data/samples").glob("measurements-*.txt"))
if len(samples) != 12:
    raise SystemExit("Run ./challenge test to prepare the official samples")
for name, program in programs.items():
    for path in samples:
        run(program, path)
    print(f"{name} passed all {len(samples)} samples", flush=True)

path = Path(f"data/{rows}.txt")
times = {name: [] for name in programs}
names = list(programs)
for i in range(rounds):
    for name in names:
        seconds = run(programs[name], path)
        times[name].append(seconds)
        print(f"Round {i + 1}  {name:5}  {seconds:.4f} s  verified", flush=True)
    names = names[1:] + names[:1]
for name, values in times.items():
    median = statistics.median(values)
    print(f"{name:5}  median {median:.4f} s  {rows / median / 1e6:.2f} M rows/s  {path.stat().st_size / median / 1e9:.2f} GB/s")
