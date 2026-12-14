#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/placement"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
if test "$TARGET" != 386; then test "$(go env GOHOSTARCH)" = "$TARGET"; fi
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
export GOARCH="$TARGET"
if test "$TARGET" = 386; then export CGO_ENABLED=0; fi
go env GOARCH
cd compare
sha256sum *.patch *.sh *.go
sides=(stock priority direct duo write merged)
layouts=(default aligned {1..12})
for side in "${sides[@]}"; do
    tree="$work/$side"
    cp -a "$work/go" "$tree"
    export GOROOT="$tree" PATH="$tree/bin:$PATH"
    test "$(go env GOROOT)" = "$tree"
    echo "checking $side"
    apply_patch() {
        git -C "$tree" apply --whitespace=error "$PWD/$1.patch"
        git -C "$tree" apply --reverse --check "$PWD/$1.patch"
    }
    case "$side" in
        priority) apply_patch priority ;;
        merged) apply_patch priority; apply_patch merge ;;
        stock) ;;
        *) apply_patch "$side" ;;
    esac
    (cd "$tree/src" && sha256sum regexp/regexp.go regexp/syntax/prog.go) > "$out/$side.source"
    if test "$side" != priority && test "$side" != merged; then
        cp escape_cases_test.go "$tree/src/regexp/quote_test.go"
    fi
    cp pairs_test.go "$tree/src/regexp/"
    cp membership_test.go "$tree/src/regexp/syntax/"
    go test -count=1 -v -run '^Test(QuoteMeta.*|WordDomain)$' regexp/...
    if test "$side" = merged || test "$side" = direct; then
        go test -count=1 regexp/...
        go vet regexp/...
    fi
    for pkg in regexp regexp/syntax; do
        mkdir -p "$work/tests/$side/$pkg"
        mv "$tree/src/$pkg/"*_test.go "$work/tests/$side/$pkg/"
        cp "$work/go/src/$pkg/"*_test.go "$tree/src/$pkg/"
    done
    (cd "$tree/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
    go test -c -o "$work/$side.std" regexp
    go test -c -o "$work/$side.extra" quote_test.go
    go tool objdump -s '^regexp.QuoteMeta$' "$work/$side.extra" > "$out/$side.quote.asm"
    grep -q '^TEXT ' "$out/$side.quote.asm"
    if test "$side" = stock || test "$side" = priority; then
        cp used_test.go words_test.go "$tree/src/regexp/syntax/"
        for layout in "${layouts[@]}"; do
            flags="-randlayout=$layout"
            case "$layout" in
                default) flags='' ;;
                aligned) flags=-funcalign=64 ;;
            esac
            key="$side.$layout"
            go test -c -ldflags="$flags" -o "$work/$key.words" regexp/syntax
            go tool objdump -s 'BenchmarkCountWords.func1$' "$work/$key.words" > "$out/$key.asm"
            grep -q '^TEXT ' "$out/$key.asm"
        done
    fi
done
export GOMAXPROCS=1
for i in {0..11}; do
    for j in {0..5}; do
        k=$(((i+j)%6))
        if ((i>=6)); then k=$(((i-j+6)%6)); fi
        side="${sides[k]}"
        {
            echo "round $i"
            for suite in std extra; do
                "$work/$side.$suite" -test.run='^$' -test.bench='^Benchmark(QuoteMeta|Escape)' -test.benchtime=45ms -test.benchmem
            done
        } >> "$out/$side.bench"
    done
    echo "quoting round $i"
done
for i in {0..7}; do
    for j in {0..13}; do
        layout="${layouts[$(((i*3+j)%14))]}"
        for k in 0 1; do
            side="${sides[$(((i+k)%2))]}"
            key="$side.$layout"
            {
                echo "round $i"
                "$work/$key.words" -test.run='^$' -test.bench='^BenchmarkCountWords$' -test.benchtime=25ms -test.benchmem
            } >> "$out/$key.words"
        done
    done
    echo "placement round $i"
done
