# Measure all stock benchmarks with identical test files on every side.
fetch "$work/doc" mariomka/regex-benchmark 6865dd9b1e7323084fc32d67dea2fafaac8a8b2f
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
export SOURCE="$work/stock" CORPUS="$work/doc/input-text.txt"
export RUSTSRC="$work/rebar/benchmarks/haystacks/rust-src-tools-3b0d4813.txt" COVERED="$work/covered.txt"
(cd "$SOURCE/src/net/http" && GOROOT="$SOURCE" "$SOURCE/bin/go" tool cover -mode=set server.go) > "$work/full.txt"
tail -n +2 "$work/full.txt" > "$COVERED"
for side in proposed trim candidate; do
    cp -a "$work/stock" "$work/$side"
    apply_combined "$work/$side" "$side"
done
for side in stock proposed trim candidate; do
    (
        export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
        if test "$side" != stock; then
            go test -count=1 regexp/...
            go vet regexp/...
            go test -count=1 -race -run '^Test(FoldedStarts|BacktrackRange|QuoteMetaBytes|CompileCaptures|BacktrackGreedyDot|ClassOverlap|Queue)' -v regexp
            go test -count=1 -v -run '^Test(DirectRepeat|NestedUnaryCompile|AssertionPairs|RenderedRunes|FoldBudget|WordMembership|LiteralSizeGuard|LiteralRun|IgnoredCaptureRune|RepeatInputBound|LiteralLead|LiteralByte|LiteralClusters|ByteRun|RunMembership|MaxInsts|RepeatInstructions)' regexp/...
            for t in direct_test.go batch_test.go; do
                if test -f "$GOROOT/src/regexp/syntax/$t"; then mv "$GOROOT/src/regexp/syntax/$t" "$work/$side-$t"; fi
            done
            for testfile in "$GOROOT/src/regexp/"*_test.go; do
                test -f "$work/stock/src/regexp/${testfile##*/}" || rm "$testfile"
            done
        fi
        cp used_test.go "$GOROOT/src/regexp/syntax/used_test.go"
        go test -c -o "$work/$side.stdsyntax" regexp/syntax
        go test -c -o "$work/$side.flatten" flatten_test.go
        go test -c -o "$work/$side.parse" parse_test.go
        go build -o "$work/$side.warm" scan.go
        go test -c -o "$work/$side.syntax" syntax_test.go
        go test -c -o "$work/$side.gap" gap_test.go
        go test -c -o "$work/$side.std" regexp
        go test -c -o "$work/$side.scan" scan_test.go
        go test -c -o "$work/$side.end" ending_test.go
        go test -c -o "$work/$side.outside" outside_test.go
        go build -o "$work/$side.cross" cross.go
        "$work/$side.cross" patterns.txt extra.txt gaps.txt > "$out/$side.cross"
        cmp "$out/stock.cross" "$out/$side.cross"
        "$work/$side.scan" -test.run=TestDigest -test.cpu=1 > "$out/$side.digest"
        diff -u <(tail -n +2 expected.digest) <(tail -n +2 "$out/$side.digest")
        "$work/$side.outside" -test.run=TestCheck > "$out/$side.outside.digest"
        cmp "$out/stock.outside.digest" "$out/$side.outside.digest"
    )
done
export GOMAXPROCS=1
# Alternate direction and balance positions in blocks of four.
sides=(stock proposed trim candidate)
for i in {0..15}; do
    for j in {0..3}; do
        k=$(((i+j)%4))
        if (( i/4%2 )); then k=$(((i-j+4)%4)); fi
        side="${sides[k]}"
        for suite in std scan outside end gap syntax stdsyntax parse flatten; do
            echo "round $((i+1))" >> "$out/$side.$suite"
            "$work/$side.$suite" -test.run='^$' -test.bench=. -test.benchtime=80ms -test.benchmem >> "$out/$side.$suite"
        done
    done
    echo "completed round $((i+1))"
done
python3 spot.py
# Fix the number of searches to separate one-time pool costs and GC effects.
for side in stock candidate; do
    for gc in 100 off; do
        for suite in outside scan; do
            if test "$suite" = outside; then filter='^BenchmarkCover$'; else filter='^BenchmarkScan$/^IP$'; fi
            GOGC="$gc" "$work/$side.$suite" -test.run='^$' -test.bench="$filter" -test.benchtime=20x -test.benchmem -test.count=2 >> "$out/$side.fixed-$gc"
        done
    done
done
