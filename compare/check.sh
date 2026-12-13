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
apply_combined() {
    git -C "$1" apply --whitespace=error "$in/candidate.patch"
    git -C "$1" apply --whitespace=error "$in/backtrack.patch"
    git -C "$1" apply --whitespace=error "$in/increment.patch"
    git -C "$1" apply --whitespace=error "$in/rune.patch"
    git -C "$1" apply --whitespace=error "$in/narrow.patch"
    git -C "$1" apply --whitespace=error "$in/prefix.patch"
    git -C "$1" apply --whitespace=error "$in/runs.patch"
    git -C "$1" apply --whitespace=error "$in/follow.patch"
    git -C "$1" apply --whitespace=error "$in/delay.patch"
    git -C "$1" apply --whitespace=error "$in/reuse.patch"
    case "$2" in
        trial) git -C "$1" apply --whitespace=error "$in/consumer.patch" ;;
        probe) git -C "$1" apply --whitespace=error "$in/branch.patch" ;;
    esac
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
    sha256sum "$in"/{candidate,backtrack,increment,rune,narrow,prefix,runs,follow,delay,reuse,consumer,branch}.patch
    sha256sum "$work/stock/src/regexp/backtrack.go"
    (cd "$work/stock/src" && ./make.bash)
    for side in single trial probe; do
        cp -a "$work/stock" "$work/$side"
        apply_combined "$work/$side" "$side"
    done
}
bootstrap
cd "$in"
test "$SUITE" = standard
mv "$work/probe" "$work/candidate"
for side in single trial candidate; do
    export GOROOT="$work/$side"
    echo "testing $side"
    "$GOROOT/bin/go" test -count=1 regexp/... go/build
    "$GOROOT/bin/go" vet regexp/...
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    # Generate the same inputs on every build, with both large and small texts.
    if test "$side" = single; then
        GOROOT="$work/stock" "$work/stock/bin/go" build -o "$work/stock.cross" cross.go
        "$work/stock.cross" patterns.txt extra.txt gaps.txt short.txt endings.txt finalrunes.txt vector.txt prefix.txt runs.txt shared.txt lists.txt ordered.txt folded.txt > "$out/stock.cross"
    fi
    "$work/$side.cross" patterns.txt extra.txt gaps.txt short.txt endings.txt finalrunes.txt vector.txt prefix.txt runs.txt shared.txt lists.txt ordered.txt folded.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    python3 original.py "$work/stock" "$GOROOT"
    cp backtrack_oracle_test.go skipcapture_test.go "$GOROOT/src/regexp/"
    "$GOROOT/bin/go" test -count=1 -v -run '^Test(BacktrackLimit|SkipCapture)$' regexp
    if test "$side" != single; then
        (
            cd "$GOROOT/src/regexp"
            "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzBacktrackPair$' -fuzztime=60s .
        )
    fi
    if test "$side" != single; then
        "$GOROOT/bin/go" test -race -count=1 regexp/...
        "$GOROOT/bin/go" test -count=1 -gcflags=all=-d=checkptr=2 -run '^Test(BacktrackLimit|SkipCapture)$' regexp
    fi
    for testfile in "$work/$side/src/regexp/"*_test.go; do
        test -f "$work/stock/src/regexp/${testfile##*/}" || rm "$testfile"
    done
done
for side in stock single trial candidate; do
    export GOROOT="$work/$side"
    "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
    "$GOROOT/bin/go" test -c -o "$work/$side.test" ending_test.go
    "$GOROOT/bin/go" test -c -o "$work/$side.groups" groups_test.go
done
export GOMAXPROCS=1
python3 prefix_standard.py "$work" "$out/standard"
for iteration in 1 2; do
    for order in "stock single candidate trial" "single trial stock candidate" "trial candidate single stock" "candidate stock trial single"; do
        for side in $order; do
            "$work/$side.groups" -test.run='^$' -test.bench=. -test.benchtime=50ms -test.benchmem >> "$out/$side.groups"
        done
    done
done
python3 standard_report.py "$out/standard" | tee "$out/standard/report.txt"
