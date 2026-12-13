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
    git -C "$1" apply --whitespace=error "$in/list.patch"
    if test "$SUITE" = standard || test "$2" != single; then
        git -C "$1" apply --whitespace=error "$in/ordered.patch"
    fi
    if test "$2" = probe || { test "$SUITE" = standard && test "$2" = trial; }; then
        git -C "$1" apply --whitespace=error "$in/hybrid.patch"
    fi
    if test "$2" = probe; then
        git -C "$1" apply --whitespace=error "$in/capture.patch"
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
    sha256sum "$in"/{candidate,backtrack,increment,rune,narrow,prefix,runs,list,ordered,hybrid,capture}.patch
    sha256sum "$work/stock/src/regexp/backtrack.go"
    (cd "$work/stock/src" && ./make.bash)
    for side in single trial probe; do
        cp -a "$work/stock" "$work/$side"
        apply_combined "$work/$side" "$side"
    done
    if test "$SUITE" = standard; then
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
        python3 standard_report.py "$out/standard" | tee "$out/standard/report.txt"
        exit 0
    fi

}
bootstrap
cd "$in"
for side in stock single trial probe; do
    export GOROOT="$work/$side"
    echo "testing $side"
    if test "$side" = trial || test "$side" = probe; then
        "$GOROOT/bin/go" test -count=1 -v -run '^Test(PrefixProbe.*|PrefixRuns|LiteralList|OrderedList|ListLimits|ListDispatch|FoldedList|SkipCapture|StartFilter|VectorStarts)$' regexp
        "$GOROOT/bin/go" test -count=1 regexp/... go/build
        "$GOROOT/bin/go" vet regexp/...
        "$GOROOT/bin/go" test -race -count=1 regexp/...
        "$GOROOT/bin/go" test -count=1 -gcflags=all=-d=checkptr=2 -run '^Test(PrefixProbe.*|PrefixRuns|LiteralList|OrderedList|ListLimits|ListDispatch|FoldedList|SkipCapture|StartFilter|VectorStarts)$' regexp
    fi
    if test "$side" = probe; then
        GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
        if test "$TARGET" = amd64; then
            GODEBUG=cpu.avx2=off "$GOROOT/bin/go" test -count=1 -run '^Test(Prefix|LiteralList|OrderedList|ListLimits|ListDispatch|FoldedList|SkipCapture)' regexp
        fi
    fi
    "$GOROOT/bin/go" test -c -o "$work/$side.cost" prefix_cost_test.go
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt short.txt endings.txt finalrunes.txt vector.txt prefix.txt runs.txt shared.txt lists.txt ordered.txt folded.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" build -o "$work/$side.warm" scan.go
done
(
    export GOROOT="$work/probe"
    python3 original.py "$work/stock" "$GOROOT"
    cp backtrack_oracle_test.go list_fuzz_test.go "$GOROOT/src/regexp/"
    cd "$GOROOT/src/regexp"
    "$GOROOT/bin/go" test -count=1 -v -run '^TestBacktrackLimit$' .
    "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzBacktrackPair$' -fuzztime=50s .
    "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzFoldedList$' -fuzztime=50s .
    "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzOrderedList$' -fuzztime=50s .
    "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzLiteralList$' -fuzztime=50s .
)
mkdir -p "$work/rust/src"
cp Cargo.lock "$work/rust/"
cp scan.rs "$work/rust/src/main.rs"
cat > "$work/rust/Cargo.toml" <<'EOF'
[package]
name = "benchmark"
version = "1.0.0"
edition = "2021"
[dependencies]
regex = "=1.13.2"
EOF
rustc -vV
cargo build --release --locked --manifest-path "$work/rust/Cargo.toml"
cp "$work/rust/target/release/benchmark" "$work/rust.warm"
export GOMAXPROCS=1
mkdir "$out/source"
python3 prefix_source.py "$work" "$work" "$out/source"
mkdir "$out/gosrc"
GOSRC=1 python3 prefix_source.py "$work" "$work" "$out/gosrc"
python3 prefix_cases.py "$work" "$out"

for order in "stock single probe trial" "single trial stock probe" "trial probe single stock" "probe stock trial single"; do
    for side in $order; do
        "$work/$side.cost" -test.run='^$' -test.bench=. -test.benchtime=60ms -test.benchmem >> "$out/$side.cost"
    done
done
