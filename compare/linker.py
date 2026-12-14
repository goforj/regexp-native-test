"""Build a test-only linker with a flag to control the measured loop address."""
from pathlib import Path
import json,subprocess as sp,sys
go=Path(sp.check_output(['go','env','GOROOT'],text=True).strip())
d=Path(sys.argv[1]).resolve()
src=go/'src/cmd/link/internal/ld'
main=src/'main.go'
data=src/'data.go'
s=main.read_text()
key='FlagFuncAlign '
assert s.count(key)>=1
i=s.index(key)
s=s[:i]+'''testLoopAddress = flag.Uint64("testloopaddr", 0, "place word-count test function at this address")
    '''+s[i:]
(d/'main.go').write_text(s)
s=data.read_text()
i=s.index('align := ldr.SymAlign(s)',s.index('func assignAddress('))
s=s[:i]+'''// The test changes only the address of a benchmark loop and the code after it.
    if *testLoopAddress != 0 {
        switch ldr.SymName(s) {
        case "regexp/syntax.BenchmarkCountWords.func1", "command-line-arguments_test.BenchmarkCaller.func1", "command-line-arguments_test.countText":
            if va > *testLoopAddress {
                Exitf("test address too low for %s", ldr.SymName(s))
            }
            va = *testLoopAddress
        }
    }

    '''+s[i:]
(d/'data.go').write_text(s)
mapping={str(p):str(d/p.name) for p in [main,data]}
sp.run(['gofmt','-w',*mapping.values()],check=True)
(d/'link.json').write_text(json.dumps({'Replace':mapping}))
sp.run(['go','build','-overlay='+str(d/'link.json'),'-o',d/'link','cmd/link'],check=True)
