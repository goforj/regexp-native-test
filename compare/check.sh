#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/iterator-shapes"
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
(cd "$work/go/src" && ./make.bash)
export GOROOT="$work/go" PATH="$work/go/bin:$PATH"
go version
cd compare
sha256sum *.patch *.sh *.go *.py *.txt
sides=(stock move sized base call current helper merged)
for side in "${sides[@]}"; do
    tree="$work/$side"
    cp -a "$work/go" "$tree"
    export GOROOT="$tree" PATH="$tree/bin:$PATH"
    test "$(go env GOROOT)" = "$tree"
    echo "checking $side"
    case "$side" in
        stock) patches=() ;;
        move|sized) patches=("$side") ;;
        base) patches=(baseline) ;;
        call) patches=(baseline call) ;;
        current) patches=(current) ;;
        helper|merged) patches=(current "$side") ;;
    esac
    for patch in "${patches[@]}"; do
        git -C "$tree" apply --whitespace=error "$PWD/$patch.patch"
    done
    (cd "$tree/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort)) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    go run cross.go padding.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    go build -o "$work/$side.warm" scan.go
    go test -c -o "$work/$side.bench" measure_test.go
    if test "$side" = move || test "$side" = sized || test "$side" = merged; then
        go test -race -count=1 -run '^TestIterator' regexp
        if test "$TARGET" = amd64; then
            GOARCH=386 go test -count=1 regexp/...
        fi
    fi
done
export GOMAXPROCS=1
python3 -B run.py "$work" "$out"
