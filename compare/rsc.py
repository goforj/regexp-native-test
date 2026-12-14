"""Compare all shared Rebar RSC cases on their individual inputs."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tomllib,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
assert subprocess.check_output(['git','-C',repo,'rev-parse','HEAD'],text=True).strip()=='463d00f31887e84c38467805b9e3122c314b9521'
base=repo/'benchmarks'
cases=tomllib.loads((base/'definitions/imported/rsc.toml').read_text())['bench']
cases=[c for c in cases if {'go/regexp','rust/regex'}<=set(c['engines'])]
assert len(cases)==44
names=['stock','trial','probe','rust']
os.environ['GOMAXPROCS']='1'
with tempfile.TemporaryDirectory(dir=b) as tmp:
    d=Path(tmp)
    def run(i,e,mode):
        pattern=d/(str(i)+('.rs' if e=='rust' else '.go'))
        return subprocess.check_output([b/(e+'.warm'),d/str(i),pattern,mode],timeout=60)
    checks=[]
    for i,c in enumerate(cases):
        assert c['model']=='count-spans'
        h=c['haystack']
        if isinstance(h,str):data=h.encode()
        else:
            data=(base/'haystacks'/h['path']).read_bytes()
            if h.get('trim'):data=data.strip()
            data+=h.get('append','').encode()
        (d/str(i)).write_bytes(data)
        g=c['regex']
        r=g
        if not c.get('unicode'):
            for atom in ['w','s','b']:r=r.replace('\\'+atom,'(?-u:\\'+atom+')')
        assert g==g.strip() and '\n' not in g
        (d/(str(i)+'.go')).write_text(g+'\n')
        (d/(str(i)+'.rs')).write_text(r+'\n')
        spans=[run(i,e,'verify') for e in names]
        assert len(set(spans))==1,(c['name'],spans)
        width=sum(int(y)-int(x) for _,x,y in (line.split() for line in spans[0].splitlines()))
        assert width==c['count'],(c['name'],width,c['count'])
        checks.append([c['name'],g,r,len(data),hashlib.sha256(data).hexdigest(),len(spans[0].splitlines()),width,hashlib.sha256(spans[0]).hexdigest()])
    (out/'cases.json').write_text(json.dumps(checks,indent=2)+'\n')
    print('verified all',len(cases),'cases across',names,flush=True)
    with (out/'measure.jsonl').open('w') as log:
        for i,c in enumerate(cases):
            for j in range(4):
                a=(i+j)%4
                for e in names[a:]+names[:a]:
                    v=list(map(int,run(i,e,'time').split()))
                    assert v[:3]==[0,*checks[i][5:7]] and v[3]>=100000000 and v[4]>0
                    print(json.dumps([i,j,e,v]),file=log,flush=True)
            if (i+1)%4==0:print('completed',i+1,flush=True)
