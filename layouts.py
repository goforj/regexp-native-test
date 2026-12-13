"""Check whether changing function placement changes the sign of an observed difference."""
from pathlib import Path
import subprocess
import sys

work, out = map(Path, sys.argv[1:])
selection = "^BenchmarkLiteralSearch$/^(ByteClass|ByteFallback|ByteUnicode|ByteLiteral|Start|Miss|MultiFallback|Submatch)$"
for layout in ("literal", "11", "29", "47"):
    for block in range(8):
        order = ["stock", "standalone"][::1 if block % 2 == 0 else -1]
        print(layout, block+1, *order, flush=True)
        for side in order:
            raw = subprocess.check_output([work / f"{side}.{layout}", "-test.run=^$", "-test.cpu=1",
                                           "-test.bench="+selection, "-test.benchtime=60ms", "-test.benchmem"], text=True)
            if sum(line.startswith("Benchmark") for line in raw.splitlines()) != 8:
                raise ValueError(raw)
            with (out / f"layouts-{layout}-{side}.txt").open("a") as f:
                print("pair", block+1, file=f)
                f.write(raw)
