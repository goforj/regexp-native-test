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
    cp -a "$work/stock" "$work/trial"
    git -C "$work/trial" apply --check "$in/interior.patch"
    git -C "$work/trial" apply "$in/interior.patch"
    git -C "$work/trial" diff --check
    fetch "$work/doc" mariomka/regex-benchmark 6865dd9b1e7323084fc32d67dea2fafaac8a8b2f
    export SOURCE="$work/stock" CORPUS="$work/doc/input-text.txt"
}
bootstrap
cd "$in"
for side in stock trial; do
    (
        export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
        go test -count=1 regexp/...
        for seed in 0 11 29 47 73; do
            flags=()
            if [ "$seed" != 0 ]; then flags+=("-ldflags=-randlayout=$seed"); fi
            go test -c "${flags[@]}" -o "$work/$side-$seed.scan" scan_test.go
            go test -c "${flags[@]}" -o "$work/$side-$seed.std" regexp
        done
        "$work/$side-0.scan" -test.run=TestDigest -test.cpu=1 >"$out/$side.digest"
        cmp "$out/$side.digest" expected.digest
    )
done
export GOMAXPROCS=1
for i in {1..8}; do
    if (( i%2 )); then order="stock trial"; else order="trial stock"; fi
    for seed in 0 11 29 47 73; do
        for side in $order; do
            "$work/$side-$seed.scan" -test.run='^$' -test.bench='^BenchmarkScan$/(IP|Dense|Literal|Unbounded|ClassOnly)$' -test.benchtime=65ms >>"$out/$side-$seed.bench"
            "$work/$side-$seed.std" -test.run='^$' -test.bench='^Benchmark(Literal|NotLiteral|FindString)$' -test.benchtime=65ms >>"$out/$side-$seed.std"
        done
    done
    echo "completed block $i"
done
