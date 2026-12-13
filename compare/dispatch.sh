# Measure all stock benchmarks with identical test files on every side.
fetch "$work/doc" mariomka/regex-benchmark 6865dd9b1e7323084fc32d67dea2fafaac8a8b2f
fetch "$work/rebar" BurntSushi/rebar 463d00f31887e84c38467805b9e3122c314b9521
export SOURCE="$work/stock" CORPUS="$work/doc/input-text.txt"
export RUSTSRC="$work/rebar/benchmarks/haystacks/rust-src-tools-3b0d4813.txt" COVERED="$work/covered.txt"
(cd "$SOURCE/src/net/http" && GOROOT="$SOURCE" "$SOURCE/bin/go" tool cover -mode=set server.go) > "$work/full.txt"
tail -n +2 "$work/full.txt" > "$COVERED"
for side in standalone split; do
    cp -a "$work/stock" "$work/$side"
    git -C "$work/$side" apply --whitespace=error "$in/$side.patch"
done
for side in stock standalone split; do
    (
        export GOROOT="$work/$side" PATH="$work/$side/bin:$PATH"
        if test "$side" != stock; then
            cp "$repo/separator/"{oracle,exhaustive}_test.go "$GOROOT/src/regexp/"
            go test -count=1 regexp/...
            go test -count=1 -race -run '^Test(Class|InitialClass|SharedSeparator)' regexp
            go vet regexp/...
            mv "$GOROOT/src/regexp/"{oracle,exhaustive,class}_test.go "$work/$side/"
        fi
        for seed in 0 11 29 47 73; do
            flags=()
            if test "$seed" != 0; then flags+=("-ldflags=-randlayout=$seed"); fi
            for suite in std scan end outside; do
                case $suite in
                    std) src=regexp ;;
                    scan) src=scan_test.go ;;
                    end) src=ending_test.go ;;
                    outside) src=outside_test.go ;;
                esac
                go test -c "${flags[@]}" -o "$work/$side-$seed.$suite" "$src"
            done
        done
        go tool objdump -s '^regexp\.\(\*machine\)\.(match|matchRunes)$' "$work/$side-0.std" > "$out/$side.asm"
        go build -o "$work/$side.cross" cross.go
        "$work/$side.cross" patterns.txt extra.txt gaps.txt > "$out/$side.cross"
        cmp "$out/stock.cross" "$out/$side.cross"
        "$work/$side-0.scan" -test.run=TestDigest -test.cpu=1 > "$out/$side.digest"
        cmp expected.digest "$out/$side.digest"
        "$work/$side-0.outside" -test.run=TestCheck > "$out/$side.outside.digest"
        cmp "$out/stock.outside.digest" "$out/$side.outside.digest"
    )
done
export GOMAXPROCS=1
for i in {1..6}; do
    case $((i%6)) in
        1) order="stock standalone split" ;;
        2) order="split standalone stock" ;;
        3) order="standalone split stock" ;;
        4) order="stock split standalone" ;;
        5) order="split stock standalone" ;;
        0) order="standalone stock split" ;;
    esac
    for seed in 0 11 29 47 73; do
        for side in $order; do
            for suite in std scan outside end; do
                echo "round $i" >> "$out/$side-$seed.$suite"
                "$work/$side-$seed.$suite" -test.run='^$' -test.bench=. -test.benchtime=45ms -test.benchmem >> "$out/$side-$seed.$suite"
            done
        done
    done
    echo "completed round $i"
done
