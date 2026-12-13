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
    if test "$SUITE" = combined || test "$SUITE" = standalone; then
        patch=candidate.patch
        if test "$SUITE" = standalone; then patch=onepass.patch; fi
        sha256sum "$in/$patch"
        git -C "$work/stock" apply --whitespace=error "$in/$patch"
        (cd "$work/stock/src" && bash all.bash)
        exit 0
    fi
    (cd "$work/stock/src" && ./make.bash)
    if test "$SUITE" = standard; then
        cp -a "$work/stock" "$work/candidate"
        sha256sum "$in/onepass.patch"
        git -C "$work/candidate" apply --whitespace=error "$in/onepass.patch"
        cd "$in"
        for side in stock candidate; do
            export GOROOT="$work/$side"
            "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
            "$GOROOT/bin/go" test -c -o "$work/$side.test" ending_test.go
        done
        export GOMAXPROCS=1
        python3 standard.py "$work" "$out/standard"
        python3 standard_report.py "$out/standard" | tee "$out/standard/report.txt"
        exit 0
    fi
    cp -a "$work/stock" "$work/trial"
    export SOURCE="$work/stock" TRIAL="$work/trial" doc="$work/doc"
    git -C "$TRIAL" apply --check "$in/integrated.patch"
    git -C "$TRIAL" apply "$in/integrated.patch"
    git -C "$TRIAL" diff --check
    cp -a "$work/stock" "$work/probe"
    git -C "$work/probe" apply --whitespace=error "$in/candidate.patch"
    fetch "$doc" AndrewSav/regex-benchmark 5e1b963694a3624be123c10e95554b5377a72090
    rustc -vV
}
bootstrap
cd "$in"
(
    export GOROOT="$work/probe"
    "$GOROOT/bin/go" test -count=1 regexp/... go/build
    "$GOROOT/bin/go" vet regexp/...
    "$GOROOT/bin/go" test -race -count=1 regexp/...
    GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
    cp branches_test.go "$GOROOT/src/regexp/supplemental_branches_test.go"
    "$GOROOT/bin/go" test -count=1 -run '^Test(OnePassExecution|OnePassReadAhead|LiteralWidth|GapSearch|GapFallback|GapMarkers|GapPriority|GapCredit|WordSet|WholeWord|LineSearch|LeadingRuns|LeadingRunLimit|LiteralProbeShift|IteratorPadding|GroupSearch|GroupStarts|GroupFallback|BranchEquivalence|StartNibbleCollisions|ClassRunChoices|InfixClass|LiteralBlockEdges|LiteralTransition)$' -v regexp
)
bash build.sh
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
for side in stock trial probe; do
    export GOROOT="$work/$side"
    "$GOROOT/bin/go" test -c -o "$work/$side.cost" gap_test.go
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" build -o "$work/$side.once" once.go
    "$work/$side.once" > "$out/$side.once"
    cmp "$out/stock.once" "$out/$side.once"
done
export GOMAXPROCS=1 CORPUS="$doc/input-text.txt" BOOK="$work/rebar/benchmarks/haystacks/sherlock.txt"
python3 measure.py
for sequence in "stock trial probe" "probe trial stock" "trial probe stock" "stock probe trial" "probe stock trial" "trial stock probe"; do
    for side in $sequence; do
        "$work/$side.cost" -test.run='^$' -test.bench=. -test.benchtime=60ms -test.benchmem >>"$out/$side.cost"
    done
done
for suite in corpus rsc extra leipzig followup source edges gaps; do
    mkdir "$out/$suite"
    python3 "$suite.py" "$work" "$work/rebar" "$out/$suite"
done
