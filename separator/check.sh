#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
repo=$PWD
in=$repo/separator
out=$repo/results
work=${RUNNER_TEMP:?}/study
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
    sha256sum "$in/"{queue.patch,interior.patch,oracle_test.go,exhaustive_test.go,scan_test.go,ending_test.go,outside_test.go}
    for side in previous trial; do
        cp -a "$work/stock" "$work/$side"
        patch=interior.patch
        if test "$side" = trial; then patch=queue.patch; fi
        git -C "$work/$side" apply --whitespace=error "$in/$patch"
        git -C "$work/$side" diff --check
    done
    fetch "$work/doc" mariomka/regex-benchmark 6865dd9b1e7323084fc32d67dea2fafaac8a8b2f
    fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
    export SOURCE="$work/stock" CORPUS="$work/doc/input-text.txt"
    export RUSTSRC="$work/rebar/benchmarks/haystacks/rust-src-tools-3b0d4813.txt" COVERED="$work/covered.txt"
    (cd "$SOURCE/src/net/http" && GOROOT="$SOURCE" "$SOURCE/bin/go" tool cover -mode=set server.go) > "$work/full.txt"
    tail -n +2 "$work/full.txt" > "$COVERED"
}
bootstrap
cd "$in"
(
    export GOROOT="$work/trial" PATH="$work/trial/bin:$PATH"
    cp oracle_test.go exhaustive_test.go "$GOROOT/src/regexp/"
    go test -count=1 regexp/...
    go vet regexp/...
    go test -race -count=1 -run '^Test(Class|InitialClass|SharedSeparator)' regexp
    go test -count=1 -v -run '^Test(Class|InitialClass|SharedSeparator|SeparatorExhaustive)' regexp
    mv "$GOROOT/src/regexp/oracle_test.go" "$GOROOT/src/regexp/exhaustive_test.go" "$work/"
)
# Keep the same stock benchmark sources and compiler for every binary.
for side in stock previous trial; do
    (
        export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
        if test "$side" != stock; then
            mv "$GOROOT/src/regexp/class_test.go" "$work/$side.class"
        fi
        for seed in 0 11 29 47 73; do
            flags=()
            if [ "$seed" != 0 ]; then flags+=("-ldflags=-randlayout=$seed"); fi
            go test -c "${flags[@]}" -o "$work/$side-$seed.scan" scan_test.go
            go test -c "${flags[@]}" -o "$work/$side-$seed.std" regexp
        done
        go test -c -o "$work/$side.end" ending_test.go
        go test -c -o "$work/$side.outside" outside_test.go
        "$work/$side-0.scan" -test.run=TestDigest -test.cpu=1 >"$out/$side.digest"
        cmp "$out/$side.digest" expected.digest
        "$work/$side.outside" -test.run=TestCheck > "$out/$side.outside.digest"
        cmp "$out/stock.outside.digest" "$out/$side.outside.digest"
    )
done
export GOMAXPROCS=1
for i in {1..8}; do
    if (( i%2 )); then order="stock trial"; else order="trial stock"; fi
    for side in $order; do
        for suite in -0.std -0.scan .outside .end; do
            echo "round $i" >>"$out/$side.full$suite"
            "$work/$side$suite" -test.run='^$' -test.bench=. -test.benchtime=85ms -test.benchmem >>"$out/$side.full$suite"
        done
    done
    echo "completed comparison $i"
done
for i in {1..6}; do
    case $i in
        1) order="stock previous trial" ;;
        2) order="trial previous stock" ;;
        3) order="previous trial stock" ;;
        4) order="stock trial previous" ;;
        5) order="trial stock previous" ;;
        6) order="previous stock trial" ;;
    esac
    for seed in 0 11 29 47 73; do
        for side in $order; do
            "$work/$side-$seed.scan" -test.run='^$' -test.bench='^BenchmarkScan$/^(Dense|Unbounded|Literal|ClassOnly|Hits|Reject|Separators)$' -test.benchtime=60ms -test.benchmem >>"$out/$side-$seed.bench"
            "$work/$side-$seed.std" -test.run='^$' -test.bench='^Benchmark(Literal|NotLiteral|FindString)$' -test.benchtime=60ms -test.benchmem >>"$out/$side-$seed.std"
        done
    done
    echo "completed layout $i"
done
