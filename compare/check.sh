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
    sha256sum "$in"/{candidate,backtrack}.patch
    sha256sum "$work/stock/src/regexp/backtrack.go"
    (cd "$work/stock/src" && ./make.bash)
    export GOROOT="$work/stock"
    cd "$in"
    python3 original.py "$GOROOT"
    cp backtrack_oracle_test.go "$GOROOT/src/regexp/"
    git -C "$GOROOT" apply --whitespace=error "$in/backtrack.patch"
    "$GOROOT/bin/go" test -v -count=1 -run '^TestBacktrack(Execution|Limit)$' regexp
    "$GOROOT/bin/go" test -count=1 -gcflags=all=-d=checkptr=2 -run '^(TestBacktrack(Execution|Limit)|FuzzBacktrackPair)$' regexp
    (
        cd "$GOROOT/src/regexp"
        test "$("$GOROOT/bin/go" env GOMOD)" = "$GOROOT/src/go.mod"
        "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzBacktrackPair$' -fuzztime=75s .
    )
    "$GOROOT/bin/go" build -gcflags=regexp=-m=2 -o "$work/boolean" boolean.go 2>"$work/compile.txt"
    grep 'backtrack.go:' "$work/compile.txt" > "$out/compile.txt"
    grep -e 'backtrackInput.*escape' -e 'can inline.*backtrack' "$out/compile.txt" || true
}
bootstrap
