#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=4 GOWORK=off GOTOOLCHAIN=local
for side in stock trial; do
    if [ "$side" = stock ]; then tree=$SOURCE; else tree=$TRIAL; fi
    export GOROOT=$(cd "$tree" && pwd -P)
    "$GOROOT/bin/go" build -ldflags='-s -w' -o "$work/$side.cold" "$doc/go/benchmark.go"
    "$GOROOT/bin/go" build -o "$work/$side.warm" scan.go
    "$GOROOT/bin/go" test -c -o "$work/$side.density" density_test.go
    "$GOROOT/bin/go" test -c -o "$work/$side.std" regexp
done
cp -R "$doc/rust" "$work/rust"
cp Cargo.lock "$work/rust/"
export CARGO_TARGET_DIR="$work/target"
cargo build --locked --release --manifest-path="$work/rust/Cargo.toml"
cp "$work/target/release/benchmark" "$work/rust.cold"
cp scan.rs "$work/rust/src/main.rs"
cargo build --locked --release --manifest-path="$work/rust/Cargo.toml"
cp "$work/target/release/benchmark" "$work/rust.warm"
