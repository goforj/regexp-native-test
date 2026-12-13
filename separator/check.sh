#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
repo=$PWD
in=$repo/separator
out=$repo/results
work=${RUNNER_TEMP:?}/study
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
    git -C "$work/trial" apply --check "$in/interior.patch"
    git -C "$work/trial" apply "$in/interior.patch"
    git -C "$work/trial" diff --check
    fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
    export SOURCE="$work/stock"
    export RUSTSRC="$work/rebar/benchmarks/haystacks/rust-src-tools-3b0d4813.txt" COVERED="$work/covered.txt"
    (cd "$SOURCE/src/net/http" && GOROOT="$SOURCE" "$SOURCE/bin/go" tool cover -mode=set server.go) > "$work/full.txt"
    tail -n +2 "$work/full.txt" > "$COVERED"
}
bootstrap
cd "$in"
for side in stock trial; do
    (
        export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
        go test -count=1 regexp/...
        go test -c -o "$work/$side.outside" outside_test.go
        "$work/$side.outside" -test.run=TestCheck > "$out/$side.digest"
        cmp "$out/stock.digest" "$out/$side.digest"
    )
done
export GOMAXPROCS=1
for i in {1..10}; do
    if (( i%2 )); then order="stock trial"; else order="trial stock"; fi
    for side in $order; do
        "$work/$side.outside" -test.run='^$' -test.bench=. -test.benchtime=180ms >>"$out/$side.bench"
    done
    echo "completed block $i"
done
