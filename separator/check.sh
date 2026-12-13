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
build() (
    side="$1"
    export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
    cd "$in"
    test "$(go env GOARCH)" = "$TARGET"
    go version
    go test -count=1 regexp/...
    if [ "$side" = trial ]; then
        cp oracle_test.go "$GOROOT/src/regexp/interior_oracle_test.go"
        cp exhaustive_test.go "$GOROOT/src/regexp/interior_exhaustive_test.go"
        go test -v -count=1 -run '^Test(InitialClass|ClassRun|ClassOracle|SeparatorExhaustive)$' regexp
        go vet regexp/...
        go test -race -count=1 -run '^Test(InitialClass|ClassRun|ClassOracle)$' regexp
        if [ "$TARGET:$SYSTEM" = amd64:linux ]; then
            CGO_ENABLED=0 GOARCH=386 go test -count=1 regexp/...
        fi
    fi
    go test -c -o "$work/$side.scan" scan_test.go
    go test -c -o "$work/$side.std" regexp
    "$work/$side.scan" -test.run=TestDigest -test.cpu=1 >"$out/$side.digest"
    cmp "$out/$side.digest" expected.digest
)
bootstrap
build stock
build trial
cd "$in"
export GOMAXPROCS=1
for i in {1..10}; do
    if (( i%2 )); then order="stock trial"; else order="trial stock"; fi
    for side in $order; do
        "$work/$side.scan" -test.run='^$' -test.bench=. -test.benchtime=120ms >>"$out/$side.bench"
        "$work/$side.std" -test.run='^$' -test.bench='^Benchmark(Literal|NotLiteral|MatchClass|FindString|FindAllNoMatches)$' -test.benchtime=120ms >>"$out/$side.std"
    done
    echo "completed block $i"
done
