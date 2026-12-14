"""Compare spans and time complete scans for literal lists."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
cases=[
    ('multibyte-miss','KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA','世界文書'*4096),
    ('multibyte-absent','KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA','送信完了'*4096),
    ('multibyte-dense','KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA','界文字KſK'*1024),
    ('japanese','保存|開く|戻る|閉じる|取消|挿入|移動|削除|選択|選ぶ','本日は晴天です。'*2048+'削除'),
    ('cyrillic','рынок|кошка|фото|школа|история|проект|мир|дом|рассказ','русский язык и литература. '*2048+'школа'),
    ('emoji','🙃x|🙂y|🌎🌎|😀😁|🥳🚲|😇🎂|❄️|⚙️|🍃💚','⚡️😂 '*4096+'🍃💚'),
]
jap,cyr,emoji=[x[1] for x in cases[-3:]]
tail="|def|ghi|jkl|mno|pqr|stu|vwx|yzA|Bcd"
cases.extend([
 ('japanese-hits',jap,'選ぶ選択閉じる移動'*512),
 ('japanese-near',jap,'選任閉じた保存庫'*512),
 ('cyrillic-hits',cyr,'рынок проект мир '*1024),
 ('cyrillic-miss',cyr,'рохот ручья '*1024),
 ('emoji-hits',emoji,'🙃x⚙️🍃💚'*512),
 ('emoji-miss',emoji,'😂🍃😂'*2048),
 ('ascii','abc[cd]'+tail,'abcX'*4096),
 ('nested','ab[XY][01]x'+tail,'abX1x abY2x '*1024),
 ('oversize','abc(?:de|fg){6}'+tail,'abcde'*2048),
 ('factored','abcd|abcefg'+tail,'abcefg-abcd-abcX'*1024),
 ('direct','abc'+tail,'abc def xxx '*1024),
 ('alternate','.(ab|cd|ef)'+tail, 'xyz'*8192),
])
names=['stock','candidate','choices','rust']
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
