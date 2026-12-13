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
    if test "$2" != single; then
        git -C "$1" apply --whitespace=error "$in/blocks.patch"
        cp "$in/block_guard_test.go" "$1/src/regexp/"
    fi
    git -C "$1" apply --whitespace=error "$in/window.patch"
    git -C "$1" apply --whitespace=error "$in/priority.patch"
    if test "$2" = probe; then
        git -C "$1" apply --whitespace=error "$in/vex.patch"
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
    shasum -a 256 "$in"/{candidate,backtrack,increment,rune,narrow,prefix,runs,follow,delay,reuse,native,branch-compact,range,blocks,window,priority,vex}.patch "$in/block_guard_test.go"
    shasum -a 256 "$work/stock/src/regexp/backtrack.go"
    (cd "$work/stock/src" && ./make.bash)
    for side in single trial probe; do
        cp -a "$work/stock" "$work/$side"
        apply_combined "$work/$side" "$side"
    done
}
bootstrap
cd "$in"
for side in stock single trial probe; do
    export GOROOT="$work/$side"
    echo "testing $side"
    if test "$side" = trial || test "$side" = probe; then
        "$GOROOT/bin/go" test -count=1 -v -run '^Test(PrefixRange|PrefixProbe.*|PrefixRuns|LiteralList|OrderedList|ListLimits|ListDispatch|FoldedList|StartFilter|VectorStarts|VectorLaneOrder|StartBlocks|StartGuard|EmptyBlocks|StartNibbleCollisions)$' regexp
        "$GOROOT/bin/go" tool asm -S -I "$GOROOT/pkg/include" -o /dev/null "$GOROOT/src/regexp/starts_block_amd64.s" > "$out/$side.asm"
    fi
    if test "$side" = probe; then
        "$GOROOT/bin/go" test -count=1 regexp/...
        "$GOROOT/bin/go" vet regexp/...
    fi
    "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
    "$GOROOT/bin/go" build -o "$work/$side.warm" scan.go
done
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
for round in 1 2 3; do
    for order in "single trial probe" "trial probe single" "probe single trial" "probe trial single" "trial single probe" "single probe trial"; do
        for side in $order; do
            "$work/$side.regexp" -test.run='^$' -test.bench='^BenchmarkMatch$/^Hard1$/^(1K|32K|1M)$' -test.benchtime=80ms -test.benchmem >> "$out/$side.hard"
        done
    done
done
mkdir "$out/source"
python3 prefix_source.py "$work" "$work" "$out/source"
mkdir "$out/gosrc"
GOSRC=1 python3 prefix_source.py "$work" "$work" "$out/gosrc"
python3 prefix_cases.py "$work" "$out"
