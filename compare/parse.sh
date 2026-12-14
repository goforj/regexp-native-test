#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
sourceRoot=$(go env GOROOT)
out="$PWD/results"
work="${RUNNER_TEMP:?}/parse"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
cd compare
echo "commit=$GITHUB_SHA"
go version
test "$(go env GOHOSTARCH)" = "$TARGET"
lscpu | grep -E 'Architecture:|^CPU\(s\):|Model name:|Vendor ID:'
echo "f93b85f4b63a6f6ecb5c1452a6c0ded1fef5953f9c73e5d814dfc08207e7d1b6  $sourceRoot/src/regexp/syntax/parse.go" | sha256sum --check
sha256sum parse.sh syntax_test.go gap_test.go compile_test.go parse_test.go exact-once.patch exact-tidy.patch exact.patch flatten_test.go
for variant in stock exact-once exact-tidy exact; do
    folder="$work/$variant"
    mkdir -p "$folder/src/regexp/syntax"
    cp "$sourceRoot/src/regexp/syntax/parse.go" "$folder/src/regexp/syntax"
    if test "$variant" != stock; then
        git -C "$folder" apply --whitespace=error "$PWD/$variant.patch"
    fi
    python3 - "$sourceRoot" "$folder" <<'PY'
import json,sys
from pathlib import Path
go,d=map(Path,sys.argv[1:])
over={str(go/f.relative_to(d)):str(f) for f in (d/'src/regexp/syntax').glob('*.go')}
(d/'overlay.json').write_text(json.dumps({'Replace':over}))
PY
    export GOFLAGS="-overlay=$folder/overlay.json"
    go test -count=1 regexp/...
    if test "$variant" != stock; then
        go test -count=1 -v -run '^TestLiteral(Byte|Run|SizeGuard)' regexp/syntax
        go vet regexp/...
    fi
    go test -c -o "$folder/control" syntax_test.go parse_test.go
    go test -c -o "$folder/flatten" flatten_test.go
    go test -c -o "$folder/gap" gap_test.go
    go test -c -o "$folder/standard" regexp
    go test -c -o "$folder/build" compile_test.go
done
export GOMAXPROCS=1
sides=(stock exact-once exact-tidy exact)
for i in {0..11}; do
    for j in {0..3}; do
        k=$(((i+j)%4))
        if (( i/4%2 )); then k=$(((i-j+4)%4)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            "$work/$side/flatten" -test.run='^$' -test.bench=. -test.benchtime=60ms -test.benchmem
            "$work/$side/control" -test.run='^$' -test.bench=. -test.benchtime=60ms -test.benchmem
            "$work/$side/gap" -test.run='^$' -test.bench='^BenchmarkGaps$/.*/^compile$' -test.benchtime=60ms -test.benchmem
            "$work/$side/standard" -test.run='^$' -test.bench='^BenchmarkCompile$/^(Onepass|Medium|Hard)$' -test.benchtime=60ms -test.benchmem
            "$work/$side/build" -test.run='^$' -test.bench='^BenchmarkBuild$' -test.benchtime=60ms -test.benchmem
        } >> "$out/$side.bench"
    done
    echo "completed round $i"
done
