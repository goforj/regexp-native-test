#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/class-literal"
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
if test "$SUITE" = distribution; then
    sha256sum compare/*.patch
    for patch in prior-full window-increment; do
        git -C "$work/go" apply --whitespace=error "$PWD/compare/$patch.patch"
    done
    git -C "$work/go" diff --check
    (cd "$work/go/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort)) > "$out/window.source"
    (cd "$work/go/src" && bash all.bash)
    exit 0
fi
(cd "$work/go/src" && ./make.bash)
export GOROOT="$work/go" PATH="$work/go/bin:$PATH"
go version
cd compare
sha256sum *.patch *.sh *.txt *.go *.py *.rs Cargo.lock
sides=(stock prior window)
for side in "${sides[@]}"; do
    tree="$work/$side"
    cp -a "$work/go" "$tree"
    export GOROOT="$tree" PATH="$tree/bin:$PATH"
    test "$(go env GOROOT)" = "$tree"
    echo "checking $side"
    if test "$side" != stock; then
        git -C "$tree" apply --whitespace=error "$PWD/prior-full.patch"
        if test "$side" = window; then
            git -C "$tree" apply --whitespace=error "$PWD/window-increment.patch"
        fi
    fi
    git -C "$tree" diff --check
    (cd "$tree/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort)) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    if test "$side" = window; then
        cp sparse-guard.txt "$tree/src/regexp/sparse_guard_test.go"
        cp word-guard.txt "$tree/src/regexp/word_guard_test.go"
        cp bound-guard.txt "$tree/src/regexp/bound_guard_test.go"
        cp overlap-guard.txt "$tree/src/regexp/overlap_guard_test.go"
        cp binary-guard.txt "$tree/src/regexp/binary_guard_test.go"
        cp probe_random.txt "$tree/src/regexp/probe_random_test.go"
        go test -count=1 -v -run '^Test(GatherGuard|LiteralSparseStart|ClassLiteralResume|CoveredGuard|BlockBounds|OverlappingGuard|OverlappingWords|NextRange|ClassLiteralRetry|FoldedRetry|LiteralBitGuard|ProbeRandom|LiteralPairChange|LiteralBinary|LiteralBlocks)$' regexp
        GOEXPERIMENT=nosimdstable go test -count=1 -run '^Test(NextRange|ClassLiteralResume|ClassLiteralRetry|FoldedRetry|LiteralBlocks|ProbeRandom|LiteralFilter)$' regexp
    fi
    if test "$side" != stock; then
        cp pick-guard.txt "$tree/src/regexp/guard_test.go"
        cp dual-guard.txt "$tree/src/regexp/end_guard_test.go"
        go test -count=1 -v -run '^Test(FoldedStart.*|FoldedRun|NextRange|ClassLiteralResume|ClassLiteralRetry|FoldedRetry|Nearby.*|ClassLiteral|ClassPairFilter|SmallRanges|RunSamples|InfixEncoding|FoldedList|Literal.*|InfixRepeat|InfixDisjoint|SharedInfix|BoundedRun.*|LineSearch|LeadingLine|RequiredByte|InfixRequiredByte|RunStart)$' regexp
        go test -race -count=1 -run '^Test(FoldedStart.*|FoldedRun|NextRange|ClassLiteralResume|ClassLiteralRetry|FoldedRetry|Nearby.*|ClassLiteral|ClassPairFilter|SmallRanges|RunSamples|InfixEncoding|FoldedList|InfixRepeat|InfixDisjoint|BoundedRun.*|LineSearch|ClassPrefix.*|OverlappingClassPrefix|SearchOffsets|DisjointRun|LeadingLine|SkipStart|Iterator.*|GreedyClassRetry|SharedInfix|VisitAtMatchEnd|RequiredByte|SkipEither|ClassPrefixBound|InfixRequiredByte|RunStart)$' regexp
    fi
    go test -c -o "$work/$side.compile" repeat_compile_test.go
    go test -c -o "$work/$side.control" search_test.go controls_test.go
    go test -c -o "$work/$side.external" direct_test.go caller_test.go
    cp words_test.go membership_test.go "$tree/src/regexp/syntax/"
    go test -count=1 -v -run='^TestWordDomain$' regexp/syntax
    go test -c -o "$work/$side.internal" regexp/syntax
    go build -o "$work/$side.warm" scan.go
    go run folding.go > "$out/$side.folding"
    cmp "$out/stock.folding" "$out/$side.folding"
    go run traversal.go > "$out/$side.traversal"
    cmp "$out/stock.traversal" "$out/$side.traversal"
    go build -o "$work/$side.plain" standalone.go
    test "$("$work/$side.plain" 2>&1)" = 9
    go tool objdump -s 'main.countText$' "$work/$side.plain" > "$out/$side.plain.asm"
    go tool objdump -s 'countText$' "$work/$side.external" > "$out/$side.direct.asm"
    go tool objdump -s 'BenchmarkCaller.func1$' "$work/$side.external" > "$out/$side.caller.asm"
    go tool objdump -s 'BenchmarkCountWords.func1$' "$work/$side.internal" > "$out/$side.internal.asm"
    for p in matching overlap boundary transition captures posix differential cross line_cross terminal_cross pair_cross; do
        go run "$p.go" > "$out/$side.$p"
        cmp "$out/stock.$p" "$out/$side.$p"
    done
    if test "$TARGET" = amd64; then
        GOARCH=386 go test -count=1 regexp/...
    fi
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
for i in {0..11}; do
    for j in {0..2}; do
        k=$(((i+j)%3))
        if (( (i/3)%2 )); then k=$(((i-j+3)%3)); fi
        side=${sides[k]}
        echo "$i $side" >> "$out/compile-order"
        "$work/$side.compile" -test.run='^$' -test.bench=. -test.benchtime=45ms -test.benchmem >> "$out/$side.compile"
        "$work/$side.control" -test.run='^$' -test.bench=. -test.benchtime=32ms -test.benchmem >> "$out/$side.control"
        for kind in internal external; do
            "$work/$side.$kind" -test.run='^$' -test.bench='^Benchmark(CountWords|Direct|Caller)$' -test.benchtime=35ms -test.benchmem >> "$out/$side.word"
        done
    done
done
python3 -B cases.py "$work" "$out"
