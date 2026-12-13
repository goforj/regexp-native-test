"""Measure a class over every scalar value and on sparse, short and dense texts."""
from pathlib import Path
import sys,subprocess as sp,json,hashlib
work,out=map(Path,sys.argv[1:3])
allpoints=''.join(map(chr,range(0xd800)))+''.join(map(chr,range(0xe000,0x110000)))
assert hashlib.sha256(allpoints.encode()).hexdigest()=='e0a7693f7362e88827c15e772e55b3490bd983f90711df7f3ef36c2b1ef6847e'
greek=r'\p{Greek}+'
han=r'\p{Han}+'
cases=[
    ('contiguous-greek',greek,allpoints),
    ('all-three',r'[\x{800}-\x{d7ff}]+',allpoints),
    ('all-four',r'[\x{10000}-\x{10ffff}]+',allpoints),
    ('all-two',r'[\x{80}-\x{7ff}]+',allpoints),
    ('ascii-miss',greek,'to be or not to be '*60000),
    ('ascii-last',greek,'to be or not to be '*60000+'Ω'),
    ('near-miss',greek,'\u0380'*65536),
    ('cyrillic-miss',greek,'Привет мир '*16384),
    ('han-miss',greek,'世界您好'*65536),
    ('dense',greek,'αβγλδΣΩ'*16384),
    ('mixed',greek,'Κόσμος αβγ! Hello '*4096),
    ('alternating',greek,'αb'*16384),
    ('greek-short',greek,'αβγ'),
    ('english-short',greek,'sample text'),
    ('han-english',han,'world '*131072),
    ('han-mixed',han,'你们好 hello 世界 '*4096),
    ('han-dense',han,'世界您好'*32768),
    ('han-emoji',han,'🐕🐈'*65536),
    ('arabic',r'\p{Arabic}+','text العربية '*4096),
    ('cyrillic',r'\p{Cyrillic}+','Привет 123 '*4096),
    ('single',r'[α-ω]','world '*32768+'α'),
    ('single-dense',r'[α-ω]','αβγ'*4096),
    ('cross-width',r'[\x{7fe}-\x{802}]+','世界'*16384+'\u07fe\u0800'),
    ('astral',r'[\x{10000}-\x{100ff}]+','no match '*40960+'𐀀'),
    ('ascii-control','[A-Z]+','world '*65536+'Z'),
    ('dot-control','(?s:.)+','你好aλ'*8192),
    ('letter-control',r'\p{L}+','abc 世界 αβΓ '*4096),
    ('error-control',r'[\x{80}-\x{10ffff}]+','a\ufffd界 '*4096),
    ('mixed-control','[aα]+','abc αβγ '*8192),
    ('empty-control',r'\p{Greek}*','abc αβ '*1024),
]
sides=['stock','single','trial','probe','rust']
manifest=[]
for i,(name,expr,text) in enumerate(cases):
    blob=text.encode()
    manifest.append([name,expr,len(blob),hashlib.sha256(blob).hexdigest()])
    (work/f'pattern{i}').write_text(expr+'\n')
    (work/f'input{i}').write_bytes(blob)
(out/'cases.json').write_text(json.dumps(manifest,indent=2)+'\n')
if len(sys.argv)>3:sys.exit(0)
def run(i,engine,mode):
    return sp.check_output([work/(engine+'.warm'),work/f'input{i}',work/f'pattern{i}',mode],timeout=90)
with (out/'offsets.jsonl').open('w') as f, (out/'measure.jsonl').open('w') as m:
    for i,(name,expr,text) in enumerate(cases):
        ref=None
        for side in sides:
            raw=run(i,side,'verify')
            if ref is None:ref=raw
            assert ref==raw,(name,side,len(raw),len(ref))
            spans=[list(map(int,line.split())) for line in raw.splitlines()]
            count=len(spans)
            width=sum(hi-lo for _,lo,hi in spans)
            print(json.dumps([i,side,count,width,hashlib.sha256(raw).hexdigest()]),file=f,flush=True)
        for j in range(15 if i in (0,9,10,11,24) else 5):
            for k in [0,1,4,2,3]:
                side=sides[(j+k)%5]
                v=list(map(int,run(i,side,'time').split()))
                assert v[:3]==[0,count,width] and v[3]>=100000000 and v[4]>0
                print(json.dumps([i,j,side,v]),file=m,flush=True)
        print('checked',name,flush=True)
