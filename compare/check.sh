#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/sparse-word"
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
sides=(stock candidate revised)
for side in "${sides[@]}"; do
    tree="$work/$side"
    cp -a "$work/go" "$tree"
    export GOROOT="$tree" PATH="$tree/bin:$PATH"
    test "$(go env GOROOT)" = "$tree"
    echo "checking $side"
    if test "$side" = candidate; then
        git -C "$tree" apply --whitespace=error "$PWD/first-full.patch"
    elif test "$side" = revised; then
        git -C "$tree" apply --whitespace=error "$PWD/revised.patch"
    fi
    (cd "$tree/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort)) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    if test "$side" = revised; then
        cp pair_guard_linux_test.go "$tree/src/regexp/"
        cp membership_test.go "$tree/src/regexp/syntax/"
        go test -v -count=1 -run '^Test(BacktrackCaptureReuse|AtomRanges|ClassPlan|WholeWordBytes|WordMinimum|LiteralLead|LiteralLeadOrder|LiteralGuard|LiteralSparseProbe|WordDomain|QuoteMetaBytes|QuoteMetaFirstEscape)$' regexp/...
        go test -v -race -count=1 -run '^Test(BacktrackCaptureReuse|WordMinimum|WholeWordBytes|AtomRanges|QuoteMetaBytes|QuoteMetaFirstEscape|ClassPlan|WordDomain)$' regexp/...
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
    cp used_test.go words_test.go "$tree/src/regexp/syntax/"
    go test -c -o "$work/$side.words" regexp/syntax
    go test -c -o "$work/$side.caller" caller_test.go
    go test -c -o "$work/$side.direct" direct_test.go
    go test -c -o "$work/$side.extra" quote_test.go capture_test.go
    for spec in 'words:BenchmarkCountWords.func1' 'caller:BenchmarkCaller.func1' 'direct:countText'; do
        file="$out/$side.${spec%:*}.asm"
        go tool objdump -s "${spec#*:}$" "$work/$side.${spec%:*}" > "$file"
        grep -q '^TEXT ' "$file"
    done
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
    for j in {0..2}; do
        k=$(((i+j)%3))
        if (( i/3%2 )); then k=$(((i-j+3)%3)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            for suite in words caller direct; do
                "$work/$side.$suite" -test.run='^$' -test.bench='^Benchmark(CountWords|Direct|Caller|IsWordChar|Boundaries)$' -test.benchmem -test.benchtime=45ms
            done
            "$work/$side.extra" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=45ms
            "$work/$side.prefix" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=55ms
            "$work/$side.std" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=45ms
        } >> "$out/$side.bench"
    done
    echo "completed round $i"
done
