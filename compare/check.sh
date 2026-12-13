#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
repo=$PWD
in=$repo/compare
export out=$repo/results
export work=${RUNNER_TEMP:?}/study
mkdir -p "$work" "$out"
exec > >(tee "$out/check.log") 2>&1
fetch() {
    git init -q "$1"
    git -C "$1" fetch -q --depth=1 "https://github.com/$2.git" "$3"
    git -C "$1" checkout -q --detach FETCH_HEAD
    test "$(git -C "$1" rev-parse HEAD)" = "$3"
}
bootstrap() {
    uname -sm
    if test "$SYSTEM" = darwin; then
        test "$(uname -s)" = Darwin
        sysctl machdep.cpu.brand_string
        test "$(sysctl -n machdep.cpu.vendor)" = GenuineIntel
    else
        test "$(uname -s)" = Linux
        lscpu | grep -E 'Architecture:|^CPU\(s\):|Model name:|Vendor ID:|Hypervisor vendor:'
    fi
    echo "runner=$RUNNER_ARCH target=$TARGET commit=$GITHUB_SHA"
    case "$TARGET:$RUNNER_ARCH:$(uname -m)" in
        amd64:X64:x86_64|arm64:ARM64:aarch64) ;;
        *) exit 1 ;;
    esac
    go version
    test "$(go env GOHOSTARCH)" = "$TARGET"
    export GOROOT_BOOTSTRAP="$(go env GOROOT)"
    fetch "$work/stock" golang/go "$(cat "$repo/inputs/revision.txt")"
    git -C "$work/stock" rev-parse HEAD
    if test "$SUITE" = distribution; then
        git -C "$work/stock" apply --whitespace=error "$in/search.patch"
        (cd "$work/stock/src" && bash all.bash)
        exit 0
    fi
    (cd "$work/stock/src" && ./make.bash)
    cp -a "$work/stock" "$work/trial"
    export SOURCE="$work/stock" TRIAL="$work/trial" doc="$work/doc"
    git -C "$TRIAL" apply --check "$in/search.patch"
    git -C "$TRIAL" apply "$in/search.patch"
    git -C "$TRIAL" diff --check
    fetch "$doc" AndrewSav/regex-benchmark 5e1b963694a3624be123c10e95554b5377a72090
    rustc -vV
}
bootstrap
cd "$in"
for tree in "$SOURCE" "$TRIAL"; do
    GOROOT="$tree" "$tree/bin/go" test -count=1 regexp/...
done
GOROOT="$TRIAL" "$TRIAL/bin/go" test -race -count=1 regexp/...
GOROOT="$TRIAL" GOEXPERIMENT=nosimdstable "$TRIAL/bin/go" test -count=1 regexp/...
cp branches_test.go "$TRIAL/src/regexp/supplemental_branches_test.go"
GOROOT="$TRIAL" "$TRIAL/bin/go" test -count=1 -run '^TestBranchEquivalence$' -v regexp
bash build.sh
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
for side in stock trial; do
    GOROOT="$work/$side" "$work/$side/bin/go" test -c -o "$work/$side.cost" construction_test.go
done
export GOMAXPROCS=1 CORPUS="$doc/input-text.txt"
python3 measure.py
for i in {1..6}; do
    if (( i%2 )); then order="stock trial"; else order="trial stock"; fi
    for side in $order; do
        "$work/$side.cost" -test.run='^$' -test.bench=. -test.benchtime=60ms -test.benchmem >>"$out/$side.cost"
    done
done
python3 recheck.py "$work" "$work/rebar" "$out"
python3 followup.py "$work" "$work/rebar" "$out"
