#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
out="$PWD/results"
work="${RUNNER_TEMP:?}/lists"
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
sha256sum *.patch *.sh *.go *.py *.rs Cargo.*
rustc --version
cargo build --locked --release --target-dir "$work/rust"
cp "$work/rust/release/scan" "$work/rust.warm"
source="$GOROOT"
for side in stock candidate choices quote-only words four; do
    export GOROOT="$work/$side"
    cp -a "$source" "$GOROOT"
    test "$(go env GOROOT)" = "$GOROOT"
    echo "testing $side"
    case "$side" in
        stock) ;;
        candidate|choices)
            git -C "$GOROOT" apply --whitespace=error "$PWD/first-full.patch"
            if test "$side" = choices; then
                git -C "$GOROOT" apply --whitespace=error "$PWD/choices.patch"
            fi ;;
        *) git -C "$GOROOT" apply --whitespace=error "$PWD/$side.patch" ;;
    esac
    (cd "$GOROOT/src" && sha256sum regexp/*.go regexp/syntax/*.go) > "$out/$side.source"
    go test -count=1 regexp/...
    go vet regexp/...
    case "$side" in
        stock|candidate|choices)
            go build -o "$work/$side.warm" scan.go
            go test -c -o "$work/$side.compile" lists_test.go ;;
    esac
    case "$side" in
        choices)
            go test -race -count=1 -v -run '^Test(ListClass.*|UTF8List|ListLimits|LiteralList)$' regexp
            GODEBUG=cpu.all=off go test -count=1 -v -run '^Test(ListClass.*|UTF8List|ListLimits|LiteralList)$' regexp ;;
        candidate) ;;
        *)
            go test -c -o "$work/$side.escape" quote_test.go
            if test "$side" != stock; then
                go test -race -count=1 -v -run '^TestQuoteMeta.*' regexp
            fi ;;
    esac
done
export GOMAXPROCS=1
python3 -B lists.py "$work" "$PWD" "$out"
measure() {
    local suite=$1 rounds=$2
    shift 2
    local sides=("$@") n=$# i j k side
    for ((i=0;i<rounds;i++)); do
        for ((j=0;j<n;j++)); do
            k=$(((i/2+j)%n))
            if ((i%2)); then k=$(((i/2+n-1-j)%n)); fi
            side="${sides[k]}"
            "$work/$side.$suite" -test.run='^$' -test.bench=. -test.benchmem -test.benchtime=75ms >> "$out/$side.$suite"
        done
        echo "finished $suite $i"
    done
}
measure compile 12 stock candidate choices
measure escape 16 stock quote-only words four
