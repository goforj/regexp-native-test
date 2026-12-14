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
        cp pairs_test.go "$GOROOT/src/regexp/supplemental_pairs_test.go"
        go test -v -count=1 -run '^TestQuoteMeta(Pairs|Offsets)$' regexp
        mv "$GOROOT/src/regexp/supplemental_pairs_test.go" "$work/$side-pairs.go"
        if test "$side" != stock; then
            go test -count=1 regexp/...
            go vet regexp/...
            go test -count=1 -race -run '^Test(IteratorLongest|BacktrackWinner|BacktrackCaptureReuse|ProbeAfterDot|DotProbeBounds|ProbeOverlappingRun|GreedyClassRetry|QuoteMetaFirstEscape|BacktrackPrefix|AssertionMasks|AssertionPairs|CommonRun|UnsharedRun|UTF8List|TailStart|OptionalChain|LiteralLeadOrder|InteriorTails|ProgramEstimate|SparsePivot|ClassTails|RunOffsets|RunTransitions|SparseSamples|FoldedStarts|BacktrackRange|QuoteMetaBytes|CompileCaptures|BacktrackGreedyDot|ClassOverlap|Queue|WordMembership)' -v regexp/...
            go test -count=1 -v -run '^Test(InitialRunByte|GapOpposite|SuffixPrefix|SingleByteParse|BacktrackPrefix|ExactEnd|ListClassSamples|ListClassBounds|ListClassChoices|UTF8List|TailStart|OptionalChain|LiteralLeadOrder|InteriorTails|ProgramEstimate|SparsePivot|ClassTails|CommonRun|UnsharedRun|RunTransitions|SparseSamples|RunOffsets|DirectRepeat|NestedUnaryCompile|AssertionPairs|RenderedRunes|FoldBudget|WordMembership|LiteralSizeGuard|LiteralRun|IgnoredCaptureRune|RepeatInputBound|LiteralLead|LiteralByte|LiteralClusters|ByteRun|RunMembership)' regexp/...
            for pkg in regexp regexp/syntax; do
                mkdir -p "$work/tests/$side/$pkg"
                mv "$GOROOT/src/$pkg/"*_test.go "$work/tests/$side/$pkg/"
                cp "$work/stock/src/$pkg/"*_test.go "$GOROOT/src/$pkg/"
            done
        fi
        go run terminal_cross.go > "$out/$side.terminal"
        cmp "$out/stock.terminal" "$out/$side.terminal"
        go run transition.go > "$out/$side.transition"
        cmp "$out/stock.transition" "$out/$side.transition"
        go test -c -o "$work/$side.target" capture_test.go compile_test.go
        go run captures.go > "$out/$side.captures"
        cmp "$out/stock.captures" "$out/$side.captures"
        go run suffix_cross.go > "$work/$side.suffix"
        cmp "$work/stock.suffix" "$work/$side.suffix"
        test "$(wc -l < "$work/$side.suffix")" = 74880
        sha256sum < "$work/$side.suffix" > "$out/$side.suffix-sha"
        go test -c -o "$work/$side.anchored" endcontrols_test.go
        go test -c -o "$work/$side.direct" direct_test.go
        go run differential.go > "$out/$side.wild-check"
        cmp "$out/stock.wild-check" "$out/$side.wild-check"
        go test -c -o "$work/$side.more" cases_test.go consumer_test.go prefix_test.go dot_test.go quote_test.go
        cp used_test.go "$GOROOT/src/regexp/syntax/used_test.go"
        (cd "$GOROOT/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
        cmp "$out/stock.tests" "$out/$side.tests"
        go test -c -o "$work/$side.stdsyntax" regexp/syntax
        go test -c -o "$work/$side.flatten" flatten_test.go
        go test -c -o "$work/$side.parse" parse_test.go
        go build -o "$work/$side.warm" scan.go
        go test -c -o "$work/$side.syntax" syntax_test.go
        go test -c -o "$work/$side.counts" counts_test.go
        go run programs.go > "$out/$side.programs"
        cmp "$out/stock.programs" "$out/$side.programs"
        go test -c -o "$work/$side.gap" gap_test.go
        go test -c -o "$work/$side.std" regexp
        go test -c -o "$work/$side.scan" scan_test.go
        go test -c -o "$work/$side.end" ending_test.go
        go test -c -o "$work/$side.outside" outside_test.go
        cp controls_test.go offset_test.go "$GOROOT/src/regexp"
        cp words_test.go "$GOROOT/src/regexp/syntax"
        go test -c -o "$work/$side.words" regexp/syntax
        go test -c -o "$work/$side.runs" regexp
        go test -c -o "$work/$side.caller" caller_test.go
        go tool objdump -s 'BenchmarkCountWords.func1$' "$work/$side.words" > "$out/$side.count.asm"
        go tool objdump -s 'BenchmarkCaller.func1$' "$work/$side.caller" > "$out/$side.caller.asm"
        go tool objdump -s 'BenchmarkIsWordChar$' "$work/$side.words" > "$out/$side.context.asm"
        go tool objdump -s 'BenchmarkEmptyOpContext$' "$work/$side.words" > "$out/$side.empty.asm"
        mkdir -p "$work/supplement/$side"
        mv "$GOROOT/src/regexp/"{controls_test,offset_test}.go "$GOROOT/src/regexp/syntax/words_test.go" "$work/supplement/$side/"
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

mkdir -p "$out/added"
for i in {0..11}; do
    for j in {0..3}; do
        k=$(((i+j)%4))
        if ((i/4%2)); then k=$(((i-j+4)%4)); fi
        side="${sides[k]}"
        {
            {
                echo "round $i"
                "$work/$side.direct" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=50ms
                "$work/$side.anchored" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=50ms
            } >> "$out/$side.extended"
            { echo "round $i"; "$work/$side.target" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=50ms; } >> "$out/$side.target"
            echo "round $i"
            { echo "round $i"; "$work/$side.more" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=50ms; } >> "$out/$side.more"
            "$work/$side.words" -test.run='^$' -test.bench='^BenchmarkCountWords$' -test.benchmem -test.benchtime=60ms
            "$work/$side.runs" -test.run='^$' -test.bench='^Benchmark(RunSearch|Missing)$' -test.benchmem -test.benchtime=60ms
            "$work/$side.caller" -test.run='^$' -test.bench='^BenchmarkCaller$' -test.benchmem -test.benchtime=60ms
            "$work/$side.counts" -test.run='^$' -test.bench='^BenchmarkCounts$' -test.benchmem -test.benchtime=60ms
        } >> "$out/added/$side.bench"
    done
    echo "completed extra round $i"
done
out="$out/added" python3 additions.py
if test "$TARGET" = amd64; then
    export GOARCH=386
    for side in stock trim; do
        export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
        go test -c -o "$work/$side.escape32" quote_test.go
        go test -c -o "$work/$side.regexp32" regexp
    done
    if "$work/stock.escape32" -test.run='^$' > /dev/null; then
        for side in stock trim; do
            cp pairs_test.go "$work/$side/src/regexp/supplemental_pairs_test.go"
            GOROOT="$work/$side" "$work/$side/bin/go" test -v -count=1 -run '^TestQuoteMeta' regexp
        done
        for i in {0..11}; do
            sides=(stock trim)
            if ((i%2)); then sides=(trim stock); fi
            for side in "${sides[@]}"; do
                {
                    echo "round $i"
                    "$work/$side.escape32" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=60ms
                    "$work/$side.regexp32" -test.run='^$' -test.bench='^BenchmarkQuoteMeta' -test.benchmem -test.benchtime=60ms
                } >> "$out/$side.escape32"
            done
        done
        echo "completed 386 quote comparison"
    else
        echo "runner lacks 386 support"
    fi
fi
