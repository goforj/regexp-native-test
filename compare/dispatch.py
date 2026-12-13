"""Collect unmodified regexp and supplemental application benchmarks in alternating order."""
from pathlib import Path
import subprocess
import sys

work = Path(sys.argv[1]).resolve()
dest = Path(sys.argv[2])
dest.mkdir(parents=True, exist_ok=False)
builds = {label: (work,label) for label in ("stock","early","candidate")}
orders = (("stock","candidate","early"),("early","candidate","stock"),
          ("early","stock","candidate"),("candidate","stock","early"),
          ("stock","early","candidate"),("candidate","early","stock"))
commands = [
    ("regexp", "^Benchmark(Find.*|Literal|NotLiteral|MatchClass.*|ReplaceAll|Anchored.*|OnePass.*|NotOnePass.*)$"),
    ("regexp", "^BenchmarkMatch$/.*/^(1K|32K|1M)$"),
    ("regexp", "^BenchmarkMatch_onepass_regex$/^(1K|32K|1M)$"),
    ("test", "^BenchmarkEndings$"),
]
for pair in range(15):
    print("pair", pair + 1, flush=True)
    for label in orders[pair % len(orders)]:
        tree, variant = builds[label]
        directory = dest
        with (directory / (variant + ".txt")).open("a") as stream:
            print("pair", pair + 1, file=stream)
            for suffix, pattern in commands:
                cmd = [tree / (variant + "." + suffix), "-test.run=^$", "-test.cpu=1",
                       "-test.bench=" + pattern, "-test.benchtime=100ms", "-test.benchmem"]
                result = subprocess.run(cmd, text=True, stdout=subprocess.PIPE)
                stream.write(result.stdout)
                result.check_returncode()
