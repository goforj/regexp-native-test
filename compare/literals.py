"""Compare literal searches in common corpora and on repetitive inputs."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tomllib,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
assert subprocess.check_output(['git','-C',repo,'rev-parse','HEAD'],text=True).strip()=='463d00f31887e84c38467805b9e3122c314b9521'
base=repo/'benchmarks'
defs=base/'definitions'
cases=[]
for group in ['curated/01-literal','imported/leipzig','imported/sherlock']:
    f=defs/(group+'.toml')
    for c in tomllib.loads(f.read_text())['bench']:
        if c['name'] not in ('sherlock-en','sherlock-ru','sherlock-zh','twain','name-sherlock','name-holmes','name-sherlock-holmes','the-lower','the-upper','no-match-uncommon','no-match-common','no-match-really-common'):continue
        assert not c.get('case-insensitive')
        cases.append((f.stem,c))
assert len(cases)==12
def add(name,expr,data):
    cases.append(('generated',dict(name=name,regex=expr,haystack=data)))
add('long-needle','a'*30+'b','a'*32768)
add('long-alternating','ab'*14+'ac','ab'*65536+'ac')
add('last-common','xyz','xyy'*100+'z'*65536+'xyz')
add('first-common','abc','abb'*36000+'abc')
add('both-common','aaa','aab'*36000+'aaa')
add('mixed-utf8','文件编号','文档内容是什么？'*20000+'文件编号')
add('switch','abc',('abd'*2+'c'*250+'abcd'+'a'*30)*200)
add('long-equal','a'*16,'a'*65536)
add('frequent-continuation','Шерлок Холмс','Ш'*90000+'Шерлок Холмс')
add('rare-leading','Шерлок Холмс','è'*90000+'Шерлок Холмс')
add('repeated-first','aabbbbbbbbbbbb','b'*90000+'aabbbbbbbbbbbb')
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
