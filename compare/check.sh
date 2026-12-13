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
for tree in "$SOURCE" "$TRIAL"; do
    GOROOT="$tree" "$tree/bin/go" test -count=1 regexp/...
done
(
    export GOROOT="$TRIAL" PATH="$TRIAL/bin:$PATH"
    for f in oracle exhaustive next; do
        cp "${f}_test.go" "$TRIAL/src/regexp/extra_${f}_test.go"
    done
    go vet regexp/...
    go test -v -count=1 -run '^Test(InitialClass|ClassRun|ClassOracle|SeparatorExhaustive|MatchWindow|WindowMatch|RunSearch|SearchOracle)$' regexp
    go test -race -count=1 -run '^Test(InitialClass|ClassRun|RunSearch|WindowMatch|SharedSeparator)$' regexp
    if [ "$TARGET:$SYSTEM" = amd64:linux ]; then
        GOARCH=386 CGO_ENABLED=0 go test -count=1 regexp/...
    fi
    for f in oracle exhaustive next; do
        mv "$TRIAL/src/regexp/extra_${f}_test.go" "$work/"
    done
)
bash build.sh
python3 measure.py
