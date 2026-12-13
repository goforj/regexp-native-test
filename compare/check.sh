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
    if test "$2" = probe || { test "$SUITE" = standard && test "$2" = trial; }; then
        git -C "$1" apply --whitespace=error "$in/third.patch"
    fi
    if test "$2" = probe; then
        git -C "$1" apply --whitespace=error "$in/queue.patch"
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
    sha256sum "$in/"{dispatch.sh,standalone.patch,split.patch} "$repo/separator/"{exhaustive_test.go,oracle_test.go}
    if test "$SUITE" = standalone; then
        git -C "$work/stock" apply --whitespace=error "$in/standalone.patch"
        (cd "$work/stock/src" && bash all.bash)
        exit 0
    fi
    if test "$SUITE" = distribution; then
        apply_combined "$work/stock" probe
        (cd "$work/stock/src" && bash all.bash)
        exit 0
    fi
    (cd "$work/stock/src" && ./make.bash)
    if test "$SUITE" = dispatch; then
        cd "$in"
        source ./dispatch.sh
        exit 0
    fi
    if test "$SUITE" = controls; then
        cd "$in"
        source ./controls.sh
        exit 0
    fi
    if test "$SUITE" = standard; then
        for side in single trial probe; do
            cp -a "$work/stock" "$work/$side"
            apply_combined "$work/$side" "$side"
        done
        mv "$work/probe" "$work/candidate"
        # Keep the stock benchmark inventory and avoid linking experimental tests.
        for side in single trial candidate; do
          for testfile in "$work/$side/src/regexp/"*_test.go; do
            test -f "$work/stock/src/regexp/${testfile##*/}" || rm "$testfile"
          done
        done
        cd "$in"
        for side in stock single trial candidate; do
            export GOROOT="$work/$side"
            "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
            "$GOROOT/bin/go" test -c -o "$work/$side.test" ending_test.go
        done
        export GOMAXPROCS=1
        python3 prefix_standard.py "$work" "$out/standard"
        for side in single trial candidate; do
            "$work/$side.regexp" -test.run='^$' -test.bench='^BenchmarkMatch$/^Hard1$/^32K$' -test.benchtime=2s -test.cpuprofile="$work/$side.prof" > "$out/$side.profile"
            "$GOROOT/bin/go" tool pprof -top "$work/$side.regexp" "$work/$side.prof" >> "$out/$side.profile"
            "$GOROOT/bin/go" tool nm -size "$work/$side.regexp" | grep ' T regexp\.' > "$out/$side.symbols"
        done
        for side in stock single trial candidate; do
            "$work/$side.test" -test.run='^$' -test.bench='^BenchmarkEndings$/^TinyHit$' -test.benchtime=3s -test.cpuprofile="$work/$side.tiny.prof" > "$out/$side.tiny"
            "$GOROOT/bin/go" tool pprof -top "$work/$side.test" "$work/$side.tiny.prof" >> "$out/$side.tiny"
            "$GOROOT/bin/go" tool objdump -s '^regexp\.\(\*Regexp\)\.find$' "$work/$side.test" > "$out/$side.find"
        done
        python3 standard_report.py "$out/standard" | tee "$out/standard/report.txt"
        exit 0
    fi
    test "$SUITE" = panel
    for side in trial probe; do
        cp -a "$work/stock" "$work/$side"
        apply_combined "$work/$side" "$side"
    done
    export SOURCE="$work/stock" TRIAL="$work/trial" doc="$work/doc"
    fetch "$doc" AndrewSav/regex-benchmark 5e1b963694a3624be123c10e95554b5377a72090
    rustc -vV
    cd "$in"
    source ./documents.sh
    mkdir "$out/gosrc"
    python3 source.py "$work" "$work/rebar" "$out/gosrc" gosrc
    mkdir -p "$out/lists/source" "$out/lists/gosrc"
    python3 prefix_cases.py "$work" "$out/lists"
    python3 prefix_source.py "$work" "$work" "$out/lists/source"
    GOSRC=1 python3 prefix_source.py "$work" "$work" "$out/lists/gosrc"
    (source ./allocations.sh)
}
bootstrap
