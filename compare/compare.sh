#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/predicate"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
test "$(go env GOHOSTARCH)" = "$TARGET"
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:'
echo "$GITHUB_SHA"
rev=$(cat inputs/revision.txt)
git init -q "$work/go"
git -C "$work/go" fetch -q --depth=1 https://github.com/golang/go.git "$rev"
git -C "$work/go" checkout -q --detach FETCH_HEAD
test "$(git -C "$work/go" rev-parse HEAD)" = "$rev"
echo "$rev"
(cd "$work/go/src" && ./make.bash)
export GOROOT="$work/go" PATH="$work/go/bin:$PATH"
test "$(go env GOROOT)" = "$work/go"
go version
cd compare
sha256sum *.patch *.sh *.go
source="$GOROOT"
sides=(stock joint candidate)
for side in "${sides[@]}"; do
    export GOROOT="$work/$side"
    cp -a "$source" "$GOROOT"
    test "$(go env GOROOT)" = "$GOROOT"
    echo "testing $side"
    case "$side" in
        stock) ;;
        candidate)
            git -C "$GOROOT" apply --whitespace=error "$PWD/joint.patch"
            git -C "$GOROOT" apply --whitespace=error "$PWD/candidate.patch"
            ;;
        *) git -C "$GOROOT" apply --whitespace=error "$PWD/$side.patch" ;;
    esac
    (cd "$GOROOT/src" && sha256sum regexp/*.go regexp/syntax/*.go) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    if test "$side" != stock; then
        go test -race -count=1 -v -run '^Test(ProbeAfterDot|DotProbeBounds|ProbeOverlappingRun|BacktrackPrefix|AssertionMasks|AssertionPairs|WordMembership|OptionalChain|LiteralLeadOrder)$' regexp/...
    fi
    for case in check runs holdout; do
        go run "$case.go" >> "$out/$side.digests"
    done
    cmp "$out/stock.digests" "$out/$side.digests"
    # Use exactly the stock package tests plus the same measured controls.
    for pkg in regexp regexp/syntax; do
        mkdir -p "$work/tests/$side/$pkg"
        mv "$GOROOT/src/$pkg/"*_test.go "$work/tests/$side/$pkg/"
        cp "$source/src/$pkg/"*_test.go "$GOROOT/src/$pkg/"
    done
    cp context_test.go word_test.go used_test.go words_test.go "$GOROOT/src/regexp/syntax/"
    go test -count=1 -run '^Test(WordMembership|AssertionPairs)$' regexp/syntax
    (cd "$GOROOT/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
    go test -c -o "$work/$side.std" regexp
    go test -c -o "$work/$side.syntax" regexp/syntax
    for suite in caller consumer cases prefix parse dot; do
        go test -c -o "$work/$side.$suite" "${suite}_test.go"
    done
    go tool objdump -s 'BenchmarkCountWords.func1$' "$work/$side.syntax" > "$out/$side.count.asm"
    go tool objdump -s 'BenchmarkCaller.func1$' "$work/$side.caller" > "$out/$side.caller.asm"
done
export GOMAXPROCS=1
for i in {0..9}; do
    for j in {0..2}; do
        k=$(((i/2+j)%3))
        if ((i%2)); then k=$(((i/2+2-j)%3)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            "$work/$side.syntax" -test.run='^$' -test.bench='^Benchmark(IsWordChar|Boundaries|CountWords)$' -test.benchmem -test.benchtime=45ms
            for suite in std caller consumer cases prefix parse dot; do
                "$work/$side.$suite" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=45ms
            done
        } >> "$out/$side.bench"
    done
    echo "finished round $i"
done
