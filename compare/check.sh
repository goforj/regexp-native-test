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
    git -C "$TRIAL" apply --check "$in/search.patch"
    git -C "$TRIAL" apply "$in/search.patch"
    git -C "$TRIAL" diff --check
    fetch "$doc" AndrewSav/regex-benchmark 5e1b963694a3624be123c10e95554b5377a72090
    rustc -vV
}
bootstrap
cd "$in"
cp -a "$TRIAL" "$work/probe"
git -C "$work/probe" apply --whitespace=error "$in/class.patch"
(
    export GOROOT="$work/probe"
    "$GOROOT/bin/go" test -count=1 regexp/...
    "$GOROOT/bin/go" test -count=1 -run '^Test(InfixClass|ClassRunChoices)$' -v regexp
    GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
    "$GOROOT/bin/go" build -o "$work/probe.warm" scan.go
)
bash build.sh
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
export GOMAXPROCS=1
python3 class.py "$work" "$work/rebar" "$out"
