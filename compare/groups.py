"""Verify and time repeated groups on Rebar and generated inputs."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tomllib,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
assert subprocess.check_output(['git','-C',repo,'rev-parse','HEAD'],text=True).strip()=='463d00f31887e84c38467805b9e3122c314b9521'
base=repo/'benchmarks'
defs=base/'definitions'
file=defs/'curated/10-bounded-repeat.toml'
cases=[('rebar',c) for c in tomllib.loads(file.read_text())['bench'] if c['name']=='capitals']
assert len(cases)==1
def add(name,expr,data):
    cases.append(('generated',dict(name=name,regex=expr,haystack=data)))
add('short',r'(?:[A-Z][a-z]+\s*){2,4}','Aa Bb Cc D')
add('partial',r'(?:[A-Z][a-z]+\s*){10,100}',('Alex Bob '*4+'Ian !')*6000)
add('dense',r'(?:[A-Z][a-z]+\s*){10,100}','Alpha Beta '*25000)
add('absent',r'(?:[A-Z][a-z]+\s*){10,100}','lowercase '*50000)
add('numbers',r'(?:#[0-9]+ *){3,8}',('row #13 #9781 #86 #0 #9 * #7 #1 ')*5000)
add('labels',r'([A-Z][a-z]+[0-9]*){2,}',('OK Quick1Fox2B3 XxYyZz 漢字 ')*5000)
add('binary',r'(?:[01]:+[AB]*){2,4}',('1:AA0:B0:1:1::A; 10:0:Z')*5000)
add('overlap-control',r'(?:[A-Z][A-Za-z]+ *){2,4}',('Alpha Alpha Beta ')*5000)
add('unicode-control',r'(?:[A-Z][a-ž]+ *){2,4}',('Ahoj Něco Else ')*5000)
names=['stock','trial','probe','rust']
os.environ['GOMAXPROCS']='1'
with tempfile.TemporaryDirectory(dir=b) as tmp:
    d=Path(tmp)
    def run(i,e,mode):
        pattern=d/(str(i)+('.rs' if e=='rust' else '.go'))
        return subprocess.check_output([b/(e+'.warm'),d/str(i),pattern,mode],timeout=180)
    checks=[]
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
        for atom in ['w','s','b']:r=r.replace('\\'+atom,'(?-u:\\'+atom+')')
        assert g==g.strip() and '\n' not in g
        (d/(str(i)+'.go')).write_text(g+'\n')
        (d/(str(i)+'.rs')).write_text(r+'\n')
        spans=[run(i,e,'verify') for e in names]
        assert len(set(spans))==1,(group,c['name'],[len(x) for x in spans])
        width=sum(int(y)-int(x) for _,x,y in (line.split() for line in spans[0].splitlines()))
        count=len(spans[0].splitlines())
        expected=c.get('count',count)
        if isinstance(expected,list):expected=next(row['count'] for row in expected if row['engine']=='.*')
        assert (count if c.get('model','count')=='count' else width)==expected,(group,c['name'],width,count,expected)
        checks.append([group+'/'+c['name'],g,r,len(data),hashlib.sha256(data).hexdigest(),count,width,hashlib.sha256(spans[0]).hexdigest()])
        print(i,group,c['name'],len(data),count,width,flush=True)
    (out/'cases.json').write_text(json.dumps(checks,indent=2)+'\n')
    if len(sys.argv)>4:sys.exit(0)
    with (out/'measure.jsonl').open('w') as log:
        for i,c in enumerate(cases):
            for j in range(4):
                a=(i+j)%4
                for e in names[a:]+names[:a]:
                    v=list(map(int,run(i,e,'time').split()))
                    assert v[:3]==[0,*checks[i][5:7]] and v[3]>=100000000 and v[4]>0
                    print(json.dumps([i,j,e,v]),file=log,flush=True)
            if (i+1)%5==0:print('completed',i+1,flush=True)
