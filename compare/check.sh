#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/length"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
test "$(go env GOHOSTARCH)" = "$TARGET"
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:'
echo "$GITHUB_SHA"
fetch() {
    git init -q "$1"
    git -C "$1" fetch -q --depth=1 "https://github.com/$2.git" "$3"
    git -C "$1" checkout -q --detach FETCH_HEAD
    test "$(git -C "$1" rev-parse HEAD)" = "$3"
}
rev=$(cat inputs/revision.txt)
fetch "$work/go" golang/go "$rev"
echo "$rev"
(cd "$work/go/src" && ./make.bash)
export GOROOT="$work/go" PATH="$work/go/bin:$PATH"
go version
cd compare
sha256sum *.patch *.sh *.go *.py *.rs Cargo.lock
sides=(stock candidate lead cloned)
for side in stock candidate shared lead cloned; do
    tree="$work/$side"
    cp -a "$work/go" "$tree"
    export GOROOT="$tree" PATH="$tree/bin:$PATH"
    test "$(go env GOROOT)" = "$tree"
    echo "checking $side"
    case "$side" in
        candidate|shared|lead)
            git -C "$tree" apply --whitespace=error "$PWD/first-full.patch"
            if test "$side" != candidate; then
                git -C "$tree" apply --whitespace=error "$PWD/shared.patch"
            fi
            if test "$side" = lead; then
                git -C "$tree" apply --whitespace=error "$PWD/lead.patch"
            fi ;;
        cloned) git -C "$tree" apply --whitespace=error "$PWD/cloned.patch" ;;
    esac
    (cd "$tree/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort)) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    if test "$side" = lead || test "$side" = cloned; then
        go test -v -race -count=1 -run '^Test(BacktrackPrefix|SingleLead|ClassLeads|ClassGaps|WordMinimum)$' regexp
    fi
    if test "$side" = lead; then
        GOEXPERIMENT=nosimdstable go test -count=1 regexp/...
        cp word_fuzz_test.go "$tree/src/regexp/"
        (cd "$tree/src/regexp" && go test -count=1 -run='^$' -parallel=2 -fuzz='^FuzzWordMinimum$' -fuzztime=15s .)
    fi
    for input in captures posix differential; do
        go run "$input.go" >> "$out/$side.digests"
    done
    cmp "$out/stock.digests" "$out/$side.digests"
    for pkg in regexp regexp/syntax; do
        mkdir -p "$work/tests/$side/$pkg"
        mv "$tree/src/$pkg/"*_test.go "$work/tests/$side/$pkg/"
        cp "$work/go/src/$pkg/"*_test.go "$tree/src/$pkg/"
    done
    (cd "$tree/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
    go build -o "$work/$side.warm" scan.go
    go test -c -o "$work/$side.prefix" prefix_test.go compile_test.go
    go test -c -o "$work/$side.std" regexp
done
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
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
rustc -vV
cargo build --locked --release --manifest-path="$work/rust/Cargo.toml"
cp "$work/rust/target/release/benchmark" "$work/rust.warm"
export GOMAXPROCS=1
python3 -B cases.py "$work" "$out"
for i in {0..11}; do
    for j in {0..3}; do
        k=$(((i+j)%4))
        if (( i/4%2 )); then k=$(((i-j+4)%4)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            "$work/$side.prefix" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=55ms
            "$work/$side.std" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=45ms
        } >> "$out/$side.bench"
    done
    echo "completed round $i"
done
