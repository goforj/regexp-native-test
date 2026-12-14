from pathlib import Path
from hashlib import sha256
import sys,subprocess as sp,json
work,out=map(Path,sys.argv[1:3])
book=(work/'rebar/benchmarks/haystacks/sherlock.txt').read_bytes()
assert sha256(book).hexdigest()=='242ec73a70f0a03dcbe007e32038e7deeaee004aaec9a09a07fa322743440fa8'
cases=[
('negated','[a-q][^u-z]{13}x',book),
('english','[^a-z]{3}the',book),
('identifier','[a-z][a-z]{3}ing',book),
('missing','[^x]{8}XYZZY',book),
('rare','[^ ]{4}Holmes',book),
('dense','[^z]{3}x',b'abax'*4096),
('overlap','[a-q][^!]{80}x',b'x'*4096),
('overlap-late','[a-q][^!]{80}x',b'x'*4096+b'a'+b'x'*81),
('unicode','[界語]{2}ab',('界語abZ語界xy'*1024).encode()),
('malformed','[^0-9]{2}abc',b'\xff\x80abc\x00'*2048),
('tiny','[^0-9]{2}abc',b'**abc'),
('variable-control','[^x]{1,4}abc',b'x!xyababc'*800),
('future-control','[ab][bc]{2,4}xyz',b'abcxyz'*800),
('ascii-control','[a-z]shing',book),
]
cases.extend([
('middle','[b-s][^!]{8}x',b'x'*4096+b'c'+b'x'*9+b'x'*4096),
('shared','[a-q][^!]{6}a',b'a'*4096),
('near','[ab][^0-9]{15}x',b'axx0xxxxxxxxxax'*256),
('greedy','[ab]+xyz',b'xyz'*1024+b'aaxyz'),
('negated-ascii','[^!][^!]{15}xx',b'xxxxx!'*1024),
])
assert len(cases)==19
cases.extend([
    ('short-absent','[^z]{3}x',b'doge'),
    ('short-present','[a-q][^u-z]{13}x',b'axxxxxxxxxxxxxx'),
    ('shared-failure','[a-q][^!]{5}x',b'xxx!xxx'*2048),
    ('late-negated','[^1]{3,32}xy',b'1xy'*4096+b'aaaaxy'),
    ('range-word','[^a-z]{1,4}the',book),
    ('overlapping-run','[ab][bc]+xyz',b'b'*256+b'xyz'+b'cbxyz'*256),
    ('greedy-overlap','[^z]{1,10}xx',b'x'*16384),
    ('non-ascii','[^語]{2,4}界','日世界語界界界'.encode()*2048),
    ('too-few','[ab][bc]{2,4}xyz',b'bbxyz'*1024),
    ('many-candidates','[ab][^y]{42}x',b'cxxx'*10240+b'ax'+b'x'*42),
    ('literal','Holmes',book),
    ('unrelated','[a-z]+ing',book),
])
base=b'bcdefghijklmnopq'*500
cases.extend([
('reverse-forward','.efghijklmnopq[a-z]+[A-Z]',base),
('reverse-backward','[A-Z].*bcdefghijklmnopq[a-z]+',base),
('reverse-suffix','[A-Z].*bcdefghijklmnopq',base),
('line-short','.*.*=.*',b'x='+b'x'*100),
('line-long','.*.*=.*',b'x='+b'x'*9998+b'\n'),
('disjoint-tail','.efghijklmnopq[a-z]+[A-Z]',base+b'Z'),
('disjoint-restart','.efghijklmnopq[a-z]+[A-Z]',base+b'!'+base+b'Z'),
('range-pairs','ab[0-9k-m]+[a-jz]',b'ab00km951!'*512),
('run-overlap','.ab[0-9b]+[0X]',b'xab01012!'*512),
('folded','.ab[0-9k]+(?i:K)',b'xab1k234k!'*512),
('unicode-tail','.ab[0-9b]+[αβ]',('xab1203α'*512).encode()),
('sparse-line','.*key.*',(b'x'*250+b'\n')*512+b'some key here'),
('dense-line','.*key.*',b'a key1 key2 key3\n'*512),
('line-absent','.*key.*',b'other entries\n'*1024),
('line-last','.*key.*end',b'keykey\nxxxkeyyyendyyenddd\n'*256),
('line-lazy','.*?key.*',b'key u v\n'*512),
('anchored',r'(?m)^ *#.*',b'  # abc  \nzz\n'*256),
('prefix','key.*end',b'key1end key2end\n'*256),
('failed-suffix','.*key.*end',(b'zzkey\n'*512)+b'xkeyxxend'),
('invalid',r'.*\x00.*',b'\xff\x00\x80\n'*512),
('simple','abc',b'abcdef'*256),
('dot','.[A-Z]',b'abcdefY!'*512),
])
cases.extend([
('class-early','[A-Z].*abc',b'X'+b'abc'*1024),
('class-unicode','[A-Z].*abc',('語ΠK'*1024+'Xabc').encode()),
('class-late','[A-Z].*abc[a-z]+',base+b'Xabcz'),
('class-absent','[A-Z].*abc[a-z]+',b'aaabbc'*4096),
('class-many','[A-Z].*abc[a-z]+',b'XabcYabcZabc!'*512),
('case-fold','(?i:k).*ab',('Kab'*1024).encode()),
('busy-first','[A-Z]a*b?.*q',b'Aaz'*4096),
('busy-unrelated','(?i:s)1[0-9]+[A-Z]{2}',b'hello12345'*1024),
('ordered','[A-Z]x(?:a|ab)+',b'Xxab'*512),
])
cases.extend([
('kelvin','(?i:k)yz',b'word '*512+'Kyz'.encode()),
('long-s','(?i:s)yz',b'word '*512+'ſyz'.encode()),
('invalid-first','(?i:k)yz',b'\xff'*2048+b'kyz'),
('fold-late','(?i:s)1[0-9]+[A-Z]{2}',b'hello12345'*1024+b's123zz'),
('fold-hit','(?i:s)1[0-9]+[A-Z]{2}',b's123AA'*1024),
('class-pair','[A-Z]x(?:a|ab)+',b'a'*256+b'Xxa'*512),
])
cases.extend([
('short-hit','[a-q][^u-z]{13}x',b'a'+b'b'*13+b'x'),
('literal-prefix','abcd',b'abcabcabcd'*200),
('newlines','.x',b'\n\nx'*1024),
('folded-k',r'(?i:k)x',('KxKxkx'*512).encode()),
('zero',r'[ab]\x00',b'b\x00'*4096),
('all','(?s:.)x',b'xx'*4096),
('case-one','[0-9]x',b'ax'*2048),
('overlap-match','[a-z]{2}x',b'x'*12288),
])
assert len(cases)==len(set(name for name,_,_ in cases))==76
for key,data in [
    ('adjacent',b'Xxa'*1024),
    ('widely-spaced',(b'_'*2048+b'Xxa')*8),
    ('separated',(b'_'*17+b'Xxab')*512),
    ('rare-start',b'x'*16384+b'Xxa'),
    ('missing-start',b'x'*16384),
    ('rare-literal',b'A'*16384+b'Xxa'),
    ('missing-literal',b'A'*16384),
    ('failed-tail',b'Xxb'*4096),
    ('after-dense',b'Xxa'*64+b'x'*16384),
    ('staggered',b'XxaXxaxxxXxbXxab'*512),
    ('short',b'XxaXxa'),
    ('large',b'Xxa'*32768),
]:
    cases.append(('infix-'+key,'[A-Z]x(?:a|ab)+',data))
