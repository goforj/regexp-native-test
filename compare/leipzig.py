"""Check all shared Leipzig cases and time the same precompiled span API."""
from pathlib import Path
import tomllib,subprocess,sys,os,hashlib,json
work,repo,out=[Path(f).resolve() for f in sys.argv[1:4]]
base=repo/'benchmarks'
assert subprocess.check_output(['git','-C',repo,'rev-parse','HEAD'],text=True).strip()=='463d00f31887e84c38467805b9e3122c314b9521'
doc=base/'haystacks/imported/leipzig-3200.txt'
assert hashlib.sha256(doc.read_bytes()).hexdigest()=='f2aa28234e7a8212c9e009fa9c67d1960d2d063d076765de46b0faed5fe44ad8'
cases=[]
for b in tomllib.loads((base/'definitions/imported/leipzig.toml').read_text())['bench']:
    if not {'go/regexp','rust/regex'}<=set(b['engines']):continue
    assert b['model'] in ['count','count-spans'] and b['haystack']=={'path':'imported/leipzig-3200.txt'}
    g=b['regex']
    if b.get('case-insensitive'):g='(?i:'+g+')'
    r=g
    for c in ['w','s','b']:r=r.replace('\\'+c,'(?-u:\\'+c+')')
    n=b['count']
    if isinstance(n,list):n=next(x['count'] for x in n if x['engine']=='.*')
    cases.append([b['name'],g,r,b['model'],n])
assert len(cases)==18
(out/'cases.json').write_text(json.dumps(cases,indent=2)+'\n')
for j,lang in enumerate(['go','rust'],1):
    (out/(lang+'.txt')).write_text(''.join(c[j]+'\n' for c in cases))
def run(e,mode):
    p=out/('rust.txt' if e=='rust' else 'go.txt')
    return subprocess.check_output([work/(e+'.warm'),doc,p,mode],timeout=240)
os.environ['GOMAXPROCS']='1'
engines=['stock','trial','probe','rust']
reference=None
with (out/'offsets.txt').open('w') as f:
    for e in engines:
        raw=run(e,'verify')
        totals=[[i,0,0] for i in range(len(cases))]
        for line in raw.splitlines():
            i,x,y=map(int,line.split())
            totals[i][1]+=1
            totals[i][2]+=y-x
        for case,(_,n,width) in zip(cases,totals):
            assert (n if case[3]=='count' else width)==case[4],(e,case,n,width)
        if reference is None:reference=raw
        assert raw==reference,e
        print(e,len(raw.splitlines()),hashlib.sha256(raw).hexdigest(),file=f,flush=True)
        print('verified',e,flush=True)
if len(sys.argv)>4:sys.exit(0)
with (out/'measure.jsonl').open('w') as f:
    for i in range(4):
        order=engines[i:]+engines[:i]
        for e in order:
            vals=[list(map(int,row.split())) for row in run(e,'time').splitlines()]
            assert [row[:3] for row in vals]==totals
            assert all(r[3]>=100000000 and r[4]>0 for r in vals)
            print(json.dumps([i+1,e,vals]),file=f,flush=True)
        print('completed block',i+1,flush=True)
