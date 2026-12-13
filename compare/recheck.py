"""Recheck every initially slower case against stock in ten alternating pairs."""
import json,os,sys,subprocess,tempfile
from pathlib import Path
b,repo,dest=map(Path,sys.argv[1:])
base=repo/'benchmarks/haystacks'
os.environ['GOMAXPROCS']='1'
text=(base/'sherlock.txt').read_bytes()
data=[
    (['name-whitespace', 'Sherlock\\s+Holmes'],text),(['name-alt1', 'Sherlock|Street'],text),
    (['anchored-literal-short-non-match', '^zbc(d|e)'],b'abcdefghijklmnopqrstuvwxyz'),
    (['reallyhard0-32', '[ -~]*ABCDEFGHIJKLMNOPQRSTUVWXYZ.*'],(base/'imported/rsc/32.txt').read_bytes().strip()+b'ABCDEFGHIJKLMNOPQRSTUVWXYZ'),
    (['10-bounded-repeat/capitals', '(?:[A-Z][a-z]+\\s*){10,100}'],(base/'rust-src-tools-3b0d4813.txt').read_bytes()),
    (['fixed-length/too-small-ascii', '\\w{10,}'],b'abcdef'),
    (['prefilter/literal-english', 'Sherlock Holmes'],(base/'opensubtitles/en-huge.txt').read_bytes()),
    (['reverse-inner/no-quadratic-backward', '[A-Z].*bcdefghijklmnopq[a-z]+'],b'bcdefghijklmnopq'*500),(['reverse-inner/no-quadratic-forward', '.efghijklmnopq[a-z]+[A-Z]'],b'bcdefghijklmnopq'*500)]
with tempfile.TemporaryDirectory() as tmp, (dest/'recheck.jsonl').open('w') as out:
    folder=Path(tmp)
    for case,payload in data:
        name,expr=case[:2]
        (folder/'data').write_bytes(payload)
        (folder/'regex').write_text(expr+'\n')
        def run(e,mode):
            return subprocess.check_output([b/(e+'.warm'),folder/'data',folder/'regex',mode])
        order=['stock','trial']
        offsets=run('stock','verify')
        assert offsets==run('trial','verify')
        for j in range(10):
            for e in order:
                v=list(map(int,run(e,'time').split()))
                assert v[1]==len(offsets.splitlines()) and v[3]>=100000000
                print(json.dumps([name,j,e,v]),file=out,flush=True)
            order.reverse()
        print(name,flush=True)
