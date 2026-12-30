import statistics
import subprocess
import sys
import time
from pathlib import Path


def run(program, path, *options):
    start = time.perf_counter()
    result = subprocess.run([*program, path, *options], stdout=subprocess.PIPE, check=True)
    elapsed = time.perf_counter() - start
    if result.stdout != path.with_suffix(".out").read_bytes():
        raise SystemExit(f"{program} produced wrong output for {path}")
    return elapsed


rows, rounds = map(int, sys.argv[1:3])
path = Path(f"data/{rows}.txt")
if sys.argv[3:] == ["warm"]:
    times = []
    for i in range(rounds + 1):
        seconds = run(["./onebrc"], path, "--warm")
        label = f"Run {i}" if i else "Warm-up"
        print(f"{label}  {seconds:.4f} s  verified", flush=True)
        if i:
            times.append(seconds)
    print(f"Full file  best {min(times):.4f} s  median {statistics.median(times):.4f} s")
    sys.exit(0)

programs = {"Blood": ["./onebrc"]}
if sys.argv[3:] == ["hoyt"]:
    programs["Go R9"] = ["data/hoyt-r9", "-revision=9"]
else:
    if sys.argv[3:4] == ["simd"]:
        programs = {"Go word": ["data/onebrc-word"], "Go SIMD": ["data/onebrc-simd"]}
        if "neon" in sys.argv[4:]:
            programs["Go NEON"] = ["data/onebrc-neon"]
    else:
        programs.update({"Go": ["data/onebrc-go"], "C++": ["data/onebrc-cpp"]})
    samples = sorted(Path("data/samples").glob("measurements-*.txt"))
    if len(samples) != 12:
        raise SystemExit("Run ./challenge test to prepare the official samples")
    for name, program in programs.items():
        for sample in samples:
            run(program, sample)
        print(f"{name} passed all {len(samples)} samples", flush=True)

if "Go word" in programs:
    for name, program in programs.items():
        seconds = run(program, path)
        print(f"Warm-up  {name:7}  {seconds:.4f} s  verified", flush=True)

times = {name: [] for name in programs}
names = list(programs)
for i in range(rounds):
    for name in names:
        seconds = run(programs[name], path)
        times[name].append(seconds)
        print(f"Round {i + 1}  {name:7}  {seconds:.4f} s  verified", flush=True)
    names = names[1:] + names[:1]
for name, values in times.items():
    median = statistics.median(values)
    print(f"{name:7}  median {median:.4f} s  {rows / median / 1e6:.2f} M rows/s  {path.stat().st_size / median / 1e9:.2f} GB/s")

if "Go R9" in times:
    ratio = statistics.median(times["Go R9"]) / statistics.median(times["Blood"])
    print(f"Blood throughput relative to Go R9  {ratio:.2f}x")