cases.extend([
    ('nonletter','[A-Z]x(a|ab)+',b'XxaXxab'*1024),
    ('capture-pair','[A-Z]x(a|ab)*',b'XxXxaXxab'*1024),
    ('nullable-run','[ab]*xy(a|ab)+',b'xyaxaaxyaxyab'*512),
    ('word-assert',r'\b[A-Z]x(?:a|ab)+',b' Xxa Xxab'*1024),
    ('infix-non-ascii','[A-Z界]x(?:a|ab)+',('Xxa界xab'*512).encode()),
    ('dense-class','[a-z]+x(?:a|ab)+',b'xa'*4096),
    ('adjoining','[a-c]{1,4}xy(?:a|ab)+',b'axyaaaxyab'*512),
    ('newline-class','[A-Z]x.*q',b'Xxaq\nXxzq\n'*1024),
])
assert len(cases)==len(set(t[0] for t in cases))==96
cases += [
    ('join-many','[A-Z]x(?:a|ab)+',b'Xxa'*12288),
    ('near-bound','[A-Z]x(?:a|ab)+',b'Xxa'*9708),
    ('above-bound','[A-Z]x(?:a|ab)+',b'Xxa'*9710),
    ('rare-letter','[A-Z]x(?:a|ab)+',b'x'*100000+b'Xxa'),
    ('rare-tail','[A-Z]x(?:a|ab)+',b'Xxa'+b'x'*100000),
    ('frequent','[A-Z]x(?:a|ab)+',b'XxaxxxXxa'*10000),
    ('large-unicode','[A-Z界]x(?:a|ab)+',('界xa'*7000).encode()),
    ('gaps','[A-Z]x(?:a|ab)+',(b'_'*128+b'Xxa')*512),
    ('captured','[A-Z]x(a|ab)+',b'XxaXxab'*5000),
    ('lines','[A-Z]x.*q',b'Xxaq\nXxzq\n'*8192),
    ('word-boundary',r'\b[A-Z]x(?:a|ab)+',b' Xxa Xxab'*7680),
    ('long-run','[a-z]+x(?:a|ab)+',b'xa'*22000),
    ('repeated','[ab]*xy(a|ab)+',b'xyaxaaxyaxyab'*4096),
    ('suffix','[a-c]{1,4}xy(?:a|ab)+',b'axyaaaxyab'*4096),
]
assert len(cases)==len(set(t[0] for t in cases))==110
searches=cases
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
searches.extend(('literal-'+k,e,t) for k,e,t in cases)
cases=[]
for key,expr,text in [
('two','[ab][^y]{42}x',b'cxxx'*10240+b'ax'+b'x'*42),
('nil','[ab][^y]{42}x',b'xxxx'*10240),
('rare-first','[ab][^y]{42}x',b'bxxx'*10240+b'ax'+b'x'*42),
('miss-first','[a-q][^!]{5}x',b'xxx!xxx'*2048),
('busy','[A-Z]a*b?.*q',b'Aaz'*4096),
('tail-true','[A-Z]a*b?.*q',b'Aaz'*4096+b'q'),
('sparse','[A-Z]a*b?.*q',b'Bq\n'*2048),
('short','[A-Z]a*b?.*q',b'Baq'),
('busy-newline','[A-Z].*q',b'Aaz\n'*4096),
('dense-newline','[A-Z].*q',b'Aazq\n'*1024),
('many','[A-Z].*abc[a-z]+',b'XabcYabcZabc!'*512),
('few','[ab][bc]{2,4}xyz',b'bbxyz'*1024),
('greedy','[ab]+xyz',b'xyz'*1024+b'aaxyz'),
('greedy-b','[ab]+xyz',b'xyz'*1024+b'bbxyz'),
('rare-greedy','[ab]+xyz',b'xyz'*10240+b'aaxyz'),
('no-greedy','[ab]+xyz',b'xyz'*10240),
('repeat-b','[ab]+xyz',b'bxyz'*1024),
('begin-b','[ab]x(?:a|ab)+',b'bxa'*1024),
('infix','[ab].*abc[a-z]+',b'e'*60000+b'babczz'),
('prefix','[ab].*abc',b'e'*8000+b'babc'),
('end','[ab].*abc',b'b'*8000),
('mixed','[ab].*q',b'bqp\n'*2048),
('unicode','[ab][^y]{42}x',('c界K'*5000+'b'+'界'*42+'x').encode()),
('malformed','[ab][^y]{42}x',b'c\xff\x80'*5000+b'b'+b'\xff'*42+b'x'),
('delimited','[a-z]x(?:a|ab)+',b'axa'*4096),
('negative','[a-z][^x]{2}z',b'Z'*8192+b'azz'),
('false-start','[a-z][^x]{2}z',b'zx'*4096),
('literals','[ab]+xyz',b'xy'*2048+b'az'),
('sparse-b','[ab]x(?:a|ab)+',(b'_'*50+b'bxa')*180),
('short-2','[ab][^y]{42}x',b'b'+b'x'*43),
]:
    cases.append((key,expr,text))
