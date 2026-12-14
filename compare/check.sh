#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/standard-benchmarks"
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
sha256sum *.patch *.sh *.go
sides=(stock shared)
for side in "${sides[@]}"; do
    tree="$work/$side"
    cp -a "$work/go" "$tree"
    export GOROOT="$tree" PATH="$tree/bin:$PATH"
    test "$(go env GOROOT)" = "$tree"
    echo "checking $side"
    if test "$side" != stock; then
        git -C "$tree" apply --whitespace=error "$PWD/$side.patch"
    fi
    git -C "$tree" diff --check
    (cd "$tree/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort)) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    if test "$side" = shared; then
        go test -count=1 -race -run='^TestLiteralWidth$' regexp
    fi
    # Keep comparison code constant across builds, including the caller controls.
    for pkg in regexp regexp/syntax; do
        mkdir -p "$work/tests/$side/$pkg"
        mv "$tree/src/$pkg"/*_test.go "$work/tests/$side/$pkg/"
        cp "$work/go/src/$pkg"/*_test.go "$tree/src/$pkg/"
    done
    (cd "$tree/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
    go test -c -o "$work/$side.regexp" regexp
    go test -c -o "$work/$side.syntax" regexp/syntax
    go test -c -o "$work/$side.literal" literal_test.go
    go test -c -o "$work/$side.external" direct_test.go caller_test.go
    cp words_test.go membership_test.go "$tree/src/regexp/syntax/"
    go test -count=1 -v -run='^TestWordDomain$' regexp/syntax
    go test -c -o "$work/$side.internal" regexp/syntax
    go build -o "$work/$side.plain" standalone.go
    test "$("$work/$side.plain" 2>&1)" = 9
    go tool objdump -s 'main.countText$' "$work/$side.plain" > "$out/$side.plain.asm"
    go tool objdump -s 'countText$' "$work/$side.external" > "$out/$side.direct.asm"
    go tool objdump -s 'BenchmarkCaller.func1$' "$work/$side.external" > "$out/$side.caller.asm"
    go tool objdump -s 'BenchmarkCountWords.func1$' "$work/$side.internal" > "$out/$side.internal.asm"
done
export GOMAXPROCS=1
for i in {0..14}; do
    for j in {0..1}; do
        k=$(((i+j)%2))
        side=${sides[k]}
        echo "$i $side" >> "$out/order"
        for kind in regexp syntax internal external literal; do
            bench=.
            if [[ "$kind" = internal || "$kind" = external ]]; then
                bench='^Benchmark(CountWords|Direct|Caller)$'
            fi
            {
                echo "round $i"
                "$work/$side.$kind" -test.run='^$' -test.bench="$bench" -test.benchtime=55ms -test.benchmem
            } >> "$out/$side.$kind"
        done
    done
    echo "complete $i"
done
