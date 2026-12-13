"""Collect native single-processor samples with alternating or balanced build order."""
from pathlib import Path
import subprocess
import sys

stage, work, dest = sys.argv[1], Path(sys.argv[2]), Path(sys.argv[3])
cases = {
    "focus": [("literal", "^BenchmarkLiteralSearch$", 100, 18),
              ("grep", "^BenchmarkGrep$", 150, 6)],
    "standard": [
        ("regexp", "^Benchmark(Find.*|Literal|NotLiteral|MatchClass.*|ReplaceAll|Anchored.*|OnePass.*|NotOnePass.*)$", 100, 21),
        ("regexp", "^BenchmarkMatch$/.*/^(1K|32K|1M)$", 100, 18),
        ("regexp", "^BenchmarkMatch_onepass_regex$/^(1K|32K|1M)$", 100, 3)],
    "documents": [("bench", "^BenchmarkDocument$", 50, 11),
                  ("source", "^BenchmarkDocument$", 50, 4)],
}
pair = ("stock", "standalone")
orders = [pair if i % 2 == 0 else pair[::-1] for i in range(15)]
if stage == "documents":
    orders = orders[:6]
for n, order in enumerate(orders, 1):
    print(n, *order, subprocess.check_output(["uptime"], text=True).strip(), flush=True)
    for side in order:
        with (dest / f"{stage}-{side}.txt").open("a") as f:
            print("pair", n, file=f)
            for ext, pattern, ms, size in cases[stage]:
                data = subprocess.check_output([work / f"{side}.{ext}", "-test.run=^$", "-test.cpu=1",
                        "-test.bench=" + pattern, f"-test.benchtime={ms}ms", "-test.benchmem"], text=True)
                if sum(row.startswith("Benchmark") for row in data.splitlines()) != size:
                    raise ValueError(data)
                f.write(data)
