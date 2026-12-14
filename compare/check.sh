#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
out="$PWD/results"
mkdir -p "$out"
exec > >(tee "$out/check.log") 2>&1
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:'
echo "$GITHUB_SHA"
go version
test "$(go env GOVERSION)" = go1.27.0
test "$(go env GOARCH)" = "$TARGET"
root="$(go env GOROOT)"
cd compare
sha256sum *.patch *.go *.sh *.sha256
(cd "$root" && sha256sum --check -) <prog.sha256
work="$RUNNER_TEMP/word-probes"
sides=(stock context limit upper toggle tag)
for side in "${sides[@]}"; do
    d="$work/$side"
    mkdir -p "$d/src/regexp/syntax"
    cp "$root/src/regexp/syntax/prog.go" "$d/src/regexp/syntax/"
    if test "$side" != stock; then
        (cd "$d" && git apply --whitespace=error -) < "$side.patch"
    fi
    sha256sum "$d/src/regexp/syntax/prog.go" | cut -d' ' -f1 >"$out/$side.sha256"
    cp membership_test.go words_test.go used_test.go "$d/src/regexp/syntax/"
    python3 - "$root" "$d" <<'PY'
from pathlib import Path
import sys,json
r,d=map(Path,sys.argv[1:])
mapping={str(r/f.relative_to(d)):str(f) for f in d.rglob('*.go')}
(d/'opts.json').write_text(json.dumps({'Replace':mapping}))
PY
    echo "testing $side"
    opt="-overlay=$d/opts.json"
    go test "$opt" -count=1 -v -run='^Test(WordDomain|AssertionPairs)$' regexp/syntax
    for layout in default aligned; do
        flags=''
        if test "$layout" = aligned; then flags=-funcalign=64; fi
        go test "$opt" -ldflags="$flags" -c -o "$d/$layout.words" regexp/syntax
        go test "$opt" -ldflags="$flags" -c -o "$d/$layout.caller" caller_test.go
        go test "$opt" -ldflags="$flags" -c -o "$d/$layout.direct" direct_test.go
        for spec in 'words:BenchmarkCountWords.func1' 'caller:BenchmarkCaller.func1' 'direct:countText'; do
            file="$out/$side.$layout.${spec%:*}.asm"
            go tool objdump -s "${spec#*:}$" "$d/$layout.${spec%:*}" > "$file"
            grep -q '^TEXT ' "$file"
        done
    done
done
export GOMAXPROCS=1
for i in {0..11}; do
    for j in {0..5}; do
        k=$(((i+j)%6))
        if (( i>=6 )); then k=$(((i-j+6)%6)); fi
        side="${sides[k]}"
        for layout in default aligned; do
            {
                echo "round $i"
                filter='^Benchmark(CountWords|IsWordChar|Boundaries|Caller|Direct)$'
                if test "$layout" = aligned; then filter='^Benchmark(CountWords|Caller|Direct)$'; fi
                for suite in words caller direct; do
                    "$work/$side/$layout.$suite" -test.run='^$' -test.bench="$filter" -test.benchtime=32ms -test.benchmem
                done
            } >> "$out/$side.$layout"
        done
    done
    echo "completed round $i"
done
