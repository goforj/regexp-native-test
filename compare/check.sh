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
}
bootstrap
for side in standalone integrated both; do
    cp -a "$work/stock" "$work/$side"
    if test "$side" != standalone; then
        git -C "$work/$side" apply --whitespace=error "$in/integrated.patch"
    fi
    if test "$side" != integrated; then
        git -C "$work/$side" apply --whitespace=error "$in/padding.patch"
    fi
done
for side in stock integrated; do
    cp "$work/standalone/src/regexp/padding_test.go" "$work/$side/src/regexp/"
done
cd "$in"
for side in stock standalone integrated both; do
    echo "Testing $side"
    export GOROOT="$work/$side"
    test -z "$("$GOROOT/bin/gofmt" -l "$GOROOT/src/regexp/"{regexp,padding_test}.go)"
    "$GOROOT/bin/go" test -count=1 -run '^TestIteratorPadding$' -v regexp
    "$GOROOT/bin/go" test -c -o "$work/$side.test" regexp
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" padding.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    if test "$side" = standalone || test "$side" = both; then
        "$GOROOT/bin/go" test -count=1 regexp/...
        "$GOROOT/bin/go" vet regexp/...
        "$GOROOT/bin/go" test -race -count=1 regexp/...
    fi
done
export GOMAXPROCS=1
for i in 1 2; do
    for sequence in "stock standalone both integrated" "standalone integrated stock both" "integrated both standalone stock" "both stock integrated standalone"; do
        for side in $sequence; do
            "$work/$side.test" -test.run='^$' -test.bench='^BenchmarkIteratorPadding$' -test.benchmem -test.benchtime=80ms >> "$out/$side.bench"
        done
    done
done
