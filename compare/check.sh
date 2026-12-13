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
    sha256sum "$in"/{candidate,backtrack,standalone,increment}.patch
    sha256sum "$work/stock/src/regexp/backtrack.go"
    (cd "$work/stock/src" && ./make.bash)
    if test "$SUITE" = standard; then
        cp -a "$work/stock" "$work/candidate"
        git -C "$work/candidate" apply --whitespace=error "$in/candidate.patch"
        git -C "$work/candidate" apply --whitespace=error "$in/backtrack.patch"
        git -C "$work/candidate" apply --whitespace=error "$in/increment.patch"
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
    for side in single trial probe; do
        cp -a "$work/stock" "$work/$side"
        if test "$side" != single; then
            git -C "$work/$side" apply --whitespace=error "$in/candidate.patch"
            git -C "$work/$side" apply --whitespace=error "$in/backtrack.patch"
        fi
        if test "$side" = single; then
            git -C "$work/$side" apply --whitespace=error "$in/standalone.patch"
        elif test "$side" = probe; then
            git -C "$work/$side" apply --whitespace=error "$in/increment.patch"
        fi
    done
    for side in stock single; do
        cp "$work/trial/src/regexp/backtrack_exec_test.go" "$work/$side/src/regexp/"
    done
}
bootstrap
cd "$in"
for side in stock single trial probe; do
    export GOROOT="$work/$side"
    echo "testing $side"
    "$GOROOT/bin/go" test -count=1 -v -run '^Test(BacktrackExecution|FinalMask|FinalMatches)$' regexp
    "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
    "$GOROOT/bin/go" test -c -o "$work/$side.test" ending_test.go
    "$GOROOT/bin/go" test -c -o "$work/$side.cost" endcost_test.go
    "$GOROOT/bin/go" build -o "$work/$side.bool" boolean.go
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$GOROOT/bin/go" build -o "$work/$side.once" once.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt short.txt endings.txt > "$out/$side.cross"
    "$work/$side.once" > "$out/$side.once"
    cmp "$out/stock.cross" "$out/$side.cross"
    cmp "$out/stock.once" "$out/$side.once"
    wc -c "$work/$side.bool" "$work/$side.regexp"
    "$GOROOT/bin/go" tool nm -size "$work/$side.bool" | grep -E 'regexp\..*(backtrack|Backtrack)' || true
    if test "$side" = single || test "$side" = probe; then
        "$GOROOT/bin/go" test -count=1 regexp/... go/build
        "$GOROOT/bin/go" vet regexp/...
        "$GOROOT/bin/go" test -race -count=1 regexp/...
        GOEXPERIMENT=nosimdstable "$GOROOT/bin/go" test -count=1 regexp/...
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
python3 inputs.py "$work" "$out"
for sequence in 'stock single probe trial' 'single trial stock probe' 'trial probe single stock' 'probe stock trial single'; do
    for side in $sequence; do
        "$work/$side.cost" -test.run='^$' -test.bench=. -test.benchtime=60ms -test.benchmem >> "$out/$side.cost"
    done
done
