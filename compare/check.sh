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
    cd "$in"
    python3 install_once.py "$work"
}
bootstrap
python3 anchored.py "$work" "$out" generate
export PATTERNS="$work/cases/patterns"
for side in stock prefix single; do
    export GOROOT="$work/$side"
    echo "testing $side"
    cp plan_test.go "$GOROOT/src/regexp/onepass_panel_test.go"
    "$GOROOT/bin/go" build -o "$work/$side.bool" boolean.go
    "$GOROOT/bin/go" test -count=1 -v -run '^Test(OnePassExecution|OnePassReadAhead|PanelPlans)$' regexp
    "$GOROOT/bin/go" build -o "$work/$side.cross" once.go
    "$work/$side.cross" > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
    "$GOROOT/bin/go" test -c -o "$work/$side.once" once_test.go
    wc -c "$work/$side.regexp" "$work/$side.cross"
    if test "$side" = prefix; then
        "$GOROOT/bin/go" test -count=1 regexp/...
    elif test "$side" = single; then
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
python3 anchored.py "$work" "$out"
python3 once.py "$work" "$out"
