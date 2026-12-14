#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/run-boundary"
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
sides=(stock candidate revised isolated)
for side in "${sides[@]}"; do
    tree="$work/$side"
    cp -a "$work/go" "$tree"
    export GOROOT="$tree" PATH="$tree/bin:$PATH"
    test "$(go env GOROOT)" = "$tree"
    echo "checking $side"
    if test "$side" = isolated; then
        git -C "$tree" apply --whitespace=error "$PWD/isolated.patch"
    elif test "$side" != stock; then
        git -C "$tree" apply --whitespace=error "$PWD/baseline.patch"
    fi
    if test "$side" = revised; then
        git -C "$tree" apply --whitespace=error "$PWD/updated.patch"
    fi
    (cd "$tree/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort)) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    if test "$side" = revised; then
        go test -race -count=1 -run '^Test(ClassPrefix.*|OverlappingClassPrefix|SearchOffsets|DisjointRun|LeadingLine|SkipStart|Iterator.*|GreedyClassRetry)$' regexp
    fi
    go build -o "$work/$side.warm" scan.go
    for p in matching overlap boundary; do
        go run "$p.go" > "$out/$side.$p"
        cmp "$out/stock.$p" "$out/$side.$p"
    done
    if test "$TARGET" = amd64; then
        GOARCH=386 go test -count=1 regexp/...
    fi
    mkdir -p "$work/tests/$side"
    mv "$tree"/src/regexp/*_test.go "$work/tests/$side/"
    cp "$work"/go/src/regexp/*_test.go "$tree/src/regexp/"
    (cd "$tree/src" && sha256sum regexp/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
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
            "$work/$side.std" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=55ms
        } >> "$out/$side.bench"
    done
    echo "completed control round $i"
done
