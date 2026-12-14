#!/usr/bin/env bash
set -euo pipefail
export GOARCH="$TARGET" GOTOOLCHAIN=local GOWORK=off CGO_ENABLED=0
out="$PWD/results"
mkdir -p "$out"
exec > >(tee "$out/check.log") 2>&1
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:'
echo "$GITHUB_SHA"
go version
test "$(go env GOVERSION)" = go1.27.0
root="$(go env GOROOT)"
cd compare
sha256sum *.patch *.go *.sh *.sha256
(cd "$root" && sha256sum --check -) <regexp.sha256
work="$RUNNER_TEMP/quote-width"
sides=(stock quote native helper bytes)
for side in "${sides[@]}"; do
    d="$work/$side"
    mkdir -p "$d/src/regexp"
    cp "$root/src/regexp/regexp.go" "$d/src/regexp/"
    if test "$side" != stock; then
        (cd "$d" && git apply --whitespace=error -) < "$side.patch"
    fi
    sha256sum "$d/src/regexp/regexp.go" | cut -d' ' -f1 >"$out/$side.sha256"
    cp pairs_test.go "$d/src/regexp/"
    python3 - "$root" "$d" <<'PY'
from pathlib import Path
import sys,json
r,d=map(Path,sys.argv[1:])
for tests in [True,False]:
    mapping={str(r/f.relative_to(d)):str(f) for f in d.rglob('*.go') if tests or not f.name.endswith('_test.go')}
    (d/('check' if tests else 'bench')).write_text(json.dumps({'Replace':mapping}))
PY
    echo "testing $side"
    go test -overlay="$d/check" -count=1 -v -run='^TestQuoteMeta' regexp
    go test -overlay="$d/bench" -c -o "$d/standard" regexp
    go test -overlay="$d/bench" -c -o "$d/extra" escape_test.go
done
export GOMAXPROCS=1
for i in {0..14}; do
    for j in {0..4}; do
        k=$(((i+j)%5))
        if ((i/5%2)); then k=$(((i-j+5)%5)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            for suite in standard extra; do
                "$work/$side/$suite" -test.run='^$' -test.bench='^Benchmark(QuoteMeta|Escape)' -test.benchtime=55ms -test.benchmem
            done
        } >> "$out/$side.bench"
    done
    echo "completed round $i"
done
