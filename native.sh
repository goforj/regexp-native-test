#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
repo=$PWD
in=$repo/inputs
out=$repo/results
work=${RUNNER_TEMP:?}/study
mkdir -p "$work" "$out"
export GREP_NAME='Regexp benchmark' GREP_EMAIL='regexp@example.invalid' GREP_INPUT="$work/input"
exec > >(tee "$out/$1.log") 2>&1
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
    fetch "$work/stock" golang/go "$(cat "$in/revision.txt")"
    git -C "$work/stock" rev-parse HEAD
    (cd "$work/stock/src" && ./make.bash)
    cp -a "$work/stock" "$work/standalone"
    git -C "$work/stock" apply "$in/benchmark.patch"
    git -C "$work/standalone" apply "$in/starts.patch"
    git -C "$work/standalone" apply "$in/entry.patch"
    git -C "$work/standalone" apply "$in/literal.patch"
    for p in stock standalone; do git -C "$work/$p" diff --check; done
}
build() (
    name=$1
    export GOROOT="$work/$name" PATH="$work/$name/bin:$PATH"
    go version
    test "$(go env GOARCH)" = "$TARGET"
    test "$(go env GOHOSTARCH)" = "$TARGET"
    cd "$GOROOT/src/regexp"
    go test -count=1 regexp/...
    go run "$in/main.go" >"$out/$name.digest"
    cmp "$in/stock.digest" "$out/$name.digest"
    if test "$name" = standalone; then
        cp "$in/invariant_test.go" review_invariant_test.go
        go test -v -count=1 -run '^TestReview' regexp
        go vet regexp/...
        go test -race -count=1 regexp/...
        go test -count=1 -gcflags=all=-d=checkptr=2 -run '^Test(BacktrackStart|Review)' regexp
        rm review_invariant_test.go
        cp exec_test.go "$work/patched-tests.go"
        cp "$work/stock/src/regexp/exec_test.go" exec_test.go
    fi
    cmp "$work/stock/src/regexp/exec_test.go" exec_test.go
    go test -c -o "$work/$name.regexp" regexp
    (cd "$work/grep" && go test -mod=readonly -c -o "$work/$name.grep" .)
    "$work/$name.grep" -test.run='^TestResults$' -test.cpu=1 -test.v >"$out/$name-grep.log"
    grep '^results ' "$out/$name-grep.log" >"$out/$name-grep.digest"
    cmp "$in/expected.digest" "$out/$name-grep.digest"
    for group in bench source; do
        go test -c -o "$work/$name.$group" "$in/${group}_test.go"
        "$work/$name.$group" -test.run='^Test(Searches|Source)$' -test.cpu=1 -test.v >"$out/$name-$group.log"
        grep '^result ' "$out/$name-$group.log" >"$out/$name-$group.digest"
        cmp "$out/stock-$group.digest" "$out/$name-$group.digest"
    done
    go tool nm "$work/$name.bench" >"$work/$name.symbols"
    case "$name" in
        stock) if grep -Fq ' T regexp.startMask' "$work/$name.symbols"; then exit 1; fi ;;
        standalone) grep ' T regexp\.startMask$' "$work/$name.symbols" ;;
    esac
)
check() {
    fetch "$work/process" goforj/process f8ae1a65ffc3044235509e85984090c935f24c37
    mkdir -p "$work/grep" "$GREP_INPUT/Process"
    git -C "$work/process" archive HEAD | tar -xf - -C "$GREP_INPUT/Process"
    cp -R "$work/stock/src/internal/trace/traceviewer" "$GREP_INPUT/Viewer"
    cp "$in/grep_test.go" "$work/grep/"
    cp "$in/module.txt" "$work/grep/go.mod"
    cp "$in/checksums.txt" "$work/grep/go.sum"
    build stock
    build standalone
}
layouts() (
    for name in stock standalone; do
        export GOROOT="$work/$name"
        cd "$GOROOT"
        cmp "$work/stock/src/regexp/exec_test.go" src/regexp/exec_test.go
        if test "$name" = stock; then
            other=entry
            git apply "$in/entry.patch"
        else
            other=prior
            git apply -R --include=src/regexp/backtrack.go "$in/literal.patch"
        fi
        "$GOROOT/bin/go" test -count=1 regexp
        "$GOROOT/bin/go" run "$in/main.go" >"$out/$other.digest"
        cmp "$in/stock.digest" "$out/$other.digest"
        "$GOROOT/bin/go" test -c -o "$work/$other.regexp" regexp
        if test "$name" = stock; then
            git apply -R "$in/entry.patch"
        else
            git apply --include=src/regexp/backtrack.go "$in/literal.patch"
        fi
        for seed in 11 29 47; do
            "$GOROOT/bin/go" test -c -ldflags="-randlayout=$seed" -o "$work/$name.$seed" regexp
        done
    done
    cd "$repo"
    python3 layouts.py "$work" "$out"
)
case "$1" in
    layouts) layouts ;;
    bootstrap) bootstrap ;;
    check) check ;;
    focus|standard|documents) python3 measure.py "$1" "$work" "$out" ;;
    x86)
        export GOROOT="$work/standalone" PATH="$work/standalone/bin:$PATH"
        cp "$work/patched-tests.go" "$GOROOT/src/regexp/exec_test.go"
        export CGO_ENABLED=0 GOARCH=386
        go test -count=1 regexp/...
        go run "$in/main.go" >"$out/386.digest"
        cmp "$in/stock.digest" "$out/386.digest"
        ;;
    *) exit 2 ;;
esac
