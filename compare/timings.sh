# Measure all stock benchmarks with identical test files on every side.
fetch "$work/doc" mariomka/regex-benchmark 6865dd9b1e7323084fc32d67dea2fafaac8a8b2f
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
export SOURCE="$work/stock" CORPUS="$work/doc/input-text.txt"
export RUSTSRC="$work/rebar/benchmarks/haystacks/rust-src-tools-3b0d4813.txt" COVERED="$work/covered.txt"
(cd "$SOURCE/src/net/http" && GOROOT="$SOURCE" "$SOURCE/bin/go" tool cover -mode=set server.go) > "$work/full.txt"
tail -n +2 "$work/full.txt" > "$COVERED"
# Compare pending Go change 865164 separately. No upstream source is
# included in our candidate, including the build used for the Rust comparison.
url=https://go-review.googlesource.com/changes/865164/revisions/398b701aa009d5f2adaaa77651366d6f61c4abda/patch
curl -fsSL --retry 3 "$url" | base64 -d > "$work/pending.diff"
echo "4e37cb2b0c318a1daa24a06f78015a59e83587822b9f27f6dfcfed7c26bba3ce  $work/pending.diff" | sha256sum -c -
sha256sum "$work/pending.diff" "$work/stock/src/regexp/syntax/compile.go"
for side in capture candidate pending stacked; do
    cp -a "$work/stock" "$work/$side"
    case "$side" in
        capture) git -C "$work/$side" apply --whitespace=error "$in/capture.patch" ;;
        candidate|stacked) apply_combined "$work/$side" probe ;;
    esac
    case "$side" in
        pending|stacked) git -C "$work/$side" apply --whitespace=error "$work/pending.diff" ;;
    esac
done
for side in stock capture candidate pending stacked; do
    (
        export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
        if test "$side" != stock; then
            go test -count=1 regexp/...
            go vet regexp/...
            go test -count=1 -race -run '^Test(FoldedStarts|BacktrackRange|QuoteMetaBytes|CompileCaptures|BacktrackGreedyDot|ClassOverlap|Queue)' -v regexp
            cp "$work/stock/src/regexp/syntax/prog_test.go" "$GOROOT/src/regexp/syntax/prog_test.go"
            for testfile in "$GOROOT/src/regexp/"*_test.go; do
                test -f "$work/stock/src/regexp/${testfile##*/}" || rm "$testfile"
            done
        fi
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
for i in {1..15}; do
    if (( i%2 )); then order="stock candidate"; else order="candidate stock"; fi
    for side in $order; do
        for suite in std scan outside end gap; do
            echo "round $i" >> "$out/$side.$suite"
            "$work/$side.$suite" -test.run='^$' -test.bench=. -test.benchtime=100ms -test.benchmem >> "$out/$side.$suite"
        done
    done
    echo "completed round $i"
done
# Equal representation of each position for five builds.
sides=(stock pending capture candidate stacked)
for i in {0..9}; do
    order=
    for j in {0..4}; do
        if (( i < 5 )); then k=$(((i+j)%5)); else k=$(((i-j+5)%5)); fi
        order="$order ${sides[k]}"
    done
    for side in $order; do
        for suite in std scan gap; do
            case "$suite" in
                std) filter='^Benchmark(QuoteMeta.*|Compile)$' ;;
                scan) filter='^BenchmarkBuild$' ;;
                gap) filter='^BenchmarkGaps$/.*/^compile$' ;;
            esac
            "$work/$side.$suite" -test.run='^$' -test.bench="$filter" -test.benchtime=80ms -test.benchmem >> "$out/$side.isolated"
        done
    done
done
# Fix the number of searches to separate one-time pool costs and GC effects.
for side in stock candidate; do
    for gc in 100 off; do
        for suite in outside scan; do
            if test "$suite" = outside; then filter='^BenchmarkCover$'; else filter='^BenchmarkScan$/^IP$'; fi
            GOGC="$gc" "$work/$side.$suite" -test.run='^$' -test.bench="$filter" -test.benchtime=20x -test.benchmem -test.count=2 >> "$out/$side.fixed-$gc"
        done
    done
done
