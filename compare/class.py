"""Verify match spans and compare required character classes in rotated order."""
from pathlib import Path
import hashlib,json,subprocess,sys
work,repo,out=map(Path,sys.argv[1:])
doc=(repo/'benchmarks/haystacks/imported/leipzig-3200.txt').read_bytes()
assert hashlib.sha256(doc).hexdigest()=='f2aa28234e7a8212c9e009fa9c67d1960d2d063d076765de46b0faed5fe44ad8'
rows=[
    ('literal-control',r'[a-q][^u-z]{80}x',doc),
    ('unicode-ending',r'[a-q][^u-z]{80}[x\x{E0}-\x{FF}]',doc),
    ('digits',r'[A-Za-z]{5,16}[0-9]',doc[:1000000]),
    ('punctuation',r'[a-z]{3,30}[.,!?]',doc[:1000000]),
    ('common',r'[a-z]{3,30}[aeiou]',doc[:1000000]),
    ('unicode',r'[a-z]{3,30}[éß]',doc[:1000000]),
    ('dense-fail',r'[a-z]{16}[xy]',b'xy!'*16000),
    ('absent',r'[a-z]{16}[xy]',b'abcdefghijkl'*4000),
    ('adjacent',r'[a-z]{16}[xy]',b'aaabxxxy'*6000),
    ('short',r'[a-z]{16}[xy]',b'abcdefghijklmnopx')]
engines=['stock','trial','probe','rust']
def run(e,mode):
    return subprocess.check_output([work/(e+'.warm'),work/'input',work/'pattern',mode],timeout=180)
with (out/'measure.jsonl').open('w') as log:
    for i,(name,pattern,text) in enumerate(rows):
        (work/'input').write_bytes(text)
        (work/'pattern').write_text(pattern+'\n')
        reference=run('stock','verify')
        for e in engines[1:]:
            assert reference==run(e,'verify'),(name,e)
        counts=[len(reference.splitlines()),sum(int(b)-int(a) for _,a,b in (line.split() for line in reference.splitlines()))]
        print(name,len(text),*counts,hashlib.sha256(reference).hexdigest(),flush=True)
        for j in range(4):
            k=(i+j)%4
            for e in engines[k:]+engines[:k]:
                row=list(map(int,run(e,'time').split()))
                assert row[1:3]==counts and row[3]>=100000000 and row[4]>0
                print(json.dumps([name,j,e,row]),file=log,flush=True)
