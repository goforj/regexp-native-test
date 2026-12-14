#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
out="$PWD/results"
src="$(go env GOROOT)"
work="${RUNNER_TEMP:?}/syntax"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
test "$(go env GOHOSTARCH)" = "$TARGET"
go version
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:'
echo "$GITHUB_SHA"
rev=$(cat inputs/revision.txt)
git init -q "$work/go"
git -C "$work/go" fetch -q --depth=1 https://github.com/golang/go.git "$rev"
git -C "$work/go" checkout -q --detach FETCH_HEAD
export GOROOT_BOOTSTRAP="$src"
(cd "$work/go/src" && ./make.bash)
export GOROOT="$work/go" PATH="$work/go/bin:$PATH"
go version
test "$(go env GOROOT)" = "$work/go"
test "$(git -C "$work/go" rev-parse FETCH_HEAD)" = "$rev"
echo "$rev"
cd compare
sha256sum pivot.sh probes.py controls_test.go words_test.go scan.go used_test.go syntax_test.go trim.patch adapted.patch reserve.patch pivot.patch tuned.patch offset_test.go caller_test.go go-865164.patch pair_guard_linux_test.go
sha256sum "$work/go/src/regexp/syntax/"{prog.go,regexp.go,parse.go,compile.go,regexp_test.go}
export work out
git init -q "$work/rebar"
git -C "$work/rebar" fetch -q --depth=1 https://github.com/BurntSushi/rebar.git 463d00f31887e84c38467805b9e3122c314b9521
git -C "$work/rebar" checkout -q FETCH_HEAD -- benchmarks/haystacks
sides=(stock prior pivot tuned)
for side in "${sides[@]}"; do
    dir="$work/$side"
    cp -a "$work/go" "$dir"
    export GOROOT="$dir"
    case "$side" in
        stock) ;;
        prior) git -C "$dir" apply --whitespace=error "$PWD/trim.patch" ;;
        pivot)
            for patch in trim reserve pivot; do git -C "$dir" apply --whitespace=error "$PWD/$patch.patch"; done
            ;;
        tuned)
            git -C "$dir" apply --whitespace=error "$PWD/go-865164.patch"
            git -C "$dir" apply --whitespace=error "$PWD/adapted.patch"
            git -C "$dir" apply --whitespace=error "$PWD/tuned.patch"
            ;;
    esac
    if test "$side" != stock; then
        git -C "$dir" diff --check
        cmp "$dir/src/regexp/offset_test.go" offset_test.go
        cp pair_guard_linux_test.go "$dir/src/regexp/"
    fi
    if test "$side" = pivot || test "$side" = tuned; then
        go test -count=1 -v -run '^Test(SparsePivot|LiteralGuard|LiteralNearMiss|ProgramEstimate|MaxInsts|DirectRepeat)$' regexp/...
        go test -count=1 -race -run '^Test(SparsePivot|WordMembership|ProgramEstimate|DirectRepeat)$' regexp/...
        GOEXPERIMENT=nosimdstable go test -count=1 -run '^Test(SparsePivot|RunOffsets|LiteralFilter)$' regexp
    fi
    cp offset_test.go controls_test.go "$dir/src/regexp"
    cp used_test.go words_test.go "$dir/src/regexp/syntax"
    test "$(go env GOROOT)" = "$dir"
    if test "$side" != stock; then
        go list -f '{{.GoFiles}} {{.SFiles}}' regexp | tee "$out/$side.files"
        grep -q "literal_pair_${TARGET}.s" "$out/$side.files"
        go test -count=1 -run '^TestLiteralPair$' -v regexp | tee "$out/$side.pair"
        grep -q '^--- PASS: TestLiteralPair ' "$out/$side.pair"
    fi
    if test "$side" != stock; then
        go test -count=1 -run '^Test(RunTransitions|SparseSamples|ByteRun|WordMembership|AssertionPairs|LiteralClusters)$' -v regexp/...
    fi
    go test -count=1 -v -run '^TestRunOffsets$' regexp
    go test -count=1 regexp/...
    go vet regexp/...
    # Include the same correctness and benchmark sources in every timing binary.
    for p in regexp regexp/syntax; do
        mkdir -p "$work/tests/$side/$p"
        mv "$dir/src/$p/"*_test.go "$work/tests/$side/$p/"
        cp "$work/go/src/$p/"*_test.go "$dir/src/$p/"
    done
    cp offset_test.go controls_test.go "$dir/src/regexp"
    cp used_test.go words_test.go "$dir/src/regexp/syntax"
    (cd "$dir/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
    go test -c -o "$dir/caller" caller_test.go
    go test -c -o "$dir/context" regexp/syntax
    go test -c -o "$dir/text" regexp
    go test -c -o "$dir/tree" syntax_test.go
    go build -o "$work/$side.warm" scan.go
    for spec in 'caller:.*BenchmarkCaller.func1' 'context:regexp/syntax.BenchmarkIsWordChar' 'text:regexp.BenchmarkFindAllNoMatches'; do
        go tool objdump -s "^${spec#*:}$" "$dir/${spec%:*}" > "$out/$side.${spec%:*}.asm"
    done
    go tool objdump -s 'BenchmarkCountWords.func1$' "$dir/context" > "$out/$side.count.asm"
    test -s "$out/$side.caller.asm"
    test -s "$out/$side.count.asm"
done
export GOMAXPROCS=1
for i in {0..11}; do
    for j in {0..3}; do
        k=$(((i+j)%4))
        if ((i%8>=4)); then k=$(((i-j+4)%4)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            "$work/$side/caller" -test.run='^$' -test.bench='^BenchmarkCaller$' -test.benchmem -test.benchtime=60ms
            "$work/$side/context" -test.run='^$' -test.bench='^Benchmark(IsWordChar|EmptyOpContext|CountWords|Boundaries)$' -test.benchmem -test.benchtime=60ms
            "$work/$side/text" -test.run='^$' -test.bench='^Benchmark(FindAllNoMatches|RunSearch|Missing)$' -test.benchmem -test.benchtime=60ms
            "$work/$side/tree" -test.run='^$' -test.bench='^BenchmarkSyntax$' -test.benchmem -test.benchtime=60ms
        } >> "$out/$side.bench"
    done
    echo "completed $i"
done
python3 probes.py
