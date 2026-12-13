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
    if test "$2" = probe; then
        git -C "$1" apply --whitespace=error "$in/range.patch"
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
    sha256sum "$in"/{candidate,backtrack,prefix-only,increment,rune,narrow,prefix,runs,follow,delay,reuse,native,branch-compact}.patch
    sha256sum "$work/stock/src/regexp/backtrack.go"
    sha256sum "$in"/range{.patch,.txt,_source.py,_cost_test.go,_fuzz_test.go}
    (cd "$work/stock/src" && ./make.bash)
    for side in trial probe; do
        cp -a "$work/stock" "$work/$side"
        apply_combined "$work/$side" "$side"
    done
}
bootstrap
cd "$in"
for side in stock trial probe; do
    export GOROOT="$work/$side"
    "$GOROOT/bin/go" build -o "$work/$side.warm" scan.go
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt prefix.txt runs.txt range.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" test -c -o "$work/$side.cost" range_cost_test.go ending_test.go
done
(
    export GOROOT="$work/probe"
    cp range_fuzz_test.go "$GOROOT/src/regexp/"
    cd "$GOROOT/src/regexp"
    "$GOROOT/bin/go" test -v -count=1 -run '^Test(PrefixRange|FactoredPrefix|PrefixProbe.*|PrefixRuns)$' .
    "$GOROOT/bin/go" test -count=1 regexp/... go/build
    "$GOROOT/bin/go" vet regexp/...
    "$GOROOT/bin/go" test -race -count=1 regexp/...
    GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
    "$GOROOT/bin/go" test -count=1 -gcflags=all=-d=checkptr=2 -run '^(TestPrefixRange|FuzzPrefixRange)$' .
    "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzPrefixRange$' -fuzztime=45s .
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
export GOMAXPROCS=1 SCAN_INPUT="$work"
mkdir "$out/source" "$out/gosrc"
python3 range_source.py "$work" "$work" "$out/source"
python3 range_source.py "$work" "$work" "$out/gosrc" gosrc
for order in "stock trial probe" "probe trial stock" "trial probe stock" "stock probe trial" "probe stock trial" "trial stock probe"; do
    for side in $order; do
        "$work/$side.cost" -test.run='^$' -test.bench='ProbeCost|Endings' -test.benchtime=80ms -test.benchmem >>"$out/$side.cost"
    done
done
