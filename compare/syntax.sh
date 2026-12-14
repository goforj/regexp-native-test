#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
out="$PWD/results"
src="$(go env GOROOT)"
work="${RUNNER_TEMP:?}/syntax"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
test "$(go env GOHOSTARCH)" = "$TARGET"
go version
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:'
echo "$GITHUB_SHA"
rev=$(cat inputs/revision.txt)
git init -q "$work/go"
git -C "$work/go" fetch -q --depth=1 https://github.com/golang/go.git "$rev"
git -C "$work/go" checkout -q FETCH_HEAD -- src/regexp src/go/build/deps_test.go
test "$(git -C "$work/go" rev-parse FETCH_HEAD)" = "$rev"
echo "$rev"
cd compare
sha256sum syntax.sh assertions_test.go used_test.go prog.go.patch regexp.go.patch fold.patch go-865164.patch adapted.patch
sha256sum "$work/go/src/regexp/syntax/"{prog.go,regexp.go,parse.go,compile.go,regexp_test.go}
sides=(stock boundary rendering both fold)
for side in "${sides[@]}" integrated; do
    dir="$work/$side"
    mkdir -p "$dir/src/go/build"
    cp "$work/go/src/go/build/deps_test.go" "$dir/src/go/build"
    cp -a "$work/go/src/regexp" "$dir/src"
    if test "$side" = integrated; then
        git -C "$dir" apply --whitespace=error "$PWD/go-865164.patch"
        git -C "$dir" apply --whitespace=error "$PWD/adapted.patch"
    fi
    if [[ "$side" =~ ^(boundary|both|integrated)$ ]]; then git -C "$dir" apply --whitespace=error "$PWD/prog.go.patch"; fi
    if [[ "$side" =~ ^(rendering|both|integrated)$ ]]; then git -C "$dir" apply --whitespace=error "$PWD/regexp.go.patch"; fi
    if test "$side" = fold; then git -C "$dir" apply --whitespace=error "$PWD/fold.patch"; fi
    cp assertions_test.go used_test.go "$dir/src/regexp/syntax"
    python3 - "$dir" "$src" <<'PY'
import sys,json
from pathlib import Path
d,go=map(Path,sys.argv[1:])
(d/'overlay.json').write_text(json.dumps({'Replace':{str(go/f.relative_to(d)):str(f) for f in (d/'src/regexp').rglob('*') if f.suffix in ('.go','.s') and 'testdata' not in f.parts}}))
PY
    export GOFLAGS="-overlay=$dir/overlay.json"
    go test -count=1 -run '^Test(AssertionPairs|RenderedRunes|FoldBudget|WordMembership)$' -v regexp/syntax
    go test -count=1 regexp/...
    go vet regexp/...
    go test -c -o "$dir/bin" regexp/syntax
done
export GOMAXPROCS=1
sides+=(integrated)
for i in {0..11}; do
    for j in {0..5}; do
        k=$(((i+j)%6))
        if ((i>=6)); then k=$(((i-j+6)%6)); fi
        side="${sides[k]}"
        echo "round $i" >> "$out/$side.bench"
        "$work/$side/bin" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=100ms >> "$out/$side.bench"
    done
    echo "completed $i"
done
