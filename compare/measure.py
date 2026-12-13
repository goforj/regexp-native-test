"""Measure the original programs and repeated span scans in alternating order."""
from pathlib import Path
import collections,hashlib,json,os,subprocess

work,doc,out=[Path(os.environ[k]) for k in ['work','doc','out']]
corpus=doc/'input-text.txt'
assert hashlib.sha256(corpus.read_bytes()).hexdigest()=='7b7f70c9ca999b2bede85b7ed8e37c9193edced196f4aed29651e37ef4f8e979'
os.environ['GOMAXPROCS']='1'
os.environ['CORPUS']=str(corpus)
engines=['stock','trial','rust']
def invoke(args):
    return subprocess.check_output(args,timeout=240)
for engine in engines:
    spans=invoke([work/(engine+'.warm'),corpus,'patterns.txt','verify'])
    hits=collections.Counter(int(x.split()[0]) for x in spans.splitlines())
    assert [hits[i] for i in range(3)]==[92,5301,5]
    assert hashlib.sha256(spans).hexdigest()=='f28e90dd33b013f38df4a8075c466b60b38cd967c68f3f88bfb367c4448ea31e'
    print(engine,'verified all 5398 spans',flush=True)
for side in engines[:2]:
    digest=invoke([work/(side+'.density'),'-test.run=TestOutput'])
    (out/(side+'.digest')).write_bytes(digest)
    assert digest==(out/'stock.digest').read_bytes()
    for tag in ['bench','std']:
        (out/(side+'.'+tag)).write_bytes(b'')
sums=None
with (out/'languages.jsonl').open('w') as log:
    for j in range(10):
        k=(j//2)%3
        seq=engines[k:]+engines[:k]
        if j%2:seq=seq[::-1]
        for name in seq:
            cold=invoke([work/(name+'.cold'),corpus]).decode().splitlines()
            cold=[row.split(' - ') for row in cold]
            assert [int(c) for t,c in cold]==[92,5301,5]
            hot=invoke([work/(name+'.warm'),corpus,'patterns.txt','time']).splitlines()
            hot=[list(map(int,row.split())) for row in hot]
            counts=[row[:3] for row in hot]
            if sums is None:sums=counts
            assert counts==sums and len(sums)==3 and all(ns>=100000000 and n>0 for _,_,_,ns,n in hot)
            print(json.dumps([j+1,name,[float(t) for t,c in cold],hot]),file=log,flush=True)
        for side in (['trial','stock'] if j%2 else ['stock','trial']):
            for exe,tag,pattern in [('density','bench','.'),('std','std','^Benchmark(Literal|NotLiteral|MatchClass|FindString|FindAllNoMatches)$')]:
                run=invoke([work/(side+'.'+exe),'-test.run=^$','-test.bench='+pattern,'-test.benchtime=80ms','-test.benchmem'])
                with (out/(side+'.'+tag)).open('ab') as f:f.write(run)
        print('completed pair',j+1,flush=True)
