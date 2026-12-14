#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
out="$PWD/results"
src="$(go env GOROOT)"
work="${RUNNER_TEMP:?}/syntax"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
test "$(go env GOHOSTARCH)" = "$TARGET"
go version
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:'
echo "$GITHUB_SHA"
rev=$(cat inputs/revision.txt)
git init -q "$work/go"
git -C "$work/go" fetch -q --depth=1 https://github.com/golang/go.git "$rev"
git -C "$work/go" checkout -q --detach FETCH_HEAD
export GOROOT_BOOTSTRAP="$src"
(cd "$work/go/src" && ./make.bash)
export GOROOT="$work/go" PATH="$work/go/bin:$PATH"
go version
test "$(go env GOROOT)" = "$work/go"
test "$(git -C "$work/go" rev-parse FETCH_HEAD)" = "$rev"
echo "$rev"
cd compare
sha256sum interior.sh interior.py trim.patch reserve.patch pivot.patch interior.patch scan.go scan.rs Cargo.lock
rustc -vV
mkdir -p "$work/rust/src"
cp Cargo.lock "$work/rust/"
cp scan.rs "$work/rust/src/main.rs"
cat > "$work/rust/Cargo.toml" <<'TOML'
[package]
name = "benchmark"
version = "1.0.0"
edition = "2021"
[dependencies]
regex = "=1.13.2"
TOML
cargo build --release --locked --manifest-path "$work/rust/Cargo.toml"
cp "$work/rust/target/release/benchmark" "$work/rust.warm"
sides=(stock prior window)
for side in "${sides[@]}"; do
    dir="$work/$side"
    cp -a "$work/go" "$dir"
    export GOROOT="$dir"
    test "$(go env GOROOT)" = "$dir"
    if test "$side" != stock; then
        for p in trim.patch reserve.patch pivot.patch; do
            git -C "$dir" apply --whitespace=error "$PWD/$p"
        done
        if test "$side" = window; then
            git -C "$dir" apply --whitespace=error "$PWD/interior.patch"
            go test -count=1 -v -run '^Test(CommonRun|CommonRunWindow|UnsharedRun|ClassTails|ClassTailsFallback|InteriorTails|SparsePivot|RunOffsets|LiteralPair|ProgramEstimate)$' regexp/...
            go test -race -count=1 -run '^Test(CommonRun|CommonRunWindow|UnsharedRun|InteriorTails|ClassTails|ClassTailsFallback)$' regexp
        fi
        go list -f '{{.GoFiles}} {{.SFiles}}' regexp | tee "$out/$side.files"
        grep -q "starts_block_${TARGET}.s" "$out/$side.files"
    fi
    go test -count=1 regexp/...
    go vet regexp/...
    for p in regexp regexp/syntax; do
        mkdir -p "$work/tests/$side/$p"
        mv "$dir/src/$p/"*_test.go "$work/tests/$side/$p/"
        cp "$work/go/src/$p/"*_test.go "$dir/src/$p/"
    done
    (cd "$dir/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
    go test -c -o "$dir/context" regexp/syntax
    go test -c -o "$dir/text" regexp
    go build -o "$work/$side.warm" scan.go
done
export GOMAXPROCS=1
python3 interior.py "$work" "$PWD" "$out"
for i in {0..11}; do
    for j in {0..2}; do
        k=$(((i+j)%3))
        if ((i%6>=3)); then k=$(((i-j+3)%3)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            for suite in context text; do
                "$work/$side/$suite" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=60ms
            done
        } >> "$out/$side.bench"
    done
    echo "completed round $i"
done
