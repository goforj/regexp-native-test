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
    case "$2" in
        trim) git -C "$1" apply --whitespace=error "$in/word.patch" ;;
        trial|proposed|probe|candidate)
            for part in trim reserve pivot interior limit; do
                git -C "$1" apply --whitespace=error "$in/$part.patch"
            done
            if test "$2" = probe || test "$2" = candidate; then
                git -C "$1" apply --whitespace=error "$in/combined.patch"
            fi
            ;;
        *) exit 1 ;;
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
    sha256sum "$work/stock/src/regexp/syntax/"{parse.go,compile.go,simplify.go,prog_test.go,prog.go,regexp.go,regexp_test.go}
    sha256sum "$in"/{trim.patch,reserve.patch,pivot.patch,interior.patch,limit.patch,combined.patch,word.patch}
    sha256sum "$in"/*.{sh,py,go,rs} "$in/Cargo.lock" "$in"/*.txt
    if test "$SUITE" = distribution || test "$SUITE" = isolated; then
        if test "$SUITE" = isolated; then
            apply_combined "$work/stock" trim
            patch=word
        else
            apply_combined "$work/stock" probe
            patch=combined
        fi
        git -C "$work/stock" diff --check
        git -C "$work/stock" apply --reverse --check "$in/$patch.patch"
        (cd "$work/stock/src" && bash all.bash)
        exit 0
    fi
    (cd "$work/stock/src" && ./make.bash)
    if test "$SUITE" = timings; then
        cd "$in"
        source ./timings.sh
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
}
bootstrap
