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
if grep -q '6975P-C' /proc/cpuinfo; then
    echo 'pinned=true' >> "$GITHUB_OUTPUT"
else
    echo 'pinned=false' >> "$GITHUB_OUTPUT"
fi
