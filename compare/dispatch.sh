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
    sha256sum "$in"/{standalone,late}.patch
    (cd "$work/stock/src" && ./make.bash)
}
bootstrap
cd "$in"
for side in stock early candidate; do
    export GOROOT="$work/$side"
    if test "$side" != stock; then
        cp -a "$work/stock" "$GOROOT"
        patch=standalone.patch
        if test "$side" = candidate; then patch=late.patch; fi
        git -C "$GOROOT" apply --whitespace=error "$in/$patch"
        "$GOROOT/bin/go" test -v -count=1 -run '^TestFinalRune$' regexp
        if test "$side" = candidate; then
            "$GOROOT/bin/go" test -count=1 regexp/... go/build
            "$GOROOT/bin/go" vet regexp/...
            "$GOROOT/bin/go" test -race -count=1 regexp/...
            GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
        fi
        rm "$GOROOT/src/regexp/finalrune_test.go"
    fi
    "$GOROOT/bin/go" build -gcflags='regexp=-m=2' -o "$work/$side.bool" boolean.go 2>"$work/compiler"
    grep -E '(can|cannot) inline [^ ]*\.(doMatch|Match|MatchString|find|matchFinalRune)( |:)' "$work/compiler" > "$out/$side.inline" || true
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt short.txt endings.txt finalrunes.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
    "$GOROOT/bin/go" test -c -o "$work/$side.test" ending_test.go
done
export GOMAXPROCS=1
python3 dispatch_inputs.py "$work" "$out"
python3 dispatch.py "$work" "$out/standard"
python3 standard_report.py "$out/standard" | tee "$out/standard/report.txt"
