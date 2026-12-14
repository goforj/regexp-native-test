"""Compare word lengths on English subtitles, Go source and controlled inputs."""
from pathlib import Path
import sys,subprocess as sp,json,hashlib,tomllib
work,out=map(Path,sys.argv[1:3])
base=work/'rebar'/'benchmarks'
record=[c for f in (base/'definitions'/'unicode').glob('word.toml') for c in tomllib.loads(f.read_text())['bench'] if c['name']=='boundary-long-english']
assert len(record)==1
h=record[0]['haystack']
data=(base/'haystacks'/h['path']).read_bytes()
if 'line-end' in h:data=b'\n'.join(data.split(b'\n')[:h['line-end']])+b'\n'
data=data*h.get('repeat',1)+h.get('append','').encode()
assert hashlib.sha256(data).hexdigest()=='07ff024bdc05f6c2b4bc0b5b768a332a18a616261fcbd16b41e953df1c7fa7ff'
root=work/'stock'
files=sorted(p for p in (root/'src/go').rglob('*.go') if not p.name.endswith('_test.go') and 'testdata' not in p.parts)
source=b'\n'.join(p.read_bytes() for p in files)
assert len(files)==158 and len(source)==1705541
assert hashlib.sha256(source).hexdigest()=='feefb0529608ebd93570ec5929e1d9530f8640b8d75939cfb6c2ba1dd93dc6d1'
(out/'go-files.txt').write_text(''.join(p.relative_to(root).as_posix()+'\n' for p in files))
cases=[]
patterns=[
    ('any',r'\b\w+\b'),('long',r'\b\w{12,}\b'),('two',r'\b\w{2,}\b'),
    ('three',r'\b\w{3,}\b'),('four',r'\b\w{4,}\b'),('six',r'\b\w{6,}\b'),
    ('eight',r'\b\w{8,}\b'),('ten',r'\b\w{10,}\b'),('twenty',r'\b\w{20,}\b'),
    ('exact',r'\b\w{5}\b'),('range',r'\b\w{3,6}\b'),('letters',r'\b[a-zA-Z]{4,}\b'),
    ('digits',r'\b[0-9]{2,5}\b'),('proper',r'\b[A-Z][a-z]{3,}\b'),
    ('identifier',r'\b[A-Za-z_][a-zA-Z_0-9]*\b'),('capture',r'\b([a-z]{3,})\b'),
]
for corpus,blob in [('english',data),('source',source)]:
    for key,expr in patterns:
        cases.append((corpus+'-'+key,expr,blob))
for n in [1,2,3,4,8,15,31,63,127]:
    cases.append(('gap-'+str(n),patterns[0][1],('words'+' '*n).encode()*2048))
for n in [1,3,5,6,9,10,11,12,13,18,25,48,128]:
    cases.append(('length-'+str(n),patterns[1][1],('a'*n+' ').encode()*4096))
for name,blob in [('one-word',b'a'*131072),('none',b' '*131072),('unicode','世界ß'.encode()*16384),('short',b'a man at the docks'),('punctuation',b'....!ab..aba!a,b.'*8192),('last',b'x '*8192+b'abcdefghijkl')]:
    for key,expr in patterns[:2]:
        cases.append((name+'-'+key,expr,blob))
cases.extend([
    ('restart',r'\b[a-z][0-9]{2,}\b',b'a b12 a0b12 c3456 '*4096),
    ('interior',r'\b[a-z][0-9]{2,}\b',b'a0b1234'*8192),
    ('restricted',r'\b[A-Z][a-z]{2,6}\b',b'Aaaa BBB Abc AbcdEf '*4096),
    ('lazy',r'\b[a-z]{2,4}?\b',b'a ab abc abcde ab_cd '*4096),
])
assert len(cases)==70 and len({(expr,blob) for _,expr,blob in cases})==len(cases)
data=(base/'haystacks/imported/leipzig-3200.txt').read_bytes()
assert hashlib.sha256(data).hexdigest()=='f2aa28234e7a8212c9e009fa9c67d1960d2d063d076765de46b0faed5fe44ad8'
extra=[('leipzig','∞|✓',data),('leipzig-none','[☀-⛅]+',data),
('short','∞|✓',b'abc'+ '✓'.encode()),('sparse','∞|✓',b'.'*1048576+'∞'.encode()),
('dense','∞|✓','∞✓'.encode()*4096),('alternate','∞|✓','a✓1∞'.encode()*4096),
('mixed','∞|✓',('№'*17+'∞').encode()*2048),('false','∞|✓','№'.encode()*8192),
('truncated','∞|✓',(b'----\xe2--'+b'!'*20)*8192),('greek','[α-ο]+','abcαβγ'.encode()*4096),
('many','[α-ω]+',('abcαβγ'+'-'*100).encode()*2048),('ascii','[a-z]+',b'words here'*4096),
('emoji','[🐈🐶]+',('cat'+'-'*256+'🐈🐶').encode()*1024),('surrogate',r'[\x{d800}-\x{dfff}]',b'!\xed\xa0\x80'*8192)]

cases.extend(c for c in extra if c[0]!='surrogate')
assert len(cases)==83
sides=['stock','candidate','shared','lead','rust']
manifest=[]
for i,(name,expr,blob) in enumerate(cases):
    rust=expr.replace(r'\w',r'(?-u:\w)').replace(r'\b',r'(?-u:\b)')
    manifest.append([name,expr,rust,len(blob),hashlib.sha256(blob).hexdigest()])
    (work/f'pattern{i}').write_text(expr+'\n')
    (work/f'rust{i}').write_text(rust+'\n')
    (work/f'input{i}').write_bytes(blob)
(out/'cases.json').write_text(json.dumps(manifest,indent=2)+'\n')
if len(sys.argv)>3:sys.exit(0)
def run(i,engine,mode):
    p='rust' if engine=='rust' else 'pattern'
    return sp.check_output([work/(engine+'.warm'),work/f'input{i}',work/f'{p}{i}',mode],timeout=90)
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
        for j in range(10):
            for k in ([0,1,4,2,3] if j<5 else [3,2,4,1,0]):
                side=sides[(j+k)%5]
                v=list(map(int,run(i,side,'time').split()))
                assert v[:3]==[0,count,width] and v[3]>=50000000 and v[4]>0
                print(json.dumps([i,j,side,v]),file=m,flush=True)
        print('checked',name,flush=True)
