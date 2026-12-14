"""Recheck the sparse literal losses, their dense controls and parser allocation costs."""
from pathlib import Path
import subprocess as sp,hashlib,os,json
work,out=[Path(os.environ[k]) for k in ('work','out')]
data=work/'rebar/benchmarks/haystacks'
terms='author|build|cache|debug|error|field|group|header|index|join|key|load|merge|node|output|parser|query'.split('|')
sample='the quick brown fox ran past the station and then went home. '*1024
cases=[]
cases.extend([
    ('common-tail','abcdefgh',(b'-'*1000+b'abcdefgX'+b'h'*900)*70+b'abcdefgh'),
    ('same-edge','aaaaaa',(b'_'*1000+b'aaaaaX')*100+b'aaaaaa'),
    ('late-pair','a+b+',b'x'*524288+b'aaaabbbb'),
    ('missing-byte','a+[0-9]+',b'x'*524288),
    ('adjacent','a+[0-9]+',b'abcd'*60000+b'aaa345'),
    ('unicode-word',r'\bhello\b',('世界hello, hellox 👤 '*5000).encode())
])
cases.extend([
    ('early-shift','abac',(b'-'*580+b'abax'+b'c'*800)*128+b'abac'),
    ('common-probe','abXYc',(b'-'*700+b'abXY!'+b'c'*2500)*120),
    ('late-rare','abcdefg',(b'-'*640+b'abcXefg')*340+b'abcdefg'),
    ('same-end','abca',(b'-'*1024+b'abc!')*220+b'abca'),
    ('near-mixed','abcz',(b'-'*760+b'abccabcb'+b'aaaaz')*280+b'abcz'),
    ('two-byte','ab',b'c'*524287+b'a'),
    ('lead-late','a+b+',b'c'*524287+b'a'),
    ('interior','abXYc',(b'-'*640+b'abXzcabXzc')*256+b'abXYc'),
    ('unicode-tail','ab界',(b'-'*768+b'ab!')*260+'ab界'.encode()),
])
cases.extend([
    ('alphabet-only','[ab]+abc|[ab]+aaa',b'c'*260000),
    ('long-absence','[ab]+abc|[ab]+aaa',b'!'*260000),
    ('dense-inside','[ab]+aaa|[ab]+abc',b'aaaa!'*8192),
    ('near-start','[ab]+aaa|[ab]+abc',b'aaaab'+b'!'*50000),
    ('dense-ends','[ab]+xyz|[ab]+abc',b'aabc'*8192),
    ('late-suffix','[ab]+abc|[ab]+aaa',b'!'*160+b'b'*260000+b'abc'),
    ('alias-word',r'\b[a-zA-Z0-9_]+\b',('ŧŁſ_49ήabc߿,Ůźfoo界'.encode()+b'\xff')*8192),
])
sides=['stock','proposed','trim','candidate']
def run(side,name,mode):
    return sp.check_output([work/(side+'.warm'),work/name,work/(name+'.expr'),mode],timeout=40)
def digest(b):return hashlib.sha256(b).hexdigest()
inputs=[]
for name,expr,b in cases:
    (work/name).write_bytes(b)
    (work/(name+'.expr')).write_text(expr+'\n')
    results=[run(side,name,'verify') for side in sides]
    assert len(set(results))==1,name
    inputs.append([name,expr,len(b),digest(b),len(results[0].splitlines()),digest(results[0])])
(out/'cases.json').write_text(json.dumps(inputs,indent=2)+'\n')
with (out/'warm.jsonl').open('w') as f:
    for i in range(12):
        k=i%4
        order=sides[k:]+sides[:k]
        if i//4%2:order=order[::-1]
        for name,expr,b in cases:
            for side in order:
                key,n,total,ns,count=map(int,run(side,name,'time').split())
                assert ns>=100000000 and count>0
                print(json.dumps([i,side,name,n,total,ns,count]),file=f,flush=True)
        print('completed added scans',i+1,flush=True)
