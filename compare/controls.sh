# Measure all stock benchmarks with identical test files on every side.
fetch "$work/doc" mariomka/regex-benchmark 6865dd9b1e7323084fc32d67dea2fafaac8a8b2f
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
export SOURCE="$work/stock" CORPUS="$work/doc/input-text.txt"
export RUSTSRC="$work/rebar/benchmarks/haystacks/rust-src-tools-3b0d4813.txt" COVERED="$work/covered.txt"
(cd "$SOURCE/src/net/http" && GOROOT="$SOURCE" "$SOURCE/bin/go" tool cover -mode=set server.go) > "$work/full.txt"
tail -n +2 "$work/full.txt" > "$COVERED"
for side in compact probe; do
    cp -a "$work/stock" "$work/$side"
    if test "$side" = compact; then
        git -C "$work/compact" apply --whitespace=error "$in/compact.patch"
    else
        apply_combined "$work/probe" probe
    fi
done
for side in stock compact probe; do
    (
        export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
        if test "$side" != stock; then
            go test -count=1 regexp/...
            go vet regexp/...
            for testfile in "$GOROOT/src/regexp/"*_test.go; do
                test -f "$work/stock/src/regexp/${testfile##*/}" || rm "$testfile"
            done
        fi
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
for i in {1..12}; do
    case $((i%6)) in
        1) order="stock compact probe" ;;
        2) order="probe compact stock" ;;
        3) order="compact probe stock" ;;
        4) order="stock probe compact" ;;
        5) order="probe stock compact" ;;
        0) order="compact stock probe" ;;
    esac
    for side in $order; do
        for suite in std scan outside end; do
            echo "round $i" >> "$out/$side.$suite"
            "$work/$side.$suite" -test.run='^$' -test.bench=. -test.benchtime=80ms -test.benchmem >> "$out/$side.$suite"
        done
    done
    echo "completed round $i"
done
