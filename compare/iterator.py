"""Compare complete searches after checking every match span in every build."""
import sys,subprocess as sp,json,hashlib
from pathlib import Path
work,out=map(Path,sys.argv[1:3])
cases=[]
for n in [100,200,500,1000,2000,4000,8000]:
    cases.append(('any-'+str(n),r'.*[^A-Z]|[A-Z]','A'*n))
cases.extend([
    ('class',r'[A-Z]+x|[A-Z]','A'*2048),
    ('suffix',r'(?:[a-z]+:END)|[a-z]','a'*1024),
    ('greedy',r'.*Z|.','a'*2048),
    ('lazy',r'.*?Z|.','a'*2048),
    ('unicode',r'\p{Greek}+Z|\p{Greek}','Σβ'*512),
    ('later',r'[A-Z]*Z|[A-Z]','A'*1024+'Z'+'A'*1024),
    ('dense',r'[a-z]','a'*2048),
    ('words',r'[a-zA-Z]+','one two three '*512),
    ('optional',r'(?:abc)?def','abcdef def '*256),
    ('miss',r'[a-z]+[0-9]','a'*4096),
    ('whole',r'[a-z]+','a'*4096),
    ('early',r'[A-Z]','Z'+'a'*2048),
    ('empty',r'\b','ab cd '*256),
    ('fold',r'(?i)([ks]+x)|[ks]','Kſ'*256),
    ('long-fallback',r'[A-Z]+','ABC def '*16384),
    ('literal-control','abc','abc '*512),
    ('prefix-control','ab[c-z]+','abc def '*512),
    ('anchored-control','^a+b$','a'*4096+'b'),
])
cases.extend([
    ('forbidden-suffix',r'[^\n]*ERROR|[a-z]+','note word '*256),
    ('lazy-captures',r'(.*?END)|([a-z]+)','line input '*256),
    ('shared-suffix',r'(?:[a-z]+Z)|[a-z]+','alpha beta '*256),
    ('bounded-suffix',r'.{0,32}X|.','a'*512),
    ('line-boundary',r'(?m)^.+Z|[a-z]+','some words\n'*128),
    ('line-hits',r'(?m)^.+Z|[a-z]+','some words\nendZ\n'*128),
    ('short-words',r'[a-z]+','a b c'),
    ('short-repeated',r'.*Z|.','abcdef'),
    ('long-words',r'[a-z]+','one two three '*4096),
    ('no-suffix',r'(?:[a-z]+Z)|[A-Z]','alpha beta '*256),
    ('empty-mixed',r'a*X|b?', 'bbcc'*128),
    ('priority',r'(?:.*X)|(ab)|(abc)','abc'*256),
])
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
            if name.startswith('any-'):assert spans==[[0,j,j+1] for j in range(len(text))]
            print(json.dumps([i,side,count,width,hashlib.sha256(raw).hexdigest()]),file=f,flush=True)
        for j in range(10):
            for k in [0,1,4,2,3]:
                side=sides[(j+k if j<5 else j-k)%5]
                v=list(map(int,run(i,side,'time').split()))
                assert v[:3]==[0,count,width] and v[3]>=100000000 and v[4]>0
                print(json.dumps([i,j,side,v]),file=m,flush=True)
        print('checked',name,flush=True)
