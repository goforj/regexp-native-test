"""Recompute suite, sensitivity and individual estimates from raw benchmark logs."""
import json
import math
from pathlib import Path
import random
import statistics as stats
import sys

root = Path(sys.argv[1])
small = {"Benchmark" + name for name in """
Find FindAllNoMatches FindAllTenMatches FindString FindSubmatch FindStringSubmatch
Literal NotLiteral MatchClass MatchClass_InRange ReplaceAll AnchoredLiteralShortNonMatch
AnchoredLiteralLongNonMatch AnchoredShortMatch AnchoredLongMatch OnePassShortA
NotOnePassShortA OnePassShortB NotOnePassShortB OnePassLongPrefix OnePassLongNotPrefix
""".split()}
sizes = ["1K", "32K", "1M"]
anchored = {f"BenchmarkMatch/{family}/{size}"
            for family in ("Easy0", "Easy0i", "Easy1", "Medium", "Hard") for size in sizes}
rest = {f"BenchmarkMatch/Hard1/{size}" for size in sizes} | {
        f"BenchmarkMatch_onepass_regex/{size}" for size in sizes}
suite = small | anchored | rest
panel = {"BenchmarkEndings/" + name for name in "Miss Hit SameEnd Fold Lines TinyHit TinyMiss TinySameEnd".split()}
groups = {"Go suite": suite, "End-anchored misses": anchored, "Other Go cases": suite - anchored,
          "Other cases without prior shortcuts": (suite - anchored) - {"BenchmarkLiteral", "BenchmarkMatchClass", "BenchmarkMatchClass_InRange"},
          "Short operations": small, "Other size sweeps": rest, "Supplement": panel,
          "Supplement without quick rejections": panel - {"BenchmarkEndings/" + x for x in ("Miss","TinyMiss")}}
pairs = 15

def collect(label):
    runs = []
    for line in (root / (label + ".txt")).read_text().splitlines():
        cells = line.split()
        if line.startswith("pair "):
            runs.append({})
            if int(cells[1]) != len(runs):
                raise ValueError("incorrect pair number")
        if line.startswith("Benchmark"):
            row = runs[-1]
            if cells[0] in row:
                raise ValueError("duplicate " + cells[0])
            values = [float(cells[cells.index(unit) - 1]) for unit in ["ns/op", "B/op", "allocs/op"]]
            if not all(math.isfinite(x) and x >= 0 for x in values) or values[0] == 0:
                raise ValueError("invalid benchmark sample")
            row[cells[0]] = values
    if len(runs) != pairs or any(set(row) != suite | panel for row in runs):
        raise ValueError("missing or extra measurements for " + label)
    return runs

a, b = collect("stock"), collect("candidate")
rng = random.Random(42315)
draws = [rng.choices(range(pairs), k=pairs) for _ in range(20000)]
def estimate(ratios):
    boot = sorted(stats.median(ratios[i] for i in draw) for draw in draws)
    return dict(paired=stats.median(ratios), lower=boot[499], upper=boot[19499])

ratios = {k: [x[k][0] / y[k][0] for x,y in zip(a,b)] for k in suite | panel}
result = {}
blocked = False
for group, keys in groups.items():
    ratios_by_pair = [stats.geometric_mean(ratios[k][i] for k in sorted(keys)) for i in range(pairs)]
    record = estimate(ratios_by_pair)
    if group == "Go suite" and record["lower"] <= 2:
        blocked = True
    result[group] = dict(record, cases=len(keys))
    print(f"{group:40} {len(keys):2} cases {record['paired']:.4f}x [{record['lower']:.4f}, {record['upper']:.4f}]")
for key in sorted(ratios):
    record = estimate(ratios[key])
    for name, data in (("stock",a),("candidate",b)):
        record[name] = list(map(stats.median, zip(*(run[key] for run in data))))
    issues = []
    if record["upper"] < 1:
        issues.append("slower")
        blocked = True
    elif record["paired"] < 1:
        issues.append("lower median, inconclusive")
    if any(x>y for x,y in zip(record["candidate"][1:], record["stock"][1:])):
        issues.append("check heap")
        blocked = True
    result[key] = record
    print(f"{key:44} {record['paired']:12.4f}x [{record['lower']:.4f}, {record['upper']:.4f}]", *issues)
(root / "summary.json").write_text(json.dumps(result, indent=2)+"\n")
print("WITHHOLD" if blocked else "Engine checks passed. Separate application and safety gates required.")
sys.exit(1 if blocked else 0)
