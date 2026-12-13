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
apply_combined() {
    git -C "$1" apply --whitespace=error "$in/candidate.patch"
    git -C "$1" apply --whitespace=error "$in/backtrack.patch"
    git -C "$1" apply --whitespace=error "$in/increment.patch"
    git -C "$1" apply --whitespace=error "$in/rune.patch"
    git -C "$1" apply --whitespace=error "$in/narrow.patch"
    if test "$2" = probe; then
        git -C "$1" apply --whitespace=error "$in/prefix.patch"
    fi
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
    sha256sum "$in"/{candidate,backtrack,prefix-only,increment,rune,narrow,prefix}.patch
    sha256sum "$work/stock/src/regexp/backtrack.go"
    (cd "$work/stock/src" && ./make.bash)
    for side in single trial probe; do
        cp -a "$work/stock" "$work/$side"
        if test "$side" = single; then
            git -C "$work/$side" apply --whitespace=error "$in/prefix-only.patch"
        else
            apply_combined "$work/$side" "$side"
        fi
    done
    if test "$SUITE" = standard; then
        mv "$work/probe" "$work/candidate"
        # Keep the stock benchmark inventory and avoid linking experimental tests.
        for side in single trial candidate; do
          for testfile in "$work/$side/src/regexp/"*_test.go; do
            test -f "$work/stock/src/regexp/${testfile##*/}" || rm "$testfile"
          done
        done
        cd "$in"
        for side in stock single trial candidate; do
            export GOROOT="$work/$side"
            "$GOROOT/bin/go" test -c -o "$work/$side.regexp" regexp
            "$GOROOT/bin/go" test -c -o "$work/$side.test" ending_test.go
        done
        export GOMAXPROCS=1
        python3 prefix_standard.py "$work" "$out/standard"
        python3 standard_report.py "$out/standard" | tee "$out/standard/report.txt"
        exit 0
    fi

}
bootstrap
cd "$in"
for side in stock single trial probe; do
    export GOROOT="$work/$side"
    echo "testing $side"
    if test "$side" = single || test "$side" = probe; then
        "$GOROOT/bin/go" test -count=1 -v -run '^TestPrefixProbe.*$' regexp
        "$GOROOT/bin/go" test -count=1 regexp/... go/build
        "$GOROOT/bin/go" vet regexp/...
        "$GOROOT/bin/go" test -race -count=1 regexp/...
        "$GOROOT/bin/go" test -count=1 -gcflags=all=-d=checkptr=2 -run '^TestPrefixProbe.*$' regexp
    fi
    "$GOROOT/bin/go" build -o "$work/$side.cross" cross.go
    "$work/$side.cross" patterns.txt extra.txt gaps.txt short.txt endings.txt finalrunes.txt vector.txt prefix.txt > "$out/$side.cross"
    cmp "$out/stock.cross" "$out/$side.cross"
    "$GOROOT/bin/go" build -o "$work/$side.warm" scan.go
done
(
    export GOROOT="$work/single"
    cp prefix_fuzz_test.go "$GOROOT/src/regexp/"
    cd "$GOROOT/src/regexp"
    "$GOROOT/bin/go" test -count=1 -parallel=2 -run '^$' -fuzz '^FuzzPrefixProbe$' -fuzztime=75s .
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
mkdir "$out/source"
python3 prefix_source.py "$work" "$work" "$out/source"
python3 prefix_cases.py "$work" "$out"
