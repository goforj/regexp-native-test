# Isolate pool warmup from the cost of a subsequent IP search.
export GOROOT="$work/stock" SOURCE="$work/stock" CORPUS="$doc/input-text.txt" GOMAXPROCS=1
mkdir -p "$work/isolated/src/regexp"
cp "$GOROOT/src/regexp/exec.go" "$work/isolated/src/regexp/"
(cd "$work/isolated" && git apply --whitespace=error "$in/standalone.patch")
python3 - "$work" <<'PY'
from pathlib import Path
import sys, json
w = Path(sys.argv[1])
src = 'src/regexp/exec.go'
(w/'isolated.json').write_text(json.dumps({'Replace': {str(w/'stock'/src): str(w/'isolated'/src)}}))
PY
sha256sum standalone.patch
"$GOROOT/bin/go" test -c -o "$work/stock.alloc" scan_test.go
"$GOROOT/bin/go" test -c -overlay="$work/isolated.json" -o "$work/isolated.alloc" scan_test.go
for side in stock isolated; do
    for size in 1x 5x; do
        for names in 'IP' '(Email|URI|IP)'; do
            echo "$size $names" >> "$out/$side.alloc"
            "$work/$side.alloc" -test.run='^$' -test.bench="^BenchmarkScan$/^${names}$" \
                -test.benchtime="$size" -test.benchmem -test.count=2 >> "$out/$side.alloc"
        done
    done
done
