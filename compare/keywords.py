"""Check the remaining curated, Folly, reported and Unicode searches."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tomllib,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
assert subprocess.check_output(['git','-C',repo,'rev-parse','HEAD'],text=True).strip()=='463d00f31887e84c38467805b9e3122c314b9521'
base=repo/'benchmarks'
defs=base/'definitions'
files=[defs/'folly.toml']+[f for group in ['curated','reported','unicode'] for f in sorted((defs/group).glob('*.toml')) if not f.stem.startswith(('01-','02-','08-','10-')) or group!='curated']
cases=[(f.stem,c) for f in files for c in tomllib.loads(f.read_text())['bench'] if {'go/regexp','rust/regex'}<=set(c['engines']) and c['model'] in ('count','count-spans') and isinstance(c.get('regex'),str)]
cases=[(group,c) for group,c in cases if group=='i787-keywords' and c['name']=='opt-ascii']
assert len(cases)==1
def extra(name,pattern,source):
    cases.append(('generated',dict(name=name,regex=pattern,haystack=source)))
extra('two',r'\b(volatile|register)\b','register xx volatilex _register VOLATILE 42 volatile. '*4000)
extra('shared',r'\b(do|double|done|doing|dog|dogs|dough)\b','doing double dog dogecoin done dog_ dog2 dogs '*4500)
extra('one',r'\breturn\b','return _return rreturn return2 x returning. '*4300)
extra('dense',r'\b(a|an|the|we|us|in|to)\b','a an the a in we to us '*8500)
extra('empty',r'\b(volatile|register)\b','')
extra('sparse',r'\b(volatile|register)\b','x'*1000000+' register')
extra('unicode',r'\b(if|for|else|return)\b','中if型λ界forßelseñ_fooKreturn '*5200)
extra('same',r'\b(a|a|a)\b','x a a aa aa a aaa a '*5000)
extra('limited',r'\b([az]{7})\b','aaaazzz aa zzzzzzz aaaaaaaaz '*4500)
extra('limit-control',r'\b([az]{8})\b','aaaazzzz aa zzzzzzzz aaaaaaaaz '*4500)
extra('fold-control',r'(?i)\b(volatile|register)\b','register VOLATILE Registering '*4000)
extra('repeated-control',r'\b(ab+|cd)\b','x ab cd abc abbbbbbb cdd '*5000)
names=['stock','trial','earlier','probe','rust']
os.environ['GOMAXPROCS']='1'
with tempfile.TemporaryDirectory(dir=b) as tmp:
    d=Path(tmp)
    def run(i,e,mode):
        pattern=d/(str(i)+('.rs' if e=='rust' else '.go'))
        return subprocess.check_output([b/(e+'.warm'),d/str(i),pattern,mode],timeout=180,stderr=subprocess.PIPE)
    checks=[]
    included=[]
    seen={}
    for i,(group,c) in enumerate(cases):
        h=c['haystack']
        if isinstance(h,str):data=h.encode()
        else:
            assert set(h)<=set(['path','contents','line-end','append','repeat'])
            data=(base/'haystacks'/h['path']).read_bytes() if 'path' in h else h['contents'].encode()
            if 'line-end' in h:data=b'\n'.join(data.split(b'\n')[:h['line-end']])+b'\n'
            data=data*h.get('repeat',1)+h.get('append','').encode()
        (d/str(i)).write_bytes(data)
        g=c['regex']
        if c.get('case-insensitive'):g='(?i:'+g+')'
        r=g.replace(r'[\s\S]',r'(?s:.)')
        r=r.replace(r'[0-9\s]', r'[0-9\x09\x0A\x0C\x0D\x20]')
        for atom in ['w','s','b','d']:r=r.replace('\\'+atom,'(?-u:\\'+atom+')')
        assert g==g.strip() and '\n' not in g
        (d/(str(i)+'.go')).write_text(g+'\n')
        (d/(str(i)+'.rs')).write_text(r+'\n')
        spans=[run(i,e,'verify') for e in names[:4]]
        k=(g,r,hashlib.sha256(data).hexdigest())
        assert len(set(spans[:4]))==1,(group,c['name'],'mismatch against stock')
        try:
            spans.append(run(i,'rust','verify'))
        except subprocess.CalledProcessError as err:
            if b'CompiledTooBig' not in err.stderr:raise
            print('Rust compile limit',group,c['name'],err.stderr.decode().strip(),flush=True)
            continue
        if k in seen:
            print('duplicate',group,c['name'],seen[k],flush=True)
            continue
        seen[k]=group+'/'+c['name']
        if spans[0]!=spans[4]:
            print('different offsets',group,c['name'],[(len(x.splitlines()),hashlib.sha256(x).hexdigest()) for x in spans],flush=True)
            continue
        width=sum(int(y)-int(x) for _,x,y in (line.split() for line in spans[0].splitlines()))
        count=len(spans[0].splitlines())
        assert len(set(spans))==1
        included.append(i)
        checks.append([group+'/'+c['name'],g,r,len(data),hashlib.sha256(data).hexdigest(),count,width,hashlib.sha256(spans[0]).hexdigest()])
        print(i,group,c['name'],len(data),count,width,flush=True)
    (out/'cases.json').write_text(json.dumps(checks,indent=2)+'\n')
    assert len(checks)==len(cases)==13
    if len(sys.argv)>4:sys.exit(0)
    with (out/'measure.jsonl').open('w') as log:
        for n,i in enumerate(included):
            for j in range(5):
                a=(i+j)%5
                for e in names[a:]+names[:a]:
                    v=list(map(int,run(i,e,'time').split()))
                    assert v[:3]==[0,*checks[n][5:7]] and v[3]>=100000000 and v[4]>0
                    print(json.dumps([n,j,e,v]),file=log,flush=True)
            if (i+1)%5==0:print('completed',i+1,flush=True)