seen={(e,sha256(t).digest()) for _,e,t in searches}
searches.extend(('bound-'+k,e,t) for k,e,t in cases if (e,sha256(t).digest()) not in seen)
cases=searches
assert len(cases)==len(set(k for k,_,_ in cases))==290
assert len(set((e,sha256(t).digest()) for _,e,t in cases))==290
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
assert len(cases)==len(set(row[0] for row in cases))==326
for seq in ["0123","0000","98765","43210","121","1234567890","314159","1234","999","12345678","14159265358979","111111111111"]:
    cases.append(("pi-"+seq,seq,digits))
for expr in ['[ab][bc]{2,4}xyz','[a-z][bc]{2,4}xyz','[a-c][b-z]{2,4}xyz','[ab][c-z]{2,4}xyz']:
    for unit in [b'bbxyz',b'bcxyz',b'abxyz',b'bbxyzxyz',b'abcxyz',b'bcxyzc',b'bxyz',b'bbxyza',b'ccxyz',b'bbxyzbbxyzxyz']:
        cases.append(('class-'+str(len(cases)-338),expr,unit*1024+b'abccxyz'))
assert len(cases)==len(set(k for k,_,_ in cases))==378
assert len(set((e,sha256(t).digest()) for _,e,t in cases))==378
for name,exprs in [
    ('ru-huge',['Шерлок Холмс','Бейкер-стрит','пожалуйста','совершенно','все','Почему','профессор','доктор','мистер','Уотсон']),
    ('ru-sampled',['Шерлок Холмс','Бейкер-стрит','Холмс','пожалуйста','совершенно','все','Почему','профессор','доктор','мистер','Уотсон']),
    ('zh-huge',['福尔摩斯','歇洛克·福尔摩斯','我们','你们','这是','不知道','为什么','没有','你好','的']),
]:
    b=(work/'rebar/benchmarks/haystacks/opensubtitles'/(name+'.txt')).read_bytes()
    for i,expr in enumerate(exprs):
        cases.append((name+'-'+str(i),expr,b))
for i,data in enumerate(['Ш'*90000,'è'*90000,'в'*90000,'Холмс '*20000,'все'*30000,'Шерлок Холмс'*4096,'Шерлок ХолмX'*4096,'Шерлок'*12000,'ШX'*32768]):
    cases.append(('repeat-'+str(i),'Шерлок Холмс',(data+'Шерлок Холмс').encode()))
import random
g=random.Random(82031823)
for name,alphabet in [('decimal',b'0123456789'),('binary',b'01'),('hex',b'0123456789abcdef'),('skewed',b'00000000112233445566778899')]:
    corpus=bytes(g.choices(alphabet,k=180001))
    for size in [3,4,5,7,11,16]:
        expr=corpus[130000:130000+size].decode()
        cases.append((name+'-'+str(size),expr,corpus))
for n,word in enumerate(['the','Watson','Sherlock','London','elementary','and','deduction','Baker Street']):
    cases.append(('english-literal-'+str(n),word,book))
assert len(cases)==len(set(k for k,_,_ in cases))==450
assert len(set((e,sha256(t).digest()) for _,e,t in cases))==450
for n,alpha in enumerate([b'10',b'012',b'ACGT']):
    doc=bytes(g.choices(alpha,k=196609))
    for length in [8,12,16,24,32]:
        expr=doc[135000:135000+length].decode()
        cases.append((f'letters-{n}-{length}',expr,doc))
assert len(cases)==len(set(k for k,_,_ in cases))==465
assert len(set((e,sha256(t).digest()) for _,e,t in cases))==465
g=random.Random(71001)

for width in [8,16,24,32]:
    expr=('01101000'*4)[:width]
    header=('01'*128).encode()
    for name,tail in [('sparse',b'x'*524288),('collision',b'pq'*262144),('zeros',b'0'*524288),('periodic',b'01101001'*65536),('binary',bytes(g.choices(b'01',k=524288))),('digits',bytes(g.choices(b'0123456789',k=524288)))]:
        cases.append(('header-'+name+'-'+str(width),expr,header+tail+expr.encode()))
assert len(cases)==len(set(k for k,_,_ in cases))==489
assert len(set((e,sha256(t).digest()) for _,e,t in cases))==489
for exprname,expr in [('bound','[a-c][b-z]{2,4}xyz'),('separate','[ab][bc]{2,4}xyz'),('pair','[ab][c-z]{2,4}xyz'),('wide','[a-c][b-z]{2,63}xyz')]:
    for name,data in [
        ('absent',b'abcde'*24576),
        ('rare',b'qxyz'+b'!'*131072+b'abccxyz'),
        ('false',b'ccxyz'+b'c'*131072+b'abccxyz'),
        ('restarts',(b'bbxyz'+b'c'*16384)*8+b'abccxyz'),
        ('noclass',(b'dxyz')*32768+b'abccxyz'),
        ('common',b'bbbbyyxy'*16384+b'abccxyz'),
        ('dense',b'abccxyz'*4096),
        ('repeated',b'abccxyzxyz'*4096),
        ('high',b'\xffxyz'*32768+b'abccxyz')]:
            cases.append(("extra-"+exprname+'-'+name,expr,data))
