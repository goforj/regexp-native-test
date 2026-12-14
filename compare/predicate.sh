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
syntax="$GOROOT/src/regexp/syntax"
cp context_test.go word_test.go used_test.go words_test.go "$syntax/"
(cd "$GOROOT/src" && sha256sum regexp/syntax/*_test.go) > "$out/tests"
sides=(stock limit wide lower fold ascii context compact)
for side in "${sides[@]}"; do
    if test "$side" != stock; then
        git -C "$GOROOT" apply --whitespace=error "$PWD/$side.patch"
    fi
    echo "$side $(sha256sum "$syntax/prog.go")"
    go test -run '^Test(AssertionPairs|WordMembership)$' -v -count=1 regexp/syntax
    go test -count=1 regexp/...
    go vet regexp/...
    (cd "$GOROOT/src" && sha256sum regexp/syntax/*_test.go) | cmp "$out/tests" -
    go test -c -o "$work/$side.syntax" regexp/syntax
    go test -c -o "$work/$side.caller" caller_test.go
    go test -c -o "$work/$side.consumer" consumer_test.go
    for spec in 'caller:BenchmarkCaller.func1' 'syntax:BenchmarkIsWordChar' 'syntax:BenchmarkCountWords.func1' 'syntax:BenchmarkBoundaries.func1'; do
        file="$out/$side.${spec#*:}.asm"
        go tool objdump -s "${spec#*:}$" "$work/$side.${spec%:*}" > "$file"
        grep -q '^TEXT ' "$file"
    done
    if test "$side" != stock; then
        git -C "$GOROOT" apply -R "$PWD/$side.patch"
        git -C "$GOROOT" diff --exit-code -- src/regexp/syntax/prog.go
    fi
done
export GOMAXPROCS=1
# Rotate by one position per round and alternate direction in a balanced order.
for i in {0..7}; do
    for j in {0..7}; do
        k=$(((i+j)%8))
        if ((i%2)); then k=$(((i-j+8)%8)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            "$work/$side.syntax" -test.run='^$' -test.bench='^Benchmark(IsWordChar|Boundaries|CountWords)$' -test.benchmem -test.benchtime=55ms
            "$work/$side.caller" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=55ms
            "$work/$side.consumer" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=55ms
        } >> "$out/$side.bench"
    done
    echo "finished round $i"
done
