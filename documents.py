"""Rotate three builds within every block, keeping default and shuffled layouts separate."""
from pathlib import Path
import subprocess
import sys

work, out = map(Path, sys.argv[1:])
variants = ["stock", "isolated", "standalone"]
for seed in ("short",0,11,29,47,71,97,113,137):
    for block in range(15 if seed=="short" else 6):
        order = variants[block%3:]+variants[:block%3]
        if block%6>=3:
            order.reverse()
        print(seed,block+1,*order,flush=True)
        for name in order:
            if seed=="short":
                pattern, duration, count = "^Benchmark(Literal|Find|FindSubmatch|FindAllNoMatches|BacktrackStarts)$","100ms",8
            else:
                large = seed in (0,11,29,47) and block<3
                pattern = "^BenchmarkDocument$/^ASCII$/^(1MiB|100MiB)$" if large else "^BenchmarkDocument$/^ASCII$/^1MiB$"
                duration, count = "1x", 2 if large else 1
            result = subprocess.check_output([work/f"{name}.{seed}", "-test.run=^$", "-test.cpu=1",
                                              "-test.bench="+pattern, "-test.benchtime="+duration, "-test.benchmem"], text=True)
            if sum(row.startswith("Benchmark") for row in result.splitlines())!=count:
                raise ValueError(result)
            with (out/f"{name}-{seed}.txt").open("a") as f:
                print("pair",block+1,file=f)
                f.write(result)
