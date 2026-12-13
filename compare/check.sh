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
    case "$2" in
        trial) ;;
        probe) git -C "$1" apply --whitespace=error "$in/lanes.patch" ;;
        shuffle) git -C "$1" apply --whitespace=error "$in/copy.patch" ;;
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
    sha256sum "$in"/{candidate,backtrack,increment,rune,lanes,copy}.patch
    sha256sum "$work/stock/src/regexp/backtrack.go"
    (cd "$work/stock/src" && ./make.bash)
    if test "$SUITE" = panel; then
        for side in trial probe; do
            cp -a "$work/stock" "$work/$side"
            apply_combined "$work/$side" "$side"
        done
        export SOURCE="$work/stock" TRIAL="$work/trial" doc="$work/doc"
        fetch "$doc" AndrewSav/regex-benchmark 5e1b963694a3624be123c10e95554b5377a72090
        rustc -vV
        cd "$in"
        source ./documents.sh
        exit 0
    fi
    if test "$SUITE" = standard; then
        cp -a "$work/stock" "$work/candidate"
        apply_combined "$work/candidate" probe
        # Keep the stock benchmark inventory and avoid linking experimental tests.
        for testfile in "$work/candidate/src/regexp/"*_test.go; do
            test -f "$work/stock/src/regexp/${testfile##*/}" || rm "$testfile"
        done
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
    for side in trial probe shuffle; do
        cp -a "$work/stock" "$work/$side"
        apply_combined "$work/$side" "$side"
    done
}
bootstrap
cd "$in"
for side in stock trial probe shuffle; do
    export GOROOT="$work/$side"
    echo "testing $side"
    if test "$side" = probe || test "$side" = shuffle; then
        "$GOROOT/bin/go" test -count=1 -v -run '^Test(VectorStarts|StartFilter|StartNibbleCollisions|LeadingRuns)$' regexp
        "$GOROOT/bin/go" test -count=1 regexp/... go/build
        "$GOROOT/bin/go" vet regexp/...
        "$GOROOT/bin/go" test -race -count=1 regexp/...
        if test "$TARGET" = amd64; then
            GODEBUG=cpu.avx2=off "$GOROOT/bin/go" test -count=1 -run '^Test(VectorStarts|StartFilter|StartNibbleCollisions)$' regexp
        fi
        GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
        "$GOROOT/bin/go" test -count=1 -gcflags=all=-d=checkptr=2 -run '^Test(VectorStarts|StartFilter|StartNibbleCollisions)$' regexp
    fi
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt short.txt endings.txt finalrunes.txt vector.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" build -gcflags=regexp=-m=2 -o "$work/$side.bool" vector.go 2>"$work/$side.log" || { tail -60 "$work/$side.log"; exit 1; }
    grep -E 'starts_simd_(amd64|arm64).go:' "$work/$side.log" > "$out/$side.compiler" || true
    if test "$side" != stock; then
        "$GOROOT/bin/go" tool objdump -s 'regexp.vectorStart' "$work/$side.bool" > "$out/$side.asm"
    fi
done
mkdir -p "$work/rust/src"
cp Cargo.lock "$work/rust/"
cp boolean.rs "$work/rust/src/main.rs"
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
cp "$work/rust/target/release/benchmark" "$work/rust.bool"
export GOMAXPROCS=1
python3 vector.py "$work" "$out"
