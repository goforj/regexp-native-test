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
cases+=[
 ('reject','[ab]+xyz|[ab]+abc','a'*160000+'!'),
 ('late','[ab]+xyz|[ab]+abc','a'*80000+'!b'*60+'a'*80000+'xyz'),
 ('false','[ab]+xyzc|[ab]+xyzd','abxyz!'*10000),
 ('dense','[ab]+xyz|[ab]+abc','aabc'*8192),
 ('alternating','[ab]+xyz|[ab]+abc','ab'*80000+'abc'),
 ('ambiguous','[ab]+abc|[ab]+aaa','a'*50000+'bc'),
 ('captured',r'[a-z]+abc(123)|[a-z]+xyz(456)','aa'*40000+'abc123'),
 ('whole',r'\pL+abc|\pL+def','文'*45000+'def'),
 ('letters',r'\pL+herloc\pL+|\pL+olme\pL+','Жю'*40000+'Holmes'),
 ('short','[ab]+xyz|[ab]+abc','aaabc'),
]
cases+=[
 ('overlap-priority','[ab]+abc|[ab]+aaa|[ab]+xyz','a'*50000+'bc'),
 ('excluded','[^!]+abc|[^!]+xyz','!'.join(['漢字'*3000+'abc']*16)),
 ('later-branch','[ab]+abc[0-9]+|[ab]+xyz[0-9]+','a'*60000+'abcx'+'!'+'b'*60000+'xyz5'),
 ('large-run','[a-z]+END|[a-z]+STOP','xy'*524288+'END'),
 ('offset-run','[ab]+xyz|[ab]+abc',('!'+'ab'*200+'abc')*512),
]
names=['stock','aligned','trial','rust']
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
            for j in range(8):
                a=(i+j)%4
                order=names[a:]+names[:a]
                for e in (order if j<4 else order[::-1]):
                    v=list(map(int,run(i,e,'time').split()))
                    assert v[:3]==[0,*checks[i][5:7]] and v[3]>=100000000 and v[4]>0
                    print(json.dumps([i,j,e,v]),file=log,flush=True)
            if (i+1)%5==0:print('completed',i+1,flush=True)
