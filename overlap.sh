#!/usr/bin/env bash
set -euo pipefail
repo=$PWD
dest=$repo/results
work=${RUNNER_TEMP:?}/compare
mkdir -p "$dest" "$work"
exec > >(tee "$dest/check.log") 2>&1
uname -sm
go version
echo "$GITHUB_SHA"
case "$(uname -sm):$(go env GOHOSTARCH)" in
    "Darwin x86_64:amd64") sysctl machdep.cpu.brand_string ;;
    "Linux x86_64:amd64"|"Linux aarch64:arm64") lscpu | grep -E '^Model name:|^Vendor ID:' ;;
    "Darwin arm64:arm64") sysctl machdep.cpu.brand_string ;;
    *) exit 1 ;;
esac
test "$(go env GOVERSION)" = go1.27.0
root="$(go env GOROOT)"
for side in stock nfa; do
    cp -R "$root" "$work/$side"
    (
        cd -P "$work/$side"
        export GOROOT="$PWD" PATH="$PWD/bin:$PATH"
        if test "$side" = stock; then
            git apply --include=src/regexp/find_test.go "$repo/inputs/nfa.patch"
        else
            git apply "$repo/inputs/nfa.patch"
        fi
        cmp "$work/stock/src/regexp/find_test.go" src/regexp/find_test.go
        go test -count=1 regexp/...
        go run "$repo/inputs/main.go" >"$dest/$side.digest"
        cmp "$repo/inputs/stock.digest" "$dest/$side.digest"
        go build -o "$work/$side.positions" "$repo/inputs/positions.go"
        "$work/$side.positions" >"$dest/$side.positions"
        grep 'length 4096 start 1044480 end 1048576' "$dest/$side.positions"
        cmp "$dest/stock.positions" "$dest/$side.positions"
        go test -c -o "$work/$side.regexp" regexp
        for kind in literal overlap; do
            go test -c -o "$work/$side.$kind" "$repo/inputs/${kind}_test.go"
        done
        if test "$side" = nfa; then
            cp "$repo/inputs/"{machine,invariant}_test.go src/regexp/
            go test -v -run '^Test(Review|MachineLiteral)' -count=1 regexp
            go vet regexp/...
            go test -race -count=1 regexp/...
        fi
    )
done
python3 overlap.py "$work" "$dest"
