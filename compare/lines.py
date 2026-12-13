"""Check greedy searches on repeated, sparse and rejected prefixes."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
cases=[
    ('indented',r'(?m)^[ \t]*//[^\n]*','x // no\n    // one \r\n\t// δις\n'*12000),
    ('sparse',r'(?m)^ *#.*','x\n'*600000+' # yes'),
    ('overlap',r'(?m)^aaa.*aa','baaaaaaa\n   aaa\naaaaaa\n'*15000),
    ('many-false',r'(?m)^[ \t]*//.*','a'+' //'*80000),
    ('very-long',r'(?m)^[ \t]*//.*',' '*500000+'///'+'X'*500000),
    ('last',r'ab.*ab','ab'*200000+'\nab_ab\n'),
    ('missing',r'if .* != nil \{','if '*100000+'\nif something\n'),
    ('utf8',r'x.*x','é🙂xzあx界x\nx\n'*20000),
    ('tiny',r'a.*b','abbb'),
    ('lazy-control',r'a.*?b','abbx '*10000),
    ('dotall-control',r'(?s)ab.*cd','ab\n'*50000+'cd\n'),
    ('indent-control',r'(?m)^[ab]*abc.*','aabc\naaaab\n'*12000),
]
names=['stock','trial','probe','rust']
os.environ['GOMAXPROCS']='1'
with tempfile.TemporaryDirectory(dir=b) as tmp:
    d=Path(tmp)
    def run(i,e,mode):
        pattern=d/(str(i)+('.rs' if e=='rust' else '.go'))
        return subprocess.check_output([b/(e+'.warm'),d/str(i),pattern,mode],timeout=180)
    checks=[]
    for i,(name,g,text) in enumerate(cases):
        data=text.encode()
        (d/str(i)).write_bytes(data)
        r=g.replace(r'[\s\S]',r'(?s:.)')
        for atom in ['w','s','b']:r=r.replace('\\'+atom,'(?-u:\\'+atom+')')
        assert g==g.strip() and '\n' not in g
        (d/(str(i)+'.go')).write_text(g+'\n')
        (d/(str(i)+'.rs')).write_text(r+'\n')
        spans=[run(i,e,'verify') for e in names]
        assert len(set(spans))==1,(name,[len(x) for x in spans])
        width=sum(int(y)-int(x) for _,x,y in (line.split() for line in spans[0].splitlines()))
        count=len(spans[0].splitlines())
        checks.append([name,g,r,len(data),hashlib.sha256(data).hexdigest(),count,width,hashlib.sha256(spans[0]).hexdigest()])
        print(i,name,len(data),count,width,flush=True)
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
