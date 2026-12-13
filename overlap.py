"""Measure the NFA change on overlapping literals and ordinary controls."""
from pathlib import Path
import subprocess,sys

work,dest=map(Path,sys.argv[1:])
benchmarks=[
    ("overlap", "^BenchmarkRepeatedLiteral$", 100, 2),
    ("literal", "^BenchmarkLiteralSearch$", 75, 18),
    ("regexp", "^Benchmark(Find.*|Literal|NotLiteral|MatchClass.*|ReplaceAll|Anchored.*|OnePass.*|NotOnePass.*)$", 75, 21),
    ("regexp", "^BenchmarkMatch$/.*/^(1K|32K|1M)$", 75, 18),
    ("regexp", "^BenchmarkMatch_onepass_regex$/^(1K|32K|1M)$", 75, 3),
]
for i in range(10):
    order=["stock","nfa"][::1 if i%2==0 else -1]
    print(i+1,*order,flush=True)
    for side in order:
        with (dest/(side+".txt")).open("w" if i==0 else "a") as f:
            print("pair",i+1,file=f)
            for kind,pattern,ms,count in benchmarks:
                text=subprocess.check_output([work/(side+"."+kind),"-test.run=^$","-test.cpu=1","-test.bench="+pattern,"-test.benchtime="+str(ms)+"ms","-test.benchmem"],text=True)
                if sum(row.startswith("Benchmark") for row in text.splitlines())!=count:
                    raise ValueError(text)
                f.write(text)
