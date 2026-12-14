#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=local GOFLAGS=
out="$PWD/results"
work="${RUNNER_TEMP:?}/count"
mkdir -p "$out" "$work"
exec > >(tee "$out/check.log") 2>&1
test "$(go env GOHOSTARCH)" = "$TARGET"
lscpu | grep -E 'Architecture:|Model name:|Vendor ID:'
echo "$GITHUB_SHA"
rev=$(cat inputs/revision.txt)
tree="$work/go"
git init -q "$tree"
git -C "$tree" fetch -q --depth=1 https://github.com/golang/go.git "$rev"
git -C "$tree" checkout -q --detach FETCH_HEAD
test "$(git -C "$tree" rev-parse HEAD)" = "$rev"
echo "$rev"
export GOROOT_BOOTSTRAP="$(go env GOROOT)"
(cd "$tree/src" && ./make.bash)
export GOROOT="$tree" PATH="$tree/bin:$PATH"
go version
cd compare
sha256sum *.patch *.go *.sh *.py
python3 -B linker.py "$work"
export BENCH_LINKER="$work/link"
sha256sum "$tree/src/cmd/link/internal/ld/"{main,data}.go "$work/"{main,data}.go
cp -a "$tree/src/regexp" "$work/base"
cp "$tree/src/go/build/deps_test.go" "$work/deps_test.go"
sides=(stock pick dual mask fold short reuse)
layouts=(default p0 p32)
base=0x600000
if test "$TARGET" = arm64; then
    layouts+=(p16 p48)
    base=0x200000
fi
for side in "${sides[@]}"; do
    echo "building $side"
    if test "$side" != stock; then
        mv "$tree/src/regexp" "$work/prior-$side"
        cp -a "$work/base" "$tree/src/regexp"
        cp "$work/deps_test.go" "$tree/src/go/build/deps_test.go"
        patch=dual
        if test "$side" = pick; then patch=pick; fi
        git -C "$tree" apply --whitespace=error "$PWD/$patch.patch"
        if test "$patch" != "$side"; then
            git -C "$tree" apply --whitespace=error "$PWD/$side.patch"
        fi
    fi
    (cd "$tree/src" && sha256sum regexp/*.go regexp/syntax/*.go go/build/deps_test.go $(find regexp -maxdepth 1 -name '*.s' -print | sort)) > "$out/$side.source"
    cp membership_test.go "$tree/src/regexp/syntax/"
    go test -count=1 -v -run='^TestWordDomain$' regexp/syntax
    go test -count=1 regexp/syntax
    mkdir -p "$work/tests/$side"
    mv "$tree/src/regexp/syntax/"*_test.go "$work/tests/$side/"
    cp "$work/base/syntax/"*_test.go "$tree/src/regexp/syntax/"
    cp used_test.go words_test.go "$tree/src/regexp/syntax/"
    (cd "$tree/src" && sha256sum regexp/syntax/*_test.go) > "$out/$side.tests"
    cmp "$out/stock.tests" "$out/$side.tests"
    for layout in "${layouts[@]}"; do
        opts=()
        if test "$layout" != default; then
            addr=$((base+${layout#p}))
            opts=(-toolexec="bash $PWD/tool.sh" -ldflags="-testloopaddr=$addr")
        fi
        for spec in 'words:BenchmarkCountWords.func1' 'caller:BenchmarkCaller.func1' 'direct:countText'; do
            suite=${spec%:*}
            pkg="${suite}_test.go"
            if test "$suite" = words; then pkg=regexp/syntax; fi
            name="$side.$layout.$suite"
            go test -c "${opts[@]}" -o "$work/$name" "$pkg"
            go tool objdump -s "${spec#*:}$" "$work/$name" > "$out/$name.asm"
            test "$(grep -c '^TEXT ' "$out/$name.asm")" = 1
            if test "$layout" != default; then
                actual=$(awk 'NR==2 {print $2}' "$out/$name.asm")
                test "$((actual))" = "$addr"
            fi
        done
    done
done
export GOMAXPROCS=1
for i in {0..13}; do
    for ((m=0; m<${#layouts[@]}; m++)); do
        layout=${layouts[$(((i+m)%${#layouts[@]}))]}
        for j in {0..6}; do
            k=$(((i+j)%7))
            if ((i>=7)); then k=$(((i-j+7)%7)); fi
            side="${sides[k]}"
            {
                echo "round $i"
                filter='^Benchmark(CountWords|Caller|Direct)$'
                if test "$layout" = default; then filter='^Benchmark(CountWords|Caller|Direct|IsWordChar|Boundaries)$'; fi
                for suite in words caller direct; do
                    "$work/$side.$layout.$suite" -test.run='^$' -test.bench="$filter" -test.benchtime=35ms -test.benchmem
                done
            } >> "$out/$side.$layout.bench"
            echo "$i $layout $side" >> "$out/order"
        done
    done
    echo "completed round $i"
done
