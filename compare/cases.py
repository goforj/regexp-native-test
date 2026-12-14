from pathlib import Path
from hashlib import sha256
import os,sys,subprocess as sp,json
work,out=map(Path,sys.argv[1:3])
cases=[]
cases.extend([
    ('common-tail','abcdefgh',(b'-'*1000+b'abcdefgX'+b'h'*900)*70+b'abcdefgh'),
    ('same-edge','aaaaaa',(b'_'*1000+b'aaaaaX')*100+b'aaaaaa'),
    ('late-pair','a+b+',b'x'*524288+b'aaaabbbb'),
    ('missing-byte','a+[0-9]+',b'x'*524288),
    ('adjacent','a+[0-9]+',b'abcd'*60000+b'aaa345'),
    ('unicode-word',r'\bhello\b',('世界hello, hellox 👤 '*5000).encode())
])
cases.extend([
    ('early-shift','abac',(b'-'*580+b'abax'+b'c'*800)*128+b'abac'),
    ('common-probe','abXYc',(b'-'*700+b'abXY!'+b'c'*2500)*120),
    ('late-rare','abcdefg',(b'-'*640+b'abcXefg')*340+b'abcdefg'),
    ('same-end','abca',(b'-'*1024+b'abc!')*220+b'abca'),
    ('near-mixed','abcz',(b'-'*760+b'abccabcb'+b'aaaaz')*280+b'abcz'),
    ('two-byte','ab',b'c'*524287+b'a'),
    ('lead-late','a+b+',b'c'*524287+b'a'),
    ('interior','abXYc',(b'-'*640+b'abXzcabXzc')*256+b'abXYc'),
    ('unicode-tail','ab界',(b'-'*768+b'ab!')*260+'ab界'.encode()),
    ('second-common','abac',(b'-'*850+b'abaxc'+b'b'*2500)*100),
    ('both-common','abac',(b'-'*650+b'abaxc'+b'ab'*900)*100),
    ('final-overlap','abac',(b'-'*512+b'ababac')*250),
    ('triple','aba',(b'-'*850+b'abxc'+b'b'*1000)*128+b'aba'),
    ('first-miss','xyz',b'abc'*120000),
    ('shared-prefix','ababx',b'_'*990+b'ababzx'+b'b'*100000+b'ababx'),
    ('single-pair','xyz',b'-'*520+b'xy!'+b'x'*20480+b'xyz'),
    ('random-lines','afab',(b'generated notes from '+b'1'*760+b'afax'+b'b'*2700)*62),
    ('dense','abac',b'aba!'*55000+b'abac'),
    ('short','abac',b'aba!'*8+b'abac'),
])

cases.extend([
('frequent-probe','abXYc',(b'_'*701+b'abXY!'+b'c'*2048)*85+b'abXYc'),
('early-false','aaaz',b'aaay'+b'y'*262144+b'aaaz'),
('early-two','abXYc',b'a___a___'+b'q'*200000+b'abXYc'),
('spread','abac',(b'a'+b'!'*72)*2048+b'abac'),
('regular','abac',(b'a'+b'!'*132)*1600+b'abac'),
('rare-overlap','abracadabra',b'x'*720+b'abracadabrZ'+b'0'*180000+b'abracadabra'),
('cluster','abac',b'aaa'*2048+b'-'*151000+b'abac'),
('stripes','abac',b'a'*920+b'b'*4096+b'c'*4000+b'abac'),
('dense-tail','abXYZ',b'.'*640+b'abXY!xyz'+b'Z'*30000+b'abXYZ'),
('identical','aaaaaab',b'a'*25000+b'b'),
])

