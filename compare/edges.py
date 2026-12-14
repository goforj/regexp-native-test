"""Recheck the edge cases from the isolated search experiments."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
cases=[
    ('prefix',r'\pL+herloc\pL+|\pL+olme\pL+','Ж'*80000+'Holmes'),
    ('repeated',r'[ab]+xyz|[ab]+abc','a'*160000+'abc'),
    ('equal','a'*16,'a'*65536),
    ('needle','a'*30+'b','a'*32768),
    ('frequent','Шерлок Холмс','Ш'*90000+'Шерлок Холмс'),
    ('rare','Шерлок Холмс','è'*90000+'Шерлок Холмс'),
    ('mixed','文件编号','文档内容是什么？'*20000+'文件编号'),
    ('repeated-first','aabbbbbbbbbbbb','b'*90000+'aabbbbbbbbbbbb'),
    ('overlap','aaa','aab'*36000+'aaa'),
    ('transition','abc',('abd'*2+'c'*250+'abcd'+'a'*30)*200),
    ('capture',r'([A-Z][a-z]+[0-9]*){2,}',('OK Quick1Fox2B3 XxYyZz 漢字 ')*5000),
    ('partial',r'(?:[A-Z][a-z]+\s*){10,100}',('Alex Bob '*4+'Ian !')*6000),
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
