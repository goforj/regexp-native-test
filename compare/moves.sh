#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
out="$PWD/results"
mkdir -p "$out"
exec > >(tee "$out/moves.log") 2>&1
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:|Hypervisor vendor:'
test "$(uname -m)" = x86_64
grep -qw avx2 /proc/cpuinfo
echo "commit=$GITHUB_SHA"
go version
sha256sum compare/{blocks.patch,vex.patch,moves.go,moves.py}
work="${RUNNER_TEMP:?}/moves"
python3 compare/moves.py "$work"
(
    cd "$work"
    for side in legacy vector early; do
        go tool asm -S -I "$(go env GOROOT)/pkg/include" -o /dev/null "${side}_amd64.s" > "$out/$side.asm"
    done
    GO111MODULE=off go build -o "$RUNNER_TEMP/probe" .
    GOMAXPROCS=1 "$RUNNER_TEMP/probe" > "$out/moves.txt"
)
python3 - "$out/moves.txt" >> "$GITHUB_OUTPUT" <<'PYTHON'
from statistics import median
import sys
rows=[list(map(int,line.split())) for line in open(sys.argv[1])]
assert len(rows)==216
samples=[[ns/n for step,size,j,k,ns,n in rows if step==1 and size==32 and k==i] for i in range(2)]
assert all(len(x)==12 for x in samples)
affected=median(samples[0])>2*median(samples[1])
print('pinned='+str(affected).lower())
PYTHON
