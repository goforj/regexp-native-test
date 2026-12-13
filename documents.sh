#!/usr/bin/env bash
# Keep document timings independent of test-only changes in the regexp package.
set -euo pipefail
root=$PWD
work="${RUNNER_TEMP:?}/study"
out="$root/results"
cp -a "$work/stock" "$work/isolated"
git -C "$work/isolated" apply -R "$root/inputs/benchmark.patch"
git -C "$work/isolated" apply "$root/inputs/literal-only.patch"
for name in stock isolated standalone; do
    export GOROOT="$work/$name" PATH="$work/$name/bin:$PATH"
    cd "$GOROOT/src/regexp"
    go test -count=1 regexp/... >"$out/$name-tests.log"
    go run "$root/inputs/main.go" >"$out/$name.digest"
    cmp "$root/inputs/stock.digest" "$out/$name.digest"
    cp "$work/stock/src/regexp/exec_test.go" exec_test.go.tmp
    mv exec_test.go.tmp exec_test.go
    for seed in 0 11 29 47 71 97 113 137; do
        exe="$work/$name.$seed"
        flags=()
        if [[ $seed != 0 ]]; then flags+=("-ldflags=-randlayout=$seed"); fi
        go test -c "${flags[@]}" -o "$exe" "$root/inputs/bench_test.go"
        go tool nm -size "$exe" | grep -F ' T regexp.(*machine).' >"$out/$name-$seed.sym"
    done
    go tool objdump -s '^regexp\.\(\*machine\)\.(match|step|add)$' "$work/$name.0" >"$out/$name.asm"
    go test -c -o "$work/$name.short" regexp
    "$work/$name.0" -test.run='^TestSearches$' -test.cpu=1 -test.v >"$out/$name-body.log"
    grep '^result ' "$out/$name-body.log" >"$out/$name-body.digest"
    cmp "$out/stock-body.digest" "$out/$name-body.digest"
done
cd "$root"
python3 documents.py "$work" "$out"
