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
    (cd "$work/stock/src" && ./make.bash)
    cp -a "$work/stock" "$work/trial"
    export SOURCE="$work/stock" TRIAL="$work/trial" doc="$work/doc"
    git -C "$TRIAL" apply --check "$in/candidate.patch"
    git -C "$TRIAL" apply "$in/candidate.patch"
    git -C "$TRIAL" diff --check
    cp -a "$work/stock" "$work/probe"
    git -C "$work/probe" apply --whitespace=error "$in/candidate.patch"
    git -C "$work/probe" apply --whitespace=error "$in/line.patch"
    git -C "$work/trial" apply --whitespace=error "$in/line.patch"
    cp -a "$work/trial" "$work/copy"
    git -C "$work/copy" apply --whitespace=error "$in/copy.patch"
    git -C "$work/probe" apply --whitespace=error "$in/direct.patch"
    fetch "$doc" AndrewSav/regex-benchmark 5e1b963694a3624be123c10e95554b5377a72090
    rustc -vV
}
bootstrap
cd "$in"
(
    export GOROOT="$work/probe"
    "$GOROOT/bin/go" test -count=1 -v -run '^Test(Literal.*|WholeWord|SearchPlans|LineSearch)$' regexp
    "$GOROOT/bin/go" test -count=1 regexp/... go/build
    "$GOROOT/bin/go" vet regexp/...
    "$GOROOT/bin/go" test -race -count=1 regexp/...
    "$GOROOT/bin/go" test -count=1 -gcflags=regexp=-d=checkptr=2 -run '^TestLiteral' regexp
    GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
)
bash build.sh
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
for side in stock trial copy probe; do
    export GOROOT="$work/$side"
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$GOROOT/bin/go" test -c -o "$work/$side.literal" probe_test.go
    "$work/$side.cross" words.txt lines.txt pairs.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
done
export GOMAXPROCS=1
"$GOROOT/bin/go" tool objdump -s 'regexp.vectorLiteral' "$work/probe.literal" > "$out/loop.txt"
"$GOROOT/bin/go" tool objdump -s 'regexp.vectorLiteral' "$work/copy.literal" > "$out/copy-loop.txt"
export BOOK="$work/rebar/benchmarks/haystacks/sherlock.txt"
for suite in literals source runtime; do
    mkdir "$out/$suite"
    python3 "$suite.py" "$work" "$work/rebar" "$out/$suite"
done

for sequence in "stock trial probe copy" "trial copy stock probe" "copy probe trial stock" "probe stock copy trial"; do
    echo "order $sequence"
    for side in $sequence; do
        "$work/$side.literal" -test.run='^$' -test.bench=. -test.benchtime=60ms -test.benchmem >>"$out/$side.literal"
    done
done
