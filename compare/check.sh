#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
repo=$PWD
in=$repo/compare
export out=$repo/results
export work=${RUNNER_TEMP:?}/study
mkdir -p "$work" "$out"
exec > >(tee "$out/check.log") 2>&1
fetch() {
    git init -q "$1"
    git -C "$1" fetch -q --depth=1 "https://github.com/$2.git" "$3"
    git -C "$1" checkout -q --detach FETCH_HEAD
    test "$(git -C "$1" rev-parse HEAD)" = "$3"
}
bootstrap() {
    uname -sm
    if test "$SYSTEM" = darwin; then
        test "$(uname -s)" = Darwin
        sysctl machdep.cpu.brand_string
        test "$(sysctl -n machdep.cpu.vendor)" = GenuineIntel
    else
        test "$(uname -s)" = Linux
        lscpu | grep -E 'Architecture:|^CPU\(s\):|Model name:|Vendor ID:|Hypervisor vendor:'
    fi
    echo "runner=$RUNNER_ARCH target=$TARGET commit=$GITHUB_SHA"
    case "$TARGET:$RUNNER_ARCH:$(uname -m)" in
        amd64:X64:x86_64|arm64:ARM64:aarch64) ;;
        *) exit 1 ;;
    esac
    go version
    test "$(go env GOHOSTARCH)" = "$TARGET"
    export GOROOT_BOOTSTRAP="$(go env GOROOT)"
    fetch "$work/stock" golang/go "$(cat "$repo/inputs/revision.txt")"
    git -C "$work/stock" rev-parse HEAD
    sha256sum "$in"/{iterator,late}.patch
    sha256sum "$work/stock/src/regexp/backtrack.go"
    (cd "$work/stock/src" && ./make.bash)
    cp -a "$work/stock" "$work/early"
    cp -a "$work/stock" "$work/candidate"
    git -C "$work/early" apply --whitespace=error "$in/iterator.patch"
    git -C "$work/candidate" apply --whitespace=error "$in/late.patch"
    if test "$SUITE" = standard; then
        cd "$in"
        for side in stock early candidate; do
            export GOROOT="$work/$side"
            if test "$side" != stock; then
                rm "$GOROOT/src/regexp/iterator_state_test.go"
            fi
            "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
            "$GOROOT/bin/go" test -c -o "$work/$side.test" ending_test.go
        done
        export GOMAXPROCS=1
        python3 standard_triple.py "$work" "$out/standard"
        python3 standard_report.py "$out/standard" | tee "$out/standard/report.txt"
        exit 0
    fi
}
bootstrap
cd "$in"
for side in stock early candidate; do
    export GOROOT="$work/$side"
    echo "testing $side"
    if test "$side" = candidate; then
        "$GOROOT/bin/go" test -count=1 -v -run '^TestIterator(State|Boundary|Isolation)$' regexp
        "$GOROOT/bin/go" test -count=1 regexp/... go/build
        "$GOROOT/bin/go" vet regexp/...
        "$GOROOT/bin/go" test -race -count=1 regexp/...
        "$GOROOT/bin/go" test -count=1 -gcflags=all=-d=checkptr=2 -run '^TestIterator(State|Boundary|Isolation)$' regexp
    fi
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt short.txt endings.txt finalrunes.txt iterators.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" build -o "$work/$side.warm" scan.go
done
(
    export GOROOT="$work/candidate"
    cp iterator_fuzz_test.go "$GOROOT/src/regexp/"
    cd "$GOROOT/src/regexp"
    "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzIteratorState$' -fuzztime=75s .
)
mkdir -p "$work/rust/src"
cp Cargo.lock "$work/rust/"
cp scan.rs "$work/rust/src/main.rs"
cat > "$work/rust/Cargo.toml" <<'EOF'
[package]
name = "benchmark"
version = "1.0.0"
edition = "2021"
[dependencies]
regex = "=1.13.2"
EOF
rustc -vV
cargo build --release --locked --manifest-path "$work/rust/Cargo.toml"
cp "$work/rust/target/release/benchmark" "$work/rust.warm"
export GOMAXPROCS=1
python3 iterator.py "$work" "$out"