for expr,name in [('foo.*bar','literal'),('[A-Z].*bar[a-z]+','class'),('[ab].*bar[0-9]+','pair'),('foo.*bar[a-z]+','tail')]:
    for tag,data in [('sparse',b't'*65536+b'XfooYbar17foobarz'),('near',b'Xfoo' + b'bar_'*4096+b'Q'),('many',b'booXfoobarbbXbar7<barz\n'*2048),('unicode',('界Σ♟'*4096+'Xabarrfoo5bar678').encode())]:
        cases.append(('lines-'+name+'-'+tag,expr,data))
assert len(cases)==len(set(k for k,e,b in cases))
assert len(cases)==len(set(k for k,_,_ in cases))==541
assert len(set((e,sha256(t).digest()) for _,e,t in cases))==541
for tag,expr in [('plus','[a-z]+x(?:a|ab)+'),('short','[a-z]{1,4}x(?:a|ab)+'),('fixed','[a-z]x(?:a|ab)+'),('utf8','[a-z界]+x(?:a|ab)+'),('simple','[a-z]+xa+')]:
    for name,b in [('sparse',b'x'*65536+b'xa'),('many',b'axab!'*4096),('missing',b'x'*65536),('misses',b'!xa'*8192),('late',b'aa'*16384+b'xa'),('end',b'axa'+b'a'*65536),('overlap',b'xa'*16384+b'b'),('wechsel',('界xaz'*4096).encode())]:
        cases.append((tag+'-'+name,expr,b))
assert len(cases)==len(set(k for k,_,_ in cases))==581
assert len(set((e,sha256(t).digest()) for _,e,t in cases))==581
rest='|def|ghi|jkl|mno|pqr|stu|vwx|yzA|Bcd'
fold='(?i:break|case|const|continue|default|else|func|for|goto|import|map|package|range|return|select|struct|type|var)'
special='(?i:key|keys|ask|ark|sky|skid|mask|aks|kss|sss|kks|!k!|stu|value|end)'
for name,expr,text in [
    ('shared-bit-miss','abc|def|ghi|jkl|mno|pqr|stu|vwx|yzA','azc'*4096),
    ('shared-bit-hit','abc|def|ghi|jkl|mno|pqr|stu|vwx|yzA','azc'*4096+'yzA'),
    ('multiple-widths','KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA','世界文書'*4096+'界文字'),
    ('over-capacity','abc(?:de|fg){6}'+rest,'abcde'*2048),
    ('fold-1MiB',fold,'the quick brown fox '*52429+'ReTURN'),
    ('fold-miss',fold,'the quick brown fox '*2048),
    ('fold-dense',fold,'CONST Continue ReTURN func caſe ſtruct '*512),
    ('fold-width',special,'ſKy maſK ſſſ KKſ Keyſ aſK '*512),
    ('fold-prefix',special,'KEYSkeys sKID skY! '*1024),
    ('fold-partial',special,'Kez ſKx ſſX KŦſ ẞ Σ '*1024),
]:
    cases.append((name,expr,text.encode()))
src=(work/'rebar/benchmarks/haystacks/imported/leipzig-3200.txt').read_bytes()
assert sha256(src).hexdigest()=='f2aa28234e7a8212c9e009fa9c67d1960d2d063d076765de46b0faed5fe44ad8'
books=[('twain', 'Twain', 'Twain', 811), ('shing', '[a-z]shing', '[a-z]shing', 1540), ('word-ending-nn', '\\b\\w+nn\\b', '(?-u:\\b)(?-u:\\w)+nn(?-u:\\b)', 262), ('ing', '[a-zA-Z]+ing', '[a-zA-Z]+ing', 78424), ('ing-whitespace', '\\s[a-zA-Z]{0,12}ing\\s', '(?-u:\\s)[a-zA-Z]{0,12}ing(?-u:\\s)', 55248), ('quotes-bounded', '["\'][^"\']{0,30}[?!\\.]["\']', '["\'][^"\']{0,30}[?!\\.]["\']', 8886)]
rust_expr={}
for name,expr,rust,n in books:
    rust_expr[name]=rust
    cases.append((name,expr,src))
for k,e in [('fixed','[a-z]shing'),('wide','[a-z]+shing'),('bounded','[a-z]{1,8}shing'),('two','[a-z]xy'),('one','[a-z]x'),('same','[a-z]sss')]:
    for name,t in [('dense',b'ashingaxyaxasss'*1024),('near',b'ashung'*4096),('miss',b'.'*262144),('busy',b's'*32768),('last',b'sx'*65536+b'ashingaxyaxasss')]:
        cases.append((k+'-'+name,e,t))

assert len(cases)==len({k for k,_,_ in cases})==627
assert len({(e,sha256(t).digest()) for _,e,t in cases})==627
for width in [1,8,64,512,4096]:
    word='a'*width
    data='a'*8192
    for k,expr,t in [
        ('wrong','[A-Z]'+word,data),
        ('late','[A-Z]'+word,data+'A'+word),
        ('wide','[界語]'+word,data+'界'+word),
        ('early','[A-Z]b'+word,data),
        ('missing','[A-Z]'+word+'b',data),
        ('prefix','[a-z]'+word+'ba',data),
        ('first','[a-z]'+word,data)]:
        if k=='prefix' and width>512:continue
        cases.append(('reject-'+k+'-'+str(width),expr,t.encode()))
for name,expr in [('digit','[0-9]x'),('letters','[a-z]x'),('multi','[a-zA-Z0-9_]x'),('all','[\\x00-\\x7f]x')]:
    for k,t in [('early',b'ax'*2048),('miss',b'.x'*32768),('rare',b'.'*262144),('overlap',b'xxx!'*8192),('sparse',b'x'+b'.'*65530+b'9x'),('end',b'.x'*2048+b'9x'),('near',b'.x'*300+b'ax'+b'.x'*300+b'9x'),('high',b'\xffx'*4096+b'ax'),('offset',b'.x'*6+b'ax'*8192),('blocked',b'aaax'*8192)]:
        cases.append(('check-'+name+'-'+k,expr,t))