for gap in [15,47,63,64,65,95,127,128,129,191,224,255,256,257,320,383,447,510,511,512,513,600,704,768,896,1024,1280,2048,4096]:
    data=(b'a'+b'_'*gap)*max(8,131072//(gap+1))
    cases.append(('spacing-'+str(gap),'abac',data))
for size in [256,320,512,1024,2048,4095,4096,4097,8192]:
    cases.append(('small-'+str(size),'abac',b'!'*3+(b'aba!'*size)[:size-3]))

for gap in [127,320,510,512,600,768,1280,2048]:
    for name,pat,data in [
        ('common-second','abac',b'a_'+b'b'*(gap-2)),
        ('common-last','abac',b'a_'+b'c'*(gap-2)),
        ('common-ends','abac',b'a_'+b'bc'*(gap//2-1)),
        ('two-stable','abac',b'ab'+b'_'*(gap-2)),
        ('triple-lead','aaac',b'aa'+b'_'*(gap-2)),
        ('same','aaaa',b'a'+b'_'*(gap-1)),
        ('all-bytes','abac',b'abxc'+b'_'*(gap-4)),
    ]:
        cases.append((name+'-'+str(gap),pat,data*(131072//gap)))

cases=[c for c in cases if c[0] not in ['late-pair','missing-byte','adjacent','unicode-word','lead-late']]
assert len(cases)==124
go=work/'go'
files=sorted(p for p in (go/'src/go').rglob('*.go') if not p.name.endswith('_test.go') and 'testdata' not in p.parts)
source=b'\n'.join(p.read_bytes() for p in files)
assert len(files)==158 and sha256(source).hexdigest()=='feefb0529608ebd93570ec5929e1d9530f8640b8d75939cfb6c2ba1dd93dc6d1'
for expr in ['func', 'func New', 'return nil', 'append', 'type Node', 'case nil', 'Token', 'invalid', 'ParseFile', 'NoSuchMethod', 'GoString', 'go/types', 'nonempty', 'package ast', 'Receiver', 'enumerate']:
    cases.append(('source-'+expr.strip().replace('/','-'),expr,source))
assert len(cases)==len({x[0] for x in cases})==140
files=sorted(p for p in (go/'src/runtime').glob('*.go') if not p.name.endswith('_test.go'))
runtime=b'\n'.join(p.read_bytes() for p in files)
assert len(runtime)>1048576
for expr in ['func', 'gopark', 'newobject', 'GOMAXPROCS', 'mallocgc', 'return', 'writeBarrier', 'stackguard', 'atomic', 'runtime', 'type', 'defer', 'panic', 'unexpected', 'scheduling', 'doesNotExist']:
    cases.append(('runtime-'+expr.strip(),expr,runtime))
assert len(cases)==len(set(row[0] for row in cases))==156
# Additional documents and inputs that change character after the sample.
http=b'\n'.join(p.read_bytes() for p in sorted((go/'src/net/http').glob('*.go')) if not p.name.endswith('_test.go'))
inst=(go/'src/cmd/vendor/golang.org/x/arch/arm64/arm64asm/inst.json').read_bytes()
compress=go/'src/compress/testdata'
digits=(compress/'pi.txt').read_bytes()+(compress/'e.txt').read_bytes()
prose=(compress/'gettysburg.txt').read_bytes()*96
for group,document,patterns in [
 ('http',http,['func','Request','Transport','Content-Type','nil','header','return err','ServerError']),
 ('json',inst,['Name','Alias','Syntax','variant','32-bit','Arch','Bits','Invalid']),
 ('digits',digits,['123','45678','1111','123456789']),
 ('prose',prose,['the','nation','freedom','dedicated','together','liberty','should','whatever']),
]:
    assert len(document)>32768
    for expr in patterns:cases.append((group+'-'+expr,expr,document))
for group,expr,data in [
    ('rare-to-dense','func',b'-'*512+http),
    ('dense-to-rare','return',source[:4096]+b'-'*524288),
    ('frequent-first','func',source[:4096]+b'f'*524288),
    ('near-match','func',source[:4096]+b'funX'*131072+b'func'),
    ('changed-pair','abcde',b'abcdefghijklmnopqrstuvwxyz'*16+b'Xbcde'*65536+b'abcde'),
    ('changed-end','abcde',b'abcdefghijklmnopqrstuvwxyz'*16+b'abcdX'*65536+b'abcde'),
    ('periodic','return',source[:4096]+(b'rXtXrn'+b'.'*250)*1024+b'return'),
    ('tight','abcc',b'abcdefghijklmnopqrstuvwxyz'*16+b'abcc'*32768),
]:cases.append(('mix-'+group,expr,data))
assert len(cases)==len(set(row[0] for row in cases))==192

def run(side,i,mode):
    return sp.check_output([work/(side+'.warm'),work/(str(i)+'.input'),work/(str(i)+'.pattern'),mode],timeout=60)
inventory=[]
variants=['stock','base','stay','stride','rust']
for i,(name,expr,data) in enumerate(cases):
    (work/(str(i)+'.input')).write_bytes(data)
    (work/(str(i)+'.pattern')).write_text(expr+'\n')
    sides=variants
    spans=[run(s,i,'verify') for s in sides]
    assert len(set(spans))==1,name
    total=len(spans[0].splitlines())
    inventory.append([name,expr,len(data),sha256(data).hexdigest(),total,sha256(spans[0]).hexdigest()])
(out/'inventory.json').write_text(json.dumps(inventory,indent=1)+'\n')
with (out/'times.jsonl').open('w') as f:
    for j in range(10):
        for i,(name,*_) in enumerate(cases):
            sides=variants
            order=sides[::-1] if (j//len(sides))%2 else sides
            k=(i+j)%len(order)
            for side in order[k:]+order[:k]:
                idx,n,size,ns,num=map(int,run(side,i,'time').split())
                assert idx==0 and n==inventory[i][4] and ns>=25000000 and num>0
                f.write(json.dumps([j,name,side,n,size,ns,num])+'\n')
        print('complete',j,flush=True)
        f.flush()
