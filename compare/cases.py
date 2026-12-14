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
def run(side,i,mode):
    return sp.check_output([work/(side+'.warm'),work/(str(i)+'.input'),work/(str(i)+'.pattern'),mode],timeout=60)
inventory=[]
variants=['stock','shared','adjacent','cached','rust']
for i,(name,expr,data) in enumerate(cases):
    (work/(str(i)+'.input')).write_bytes(data)
    (work/(str(i)+'.pattern')).write_text(expr+'\n')
    sides=variants[:4] if name in ('malformed','invalid','invalid-first') else variants
    spans=[run(s,i,'verify') for s in sides]
    assert len(set(spans))==1,name
    total=len(spans[0].splitlines())
    inventory.append([name,expr,len(data),sha256(data).hexdigest(),total,sha256(spans[0]).hexdigest()])
(out/'inventory.json').write_text(json.dumps(inventory,indent=1)+'\n')
with (out/'times.jsonl').open('w') as f:
    for j in range(10):
        for i,(name,*_) in enumerate(cases):
            sides=variants[:4] if name in ('malformed','invalid','invalid-first') else variants
            order=sides[::-1] if (j//len(sides))%2 else sides
            k=(i+j)%len(order)
            for side in order[k:]+order[:k]:
                idx,n,size,ns,num=map(int,run(side,i,'time').split())
                assert idx==0 and n==inventory[i][4] and ns>=25000000 and num>0
                f.write(json.dumps([j,name,side,n,size,ns,num])+'\n')
        print('complete',j,flush=True)
        f.flush()