cases=[case for case in cases if case[0] not in ['check-digit-early', 'check-letters-rare']]
assert len(cases)==len({k for k,_,_ in cases})==699
assert len({(e,sha256(t).digest()) for _,e,t in cases})==699
nearby=[
    ('spaced','[A-Z]x(a|ab)+',b'Xxa....'*5000),
    ('unicode-gap','[A-Z]x(a|ab)+',('Xxa界Xxab👋'*5000).encode()),
    ('last-line','[A-Z]x.*q',b'Xxaq\n'*100+b'q'*65536),
    ('wide-gap','[A-Z]x(a|ab)+',(b'Xxa'+b'x'*256)*256),
    ('greedy','[A-Z]x.*q',b'Xxaq\n'*100+b'Xxaq'+b'x'*65536+b'q'),
    ('overrun','[A-Z]x.*q',b'Xxaq\n'*100+b'Xxaq'+b'x'*65536),
    ('utf8','[A-Z]x(界|.)+?',('Xx界XxéXx👋'*8192).encode()),
    ('uneven','[A-Z]x(a|ab)+',(b'XxaXxab'*128+b'_'*31)*128),
    ('early-branch','[A-Z]x(?:a*b|a)',(b'XxaXxaaaaab'*512+b'Xx'+b'a'*2117+b'b')*8),
    ('lines-start','(?m)^[A-Z]x(?:a|ab)+',b'Xxa\nXxab\n'*8192),
]
for width in [2,3,4,5,7]:
    seq=('0010110'[:width]).encode()
    for name,block in [('binary',b'0011010100111'),('absent',b'pqr'),('switch',b'_01_'),('spaced',b'0'*510+b'x')]:
        data=b'01'*16384+(block*int(100000/len(block)))+b'01'*20000+b'_'+seq
        nearby.append(('alpha-'+name+'-'+str(width),seq.decode(),data))

