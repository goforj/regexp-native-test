#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/class-literal"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
test "$(go env GOHOSTARCH)" = "$TARGET"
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
sha256sum compare/* .github/workflows/compare.yml
source_hashes() {
    (cd "$1/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort))
}
source_hashes "$work/go" > "$out/stock.source"
cp -a "$work/go/src/regexp" "$work/original"
cp "$work/go/src/go/build/deps_test.go" "$work/original-deps"
git -C "$work/go" apply --whitespace=error "$PWD/compare/selected-full.patch"
git -C "$work/go" apply --reverse --check "$PWD/compare/selected-full.patch"
git -C "$work/go" diff --check
source_hashes "$work/go" > "$out/selected.source"
(cd "$work/go/src" && bash all.bash)
(
    export GOROOT="$work/go" PATH="$work/go/bin:$PATH"
    go version
    echo "Checking portable regexp"
    GOEXPERIMENT=nosimdstable go test -count=1 regexp/...
    echo "Checking regexp under race detector"
    go test -race -count=1 regexp/...
)
# Use the same toolchain for both builds and exactly the stock benchmark sources.
cp -a "$work/go" "$work/stock"
mv "$work/stock/src/regexp" "$work/patched"
mv "$work/original" "$work/stock/src/regexp"
cp "$work/original-deps" "$work/stock/src/go/build/deps_test.go"
source_hashes "$work/stock" | cmp "$out/stock.source" -
source_hashes "$work/go" | cmp "$out/selected.source" -
for side in stock selected; do
    (
        tree="$work/stock"
        if test "$side" = selected; then
            tree="$work/go"
            for pkg in regexp regexp/syntax; do
                mkdir -p "$work/tests/$pkg"
                mv "$tree/src/$pkg/"*_test.go "$work/tests/$pkg/"
                cp "$work/stock/src/$pkg/"*_test.go "$tree/src/$pkg/"
            done
        fi
        export GOROOT="$tree" PATH="$tree/bin:$PATH"
        test "$(go env GOROOT)" = "$tree"
        (cd "$tree/src" && sha256sum regexp/*_test.go regexp/syntax/*_test.go) > "$out/$side.tests"
        cmp "$out/stock.tests" "$out/$side.tests"
        go test -c -o "$work/$side.regexp" regexp
        go test -c -o "$work/$side.syntax" regexp/syntax
    )
done
export GOMAXPROCS=1
for round in {1..12}; do
    sides=(stock selected)
    if ((round % 2 == 0)); then sides=(selected stock); fi
    for side in "${sides[@]}"; do
        tree="$work/stock"
        if test "$side" = selected; then tree="$work/go"; fi
        for pkg in regexp regexp/syntax; do
            name="${pkg##*/}"
            echo "Round $round $side $pkg"
            (cd "$tree/src/$pkg" && GOROOT="$tree" "$work/$side.$name" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=80ms) >> "$out/$side.$name"
        done
    done
done
echo "Paired benchmarks complete"
