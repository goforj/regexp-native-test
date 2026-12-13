"""Measure the two changes separately and probe sensitivity to function placement."""
from pathlib import Path
import statistics
import subprocess
import sys

work, out = map(Path, sys.argv[1:])
pattern = "^Benchmark(Literal|FindAllNoMatches|Find|MatchClass|BacktrackStarts)$"
for layout in ("regexp", "11", "29", "47"):
    variants = ["stock", "entry", "filter", "standalone"] if layout == "regexp" else ["stock", "standalone"]
    data = {}
    for n in range(8):
        order = variants[n % len(variants):] + variants[:n % len(variants)]
        if len(variants) == 4 and n >= 4:
            order.reverse()
        print(layout, n+1, *order, flush=True)
        for side in order:
            binary = work / f"{side}.{layout}"
            raw = subprocess.check_output([binary, "-test.run=^$", "-test.cpu=1", "-test.bench="+pattern,
                                           "-test.benchtime=60ms", "-test.benchmem"], text=True)
            rows = {line.split()[0]: float(line.split()[2]) for line in raw.splitlines() if line.startswith("Benchmark")}
            if len(rows) != 8 or any(val <= 0 for val in rows.values()):
                raise ValueError(raw)
            with (out / f"layouts-{layout}-{side}.txt").open("a") as f:
                print("pair", n+1, file=f)
                f.write(raw)
            data.setdefault(side, []).append(rows)
    for case in sorted(data["stock"][0]):
        ratios = [statistics.median(a[case]/b[case] for a,b in zip(data["stock"],data[v])) for v in variants[1:]]
        print(layout, case, *(f"{v}={r:.4f}" for v,r in zip(variants[1:],ratios)), flush=True)
