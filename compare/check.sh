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
    git -C "$1" apply --whitespace=error "$in/native.patch"
    git -C "$1" apply --whitespace=error "$in/branch-compact.patch"
    git -C "$1" apply --whitespace=error "$in/range.patch"
    git -C "$1" apply --whitespace=error "$in/blocks.patch"
    git -C "$1" apply --whitespace=error "$in/window.patch"
    git -C "$1" apply --whitespace=error "$in/priority.patch"
    git -C "$1" apply --whitespace=error "$in/vex.patch"
    git -C "$1" apply --whitespace=error "$in/pair-class.patch"
    git -C "$1" apply --whitespace=error "$in/third.patch"
    git -C "$1" apply --whitespace=error "$in/queue.patch"
    git -C "$1" apply --whitespace=error "$in/shared.patch"
    if test "$2" = probe; then
        git -C "$1" apply --whitespace=error "$in/changes.patch"
        git -C "$1" apply --whitespace=error "$in/guard-and-plan.patch"
    fi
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
    sha256sum "$in"/{candidate,backtrack,prefix-only,increment,rune,narrow,prefix,runs,follow,delay,reuse,native,branch-compact,range,blocks,window,priority,vex,pair-class}.patch "$in"/{list_fuzz,range_fuzz,block_guard,gap_fuzz,pair_class_fuzz}_test.go
    sha256sum "$work/stock/src/regexp/backtrack.go"
    sha256sum "$in/"{third.patch,queue.patch,compact.patch,controls.sh,scan_test.go,outside_test.go}
    sha256sum "$in/"{shared.patch,capture.patch,timings.sh,gap_test.go,documents.sh}
    sha256sum "$in/"{changes.patch,counted.patch,parser.patch,pair_guard_linux_test.go,check.sh}
    sha256sum "$work/stock/src/regexp/syntax/"{parse.go,simplify.go,compile.go}
    sha256sum "$in/"{guard-and-plan.patch,guarded.patch,repetition.patch,syntax_test.go}
    sha256sum "$in/"{density.patch,escape.patch,batching.patch,focused.py,scan.go}
    test "$SUITE" = focused
    (cd "$work/stock/src" && ./make.bash)
    fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
    cd "$in"
    for side in stock fused clusters steady batching; do
        if test "$side" != stock; then
            cp -a "$work/stock" "$work/$side"
            if test "$side" = batching; then
                git -C "$work/$side" apply --whitespace=error "$in/batching.patch"
            else
                apply_combined "$work/$side" probe
                if test "$side" != fused; then
                    git -C "$work/$side" apply --whitespace=error "$in/density.patch"
                    if test "$side" = steady; then
                        git -C "$work/$side" apply --whitespace=error "$in/escape.patch"
                    fi
                fi
            fi
            git -C "$work/$side" diff --check
        fi
        (
            export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
            if test "$side" = clusters || test "$side" = steady; then
                cp pair_guard_linux_test.go oracle_test.go "$GOROOT/src/regexp/"
            fi
            if test "$side" != stock; then
                go test -count=1 regexp/...
                go vet regexp/...
                go test -count=1 -v -run '^Test(IgnoredCaptureRune|LiteralClusters|LiteralLead|LiteralGuard|LiteralRun)' regexp/...
                for folder in regexp regexp/syntax; do
                    for f in "$GOROOT/src/$folder/"*_test.go; do
                        test -f "$work/stock/src/$folder/${f##*/}" || rm "$f"
                    done
                done
            fi
            go test -c -o "$work/$side.std" regexp
            for suite in scan syntax gap; do
                go test -c -o "$work/$side.$suite" "${suite}_test.go"
            done
            go build -o "$work/$side.warm" scan.go
        )
    done
    export GOMAXPROCS=1
    python3 focused.py
}
bootstrap
