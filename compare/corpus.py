"""Measure the shared inputs of Rebar's imported Sherlock suite."""
import collections,hashlib,json,os,subprocess,sys,tomllib
from pathlib import Path
from statistics import median
work,repo,out=map(lambda s:Path(s).resolve(),sys.argv[1:4])
assert subprocess.check_output(['git','-C',repo,'rev-parse','HEAD'],text=True).strip()=='463d00f31887e84c38467805b9e3122c314b9521'
base=repo/'benchmarks'
corpus=base/'haystacks/sherlock.txt'
data=tomllib.loads((base/'definitions/imported/sherlock.toml').read_text())['bench']
go=[];rust=[];names=[];expected=[]
for b in data:
    if not {'go/regexp','rust/regex'}.issubset(set(b['engines'])):continue
    assert b['haystack']=={'path':'sherlock.txt'} and b['model']=='count-spans'
    pattern=b['regex']
    if b.get('case-insensitive'): pattern='(?i:'+pattern+')'
    go.append(pattern)
    for c in ['w','s','b']:pattern=pattern.replace('\\'+c,'(?-u:\\'+c+')')
    rust.append(pattern)
    names.append(b['name'])
    count=b['count']
    if isinstance(count,list): count=next(x['count'] for x in count if x['engine']=='.*')
    expected.append(count)
assert len(names)==37
for label,expr in [('go',go),('rust',rust)]:
    (out/(label+'.txt')).write_text('\n'.join(expr)+'\n')
(out/'cases.json').write_text(json.dumps(list(zip(names,go,rust,expected)),indent=2)+'\n')
engines=['stock','trial','rust']
os.environ['GOMAXPROCS']='1'
def run(name,mode):
    patterns=out/('rust.txt' if name=='rust' else 'go.txt')
    return subprocess.check_output([work/(name+'.warm'),corpus,patterns,mode],timeout=300)
reference=None
with (out/'offsets.txt').open('w') as f:
    for name in engines:
        raw=run(name,'verify')
        if reference==None:reference=raw
        if raw!=reference:
            lhs=reference.splitlines()
            rhs=raw.splitlines()
            print('difference',name,len(lhs),len(rhs),next((x,y) for x,y in zip(lhs,rhs) if x!=y))
            raise ValueError('mismatched offsets')
        counts=[0]*len(names)
        for line in raw.splitlines():
            idx,lo,hi=map(int,line.split())
            counts[idx]+=hi-lo
        assert counts==expected,[(k,x,y) for k,x,y in zip(names,counts,expected) if x!=y]
        print(name,len(raw.splitlines()),hashlib.sha256(raw).hexdigest(),file=f,flush=True)
        print('verified',name,flush=True)
if len(sys.argv)>4:sys.exit(0)
with (out/'measure.jsonl').open('w') as f:
    for i in range(8):
        j=(i//2)%3
        order=engines[j:]+engines[:j]
        if i%2:order.reverse()
        for name in order:
            vals=[list(map(int,l.split())) for l in run(name,'time').splitlines()]
            assert [x[2] for x in vals]==expected and all(x[3]>=100000000 and x[4]>0 for x in vals)
            print(json.dumps([i+1,name,vals]),file=f,flush=True)
        print('completed block',i+1,flush=True)
