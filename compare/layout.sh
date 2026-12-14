#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/entry"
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
sha256sum *.patch *.sh *.go *.py
export out work
original="$GOROOT"
sides=(stock first refined exact limit bits)
layouts=(default aligned seed13 seed17)
for side in "${sides[@]}"; do
    export GOROOT="$work/$side"
    cp -a "$original" "$GOROOT"
    test "$(go env GOROOT)" = "$GOROOT"
    echo "testing $side"
    if test "$side" != stock; then
        git -C "$GOROOT" apply --whitespace=error "$PWD/first-full.patch"
        if test "$side" != first; then
            git -C "$GOROOT" apply --whitespace=error "$PWD/entry.patch"
            if test "$side" != refined; then
                git -C "$GOROOT" apply --whitespace=error "$PWD/$side.patch"
            fi
        fi
    fi
    (cd "$GOROOT/src" && sha256sum regexp/*.go regexp/*.s regexp/syntax/*.go go/build/deps_test.go 2>/dev/null || test "$side" = stock) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    if test "$side" != stock; then
        go test -v -count=1 -run '^Test(WordMembership|AssertionPairs|BacktrackPrefix|SingleByteParse)$' regexp/...
    fi
    if test "$side" = refined; then
        go test -race -count=1 regexp/...
        GOEXPERIMENT=nosimdstable go test -count=1 regexp/...
    fi
    for case in programs differential captures; do
        go run "$case.go" >> "$out/$side.digests"
    done
    cmp "$out/stock.digests" "$out/$side.digests"
    for pkg in regexp regexp/syntax; do
        mkdir -p "$work/tests/$side/$pkg"
        mv "$GOROOT/src/$pkg/"*_test.go "$work/tests/$side/$pkg/"
        cp "$original/src/$pkg/"*_test.go "$GOROOT/src/$pkg/"
    done
    cp used_test.go words_test.go "$GOROOT/src/regexp/syntax/"
    (cd "$GOROOT/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
    mkdir -p "$work/$side-bin"
    bin="$work/$side-bin"
    case "$side" in
        stock|first|refined)
            go test -c -o "$bin/std" regexp
            go test -c -o "$bin/parse" parse_test.go
            go test -c -o "$bin/more" cases_test.go consumer_test.go prefix_test.go dot_test.go quote_test.go
            go build -o "$work/$side.warm" scan.go ;;
        *) go test -c -o "$bin/more" cases_test.go consumer_test.go ;;
    esac
    for layout in "${layouts[@]}"; do
        case "$layout" in
            default) flags='' ;;
            aligned) flags=-funcalign=64 ;;
            seed*) flags="-randlayout=${layout#seed}" ;;
        esac
        go test -c -ldflags="$flags" -o "$bin/$layout-words" regexp/syntax
        go test -c -ldflags="$flags" -o "$bin/$layout-caller" caller_test.go
        go test -c -ldflags="$flags" -o "$bin/$layout-direct" direct_test.go
        for spec in 'words:BenchmarkCountWords.func1' 'caller:BenchmarkCaller.func1' 'direct:countText'; do
            file="$out/$side.$layout.${spec%:*}.asm"
            go tool objdump -s "${spec#*:}$" "$bin/$layout-${spec%:*}" > "$file"
            grep -q '^TEXT ' "$file"
        done
    done
done
export GOMAXPROCS=1
# Report all default builds, with layout controls in separate files.
for i in {0..11}; do
    for j in {0..5}; do
        k=$(((i+j)%6))
        if ((i/6%2)); then k=$(((i-j+6)%6)); fi
        side="${sides[k]}"
        bin="$work/$side-bin"
        {
            echo "round $i"
            case "$side" in
                stock|first|refined)
                    "$bin/std" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=40ms
                    "$bin/parse" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=40ms ;;
            esac
            "$bin/more" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=40ms
            "$bin/default-words" -test.run='^$' -test.bench='^Benchmark(IsWordChar|Boundaries)$' -test.benchmem -test.benchtime=40ms
        } >> "$out/$side.controls"
        for l in {0..3}; do
            layout="${layouts[(i+l)%4]}"
            {
                echo "round $i"
                for suite in words caller direct; do
                    "$bin/$layout-$suite" -test.run='^$' -test.bench='^Benchmark(CountWords|Caller|Direct)$' -test.benchmem -test.benchtime=28ms
                done
            } >> "$out/$side.$layout"
        done
    done
    echo "completed round $i"
done
python3 -B scans.py
