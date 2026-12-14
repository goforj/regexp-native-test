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
cases+=[
 ('reverse','[ab]+aaa|[ab]+abc','a'*50000+'bc'),
 ('reject-inside','[ab]+abc|[ab]+aaa','b'*50000),
 ('reject-shared-end','[ab]+baa|[ab]+aac','a'*50000),
 ('dense-inside','[ab]+aaa|[ab]+abc','aaaa!'*8192),
 ('priority','[ab]+a|[ab]+b','a'*24000+'b'*20000),
 ('long-suffix','[ab]+'+'b'+'a'*100+'|[ab]+aaac','a'*24000),
 ('near-start','[ab]+aaa|[ab]+abc','aaaa'+'b'*90000),
 ('lazy','[ab]+?aaa|[ab]+abc','a'*4096),
 ('rare-run','[ab]+aaa|[ab]+abc','!'*260000+'aaaa'),
 ('wide-class','[a-z]+abc|[a-z]+xyz','ijk'*52000+'abc'),
 ('alphabet-only','[ab]+abc|[ab]+aaa','c'*260000),
 ('duration','[0-9]+ms|[0-9]+s|[0-9]+us','elapsed 249ms idle 2s delay 100us port 8080. '*16000),
 ('domain',r'[a-z]+\.com|[a-z]+\.org|[a-z]+\.net','A user@example.com from example.org visited www.example.net and foo.io. '*12000),
 ('word-end','[a-z]+ing|[a-z]+ed','matching completed with no pending requests and no reported failures. '*12000),
 ('log-values','[A-Z]+_ID|[A-Z]+_NAME|[A-Z]+_TIME','USER_ID=5 SERVICE_NAME=abc START_TIME=12:02:46 EVENT=init '*18000),
 ('units','[0-9]+KB|[0-9]+MB|[0-9]+GB','download 200MB, wrote 121KB, disk usage 34GB, read 0 bytes. '*18000),
 ('boundary','[a-z]+end|[a-z]+ending', 'end sending backend ended ending frontend '*12000),
    ('multibyte-miss','KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA','世界文書'*4096),
    ('multibyte-absent','KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA','送信完了'*4096),
    ('multibyte-dense','KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA','界文字KſK'*1024),
    ('japanese','保存|開く|戻る|閉じる|取消|挿入|移動|削除|選択|選ぶ','本日は晴天です。'*2048+'削除'),
    ('cyrillic','рынок|кошка|фото|школа|история|проект|мир|дом|рассказ','русский язык и литература. '*2048+'школа'),
    ('emoji','🙃x|🙂y|🌎🌎|😀😁|🥳🚲|😇🎂|❄️|⚙️|🍃💚','⚡️😂 '*4096+'🍃💚'),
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
            for j in range(8):
                a=(i+j)%4
                order=names[a:]+names[:a]
                for e in (order if j<4 else order[::-1]):
                    v=list(map(int,run(i,e,'time').split()))
                    assert v[:3]==[0,*checks[i][5:7]] and v[3]>=100000000 and v[4]>0
                    print(json.dumps([i,j,e,v]),file=log,flush=True)
            if (i+1)%5==0:print('completed',i+1,flush=True)
