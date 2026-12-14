"""Recheck the sparse literal losses, their dense controls and parser allocation costs."""
from pathlib import Path
import subprocess as sp,hashlib,os,json
work,out=[Path(os.environ[k]) for k in ('work','out')]
data=work/'rebar/benchmarks/haystacks'
terms='author|build|cache|debug|error|field|group|header|index|join|key|load|merge|node|output|parser|query'.split('|')
sample='the quick brown fox ran past the station and then went home. '*1024
cases=[
    ('sherlock','zqj',(data/'sherlock.txt').read_bytes()),
    ('english','Sherlock Holmes',(data/'opensubtitles/en-huge.txt').read_bytes()),
    ('rare','ZQZQZQZQZQ',(data/'rust-src-tools-3b0d4813.txt').read_bytes()),
    ('mixed','文件编号',('文档内容是什么？'*20000+'文件编号').encode()),
    ('dense','abccd',b'abccx '*((1<<18)//6)),
    ('same-first','|'.join('prefix'+x for x in terms),(sample+'prefixload').encode()),
    ('nested','(a+)*[b-z]',b'a'*25),
    ('isolated','abbc',(b'-'*1000+b'abbxabbx')*512+b'abbc'),
    ('clustered','abbc',(b'-'*1000+b'abbx'*20)*512+b'abbc'),
    ('transition','abc',(b'abd'*2+b'c'*250+b'abcd'+b'a'*30)*200),
    ('dense-then-sparse','abcd',b'abcx'*40+b'-'*1000000+b'abcd'),
]
sides=['stock','fused','clusters','steady']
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
        print('completed scans',i+1,flush=True)
controls=['stock','fused','clusters','batching']
for i in range(12):
    k=i%4
    order=controls[k:]+controls[:k]
    if i//4%2:order=order[::-1]
    for side in order:
        with (out/(side+'.bench')).open('ab') as f:
            for suite,pattern in [('std','^Benchmark(Compile|Find|FindString|FindSubmatch|FindStringSubmatch)$'),('syntax','.'),('scan','^BenchmarkBuild$'),('gap','^BenchmarkGaps$/.*/^compile$')]:
                sp.run([work/(side+'.'+suite),'-test.run=^$','-test.bench='+pattern,'-test.benchtime=80ms','-test.benchmem'],stdout=f,check=True)
    print('completed controls',i+1,flush=True)