moreLiterals=[]
moreLiterals.extend([
    ('common-tail','abcdefgh',(b'-'*1000+b'abcdefgX'+b'h'*900)*70+b'abcdefgh'),
    ('same-edge','aaaaaa',(b'_'*1000+b'aaaaaX')*100+b'aaaaaa'),
    ('late-pair','a+b+',b'x'*524288+b'aaaabbbb'),
    ('missing-byte','a+[0-9]+',b'x'*524288),
    ('adjacent','a+[0-9]+',b'abcd'*60000+b'aaa345'),
    ('unicode-word',r'\bhello\b',('世界hello, hellox 👤 '*5000).encode())
])
moreLiterals.extend([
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

moreLiterals.extend([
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
    moreLiterals.append(('spacing-'+str(gap),'abac',data))
for size in [256,320,512,1024,2048,4095,4096,4097,8192]:
    moreLiterals.append(('small-'+str(size),'abac',b'!'*3+(b'aba!'*size)[:size-3]))


moreLiterals=[c for c in moreLiterals if c[0] not in ("late-pair","missing-byte","adjacent","unicode-word","lead-late")]
for group,token in [('absent','not a match'),('first','n'),('second','ne'),('last','neee'),('near','needla'),('almost','needxe'),('restart','neexle'*8+'e'*64),('clusters','hello needle')] :
    moreLiterals.append(('needle-'+group,'needle',(token*int(98304/len(token))+'needle').encode()))

moreClasses=[]
for cls in ['[界語]','[ΩΨ]','[界𐐀]','[界�]','[a界]','[A-Z]','[a-c]']:
    for j,unit in enumerate(['日aa','Ωa','a'*128+'Ψ','éa','aa界a','abC','Xaaa','a'*24+'語','X'+('a'*15),'a'*512+'界']):
        moreClasses.append((str(len(moreClasses)),cls+'a'*16,(unit*int(32768/len(unit))+'界'+'a'*16).encode()))

extra=[('near-'+k,e,t) for k,e,t in nearby]+[('alt-'+k,e,t) for k,e,t in moreLiterals]+[('wide-'+k,e,t) for k,e,t in moreClasses]
cases.extend(c for c in extra if c[0] not in ['alt-common-tail', 'alt-same-edge', 'alt-early-shift', 'alt-common-probe', 'alt-late-rare', 'alt-same-end', 'alt-near-mixed', 'alt-two-byte', 'alt-interior', 'alt-unicode-tail', 'alt-second-common', 'alt-both-common', 'alt-final-overlap', 'alt-triple', 'alt-first-miss', 'alt-shared-prefix', 'alt-single-pair', 'alt-random-lines', 'alt-dense', 'alt-short', 'alt-frequent-probe', 'alt-early-false', 'alt-early-two', 'alt-spread', 'alt-regular', 'alt-rare-overlap', 'alt-cluster', 'alt-stripes', 'alt-dense-tail', 'alt-identical', 'alt-spacing-15', 'alt-spacing-47', 'alt-spacing-63', 'alt-spacing-64', 'alt-spacing-65', 'alt-spacing-95', 'alt-spacing-127', 'alt-spacing-128', 'alt-spacing-129', 'alt-spacing-191', 'alt-spacing-224', 'alt-spacing-255', 'alt-spacing-256', 'alt-spacing-257', 'alt-spacing-320', 'alt-spacing-383', 'alt-spacing-447', 'alt-spacing-510', 'alt-spacing-511', 'alt-spacing-512', 'alt-spacing-513', 'alt-spacing-600', 'alt-spacing-704', 'alt-spacing-768', 'alt-spacing-896', 'alt-spacing-1024', 'alt-spacing-1280', 'alt-spacing-2048', 'alt-spacing-4096', 'alt-small-256', 'alt-small-320', 'alt-small-512', 'alt-small-1024', 'alt-small-2048', 'alt-small-4095', 'alt-small-4096', 'alt-small-4097', 'alt-small-8192'])
assert len(cases)==len({k for k,_,_ in cases})==807
assert len({(e,sha256(t).digest()) for _,e,t in cases})==807

previous=cases
cases=[]
for c,partial,other in [('s','ſ','Ś'),('k','K','語'),('r','R','K')]:
    expr='(?i:'+c+')1[0-9]+[A-Z]{2}'
    hit=c+'123AA'
    samples=[
    ('absent',b'hello12345'*1024),
    ('late',b'hello12345'*1024+(c+'123zz').encode()),
    ('hit',hit.encode()*1024),
    ('wide',('界語'*2048+partial+'123AA').encode()),
    ('alias',(other*1024+partial+'123AA').encode()),
    ('malformed',b'\xff\x80'*4096+hit.encode()),
    ('block',(b'x'*255+hit.encode())*32),
    ('tiny',b'xx'+hit.encode()),
    ('first',b'x'*17+hit.encode()+b'y'*2048),
    ('misses',(c+'99999').encode()*1024),
    ('dense-tail',hit.encode()*128+b'y'*32768),
    ('upper-gap',(b'q'*58+hit.upper().encode())*256),
    ('absent-1MiB',b'hello12345'*104858),
    ('mixed',(b'xy'*168+partial.encode()+b'123AA!')*64)]
    for name,b in samples:cases.append((c+'-'+name,expr,b))


for c,other,narrow in [('s','ſ','Ś'),('k','K','Å'),('b','B','K')]:
    for suffix,expr in [('same','(?i:'+c+')'+c+'[0-9]+'),('plain','(?i:'+c+')x[0-9]+'),('single','(?i:'+c+')[0-9]+'),('fold','(?i:'+c+'x)[0-9]+')]:
        t={'same':c,'plain':'x','single':'','fold':'x'}[suffix]
        first=c+t+'123'
        samples=[
            ('repeated',first*1024),
            ('near-repeat',('z'*15+first)*1024),
            ('long-gap',('z'*255+first)*128),
            ('upper',('y'*16+c.upper()+t+'00')*512),
            ('spread',('0'*256+other+t+'1')*256),
            ('wide',('0'*260+narrow)*64+other+t+'1'),
            ('false-first',(c+'!')*8192+first),
            ('false-second',((t+'!') if t!=c else ('?!'+t+'!'))*8192+first),
            ('false-both',(c+'!'+t+'!')*8192+first),
            ('tail-miss',(c+t+'q')*4096),
            ('nonascii',('中文'+narrow)*2048+first),
            ('noletters','!'*32768),
        ]
        for name,data in samples:cases.append((c+'-'+suffix+'-'+name,expr,data.encode()))

assert len(cases)==len({(e,b) for k,e,b in cases})==186

folded=[('folded-'+k,e,t) for k,e,t in cases]
cases=[]
for width in [2,3,4,5,7]:
    seq=('0010110'[:width]).encode()
    for name,block in [('binary',b'0011010100111'),('absent',b'pqr'),('switch',b'_01_'),('spaced',b'0'*510+b'x')]:
        data=b'01'*16384+(block*int(100000/len(block)))+b'01'*20000+b'_'+seq
        cases.append(('alpha-'+name+'-'+str(width),seq.decode(),data))
for expr in ['ab','aaa','abca','abcab','abaaab','acbaab','abababc','xyyyy','xyxyxyx']:
    seq=expr.encode()
    a,b=seq[0:1],seq[-1:]
    for name,unit in [('dense',seq+b'!'),('switch',a+b'_'+b+b'_'),('false',seq[:-1]+b'!'),('miss',b'_'+seq[1:]+a),('narrow',seq[1:]+seq[:1]+b'!')]:
        data=(a+b)*17000+(unit*int(100000/len(unit)))+(b'?'*4096)+seq
        if not any((e,s)==(expr,data) for _,e,s in cases):cases.append((expr+'-'+name,expr,data))
assert len(cases)==len({(e,s) for k,e,s in cases})

cases=[('near-'+k if k.startswith('alpha-') else 'stress-'+k,e,b) for k,e,b in cases]
cases.append(('literal-early-shift','abac',(b'-'*580+b'abax'+b'c'*800)*128+b'abac'))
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
        cases.append(('literal-'+name+'-'+str(gap),pat,data*(131072//gap)))
for item in ['literal','alternate','cluster']:
    for lit in ['0010110','abcabc','ababa','xyz','abac','aaxay','aaaxx','abaaba']:
        token=lit.encode()
        head=token[:2] if item=='literal' else token[1:3] if item=='alternate' else token[:3]+b'!'
        wrong=token[:2]+b'_'+token[3:]
        b=head*12000+wrong*3500+head*12000+wrong*3800+token
        if not any((lit,b)==(e,t) for k,e,t in cases):
            cases.append(('transition-'+item+'-'+lit,lit,b))
assert len(cases)==len({(e,b) for _,e,b in cases})==len({k for k,_,_ in cases})

for lit in ('0010','0010110','abca','ababcd','aaab','abbab'):
    seq=lit.encode()
    for spacing in [0,8,13,17,31,63,67,128]:
        wrong=seq[:-1]+b'!'
        fragment=wrong+b'#'*spacing
        side=(fragment*int(64000/len(fragment)))
        mid=(b'01_' if lit[0]=='0' else b'badc_')*900
        data=side+mid+side+seq
        cases.append(('contrast-'+lit+'-'+str(spacing),lit,data))
assert len(cases)==len({(e,b) for k,e,b in cases})

additional=folded+[(k,e,t) for k,e,t in cases if k.startswith(('stress-','transition-','contrast-'))]
cases=previous+[item for item in additional if item[0] not in ['folded-s-absent', 'folded-s-late', 'folded-s-hit']]
assert len(cases)==len({k for k,e,t in cases})==len({(e,t) for k,e,t in cases})==1105
prior=cases
cases=[]
for token in ('abac','1234567','needle'):
    e=token.encode()
    for n in [8192,24700,65536]:
        h=(e[:-1]+b'!')*int(n/len(e))
        cases.append(('gap-'+token+'-'+str(n),token,h+b'_'*524288+e))
for s in ('aaaa','abac','abcabc','0010110','aaraa','aab','abc','abcdabcd','abacada'):
    lit=s.encode()
    for gap in (0,127,2048):
        head=(lit[:1]+b'!'*(len(lit)-1)+b'_'*gap)*4
        for name,tail in [('long',lit[:1]*8000+b'_'*380000),('dense',(lit[:-1]+b'!')*14000),('absent',b'_'*380000)]:
            cases.append(('burst-'+s+'-'+str(gap)+'-'+name,s,head+tail+lit))
seen=set()
for n in [500,799,1000,1536,2047,2048,2500,3072,3584,4095,4096,4500,6144,8192,16384,32768]:
    for pat,block in [('aaaa',b'a'+b'-'*(n-1)),('abac',b'a_'+b'bc'*(n//2-1)),('abba',b'abba'[:-1]+b'!'*max(1,n-3)),('afab',b'afax'+b'b'*(n-4)),('aaac',b'a'*4+b'b'*(n-4))]:
        data=block*(262144//n)+pat.encode()
        if (pat,data) not in seen:
            cases.append((f'drift-{pat}-{n}',pat,data))
            seen.add((pat,data))
for lit,mis in [('afab','afaxbbbb'),('abac','abaxcccc'),('acada','axadaacacada'[:7]),('baba','babbba'),('xyxz','xyx&zzz'),('xxabc','xxabdcc')]:
    b=lit.encode()
    for stride in [12,31,32,33,63,64,89,129,510,1000,1200,3000]:
        seed=(mis.encode()*30+b'_'*191)*2
        block=(b'!'+b[1:])+b'_'*(stride-len(b))
        tail=block*int(147000/stride)
        data=seed+tail+b
        cases.append(('step-'+lit+'-'+str(stride),lit,data))
import random
rng=random.Random(0x904ecba)
for i,token in enumerate(['nn','treat','cl1123','proto','cccc','console','µs','日本語','x_xy_xy','coarse','noon','crosswords']):
    b=token.encode()
    for j,gap in enumerate([5,33,90,239,580,1150,1800,2700,3912,5500,8314,27000]):
        chunks=[]
        n=0
        while n<162000:
            bad=bytearray(b)
            bad[rng.randrange(1,len(b))]=ord('?')
            if rng.randrange(5)==0:bad[0]=ord('%')
            sep=rng.choice([b'.',b'.',b'.',b' - ',b[-1:],b'_'+b[1:2],b' .'])
            part=bytes(bad)+sep*(rng.randrange(gap//4,2*gap)//len(sep))
            chunks.append(part)
            n+=len(part)
        payload=b''.join(chunks)
        if j%4==1:payload=payload[:n//2]+b'_'*65535+payload[n//2:]
        if j%4==2:payload=payload[:n//2]+(b[:-1]+b'!')*2300+payload[n//2:]
        if (j+i)%3:payload+=b
        cases.append(('vary-'+str(i)+'-'+str(j),token,payload))
cases=prior+cases
assert len(cases)==len({k for k,_,_ in cases})==len({(e,t) for k,e,t in cases})==1491
original=cases
"""Check sparse tails after a compact or moderately spaced run of damaged literals."""
from random import Random
rng=Random(790265)
cases=[]
for i,token in enumerate(['pink','trace','stream','process','nilerror','永遠','obOb','clustered']):
    lit=token.encode()
    for j,gap in enumerate([0,5,12,28,55,97,151,245,341]):
        parts=[]
        for n in range(24):
            k=1+rng.randrange(len(lit)-1)
            part=lit[:k]+b'?'+lit[k+1:]+b'_'*gap
            parts.append(part)
        header=b''.join(parts)
        for name,tail in [('empty',b'-'*230000),('first',lit[:1]*230000),('late',b'_'*230000+lit)]:
            cases.append(('cluster-%d-%d-%s'%(i,j,name),token,header+tail))
assert len(cases)==216

new=cases
cases=[]
for n,lit in enumerate(['abcabcabc','abcddefghijklmnop','aaaaaaaaaaaaaaaa','abbababaaa','abcabababab','twelvecharacters','0123456789']):
    for c,(cls,letter) in enumerate([('[A-Z]','X'),('[a界]','界'),('[ΩΨ]','Ψ'),('[界�]','�')]):
        hit=(letter+lit).encode()
        for j,pos in enumerate([0,1,len(lit)//2,len(lit)-2,len(lit)-1]):
            bad=(letter+lit[:pos]+'!'+lit[pos+1:]).encode()
            data=bad*(32768//len(bad))+hit
            cases.append((f'mod-{n}-{c}-{j}',cls+lit,data))

changed=cases
cases=[]
for j,(expr,prefix,hit) in enumerate([
 ('(?i:s)[0-9]+','s','ſ'),
 ('(?i:k)k[0-9]+','kk','Kk'),
 ('(?i:Kſx)[0-9]+','Ksx','KſX'),
 ('(?i:s)abcdefg[0-9]+','sabcdefg','ſabcdefg'),
 ('(?i:b)b[0-9]+','bb','Bb'),
 ('(?i:S)界[0-9]+','s界','ſ界'),
]):
    for name,unit in [('common','9!'+prefix+'!'),('interior','s0!'+prefix+'8x'),('sparse',prefix+'!'*513),('long',prefix+'!'),('utf8',prefix+'語Kſ5'),('short','3'+prefix+'!!'),('rare','-'+prefix+'?'*25+'!4'),('broken',prefix+'!x3!')]:
        data=(unit.encode()*(32768//len(unit.encode())))+hit.encode()+b'0123'
        if name=='broken':data=data.replace(b'x',b'\x80')
        cases.append(('retry-%d-%s'%(j,name),expr,data))

cases=new+cases+changed

cases=original+cases
assert len(cases)==len({k for k,e,b in cases})==len({(e,b) for k,e,b in cases})==1895
from switch_cases import cases as changes
from pair_changes import cases as pairs
from alignment_cases import cases as extra
cases+=changes+pairs+extra
assert len(cases)==len({k for k,e,b in cases})==len({(e,b) for k,e,b in cases})==2209
from class_edges import cases as joins
cases+=joins
assert len(cases)==len({k for k,e,b in cases})==len({(e,b) for k,e,b in cases})==2401
go_only=['malformed', 'invalid', 'invalid-first', 'bound-malformed', 'folded-s-malformed', 'folded-k-malformed', 'folded-r-malformed', 'vary-6-0', 'vary-6-1', 'vary-6-2', 'vary-6-3', 'vary-6-4', 'vary-6-5', 'vary-6-6', 'vary-6-7', 'vary-6-8', 'vary-6-9', 'vary-6-10', 'vary-6-11', 'vary-7-0', 'vary-7-1', 'vary-7-2', 'vary-7-3', 'vary-7-4', 'vary-7-5', 'vary-7-6', 'vary-7-7', 'vary-7-8', 'vary-7-9', 'vary-7-10', 'vary-7-11', 'cluster-5-0-empty', 'cluster-5-0-first', 'cluster-5-0-late', 'cluster-5-1-empty', 'cluster-5-1-first', 'cluster-5-1-late', 'cluster-5-2-empty', 'cluster-5-2-first', 'cluster-5-2-late', 'cluster-5-3-empty', 'cluster-5-3-first', 'cluster-5-3-late', 'cluster-5-4-empty', 'cluster-5-4-first', 'cluster-5-4-late', 'cluster-5-5-empty', 'cluster-5-5-first', 'cluster-5-5-late', 'cluster-5-6-empty', 'cluster-5-6-first', 'cluster-5-6-late', 'cluster-5-7-empty', 'cluster-5-7-first', 'cluster-5-7-late', 'cluster-5-8-empty', 'cluster-5-8-first', 'cluster-5-8-late', 'retry-0-broken', 'retry-1-broken', 'retry-2-broken', 'retry-3-broken', 'retry-4-broken', 'retry-5-broken', 'change-0-2', 'change-0-5', 'change-0-6', 'change-1-2', 'change-1-5', 'change-1-6', 'change-2-2', 'change-2-5', 'change-2-6', 'change-3-2', 'change-3-5', 'change-3-6', 'change-4-2', 'change-4-5', 'change-4-6', 'change-5-2', 'change-5-5', 'change-5-6', 'change-6-2', 'change-6-5', 'change-6-6', 'change-7-0', 'change-7-1', 'change-7-2', 'change-7-3', 'change-7-4', 'change-7-5', 'change-7-6', 'change-7-7', 'change-8-0', 'change-8-1', 'change-8-2', 'change-8-3', 'change-8-4', 'change-8-5', 'change-8-6', 'change-8-7', 'change-9-0', 'change-9-1', 'change-9-2', 'change-9-3', 'change-9-4', 'change-9-5', 'change-9-6', 'change-9-7', 'change-10-2', 'change-10-5', 'change-10-6', 'change-11-2', 'change-11-5', 'change-11-6', 'change-12-2', 'change-12-5', 'change-12-6', 'change-13-2', 'change-13-5', 'change-13-6', 'change-14-2', 'change-14-5', 'change-14-6', 'change-15-2', 'change-15-5', 'change-15-6', 'join-3-0-sparse', 'join-3-0-dense', 'join-3-0-wrong', 'join-3-0-trunc', 'join-3-0-utf8', 'join-3-0-mixed', 'join-3-1-sparse', 'join-3-1-dense', 'join-3-1-wrong', 'join-3-1-trunc', 'join-3-1-utf8', 'join-3-1-mixed', 'join-3-2-sparse', 'join-3-2-dense', 'join-3-2-wrong', 'join-3-2-trunc', 'join-3-2-utf8', 'join-3-2-mixed', 'join-3-3-sparse', 'join-3-3-dense', 'join-3-3-wrong', 'join-3-3-trunc', 'join-3-3-utf8', 'join-3-3-mixed', 'join-3-4-sparse', 'join-3-4-dense', 'join-3-4-wrong', 'join-3-4-trunc', 'join-3-4-utf8', 'join-3-4-mixed', 'join-3-5-sparse', 'join-3-5-dense', 'join-3-5-wrong', 'join-3-5-trunc', 'join-3-5-utf8', 'join-3-5-mixed', 'join-3-6-sparse', 'join-3-6-dense', 'join-3-6-wrong', 'join-3-6-trunc', 'join-3-6-utf8', 'join-3-6-mixed', 'join-3-7-sparse', 'join-3-7-dense', 'join-3-7-wrong', 'join-3-7-trunc', 'join-3-7-utf8', 'join-3-7-mixed']
def run(side,i,mode):
    return sp.check_output([work/(side+'.warm'),work/(str(i)+'.input'),work/(str(i)+('.rust' if side=='rust' else '.pattern')),mode],timeout=60)
inventory=[]
variants=['stock','prior','window','rust']
for i,(name,expr,data) in enumerate(cases):
    (work/(str(i)+'.input')).write_bytes(data)
    (work/(str(i)+'.pattern')).write_text(expr+'\n')
    (work/(str(i)+'.rust')).write_text(rust_expr.get(name,expr)+'\n')
    sides=variants[:3] if name in go_only else variants
    spans=[run(s,i,'verify') for s in sides]
    assert len(set(spans))==1,name
    total=len(spans[0].splitlines())
    inventory.append([name,expr,len(data),sha256(data).hexdigest(),total,sha256(spans[0]).hexdigest()])
(out/'inventory.json').write_text(json.dumps(inventory,indent=1)+'\n')
assert sha256(json.dumps(inventory,indent=1).encode()).hexdigest()=='46c9133ef5d6f003482faad7c94ea3dbd796b73b537c8ecfcbf2d34de3021d15'
with (out/'times.jsonl').open('w') as f:
    for j in range(10):
        for i,(name,*_) in enumerate(cases):
            sides=variants[:3] if name in go_only else variants
            order=sides[::-1] if (j//len(sides))%2 else sides
            k=(i+j)%len(order)
            for side in order[k:]+order[:k]:
                idx,n,size,ns,num=map(int,run(side,i,'time').split())
                assert idx==0 and n==inventory[i][4] and ns>=25000000 and num>0
                f.write(json.dumps([j,name,side,n,size,ns,num])+'\n')
        print('complete',j,flush=True)
        f.flush()
